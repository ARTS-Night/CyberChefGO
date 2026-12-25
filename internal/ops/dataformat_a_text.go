package ops

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"

	"cyberchefgo/internal/engine"
)

func registerDataFormatAText(reg *engine.Registry) {
	registerDataFormatACharcode(reg)
	registerDataFormatABraille(reg)
	registerDataFormatAPunycode(reg)
	registerDataFormatAQuotedPrintable(reg)
	registerDataFormatAUnicodeEscape(reg)
	registerDataFormatASmartChars(reg)
}

// ---- Charcode ----

func dataformatAPadLeft(s string, width int) string {
	if width <= len(s) {
		return s
	}
	return strings.Repeat("0", width-len(s)) + s
}

// dataformatACodePointUnits renders a Unicode code point as UTF-16 units, as
// JavaScript's String.fromCharCode does in the official implementation.
func dataformatACodePointUnits(cp uint64) ([]uint16, error) {
	if cp > 0x10ffff {
		return nil, fmt.Errorf("character code %d is outside the Unicode range", cp)
	}
	if cp < 0x10000 {
		return []uint16{uint16(cp)}, nil
	}
	v := cp - 0x10000
	return []uint16{
		uint16(0xd800 | (v >> 10)),
		uint16(0xdc00 | (v & 0x3ff)),
	}, nil
}

func registerDataFormatACharcode(reg *engine.Registry) {
	ingredients := []engine.Ingredient{
		{Name: "Delimiter", Type: "option", Value: "Space", Options: dataformatADelimOptions},
		{Name: "Base", Type: "number", Value: float64(16)},
	}
	charcodeBase := func(args []any) (int, error) {
		base := engine.ArgInt(args, 1, 16)
		if base < 2 || base > 36 {
			return 0, fmt.Errorf("Error: Base argument must be between 2 and 36")
		}
		return base, nil
	}

	register(reg, engine.Operation{
		ID: "To_Charcode", Name: "To Charcode", Category: "Data format",
		Description: "Converts text to its Unicode character code equivalent.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim, err := dataformatADelim(engine.ArgString(args, 0, "Space"))
			if err != nil {
				return nil, err
			}
			base, err := charcodeBase(args)
			if err != nil {
				return nil, err
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				runes := []rune(string(data))
				parts := make([]string, len(runes))
				for i, r := range runes {
					cp := int64(r)
					if base != 16 {
						parts[i] = strconv.FormatInt(cp, base)
						continue
					}
					padding := 2
					switch {
					case cp < 1<<8:
						padding = 2
					case cp < 1<<16:
						padding = 4
					case cp < 1<<24:
						padding = 6
					case cp < 1<<32:
						padding = 8
					}
					parts[i] = dataformatAPadLeft(strconv.FormatInt(cp, 16), padding)
				}
				return []byte(strings.Join(parts, delim)), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "From_Charcode", Name: "From Charcode", Category: "Data format",
		Description: "Converts Unicode character codes back into text.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim, err := dataformatADelim(engine.ArgString(args, 0, "Space"))
			if err != nil {
				return nil, err
			}
			base, err := charcodeBase(args)
			if err != nil {
				return nil, err
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := string(data)
				if s == "" {
					return []byte{}, nil
				}
				tokens := strings.Split(s, delim)
				if len(tokens) == 1 && len(s) > 17 {
					tokens = tokens[:0]
					for i := 0; i < len(s); i += 2 {
						end := i + 2
						if end > len(s) {
							end = len(s)
						}
						tokens = append(tokens, s[i:end])
					}
				}
				var out []byte
				for _, tok := range tokens {
					tok = strings.TrimSpace(tok)
					var cp uint64
					if tok != "" {
						parsed, err := strconv.ParseUint(tok, base, 32)
						if err != nil {
							return nil, fmt.Errorf("invalid character code %q", tok)
						}
						cp = parsed
					}
					if cp < 256 {
						out = append(out, byte(cp))
						continue
					}
					units, err := dataformatACodePointUnits(cp)
					if err != nil {
						return nil, err
					}
					out = append(out, dataformatAUnitsToBytes(units)...)
				}
				return out, nil
			})
		},
	})
}

