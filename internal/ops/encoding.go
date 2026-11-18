package ops

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"

	"cyberchefgo/internal/engine"
)

// parseAlphabet mirrors CyberChef's Utils.expandAlphRange for ASCII alphabets.
// Ranges are only recognised when a dash is followed by a third character, so
// a trailing dash (as in y64) stays literal. A backslash followed by a dash is
// the documented way to include a literal dash inside a range-bearing string.
func parseAlphabet(spec string) ([]byte, byte, error) {
	if spec == "0-9a-zA-z+/=" {
		spec = "0-9a-zA-Z+/="
	}
	var expanded []byte
	for i := 0; i < len(spec); i++ {
		c := spec[i]
		if i < len(spec)-2 && c != '\\' && spec[i+1] == '-' {
			for x := int(c); x <= int(spec[i+2]); x++ {
				expanded = append(expanded, byte(x))
			}
			i += 2
			continue
		}
		if i < len(spec)-2 && c == '\\' && spec[i+1] == '-' {
			expanded = append(expanded, '-')
			i++
			continue
		}
		expanded = append(expanded, c)
	}
	switch len(expanded) {
	case 64:
		return expanded, 0, nil
	case 65:
		return expanded[:64], expanded[64], nil
	default:
		return nil, 0, fmt.Errorf("unsupported Base64 alphabet %q (expanded to %d characters)", spec, len(expanded))
	}
}

func b64Alphabet(spec string) ([]byte, byte, [256]int8, error) {
	a, pad, err := parseAlphabet(spec)
	if err != nil {
		return nil, 0, [256]int8{}, err
	}
	var table [256]int8
	for i := range table {
		table[i] = -1
	}
	for i, c := range a {
		table[c] = int8(i)
	}
	return a, pad, table, nil
}

func base64EncodeBlock(a []byte, pad byte, b []byte, n int) []byte {
	second := byte(0)
	if n > 1 {
		second = b[1]
	}
	out := []byte{
		a[b[0]>>2],
		a[((b[0]&0x03)<<4)|(second>>4)],
	}
	if n > 1 {
		third := byte(0)
		if n > 2 {
			third = b[2]
		}
		out = append(out, a[((second&0x0f)<<2)|(third>>6)])
	} else if pad != 0 {
		out = append(out, pad)
	}
	if n > 2 {
		out = append(out, a[b[2]&0x3f])
	} else if pad != 0 {
		out = append(out, pad)
	}
	return out
}

func base64DecodeAll(s, alphabet string, removeNon bool) ([]byte, error) {
	a, pad, table, err := b64Alphabet(alphabet)
	_ = pad
	if err != nil {
		return nil, err
	}
	var group []byte
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		v := table[c]
		if v < 0 {
			if removeNon {
				continue
			}
			return nil, fmt.Errorf("invalid Base64 character %q", c)
		}
		group = append(group, byte(v))
		if len(group) == 4 {
			out = append(out, decodeB64Group(a, group, 4)...)
			group = group[:0]
		}
	}
	if len(group) > 0 {
		out = append(out, decodeB64Group(a, group, len(group))...)
	}
	return out, nil
}

func decodeB64Group(_ []byte, g []byte, n int) []byte {
	switch n {
	case 4:
		return []byte{g[0]<<2 | g[1]>>4, g[1]<<4 | g[2]>>2, g[2]<<6 | g[3]}
	case 3:
		return []byte{g[0]<<2 | g[1]>>4, g[1]<<4 | g[2]>>2}
	case 2:
		return []byte{g[0]<<2 | g[1]>>4}
	default:
		return nil
	}
}

