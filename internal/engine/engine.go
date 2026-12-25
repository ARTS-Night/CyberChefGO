// Package engine contains CyberChefGO's operation registry, recipe executor,
// streaming primitives and temporary-file management.
package engine

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"time"
)

const (
	// BufSize is the fixed-size buffer used by stream operations and spooling.
	BufSize = 32 * 1024
	// Unlimited is what the size and time limits are set to: input and output
	// are bounded by the machine's memory and disk, and the user can stop a bake.
	Unlimited = 1 << 62

	MaxTextInput     = Unlimited
	MaxAutoBakeInput = 4 << 20
	MaxUpload        = Unlimited
	MaxOutput        = Unlimited
	MaxJSONBody      = Unlimited
	MaxPreview       = 1 << 20
	DefaultPreview   = 256 << 10
	MaxRecipeSteps   = 256
	MaxArgs          = 64
	MaxBakeDuration  = time.Duration(Unlimited)
	MaxExpandRatio   = 0 // no limit on how far compressed data may expand
)

var (
	ErrUnsupported     = errors.New("operation is not implemented in CyberChefGO")
	ErrFlowControl     = errors.New("control flow operations are not implemented in CyberChefGO")
	ErrLimitExceeded   = errors.New("configured size or time limit exceeded")
	ErrInvalidArgument = errors.New("invalid ingredient value")
)

// Ingredient describes one argument of an operation. The frontend builds its
// input controls from this schema instead of hard-coding per-operation forms.
type Ingredient struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Value   any      `json:"value"`
	Options []string `json:"options,omitempty"`
	Min     *float64 `json:"min,omitempty"`
	Max     *float64 `json:"max,omitempty"`
	Hint    string   `json:"hint,omitempty"`
}

// Operation is the registry entry for a CyberChef operation.
type Operation struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Supported   bool   `json:"supported"`
	InputType   string `json:"inputType"`
	OutputType  string `json:"outputType"`
	Mode        string `json:"mode"`
	FlowControl bool   `json:"flowControl"`
	// ManualBake stops Auto Bake: the operation sends data over the network.
	ManualBake  bool         `json:"manualBake,omitempty"`
	Ingredients []Ingredient `json:"ingredients"`
	Runner      Runner       `json:"-"`
}

// Runner transforms a byte stream. Implementations must check ctx during long
// loops and must not buffer the complete input unless the operation is
// declared as materialize.
type Runner func(ctx context.Context, args []any, in *Stream, env *Env) (*Stream, error)

// Env carries per-job resources to operations.
type Env struct {
	Temp      *TempStore
	InputSize int64
	MaxExpand int64
	MaxOutput int64
}

// Stream is a lazily consumed byte stream with an optional cleanup hook.
type Stream struct {
	Reader   io.Reader
	SizeHint int64
	cleanup  []func()
}

// NewStream wraps a reader.
func NewStream(r io.Reader, size int64) *Stream {
	return &Stream{Reader: r, SizeHint: size}
}

// FromBytes creates a stream over an in-memory byte slice.
func FromBytes(b []byte) *Stream {
	return NewStream(newByteReader(b), int64(len(b)))
}

// FromString creates a stream over a UTF-8 string.
func FromString(s string) *Stream {
	return FromBytes([]byte(s))
}

// WithCleanup registers a function called when the recipe finishes.
func (s *Stream) WithCleanup(fn func()) *Stream {
	if s != nil && fn != nil {
		s.cleanup = append(s.cleanup, fn)
	}
	return s
}

// Close releases resources owned by this stream.
func (s *Stream) Close() {
	if s == nil {
		return
	}
	for i := len(s.cleanup) - 1; i >= 0; i-- {
		s.cleanup[i]()
	}
	s.cleanup = nil
}

type byteReader struct {
	b []byte
	i int
}

func newByteReader(b []byte) *byteReader { return &byteReader{b: b} }
func (r *byteReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}

// CtxReader checks cancellation before every read.
type CtxReader struct {
	Ctx context.Context
	R   io.Reader
}

func (r CtxReader) Read(p []byte) (int, error) {
	if err := r.Ctx.Err(); err != nil {
		return 0, err
	}
	return r.R.Read(p)
}