// ---- Braille ----

const dataformatABrailleASCII = ` A1B'K2L@CIF/MSP"E3H9O6R^DJG>NTQ,*5<-U8V.%[$+X!&;:4\0Z7(_?W]#Y)=`

func registerDataFormatABraille(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Braille", Name: "To Braille", Category: "Data format",
		Description: "Converts text to six-dot braille symbols.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var sb strings.Builder
				for _, r := range string(data) {
					upper := unicode.ToUpper(r)
					idx := strings.IndexByte(dataformatABrailleASCII, byte(upper))
					if upper < 128 && idx >= 0 && idx < 64 {
						sb.WriteRune(rune(0x2800 + idx))
					} else {
						sb.WriteRune(r)
					}
				}
				return []byte(sb.String()), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "From_Braille", Name: "From Braille", Category: "Data format",
		Description: "Converts six-dot braille symbols to text.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var sb strings.Builder
				for _, r := range string(data) {
					if r >= 0x2800 && r <= 0x283f && int(r-0x2800) < len(dataformatABrailleASCII) {
						sb.WriteByte(dataformatABrailleASCII[r-0x2800])
					} else {
						sb.WriteRune(r)
					}
				}
				return []byte(sb.String()), nil
			})
		},
	})
}

// ---- Punycode (RFC 3492, plus the IDNA helpers used by CyberChef) ----

const (
	dataformatAPunycodeBase     = 36
	dataformatAPunycodeTMin     = 1
	dataformatAPunycodeTMax     = 26
	dataformatAPunycodeSkew     = 38
	dataformatAPunycodeDamp     = 700
	dataformatAPunycodeInitBias = 72
	dataformatAPunycodeInitN    = 128
)

func dataformatAPunycodeDigit(d byte) byte {
	if d < 26 {
		return byte('a' + d)
	}
	return byte('0' + d - 26)
}

func dataformatAPunycodeDigitValue(c byte) (byte, bool) {
	switch {
	case c >= 'a' && c <= 'z':
		return c - 'a', true
	case c >= 'A' && c <= 'Z':
		return c - 'A', true
	case c >= '0' && c <= '9':
		return c - '0' + 26, true
	default:
		return 0, false
	}
}

func dataformatAPunycodeAdapt(delta, points int64, first bool) int64 {
	if first {
		delta /= dataformatAPunycodeDamp
	} else {
		delta /= 2
	}
	if points <= 0 {
		points = 1
	}
	if delta > math.MaxInt64-delta/points {
		delta = math.MaxInt64
	} else {
		delta += delta / points
	}
	k := int64(0)
	for delta > ((dataformatAPunycodeBase-dataformatAPunycodeTMin)*dataformatAPunycodeTMax)/2 {
		if delta > math.MaxInt64/dataformatAPunycodeBase {
			delta = 0
			break
		}
		delta /= dataformatAPunycodeBase - dataformatAPunycodeTMin
		k += dataformatAPunycodeBase
	}
	denom := delta + dataformatAPunycodeSkew
	if denom <= 0 {
		return k
	}
	return k + (dataformatAPunycodeBase*delta)/denom
}

