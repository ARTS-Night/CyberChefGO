package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestCipherMachinesTypex(t *testing.T) {
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	op := reg.GetMust("Typex")
	run := func(s string, args []any) string {
		t.Helper()
		out, err := op.Runner(context.Background(), args, engine.FromString(s), nil)
		if err != nil {
			t.Fatal(err)
		}
		b, err := io.ReadAll(out.Reader)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// Reciprocity and absence of self encipherment follow from the reflector;
	// a long input exercises rotor turnovers and the two stationary rotors.
	plain := strings.Repeat("THEQUICKBROWNFOXJUMPSOVERTHELAZYDOG", 20)
	cipher := strings.ReplaceAll(run(plain, nil), " ", "")
	if len(cipher) != len(plain) {
		t.Fatal("wrong length")
	}
	for i := range plain {
		if plain[i] == cipher[i] {
			t.Fatalf("self encipherment at %d", i)
		}
	}
	if got := strings.ReplaceAll(run(cipher, nil), " ", ""); got != plain {
		t.Fatal("reciprocity failure")
	}
	args := make([]any, 24)
	for i := 0; i < 5; i++ {
		args[4*i] = cipherMachinesTypexRotors[i]
		args[4*i+1] = i%2 == 0
		args[4*i+2] = "B"
		args[4*i+3] = "M"
	}
	args[20] = cipherMachinesTypexReflector
	args[21] = "ZYXWVUTSRQPONMLKJIHGFEDCBA"
	args[22] = "None"
	args[23] = false
	cipher = run(plain, args)
	if got := run(cipher, args); got != plain {
		t.Fatal("reversed rotors and plugboard reciprocity failure")
	}
	args[22] = "Encrypt"
	cipher = run("TEST 123, OK", args)
	args[22] = "Decrypt"
	if got := run(cipher, args); got != "TEST 123, OK" {
		t.Fatalf("keyboard round trip: %q", got)
	}
}