// PipeTransform runs fn in a goroutine, streaming its writes to the returned
// stream. Errors from fn are propagated through the pipe reader.
func PipeTransform(ctx context.Context, in *Stream, fn func(io.Reader, io.Writer) error) *Stream {
	pr, pw := io.Pipe()
	out := NewStream(CtxReader{Ctx: ctx, R: pr}, in.SizeHint)
	go func() {
		// Operations often emit one or two bytes at a time. Without this
		// buffer every write becomes a blocking io.Pipe handoff, which makes
		// large Base64/Hex/Binary transforms unusably slow.
		bw := bufio.NewWriterSize(pw, BufSize)
		err := safePipeFn(fn, CtxReader{Ctx: ctx, R: in.Reader}, bw)
		// Flush partial output even on error so breakpoints and failures
		// still expose everything produced before the failure.
		flushErr := bw.Flush()
		if err == nil {
			err = flushErr
		}
		if err != nil {
			_ = pw.CloseWithError(err)
		} else {
			_ = pw.Close()
		}
	}()
	return out.WithCleanup(func() {
		_ = pr.Close()
		_ = pw.Close()
	})
}

// LimitReader caps the number of bytes read and returns ErrLimitExceeded when
// the cap is reached (rather than silently truncating).
type LimitReader struct {
	R     io.Reader
	Left  int64
	OnErr error
}

func (l *LimitReader) Read(p []byte) (int, error) {
	if l.Left <= 0 {
		return 0, l.err()
	}
	if int64(len(p)) > l.Left {
		p = p[:l.Left]
	}
	n, err := l.R.Read(p)
	l.Left -= int64(n)
	return n, err
}

func (l *LimitReader) err() error {
	if l.OnErr != nil {
		return l.OnErr
	}
	return ErrLimitExceeded
}

// ExpandLimitReader guards against decompression bombs using both an absolute
// output cap and a ratio cap relative to the compressed input size.
type ExpandLimitReader struct {
	R        io.Reader
	Ctx      context.Context
	Limit    int64
	MaxRatio int64
	Input    int64
	Out      int64
}

func (l *ExpandLimitReader) Read(p []byte) (int, error) {
	if err := l.Ctx.Err(); err != nil {
		return 0, err
	}
	capByRatio := l.Input * l.MaxRatio
	if capByRatio > 0 && capByRatio < l.Limit {
		l.Limit = capByRatio
	}
	if l.Out >= l.Limit {
		return 0, fmt.Errorf("%w: decompressed output exceeds %d bytes", ErrLimitExceeded, l.Limit)
	}
	if int64(len(p)) > l.Limit-l.Out {
		p = p[:l.Limit-l.Out]
	}
	n, err := l.R.Read(p)
	l.Out += int64(n)
	return n, err
}

// Arg helpers ---------------------------------------------------------------

// FillArgs validates and fills missing arguments with schema defaults.
func FillArgs(op *Operation, args []any) ([]any, error) {
	if len(args) > len(op.Ingredients) {
		return nil, fmt.Errorf("%w: %s has %d ingredients but %d values were supplied", ErrInvalidArgument, op.ID, len(op.Ingredients), len(args))
	}
	out := make([]any, len(op.Ingredients))
	for i, ing := range op.Ingredients {
		if i < len(args) && args[i] != nil {
			out[i] = args[i]
			continue
		}
		out[i] = ing.Value
	}
	return out, nil
}

func ArgString(args []any, i int, def string) string {
	if i >= len(args) || args[i] == nil {
		return def
	}
	switch v := args[i].(type) {
	case string:
		return v
	default:
		return fmt.Sprint(v)
	}
}

func ArgBool(args []any, i int, def bool) bool {
	if i >= len(args) || args[i] == nil {
		return def
	}
	switch v := args[i].(type) {
	case bool:
		return v
	case string:
		return v == "true" || v == "1"
	case float64:
		return v != 0
	default:
		return def
	}
}

func ArgInt(args []any, i int, def int) int {
	if i >= len(args) || args[i] == nil {
		return def
	}
	switch v := args[i].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case string:
		var n int
		if _, err := fmt.Sscanf(v, "%d", &n); err == nil {
			return n
		}
	}
	return def
}

// ToggleValue represents CyberChef's toggleString ingredient: {option, string}.
type ToggleValue struct {
	Option string
	String string
}

func ArgToggle(args []any, i int, defOption, defString string) ToggleValue {
	if i >= len(args) || args[i] == nil {
		return ToggleValue{defOption, defString}
	}
	switch v := args[i].(type) {
	case map[string]any:
		opt := defOption
		if s, ok := v["option"].(string); ok && s != "" {
			opt = s
		}
		str := defString
		if s, ok := v["string"].(string); ok {
			str = s
		}
		return ToggleValue{opt, str}
	case string:
		return ToggleValue{defOption, v}
	default:
		return ToggleValue{defOption, defString}
	}
}
