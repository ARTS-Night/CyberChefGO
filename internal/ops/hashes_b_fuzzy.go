package ops

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

const hashesBB64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"

// hashesBSSDeepFNV implements the 32-bit FNV-1 variant used by ssdeep.js.
func hashesBSSDeepFNV(h uint32, c byte) uint32 {
	return (h * 16777619) ^ uint32(c)
}

type hashesBRoll struct {
	window [7]uint32
	h1     uint32
	h2     uint32
	h3     uint32
	n      uint32
}

func (r *hashesBRoll) update(c byte) {
	v := uint32(c)
	r.h2 += -r.h1
	r.h2 += 7 * v
	r.h1 += v
	old := r.window[r.n%7]
	r.h1 -= old
	r.window[r.n%7] = v
	r.n++
	r.h3 = (r.h3 << 5) ^ v
}

func (r *hashesBRoll) sum() uint32 {
	return r.h1 + r.h2 + r.h3
}

func hashesBSSDeepPiecewise(data []byte, trigger uint32) [3]string {
	sig := [3]string{"", "", strconv.FormatUint(uint64(trigger), 10)}
	if len(data) == 0 {
		return sig
	}
	var h1, h2 uint32 = 671226215, 671226215
	var rh hashesBRoll
	for _, c := range data {
		h1 = hashesBSSDeepFNV(h1, c)
		h2 = hashesBSSDeepFNV(h2, c)
		rh.update(c)
		if len(sig[0]) < 63 && rh.sum()%trigger == trigger-1 {
			sig[0] += string(hashesBB64[h1&63])
			h1 = 671226215
		}
		if len(sig[1]) < 31 && rh.sum()%(trigger*2) == (trigger*2)-1 {
			sig[1] += string(hashesBB64[h2&63])
			h2 = 671226215
		}
	}
	sig[0] += string(hashesBB64[h1&63])
	sig[1] += string(hashesBB64[h2&63])
	return sig
}

// hashesBSSDeep implements ssdeep.js digest for a byte sequence.
func hashesBSSDeep(data []byte) string {
	bi := 3
	for bi*64 < len(data) {
		bi *= 2
	}
	var sig [3]string
	for {
		sig = hashesBSSDeepPiecewise(data, uint32(bi))
		bi /= 2
		if bi <= 3 || len(sig[0]) >= 32 {
			break
		}
	}
	return sig[2] + ":" + sig[0] + ":" + sig[1]
}

// hashesBCTPHFNV emulates JS float64 multiplication mod 2^32 used by ctph.js.
func hashesBCTPHFNV(base uint32, b byte) uint32 {
	prod := float64(base) * 0x01000193
	low := math.Mod(prod, 4294967296)
	if low < 0 {
		low += 4294967296
	}
	return uint32(low) ^ uint32(b)
}

func hashesBCTPHPiecewise(data []byte, trigger uint32) [2]string {
	var sig [2]string
	var h1, h2 uint32 = 0x28021967, 0x28021967
	var rh hashesBRoll
	for i, c := range data {
		h1 = hashesBCTPHFNV(h1, c)
		h2 = hashesBCTPHFNV(h2, c)
		rh.update(c)
		if i == len(data)-1 || rh.sum()%trigger == trigger-1 {
			sig[0] += string(hashesBB64[h1&63])
			h1 = 0x28021967
		}
		if i == len(data)-1 || rh.sum()%(trigger*2) == (trigger*2)-1 {
			sig[1] += string(hashesBB64[h2&63])
			h2 = 0x28021967
		}
	}
	return sig
}

// hashesBCTPH implements ctph.js digest for a byte sequence.
func hashesBCTPH(data []byte) string {
	minb := 3
	bi := minb
	if len(data) > 0 {
		bi += int(math.Ceil(math.Log(float64(len(data))/(64*float64(minb))) / math.Log(2)))
	}
	if bi < minb {
		bi = minb
	}
	trigger := uint32(minb << bi)
	sig := hashesBCTPHPiecewise(data, trigger)
	for bi > 0 && len(sig[0]) < 32 {
		bi--
		trigger = uint32(minb << bi)
		sig = hashesBCTPHPiecewise(data, trigger)
	}
	return string(hashesBB64[bi]) + ":" + sig[0] + ":" + sig[1]
}

