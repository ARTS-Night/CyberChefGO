package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"fmt"
	"strings"
)

func streamciphersRegisterXORBrute(r *engine.Registry) {
	streamciphersReg(r, "XOR Brute Force", []engine.Ingredient{{Name: "Key length", Type: "number", Value: 1}, {Name: "Sample length", Type: "number", Value: 100}, {Name: "Sample offset", Type: "number", Value: 0}, streamciphersOpt("Scheme", []string{"Standard", "Input differential", "Output differential"}), {Name: "Null preserving", Type: "boolean", Value: false}, {Name: "Print key", Type: "boolean", Value: true}, {Name: "Output as hex", Type: "boolean", Value: false}, {Name: "Crib (known plaintext string)", Type: "binaryString", Value: ""}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		n, l, off := engine.ArgInt(a, 0, 1), engine.ArgInt(a, 1, 100), engine.ArgInt(a, 2, 0)
		if n < 1 || n > 2 || l < 0 || off < 0 {
			return nil, fmt.Errorf("invalid key length or sample")
		}
		if off > len(b) {
			off = len(b)
		}
		b = b[off:]
		if l < len(b) {
			b = b[:l]
		}
		scheme := engine.ArgString(a, 3, "Standard")
		if scheme != "Standard" && scheme != "Input differential" && scheme != "Output differential" {
			return nil, fmt.Errorf("invalid scheme")
		}
		preserve := engine.ArgBool(a, 4, false)
		printKey := engine.ArgBool(a, 5, true)
		asHex := engine.ArgBool(a, 6, false)
		crib := strings.ToLower(engine.ArgString(a, 7, ""))
		var out strings.Builder
		count := 1 << (8 * n)
		for v := 1; v < count; v++ {
			if v%256 == 0 {
				if e := ctx.Err(); e != nil {
					return nil, e
				}
			}
			key := []byte{byte(v)}
			if n == 2 {
				key = []byte{byte(v >> 8), byte(v)}
			}
			plain := make([]byte, len(b))
			for i, x := range b {
				k := key[i%n]
				p := x ^ k
				if preserve && (x == 0 || x == k) {
					p = x
				} else if scheme == "Input differential" {
					key[i%n] = x
				} else if scheme == "Output differential" {
					key[i%n] = p
				}
				plain[i] = p
			}
			text := strings.ToValidUTF8(string(plain), "�")
			if crib != "" && !strings.Contains(strings.ToLower(text), crib) {
				continue
			}
			if out.Len() > 0 {
				out.WriteByte('\n')
			}
			if printKey {
				fmt.Fprintf(&out, "Key = %0*x: ", n*2, v)
			}
			if asHex {
				out.WriteString(hex.EncodeToString(plain))
			} else {
				for _, ch := range text {
					if ch >= 9 && ch <= 16 {
						ch += 0xe000
					}
					out.WriteRune(ch)
				}
			}
			if out.Len() > engine.MaxTextInput {
				return nil, engine.ErrLimitExceeded
			}
		}
		return []byte(out.String()), nil
	})
}
