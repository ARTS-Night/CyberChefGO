package engine

import (
	"context"
	"io"
	"strings"
	"testing"
)

func panicRegistry() *Registry {
	reg := NewRegistry()
	reg.Register(Operation{ID: "Boom", Name: "Boom", Supported: true, Runner: func(ctx context.Context, args []any, in *Stream, env *Env) (*Stream, error) {
		panic("boom")
	}})
	reg.Register(Operation{ID: "PipeBoom", Name: "PipeBoom", Supported: true, Runner: func(ctx context.Context, args []any, in *Stream, env *Env) (*Stream, error) {
		return PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error { panic("pipe boom") }), nil
	}})
	return reg
}

func TestOperationPanicBecomesError(t *testing.T) {
	temp, err := NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	for _, id := range []string{"Boom", "PipeBoom"} {
		res, err := Execute(context.Background(), BakeRequest{
			Source: Source{Kind: "text", Text: "x"},
			Recipe: []Step{{ID: id}},
		}, panicRegistry(), temp)
		if err == nil && res != nil && res.Stream != nil {
			_, err = io.ReadAll(res.Stream.Reader) // streaming ops fail when their output is read
		}
		if err == nil || !strings.Contains(err.Error(), "internal error") {
			t.Errorf("%s: expected an internal error, got %v", id, err)
		}
	}
}
