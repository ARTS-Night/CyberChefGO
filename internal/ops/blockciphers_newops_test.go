package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"testing"
)

func TestBlockciphersNewOperations(t *testing.T) {
	reg := engine.NewRegistry()
	registerBlockCiphers(reg)
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	run := func(id string, args []any, in string) string {
		t.Helper()
		op, ok := reg.Get(id)
		if !ok {
			t.Fatal(id)
		}
		s, e := op.Runner(context.Background(), args, engine.FromBytes([]byte(in)), nil)
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(s.Reader)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	for _, v := range []struct{ name, key string }{{"Twofish", "00000000000000000000000000000000"}, {"PRESENT", "00000000000000000000"}} {
		args := []any{toggle(v.key), toggle(""), "ECB", "Hex", "Hex"}
		p := "0001020304050607"
		c := run(v.name+"_Encrypt", args, p)
		if got := run(v.name+"_Decrypt", args, c); got != p {
			t.Fatalf("%s %s", v.name, got)
		}
	}
	key := "000102030405060708090a0b0c0d0e0f"
	args := []any{toggle(key), toggle(key), toggle(""), "Ascon-128", "Append", toggle(""), "Hex", "Hex"}
	c := run("Ascon_Encrypt", args, "")
	if c != "e355159f292911f794cb1432a0103a8a" {
		t.Fatal(c)
	}
	if got := run("Ascon_Decrypt", args, c); got != "" {
		t.Fatal(got)
	}
	kek := "aafd12f659cae63489b479e5076ddec2f06cb58faafd12f659cae63489b479e5"
	args = []any{toggle(kek), toggle("1234567890abcdef"), "Hex", "Hex", "GOST 28147 (1989)", "D-TEST", "CP"}
	plain := "6d145dc993f4019e104280df6fcd8cd8e01e101e4c113d7ec4f469ce6dcd9e49"
	c = run("GOST_Key_Wrap", args, plain)
	if c != "16256f060dd3b3d8734a9fcc9ab4c3d04e777dc5c46a2f4c3e411e3597a5bfc32b41e492" {
		t.Fatal(c)
	}
	if got := run("GOST_Key_Unwrap", args, c); got != plain {
		t.Fatal(got)
	}
}
