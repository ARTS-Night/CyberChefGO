package engine

import (
	"context"
	"fmt"
	"os"
	"regexp"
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
	return executeFlow(ctx, req, reg, store, nil, &flowBudget{})
}

type flowPlan struct {
	step Step
	op   *Operation
	args []any
}

func executeFlow(ctx context.Context, req BakeRequest, reg *Registry, store *TempStore, initial *Stream, budget *flowBudget) (*Result, error) {
	if len(req.Recipe) > MaxRecipeSteps {
		return nil, fmt.Errorf("%w: recipe has %d steps, limit is %d", ErrInvalidArgument, len(req.Recipe), MaxRecipeSteps)
	}
	if req.StopAfter < 0 || req.StopAfter > len(req.Recipe) {
		return nil, fmt.Errorf("%w: stopAfter must be between 0 and %d", ErrInvalidArgument, len(req.Recipe))
	}

	plan := make([]flowPlan, 0, len(req.Recipe))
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
		plan = append(plan, flowPlan{step, op, args})
	}

	var (
		current *Stream
		input   []byte
		err     error
	)
	if initial != nil {
		current = initial
	} else {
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
	jumpCount := 0
	totalJumps := 0
	var registers []string
loop:
	for i := 0; i < len(plan); i++ {
		p := plan[i]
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
			_, runnerErr := safeRun(p.op, ctx, p.args, current, env)
			return result, runnerErr
		}
		if p.step.ID == "Fork" || p.step.ID == "Subsection" {
			end := flowScopeEnd(plan, i)
			limit := end
			halted := false
			stopIndex := 0
			if req.StopAfter > 0 && req.StopAfter <= i+1 {
				limit = i + 1
				halted = true
				stopIndex = i + 1
			}
			if req.StopAfter > i+1 && req.StopAfter <= limit {
				limit = req.StopAfter
				halted = true
				stopIndex = req.StopAfter
			}
			for j := i + 1; j < limit; j++ {
				if !plan[j].step.Disabled && plan[j].step.Breakpoint {
					limit = j
					halted = true
					stopIndex = j
					break
				}
			}
			sub := make([]Step, 0, limit-i-1)
			for j := i + 1; j < limit; j++ {
				step := plan[j].step
				step.Args = append([]any(nil), plan[j].args...)
				sub = append(sub, step)
			}
			data, e := flowRead(ctx, current)
			if e == nil {
				data, e = flowScope(ctx, p.step.ID, p.args, data, sub, reg, store, budget)
			}
			if e != nil {
				result.Intermediate = streams
				result.Stream = current
				return result, fmt.Errorf("step %d (%s): %w", i+1, p.op.Name, e)
			}
			current = FromBytes(data)
			streams = append(streams, current)
			executed += 1 + len(sub)
			if halted {
				stoppedAt = stopIndex
				break loop
			}
			if end < len(plan) {
				if plan[end].step.Breakpoint {
					stoppedAt = end
					break loop
				}
				executed++
				if req.StopAfter > 0 && end+1 >= req.StopAfter {
					stoppedAt = end + 1
					break loop
				}
				i = end
			} else {
				i = len(plan)
			}
			continue
		}
		switch p.step.ID {
		case "Return":
			executed++
			stoppedAt = i + 1
			break loop
		case "Register", "Conditional_Jump":
			data, readErr := flowRead(ctx, current)
			if readErr != nil {
				result.Intermediate = streams
				result.Stream = current
				return result, fmt.Errorf("step %d (%s): %w", i+1, p.op.Name, readErr)
			}
			current = FromBytes(data)
			streams = append(streams, current)
			if p.step.ID == "Register" {
				flags := ""
				if ArgBool(p.args, 1, true) {
					flags += "i"
				}
				if ArgBool(p.args, 2, false) {
					flags += "m"
				}
				if ArgBool(p.args, 3, false) {
					flags += "s"
				}
				pattern := ArgString(p.args, 0, `([\s\S]*)`)
				if flags != "" {
					pattern = "(?" + flags + ")" + pattern
				}
				re, e := regexp.Compile(pattern)
				if e != nil {
					result.Intermediate = streams
					result.Stream = current
					return result, fmt.Errorf("step %d (Register): invalid RE2 regex: %w", i+1, e)
				}
				matches := re.FindStringSubmatch(string(data))
				if matches != nil {
					first := len(registers)
					registers = append(registers, matches[1:]...)
					for j := i + 1; j < len(plan); j++ {
						if !plan[j].step.Disabled {
							for k, v := range plan[j].args {
								plan[j].args[k] = flowSubstitute(v, registers, first)
							}
						}
					}
				}
			} else {
				pattern := ArgString(p.args, 0, "")
				if pattern != "" {
					re, e := regexp.Compile(pattern)
					if e != nil {
						result.Intermediate = streams
						result.Stream = current
						return result, fmt.Errorf("step %d (Conditional Jump): invalid RE2 regex: %w", i+1, e)
					}
					match := re.Match(data)
					if ArgBool(p.args, 1, false) {
						match = !match
					}
					if match {
						target := -1
						for j, q := range plan {
							if !q.step.Disabled && q.step.ID == "Label" && ArgString(q.args, 0, "") == ArgString(p.args, 2, "") {
								target = j
								break
							}
						}
						if target >= 0 && jumpCount < ArgInt(p.args, 3, 10) {
							jumpCount++
							totalJumps++
							if totalJumps > 10000 {
								result.Intermediate = streams
								result.Stream = current
								return result, fmt.Errorf("%w: too many jumps", ErrLimitExceeded)
							}
							executed++
							i = target
							continue
						}
					}
					jumpCount = 0
				}
			}
		case "Jump":
			target := -1
			for j, q := range plan {
				if !q.step.Disabled && q.step.ID == "Label" && ArgString(q.args, 0, "") == ArgString(p.args, 0, "") {
					target = j
					break
				}
			}
			if target >= 0 && jumpCount < ArgInt(p.args, 1, 10) {
				jumpCount++
				totalJumps++
				if totalJumps > 10000 {
					result.Intermediate = streams
					result.Stream = current
					return result, fmt.Errorf("%w: too many jumps", ErrLimitExceeded)
				}
				executed++
				if req.StopAfter > 0 && i+1 >= req.StopAfter {
					stoppedAt = i + 1
					break loop
				}
				i = target
				continue
			}
			jumpCount = 0
		}
		next, err := safeRun(p.op, ctx, p.args, current, env)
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
