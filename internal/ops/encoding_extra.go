package ops

import (
	"context"
	"encoding/base32"
	"fmt"
	"io"
	"math/big"
	"strings"

	"cyberchefgo/internal/engine"
)

func extraAlphabet(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if i+2 < len(s) && s[i] == '\\' && s[i+1] == '-' {
			b.WriteByte('-')
			i++
			continue
		}
		if i+2 < len(s) && s[i+1] == '-' {
			for c := int(s[i]); c <= int(s[i+2]); c++ {
				b.WriteByte(byte(c))
			}
			i += 2
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
func extraValid(a string, n int) error {
	if len(a) != n {
		return fmt.Errorf("alphabet must contain %d characters", n)
	}
	seen := map[byte]bool{}
	for i := range a {
		if seen[a[i]] {
			return fmt.Errorf("duplicate alphabet character")
		}
		seen[a[i]] = true
	}
	return nil
}
func extraFilter(s, a string, remove bool) (string, error) {
	var b strings.Builder
	for i := range s {
		if strings.IndexByte(a, s[i]) < 0 {
			if !remove {
				return "", fmt.Errorf("invalid character %q", s[i])
			}
			continue
		}
		b.WriteByte(s[i])
	}
	return b.String(), nil
}

// big62 is the digit order of math/big.
const big62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

func extraConvert(ctx context.Context, kind string, decode bool, data []byte, args []any) ([]byte, error) {
	defaults := map[string]string{"32": "A-Z2-7=", "45": `0-9A-Z $%*+\-./:`, "58": "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz", "62": "0-9A-Za-z"}
	a := extraAlphabet(engine.ArgString(args, 0, defaults[kind]))
	n := map[string]int{"32": 32, "45": 45, "58": 58, "62": 62}[kind]
	if kind == "32" {
		if len(a) != 32 && len(a) != 33 {
			return nil, fmt.Errorf("invalid Base32 alphabet")
		}
		if err := extraValid(a, len(a)); err != nil {
			return nil, err
		}
		enc := base32.NewEncoding(a[:32])
		if len(a) == 33 {
			enc = enc.WithPadding(rune(a[32]))
		} else {
			enc = enc.WithPadding(base32.NoPadding)
		}
		if !decode {
			return []byte(enc.EncodeToString(data)), nil
		}
		s, err := extraFilter(string(data), a, engine.ArgBool(args, 1, true))
		if err != nil {
			return nil, err
		}
		s = strings.TrimRight(s, a[32:])
		return base32.NewEncoding(a[:32]).WithPadding(base32.NoPadding).DecodeString(s)
	}
	if err := extraValid(a, n); err != nil {
		return nil, err
	}
	if kind == "45" {
		if !decode {
			out := make([]byte, 0, (len(data)*3+1)/2)
			for i := 0; i < len(data); {
				v := int(data[i])
				i++
				two := i < len(data)
				if two {
					v = v*256 + int(data[i])
					i++
				}
				out = append(out, a[v%45], a[(v/45)%45])
				if two {
					out = append(out, a[v/2025])
				}
			}
			return out, nil
		}
		s, err := extraFilter(string(data), a, engine.ArgBool(args, 1, true))
		if err != nil {
			return nil, err
		}
		if len(s)%3 == 1 {
			return nil, fmt.Errorf("invalid Base45 length")
		}
		out := []byte{}
		for i := 0; i < len(s); {
			remain := len(s) - i
			v := strings.IndexByte(a, s[i]) + 45*strings.IndexByte(a, s[i+1])
			i += 2
			if remain >= 3 {
				v += 2025 * strings.IndexByte(a, s[i])
				i++
				if v > 65535 {
					return nil, fmt.Errorf("invalid Base45 group")
				}
				out = append(out, byte(v>>8), byte(v))
			} else {
				if v > 255 {
					return nil, fmt.Errorf("invalid Base45 group")
				}
				out = append(out, byte(v))
			}
		}
		return out, nil
	}
	if !decode {
		x := new(big.Int).SetBytes(data)
		var out []byte
		if kind == "58" {
			for _, v := range data {
				if v != 0 {
					break
				}
				out = append(out, a[0])
			}
		} else if x.Sign() == 0 && len(data) > 0 {
			out = append(out, a[0])
		}
		if x.Sign() > 0 {
			// Text writes the digits 0-9a-zA-Z, much faster than dividing one at a time.
			for _, c := range []byte(x.Text(n)) {
				v := strings.IndexByte(big62, c)
				out = append(out, a[v])
			}
		}
		return out, nil
	}
	remove := kind == "62" || engine.ArgBool(args, 1, true)
	s, err := extraFilter(string(data), a, remove)
	if err != nil {
		return nil, err
	}
	digits := make([]byte, len(s))
	for i := range digits {
		digits[i] = byte(strings.IndexByte(a, s[i]))
	}
	x, err := digitsToBig(ctx, digits, n)
	if err != nil {
		return nil, err
	}
	out := x.Bytes()
	if kind == "58" {
		zeros := 0
		for zeros < len(s) && s[zeros] == a[0] {
			zeros++
		}
		out = append(make([]byte, zeros), out...)
	} else if len(s) > 0 && len(out) == 0 {
		out = []byte{0}
	}
	return out, nil
}
func registerEncodingExtra(reg *engine.Registry) {
	opts32 := []string{"A-Z2-7=", "0-9A-V="}
	opts58 := []string{"123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz", "rpshnaf39wBUDNEGHJKLM4PQRST7VWXYZ2bcdeCg65jkm8oFqi1tuvAxyz"}
	for _, kind := range []string{"32", "45", "58", "62"} {
		for _, decode := range []bool{false, true} {
			prefix := "To"
			if decode {
				prefix = "From"
			}
			name := prefix + " Base" + kind
			def := map[string]string{"32": opts32[0], "45": `0-9A-Z $%*+\-./:`, "58": opts58[0], "62": "0-9A-Za-z"}[kind]
			typ := "string"
			var options []string
			if kind == "32" {
				typ = "editableOption"
				options = opts32
			}
			if kind == "58" {
				typ = "editableOption"
				options = opts58
			}
			ingredients := []engine.Ingredient{{Name: "Alphabet", Type: typ, Value: def, Options: options}}
			if decode && kind != "62" {
				ingredients = append(ingredients, engine.Ingredient{Name: "Remove non-alphabet chars", Type: "boolean", Value: true})
			}
			k, d := kind, decode
			register(reg, engine.Operation{ID: prefix + "_Base" + kind, Name: name, Category: "Data format", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
				return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
					data, err := io.ReadAll(io.LimitReader(r, engine.MaxTextInput+1))
					if err != nil {
						return err
					}
					if len(data) > engine.MaxTextInput {
						return fmt.Errorf("input exceeds 8 MiB materialization limit")
					}
					out, err := extraConvert(ctx, k, d, data, args)
					if err != nil {
						return err
					}
					_, err = w.Write(out)
					return err
				}), nil
			}})
		}
	}
}
