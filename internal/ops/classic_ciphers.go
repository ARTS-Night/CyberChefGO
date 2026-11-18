package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

type classicFn func(string, []any) (string, error)

func classicRegister(reg *engine.Registry, name string, ingredients []engine.Ingredient, fn classicFn) {
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Classic ciphers", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, err := io.ReadAll(io.LimitReader(r, engine.MaxTextInput+1))
			if err != nil {
				return err
			}
			if len(b) > engine.MaxTextInput {
				return fmt.Errorf("input exceeds 8 MiB materialization limit")
			}
			out, err := fn(string(b), args)
			if err != nil {
				return err
			}
			_, err = io.WriteString(w, out)
			return err
		}), nil
	}})
}
func ci(name, typ string, value any) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: typ, Value: value}
}
func option(name string, options []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: options[0], Options: options}
}
func mod(n, m int) int { return (n%m + m) % m }
func letter(c byte) (byte, bool) {
	if c >= 'A' && c <= 'Z' {
		return 'A', true
	}
	if c >= 'a' && c <= 'z' {
		return 'a', true
	}
	return 0, false
}
func delimiter(s string) string {
	switch s {
	case "Space":
		return " "
	case "Comma":
		return ","
	case "Semi-colon":
		return ";"
	case "Colon":
		return ":"
	case "Line feed":
		return "\n"
	case "CRLF":
		return "\r\n"
	case "Forward slash":
		return "/"
	case "Backslash":
		return "\\"
	}
	return s
}
func registerClassicCiphers(reg *engine.Registry) {
	classicRegister(reg, "Atbash Cipher", nil, func(s string, _ []any) (string, error) {
		b := []byte(s)
		for i, c := range b {
			if base, ok := letter(c); ok {
				b[i] = base + 25 - (c - base)
			}
		}
		return string(b), nil
	})
	for _, decode := range []bool{false, true} {
		d := decode
		suffix := "Encode"
		if d {
			suffix = "Decode"
		}
		classicRegister(reg, "Affine Cipher "+suffix, []engine.Ingredient{ci("a", "number", float64(1)), ci("b", "number", float64(0))}, func(s string, args []any) (string, error) {
			a, b := engine.ArgInt(args, 0, 1), engine.ArgInt(args, 1, 0)
			inv := 0
			for i := 1; i < 26; i++ {
				if mod(a*i, 26) == 1 {
					inv = i
					break
				}
			}
			if a < 0 || b < 0 || inv == 0 {
				return "", fmt.Errorf("a and b must be nonnegative and a must be coprime to 26")
			}
			out := []byte(s)
			for i, c := range out {
				if base, ok := letter(c); ok {
					x := int(c - base)
					if d {
						x = inv * (x - b)
					} else {
						x = a*x + b
					}
					out[i] = base + byte(mod(x, 26))
				}
			}
			return string(out), nil
		})
		classicRegister(reg, "A1Z26 Cipher "+suffix, []engine.Ingredient{option("Delimiter", []string{"Space", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF"})}, func(s string, args []any) (string, error) {
			del := delimiter(engine.ArgString(args, 0, "Space"))
			var out []string
			if !d {
				for _, c := range []byte(s) {
					if base, ok := letter(c); ok {
						out = append(out, strconv.Itoa(int(c-base)+1))
					}
				}
			} else if s != "" {
				for _, v := range strings.Split(s, del) {
					n, e := strconv.Atoi(v)
					if e != nil || n < 1 || n > 26 {
						return "", fmt.Errorf("number must be between 1 and 26")
					}
					out = append(out, string(rune('a'+n-1)))
				}
			}
			if d {
				return strings.Join(out, ""), nil
			}
			return strings.Join(out, del), nil
		})
		classicRegister(reg, "Vigenère "+suffix, []engine.Ingredient{ci("Key", "string", "")}, func(s string, args []any) (string, error) {
			key := strings.ToLower(engine.ArgString(args, 0, ""))
			if key == "" {
				return "", fmt.Errorf("no key entered")
			}
			for _, c := range []byte(key) {
				if c < 'a' || c > 'z' {
					return "", fmt.Errorf("key must contain only letters")
				}
			}
			out := []byte(s)
			j := 0
			for i, c := range out {
				if base, ok := letter(c); ok {
					n := int(key[j%len(key)] - 'a')
					if d {
						n = -n
					}
					out[i] = base + byte(mod(int(c-base)+n, 26))
					j++
				}
			}
			return string(out), nil
		})
		classicRegister(reg, "Rail Fence Cipher "+suffix, []engine.Ingredient{ci("Key", "number", float64(2)), ci("Offset", "number", float64(0))}, func(s string, args []any) (string, error) {
			key, off := engine.ArgInt(args, 0, 2), engine.ArgInt(args, 1, 0)
			chars := []rune(s)
			if key < 2 || key > len(chars) || off < 0 {
				return "", fmt.Errorf("invalid rail key or offset")
			}
			rows := make([][]int, key)
			for i := range chars {
				p := (i + off) % (2 * (key - 1))
				if p >= key {
					p = 2*(key-1) - p
				}
				rows[p] = append(rows[p], i)
			}
			out := make([]rune, len(chars))
			j := 0
			for _, row := range rows {
				for _, i := range row {
					if d {
						out[i] = chars[j]
					} else {
						out[j] = chars[i]
					}
					j++
				}
			}
			return string(out), nil
		})
		classicRegister(reg, "Bifid Cipher "+suffix, []engine.Ingredient{ci("Keyword", "string", "")}, func(s string, args []any) (string, error) {
			key := strings.ToUpper(engine.ArgString(args, 0, ""))
			key = strings.ReplaceAll(key, "J", "I")
			square := ""
			for _, c := range key + "ABCDEFGHIKLMNOPQRSTUVWXYZ" {
				if c < 'A' || c > 'Z' {
					return "", fmt.Errorf("keyword must contain only letters")
				}
				if !strings.ContainsRune(square, c) {
					square += string(c)
				}
			}
			chars := []rune(s)
			coords := []int{}
			positions := []int{}
			lower := []bool{}
			for i, c := range chars {
				u := unicode.ToUpper(c)
				if u == 'J' {
					u = 'I'
				}
				p := strings.IndexRune(square, u)
				if p >= 0 {
					positions = append(positions, i)
					lower = append(lower, unicode.IsLower(c))
					coords = append(coords, p/5, p%5)
				}
			}
			n := len(positions)
			trans := make([]int, 2*n)
			if d {
				copy(trans, coords)
			} else {
				for i := 0; i < n; i++ {
					trans[i] = coords[2*i]
					trans[n+i] = coords[2*i+1]
				}
			}
			for i, pos := range positions {
				a, b := 0, 0
				if d {
					a, b = trans[i], trans[n+i]
				} else {
					a, b = trans[2*i], trans[2*i+1]
				}
				c := rune(square[a*5+b])
				if lower[i] {
					c = unicode.ToLower(c)
				}
				chars[pos] = c
			}
			return string(chars), nil
		})
	}
	classicRegister(reg, "Caesar Box Cipher", []engine.Ingredient{ci("Box Height", "number", float64(1))}, func(s string, args []any) (string, error) {
		h := engine.ArgInt(args, 0, 1)
		if h < 1 {
			return "", fmt.Errorf("box height must be positive")
		}
		chars := []rune(strings.ReplaceAll(s, " ", ""))
		var out strings.Builder
		for i := 0; i < h && i < len(chars); i++ {
			for j := i; j < len(chars); j += h {
				if chars[j] != 0 {
					out.WriteRune(chars[j])
				}
			}
		}
		return out.String(), nil
	})
	classicRegister(reg, "ROT47", []engine.Ingredient{ci("Amount", "number", float64(47))}, func(s string, args []any) (string, error) {
		b := []byte(s)
		n := engine.ArgInt(args, 0, 47)
		for i, c := range b {
			if c >= 33 && c <= 126 {
				b[i] = byte(33 + mod(int(c)-33+n, 94))
			}
		}
		return string(b), nil
	})
	classicRegister(reg, "ROT8000", nil, func(s string, _ []any) (string, error) {
		var valid []rune
		for _, r := range [][2]rune{{33, 126}, {161, 5759}, {5761, 8191}, {8203, 8231}, {8234, 8238}, {8240, 8286}, {8288, 12287}, {12289, 55295}, {57344, 65535}} {
			for c := r[0]; c <= r[1]; c++ {
				valid = append(valid, c)
			}
		}
		index := make(map[rune]int, len(valid))
		for i, c := range valid {
			index[c] = i
		}
		return strings.Map(func(c rune) rune {
			if i, ok := index[c]; ok {
				return valid[(i+len(valid)/2)%len(valid)]
			}
			return c
		}, s), nil
	})
	registerClassicMore(reg)
	registerSubstitute(reg)
}
func registerClassicMore(reg *engine.Registry) {
	for _, decode := range []bool{false, true} {
		d := decode
		name := "Bacon Cipher Encode"
		opts := []string{"0/1", "A/B"}
		if d {
			name = "Bacon Cipher Decode"
			opts = append(opts, "Case", "A-M/N-Z first letter")
		}
		ing := []engine.Ingredient{option("Alphabet", []string{"Standard (I=J and U=V)", "Complete"}), option("Translation", opts)}
		if !d {
			ing = append(ing, ci("Keep extra characters", "boolean", false))
		}
		ing = append(ing, ci("Invert Translation", "boolean", false))
		classicRegister(reg, name, ing, func(s string, args []any) (string, error) {
			alphabet := "ABCDEFGHIKLMNOPQRSTUWXYZ"
			if engine.ArgString(args, 0, "") == "Complete" {
				alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
			}
			translation := engine.ArgString(args, 1, "0/1")
			invert := engine.ArgBool(args, 2, false)
			keep := false
			if !d {
				keep = invert
				invert = engine.ArgBool(args, 3, false)
			}
			var bits strings.Builder
			if !d {
				for _, c := range s {
					u := unicode.ToUpper(c)
					if u == 'J' && len(alphabet) == 24 {
						u = 'I'
					}
					if u == 'V' && len(alphabet) == 24 {
						u = 'U'
					}
					p := strings.IndexRune(alphabet, u)
					if p >= 0 {
						fmt.Fprintf(&bits, "%05b", p)
					} else if keep || c == '0' || c == '1' {
						bits.WriteRune(c)
					}
				}
				v := bits.String()
				if invert {
					v = strings.NewReplacer("0", "1", "1", "0").Replace(v)
				}
				if !keep {
					var filtered strings.Builder
					for _, c := range v {
						if c == '0' || c == '1' {
							filtered.WriteRune(c)
						}
					}
					v = filtered.String()
					var groups []string
					for i := 0; i+5 <= len(v); i += 5 {
						groups = append(groups, v[i:i+5])
					}
					v = strings.Join(groups, " ")
				}
				if translation == "A/B" {
					v = strings.NewReplacer("0", "A", "1", "B").Replace(v)
				}
				return v, nil
			}
			if translation == "A-M/N-Z first letter" {
				for _, word := range strings.Fields(s) {
					c := unicode.ToUpper([]rune(word)[0])
					if c >= 'A' && c <= 'Z' {
						if c >= 'N' {
							bits.WriteByte('1')
						} else {
							bits.WriteByte('0')
						}
					}
				}
			} else {
				for _, c := range s {
					switch translation {
					case "0/1":
						if c == '0' || c == '1' {
							bits.WriteRune(c)
						}
					case "A/B":
						if c == 'A' || c == 'a' {
							bits.WriteByte('0')
						} else if c == 'B' || c == 'b' {
							bits.WriteByte('1')
						}
					case "Case":
						if c >= 'a' && c <= 'z' {
							bits.WriteByte('0')
						} else if c >= 'A' && c <= 'Z' {
							bits.WriteByte('1')
						}
					}
				}
			}
			v := bits.String()
			if invert {
				v = strings.NewReplacer("0", "1", "1", "0").Replace(v)
			}
			var out strings.Builder
			for i := 0; i+5 <= len(v); i += 5 {
				n, _ := strconv.ParseInt(v[i:i+5], 2, 32)
				if int(n) < len(alphabet) {
					out.WriteByte(alphabet[n])
				} else {
					out.WriteByte('?')
				}
			}
			return out.String(), nil
		})
	}
	letters := []string{"Space", "Line feed", "CRLF", "Forward slash", "Backslash", "Comma", "Semi-colon", "Colon"}
	words := []string{"Line feed", "CRLF", "Forward slash", "Backslash", "Comma", "Semi-colon", "Colon"}
	symbols := "ABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890.,:;!?'\"/-+()@=&_$"
	codes := strings.Fields(".- -... -.-. -.. . ..-. --. .... .. .--- -.- .-.. -- -. --- .--. --.- .-. ... - ..- ...- .-- -..- -.-- --.. .---- ..--- ...-- ....- ..... -.... --... ---.. ----. ----- .-.-.- --..-- ---... -.-.-. -.-.-- ..--.. .----. .-..-. -..-. -....- .-.-. -.--. -.--.- .--.-. -...- .-... ..--.- ...-..-")
	enc := map[rune]string{}
	dec := map[string]rune{}
	for i, c := range symbols {
		enc[c] = codes[i]
		dec[codes[i]] = c
	}
	classicRegister(reg, "To Morse Code", []engine.Ingredient{option("Format options", []string{"-/.", "_/.", "Dash/Dot", "DASH/DOT", "dash/dot"}), option("Letter delimiter", letters), option("Word delimiter", words)}, func(s string, args []any) (string, error) {
		format := strings.Split(engine.ArgString(args, 0, "-/."), "/")
		if len(format) != 2 {
			return "", fmt.Errorf("invalid format")
		}
		ld := delimiter(engine.ArgString(args, 1, "Space"))
		wd := delimiter(engine.ArgString(args, 2, "Line feed"))
		lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
		for i, line := range lines {
			var outWords []string
			for _, word := range strings.Fields(line) {
				var out []string
				for _, c := range word {
					code := enc[unicode.ToUpper(c)]
					code = strings.NewReplacer("-", format[0], ".", format[1]).Replace(code)
					out = append(out, code)
				}
				outWords = append(outWords, strings.Join(out, ld))
			}
			lines[i] = strings.Join(outWords, wd)
		}
		return strings.Join(lines, "\n"), nil
	})
	classicRegister(reg, "From Morse Code", []engine.Ingredient{option("Letter delimiter", letters), option("Word delimiter", words)}, func(s string, args []any) (string, error) {
		ld := delimiter(engine.ArgString(args, 0, "Space"))
		wd := delimiter(engine.ArgString(args, 1, "Line feed"))
		s = strings.ToLower(s)
		s = strings.NewReplacer("dash", "-", "dot", ".", "_", "-", "‐", "-", "−", "-", "–", "-", "—", "-", "·", ".").Replace(s)
		parts := strings.Split(s, wd)
		for i, word := range parts {
			var b strings.Builder
			for _, code := range strings.Split(word, ld) {
				if c, ok := dec[code]; ok {
					b.WriteRune(c)
				}
			}
			parts[i] = b.String()
		}
		return strings.Join(parts, " "), nil
	})
	for _, is47 := range []bool{false, true} {
		rot47 := is47
		name := "ROT13 Brute Force"
		var ing []engine.Ingredient
		if rot47 {
			name = "ROT47 Brute Force"
		} else {
			ing = []engine.Ingredient{ci("Rotate lower case chars", "boolean", true), ci("Rotate upper case chars", "boolean", true), ci("Rotate numbers", "boolean", false)}
		}
		ing = append(ing, ci("Sample length", "number", float64(100)), ci("Sample offset", "number", float64(0)), ci("Print amount", "boolean", true), ci("Crib (known plaintext string)", "string", ""))
		classicRegister(reg, name, ing, func(s string, args []any) (string, error) {
			idx := 0
			if !rot47 {
				idx = 3
			}
			n, off := engine.ArgInt(args, idx, 100), engine.ArgInt(args, idx+1, 0)
			if n < 0 || off < 0 {
				return "", fmt.Errorf("sample length and offset must be nonnegative")
			}
			b := []byte(s)
			if off > len(b) {
				off = len(b)
			}
			end := off + n
			if end < off || end > len(b) {
				end = len(b)
			}
			b = b[off:end]
			limit := 26
			if rot47 {
				limit = 94
			}
			var lines []string
			for amount := 1; amount < limit; amount++ {
				out := append([]byte(nil), b...)
				for i, c := range out {
					if rot47 {
						if c >= 33 && c <= 126 {
							out[i] = byte(33 + (int(c)-33+amount)%94)
						}
					} else if base, ok := letter(c); ok && ((base == 'a' && engine.ArgBool(args, 0, true)) || (base == 'A' && engine.ArgBool(args, 1, true))) {
						out[i] = base + byte((int(c-base)+amount)%26)
					} else if c >= '0' && c <= '9' && engine.ArgBool(args, 2, false) {
						out[i] = '0' + byte((int(c-'0')+amount)%10)
					}
				}
				v := string(out)
				if !strings.Contains(strings.ToLower(v), strings.ToLower(engine.ArgString(args, idx+3, ""))) {
					continue
				}
				v = strings.Map(func(c rune) rune {
					if c >= 9 && c <= 16 {
						return 0xe000 + c
					}
					return c
				}, v)
				if engine.ArgBool(args, idx+2, true) {
					v = fmt.Sprintf("Amount = %2d: %s", amount, v)
				}
				lines = append(lines, v)
			}
			return strings.Join(lines, "\n"), nil
		})
	}
}
func expandClassicRange(s string) ([]rune, error) {
	type item struct {
		c       rune
		escaped bool
	}
	var items []item
	for len(s) > 0 {
		r := []rune(s)
		c := r[0]
		s = string(r[1:])
		escaped := false
		if c == '\\' {
			if s == "" {
				return nil, fmt.Errorf("incomplete escape")
			}
			r = []rune(s)
			c = r[0]
			s = string(r[1:])
			escaped = true
			if c == 'x' {
				if len(s) < 2 {
					return nil, fmt.Errorf("incomplete hex escape")
				}
				n, e := strconv.ParseUint(s[:2], 16, 8)
				if e != nil {
					return nil, e
				}
				c = rune(n)
				s = s[2:]
			} else {
				switch c {
				case 'n':
					c = '\n'
				case 'r':
					c = '\r'
				case 't':
					c = '\t'
				case '0':
					c = 0
				}
			}
		}
		items = append(items, item{c, escaped})
	}
	var out []rune
	for i := 0; i < len(items); i++ {
		if i+2 < len(items) && items[i+1].c == '-' && !items[i+1].escaped && items[i].c <= items[i+2].c {
			for c := items[i].c; c <= items[i+2].c; c++ {
				out = append(out, c)
			}
			i += 2
		} else {
			out = append(out, items[i].c)
		}
	}
	return out, nil
}
func registerSubstitute(reg *engine.Registry) {
	classicRegister(reg, "Substitute", []engine.Ingredient{ci("Plaintext", "binaryString", "ABCDEFGHIJKLMNOPQRSTUVWXYZ"), ci("Ciphertext", "binaryString", "XYZABCDEFGHIJKLMNOPQRSTUVW"), ci("Ignore case", "boolean", false)}, func(s string, args []any) (string, error) {
		a, e := expandClassicRange(engine.ArgString(args, 0, "ABCDEFGHIJKLMNOPQRSTUVWXYZ"))
		if e != nil {
			return "", e
		}
		b, e := expandClassicRange(engine.ArgString(args, 1, "XYZABCDEFGHIJKLMNOPQRSTUVW"))
		if e != nil {
			return "", e
		}
		var out strings.Builder
		if len(a) != len(b) {
			out.WriteString("Warning: Plaintext and Ciphertext lengths differ\n\n")
		}
		dict := map[rune]rune{}
		for i := 0; i < len(a) && i < len(b); i++ {
			dict[a[i]] = b[i]
		}
		ignore := engine.ArgBool(args, 2, false)
		for _, c := range s {
			v, ok := dict[c]
			if ignore && !ok {
				if unicode.IsUpper(c) {
					v, ok = dict[unicode.ToLower(c)]
				} else {
					v, ok = dict[unicode.ToUpper(c)]
				}
			}
			if ok {
				if ignore {
					if unicode.IsLower(c) {
						v = unicode.ToLower(v)
					} else {
						v = unicode.ToUpper(v)
					}
				}
				out.WriteRune(v)
			} else {
				out.WriteRune(c)
			}
		}
		return out.String(), nil
	})
}
