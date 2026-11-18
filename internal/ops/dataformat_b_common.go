package ops

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf16"
)

// dataformat_bParseJSON reads one JSON value. Integral numbers become int64 so
// that binary serializers emit integer types instead of floating point ones,
// matching what JavaScript's JSON.parse followed by an encoder would do.
func dataformat_bParseJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}
	return dataformat_bNormalizeNumbers(v), nil
}

func dataformat_bNormalizeNumbers(v any) any {
	switch x := v.(type) {
	case json.Number:
		s := string(x)
		if !strings.ContainsAny(s, ".eE") {
			if i, err := strconv.ParseInt(s, 10, 64); err == nil {
				return i
			}
			if u, err := strconv.ParseUint(s, 10, 64); err == nil {
				return u
			}
		}
		if f, err := strconv.ParseFloat(s, 64); err == nil {
			if f == math.Trunc(f) && f >= -9223372036854775808 && f < 9223372036854775808 {
				return int64(f)
			}
			return f
		}
		return s
	case map[string]any:
		for k, val := range x {
			x[k] = dataformat_bNormalizeNumbers(val)
		}
		return x
	case []any:
		for i, val := range x {
			x[i] = dataformat_bNormalizeNumbers(val)
		}
		return x
	default:
		return v
	}
}

// dataformat_bJSONOutput renders JSON the way CyberChef's JSON dish does:
// four-space indentation.
func dataformat_bJSONOutput(v any) ([]byte, error) {
	b, err := json.MarshalIndent(v, "", "    ")
	if err != nil {
		return nil, fmt.Errorf("could not render JSON: %w", err)
	}
	return b, nil
}

func dataformat_bCharsetNames() []string {
	out := make([]string, 0, len(dataformat_bCharsets))
	for _, c := range dataformat_bCharsets {
		out = append(out, c.name)
	}
	return out
}

func dataformat_bCharsetPage(name string) (int, bool) {
	for _, c := range dataformat_bCharsets {
		if c.name == name {
			return c.cp, true
		}
	}
	return 0, false
}

const dataformat_bUTF7Direct = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'(),-./:?"

func dataformat_bUTF7Encode(text string) []byte {
	const b64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var out bytes.Buffer
	for _, r := range text {
		if r < 128 && strings.ContainsRune(dataformat_bUTF7Direct, r) {
			out.WriteByte(byte(r))
			continue
		}
		if r == '+' {
			out.WriteString("+-")
			continue
		}
		units := utf16.Encode([]rune{r})
		for _, u := range units {
			out.WriteByte('+')
			b := []byte{byte(u >> 8), byte(u)}
			out.WriteByte(b64[b[0]>>2])
			out.WriteByte(b64[(b[0]&0x03)<<4|b[1]>>4])
			out.WriteByte(b64[(b[1]&0x0f)<<2])
			out.WriteByte('-')
		}
	}
	return out.Bytes()
}

func dataformat_bUTF7Decode(data []byte) string {
	const b64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	var b strings.Builder
	for i := 0; i < len(data); {
		if data[i] != '+' {
			b.WriteByte(data[i])
			i++
			continue
		}
		if i+1 < len(data) && data[i+1] == '-' {
			b.WriteByte('+')
			i += 2
			continue
		}
		j := i + 1
		for j < len(data) && strings.IndexByte(b64, data[j]) >= 0 {
			j++
		}
		if j == i+1 {
			b.WriteByte('+')
			i++
			continue
		}
		chunk := data[i+1 : j]
		if j < len(data) && data[j] == '-' {
			j++
		}
		var units []byte
		var acc uint32
		bits := 0
		for _, c := range chunk {
			acc = acc<<6 | uint32(strings.IndexByte(b64, c))
			bits += 6
			if bits >= 8 {
				bits -= 8
				units = append(units, byte(acc>>uint(bits)))
				acc &= (1 << uint(bits)) - 1
			}
		}
		u := make([]uint16, 0, len(units)/2)
		for k := 0; k+1 < len(units); k += 2 {
			u = append(u, uint16(units[k])<<8|uint16(units[k+1]))
		}
		b.WriteString(string(utf16.Decode(u)))
		i = j
	}
	return b.String()
}

// Rison ---------------------------------------------------------------------

// dataformat_bRisonEncode serialises a JSON-like value as Rison. Object keys
// are sorted, matching the reference implementation.
func dataformat_bRisonEncode(v any) string {
	switch x := v.(type) {
	case nil:
		return "!n"
	case bool:
		if x {
			return "!t"
		}
		return "!f"
	case string:
		return dataformat_bRisonQuoteString(x)
	case float64:
		return dataformat_bRisonNumber(x)
	case int:
		return dataformat_bRisonNumber(float64(x))
	case int64:
		return dataformat_bRisonNumber(float64(x))
	case uint64:
		return dataformat_bRisonNumber(float64(x))
	case []any:
		parts := make([]string, 0, len(x))
		for _, e := range x {
			parts = append(parts, dataformat_bRisonEncode(e))
		}
		return "!(" + strings.Join(parts, ",") + ")"
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, dataformat_bRisonQuoteString(k)+":"+dataformat_bRisonEncode(x[k]))
		}
		return "(" + strings.Join(parts, ",") + ")"
	default:
		return dataformat_bRisonQuoteString(fmt.Sprint(v))
	}
}

func dataformat_bRisonNumber(f float64) string {
	if math.IsNaN(f) || math.IsInf(f, 0) {
		return "!n"
	}
	s := strconv.FormatFloat(f, 'g', -1, 64)
	return strings.Replace(s, "e+", "e", 1)
}

