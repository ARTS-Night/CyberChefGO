package ops

import (
	"context"
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf16"

	"cyberchefgo/internal/engine"
)

// dataformatAReadAll reads a whole stream into memory. Operations that need
// the complete input (block checksums, big-number parsing, whole-string
// transforms) use this helper. The engine caps source inputs well below this.
func dataformatAReadAll(ctx context.Context, in *engine.Stream) ([]byte, error) {
	const max = 64 << 20
	r := engine.CtxReader{Ctx: ctx, R: in.Reader}
	buf := make([]byte, engine.BufSize)
	var out []byte
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, err := r.Read(buf)
		if n > 0 {
			out = append(out, buf[:n]...)
			if len(out) > max {
				return nil, fmt.Errorf("%w: input exceeds %d bytes", engine.ErrLimitExceeded, max)
			}
		}
		if err == io.EOF {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
	}
}

// dataformatAWhole runs a whole-input transform and wraps the result.
func dataformatAWhole(ctx context.Context, in *engine.Stream, fn func([]byte) ([]byte, error)) (*engine.Stream, error) {
	data, err := dataformatAReadAll(ctx, in)
	if err != nil {
		return nil, err
	}
	out, err := fn(data)
	if err != nil {
		return nil, err
	}
	return engine.FromBytes(out), nil
}

// dataformatADelim maps CyberChef delimiter option names to their text.
func dataformatADelim(name string) (string, error) {
	switch name {
	case "Space":
		return " ", nil
	case "Percent":
		return "%", nil
	case "Comma":
		return ",", nil
	case "Semi-colon":
		return ";", nil
	case "Colon":
		return ":", nil
	case "Tab":
		return "\t", nil
	case "Line feed":
		return "\n", nil
	case "CRLF":
		return "\r\n", nil
	case "Forward slash":
		return "/", nil
	case "Backslash":
		return "\\", nil
	case "None", "Nothing (separate chars)", "":
		return "", nil
	default:
		return "", fmt.Errorf("unknown delimiter %q", name)
	}
}

var dataformatADelimOptions = []string{"Space", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF"}

// dataformatAExpandAlphabet expands CyberChef alphRange strings such as
// "!-u", "0-9a-zA-Z" and `.\-:` (a backslash escapes a literal dash).
func dataformatAExpandAlphabet(spec string) ([]byte, error) {
	var out []byte
	for i := 0; i < len(spec); i++ {
		c := spec[i]
		if c == '\\' && i+1 < len(spec) {
			out = append(out, spec[i+1])
			i++
			continue
		}
		if i+2 < len(spec) && spec[i+1] == '-' && spec[i+2] >= c {
			for x := int(c); x <= int(spec[i+2]); x++ {
				out = append(out, byte(x))
			}
			i += 2
			continue
		}
		out = append(out, c)
	}
	return out, nil
}

func dataformatAUniqueBytes(b []byte) bool {
	seen := [256]bool{}
	for _, c := range b {
		if seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}

const dataformatADigits = "0123456789abcdefghijklmnopqrstuvwxyz"

func dataformatADigitValue(c byte) (int, bool) {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0'), true
	case c >= 'a' && c <= 'z':
		return int(c-'a') + 10, true
	case c >= 'A' && c <= 'Z':
		return int(c-'A') + 10, true
	default:
		return 0, false
	}
}

// dataformatAUTF16Units returns the UTF-16 code units of a UTF-8 string,
// matching CyberChef's JS string indexing for text-based operations.
func dataformatAUTF16Units(s string) []uint16 {
	return utf16.Encode([]rune(s))
}

func dataformatAUnitsToBytes(units []uint16) []byte {
	return []byte(string(utf16.Decode(units)))
}

// dataformatABigIntDecimal parses a (possibly signed) decimal integer.
func dataformatABigIntDecimal(s string) (*big.Int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, fmt.Errorf("input must be a number")
	}
	if n, ok := new(big.Int).SetString(s, 10); ok {
		return n, nil
	}
	return nil, fmt.Errorf("input must be a number")
}

// dataformatAFormatRat renders a rational with at most places decimals,
// trimming trailing zeros as bignumber.js does by default.
func dataformatAFormatRat(r *big.Rat, places int) string {
	if places < 0 {
		places = 20
	}
	neg := r.Sign() < 0
	a := new(big.Rat).Abs(r)
	scale := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(places)), nil)
	num := new(big.Int).Mul(a.Num(), scale)
	q, rem := new(big.Int).QuoRem(num, a.Denom(), new(big.Int))
	// Round half up on the first discarded digit.
	twice := new(big.Int).Mul(rem, big.NewInt(2))
	if twice.Cmp(a.Denom()) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	s := q.String()
	for len(s) <= places {
		s = "0" + s
	}
	intPart := s[:len(s)-places]
	frac := strings.TrimRight(s[len(s)-places:], "0")
	out := intPart
	if frac != "" {
		out += "." + frac
	}
	if neg && out != "0" {
		out = "-" + out
	}
	return out
}

// dataformatAFormatFloatNumber emulates JS Number#toString for the float64
// values produced by To Float (a 4-byte IEEE754 value has already been widened
// to a float64, so the shortest representation must use 64-bit precision).
func dataformatAFormatFloatNumber(f float64) string {
	if math.IsNaN(f) {
		return "NaN"
	}
	if math.IsInf(f, 1) {
		return "Infinity"
	}
	if math.IsInf(f, -1) {
		return "-Infinity"
	}
	if f == 0 {
		return "0"
	}
	s := strconv.FormatFloat(f, 'e', -1, 64)
	i := strings.IndexByte(s, 'e')
	if i < 0 {
		return s
	}
	mantissa, expStr := s[:i], s[i+1:]
	exp, err := strconv.Atoi(expStr)
	if err != nil {
		return s
	}
	sign := ""
	if strings.HasPrefix(mantissa, "-") {
		sign, mantissa = "-", mantissa[1:]
	}
	digits := strings.ReplaceAll(mantissa, ".", "")
	// ECMAScript uses fixed notation for 1e-6 <= |x| < 1e21.
	if exp >= -6 && exp < 21 {
		var fixed string
		switch {
		case exp >= 0:
			if len(digits) <= exp+1 {
				fixed = digits + strings.Repeat("0", exp+1-len(digits))
			} else {
				fixed = digits[:exp+1] + "." + digits[exp+1:]
			}
		default:
			fixed = "0." + strings.Repeat("0", -exp-1) + digits
		}
		return sign + fixed
	}
	eSign := "+"
	if exp < 0 {
		eSign, exp = "-", -exp
	}
	return sign + mantissa + "e" + eSign + strconv.Itoa(exp)
}