func dataformatAPunycodeEncode(input []rune) (string, error) {
	var out strings.Builder
	var basic []rune
	for _, r := range input {
		if r < 0x80 {
			basic = append(basic, r)
		}
	}
	for _, r := range basic {
		out.WriteRune(r)
	}
	b := len(basic)
	h := b
	if b > 0 {
		out.WriteByte('-')
	}

	n := int64(dataformatAPunycodeInitN)
	delta := int64(0)
	bias := int64(dataformatAPunycodeInitBias)
	for h < len(input) {
		m := int64(math.MaxInt64)
		for _, r := range input {
			if v := int64(r); v >= n && v < m {
				m = v
			}
		}
		if m == math.MaxInt64 {
			break
		}
		step := (m - n) * int64(h+1)
		if step > math.MaxInt64-delta {
			return "", fmt.Errorf("punycode: value overflow")
		}
		delta += step
		n = m

		for _, r := range input {
			c := int64(r)
			if c < n {
				if delta == math.MaxInt64 {
					return "", fmt.Errorf("punycode: value overflow")
				}
				delta++
			}
			if c != n {
				continue
			}
			q := delta
			for k := int64(dataformatAPunycodeBase); ; k += dataformatAPunycodeBase {
				var t int64
				switch {
				case k <= bias:
					t = dataformatAPunycodeTMin
				case k >= bias+dataformatAPunycodeTMax:
					t = dataformatAPunycodeTMax
				default:
					t = k - bias
				}
				if q < t {
					break
				}
				out.WriteByte(dataformatAPunycodeDigit(byte(t + (q-t)%(dataformatAPunycodeBase-t))))
				q = (q - t) / (dataformatAPunycodeBase - t)
			}
			out.WriteByte(dataformatAPunycodeDigit(byte(q)))
			bias = dataformatAPunycodeAdapt(delta, int64(h+1), h == b)
			delta = 0
			h++
		}
		delta++
		n++
	}
	return out.String(), nil
}

func dataformatAPunycodeDecode(input string) (string, error) {
	basic := input
	encoded := ""
	if idx := strings.LastIndexByte(input, '-'); idx >= 0 {
		basic = input[:idx]
		encoded = input[idx+1:]
	}

	out := make([]rune, 0, len(input))
	for _, r := range basic {
		if r >= 0x80 {
			return "", fmt.Errorf("punycode: basic code point out of range")
		}
		out = append(out, r)
	}

	n := int64(dataformatAPunycodeInitN)
	i := int64(0)
	bias := int64(dataformatAPunycodeInitBias)
	for pos := 0; pos < len(encoded); {
		oldi := i
		w := int64(1)
		for k := int64(dataformatAPunycodeBase); ; k += dataformatAPunycodeBase {
			if pos >= len(encoded) {
				return "", fmt.Errorf("punycode: truncated encoded part")
			}
			digit, ok := dataformatAPunycodeDigitValue(encoded[pos])
			pos++
			if !ok || digit >= dataformatAPunycodeBase {
				return "", fmt.Errorf("punycode: invalid digit")
			}
			if int64(digit) > (math.MaxInt64-i)/w {
				return "", fmt.Errorf("punycode: value overflow")
			}
			i += int64(digit) * w

			var t int64
			switch {
			case k <= bias:
				t = dataformatAPunycodeTMin
			case k >= bias+dataformatAPunycodeTMax:
				t = dataformatAPunycodeTMax
			default:
				t = k - bias
			}
			if int64(digit) < t {
				break
			}
			baseMinusT := int64(dataformatAPunycodeBase - int(t))
			if w > math.MaxInt64/baseMinusT {
				return "", fmt.Errorf("punycode: value overflow")
			}
			w *= baseMinusT
		}

		points := int64(len(out) + 1)
		bias = dataformatAPunycodeAdapt(i-oldi, points, oldi == 0)
		if i/points > math.MaxInt64-n {
			return "", fmt.Errorf("punycode: value overflow")
		}
		n += i / points
		i %= points
		if n > 0x10ffff {
			return "", fmt.Errorf("punycode: decoded code point out of range")
		}

		out = append(out, 0)
		copy(out[i+1:], out[i:len(out)-1])
		out[i] = rune(n)
		i++
	}
	return string(out), nil
}

var dataformatAPunycodeSeparators = strings.NewReplacer("\u3002", ".", "\uff0e", ".", "\uff61", ".")

