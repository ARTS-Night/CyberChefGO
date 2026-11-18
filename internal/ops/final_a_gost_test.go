package ops

import (
	"encoding/hex"
	"strings"
	"testing"
)

func TestFinalAGOSTMAC(t *testing.T) {
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	key := toggle("ffeeddccbbaa99887766554433221100f0f1f2f3f4f5f6f7f8f9fafbfcfdfeff")
	iv := toggle("")
	message := "92def06b3c130a59db54c704f8189d204a98fb2e67a8024c8912409b17b57e41"
	sign := []any{key, iv, "Hex", "Hex", finalAMagma, "E-TEST", 32}
	got, err := finalATestRun(t, "GOST_Sign", message, sign...)
	if err != nil || got != "154e7210" {
		t.Fatalf("magma: %s %v", got, err)
	}
	verify := []any{key, iv, toggle(got), "Hex", finalAMagma, "E-TEST"}
	got, err = finalATestRun(t, "GOST_Verify", message, verify...)
	if err != nil || got != "The signature matches" {
		t.Fatalf("verify: %s %v", got, err)
	}
	verify[2] = toggle("154e7211")
	got, err = finalATestRun(t, "GOST_Verify", message, verify...)
	if err != nil || got != "The signature does not match" {
		t.Fatalf("mismatch: %s %v", got, err)
	}
	// The key-wrap test vector exercises four GOST 28147 MAC blocks and a nonzero IV.
	key = toggle("aafd12f659cae63489b479e5076ddec2f06cb58faafd12f659cae63489b479e5")
	iv = toggle("1234567890abcdef")
	message = "6d145dc993f4019e104280df6fcd8cd8e01e101e4c113d7ec4f469ce6dcd9e49"
	sign = []any{key, iv, "Hex", "Hex", finalAGOST89, "D-TEST", 32}
	got, err = finalATestRun(t, "GOST_Sign", message, sign...)
	if err != nil || got != "022a90c7" {
		t.Fatalf("28147: %s %v", got, err)
	}
	verify = []any{key, iv, toggle(got), "Hex", finalAGOST89, "D-TEST"}
	got, err = finalATestRun(t, "GOST_Verify", message, verify...)
	if err != nil || got != "The signature matches" {
		t.Fatalf("28147 verify: %s %v", got, err)
	}
	sign[4] = finalAKuz
	_, err = finalATestRun(t, "GOST_Sign", message, sign...)
	if err == nil || !strings.Contains(err.Error(), "not supported") {
		t.Fatalf("kuz: %v", err)
	}
}
func TestFinalAGOSTMACPartialAndRaw(t *testing.T) {
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	key := toggle(strings.Repeat("00", 32))
	iv := toggle("")
	for _, alg := range []string{finalAGOST89, finalAMagma} {
		for _, msg := range []string{"", "a", "12345678", "123456789"} {
			args := []any{key, iv, "Raw", "Raw", alg, "E-TEST", 64}
			mac, err := finalATestRun(t, "GOST_Sign", msg, args...)
			if err != nil || len(mac) != 8 {
				t.Fatalf("%s %q: %x %v", alg, msg, mac, err)
			}
			v := []any{key, iv, toggle(hex.EncodeToString([]byte(mac))), "Raw", alg, "E-TEST"}
			got, err := finalATestRun(t, "GOST_Verify", msg, v...)
			if err != nil || got != "The signature matches" {
				t.Fatalf("%s %q: %s %v", alg, msg, got, err)
			}
		}
	}
}
