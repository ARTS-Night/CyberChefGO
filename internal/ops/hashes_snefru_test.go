package ops

import (
	"context"
	"io"
	"testing"

	"cyberchefgo/internal/engine"
)

// The expected values are upstream CyberChef's tests/operations/tests/Hash.mjs.
func TestSnefruMatchesUpstream(t *testing.T) {
	reg := NewRegistry()
	for _, c := range []struct{ size, rounds, want string }{
		{"128", "2", "a4ad2b8848580511d0884fb4233a7e7a"},
		{"128", "4", "d154eae2c9ffbcd2e1bdaf0b84736126"},
		{"128", "8", "6f3d55b69557abb0a3c4e9de9d29ba5d"},
		{"256", "2", "65736daba648de28ef4c4a316b4684584ecf9f22ddb5c457729e6bf0f40113c4"},
		{"256", "4", "71b0ea4b3e33f2e58bcc67c8a8de060b99ec0107355bbfdc18d8f65f0194ffcc"},
		{"256", "8", "255cd401414c79588cf689e8d5ff0536a2cfab83fcae36e654f202b09bc4b8a7"},
	} {
		res, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: "Hello, World!"}, Recipe: []engine.Step{{ID: "Snefru", Args: []any{c.size, c.rounds}}}}, reg, nil)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(res.Stream.Reader)
		res.Cleanup()
		if err != nil || string(got) != c.want {
			t.Errorf("Snefru %s/%s = %s, %v; want %s", c.size, c.rounds, got, err, c.want)
		}
	}
}