func dataformatAPunycodeSplitEmail(s string) (string, []string) {
	s = dataformatAPunycodeSeparators.Replace(s)
	if idx := strings.IndexByte(s, '@'); idx >= 0 {
		return s[:idx+1], strings.Split(s[idx+1:], ".")
	}
	return "", strings.Split(s, ".")
}

func dataformatAPunycodeToASCII(s string) (string, error) {
	prefix, labels := dataformatAPunycodeSplitEmail(s)
	for i, label := range labels {
		nonASCII := false
		for j := 0; j < len(label); j++ {
			if label[j] < 0x20 || label[j] > 0x7e {
				nonASCII = true
				break
			}
		}
		if !nonASCII {
			continue
		}
		encoded, err := dataformatAPunycodeEncode([]rune(label))
		if err != nil {
			return "", err
		}
		labels[i] = "xn--" + encoded
	}
	return prefix + strings.Join(labels, "."), nil
}

func dataformatAPunycodeToUnicode(s string) (string, error) {
	prefix, labels := dataformatAPunycodeSplitEmail(s)
	for i, label := range labels {
		if !strings.HasPrefix(label, "xn--") {
			continue
		}
		decoded, err := dataformatAPunycodeDecode(strings.ToLower(label[4:]))
		if err != nil {
			return "", err
		}
		labels[i] = decoded
	}
	return prefix + strings.Join(labels, "."), nil
}

func registerDataFormatAPunycode(reg *engine.Registry) {
	ingredient := []engine.Ingredient{{Name: "Internationalised domain name", Type: "boolean", Value: false}}
	register(reg, engine.Operation{
		ID: "To_Punycode", Name: "To Punycode", Category: "Data format",
		Description: "Encodes Unicode text as Punycode (RFC 3492).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredient,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			idn := engine.ArgBool(args, 0, false)
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := string(data)
				if idn {
					result, err := dataformatAPunycodeToASCII(s)
					return []byte(result), err
				}
				result, err := dataformatAPunycodeEncode([]rune(s))
				return []byte(result), err
			})
		},
	})
	register(reg, engine.Operation{
		ID: "From_Punycode", Name: "From Punycode", Category: "Data format",
		Description: "Decodes Punycode (RFC 3492) back into Unicode text.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredient,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			idn := engine.ArgBool(args, 0, false)
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := strings.TrimSpace(string(data))
				if idn {
					result, err := dataformatAPunycodeToUnicode(s)
					return []byte(result), err
				}
				result, err := dataformatAPunycodeDecode(s)
				return []byte(result), err
			})
		},
	})
}

// ---- Quoted printable ----

func dataformatAQPLiteral(b byte) bool {
	switch {
	case b == 0x09 || b == 0x0a || b == 0x0d || b == 0x20 || b == 0x21:
		return true
	case b >= 0x23 && b <= 0x3c:
		return true
	case b == 0x3e:
		return true
	case b >= 0x40 && b <= 0x5e:
		return true
	case b >= 0x60 && b <= 0x7e:
		return true
	default:
		return false
	}
}

func dataformatAQPHex(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'f' || c >= 'A' && c <= 'F'
}

func dataformatAQPHexValue(c byte) byte {
	switch {
	case c >= '0' && c <= '9':
		return c - '0'
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10
	default:
		return c - 'A' + 10
	}
}

const dataformatAQPHexDigits = "0123456789ABCDEF"

// Built once: one per line took gigabytes on input with many lines.
var dataformatAQPTrailing = strings.NewReplacer(" ", "=20", "\t", "=09")

