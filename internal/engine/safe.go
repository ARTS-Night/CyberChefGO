package engine

import (
	"context"
	"fmt"
	"io"
)

// safeRun invokes an operation and turns a panic into an error, so one faulty
// operation can never take the whole server down.
func safeRun(op *Operation, ctx context.Context, args []any, in *Stream, env *Env) (out *Stream, err error) {
	defer func() {
		if r := recover(); r != nil {
			out, err = nil, fmt.Errorf("internal error in %s: %v", op.Name, r)
		}
	}()
	return op.Runner(ctx, args, in, env)
}

// safePipeFn does the same for the goroutine that streams an operation's output.
func safePipeFn(fn func(io.Reader, io.Writer) error, r io.Reader, w io.Writer) (err error) {
	defer func() {
		if rec := recover(); rec != nil {
			err = fmt.Errorf("internal error in operation: %v", rec)
		}
	}()
	return fn(r, w)
}