// hashesBLevenshtein returns the edit distance between two strings.
func hashesBLevenshtein(s1, s2 string) int {
	if s1 == s2 {
		return 0
	}
	if len(s1) == 0 {
		return len(s2)
	}
	if len(s2) == 0 {
		return len(s1)
	}
	a, b := []rune(s1), []rune(s2)
	prev := make([]int, len(b)+1)
	for i := range prev {
		prev[i] = i
	}
	for i := 0; i < len(a); i++ {
		next := i + 1
		for j := 0; j < len(b); j++ {
			cur := next
			cost := 0
			if a[i] != b[j] {
				cost = 1
			}
			next = prev[j] + cost
			if ins := cur + 1; next > ins {
				next = ins
			}
			if del := prev[j+1] + 1; next > del {
				next = del
			}
			prev[j] = cur
		}
		prev[len(b)] = next
	}
	return prev[len(b)]
}

func hashesBMatchScore(s1, s2 string) float64 {
	maxLen := len(s1)
	if len(s2) > maxLen {
		maxLen = len(s2)
	}
	if maxLen == 0 {
		return 100
	}
	e := hashesBLevenshtein(s1, s2)
	return (1 - float64(e)/float64(maxLen)) * 100
}

func hashesBFormatScore(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func hashesBFuzzySimilarity(d1, d2 string) float64 {
	b1, b2 := strings.IndexByte(hashesBB64, d1[0]), strings.IndexByte(hashesBB64, d2[0])
	if b1 > b2 {
		b1, b2 = b2, b1
		d1, d2 = d2, d1
	}
	if absInt(b1-b2) > 1 {
		return 0
	}
	p1, p2 := strings.Split(d1, ":"), strings.Split(d2, ":")
	if len(p1) < 3 || len(p2) < 3 {
		return 0
	}
	if b1 == b2 {
		return hashesBMatchScore(p1[1], p2[1])
	}
	return hashesBMatchScore(p1[2], p2[1])
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func hashesBDelimiter(name string) string {
	switch name {
	case "CRLF":
		return "\r\n"
	case "Space":
		return " "
	case "Comma":
		return ","
	default: // Line feed
		return "\n"
	}
}

func registerHashesBFuzzy(reg *engine.Registry) {
	for _, op := range []struct {
		id, name string
		fn       func([]byte) string
	}{
		{"SSDEEP", "SSDEEP", hashesBSSDeep},
		{"CTPH", "CTPH", hashesBCTPH},
	} {
		op := op
		register(reg, engine.Operation{
			ID: op.id, Name: op.name, Category: "Hashing",
			Description: "Context triggered piecewise (fuzzy) hashing.",
			Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
			Ingredients: []engine.Ingredient{},
			Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
				return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
					return []byte(op.fn(data)), nil
				})
			},
		})
	}

	for _, op := range []struct {
		id, name string
		fn       func(string, string) float64
	}{
		{"Compare_SSDEEP_hashes", "Compare SSDEEP hashes", hashesBFuzzySimilarity},
		{"Compare_CTPH_hashes", "Compare CTPH hashes", hashesBFuzzySimilarity},
	} {
		op := op
		register(reg, engine.Operation{
			ID: op.id, Name: op.name, Category: "Hashing",
			Description: "Compares two fuzzy hashes to determine their similarity on a scale of 0 to 100.",
			Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
			Ingredients: []engine.Ingredient{
				{Name: "Delimiter", Type: "option", Value: "Line feed", Options: []string{"Line feed", "CRLF", "Space", "Comma"}},
			},
			Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
				delim := hashesBDelimiter(engine.ArgString(args, 0, "Line feed"))
				return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
					samples := strings.Split(strings.TrimSuffix(string(data), "\n"), delim)
					if len(samples) != 2 {
						return nil, fmt.Errorf("incorrect number of samples")
					}
					if samples[0] == "" || samples[1] == "" {
						return nil, fmt.Errorf("incorrect number of samples")
					}
					return []byte(hashesBFormatScore(op.fn(samples[0], samples[1]))), nil
				})
			},
		})
	}
}
