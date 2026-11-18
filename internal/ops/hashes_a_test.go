package ops

import (
	"context"
	"io"
	"testing"

	"cyberchefgo/internal/engine"
)

func TestHashesARegistrySupported(t *testing.T) {
	reg := NewRegistry()
	for _, id := range []string{
		"MD2", "MD4", "MD6", "SHA0", "SHA3", "SM3", "Keccak", "Shake",
		"RIPEMD", "HAS-160", "Whirlpool", "GOST_Hash",
		"BLAKE2b", "BLAKE2s", "BLAKE3",
	} {
		op, ok := reg.Get(id)
		if !ok || !op.Supported {
			t.Errorf("operation %s is not supported", id)
		}
	}
	for _, id := range []string{"Snefru", "Streebog"} {
		if op, ok := reg.Get(id); ok && op.Supported {
			t.Errorf("operation %s must remain unsupported", id)
		}
	}
}

func TestHashesARegistryKAT(t *testing.T) {
	reg := NewRegistry()
	tests := []struct {
		id, input, want string
		args            []any
	}{
		{"MD2", "abc", "da853b0d3f88d99b30283a69e6ded6bb", nil},
		{"MD4", "abc", "a448017aaf21d8525fc10ae87aa6729d", nil},
		{"SHA3", "abc", "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532", []any{"256"}},
		{"Keccak", "abc", "4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45", []any{"256"}},
		{"SM3", "abc", "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0", nil},
		{"RIPEMD", "abc", "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc", []any{"160"}},
		{"BLAKE2b", "abc", "bddd813c634239723171ef3fee98579b94964e3bb1cb3e427262c8c068d52319", []any{"256"}},
		{"BLAKE2s", "abc", "508c5e8c327c14e2e1a72ba34eeb452f37458b209ed63a294d999b4c86675982", nil},
		{"GOST_Hash", "", "1fa7015b90234782c26a2ef51b3a49976929893cc7fce97465f7628d945ba6ed", nil},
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
