package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestCipherMachinesEnigma(t *testing.T) {
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	op := reg.GetMust("Enigma")
	run := func(input string, args []any) string {
		t.Helper()
		s, err := op.Runner(context.Background(), args, engine.FromString(input), nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(s.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	if got := run("AAAAA", nil); got != "BDZGO" {
		t.Fatalf("canonical vector: %s", got)
	}
	// German Army 1930 manual, https://cryptocellar.org/enigma/e-message-1930.html
	args := []any{"3-rotor", cipherMachinesFourth[0], "A", "A", cipherMachinesRotors[1], "X", "A", cipherMachinesRotors[0], "M", "B", cipherMachinesRotors[2], "V", "L", "AE BJ CM DZ FL GY HX IV KW NR OQ PU ST", "AM FI NV PS TU WZ", false}
	ciphertext := "GCDSEAHUGWTQGRKVLFGXUCALXVYMIGMMNMFDXTGNVHVRMMEVOUYFZSLRHDRRXFJWCFHUHMUNZEFRDISIKBGPMYVXUZ"
	want := "FEINDLIQEINFANTERIEKOLONNEBEOBAQTETXANFANGSUEDAUSGANGBAERWALDEXENDEDREIKMOSTWAERTSNEUSTADT"
	if got := run(ciphertext, args); got != want {
		t.Fatalf("1930 message: %s", got)
	}
	if got := run(want, args); got != ciphertext {
		t.Fatalf("1930 encryption: %s", got)
	}
	if got := run("hello, world!", append(append([]any{}, args[:15]...), false)); len(got) != 13 || !strings.Contains(got, ", ") {
		t.Fatalf("punctuation: %q", got)
	}
}
