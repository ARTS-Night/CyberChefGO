package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"testing"
)

func TestHashesExtraVectors(t *testing.T) {
	reg := engine.NewRegistry()
	registerHashesExtra(reg)
	tests := []struct {
		id, input, want string
		args            []any
	}{
		{"Adler32Checksum", "Wikipedia", "11e60398", nil},
		{"Fletcher8Checksum", "abc", "19", nil},
		{"Fletcher16Checksum", "abc", "4c27", nil},
		{"Fletcher32Checksum", "abc", "c52562c4", nil},
		{"Fletcher64Checksum", "abc", "0063626100636261", nil},
		{"TCPIPChecksum", "123456789", "f62a", nil},
		{"XORChecksum", "123456789", "3d04040c", nil},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			op := reg.GetMust(tc.id)
			out, err := op.Runner(context.Background(), tc.args, engine.FromString(tc.input), nil)
			if err != nil {
				t.Fatal(err)
			}
			b, err := io.ReadAll(out.Reader)
			if err != nil {
				t.Fatal(err)
			}
			if string(b) != tc.want {
				t.Fatalf("got %q want %q", b, tc.want)
			}
		})
	}
}
