package engine_test

import (
	"context"
	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
	"io"
	"strings"
	"testing"
)

func TestFlowBranchAndRegister(t *testing.T) {
	tests := []struct {
		name, input, want string
		recipe            []engine.Step
	}{
		{"return", "abc", "abc", []engine.Step{{ID: "Return"}, {ID: "To_Hex"}}},
		{"jump", "abc", "abc", []engine.Step{{ID: "Jump", Args: []any{"end", 10}}, {ID: "To_Hex"}, {ID: "Label", Args: []any{"end"}}}},
		{"conditional", "abc", "abc", []engine.Step{{ID: "Conditional_Jump", Args: []any{"^a", false, "end", 10}}, {ID: "To_Hex"}, {ID: "Label", Args: []any{"end"}}}},
		{"register", "abc", "xbc", []engine.Step{{ID: "Register", Args: []any{"(a)"}}, {ID: "Find_/_Replace", Args: []any{map[string]any{"option": "Simple string", "string": "$R0"}, "x", true, false, false, false}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, err := engine.NewTempStore()
			if err != nil {
				t.Fatal(err)
			}
			defer store.RemoveAll()
			r, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: tt.input}, Recipe: tt.recipe}, ops.NewRegistry(), store)
			if err != nil {
				t.Fatal(err)
			}
			defer r.Cleanup()
			b, err := io.ReadAll(r.Stream.Reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tt.want {
				t.Fatalf("got %q want %q", b, tt.want)
			}
		})
	}
}
func TestFlowBufferLimit(t *testing.T) {
	r, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: strings.Repeat("a", engine.MaxTextInput+1)}, Recipe: []engine.Step{{ID: "Register"}}}, ops.NewRegistry(), nil)
	if r != nil {
		r.Cleanup()
	}
	if err == nil {
		t.Fatal("expected input limit error")
	}
}
