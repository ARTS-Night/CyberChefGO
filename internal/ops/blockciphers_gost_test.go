package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"io"
	"testing"
)

func TestBlockciphersMagmaRFC8891(t *testing.T) {
	key, _ := hex.DecodeString("ffeeddccbbaa99887766554433221100f0f1f2f3f4f5f6f7f8f9fafbfcfdfeff")
	plain, _ := hex.DecodeString("fedcba9876543210")
	want, _ := hex.DecodeString("4ee901e5c2d8ca3d")
	c, err := blockciphersNewMagma(key)
	if err != nil {
		t.Fatal(err)
	}
	out := make([]byte, 8)
	c.Encrypt(out, plain)
	if !bytes.Equal(out, want) {
		t.Fatalf("encrypt: %x", out)
	}
	c.Decrypt(out, out)
	if !bytes.Equal(out, plain) {
		t.Fatalf("decrypt: %x", out)
	}
}

func TestBlockciphersMagmaOperation(t *testing.T) {
	reg := engine.NewRegistry()
	registerBlockCiphers(reg)
	key := map[string]any{"option": "Hex", "string": "ffeeddccbbaa99887766554433221100f0f1f2f3f4f5f6f7f8f9fafbfcfdfeff"}
	args := []any{key, map[string]any{"option": "Hex", "string": ""}, "Hex", "Hex", "GOST R 34.12 (Magma, 2015)", "E-TEST", "ECB", "NO", "NO"}
	run := func(id, input string) string {
		t.Helper()
		op, ok := reg.Get(id)
		if !ok {
			t.Fatal(id)
		}
		s, err := op.Runner(context.Background(), args, engine.FromBytes([]byte(input)), nil)
		if err != nil {
			t.Fatal(err)
		}
		out, err := io.ReadAll(s.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(out)
	}
	if got := run("GOST_Encrypt", "fedcba9876543210"); got != "4ee901e5c2d8ca3d" {
		t.Fatal(got)
	}
	if got := run("GOST_Decrypt", "4ee901e5c2d8ca3d"); got != "fedcba9876543210" {
		t.Fatal(got)
	}
}
