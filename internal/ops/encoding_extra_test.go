package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"testing"
)

func TestEncodingExtraKnownAnswers(t *testing.T) {
	reg := engine.NewRegistry()
	registerEncodingExtra(reg)
	for _, tc := range []struct{ id, input, want string }{
		{"To_Base32", "foobar", "MZXW6YTBOI======"}, {"From_Base32", "MZXW6YTBOI======", "foobar"},
		{"To_Base45", "AB", "BB8"}, {"From_Base45", "BB8", "AB"},
		{"To_Base58", "hello world", "StV1DL6CwTryKyV"}, {"From_Base58", "StV1DL6CwTryKyV", "hello world"},
		{"To_Base62", "Hello world!", "T8dgcjRGuYUueWht"}, {"From_Base62", "T8dgcjRGuYUueWht", "Hello world!"},
	} {
		t.Run(tc.id, func(t *testing.T) {
			op, ok := reg.Get(tc.id)
			if !ok {
				t.Fatal("missing operation")
			}
			stream, err := op.Runner(context.Background(), nil, engine.FromString(tc.input), nil)
			if err != nil {
				t.Fatal(err)
			}
			got, err := io.ReadAll(stream.Reader)
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %q, error %v; want %q", got, err, tc.want)
			}
		})
	}
}
