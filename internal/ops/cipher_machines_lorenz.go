package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"io"
	"strings"
)

var cipherMachinesLorenzSizes = [12]int{43, 47, 51, 53, 59, 37, 61, 41, 31, 29, 26, 23}
var cipherMachinesLorenzNames = [12]string{"Ψ1", "Ψ2", "Ψ3", "Ψ4", "Ψ5", "Μ37", "Μ61", "Χ1", "Χ2", "Χ3", "Χ4", "Χ5"}

// ITA2 codewords in channel order, including null, CR, LF and shifts.
const cipherMachinesLorenzAlphabet = "/T3O9HNM4LRGIPCVEZDBSYFXAWJ5UQK8"

func registerCipherMachinesLorenz(reg *engine.Registry) {
	opts := func(name string, values ...string) engine.Ingredient {
		return engine.Ingredient{Name: name, Type: "option", Value: values[0], Options: values}
	}
	ing := []engine.Ingredient{opts("Model", "SZ40", "SZ42a", "SZ42b"), {Name: "Wheel Pattern", Type: "argSelector", Value: "KH Pattern", Options: []string{"KH Pattern", "ZMUG Pattern", "BREAM Pattern", "No Pattern", "Custom"}}, {Name: "KT-Schalter", Type: "boolean", Value: false}, {Name: "Mode", Type: "argSelector", Value: "Send", Options: []string{"Send", "Receive"}}, opts("Input Type", "Plaintext", "ITA2"), opts("Output Type", "Plaintext", "ITA2"), opts("ITA2 Format", "5/8/9", "+/-/.")}
	kh := cipherMachinesLorenzPatterns["KH Pattern"]
	for i, n := range cipherMachinesLorenzNames {
		ing = append(ing, engine.Ingredient{Name: fmt.Sprintf("%s start (1-%d)", n, cipherMachinesLorenzSizes[i]), Type: "number", Value: 1})
	}
	for i, n := range cipherMachinesLorenzNames {
		ing = append(ing, engine.Ingredient{Name: fmt.Sprintf("%s lugs (%d)", n, cipherMachinesLorenzSizes[i]), Type: "string", Value: kh[i]})
	}
	register(reg, engine.Operation{ID: "Lorenz", Name: "Lorenz", Category: "Encryption / Encoding", Description: "Lorenz SZ40 and SZ42 teleprinter cipher attachment.", Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		model := engine.ArgString(args, 0, "SZ40")
		pattern := engine.ArgString(args, 1, "KH Pattern")
		kt := engine.ArgBool(args, 2, false)
		mode := engine.ArgString(args, 3, "Send")
		inType := engine.ArgString(args, 4, "Plaintext")
		outType := engine.ArgString(args, 5, "Plaintext")
		format := engine.ArgString(args, 6, "5/8/9")
		if model != "SZ40" && model != "SZ42a" && model != "SZ42b" {
			return nil, fmt.Errorf("invalid Lorenz model")
		}
		if mode != "Send" && mode != "Receive" {
			return nil, fmt.Errorf("invalid mode")
		}
		if (inType != "Plaintext" && inType != "ITA2") || (outType != "Plaintext" && outType != "ITA2") || (format != "5/8/9" && format != "+/-/.") {
			return nil, fmt.Errorf("invalid teleprinter format")
		}
		wheels, ok := cipherMachinesLorenzPatterns[pattern]
		if pattern == "No Pattern" {
			for i, n := range cipherMachinesLorenzSizes {
				wheels[i] = strings.Repeat(".", n)
			}
			ok = true
		}
		if pattern == "Custom" {
			wheels = kh
			for i := range wheels {
				wheels[i] = strings.ToLower(engine.ArgString(args, 19+i, kh[i]))
			}
			ok = true
		}
		if !ok {
			return nil, fmt.Errorf("invalid wheel pattern")
		}
		var pos [12]int
		for i, n := range cipherMachinesLorenzSizes {
			if len(wheels[i]) != n || strings.Trim(wheels[i], ".x") != "" {
				return nil, fmt.Errorf("invalid %s lugs", cipherMachinesLorenzNames[i])
			}
			pos[i] = engine.ArgInt(args, 7+i, 1) - 1
			if pos[i] < 0 || pos[i] >= n {
				return nil, fmt.Errorf("invalid %s start", cipherMachinesLorenzNames[i])
			}
		}
		return engine.PipeTransform(ctx, in, func(src io.Reader, dst io.Writer) error {
			data, err := io.ReadAll(io.LimitReader(src, engine.MaxTextInput+1))
			if err != nil {
				return err
			}
			if len(data) > engine.MaxTextInput {
				return engine.ErrLimitExceeded
			}
			input := strings.ToUpper(string(data))
			var symbols []byte
			lookup := func(c byte) int {
				if c == '+' {
					c = '5'
				}
				if c == '-' {
					c = '8'
				}
				if c == '.' {
					c = '9'
				}
				return strings.IndexByte(cipherMachinesLorenzAlphabet, c)
			}
			figKeys := "QWERTYUIOPASFKLMNBCVXZ"
			figChars := "1234567890-'%().,?:=/+"
			figures := false
			for i := 0; i < len(input); i++ {
				c := input[i]
				if mode == "Receive" || inType == "ITA2" {
					n := lookup(c)
					if n < 0 {
						return fmt.Errorf("invalid ITA2 character %q", c)
					}
					symbols = append(symbols, byte(n))
					continue
				}
				if c == '\n' {
					symbols = append(symbols, cipherMachinesLorenzCode('3'), cipherMachinesLorenzCode('4'))
					continue
				}
				if c == '\r' {
					symbols = append(symbols, cipherMachinesLorenzCode('4'))
					continue
				}
				if c == ' ' {
					if figures {
						symbols = append(symbols, cipherMachinesLorenzCode('8'), cipherMachinesLorenzCode('8'))
						figures = false
					}
					symbols = append(symbols, cipherMachinesLorenzCode('9'))
					continue
				}
				idx := strings.IndexByte(figChars, c)
				if idx >= 0 && c != ' ' {
					if !figures {
						symbols = append(symbols, cipherMachinesLorenzCode('5'), cipherMachinesLorenzCode('5'))
						figures = true
					}
					symbols = append(symbols, cipherMachinesLorenzCode(figKeys[idx]))
					continue
				}
				if c < 'A' || c > 'Z' {
					return fmt.Errorf("invalid plaintext character %q", c)
				}
				if figures {
					symbols = append(symbols, cipherMachinesLorenzCode('8'), cipherMachinesLorenzCode('8'))
					figures = false
				}
				symbols = append(symbols, cipherMachinesLorenzCode(c))
			}
			var output strings.Builder
			figures = false
			var history [2]byte
			for _, v := range symbols {
				if err := ctx.Err(); err != nil {
					return err
				}
				key := byte(0)
				for i := 0; i < 5; i++ {
					if wheels[i][pos[i]] == 'x' {
						key ^= 1 << uint(4-i)
					}
					if wheels[i+7][pos[i+7]] == 'x' {
						key ^= 1 << uint(4-i)
					}
				}
				result := v ^ key
				plain := v
				if mode == "Receive" {
					plain = result
				}
				p5 := (plain & 1)
				oldP5 := history[1]
				history[1] = history[0]
				history[0] = p5
				bit := func(i, p int) byte {
					if wheels[i][p] == 'x' {
						return 1
					}
					return 0
				}
				m37 := bit(5, pos[5])
				m61 := bit(6, pos[6])
				lim := byte(0)
				if model != "SZ40" {
					lim = bit(8, (pos[8]+1)%cipherMachinesLorenzSizes[8])
					if model == "SZ42b" {
						lim ^= bit(0, (pos[0]+1)%cipherMachinesLorenzSizes[0])
					}
					if kt {
						lim ^= oldP5
					}
				}
				move := m37 == 1
				if model != "SZ40" {
					move = m37 == 1 || lim == 0
				}
				for i := 7; i < 12; i++ {
					pos[i] = (pos[i] + cipherMachinesLorenzSizes[i] - 1) % cipherMachinesLorenzSizes[i]
				}
				pos[6] = (pos[6] + 60) % 61
				if m61 == 1 {
					pos[5] = (pos[5] + 36) % 37
				}
				if move {
					for i := 0; i < 5; i++ {
						pos[i] = (pos[i] + cipherMachinesLorenzSizes[i] - 1) % cipherMachinesLorenzSizes[i]
					}
				}
				c := cipherMachinesLorenzAlphabet[result]
				if mode == "Receive" && outType == "Plaintext" {
					switch c {
					case '5':
						figures = true
					case '8':
						figures = false
					case '9':
						output.WriteByte(' ')
					case '3':
						output.WriteByte('\n')
					case '4':
					case '/':
						output.WriteByte('/')
					default:
						if figures {
							idx := strings.IndexByte(figKeys, c)
							if idx < 0 {
								return fmt.Errorf("unsupported ITA2 figures code %q", c)
							}
							output.WriteByte(figChars[idx])
						} else {
							output.WriteByte(c)
						}
					}
				} else {
					if format == "+/-/." {
						switch c {
						case '5':
							c = '+'
						case '8':
							c = '-'
						case '9':
							c = '.'
						}
					}
					output.WriteByte(c)
				}
			}
			_, err = io.WriteString(dst, output.String())
			return err
		}), nil
	}})
}
func cipherMachinesLorenzCode(c byte) byte {
	return byte(strings.IndexByte(cipherMachinesLorenzAlphabet, c))
}
