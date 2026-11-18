package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"io"
	"strings"
	"testing"
)

func TestSymmetricKnownAnswers(t *testing.T) {
	reg := engine.NewRegistry()
	registerSymmetricExtra(reg)
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	run := func(id string, args []any, input string) string {
		t.Helper()
		op, ok := reg.Get(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		out, e := op.Runner(context.Background(), args, engine.FromBytes([]byte(input)), nil)
		if e != nil {
			t.Fatal(e)
		}
		b, e := io.ReadAll(out.Reader)
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	key := toggle("000102030405060708090a0b0c0d0e0f")
	empty := toggle("")
	plain := "00112233445566778899aabbccddeeff"
	want := "69c4e0d86a7b0430d8cdb78070b4c55a"
	args := []any{key, empty, "ECB/NoPadding", "Hex", "Hex"}
	if got := run("AES_Encrypt", args, plain); got != want {
		t.Fatal(got)
	}
	if got := run("AES_Decrypt", args, want); got != plain {
		t.Fatal(got)
	}
	for _, tc := range []struct{ id, key string }{{"DES", "133457799bbcdff1"}, {"Triple_DES", "133457799bbcdff1133457799bbcdff1133457799bbcdff1"}} {
		a := []any{toggle(tc.key), empty, "ECB", "Hex", "Hex"}
		ciphertext := run(tc.id+"_Encrypt", a, "0123456789abcdef")
		if !strings.HasPrefix(ciphertext, "85e813540f0ab405") {
			t.Fatal(ciphertext)
		}
		if got := run(tc.id+"_Decrypt", a, ciphertext); got != "0123456789abcdef" {
			t.Fatal(got)
		}
	}
	pass := map[string]any{"option": "UTF8", "string": "password"}
	salt := map[string]any{"option": "UTF8", "string": "salt"}
	if got := run("Derive_PBKDF2_key", []any{pass, 160, 1, "SHA1", salt}, ""); got != "0c60c80f961f0e71f3a9b524af6012062fe037a6" {
		t.Fatal(got)
	}
	if got := run("Derive_EVP_key", []any{pass, 128, 1, "MD5", empty}, ""); got != "5f4dcc3b5aa765d61d8327deb882cf99" {
		t.Fatal(got)
	}
	ikm, _ := hex.DecodeString(strings.Repeat("0b", 22))
	if got := run("Derive_HKDF_key", []any{toggle("000102030405060708090a0b0c"), toggle("f0f1f2f3f4f5f6f7f8f9"), "SHA256", "with salt", 42}, string(ikm)); got != "3cb25f25faacd57a90434f64d0362f2a2d2d0a90cf1a5a4c5db02d56ecc4c5bf34007208d5b887185865" {
		t.Fatal(got)
	}
}
