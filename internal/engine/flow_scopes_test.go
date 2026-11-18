package engine_test

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

func flowBake(t *testing.T, input string, recipe ...engine.Step) (string, error) {
	t.Helper()
	store, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.RemoveAll()
	result, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: input}, Recipe: recipe}, ops.NewRegistry(), store)
	if result != nil {
		defer result.Cleanup()
	}
	if err != nil {
		return "", err
	}
	b, err := io.ReadAll(result.Stream.Reader)
	return string(b), err
}
func TestFlowScopes(t *testing.T) {
	cases := []struct {
		name, input, want string
		steps             []engine.Step
	}{
		{"fork default", "YQ==\nYg==", "a\nb", []engine.Step{{ID: "Fork"}, {ID: "From_Base64"}, {ID: "Merge"}}},
		{"fork custom and after merge", "YQ==|Yg==", "613a62", []engine.Step{{ID: "Fork", Args: []any{"|", ":"}}, {ID: "From_Base64"}, {ID: "Merge"}, {ID: "To_Hex", Args: []any{"None", 0}}}},
		{"fork empty pieces", "YQ==||Yg==", "a,,b", []engine.Step{{ID: "Fork", Args: []any{"|", ","}}, {ID: "From_Base64"}}},
		{"subsection capture", "a[one] b[two]", "a[ONE] b[TWO]", []engine.Step{{ID: "Subsection", Args: []any{`\[([^]]+)\]`, true, true}}, {ID: "To_Upper_case"}, {ID: "Merge"}}},
		{"subsection first case insensitive", "Axx axx", "A7878 axx", []engine.Step{{ID: "Subsection", Args: []any{`a(xx)`, false, false}}, {ID: "To_Hex", Args: []any{"None", 0}}, {ID: "Merge"}}},
		{"subsection no match", "abc", "616263", []engine.Step{{ID: "Subsection", Args: []any{"z"}}, {ID: "To_Upper_case"}, {ID: "Merge"}, {ID: "To_Hex", Args: []any{"None", 0}}}},
		{"nested merge innermost", "a,b|c,d", "61:62;63:64", []engine.Step{{ID: "Fork", Args: []any{"|", ";"}}, {ID: "Fork", Args: []any{",", ":"}}, {ID: "To_Hex", Args: []any{"None", 0}}, {ID: "Merge", Args: []any{false}}, {ID: "Merge"}}},
		{"nested merge all", "a,b|c,d", "61:62;63:64", []engine.Step{{ID: "Fork", Args: []any{"|", ";"}}, {ID: "Fork", Args: []any{",", ":"}}, {ID: "To_Hex", Args: []any{"None", 0}}, {ID: "Merge"}}},
		{"disabled merge", "a|b", "61:62", []engine.Step{{ID: "Fork", Args: []any{"|", ":"}}, {ID: "Merge", Disabled: true}, {ID: "To_Hex", Args: []any{"None", 0}}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := flowBake(t, tc.input, tc.steps...)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
func TestFlowScopeErrors(t *testing.T) {
	recipe := []engine.Step{{ID: "Fork", Args: []any{"|", ",", true}}, {ID: "From_Base64", Args: []any{"A-Za-z0-9+/=", true, true}}}
	got, err := flowBake(t, "YQ==|!!", recipe...)
	if err != nil || got != "a,!!" {
		t.Fatalf("got %q, %v", got, err)
	}
	recipe[0].Args[2] = false
	if _, err = flowBake(t, "YQ==|!!", recipe...); err == nil {
		t.Fatal("expected branch error")
	}
	if _, err = flowBake(t, "abc", engine.Step{ID: "Subsection", Args: []any{"["}}); err == nil {
		t.Fatal("expected regex error")
	}
}
func TestMagicDetection(t *testing.T) {
	var gz bytes.Buffer
	w := gzip.NewWriter(&gz)
	_, _ = w.Write([]byte("hello world"))
	_ = w.Close()
	var zl bytes.Buffer
	zw := zlib.NewWriter(&zl)
	_, _ = zw.Write([]byte("hello world"))
	_ = zw.Close()
	cases := []struct {
		input, op string
		args      []any
	}{
		{"aGVsbG8gd29ybGQ=", "From Base64", []any{1, false, false, "hello"}},
		{"68656c6c6f", "From Hex", []any{1, false, false, "hello"}},
		{"hello%20world", "URL Decode", []any{1, false, false, "hello world"}},
		{"Uryyb jbeyq", "ROT13", []any{1, false, false, "hello"}},
		{"NBSWY3DP", "From Base32", []any{1, false, false, "hello"}},
		{"Cn8eVZg", "From Base58", []any{1, false, false, "hello"}},
		{base64.StdEncoding.EncodeToString(gz.Bytes()), "Gunzip", []any{2, false, false, "hello"}},
		{base64.StdEncoding.EncodeToString(zl.Bytes()), "Zlib Inflate", []any{2, false, false, "hello"}},
	}
	for _, tc := range cases {
		t.Run(tc.op, func(t *testing.T) {
			got, err := flowBake(t, tc.input, engine.Step{ID: "Magic", Args: tc.args})
			if err != nil {
				t.Fatal(err)
			}
			var rows []struct {
				Recipe []struct {
					Op string `json:"op"`
				} `json:"recipe"`
				Data string `json:"data"`
			}
			if err = json.Unmarshal([]byte(got), &rows); err != nil {
				t.Fatal(err)
			}
			found := false
			for _, r := range rows {
				for _, op := range r.Recipe {
					if op.Op == tc.op && strings.Contains(strings.ToLower(r.Data), "hello") {
						found = true
					}
				}
			}
			if !found {
				t.Fatalf("no %s hello candidate: %s", tc.op, got)
			}
		})
	}
}

func TestFlowScopeStopsAndLimits(t *testing.T) {
	reg := ops.NewRegistry()
	store, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.RemoveAll()
	recipe := []engine.Step{{ID: "Fork", Args: []any{"|", ":"}}, {ID: "To_Upper_case"}, {ID: "Merge"}, {ID: "To_Hex", Args: []any{"None", 0}}}
	for _, tc := range []struct {
		name       string
		stop       int
		breakpoint bool
		want       string
		stopped    int
	}{{"stop after merge", 3, false, "A:B", 3}, {"break at merge", 0, true, "A:B", 2}, {"stop inside scope", 2, false, "A:B", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			steps := append([]engine.Step(nil), recipe...)
			steps[2].Breakpoint = tc.breakpoint
			result, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: "a|b"}, Recipe: steps, StopAfter: tc.stop}, reg, store)
			if err != nil {
				t.Fatal(err)
			}
			defer result.Cleanup()
			b, err := io.ReadAll(result.Stream.Reader)
			if err != nil || string(b) != tc.want || result.StoppedAt != tc.stopped {
				t.Fatalf("output %q stopped %d error %v", b, result.StoppedAt, err)
			}
		})
	}
	reg.Register(engine.Operation{ID: "Huge", Name: "Huge", Supported: true, Runner: func(_ context.Context, _ []any, _ *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.NewStream(strings.NewReader(strings.Repeat("x", (32<<20)+1)), (32<<20)+1), nil
	}})
	result, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: "x"}, Recipe: []engine.Step{{ID: "Huge"}, {ID: "Fork"}}}, reg, store)
	if result != nil {
		result.Cleanup()
	}
	if err == nil || !strings.Contains(err.Error(), "flow operation input exceeds") {
		t.Fatalf("expected flow limit error, got %v", err)
	}
}

func TestMagicOptions(t *testing.T) {
	if _, err := flowBake(t, "test", engine.Step{ID: "Magic", Args: []any{6}}); err == nil {
		t.Fatal("expected depth limit")
	}
	if _, err := flowBake(t, "test", engine.Step{ID: "Magic", Args: []any{1, false, true}}); err == nil {
		t.Fatal("expected unsupported language mode error")
	}
	if _, err := flowBake(t, "test", engine.Step{ID: "Magic", Args: []any{1, false, false, "["}}); err == nil {
		t.Fatal("expected invalid crib error")
	}
	got, err := flowBake(t, "Uryyb jbeyq", engine.Step{ID: "Magic", Args: []any{1, true, false, "hello"}})
	if err != nil || !strings.Contains(got, "ROT13") {
		t.Fatalf("intensive result %s: %v", got, err)
	}
}