func dataformatAQPEncodeRaw(data []byte) string {
	var sb strings.Builder
	sb.Grow(len(data))
	last := byte(0)
	for _, b := range data {
		switch b {
		case '\r':
			if last == '\r' {
				continue
			}
			sb.WriteString("\r\n")
			last = '\n'
		case '\n':
			if last != '\r' {
				sb.WriteString("\r")
			}
			sb.WriteByte('\n')
			last = '\n'
		default:
			if dataformatAQPLiteral(b) {
				sb.WriteByte(b)
			} else {
				sb.WriteByte('=')
				sb.WriteByte(dataformatAQPHexDigits[b>>4])
				sb.WriteByte(dataformatAQPHexDigits[b&0x0f])
			}
			last = b
		}
	}
	// Normalize a lone trailing CR.
	s := sb.String()
	if strings.HasSuffix(s, "\r") {
		s += "\n"
	}

	lines := strings.Split(s, "\n")
	for i, line := range lines {
		hasCR := strings.HasSuffix(line, "\r")
		if hasCR {
			line = line[:len(line)-1]
		}
		j := len(line)
		for j > 0 && (line[j-1] == ' ' || line[j-1] == '\t') {
			j--
		}
		tail := dataformatAQPTrailing.Replace(line[j:])
		lines[i] = line[:j] + tail
		if hasCR {
			lines[i] += "\r"
		}
	}
	return strings.Join(lines, "\n")
}

func dataformatAQPEndsInHexEscape(s string) bool {
	i := len(s) - 1
	count := 0
	for i >= 0 && count < 2 && dataformatAQPHex(s[i]) {
		i--
		count++
	}
	return i >= 0 && s[i] == '='
}

func dataformatAQPEndsInFullHexEscape(s string) bool {
	return len(s) >= 3 && s[len(s)-3] == '=' && dataformatAQPHex(s[len(s)-2]) && dataformatAQPHex(s[len(s)-1])
}

func dataformatAQPEndsInPartialHexEscape(s string) int {
	if len(s) > 0 && s[len(s)-1] == '=' {
		return 1
	}
	if len(s) > 1 && s[len(s)-2] == '=' && dataformatAQPHex(s[len(s)-1]) {
		return 2
	}
	return 0
}

func dataformatAQPIsOnlyHexEscapes(s string) bool {
	if len(s) == 0 || len(s)%3 != 0 || len(s) > 12 {
		return false
	}
	for i := 0; i < len(s); i += 3 {
		if s[i] != '=' || !dataformatAQPHex(s[i+1]) || !dataformatAQPHex(s[i+2]) {
			return false
		}
	}
	return true
}

func dataformatAQPTrailingHexByte(s string) (byte, bool) {
	if !dataformatAQPEndsInFullHexEscape(s) {
		return 0, false
	}
	return dataformatAQPHexValue(s[len(s)-2])<<4 | dataformatAQPHexValue(s[len(s)-1]), true
}

func dataformatAQPLineBreakChar(c byte) bool {
	switch c {
	case ' ', '\t', '.', ',', '!', '?':
		return true
	default:
		return false
	}
}

func dataformatAQPAddSoftLinebreaks(s string, max int) string {
	if max <= 0 {
		return s
	}
	margin := max / 3
	pos := 0
	var out strings.Builder
	for pos < len(s) {
		end := pos + max
		if end > len(s) {
			end = len(s)
		}
		line := s[pos:end]

		if idx := strings.Index(line, "\r\n"); idx >= 0 {
			line = line[:idx+2]
			out.WriteString(line)
			pos += len(line)
			continue
		}
		if strings.HasSuffix(line, "\n") {
			out.WriteString(line)
			pos += len(line)
			continue
		}

		tailStart := len(line) - margin
		if tailStart < 0 {
			tailStart = 0
		}
		tail := line[tailStart:]
		if idx := strings.IndexByte(tail, '\n'); idx >= 0 {
			line = line[:tailStart+idx+1]
			out.WriteString(line)
			pos += len(line)
			continue
		}
		if len(line) > max-margin {
			j := len(tail) - 1
			for j >= 0 && !dataformatAQPLineBreakChar(tail[j]) {
				j--
			}
			if j >= 0 {
				line = line[:tailStart+j+1]
			}
		}
		if strings.HasSuffix(line, "\r") {
			line = line[:len(line)-1]
		}
		if dataformatAQPEndsInHexEscape(line) {
			if partial := dataformatAQPEndsInPartialHexEscape(line); partial > 0 {
				line = line[:len(line)-partial]
			}
			for len(line) > 3 && len(line) < len(s)-pos && !dataformatAQPIsOnlyHexEscapes(line) {
				code, ok := dataformatAQPTrailingHexByte(line)
				if !ok || code < 128 {
					break
				}
				line = line[:len(line)-3]
				if code >= 0xc0 {
					break
				}
			}
		}

		if pos+len(line) < len(s) && !strings.HasSuffix(line, "\n") {
			if len(line) == max {
				if dataformatAQPEndsInFullHexEscape(line) {
					line = line[:len(line)-3]
				} else {
					line = line[:len(line)-1]
				}
			}
			pos += len(line)
			out.WriteString(line)
			out.WriteString("=\r\n")
		} else {
			pos += len(line)
			out.WriteString(line)
		}
	}
	return out.String()
}

