package ops

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math/big"
	"math/bits"
	"strings"

	"cyberchefgo/internal/engine"
)

const (
	dataformatABase85Standard = "!-u"
	dataformatABase85Z85      = `0-9a-zA-Z.\-:+=^!/*?&<>()[]{}@%$#`
	dataformatABase85IPv6     = "0-9A-Za-z!#$%&()*+\\-;<=>?@^_" + "`" + "{|}~"
)

var dataformatABase85Options = []string{dataformatABase85Standard, dataformatABase85Z85, dataformatABase85IPv6}

func dataformatABase85Alphabet(spec string) ([]byte, error) {
	switch strings.ToLower(spec) {
	case "standard":
		spec = dataformatABase85Standard
	case "z85 (zeromq)", "z85":
		spec = dataformatABase85Z85
	case "ipv6":
		spec = dataformatABase85IPv6
	}
	a, err := dataformatAExpandAlphabet(spec)
	if err != nil {
		return nil, err
	}
	if len(a) != 85 || !dataformatAUniqueBytes(a) {
		return nil, fmt.Errorf("Alphabet must be of length 85")
	}
	return a, nil
}

func registerDataFormatABases(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Base85", Name: "To Base85", Category: "Data format",
		Description: "Encodes raw bytes using a Base85 (Ascii85) alphabet.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Alphabet", Type: "editableOption", Value: dataformatABase85Standard, Options: dataformatABase85Options},
			{Name: "Include delimiter", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			alphabet, err := dataformatABase85Alphabet(engine.ArgString(args, 0, dataformatABase85Standard))
			if err != nil {
				return nil, err
			}
			std, _ := dataformatABase85Alphabet(dataformatABase85Standard)
			isStandard := bytes.Equal(alphabet, std)
			withDelim := engine.ArgBool(args, 1, false)
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				carry := make([]byte, 0, 4)
				started := false
				encode := func(b []byte, size int) error {
					var block uint32
					for i := 0; i < 4; i++ {
						block <<= 8
						if i < len(b) {
							block |= uint32(b[i])
						}
					}
					if isStandard && block == 0 {
						_, err := w.Write([]byte{'z'})
						return err
					}
					var digits [5]byte
					tmp := block
					for j := 4; j >= 0; j-- {
						digits[j] = alphabet[tmp%85]
						tmp /= 85
					}
					keep := 5
					if size < 4 {
						keep = size + 1
					}
					_, err := w.Write(digits[:keep])
					return err
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						if !started {
							started = true
							if withDelim {
								if _, e := io.WriteString(w, "<~"); e != nil {
									return e
								}
							}
						}
						carry = append(carry, buf[i])
						if len(carry) == 4 {
							if e := encode(carry, 4); e != nil {
								return e
							}
							carry = carry[:0]
						}
					}
					if err == io.EOF {
						if len(carry) > 0 {
							if e := encode(carry, len(carry)); e != nil {
								return e
							}
						}
						if started && withDelim {
							_, e := io.WriteString(w, "~>")
							return e
						}
						return nil
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "From_Base85", Name: "From Base85", Category: "Data format",
		Description: "Decodes a Base85 (Ascii85) string back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Alphabet", Type: "editableOption", Value: dataformatABase85Standard, Options: dataformatABase85Options},
			{Name: "Remove non-alphabet chars", Type: "boolean", Value: true},
			{Name: "All-zero group char", Type: "binaryShortString", Value: "z"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			alphabet, err := dataformatABase85Alphabet(engine.ArgString(args, 0, dataformatABase85Standard))
			if err != nil {
				return nil, err
			}
			removeNon := engine.ArgBool(args, 1, true)
			zeroArg := engine.ArgString(args, 2, "z")
			var zeroChar byte
			if len(zeroArg) > 0 {
				zeroChar = zeroArg[0]
			}
			if zeroChar != 0 && bytes.IndexByte(alphabet, zeroChar) >= 0 {
				return nil, fmt.Errorf("the all-zero group char cannot appear in the alphabet")
			}
			var table [256]int
			for i := range table {
				table[i] = -1
			}
			for i, c := range alphabet {
				table[c] = i
			}
			stripDelim := func(s string) string {
				if len(s) >= 4 && strings.HasPrefix(s, "<~") && strings.HasSuffix(s, "~>") {
					return s[2 : len(s)-2]
				}
				return s
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := stripDelim(string(data))
				if removeNon {
					allowed := [256]bool{'~': true}
					if zeroChar != 0 {
						allowed[zeroChar] = true
					}
					for _, c := range alphabet {
						allowed[c] = true
					}
					filtered := make([]byte, 0, len(s))
					for i := 0; i < len(s); i++ {
						if allowed[s[i]] {
							filtered = append(filtered, s[i])
						}
					}
					s = stripDelim(string(filtered))
				}
				if s == "" {
					return []byte{}, nil
				}
				var out []byte
				for i := 0; i < len(s); {
					if zeroChar != 0 && s[i] == zeroChar {
						out = append(out, 0, 0, 0, 0)
						i++
						continue
					}
					var digits [5]int
					m := 0
					for j := 0; j < 5 && i+j < len(s); j++ {
						v := table[s[i+j]]
						if v < 0 {
							return nil, fmt.Errorf("invalid Base85 character %q", s[i+j])
						}
						digits[m] = v
						m++
					}
					if m == 0 {
						break
					}
					for j := m; j < 5; j++ {
						digits[j] = 84
					}
					block := uint64(digits[0])*52200625 + uint64(digits[1])*614125 +
						uint64(digits[2])*7225 + uint64(digits[3])*85 + uint64(digits[4])
					b := [4]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)}
					keep := 4
					if m < 5 {
						keep = m - 1
						if keep < 0 {
							keep = 0
						}
					}
					out = append(out, b[:keep]...)
					i += m
				}
				return out, nil
			})
		},
	})

	registerDataFormatABase92(reg)
	registerDataFormatABaseRadix(reg)
	registerDataFormatABCD(reg)
	registerDataFormatABech32(reg)
	registerDataFormatAModhex(reg)
}

