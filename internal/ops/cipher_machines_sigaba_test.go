package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestCipherMachinesSIGABA(t *testing.T) {
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	op := reg.GetMust("SIGABA")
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
	args := make([]any, 41)
	for i := 0; i < 10; i++ {
		args[i*3] = cipherMachinesSigabaCR[i]
		args[i*3+1] = i%2 == 0
		args[i*3+2] = string(byte('A' + i))
	}
	for i := 0; i < 5; i++ {
		args[30+2*i] = cipherMachinesSigabaIndex[i]
		args[31+2*i] = string(byte('0' + i))
	}
	args[40] = "Encrypt"
	plain := strings.Repeat("THE QUICK BROWN FOX ", 80)
	encrypted := run(plain, args)
	args[40] = "Decrypt"
	if got := run(encrypted, args); got != plain {
		t.Fatal("round trip failed")
	}
	for i := 0; i < 10; i++ {
		args[3*i] = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	for i := 0; i < 5; i++ {
		args[30+2*i] = "0123456789"
	}
	args[40] = "Encrypt"
	if got := run("AZ Z", args); got != "AXZX" {
		t.Fatalf("identity rotors: %q", got)
	}
	args[40] = "Decrypt"
	if got := run("AXZX", args); got != "AX X" {
		t.Fatalf("identity decrypt: %q", got)
	}
}

func TestCipherMachinesSIGABAPublished(t *testing.T) {
	args := []any{"BHKWECJDOVAYLFMITUGXRNSPZQ", true, "G", "CDTAKGQOZXLVJYHSWMIBPRUNEF", false, "L", "WAXHJZMBVDPOLTUYRCQFNSGKEI", false, "I", "HUSCWIMJQXDALVGBFTOYZKRPNE", false, "T", "RTLSMNKXFVWQUZGCHEJBYDAIPO", false, "B", "GHAQBRJWDMNZTSKLOUXYPFIECV", false, "N", "VFLGEMTCXZIQDYAKRPBONHWSUJ", true, "Q", "ZQCAYHRJNXPFLKIOTBUSVWMGDE", false, "B", "EZVSWPCTULGAOFDJNBIYMXKQHR", false, "J", "ELKSGDXMVYJUZNCAROQBPWHITF", false, "R", "3891625740", "3", "6297135408", "1", "2389715064", "8", "9264351708", "6", "9573086142", "6", "Encrypt"}
	reg := engine.NewRegistry()
	registerCipherMachines(reg)
	out, err := reg.GetMust("SIGABA").Runner(context.Background(), args, engine.FromString("HELLO WORLD TESTING THE SIGABA MACHINE"), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(out.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "ULBECJCZJBJFVUDWAVRGRBMPSQHOTTNVQEESKN" {
		t.Fatalf("published vector: %s", b)
	}
}
