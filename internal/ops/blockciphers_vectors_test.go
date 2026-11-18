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
func TestBlockciphersRC6Vectors(t *testing.T) {
	// draft-krovetz-rc6-rc5-vectors-00, section 3.
	for _, v := range []struct {
		w, r             int
		key, plain, want string
	}{{8, 12, "00010203", "00010203", "aefc4612"}, {16, 16, "0001020304050607", "0001020304050607", "2ff0b68eaeffad5b"}, {32, 20, "000102030405060708090a0b0c0d0e0f", "000102030405060708090a0b0c0d0e0f", "3a96f9c7f6755cfe46f00e3dcd5d2a3c"}, {24, 4, "", "000102030405060708090a0b", "0177982579be2ee3303269b9"}} {
		key, _ := hex.DecodeString(v.key)
		plain, _ := hex.DecodeString(v.plain)
		c, e := blockciphersNewRC6(key, v.w, v.r)
		if e != nil {
			t.Fatal(e)
		}
		out := make([]byte, len(plain))
		c.Encrypt(out, plain)
		if hex.EncodeToString(out) != v.want {
			t.Fatalf("RC6 w=%d: %x", v.w, out)
		}
		c.Decrypt(out, out)
		if !bytes.Equal(out, plain) {
			t.Fatalf("RC6 w=%d decrypt: %x", v.w, out)
		}
	}
}
func TestBlockciphersBlowfishVectors(t *testing.T) {
	// Schneier's published Blowfish test set.
	for _, v := range []struct{ key, plain, want string }{{"0000000000000000", "0000000000000000", "4ef997456198dd78"}, {"ffffffffffffffff", "ffffffffffffffff", "51866fd5b85ecb8a"}, {"3000000000000000", "1000000000000001", "7d856f9a613063f2"}} {
		key, _ := hex.DecodeString(v.key)
		plain, _ := hex.DecodeString(v.plain)
		c, err := blockciphersNewBlowfish(key)
		if err != nil {
			t.Fatal(err)
		}
		out := make([]byte, 8)
		c.Encrypt(out, plain)
		if hex.EncodeToString(out) != v.want {
			t.Fatalf("Blowfish: %x", out)
		}
		c.Decrypt(out, out)
		if !bytes.Equal(out, plain) {
			t.Fatalf("Blowfish decrypt: %x", out)
		}
	}
}
func TestBlockciphersRC6Operation(t *testing.T) {
	reg := engine.NewRegistry()
	registerBlockCiphers(reg)
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	args := []any{toggle("000102030405060708090a0b0c0d0e0f"), toggle(""), "ECB", "Hex", "Hex", "NO", 32, 20}
	run := func(id, input string) string {
		op, _ := reg.Get(id)
		s, e := op.Runner(context.Background(), args, engine.FromBytes([]byte(input)), nil)
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(s.Reader)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	in := "000102030405060708090a0b0c0d0e0f"
	out := run("RC6_Encrypt", in)
	if out != "3a96f9c7f6755cfe46f00e3dcd5d2a3c" {
		t.Fatal(out)
	}
	if got := run("RC6_Decrypt", out); got != in {
		t.Fatal(got)
	}
}
