package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestCipherMachinesLorenz(t *testing.T) {
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	op := reg.GetMust("Lorenz")
	run := func(s string, a []any) string {
		t.Helper()
		out, err := op.Runner(context.Background(), a, engine.FromString(s), nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(out.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	for _, model := range []string{"SZ40", "SZ42a", "SZ42b"} {
		for _, kt := range []bool{false, true} {
			a := []any{model, "KH Pattern", kt, "Send", "Plaintext", "Plaintext", "5/8/9"}
			plain := strings.Repeat("TEST 123, HELLO WORLD. ", 8)
			cipher := run(plain, a)
			a[3] = "Receive"
			if got := run(cipher, a); got != plain {
				t.Fatalf("%s KT %v: %q", model, kt, got)
			}
		}
	}
	// Published CyberChef / Virtual Colossus SZ42a KH example.
	// https://github.com/gchq/CyberChef/wiki/Lorenz-SZ
	msg := "THIS IS A TEST TRANSMISSION, FROM A LORENZ SZ42 CIPHER ATTACHMENT, USING CYBERCHEF."
	vector := "GWG8NUPFZ4VKAKD8DCCXXWKOL3NFU4BPZVD9ISWPFJFLRVERCRFEZ9CWB5EADOIXPYDMXID949CXD34HXWFDVN5O8S39//AHB"
	if got := run(msg, []any{"SZ42a", "KH Pattern"}); got != vector {
		t.Fatalf("published vector: %s", got)
	}
	// With all lugs inactive the cipher key is zero for every teleprinter code.
	a := []any{"SZ40", "No Pattern", false, "Send", "ITA2", "ITA2", "5/8/9"}
	const ita = "ABCDEFGHIJKLMNOPQRSTUVWXYZ34589/"
	if got := run(ita, a); got != ita {
		t.Fatalf("zero key: %q", got)
	}
	// A fixed active chi-1 lug flips channel one: null (00000) becomes E (10000).
	a = make([]any, 31)
	a[0] = "SZ40"
	a[1] = "Custom"
	a[3] = "Send"
	a[4] = "ITA2"
	a[5] = "ITA2"
	a[6] = "5/8/9"
	for i, n := range cipherMachinesLorenzSizes {
		a[19+i] = strings.Repeat(".", n)
	}
	a[26] = strings.Repeat("x", 41)
	if got := run("////", a); got != "EEEE" {
		t.Fatalf("channel one: %q", got)
	}
}