func dataformat_bRisonQuoteString(s string) string {
	if s == "" {
		return "''"
	}
	id := true
	for i, r := range s {
		if r > 0x7f || strings.ContainsRune(" '!:(),*@$", r) || (i == 0 && strings.ContainsRune("-0123456789", r)) {
			id = false
			break
		}
	}
	if id {
		return s
	}
	var b strings.Builder
	b.WriteByte('\'')
	for _, r := range s {
		if r == '\'' || r == '!' {
			b.WriteByte('!')
		}
		b.WriteRune(r)
	}
	b.WriteByte('\'')
	return b.String()
}

// dataformat_bRisonEncodeURI applies the URI-safe quoting used by Rison's
// encode_uri variant: encodeURIComponent, but with a few characters restored
// and spaces written as '+'.
func dataformat_bRisonEncodeURI(s string) string {
	const safe = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_.!~*'(),:@$/ "
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c == ' ':
			b.WriteByte('+')
		case strings.IndexByte(safe, c) >= 0:
			b.WriteByte(c)
		default:
			b.WriteByte('%')
			b.WriteByte("0123456789ABCDEF"[c>>4])
			b.WriteByte("0123456789ABCDEF"[c&15])
		}
	}
	return b.String()
}

// dataformat_bRisonDecode parses a Rison value and returns the offset just
// after the parsed value.
func dataformat_bRisonDecode(s string, i int) (any, int, error) {
	if i >= len(s) {
		return nil, i, fmt.Errorf("unexpected end of Rison input")
	}
	switch s[i] {
	case '!':
		if i+1 >= len(s) {
			return nil, i, fmt.Errorf("incomplete Rison literal")
		}
		switch s[i+1] {
		case 't':
			return true, i + 2, nil
		case 'f':
			return false, i + 2, nil
		case 'n':
			return nil, i + 2, nil
		case '(':
			return dataformat_bRisonDecodeArray(s, i+2)
		default:
			return nil, i, fmt.Errorf("unknown Rison literal !%c", s[i+1])
		}
	case '\'':
		return dataformat_bRisonDecodeString(s, i+1)
	case '(':
		return dataformat_bRisonDecodeObject(s, i+1)
	}
	j := i
	for j < len(s) && !strings.ContainsRune(":,()", rune(s[j])) {
		j++
	}
	token := s[i:j]
	if f, err := strconv.ParseFloat(token, 64); err == nil {
		return f, j, nil
	}
	return token, j, nil
}

func dataformat_bRisonDecodeString(s string, i int) (any, int, error) {
	var b strings.Builder
	for i < len(s) {
		c := s[i]
		if c == '\'' {
			return b.String(), i + 1, nil
		}
		if c == '!' {
			i++
			if i >= len(s) || (s[i] != '!' && s[i] != '\'') {
				return nil, i, fmt.Errorf("invalid Rison string escape")
			}
			b.WriteByte(s[i])
			i++
			continue
		}
		b.WriteByte(c)
		i++
	}
	return nil, i, fmt.Errorf("unterminated Rison string")
}

func dataformat_bRisonDecodeArray(s string, i int) (any, int, error) {
	out := []any{}
	for {
		if i >= len(s) {
			return nil, i, fmt.Errorf("unterminated Rison array")
		}
		if s[i] == ')' {
			return out, i + 1, nil
		}
		v, j, err := dataformat_bRisonDecode(s, i)
		if err != nil {
			return nil, i, err
		}
		out = append(out, v)
		i = j
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
}

func dataformat_bRisonDecodeObject(s string, i int) (any, int, error) {
	out := map[string]any{}
	for {
		if i >= len(s) {
			return nil, i, fmt.Errorf("unterminated Rison object")
		}
		if s[i] == ')' {
			return out, i + 1, nil
		}
		key, j, err := dataformat_bRisonDecode(s, i)
		if err != nil {
			return nil, i, err
		}
		i = j
		if i >= len(s) || s[i] != ':' {
			return nil, i, fmt.Errorf("expected ':' in Rison object")
		}
		i++
		val, j, err := dataformat_bRisonDecode(s, i)
		if err != nil {
			return nil, i, err
		}
		out[fmt.Sprint(key)] = val
		i = j
		if i < len(s) && s[i] == ',' {
			i++
		}
	}
}

// dataformat_bBase64Alphabet converts a CyberChef alphabet specification into
// a standard Go base64 alphabet, returning the padding rune (or 0 for none).
func dataformat_bBase64Alphabet(spec string) (*base64.Encoding, byte, error) {
	s := strings.TrimSpace(spec)
	if s == "" {
		s = "A-Za-z0-9+/="
	}
	// Decode the simple "A-Za-z0-9+/" style range notation used by CyberChef.
	var chars []byte
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			chars = append(chars, s[i+1])
			i++
			continue
		}
		if i+2 < len(s) && s[i+1] == '-' {
			for c := s[i]; c <= s[i+2]; c++ {
				chars = append(chars, c)
			}
			i += 2
			continue
		}
		chars = append(chars, s[i])
	}
	var pad byte
	if len(chars) == 65 {
		pad = chars[64]
		chars = chars[:64]
	}
	if len(chars) != 64 {
		return nil, 0, fmt.Errorf("base64 alphabet must contain 64 characters (plus optional padding)")
	}
	enc := base64.NewEncoding(string(chars))
	if pad == 0 {
		enc = enc.WithPadding(base64.NoPadding)
	} else {
		enc = enc.WithPadding(rune(pad))
	}
	return enc, pad, nil
}
