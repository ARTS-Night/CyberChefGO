package ops

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"html"
	"math"
	"math/big"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cyberchefgo/internal/engine"
)

var otherDates = regexp.MustCompile(`(?:19|20)\d\d[- /.](?:0[1-9]|1[012])[- /.](?:0[1-9]|[12][0-9]|3[01])|(?:0[1-9]|[12][0-9]|3[01])[- /.](?:0[1-9]|1[012])[- /.](?:19|20)\d\d`)
var otherTags = regexp.MustCompile(`<[^>]*>`)
var otherUnits = []string{"Seconds (s)", "Milliseconds (ms)", "Microseconds (μs)", "Nanoseconds (ns)"}
var otherFormats = []string{"Decimal", "Hex (big endian)", "Hex (little endian)"}

func registerOtherExtra(reg *engine.Registry) {
	add := func(id, name, category string, ingredients []engine.Ingredient, fn func([]byte, []any) (string, error)) {
		register(reg, engine.Operation{ID: id, Name: name, Category: category, Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) { s, e := fn(b, args); return []byte(s), e })
		}})
	}
	option := func(name string, values []string) engine.Ingredient {
		return engine.Ingredient{Name: name, Type: "option", Value: values[0], Options: values}
	}
	number := func(name string, value int) engine.Ingredient {
		return engine.Ingredient{Name: name, Type: "number", Value: value}
	}
	add("Entropy", "Entropy", "Other", []engine.Ingredient{option("Visualisation", []string{"Shannon scale", "Histogram (Bar)", "Histogram (Line)", "Curve", "Image"})}, func(b []byte, a []any) (string, error) {
		if engine.ArgString(a, 0, "Shannon scale") != "Shannon scale" {
			return "", fmt.Errorf("entropy visualisation is not supported")
		}
		var c [256]int
		for _, v := range b {
			c[v]++
		}
		var x float64
		for _, n := range c {
			if n > 0 {
				p := float64(n) / float64(len(b))
				x -= p * math.Log2(p)
			}
		}
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	})
	add("Index_of_Coincidence", "Index of Coincidence", "Other", nil, func(b []byte, _ []any) (string, error) {
		var c [26]int
		n := 0
		for _, v := range strings.ToLower(string(b)) {
			if v >= 'a' && v <= 'z' {
				c[v-'a']++
				n++
			}
		}
		total := 0
		for _, v := range c {
			total += v * (v - 1)
		}
		if n < 2 {
			return "0", nil
		}
		return strconv.FormatFloat(float64(total)/float64(n*(n-1)), 'f', -1, 64), nil
	})
	add("Chi_Square", "Chi Square", "Other", nil, func(b []byte, _ []any) (string, error) {
		var c [256]int
		for _, v := range b {
			c[v]++
		}
		var x float64
		if len(b) > 0 {
			e := float64(len(b)) / 256
			for _, n := range c {
				if n > 0 {
					x += math.Pow(float64(n)-e, 2) / e
				}
			}
		}
		return strconv.FormatFloat(x, 'f', -1, 64), nil
	})
	add("Haversine_distance", "Haversine distance", "Other", nil, func(b []byte, _ []any) (string, error) {
		p := strings.Split(string(b), ",")
		if len(p) != 4 {
			return "", fmt.Errorf("expected lat1, lng1, lat2, lng2")
		}
		var v [4]float64
		for i := range v {
			n, e := strconv.ParseFloat(strings.TrimSpace(p[i]), 64)
			if e != nil {
				return "", e
			}
			v[i] = n * math.Pi / 180
		}
		d1, d2 := v[2]-v[0], v[3]-v[1]
		x := math.Pow(math.Sin(d1/2), 2) + math.Cos(v[0])*math.Cos(v[2])*math.Pow(math.Sin(d2/2), 2)
		x = math.Min(1, math.Max(0, x))
		return strconv.FormatFloat(12742000*math.Asin(math.Sqrt(x)), 'f', -1, 64), nil
	})
	add("HTML_To_Text", "HTML To Text", "Other", nil, func(b []byte, _ []any) (string, error) {
		return html.UnescapeString(otherTags.ReplaceAllString(string(b), "")), nil
	})
	add("Extract_dates", "Extract dates", "Extractors", []engine.Ingredient{{Name: "Display total", Type: "boolean", Value: false}}, func(b []byte, a []any) (string, error) {
		m := otherDates.FindAllString(string(b), -1)
		s := strings.Join(m, "\n")
		if engine.ArgBool(a, 0, false) {
			s = fmt.Sprintf("Total found: %d\n\n%s", len(m), s)
		}
		return s, nil
	})
	add("Generate_De_Bruijn_Sequence", "Generate De Bruijn Sequence", "Other", []engine.Ingredient{number("Alphabet size (k)", 2), number("Key length (n)", 3)}, func(_ []byte, a []any) (string, error) {
		k, n := engine.ArgInt(a, 0, 2), engine.ArgInt(a, 1, 3)
		if k < 2 || k > 9 || n < 2 || n > 16 || math.Pow(float64(k), float64(n)) > 50000 {
			return "", fmt.Errorf("invalid sequence size")
		}
		state := make([]int, k*n+1)
		var out strings.Builder
		var walk func(int, int)
		walk = func(t, p int) {
			if t > n {
				if n%p == 0 {
					for j := 1; j <= p; j++ {
						out.WriteByte(byte('0' + state[j]))
					}
				}
				return
			}
			state[t] = state[t-p]
			walk(t+1, p)
			for j := state[t-p] + 1; j < k; j++ {
				state[t] = j
				walk(t+1, t)
			}
		}
		walk(1, 1)
		return out.String(), nil
	})
	add("Generate_UUID", "Generate UUID", "Other", []engine.Ingredient{{Name: "Version", Type: "option", Value: "v4", Options: []string{"v1", "v3", "v4", "v5", "v6", "v7"}}, {Name: "Namespace", Type: "string", Value: "1b671a64-40d5-491e-99b0-da01ff1f3341"}}, func(_ []byte, a []any) (string, error) {
		if engine.ArgString(a, 0, "v4") != "v4" {
			return "", fmt.Errorf("only UUID v4 is supported")
		}
		var b [16]byte
		if _, e := rand.Read(b[:]); e != nil {
			return "", e
		}
		b[6] = b[6]&15 | 64
		b[8] = b[8]&63 | 128
		return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:]), nil
	})
	add("Pseudo-Random_Integer_Generator", "Pseudo-Random Integer Generator", "Other", []engine.Ingredient{number("Number of Integers", 1), number("Min Value", 0), number("Max Value", 99), option("Delimiter", []string{"Space", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF"}), option("Output", []string{"Raw", "Hex", "Decimal"})}, func(_ []byte, a []any) (string, error) {
		count, min, max := engine.ArgInt(a, 0, 1), engine.ArgInt(a, 1, 0), engine.ArgInt(a, 2, 99)
		if count < 1 || count > 1000000 || min > max || int64(min) < -9007199254740991 || int64(max) > 9007199254740991 || int64(max)-int64(min) >= 9007199254740992 {
			return "", fmt.Errorf("invalid random integer range or count")
		}
		delim := map[string]string{"Space": " ", "Comma": ",", "Semi-colon": ";", "Colon": ":", "Line feed": "\n", "CRLF": "\r\n"}[engine.ArgString(a, 3, "Space")]
		output := engine.ArgString(a, 4, "Raw")
		vals := make([]string, count)
		bound := big.NewInt(int64(max) - int64(min) + 1)
		for i := range vals {
			n, e := rand.Int(rand.Reader, bound)
			if e != nil {
				return "", e
			}
			v := n.Int64() + int64(min)
			switch output {
			case "Raw":
				vals[i] = string(rune(uint16(v)))
			case "Hex":
				vals[i] = strconv.FormatInt(v, 16)
			case "Decimal":
				vals[i] = strconv.FormatInt(v, 10)
			default:
				return "", fmt.Errorf("invalid output format")
			}
		}
		if output == "Raw" {
			delim = ""
		}
		return strings.Join(vals, delim), nil
	})
	hotpArgs := []engine.Ingredient{{Name: "Name", Type: "string", Value: ""}, number("Code length", 6), number("Counter", 0)}
	add("Generate_HOTP", "Generate HOTP", "Other", hotpArgs, func(b []byte, a []any) (string, error) { return otherOTP(b, a, false) })
	add("Generate_TOTP", "Generate TOTP", "Other", []engine.Ingredient{{Name: "Name", Type: "string", Value: ""}, number("Code length", 6), number("Epoch offset (T0)", 0), number("Interval (T1)", 30)}, func(b []byte, a []any) (string, error) { return otherOTP(b, a, true) })
	add("From_UNIX_Timestamp", "From UNIX Timestamp", "Date / Time", []engine.Ingredient{option("Units", otherUnits)}, func(b []byte, a []any) (string, error) {
		v, e := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		if e != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return "", fmt.Errorf("invalid timestamp")
		}
		u := engine.ArgString(a, 0, otherUnits[0])
		scale := otherScale(u)
		if scale == 0 {
			return "", fmt.Errorf("invalid units")
		}
		v /= scale
		sec, frac := math.Modf(v)
		t := time.Unix(int64(sec), int64(frac*1e9)).UTC()
		layout := "Mon 2 January 2006 15:04:05"
		if u != otherUnits[0] {
			layout += ".000"
		}
		return t.Format(layout) + " UTC", nil
	})
	add("To_UNIX_Timestamp", "To UNIX Timestamp", "Date / Time", []engine.Ingredient{option("Units", otherUnits), {Name: "Treat as UTC", Type: "boolean", Value: true}, {Name: "Show parsed datetime", Type: "boolean", Value: true}}, func(b []byte, a []any) (string, error) {
		t, e := otherParse(string(b))
		if e != nil {
			return "", e
		}
		u := engine.ArgString(a, 0, otherUnits[0])
		scale := otherScale(u)
		if scale == 0 {
			return "", fmt.Errorf("invalid units")
		}
		var v int64
		switch u {
		case otherUnits[0]:
			v = t.Unix()
		case otherUnits[1]:
			v = t.UnixMilli()
		case otherUnits[2]:
			v = t.UnixMilli() * 1000
		case otherUnits[3]:
			v = t.UnixMilli() * 1000000
		}
		s := strconv.FormatInt(v, 10)
		if engine.ArgBool(a, 2, true) {
			s += " (" + t.UTC().Format("Mon 2 January 2006 15:04:05") + " UTC)"
		}
		return s, nil
	})
	for _, reverse := range []bool{false, true} {
		id, name, unit, format := "Windows_Filetime_to_UNIX_Timestamp", "Windows Filetime to UNIX Timestamp", "Output units", "Input format"
		if reverse {
			id, name, unit, format = "UNIX_Timestamp_to_Windows_Filetime", "UNIX Timestamp to Windows Filetime", "Input units", "Output format"
		}
		rev := reverse
		add(id, name, "Date / Time", []engine.Ingredient{option(unit, otherUnits), option(format, otherFormats)}, func(b []byte, a []any) (string, error) {
			return otherFiletime(strings.TrimSpace(string(b)), engine.ArgString(a, 0, otherUnits[0]), engine.ArgString(a, 1, otherFormats[0]), rev)
		})
	}
}

