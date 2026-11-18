package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"io"
	"strings"
	"testing"
)

func TestStreamciphersMoreVectors(t *testing.T) {
	r := engine.NewRegistry()
	registerStreamCiphers(r)
	run := func(name string, args []any, input string) (string, error) {
		op, _ := r.Get(strings.ReplaceAll(name, " ", "_"))
		s, e := op.Runner(context.Background(), args, engine.NewStream(strings.NewReader(input), int64(len(input))), nil)
		if e != nil {
			return "", e
		}
		b, e := io.ReadAll(s.Reader)
		return string(b), e
	}
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	vectors := []struct {
		name     string
		args     []any
		in, want string
	}{
		{"ChaCha", []any{toggle(strings.Repeat("00", 32)), toggle(strings.Repeat("00", 12)), 0, "20", "Hex", "Hex"}, strings.Repeat("00", 64), "76b8e0ada0f13d90405d6ae55386bd28bdd219b8a08ded1aa836efcc8b770dc7da41597c5157488d7724e03fb8d84a376a43b8f41518a11cc387b669b2ee6586"},
		{"Salsa20", []any{toggle(strings.Repeat("00", 32)), toggle(strings.Repeat("00", 8)), 0, "20", "Hex", "Hex"}, strings.Repeat("00", 64), "9a97f65b9b4c721b960a672145fca8d4e32e67f9111ea979ce9c4826806aeee63de9c0da2bd7f91ebcb2639bf989c6251b29bf38d39a9bdce7c55f4b2ac12a39"},
		{"Scrypt", []any{toggle(""), 16, 1, 1, 64}, "", "77d6576238657b203b19ca42c18a0497f16b4844e3074ae8dfdffa3fede21442fcd0069ded0948f8326a753a0fc81f17e8d3e0fb2e0d3628cf35e20c38d18906"},
		{"Flask Session Decode", []any{false}, "eyJ1c2VyIjoiYSJ9.AAAAAQ.x", "{\n  \"user\": \"a\"\n}"},
	}
	for _, v := range vectors {
		t.Run(v.name, func(t *testing.T) {
			got, e := run(v.name, v.args, v.in)
			if e != nil || got != v.want {
				t.Fatalf("got %q error %v", got, e)
			}
		})
	}
	for _, pair := range [][2]string{{"Fernet Encrypt", "Fernet Decrypt"}, {"CipherSaber2 Encrypt", "CipherSaber2 Decrypt"}, {"XXTEA Encrypt", "XXTEA Decrypt"}} {
		key := toggle("00112233445566778899aabbccddeeff")
		args := []any{key}
		if pair[0] == "Fernet Encrypt" {
			args = []any{"AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="}
		}
		c, e := run(pair[0], args, "hello world")
		if e != nil {
			t.Fatal(e)
		}
		p, e := run(pair[1], args, c)
		if e != nil || p != "hello world" {
			t.Fatalf("%s: %q %v", pair[0], p, e)
		}
	}
	token, e := run("JWT Sign", []any{"secret", "HS256", "{}"}, `{"sub":"123","iat":1}`)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = run("JWT Verify", []any{"secret"}, token); e != nil {
		t.Fatal(e)
	}
	if _, e = run("JWT Verify", []any{"wrong"}, token); e == nil {
		t.Fatal("accepted bad signature")
	}
	_ = hex.EncodeToString
}

func TestStreamciphersJWTKnownHMAC(t *testing.T) {
	sig, e := streamciphersJWTSignature("HS256", "secret", []byte("abc"), nil, false)
	if e != nil || hex.EncodeToString(sig) != "9946dad4e00e913fc8be8e5d3f7e110a4a9e832f83fb09c345285d78638d8a0e" {
		t.Fatalf("signature %x: %v", sig, e)
	}
}
func TestStreamciphersRabbitVector(t *testing.T) {
	s := streamciphersRabbitInit(make([]byte, 16), nil, true)
	got := hex.EncodeToString(s.block(true))
	if got != "02f74a1c26456bf5ecd6a536f05457b1" {
		t.Fatalf("Rabbit: %s", got)
	}
}
func TestStreamciphersTEAVectors(t *testing.T) {
	for _, v := range []struct {
		x    bool
		want string
	}{{false, "41ea3a0a94baa940"}, {true, "dee9d4d8f7131ed9"}} {
		b := make([]byte, 8)
		streamciphersTEABlock(b, [4]uint32{}, v.x, false)
		if hex.EncodeToString(b) != v.want {
			t.Fatalf("TEA %v: %x", v.x, b)
		}
		streamciphersTEABlock(b, [4]uint32{}, v.x, true)
		if hex.EncodeToString(b) != "0000000000000000" {
			t.Fatalf("decrypt %x", b)
		}
	}
}
