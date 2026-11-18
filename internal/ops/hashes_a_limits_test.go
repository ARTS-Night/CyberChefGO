package ops_test

import (
	"testing"

	"cyberchefgo/internal/engine"
)

// User-supplied sizes and round counts must be rejected, not turned into huge allocations or panics.
func TestHashesAParameterLimits(t *testing.T) {
	cases := []struct {
		id   string
		args []any
	}{
		{"MD2", []any{float64(1 << 40)}},
		{"MD2", []any{float64(-1)}},
		{"SHA0", []any{float64(1 << 40)}},
		{"SHA0", []any{float64(-5)}},
		{"SM3", []any{float64(256), float64(1 << 40)}},
		{"BLAKE3", []any{float64(1 << 40), ""}},
		{"BLAKE3", []any{float64(-1), ""}},
	}
	for _, c := range cases {
		if _, _, _, err := bake(t, "abc", engine.Step{ID: c.id, Args: c.args}); err == nil {
			t.Errorf("%s %v: expected an error for an out-of-range parameter", c.id, c.args)
		}
	}
}
