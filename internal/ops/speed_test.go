package ops

import (
	"context"
	"errors"
	"math/big"
	"math/rand"
	"strings"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
)

func TestDigitsToBig(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	for _, n := range []int{0, 1, 9, 10, 11, 999, 1000, 1001, 25000} {
		for _, base := range []int{2, 10, 36, 58, 62} {
			digits, want := make([]byte, n), new(big.Int)
			for i := range digits {
				digits[i] = byte(r.Intn(base))
				want.Mul(want, big.NewInt(int64(base))).Add(want, big.NewInt(int64(digits[i])))
			}
			got, err := digitsToBig(context.Background(), digits, base)
			if err != nil || got.Cmp(want) != 0 {
				t.Fatalf("%d digits in base %d: wrong value, %v", n, base, err)
			}
		}
	}
}

// Inputs that once took many seconds to minutes, or gigabytes of memory.
func TestLargeInputsStayFast(t *testing.T) {
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	reg := NewRegistry()
	words := new(strings.Builder)
	for i := range 40000 {
		words.WriteString("w" + big.NewInt(int64(i)).String() + " ")
	}
	big1 := strings.Repeat("1234567890", 100000)
	for _, c := range []struct{ op, input string }{
		{"To_Base58", big1}, {"From_Base58", big1[:200000] + "z"}, {"To_Base62", big1}, {"From_Base62", big1},
		{"From_Base", "1." + big1[:100000]}, {"Text-Integer_Conversion", strings.Repeat("a", 1<<20)},
		{"RAKE", words.String()}, {"To_Quoted_Printable", strings.Repeat("\n", 1<<20)},
		{"Cartesian_Product", strings.Repeat("\n", 1<<20)}, {"Set_Union", strings.Repeat(words.String(), 1) + "\n\n" + words.String()},
		{"Power_Set", strings.Repeat(strings.Repeat("x", 100000)+",", 18)},
		{"Normalise_Unicode", "a" + strings.Repeat("\u0301\u0316", 100000)},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		start := time.Now()
		input := c.input
		if c.op == "Set_Union" {
			input = strings.ReplaceAll(input, " ", ",")
		}
		res, err := engine.Execute(ctx, engine.BakeRequest{Source: engine.Source{Kind: "text", Text: input}, Recipe: []engine.Step{{ID: c.op}}}, reg, temp)
		if res != nil && res.Stream != nil && err == nil {
			var out *engine.SpooledOutput
			if out, err = engine.Spool(ctx, res.Stream, temp, 1024); err == nil {
				_ = temp.Remove(out.Object.ID)
			}
		}
		res.Cleanup()
		cancel()
		if d := time.Since(start); d > 6*time.Second {
			t.Errorf("%s took %v (%v)", c.op, d, err)
		} else {
			t.Logf("%s %v %v", c.op, d.Round(time.Millisecond), err)
		}
	}
}

// Indentation of deeply nested code must be refused, not built.
func TestBeautifyDeepNesting(t *testing.T) {
	deep := strings.Repeat(`{"a":[`, 100000)
	if _, err := codetidyBraces(context.Background(), deep, "    "); !errors.Is(err, engine.ErrLimitExceeded) {
		t.Errorf("error = %v", err)
	}
	xml := strings.Repeat("<a>", 100000) + strings.Repeat("</a>", 100000)
	if _, err := codetidyXMLPretty(context.Background(), []any{"    "}, []byte(xml)); !errors.Is(err, engine.ErrLimitExceeded) {
		t.Errorf("XML error = %v", err)
	}
	if got, err := codetidyBraces(context.Background(), "a{b:c}", "  "); err != nil || got == "" {
		t.Errorf("small input: %q, %v", got, err)
	}
}