func dataformatAQPDecode(s string) []byte {
	var out []byte
	for i := 0; i < len(s); {
		if s[i] == '=' {
			if i+2 < len(s) && s[i+1] == '\r' && s[i+2] == '\n' {
				i += 3
				continue
			}
			if i+1 < len(s) && (s[i+1] == '\r' || s[i+1] == '\n') {
				i += 2
				continue
			}
			if i+1 == len(s) {
				i++
				continue
			}
			if i+2 < len(s) && dataformatAQPHex(s[i+1]) && dataformatAQPHex(s[i+2]) {
				out = append(out, dataformatAQPHexValue(s[i+1])<<4|dataformatAQPHexValue(s[i+2]))
				i += 3
				continue
			}
		}
		out = append(out, s[i])
		i++
	}
	return out
}

func registerDataFormatAQuotedPrintable(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Quoted_Printable", Name: "To Quoted Printable", Category: "Data format",
		Description: "Encodes bytes as quoted-printable text with 76-character lines.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				return []byte(dataformatAQPAddSoftLinebreaks(dataformatAQPEncodeRaw(data), 76)), nil
			})
		},
	})
	register(reg, engine.Operation{
		ID: "From_Quoted_Printable", Name: "From Quoted Printable", Category: "Data format",
		Description: "Decodes quoted-printable text back into bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				return dataformatAQPDecode(string(data)), nil
			})
		},
	})
}

// ---- Unicode escaping ----

var dataformatAUnicodePrefixes = []string{"\\u", "%u", "U+"}