func otherScale(s string) float64 {
	switch s {
	case otherUnits[0]:
		return 1
	case otherUnits[1]:
		return 1e3
	case otherUnits[2]:
		return 1e6
	case otherUnits[3]:
		return 1e9
	}
	return 0
}
func otherParse(s string) (time.Time, error) {
	for _, f := range []string{time.RFC3339Nano, "2006-01-02 15:04:05", "2006-01-02", "Mon, 02 Jan 2006 15:04:05 MST"} {
		if t, e := time.Parse(f, strings.TrimSpace(s)); e == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("invalid date")
}
func otherOTP(b []byte, a []any, totp bool) (string, error) {
	secret := strings.ToUpper(strings.Join(strings.Fields(string(b)), ""))
	key, e := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(strings.TrimRight(secret, "="))
	if e != nil {
		return "", e
	}
	digits := engine.ArgInt(a, 1, 6)
	counter := engine.ArgInt(a, 2, 0)
	if digits < 1 || digits > 9 || counter < 0 {
		return "", fmt.Errorf("invalid OTP parameters")
	}
	kind := "hotp"
	query := url.Values{"secret": {secret}, "algorithm": {"SHA1"}, "digits": {strconv.Itoa(digits)}}
	if totp {
		period := engine.ArgInt(a, 3, 30)
		if period <= 0 {
			return "", fmt.Errorf("invalid period")
		}
		counter = int((time.Now().Unix() - int64(counter)) / int64(period))
		if counter < 0 {
			return "", fmt.Errorf("invalid epoch")
		}
		kind = "totp"
		query.Set("period", strconv.Itoa(period))
	} else {
		query.Set("counter", strconv.Itoa(counter))
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(counter))
	h := hmac.New(sha1.New, key)
	h.Write(buf[:])
	sum := h.Sum(nil)
	off := int(sum[len(sum)-1] & 15)
	code := binary.BigEndian.Uint32(sum[off:off+4]) & 0x7fffffff
	mod := uint32(1)
	for i := 0; i < digits; i++ {
		mod *= 10
	}
	return fmt.Sprintf("URI: otpauth://%s/%s?%s\n\nPassword: %0*d", kind, url.PathEscape(engine.ArgString(a, 0, "")), query.Encode(), digits, code%mod), nil
}
func otherFiletime(s, u, f string, reverse bool) (string, error) {
	if s == "" {
		return "", nil
	}
	scale := otherScale(u)
	if scale == 0 {
		return "", fmt.Errorf("invalid units")
	}
	if !reverse && strings.HasPrefix(f, "Hex") {
		if f == otherFormats[2] {
			if len(s)%2 != 0 {
				s = "0" + s
			}
			var parts []string
			for i := len(s); i > 0; i -= 2 {
				parts = append(parts, s[i-2:i])
			}
			s = strings.Join(parts, "")
		}
		n, ok := new(big.Int).SetString(s, 16)
		if !ok {
			return "", fmt.Errorf("invalid filetime")
		}
		s = n.String()
	}
	v, ok := new(big.Rat).SetString(s)
	if !ok {
		return "", fmt.Errorf("invalid timestamp")
	}
	offset := new(big.Rat).SetInt64(116444736000000000)
	factor := new(big.Rat).SetFloat64(1e7 / scale)
	if reverse {
		v.Mul(v, factor)
		v.Add(v, offset)
	} else {
		v.Sub(v, offset)
		v.Quo(v, factor)
	}
	if reverse && strings.HasPrefix(f, "Hex") {
		if !v.IsInt() || v.Sign() < 0 {
			return "", fmt.Errorf("filetime must be a nonnegative integer")
		}
		s = v.Num().Text(16)
		if f == otherFormats[2] {
			if len(s)%2 != 0 {
				s = "0" + s
			}
			var parts []string
			for i := len(s); i > 0; i -= 2 {
				parts = append(parts, s[i-2:i])
			}
			s = strings.Join(parts, "")
		}
		return s, nil
	}
	s = v.FloatString(8)
	s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	if s == "-0" {
		s = "0"
	}
	return s, nil
}
