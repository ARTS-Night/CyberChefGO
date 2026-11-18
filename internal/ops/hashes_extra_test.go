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
		{"Adler-32_Checksum", "Wikipedia", "11e60398", nil},
		{"Fletcher-8_Checksum", "abc", "19", nil},
		{"Fletcher-16_Checksum", "abc", "4c27", nil},
		{"Fletcher-32_Checksum", "abc", "c52562c4", nil},
		{"Fletcher-64_Checksum", "abc", "0063626100636261", nil},
		{"TCP/IP_Checksum", "123456789", "f62a", nil},
		{"XOR_Checksum", "123456789", "3d04040c", nil},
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
