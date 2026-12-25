package ops

import (
	"context"
	"io"
	"math/big"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
)

func finalATestRun(t *testing.T, id, input string, args ...any) (string, error) {
	t.Helper()
	reg := engine.NewRegistry()
	registerFinalA(reg)
	op, ok := reg.Get(id)
	if !ok || !op.Supported {
		t.Fatalf("missing %s", id)
	}
	out, err := op.Runner(context.Background(), args, engine.FromString(input), nil)
	if err != nil {
		return "", err
	}
	defer out.Close()
	b, err := io.ReadAll(out.Reader)
	return string(b), err
}
func TestFinalABcrypt(t *testing.T) {
	salt, err := hashesBBcryptEncoding.DecodeString("abcdefghijklmnopqrstuu")
	if err != nil {
		t.Fatal(err)
	}
	got, err := finalABcrypt(context.Background(), nil, salt, 5)
	if err != nil {
		t.Fatal(err)
	}
	want := "$2a$05$abcdefghijklmnopqrstuu0oImNDIy4flhldV9YqunRgBAePKmw7m"
	if got != want || !hashesBBcryptCompare(context.Background(), got, nil) || hashesBBcryptCompare(context.Background(), got, []byte("wrong")) {
		t.Fatalf("unexpected hash %s", got)
	}
	a, err := finalATestRun(t, "Bcrypt", "password", 4)
	if err != nil {
		t.Fatal(err)
	}
	b, err := finalATestRun(t, "Bcrypt", "password", 4)
	if err != nil {
		t.Fatal(err)
	}
	if a == b || !strings.HasPrefix(a, "$2a$04$") || !hashesBBcryptCompare(context.Background(), a, []byte("password")) {
		t.Fatal("invalid randomly salted bcrypt output")
	}
	if _, err = finalATestRun(t, "Bcrypt", "", 3); err == nil {
		t.Fatal("invalid cost accepted")
	}
}
func TestFinalAROR13(t *testing.T) {
	for _, v := range []struct{ input, want string }{{"", "00000000"}, {"A", "00000041"}, {"LoadLibraryA", "ec0e4e8e"}} {
		got, err := finalATestRun(t, "ROR13", v.input)
		if err != nil || got != v.want {
			t.Fatalf("%q: %s %v", v.input, got, err)
		}
	}
}
func TestFinalAPrimes(t *testing.T) {
	for _, v := range []struct {
		format string
		base   int
	}{{"Decimal", 10}, {"Hex", 16}} {
		got, err := finalATestRun(t, "Pseudo-Random_Prime_Generator", "ignored", 3, 32, v.format)
		if err != nil {
			t.Fatal(err)
		}
		parts := strings.Split(got, "\n")
		if len(parts) != 3 {
			t.Fatal(got)
		}
		for _, s := range parts {
			p, ok := new(big.Int).SetString(s, v.base)
			if !ok || p.BitLen() != 32 || !p.ProbablyPrime(32) {
				t.Fatalf("invalid prime %q", s)
			}
		}
	}
	if _, err := finalATestRun(t, "Pseudo-Random_Prime_Generator", "", 1, 1, "Decimal"); err == nil {
		t.Fatal("invalid size accepted")
	}
}