// ---- Base92 ----

func dataformatABase92Chr(v int) byte {
	switch {
	case v == 0:
		return '!'
	case v <= 61:
		return byte('#' + v - 1)
	default:
		return byte('a' + v - 62)
	}
}

func dataformatABase92Ord(c byte) (int, error) {
	switch {
	case c == '!':
		return 0, nil
	case c >= '#' && c <= '_':
		return int(c-'#') + 1, nil
	case c >= 'a' && c <= '}':
		return int(c-'a') + 62, nil
	default:
		return 0, fmt.Errorf("%q is not a Base92 character", string(c))
	}
}

func registerDataFormatABase92(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Base92", Name: "To Base92", Category: "Data format",
		Description: "Encodes text as Base92.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				units := dataformatAUTF16Units(string(data))
				var acc uint64
				var nbits int
				var out []byte
				push := func(v uint64, n int) {
					acc = acc<<uint(n) | v
					nbits += n
				}
				for _, u := range units {
					// JS charCodeAt produces the full UTF-16 unit; values above
					// 0xff contribute more than eight bits to the bit stream.
					width := 8
					if u >= 256 {
						width = bits.Len16(u)
					}
					push(uint64(u), width)
					for nbits >= 13 {
						nbits -= 13
						v := int((acc >> uint(nbits)) & 0x1fff)
						acc &= (1 << uint(nbits)) - 1
						out = append(out, dataformatABase92Chr(v/91), dataformatABase92Chr(v%91))
					}
				}
				if nbits > 0 {
					if nbits < 7 {
						v := int(acc << uint(6-nbits))
						out = append(out, dataformatABase92Chr(v))
					} else {
						v := int(acc << uint(13-nbits))
						out = append(out, dataformatABase92Chr(v/91), dataformatABase92Chr(v%91))
					}
				}
				return out, nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "From_Base92", Name: "From Base92", Category: "Data format",
		Description: "Decodes a Base92 string back into text.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := strings.TrimSpace(string(data))
				var acc uint64
				var nbits int
				var out []byte
				push := func(v uint64, n int) {
					acc = acc<<uint(n) | v
					nbits += n
				}
				for i := 0; i < len(s); i += 2 {
					if i+1 < len(s) {
						a, err := dataformatABase92Ord(s[i])
						if err != nil {
							return nil, err
						}
						b, err := dataformatABase92Ord(s[i+1])
						if err != nil {
							return nil, err
						}
						push(uint64(a*91+b), 13)
					} else {
						a, err := dataformatABase92Ord(s[i])
						if err != nil {
							return nil, err
						}
						push(uint64(a), 6)
					}
					for nbits >= 8 {
						nbits -= 8
						out = append(out, byte((acc>>uint(nbits))&0xff))
						acc &= (1 << uint(nbits)) - 1
					}
				}
				return out, nil
			})
		},
	})
}

// ---- To Base / From Base ----