func registerEncoding(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Base64", Name: "To Base64", Category: "Data format",
		Description: "Encodes raw data into an ASCII Base64 string (CyberChef-compatible alphabets).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{{Name: "Alphabet", Type: "option", Value: "A-Za-z0-9+/=", Options: []string{
			"A-Za-z0-9+/=", "A-Za-z0-9-_", "A-Za-z0-9+\\-=", "./0-9A-Za-z=", "A-Za-z0-9_.", "A-Za-z0-9._-", "0-9a-zA-Z+/=", "0-9A-Za-z+/=",
		}}},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			spec := engine.ArgString(args, 0, "A-Za-z0-9+/=")
			a, pad, _, err := b64Alphabet(spec)
			if err != nil {
				return nil, err
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) (result error) {
				buffered := bufio.NewWriterSize(w, engine.BufSize)
				w = buffered
				defer func() {
					if result == nil {
						result = buffered.Flush()
					}
				}()
				carry := make([]byte, 0, 3)
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						carry = append(carry, buf[i])
						if len(carry) == 3 {
							if werr := memoryWriteBase64(buffered, a, pad, carry); werr != nil {
								return werr
							}
							carry = carry[:0]
						}
					}
					if err == io.EOF {
						if len(carry) > 0 {
							if werr := memoryWriteBase64(buffered, a, pad, carry); werr != nil {
								return werr
							}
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
		ID: "From_Base64", Name: "From Base64", Category: "Data format",
		Description: "Decodes an ASCII Base64 string back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Alphabet", Type: "option", Value: "A-Za-z0-9+/=", Options: []string{
				"A-Za-z0-9+/=", "A-Za-z0-9-_", "A-Za-z0-9+\\-=", "./0-9A-Za-z=", "A-Za-z0-9_.", "A-Za-z0-9._-", "0-9a-zA-Z+/=", "0-9A-Za-z+/=",
			}},
			{Name: "Remove non-alphabet chars", Type: "boolean", Value: true},
			{Name: "Strict mode", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			spec := engine.ArgString(args, 0, "A-Za-z0-9+/=")
			removeNon := engine.ArgBool(args, 1, true)
			strict := engine.ArgBool(args, 2, false)
			_, pad, table, err := b64Alphabet(spec)
			if err != nil {
				return nil, err
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) (result error) {
				buffered := bufio.NewWriterSize(w, engine.BufSize)
				w = buffered
				defer func() {
					if result == nil {
						result = buffered.Flush()
					}
				}()
				group := make([]byte, 0, 4)
				done := false
				flush := func() error {
					if len(group) > 1 {
						return memoryWriteBase64Decoded(buffered, group)
					}
					return nil
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n && !done; i++ {
						c := buf[i]
						if pad != 0 && c == pad {
							if e := flush(); e != nil {
								return e
							}
							done = true
							continue
						}
						v := table[c]
						if v < 0 {
							if strict && !isSpace(c) {
								return fmt.Errorf("invalid Base64 character %q in strict mode", c)
							}
							continue // whitespace and non-alphabet chars are ignored
						}
						if len(group) == 4 {
							if e := flush(); e != nil {
								return e
							}
							group = group[:0]
						}
						group = append(group, byte(v))
						if len(group) == 4 {
							if e := memoryWriteBase64Decoded(buffered, group); e != nil {
								return e
							}
							group = group[:0]
						}
					}
					_ = removeNon
					if err == io.EOF {
						if !done {
							return flush()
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
		ID: "To_Hex", Name: "To Hex", Category: "Data format",
		Description: "Converts bytes to hexadecimal with a configurable delimiter.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Delimiter", Type: "option", Value: "None", Options: []string{"Space", "Percent", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF", "0x", "0x with comma", "\\x", "None"}},
			{Name: "Bytes per line", Type: "number", Value: float64(0), Min: floatPtr(0), Hint: "0 = no line breaks"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim := engine.ArgString(args, 0, "Space")
			perLine := engine.ArgInt(args, 1, 0)
			sep, prefix, err := hexDelimiter(delim)
			if err != nil {
				return nil, err
			}
			digits := []byte("0123456789abcdef")
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) (result error) {
				buffered := bufio.NewWriterSize(w, engine.BufSize)
				w = buffered
				defer func() {
					if result == nil {
						result = buffered.Flush()
					}
				}()
				first := true
				line := 0
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						if !first {
							if _, e := io.WriteString(w, sep); e != nil {
								return e
							}
						}
						if _, e := io.WriteString(w, prefix); e != nil {
							return e
						}
						b := buf[i]
						if e := buffered.WriteByte(digits[b>>4]); e != nil {
							return e
						}
						if e := buffered.WriteByte(digits[b&0x0f]); e != nil {
							return e
						}
						first = false
						line++
						if perLine > 0 && line >= perLine {
							if _, e := io.WriteString(w, "\n"); e != nil {
								return e
							}
							line = 0
							first = true
						}
					}
					if err == io.EOF {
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
		ID: "From_Hex", Name: "From Hex", Category: "Data format",
		Description: "Converts a hexadecimal byte string back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Delimiter", Type: "option", Value: "Auto", Options: []string{"Auto", "Space", "Percent", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF", "0x", "0x with comma", "\\x", "None"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) (result error) {
				buffered := bufio.NewWriterSize(w, engine.BufSize)
				w = buffered
				defer func() {
					if result == nil {
						result = buffered.Flush()
					}
				}()
				var high byte = 0xff
				emit := func(c byte) error {
					v, ok := hexVal(c)
					if !ok {
						return nil // separators and prefixes are ignored
					}
					if high == 0xff {
						high = v
						return nil
					}
					err := buffered.WriteByte(high<<4 | v)
					high = 0xff
					return err
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						if e := emit(buf[i]); e != nil {
							return e
						}
					}
					if err == io.EOF {
						return nil
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})

	registerBinary(reg)
	registerURL(reg)
	registerHTML(reg)
}

func floatPtr(v float64) *float64 { return &v }

func isSpace(c byte) bool { return c == ' ' || c == '\n' || c == '\r' || c == '\t' }

func hexVal(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	default:
		return 0, false
	}
}

func hexDelimiter(name string) (sep, prefix string, err error) {
	switch name {
	case "Space":
		return " ", "", nil
	case "Percent":
		return "%", "", nil
	case "Comma":
		return ",", "", nil
	case "Semi-colon":
		return ";", "", nil
	case "Colon":
		return ":", "", nil
	case "Line feed":
		return "\n", "", nil
	case "CRLF":
		return "\r\n", "", nil
	case "0x":
		return "", "0x", nil
	case "0x with comma":
		return ", ", "0x", nil
	case "\\x":
		return "", "\\x", nil
	case "None", "":
		return "", "", nil
	default:
		return "", "", fmt.Errorf("unknown hex delimiter %q", name)
	}
}

func delimByte(name string) (byte, error) {
	switch name {
	case "Space", "":
		return ' ', nil
	case "Comma":
		return ',', nil
	case "Semi-colon":
		return ';', nil
	case "Colon":
		return ':', nil
	case "Line feed":
		return '\n', nil
	case "CRLF":
		return '\n', nil
	case "None":
		return 0, nil
	default:
		return 0, fmt.Errorf("unknown binary delimiter %q", name)
	}
}

func registerBinary(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Binary", Name: "To Binary", Category: "Data format",
		Description: "Displays input data as a binary string.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Delimiter", Type: "option", Value: "Space", Options: []string{"Space", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF", "None"}},
			{Name: "Byte Length", Type: "number", Value: float64(8), Min: floatPtr(1), Max: floatPtr(256)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delimName := engine.ArgString(args, 0, "Space")
			delim, err := delimByte(delimName)
			if err != nil {
				return nil, err
			}
			width := engine.ArgInt(args, 1, 8)
			if width < 1 || width > 256 || width%8 != 0 {
				return nil, fmt.Errorf("Byte Length must be a multiple of 8 between 8 and 256")
			}
			groupBytes := width / 8
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				carry := make([]byte, 0, groupBytes)
				first := true
				writeGroup := func(g []byte) error {
					if !first && delim != 0 {
						if _, err := w.Write([]byte{delim}); err != nil {
							return err
						}
					}
					first = false
					for i := 0; i < groupBytes; i++ {
						var b byte
						if i < len(g) {
							b = g[i]
						}
						for bit := 7; bit >= 0; bit-- {
							if b&(1<<bit) != 0 {
								if _, err := w.Write([]byte{'1'}); err != nil {
									return err
								}
							} else {
								if _, err := w.Write([]byte{'0'}); err != nil {
									return err
								}
							}
						}
					}
					return nil
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						carry = append(carry, buf[i])
						if len(carry) == groupBytes {
							if e := writeGroup(carry); e != nil {
								return e
							}
							carry = carry[:0]
						}
					}
					if err == io.EOF {
						if len(carry) > 0 {
							if e := writeGroup(carry); e != nil {
								return e
							}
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
		ID: "From_Binary", Name: "From Binary", Category: "Data format",
		Description: "Converts a binary string back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Delimiter", Type: "option", Value: "Space", Options: []string{"Space", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF", "None"}},
			{Name: "Byte Length", Type: "number", Value: float64(8), Min: floatPtr(1)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			width := engine.ArgInt(args, 1, 8)
			if width < 1 || width > 256 {
				return nil, fmt.Errorf("Byte Length must be between 1 and 256")
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				var acc uint64
				var bits int
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						c := buf[i]
						if c == '0' || c == '1' {
							acc = acc<<1 | uint64(c-'0')
							bits++
							if bits == 8 {
								if _, e := w.Write([]byte{byte(acc)}); e != nil {
									return e
								}
								acc, bits = 0, 0
							}
						}
					}
					if err == io.EOF {
						if bits > 0 {
							if _, e := w.Write([]byte{byte(acc << (8 - bits))}); e != nil {
								return e
							}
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
}

func registerURL(reg *engine.Registry) {
	const safeDefault = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789:/?#[]@!$&'()*+,;=%"
	const safeAll = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	hexDigits := []byte("0123456789ABCDEF")
	register(reg, engine.Operation{
		ID: "URL_Encode", Name: "URL Encode", Category: "Data format",
		Description: "Encodes problematic characters into percent-encoding.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{{Name: "Encode all special chars", Type: "boolean", Value: false}},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			safe := safeDefault
			if engine.ArgBool(args, 0, false) {
				safe = safeAll
			}
			allowed := [256]bool{}
			for i := 0; i < len(safe); i++ {
				allowed[safe[i]] = true
			}
			return transform(ctx, in, func(b []byte) ([]byte, error) {
				out := make([]byte, 0, len(b)*2)
				for _, c := range b {
					if allowed[c] {
						out = append(out, c)
					} else {
						out = append(out, '%', hexDigits[c>>4], hexDigits[c&0x0f])
					}
				}
				return out, nil
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "URL_Decode", Name: "URL Decode", Category: "Data format",
		Description: "Converts percent-encoded characters back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{{Name: `Treat "+" as space`, Type: "boolean", Value: true}},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			plusSpace := engine.ArgBool(args, 0, true)
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				var pending []byte
				flushPending := func() error {
					if len(pending) > 0 {
						if _, err := w.Write(pending); err != nil {
							return err
						}
						pending = nil
					}
					return nil
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						c := buf[i]
						if plusSpace && c == '+' {
							c = ' '
						}
						if len(pending) == 0 {
							if c == '%' {
								pending = append(pending, '%')
							} else {
								if _, e := w.Write([]byte{c}); e != nil {
									return e
								}
							}
							continue
						}
						pending = append(pending, c)
						if len(pending) == 3 {
							v1, ok1 := hexVal(pending[1])
							v2, ok2 := hexVal(pending[2])
							if ok1 && ok2 {
								if _, e := w.Write([]byte{v1<<4 | v2}); e != nil {
									return e
								}
							} else if e := flushPending(); e != nil {
								return e
							}
							pending = nil
						}
					}
					if err == io.EOF {
						return flushPending()
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})
}

var namedEntities = map[string]string{
	"amp": "&", "lt": "<", "gt": ">", "quot": "\"", "apos": "'", "nbsp": "\u00a0",
	"copy": "©", "reg": "®", "trade": "™", "hellip": "…", "mdash": "—", "ndash": "–",
	"euro": "€", "pound": "£", "yen": "¥", "cent": "¢", "deg": "°", "plusmn": "±",
	"times": "×", "divide": "÷", "micro": "µ", "para": "¶", "sect": "§", "laquo": "«",
	"raquo": "»", "lsquo": "‘", "rsquo": "’", "ldquo": "“", "rdquo": "”", "bull": "•",
}

var entityReverse = func() map[string]string {
	m := make(map[string]string, len(namedEntities))
	for k, v := range namedEntities {
		m[v] = k
	}
	return m
}()

func registerHTML(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_HTML_Entity", Name: "To HTML Entity", Category: "Data format",
		Description: "Converts characters to named or numeric HTML entities.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Convert all characters", Type: "boolean", Value: false},
			{Name: "Convert to", Type: "option", Value: "Named entities", Options: []string{"Named entities", "Numeric entities", "Hex entities"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			convertAll := engine.ArgBool(args, 0, false)
			mode := engine.ArgString(args, 1, "Named entities")
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				br := bufio.NewReader(r)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					peek, err := br.Peek(utf8.UTFMax)
					if err != nil && err != io.EOF {
						return err
					}
					if len(peek) == 0 {
						return nil
					}
					runeVal, size := utf8.DecodeRune(peek)
					raw := append([]byte(nil), peek[:size]...)
					if _, err := br.Discard(size); err != nil {
						return err
					}
					if runeVal == utf8.RuneError && size == 1 {
						if _, e := w.Write(raw); e != nil {
							return e
						}
						continue
					}
					name := entityReverse[string(runeVal)]
					numeric := strings.HasPrefix(mode, "Numeric")
					hexa := strings.HasPrefix(mode, "Hex")
					needsEscape := convertAll || name != "" || runeVal > 255
					if !needsEscape {
						if _, e := w.Write(raw); e != nil {
							return e
						}
						continue
					}
					if numeric {
						if _, e := fmt.Fprintf(w, "&#%d;", runeVal); e != nil {
							return e
						}
					} else if hexa {
						if _, e := fmt.Fprintf(w, "&#x%x;", runeVal); e != nil {
							return e
						}
					} else if name != "" {
						if _, e := fmt.Fprintf(w, "&%s;", name); e != nil {
							return e
						}
					} else {
						if _, e := fmt.Fprintf(w, "&#%d;", runeVal); e != nil {
							return e
						}
					}
				}
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "From_HTML_Entity", Name: "From HTML Entity", Category: "Data format",
		Description: "Converts HTML entities back into characters.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				var pending []byte
				flush := func() error {
					if len(pending) > 0 {
						if _, err := w.Write(pending); err != nil {
							return err
						}
						pending = nil
					}
					return nil
				}
				decodeEntity := func(raw []byte) ([]byte, bool) {
					body := raw[1 : len(raw)-1]
					if name, ok := namedEntities[string(body)]; ok {
						return []byte(name), true
					}
					if len(body) > 1 && body[0] == '#' {
						var v uint64
						var err error
						if body[1] == 'x' || body[1] == 'X' {
							v, err = strconv.ParseUint(string(body[2:]), 16, 32)
						} else {
							v, err = strconv.ParseUint(string(body[1:]), 10, 32)
						}
						if err == nil && v <= 0x10ffff {
							return []byte(string(rune(v))), true
						}
					}
					return nil, false
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						c := buf[i]
						if len(pending) == 0 {
							if c == '&' {
								pending = append(pending, c)
							} else if _, e := w.Write([]byte{c}); e != nil {
								return e
							}
							continue
						}
						pending = append(pending, c)
						if c == ';' {
							if decoded, ok := decodeEntity(pending); ok {
								if _, e := w.Write(decoded); e != nil {
									return e
								}
							} else if e := flush(); e != nil {
								return e
							}
							pending = nil
						} else if len(pending) > 32 {
							// Invalid / unterminated entity: emit it verbatim.
							if e := flush(); e != nil {
								return e
							}
						}
					}
					if err == io.EOF {
						return flush()
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})
}

// Encode/decode into a small buffered writer without allocating for every group.
func memoryWriteBase64(w *bufio.Writer, alphabet []byte, pad byte, b []byte) error {
	var out [4]byte
	out[0] = alphabet[b[0]>>2]
	var second, third byte
	if len(b) > 1 {
		second = b[1]
	}
	if len(b) > 2 {
		third = b[2]
	}
	out[1] = alphabet[(b[0]&3)<<4|second>>4]
	n := 2
	if len(b) > 1 {
		out[n] = alphabet[(second&15)<<2|third>>6]
		n++
	} else if pad != 0 {
		out[n] = pad
		n++
	}
	if len(b) > 2 {
		out[n] = alphabet[third&63]
		n++
	} else if pad != 0 {
		out[n] = pad
		n++
	}
	_, err := w.Write(out[:n])
	return err
}
func memoryWriteBase64Decoded(w *bufio.Writer, g []byte) error {
	if len(g) > 1 {
		if err := w.WriteByte(g[0]<<2 | g[1]>>4); err != nil {
			return err
		}
	}
	if len(g) > 2 {
		if err := w.WriteByte(g[1]<<4 | g[2]>>2); err != nil {
			return err
		}
	}
	if len(g) > 3 {
		if err := w.WriteByte(g[2]<<6 | g[3]); err != nil {
			return err
		}
	}
	return nil
}