func registerDataFormatAUnicodeEscape(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Escape_Unicode_Characters", Name: "Escape Unicode Characters", Category: "Data format",
		Description: "Converts characters to Unicode-escaped notation.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Prefix", Type: "option", Value: "\\u", Options: dataformatAUnicodePrefixes},
			{Name: "Encode all chars", Type: "boolean", Value: false},
			{Name: "Padding", Type: "number", Value: float64(4)},
			{Name: "Uppercase hex", Type: "boolean", Value: true},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			prefix := engine.ArgString(args, 0, "\\u")
			valid := false
			for _, p := range dataformatAUnicodePrefixes {
				if p == prefix {
					valid = true
					break
				}
			}
			if !valid {
				return nil, fmt.Errorf("unknown Unicode escape prefix %q", prefix)
			}
			encodeAll := engine.ArgBool(args, 1, false)
			padding := engine.ArgInt(args, 2, 4)
			if padding > maxEscapePadding {
				return nil, fmt.Errorf("Padding must be at most %d", maxEscapePadding)
			}
			if padding < 0 {
				padding = 0
			}
			upper := engine.ArgBool(args, 3, true)
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				units := dataformatAUTF16Units(string(data))
				if len(units) > maxBuiltOutput/(len(prefix)+max(padding, 4)) {
					return nil, fmt.Errorf("escaped output would exceed %d bytes", maxBuiltOutput)
				}
				var sb strings.Builder
				for _, unit := range units {
					if !encodeAll && unit >= 0x20 && unit <= 0x7e {
						sb.WriteByte(byte(unit))
						continue
					}
					hex := strconv.FormatUint(uint64(unit), 16)
					if upper {
						hex = strings.ToUpper(hex)
					}
					sb.WriteString(prefix)
					sb.WriteString(dataformatAPadLeft(hex, padding))
				}
				return []byte(sb.String()), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Unescape_Unicode_Characters", Name: "Unescape Unicode Characters", Category: "Data format",
		Description: "Converts Unicode-escaped notation back into characters.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Prefix", Type: "option", Value: "\\u", Options: dataformatAUnicodePrefixes},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			prefix := engine.ArgString(args, 0, "\\u")
			valid := false
			for _, p := range dataformatAUnicodePrefixes {
				if p == prefix {
					valid = true
					break
				}
			}
			if !valid {
				return nil, fmt.Errorf("unknown Unicode escape prefix %q", prefix)
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				units := dataformatAUTF16Units(string(data))
				var out []uint16
				for i := 0; i < len(units); {
					if i+len(prefix)+4 <= len(units) && dataformatAUnitsEqualFold(units[i:i+len(prefix)], prefix) {
						value := uint16(0)
						ok := true
						for j := 0; j < 4; j++ {
							c := byte(units[i+len(prefix)+j])
							v, good := dataformatAQPHexValueByte(c)
							if !good {
								ok = false
								break
							}
							value = value<<4 | uint16(v)
						}
						if ok {
							out = append(out, value)
							i += len(prefix) + 4
							continue
						}
					}
					out = append(out, units[i])
					i++
				}
				return dataformatAUnitsToBytes(out), nil
			})
		},
	})
}

func dataformatAUnitsEqualFold(units []uint16, s string) bool {
	if len(units) != len(s) {
		return false
	}
	for i, u := range units {
		if u > 0x7f || unicode.ToLower(rune(u)) != unicode.ToLower(rune(s[i])) {
			return false
		}
	}
	return true
}

func dataformatAQPHexValueByte(c byte) (byte, bool) {
	if !dataformatAQPHex(c) {
		return 0, false
	}
	return dataformatAQPHexValue(c), true
}

// ---- Smart characters ----

var dataformatASmartChars = map[rune]string{
	'“': "\"", '”': "\"", '„': "\"", '‟': "\"", '″': "\"",
	'‘': "'", '’': "'", '‚': "'", '‛': "'", '′': "'",
	'‐': "-", '‑': "-", '‒': "-", '–': "-", '—': "--", '―': "--",
	'…': "...",
	'©': "(c)", '®': "(r)", '™': "(tm)",
	'←': "<--", '→': "-->", '↑': "^", '↓': "v",
	'↔': "<->", '⇐': "<==", '⇒': "==>", '⇔': "<=>",
	'«': "<<", '»': ">>", '‹': "<", '›': ">",
	'×': "x", '÷': "/", '±': "+/-", '•': "*", '·': ".",
	'\u00a0': " ", '\u2002': " ", '\u2003': " ", '\u2009': " ", '\u200a': " ",
}

func registerDataFormatASmartChars(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Escape_Smart_Characters", Name: "Escape Smart Characters", Category: "Data format",
		Description: "Converts smart typographic Unicode characters into plain ASCII equivalents.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Unmappable characters", Type: "option", Value: "Include", Options: []string{"Include", "Remove", "Replace with '.'"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			unmappable := engine.ArgString(args, 0, "Include")
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var sb strings.Builder
				for _, r := range string(data) {
					if r < 128 {
						sb.WriteRune(r)
						continue
					}
					if replacement, ok := dataformatASmartChars[r]; ok {
						sb.WriteString(replacement)
						continue
					}
					switch unmappable {
					case "Remove":
					case "Replace with '.'":
						sb.WriteByte('.')
					default:
						sb.WriteRune(r)
					}
				}
				return []byte(sb.String()), nil
			})
		},
	})
}