func registerDataFormatABaseRadix(reg *engine.Registry) {
	radixArg := func(args []any) (int, error) {
		r := engine.ArgInt(args, 0, 36)
		if r < 2 || r > 36 {
			return 0, fmt.Errorf("Radix argument must be between 2 and 36")
		}
		return r, nil
	}
	register(reg, engine.Operation{
		ID: "To_Base", Name: "To Base", Category: "Data format",
		Description: "Converts a decimal number to a given numerical base.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{{Name: "Radix", Type: "number", Value: float64(36), Min: floatPtr(2), Max: floatPtr(36)}},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			radix, err := radixArg(args)
			if err != nil {
				return nil, err
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				n, err := dataformatABigIntDecimal(string(data))
				if err != nil {
					return nil, err
				}
				return []byte(n.Text(radix)), nil
			})
		},
	})
	register(reg, engine.Operation{
		ID: "From_Base", Name: "From Base", Category: "Data format",
		Description: "Converts a number in a given base to decimal.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{{Name: "Radix", Type: "number", Value: float64(36), Min: floatPtr(2), Max: floatPtr(36)}},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			radix, err := radixArg(args)
			if err != nil {
				return nil, err
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := strings.Join(strings.Fields(string(data)), "")
				if s == "" {
					return []byte{}, nil
				}
				parts := strings.Split(s, ".")
				if len(parts) > 2 {
					return nil, fmt.Errorf("invalid number")
				}
				intPart := parts[0]
				if intPart == "" {
					intPart = "0"
				}
				frac := ""
				if len(parts) == 2 {
					frac = parts[1]
				}
				digits := []byte(strings.TrimPrefix(strings.TrimPrefix(intPart, "+"), "-") + frac)
				whole := len(digits) - len(frac)
				for i, c := range digits {
					d, ok := dataformatADigitValue(c)
					if !ok || d >= radix {
						return nil, fmt.Errorf("invalid number in base %d", radix)
					}
					digits[i] = byte(d)
				}
				if whole == 0 {
					return nil, fmt.Errorf("invalid number in base %d", radix)
				}
				n, err := digitsToBig(ctx, digits[:whole], radix)
				if err != nil {
					return nil, err
				}
				negative := strings.HasPrefix(intPart, "-")
				if negative {
					n.Neg(n)
				}
				if len(parts) == 1 {
					return []byte(n.String()), nil
				}
				num, err := digitsToBig(ctx, digits[whole:], radix)
				if err != nil {
					return nil, err
				}
				denom := new(big.Int).Exp(big.NewInt(int64(radix)), big.NewInt(int64(len(frac))), nil)
				total := new(big.Rat).SetInt(n)
				total.Add(total, new(big.Rat).SetFrac(num, denom))
				return []byte(dataformatAFormatRat(total, 20)), nil
			})
		},
	})
}

// ---- BCD ----

var dataformatABCDSchemes = []string{"8 4 2 1", "7 4 2 1", "4 2 2 1", "2 4 2 1", "8 4 -2 -1", "Excess-3", "IBM 8 4 2 1"}

