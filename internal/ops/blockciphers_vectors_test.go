package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"io"
	"strings"
	"testing"
)

// RFC 2268 section 5 and GB/T 32907-2016 example 1.
func TestBlockciphersRC2SM4Vectors(t *testing.T) {
	parse := func(s string) []byte {
		b, e := hex.DecodeString(s)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	for _, v := range []struct {
		key, plain, cipher string
		bits               int
	}{{"0000000000000000", "0000000000000000", "ebb773f993278eff", 63}, {"88bca90e90875a7f0f79c384627bafb2", "0000000000000000", "2269552ab0f85ca6", 128}} {
		c, e := blockciphersNewRC2(parse(v.key), v.bits)
		if e != nil {
			t.Fatal(e)
		}
		out := make([]byte, 8)
		c.Encrypt(out, parse(v.plain))
		if !bytes.Equal(out, parse(v.cipher)) {
			t.Fatalf("RC2: %x", out)
		}
		c.Decrypt(out, out)
		if !bytes.Equal(out, parse(v.plain)) {
			t.Fatalf("RC2 decrypt: %x", out)
		}
	}
	key := parse("0123456789abcdeffedcba9876543210")
	c, e := blockciphersNewSM4(key)
	if e != nil {
		t.Fatal(e)
	}
	out := make([]byte, 16)
	c.Encrypt(out, key)
	if !bytes.Equal(out, parse("681edf34d206965e86b3e94f536e4246")) {
		t.Fatalf("SM4: %x", out)
	}
	c.Decrypt(out, out)
	if !bytes.Equal(out, key) {
		t.Fatalf("SM4 decrypt: %x", out)
	}
}
func TestBlockciphersLS47Example(t *testing.T) {
	// Published worked example in the LS47 author's description.
	board := []byte("ef_abcd" + "lmghijk" + "()/:?!'" + "stnopqr" + "z.uvwxy" + "5601234" + "+*789,-")
	out, err := blockciphersLSCrypt(context.Background(), board, []byte("y"), false)
	if err != nil || string(out) != "w" {
		t.Fatalf("LS47: %q %v", out, err)
	}
	out, err = blockciphersLSCrypt(context.Background(), board, []byte("w"), true)
	if err != nil || string(out) != "y" {
		t.Fatalf("LS47 decrypt: %q %v", out, err)
	}
}
func TestBlockciphersOperationVectors(t *testing.T) {
	reg := engine.NewRegistry()
	registerBlockCiphers(reg)
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	run := func(id string, args []any, input string) (string, error) {
		op, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		stream, err := op.Runner(context.Background(), args, engine.FromBytes([]byte(input)), nil)
		if err != nil {
			return "", err
		}
		b, err := io.ReadAll(stream.Reader)
		return string(b), err
	}
	key := toggle("88bca90e90875a7f0f79c384627bafb2")
	args := []any{key, toggle(""), "Hex", "Hex"}
	got, err := run("RC2_Encrypt", args, "0000000000000000")
	if err != nil || !strings.HasPrefix(got, "2269552ab0f85ca6") {
		t.Fatalf("RC2 operation: %s %v", got, err)
	}
	plain, err := run("RC2_Decrypt", args, got)
	if err != nil || plain != "0000000000000000" {
		t.Fatalf("RC2 operation decrypt: %s %v", plain, err)
	}
	smkey := toggle("0123456789abcdeffedcba9876543210")
	smargs := []any{smkey, toggle(""), "ECB/NoPadding", "Hex", "Hex"}
	plain, err = run("SM4_Decrypt", smargs, "681edf34d206965e86b3e94f536e4246")
	if err != nil || plain != "0123456789abcdeffedcba9876543210" {
		t.Fatalf("SM4 operation decrypt: %s %v", plain, err)
	}
	enc, err := run("LS47_Encrypt", []any{"password", 0, "sign"}, "hello")
	if err != nil {
		t.Fatal(err)
	}
	plain, err = run("LS47_Decrypt", []any{"password", 0}, enc)
	if err != nil || plain != "hello---sign" {
		t.Fatalf("LS47 operation decrypt: %s %v", plain, err)
	}
}
