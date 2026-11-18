package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestBlockciphersKnownAnswers(t *testing.T) {
	reg := engine.NewRegistry()
	registerBlockCiphers(reg)
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	run := func(id string, args []any, input string) (string, error) {
		t.Helper()
		op, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		out, e := op.Runner(context.Background(), args, engine.FromBytes([]byte(input)), nil)
		if e != nil {
			return "", e
		}
		b, e := io.ReadAll(out.Reader)
		return string(b), e
	}
	args := []any{toggle("0000000000000000"), toggle(""), "ECB", "Hex", "Hex"}
	encrypted, e := run("Blowfish_Encrypt", args, "0000000000000000")
	if e != nil || !strings.HasPrefix(encrypted, "4ef997456198dd78") {
		t.Fatalf("Blowfish: %s %v", encrypted, e)
	}
	plain, e := run("Blowfish_Decrypt", args, encrypted)
	if e != nil || plain != "0000000000000000" {
		t.Fatalf("Blowfish decrypt: %s %v", plain, e)
	}
	wrapArgs := []any{toggle("000102030405060708090a0b0c0d0e0f"), toggle("a6a6a6a6a6a6a6a6"), "Hex", "Hex"}
	want := "1fa68b0a8112b447aef34bd8fb5a7b829d3e862371d2cfe5"
	key := "00112233445566778899aabbccddeeff"
	got, e := run("AES_Key_Wrap", wrapArgs, key)
	if e != nil || got != want {
		t.Fatalf("wrap: %s %v", got, e)
	}
	got, e = run("AES_Key_Unwrap", wrapArgs, want)
	if e != nil || got != key {
		t.Fatalf("unwrap: %s %v", got, e)
	}
	_, e = run("AES_Key_Unwrap", wrapArgs, "00"+want[2:])
	if e == nil {
		t.Fatal("corrupt wrap accepted")
	}
	_, e = run("Blowfish_Decrypt", args, "0000000000000000")
	if e == nil {
		t.Fatal("invalid padding accepted")
	}
}