var dataformatABCDTables = map[string][]int{
	"8 4 2 1":     {0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
	"7 4 2 1":     {0, 1, 2, 3, 4, 5, 6, 8, 9, 10},
	"4 2 2 1":     {0, 1, 4, 5, 8, 9, 12, 13, 14, 15},
	"2 4 2 1":     {0, 1, 2, 3, 4, 11, 12, 13, 14, 15},
	"8 4 -2 -1":   {0, 7, 6, 5, 4, 11, 10, 9, 8, 15},
	"Excess-3":    {3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
	"IBM 8 4 2 1": {10, 1, 2, 3, 4, 5, 6, 7, 8, 9},
}

func dataformatABCDBits(v byte, width int) string {
	s := ""
	for i := width - 1; i >= 0; i-- {
		if v&(1<<uint(i)) != 0 {
			s += "1"
		} else {
			s += "0"
		}
	}
	return s
}

func registerDataFormatABCD(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_BCD", Name: "To BCD", Category: "Data format",
		Description: "Encodes an integer as Binary-Coded Decimal.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Scheme", Type: "option", Value: dataformatABCDSchemes[0], Options: dataformatABCDSchemes},
			{Name: "Packed", Type: "boolean", Value: true},
			{Name: "Signed", Type: "boolean", Value: false},
			{Name: "Output format", Type: "option", Value: "Nibbles", Options: []string{"Nibbles", "Bytes", "Raw"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			enc, ok := dataformatABCDTables[engine.ArgString(args, 0, dataformatABCDSchemes[0])]
			if !ok {
				return nil, fmt.Errorf("unknown BCD scheme")
			}
			packed := engine.ArgBool(args, 1, true)
			signed := engine.ArgBool(args, 2, false)
			outFmt := engine.ArgString(args, 3, "Nibbles")
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				n, err := dataformatABigIntDecimal(string(data))
				if err != nil {
					return nil, err
				}
				digits := new(big.Int).Abs(n).String()
				nibbles := make([]byte, 0, len(digits))
				for i := 0; i < len(digits); i++ {
					nibbles = append(nibbles, byte(enc[digits[i]-'0']))
				}
				if signed {
					if packed && len(digits)%2 == 0 {
						nibbles = append([]byte{byte(enc[0])}, nibbles...)
					}
					sign := byte(13)
					if n.Sign() > 0 {
						sign = 12
					}
					nibbles = append(nibbles, sign)
				}
				var bytesOut []byte
				if packed {
					for i := 0; i < len(nibbles); i += 2 {
						hi := nibbles[i]
						lo := byte(0)
						if i+1 < len(nibbles) {
							lo = nibbles[i+1]
						}
						bytesOut = append(bytesOut, hi<<4|lo)
					}
				} else {
					bytesOut = append([]byte(nil), nibbles...)
					expanded := make([]byte, 0, len(nibbles)*2)
					for _, v := range nibbles {
						expanded = append(expanded, 0, v)
					}
					nibbles = expanded
				}
				switch outFmt {
				case "Nibbles":
					parts := make([]string, len(nibbles))
					for i, v := range nibbles {
						parts[i] = dataformatABCDBits(v, 4)
					}
					return []byte(strings.Join(parts, " ")), nil
				case "Bytes":
					parts := make([]string, len(bytesOut))
					for i, v := range bytesOut {
						parts[i] = dataformatABCDBits(v, 8)
					}
					return []byte(strings.Join(parts, " ")), nil
				default:
					return bytesOut, nil
				}
			})
		},
	})

	register(reg, engine.Operation{
		ID: "From_BCD", Name: "From BCD", Category: "Data format",
		Description: "Decodes Binary-Coded Decimal back into a number.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Scheme", Type: "option", Value: dataformatABCDSchemes[0], Options: dataformatABCDSchemes},
			{Name: "Packed", Type: "boolean", Value: true},
			{Name: "Signed", Type: "boolean", Value: false},
			{Name: "Input format", Type: "option", Value: "Nibbles", Options: []string{"Nibbles", "Bytes", "Raw"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			enc, ok := dataformatABCDTables[engine.ArgString(args, 0, dataformatABCDSchemes[0])]
			if !ok {
				return nil, fmt.Errorf("unknown BCD scheme")
			}
			packed := engine.ArgBool(args, 1, true)
			signed := engine.ArgBool(args, 2, false)
			inFmt := engine.ArgString(args, 3, "Nibbles")
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var nibbles []byte
				switch inFmt {
				case "Nibbles", "Bytes":
					s := strings.Map(func(r rune) rune {
						if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
							return -1
						}
						return r
					}, string(data))
					for i := 0; i+4 <= len(s); i += 4 {
						v, err := parseBinaryNibble(s[i : i+4])
						if err != nil {
							return nil, err
						}
						nibbles = append(nibbles, v)
					}
				default:
					for _, b := range data {
						nibbles = append(nibbles, b>>4, b&0x0f)
					}
				}
				if !packed {
					kept := make([]byte, 0, len(nibbles)/2)
					for i := 1; i < len(nibbles); i += 2 {
						kept = append(kept, nibbles[i])
					}
					nibbles = kept
				}
				negative := false
				if signed && len(nibbles) > 0 {
					sign := nibbles[len(nibbles)-1]
					nibbles = nibbles[:len(nibbles)-1]
					negative = sign == 13 || sign == 11
				}
				var sb strings.Builder
				if negative {
					sb.WriteByte('-')
				}
				for _, v := range nibbles {
					idx := -1
					for i, e := range enc {
						if e == int(v) {
							idx = i
							break
						}
					}
					if idx < 0 {
						return nil, fmt.Errorf("value %s is not in the encoding scheme", dataformatABCDBits(v, 4))
					}
					sb.WriteByte(byte('0' + idx))
				}
				s := sb.String()
				if s == "" || s == "-" {
					s = "0"
				}
				n, ok := new(big.Int).SetString(s, 10)
				if !ok {
					return nil, fmt.Errorf("invalid BCD input")
				}
				return []byte(n.String()), nil
			})
		},
	})
}

func parseBinaryNibble(s string) (byte, error) {
	var v byte
	for i := 0; i < 4; i++ {
		if s[i] != '0' && s[i] != '1' {
			return 0, fmt.Errorf("invalid binary nibble %q", s)
		}
		v <<= 1
		if s[i] == '1' {
			v |= 1
		}
	}
	return v, nil
}
