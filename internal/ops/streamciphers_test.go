package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestStreamciphersVectors(t *testing.T) {
	r := engine.NewRegistry()
	registerStreamCiphers(r)
	tests := []struct {
		name, input, want string
		args              []any
	}{
		{"RC4", "Plaintext", "bbf316e8d940af0ad3", []any{map[string]any{"option": "UTF8", "string": "Key"}, "UTF8", "Hex"}},
		{"RC4 Drop", "Plaintext", "bbf316e8d940af0ad3", []any{map[string]any{"option": "UTF8", "string": "Key"}, "UTF8", "Hex", 0}},
		{"Pseudo-Random Number Generator", "", "0", []any{0, "Integer"}},
		{"Citrix CTX1 Encode", "A", "OEEB", nil},
		{"Citrix CTX1 Decode", "OEEB", "A", nil},
		{"Cetacean Cipher Encode", "hi", "EEEEEEEEEeeEeEEEEEEEEEEEEeeEeEEe", nil},
		{"Cetacean Cipher Decode", "EEEEEEEEEeeEeEEEEEEEEEEEEeeEeEEe", "hi", nil},
		{"JWT Decode", "eyJhbGciOiJub25lIn0.eyJzdWIiOiIxMjMifQ.", "{\n  \"sub\": \"123\"\n}", nil},
		{"Derive EVP key", "", "5baa61e4c9b93f3f0682250b6cf8331b", []any{map[string]any{"option": "UTF8", "string": "password"}, 128, 1, "SHA1", map[string]any{"option": "Hex", "string": ""}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			op, _ := r.Get(strings.ReplaceAll(tt.name, " ", "_"))
			s, e := op.Runner(context.Background(), tt.args, engine.NewStream(strings.NewReader(tt.input), int64(len(tt.input))), nil)
			if e != nil {
				t.Fatal(e)
			}
			b, e := io.ReadAll(s.Reader)
			if e != nil {
				t.Fatal(e)
			}
			if string(b) != tt.want {
				t.Fatalf("got %q want %q", b, tt.want)
			}
		})
	}
}
