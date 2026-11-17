package engine

import (
	"context"
	"fmt"
	"os"
	"strings"
	"unicode/utf16"
)

// Source selects where the input bytes come from.
type Source struct {
	Kind string `json:"kind"`
	Text string `json:"text,omitempty"`
	ID   string `json:"id,omitempty"`
}

// Step is one operation in a recipe.
type Step struct {
	ID         string `json:"id"`
	Args       []any  `json:"args,omitempty"`
	Disabled   bool   `json:"disabled,omitempty"`
	Breakpoint bool   `json:"breakpoint,omitempty"`
}

// BakeRequest is the full request accepted by POST /api/bake.
type BakeRequest struct {
	JobID         string `json:"jobId"`
	Source        Source `json:"source"`
	Recipe        []Step `json:"recipe"`
	InputEncoding string `json:"inputEncoding"`
	PreviewBytes  int    `json:"previewBytes"`
	StopAfter     int    `json:"stopAfter"`
}

// Result is returned to the frontend. PreviewBytesText/B64 are derived in the
// server layer after spooling; Execute only produces the final stream.
type Result struct {
	Stream       *Stream
	InputSize    int64
	StoppedAt    int
	Executed     int
	Warnings     []string
	Intermediate []*Stream
}

func EncodeText(text, encoding string) ([]byte, error) {
	switch strings.ToLower(encoding) {
	case "", "utf-8", "utf8", "raw":
		return []byte(text), nil
	case "latin1", "iso-8859-1":
		out := make([]byte, 0, len(text))
		for _, r := range text {
			if r > 255 {
				out = append(out, '?')
			} else {
				out = append(out, byte(r))
			}
		}
		return out, nil
	case "utf-16le":
		units := utf16.Encode([]rune(text))
		out := make([]byte, 0, len(units)*2)
		for _, u := range units {
			out = append(out, byte(u), byte(u>>8))
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%w: unknown input encoding %q", ErrInvalidArgument, encoding)
	}
}

// Execute validates the recipe and connects all operation streams. It does not
// read the final stream; the caller spools it to a temporary file.
func Execute(ctx context.Context, req BakeRequest, reg *Registry, store *TempStore) (*Result, error) {
	if len(req.Recipe) > MaxRecipeSteps {
		return nil, fmt.Errorf("%w: recipe has %d steps, limit is %d", ErrInvalidArgument, len(req.Recipe), MaxRecipeSteps)
	}
	if req.StopAfter < 0 || req.StopAfter > len(req.Recipe) {
		return nil, fmt.Errorf("%w: stopAfter must be between 0 and %d", ErrInvalidArgument, len(req.Recipe))
	}

	type planned struct {
		step Step
		op   *Operation
		args []any
	}
	plan := make([]planned, 0, len(req.Recipe))
	for i, step := range req.Recipe {
		if len(step.ID) > 128 {
			return nil, fmt.Errorf("%w: step %d has an invalid operation id", ErrInvalidArgument, i)
		}
		op, ok := reg.Get(step.ID)
		if !ok {
			return nil, fmt.Errorf("%w: unknown operation %q at step %d", ErrInvalidArgument, step.ID, i+1)
		}
		if len(step.Args) > MaxArgs {
			return nil, fmt.Errorf("%w: step %d has too many ingredients", ErrInvalidArgument, i+1)
		}
		args, err := FillArgs(op, step.Args)
		if err != nil {
			return nil, fmt.Errorf("step %d (%s): %w", i+1, op.Name, err)
		}
		plan = append(plan, planned{step, op, args})
	}

	var (
		current *Stream
		input   []byte
		err     error
	)
	switch req.Source.Kind {
	case "text":
		if len(req.Source.Text) > MaxTextInput {
			return nil, fmt.Errorf("%w: text input exceeds %d bytes", ErrInvalidArgument, MaxTextInput)
		}
		input, err = EncodeText(req.Source.Text, req.InputEncoding)
		if err != nil {
			return nil, err
		}
	case "file":
		obj, ok := store.Get(req.Source.ID)
		if !ok {
			return nil, fmt.Errorf("%w: uploaded file %q was not found or has expired", ErrInvalidArgument, req.Source.ID)
		}
		f, openErr := os.Open(obj.Path)
		if openErr != nil {
			return nil, fmt.Errorf("could not open uploaded file: %w", openErr)
		}
		current = NewStream(f, obj.Size)
		current.WithCleanup(func() { _ = f.Close() })
	default:
		return nil, fmt.Errorf("%w: source.kind must be \"text\" or \"file\"", ErrInvalidArgument)
	}
	if current == nil {
		current = FromBytes(input)
	}
	if current.SizeHint > MaxOutput {
		return nil, fmt.Errorf("%w: input exceeds %d bytes", ErrLimitExceeded, MaxOutput)
	}

	env := &Env{Temp: store, InputSize: current.SizeHint, MaxExpand: MaxExpandRatio, MaxOutput: MaxOutput}
	result := &Result{InputSize: current.SizeHint, Warnings: []string{}}
	streams := []*Stream{current}

	stoppedAt := 0
	executed := 0
loop:
	for i, p := range plan {
		if err := ctx.Err(); err != nil {
			result.Intermediate = streams
			result.Stream = current
			return result, err
		}
		if p.step.Disabled {
			continue
		}
		if p.step.Breakpoint {
			stoppedAt = i
			break
		}
		if !p.op.Supported {
			result.Intermediate = streams
			result.Stream = current
			_, runnerErr := p.op.Runner(ctx, p.args, current, env)
			return result, runnerErr
		}
		next, err := p.op.Runner(ctx, p.args, current, env)
		if err != nil {
			result.Intermediate = streams
			result.Stream = current
			return result, fmt.Errorf("step %d (%s): %w", i+1, p.op.Name, err)
		}
		if next == nil {
			result.Intermediate = streams
			result.Stream = current
			return result, fmt.Errorf("step %d (%s): operation produced no output", i+1, p.op.Name)
		}
		streams = append(streams, next)
		if next.SizeHint < 0 {
			next.SizeHint = current.SizeHint
		}
		current = next
		executed++
		if req.StopAfter > 0 && i+1 >= req.StopAfter {
			stoppedAt = i + 1
			break loop
		}
	}
	result.Stream = current
	result.Intermediate = streams
	result.StoppedAt = stoppedAt
	result.Executed = executed
	return result, nil
}

// Cleanup releases every intermediate stream, including the final one.
func (r *Result) Cleanup() {
	if r == nil {
		return
	}
	for _, s := range r.Intermediate {
		s.Close()
	}
}
