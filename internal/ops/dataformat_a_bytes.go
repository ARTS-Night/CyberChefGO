package ops

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"regexp"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

// dataformatAHexdumpLine matches the leading offset and byte columns of the
// hexdump formats accepted by CyberChef (offset forms, paired bytes, grouped
// xxd bytes and byte ranges), without consuming the ASCII preview.
var dataformatAHexdumpLine = regexp.MustCompile(`(?im)^\s*(?:[\dA-F]{4,16}h?:?)?[ \t]+((?:[\dA-F]{2} ){1,8}(?:[ \t]|[\dA-F]{2}-)(?:[\dA-F]{2} ){1,8}|(?:[\dA-F]{4} )+(?:[\dA-F]{2})?|(?:[\dA-F]{2} )*[\dA-F]{2})`)

func registerDataFormatABytes(reg *engine.Registry) {
	registerDataFormatADecimal(reg)
	registerDataFormatAOctal(reg)
	registerDataFormatAFloat(reg)
	registerDataFormatAHexdump(reg)
	registerDataFormatAHexContent(reg)
	registerDataFormatACOBS(reg)
}

// ---- Decimal ----

func registerDataFormatADecimal(reg *engine.Registry) {
	ingredients := []engine.Ingredient{
		{Name: "Delimiter", Type: "option", Value: "Space", Options: dataformatADelimOptions},
		{Name: "Support signed values", Type: "boolean", Value: false},
	}
	register(reg, engine.Operation{
		ID: "To_Decimal", Name: "To Decimal", Category: "Data format",
		Description: "Converts bytes to their decimal ordinal values.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim, err := dataformatADelim(engine.ArgString(args, 0, "Space"))
			if err != nil {
				return nil, err
			}
			signed := engine.ArgBool(args, 1, false)
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				first := true
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						if !first {
							if _, e := io.WriteString(w, delim); e != nil {
								return e
							}
						}
						first = false
						var v int64
						if signed {
							v = int64(int8(buf[i]))
						} else {
							v = int64(buf[i])
						}
						if _, e := io.WriteString(w, strconv.FormatInt(v, 10)); e != nil {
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
	register(reg, engine.Operation{
		ID: "From_Decimal", Name: "From Decimal", Category: "Data format",
		Description: "Converts decimal ordinal values back into bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim, err := dataformatADelim(engine.ArgString(args, 0, "Space"))
			if err != nil {
				return nil, err
			}
			signed := engine.ArgBool(args, 1, false)
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var tokens []string
				if delim == "" {
					for i := 0; i < len(data); i += 2 {
						end := i + 2
						if end > len(data) {
							end = len(data)
						}
						tokens = append(tokens, string(data[i:end]))
					}
				} else {
					tokens = strings.Split(string(data), delim)
				}
				var out []byte
				for _, tok := range tokens {
					tok = strings.TrimSpace(tok)
					if tok == "" {
						continue
					}
					v, err := strconv.ParseInt(tok, 10, 64)
					if err != nil {
						return nil, fmt.Errorf("invalid decimal value %q", tok)
					}
					if signed && v < 0 {
						v += 256
					}
					out = append(out, byte(v))
				}
				return out, nil
			})
		},
	})
}

// ---- Octal ----

func registerDataFormatAOctal(reg *engine.Registry) {
	ingredients := []engine.Ingredient{{Name: "Delimiter", Type: "option", Value: "Space", Options: dataformatADelimOptions}}
	register(reg, engine.Operation{
		ID: "To_Octal", Name: "To Octal", Category: "Data format",
		Description: "Converts bytes to octal values.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim, err := dataformatADelim(engine.ArgString(args, 0, "Space"))
			if err != nil {
				return nil, err
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				first := true
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						if !first {
							if _, e := io.WriteString(w, delim); e != nil {
								return e
							}
						}
						first = false
						if _, e := io.WriteString(w, strconv.FormatUint(uint64(buf[i]), 8)); e != nil {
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
	register(reg, engine.Operation{
		ID: "From_Octal", Name: "From Octal", Category: "Data format",
		Description: "Converts octal values back into bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim, err := dataformatADelim(engine.ArgString(args, 0, "Space"))
			if err != nil {
				return nil, err
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var tokens []string
				if delim == "" {
					for i := 0; i < len(data); i += 3 {
						end := i + 3
						if end > len(data) {
							end = len(data)
						}
						tokens = append(tokens, string(data[i:end]))
					}
				} else {
					tokens = strings.Split(string(data), delim)
				}
				var out []byte
				for _, tok := range tokens {
					tok = strings.TrimSpace(tok)
					if tok == "" {
						continue
					}
					v, err := strconv.ParseUint(tok, 8, 8)
					if err != nil {
						return nil, fmt.Errorf("invalid octal value %q", tok)
					}
					out = append(out, byte(v))
				}
				return out, nil
			})
		},
	})
}

// ---- Float ----

func dataformatAFloatArgs(args []any) (bool, int, string, error) {
	endian := engine.ArgString(args, 0, "Big Endian")
	size := engine.ArgString(args, 1, "Float (4 bytes)")
	delim, err := dataformatADelim(engine.ArgString(args, 2, "Space"))
	if err != nil {
		return false, 0, "", err
	}
	bytes := 4
	if size == "Double (8 bytes)" {
		bytes = 8
	}
	return endian == "Little Endian", bytes, delim, nil
}

func registerDataFormatAFloat(reg *engine.Registry) {
	ingredients := []engine.Ingredient{
		{Name: "Endianness", Type: "option", Value: "Big Endian", Options: []string{"Big Endian", "Little Endian"}},
		{Name: "Size", Type: "option", Value: "Float (4 bytes)", Options: []string{"Float (4 bytes)", "Double (8 bytes)"}},
		{Name: "Delimiter", Type: "option", Value: "Space", Options: dataformatADelimOptions},
	}
	register(reg, engine.Operation{
		ID: "To_Float", Name: "To Float", Category: "Data format",
		Description: "Interprets bytes as IEEE754 floating point numbers.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			little, width, delim, err := dataformatAFloatArgs(args)
			if err != nil {
				return nil, err
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				carry := make([]byte, 0, width)
				first := true
				emit := func(b []byte) error {
					if !first {
						if _, e := io.WriteString(w, delim); e != nil {
							return e
						}
					}
					first = false
					var f float64
					if width == 4 {
						word := binary.BigEndian.Uint32(b)
						if little {
							word = binary.LittleEndian.Uint32(b)
						}
						f = float64(math.Float32frombits(word))
					} else {
						word := binary.BigEndian.Uint64(b)
						if little {
							word = binary.LittleEndian.Uint64(b)
						}
						f = math.Float64frombits(word)
					}
					_, e := io.WriteString(w, dataformatAFormatFloatNumber(f))
					return e
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						carry = append(carry, buf[i])
						if len(carry) == width {
							if e := emit(carry); e != nil {
								return e
							}
							carry = carry[:0]
						}
					}
					if err == io.EOF {
						if len(carry) != 0 {
							return fmt.Errorf("Input is not a multiple of %d", width)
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
		ID: "From_Float", Name: "From Float", Category: "Data format",
		Description: "Encodes floating point numbers as IEEE754 bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			little, width, delim, err := dataformatAFloatArgs(args)
			if err != nil {
				return nil, err
			}
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := strings.TrimSpace(string(data))
				if s == "" {
					return []byte{}, nil
				}
				var tokens []string
				if delim == "" {
					tokens = []string{s}
				} else {
					tokens = strings.Split(s, delim)
				}
				out := make([]byte, 0, len(tokens)*width)
				for _, tok := range tokens {
					tok = strings.TrimSpace(tok)
					if tok == "" {
						continue
					}
					f, err := strconv.ParseFloat(tok, 64)
					if err != nil {
						return nil, fmt.Errorf("invalid float %q", tok)
					}
					b := make([]byte, width)
					if width == 4 {
						word := math.Float32bits(float32(f))
						if little {
							binary.LittleEndian.PutUint32(b, word)
						} else {
							binary.BigEndian.PutUint32(b, word)
						}
					} else {
						word := math.Float64bits(f)
						if little {
							binary.LittleEndian.PutUint64(b, word)
						} else {
							binary.BigEndian.PutUint64(b, word)
						}
					}
					out = append(out, b...)
				}
				return out, nil
			})
		},
	})
}

// ---- Hexdump ----

func dataformatAHexdumpASCII(b []byte, unix bool) []rune {
	out := make([]rune, len(b))
	for i, c := range b {
		switch {
		case c >= 0x20 && c <= 0x7e:
			out[i] = rune(c)
		case unix || c < 0x20 || (c >= 0x7f && c <= 0x9f) || c == 0xad:
			out[i] = '.'
		default:
			out[i] = rune(c)
		}
	}
	return out
}

func registerDataFormatAHexdump(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Hexdump", Name: "To Hexdump", Category: "Data format",
		Description: "Creates a hexdump with hexadecimal values and an ASCII preview.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Width", Type: "number", Value: float64(16), Min: floatPtr(1), Max: floatPtr(maxHexdumpWidth)},
			{Name: "Upper case hex", Type: "boolean", Value: false},
			{Name: "Include final length", Type: "boolean", Value: false},
			{Name: "UNIX format", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			width := engine.ArgInt(args, 0, 16)
			if width < 1 {
				return nil, fmt.Errorf("Width must be a positive integer")
			}
			if width > maxHexdumpWidth {
				return nil, fmt.Errorf("Width must be at most %d", maxHexdumpWidth)
			}
			upper := engine.ArgBool(args, 1, false)
			finalLen := engine.ArgBool(args, 2, false)
			unix := engine.ArgBool(args, 3, false)
			hexDigits := []byte("0123456789abcdef")
			if upper {
				hexDigits = []byte("0123456789ABCDEF")
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				carry := make([]byte, 0, width)
				firstLine := true
				total := 0
				emit := func(b []byte) error {
					if !firstLine {
						if _, e := io.WriteString(w, "\n"); e != nil {
							return e
						}
					}
					firstLine = false
					lineNo := fmt.Sprintf("%08x", total)
					if upper {
						lineNo = strings.ToUpper(lineNo)
					}
					if _, e := io.WriteString(w, lineNo+"  "); e != nil {
						return e
					}
					for i, c := range b {
						if i > 0 {
							if _, e := io.WriteString(w, " "); e != nil {
								return e
							}
						}
						pair := []byte{hexDigits[c>>4], hexDigits[c&0x0f]}
						if _, e := w.Write(pair); e != nil {
							return e
						}
					}
					// CyberChef pads the hex field to width*3 characters, so a
					// full line still has one trailing space before the pipe.
					pad := width*3 - (len(b)*3 - 1)
					if pad > 0 {
						if _, e := io.WriteString(w, strings.Repeat(" ", pad)); e != nil {
							return e
						}
					}
					ascii := dataformatAHexdumpASCII(b, unix)
					if _, e := io.WriteString(w, " |"+string(ascii)); e != nil {
						return e
					}
					if len(ascii) < len(b) {
						if _, e := io.WriteString(w, strings.Repeat(" ", len(b)-len(ascii))); e != nil {
							return e
						}
					}
					_, e := io.WriteString(w, "|")
					total += len(b)
					return e
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						carry = append(carry, buf[i])
						if len(carry) == width {
							if e := emit(carry); e != nil {
								return e
							}
							carry = carry[:0]
						}
					}
					if err == io.EOF {
						if len(carry) > 0 {
							if e := emit(carry); e != nil {
								return e
							}
						}
						if finalLen && total > 0 {
							// CyberChef writes the final length with Utils.hex,
							// which is always lower case.
							length := fmt.Sprintf("%08x", total)
							if _, e := io.WriteString(w, "\n"+length); e != nil {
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
		ID: "From_Hexdump", Name: "From Hexdump", Category: "Data format",
		Description: "Attempts to convert a hexdump back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				var out []byte
				// Mirrors CyberChef's FromHexdump: accept an optional offset,
				// then consume only the leading hexadecimal byte groups and
				// ignore any ASCII preview column that follows.
				for _, match := range dataformatAHexdumpLine.FindAllSubmatch(data, -1) {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
					cleaned := make([]byte, 0, len(match[1]))
					for _, c := range match[1] {
						if c == ' ' || c == '\t' || c == '-' {
							continue
						}
						cleaned = append(cleaned, c)
					}
					if len(cleaned)%2 != 0 {
						continue
					}
					for j := 0; j < len(cleaned); j += 2 {
						hi, lo := dataformatAHexDigit(cleaned[j]), dataformatAHexDigit(cleaned[j+1])
						if hi < 0 || lo < 0 {
							break
						}
						out = append(out, byte(hi<<4|lo))
					}
				}
				return out, nil
			})
		},
	})
}

func dataformatAHexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c-'a') + 10
	case c >= 'A' && c <= 'F':
		return int(c-'A') + 10
	default:
		return -1
	}
}

// ---- Hex Content ----

func dataformatAHexContentSpecial(b byte, spaces bool) bool {
	if b == 32 {
		return spaces
	}
	return b < 48 || (b > 57 && b < 65) || (b > 90 && b < 97) || b > 122
}

func registerDataFormatAHexContent(reg *engine.Registry) {
	upperHex := []byte("0123456789ABCDEF")
	register(reg, engine.Operation{
		ID: "To_Hex_Content", Name: "To Hex Content", Category: "Data format",
		Description: "Converts special characters to hexadecimal inside |...| delimiters (SNORT style).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Convert", Type: "option", Value: "Only special chars", Options: []string{"Only special chars", "Only special chars including spaces", "All chars"}},
			{Name: "Print spaces between bytes", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			convert := engine.ArgString(args, 0, "Only special chars")
			spaces := engine.ArgBool(args, 1, false)
			all := convert == "All chars"
			convertSpaces := convert == "Only special chars including spaces"
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				inHex := false
				inGroup := false
				writeHex := func(b byte) error {
					if all {
						if !inGroup {
							if _, e := io.WriteString(w, "|"); e != nil {
								return e
							}
							inGroup = true
						} else if spaces {
							if _, e := io.WriteString(w, " "); e != nil {
								return e
							}
						}
					} else {
						if !inHex {
							if _, e := io.WriteString(w, "|"); e != nil {
								return e
							}
							inHex = true
							inGroup = true
						} else if spaces {
							if _, e := io.WriteString(w, " "); e != nil {
								return e
							}
						}
					}
					_, e := w.Write([]byte{upperHex[b>>4], upperHex[b&0x0f]})
					return e
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						b := buf[i]
						if all || dataformatAHexContentSpecial(b, convertSpaces) {
							if e := writeHex(b); e != nil {
								return e
							}
						} else {
							if inHex {
								if _, e := io.WriteString(w, "|"); e != nil {
									return e
								}
								inHex = false
								inGroup = false
							}
							if _, e := w.Write([]byte{b}); e != nil {
								return e
							}
						}
					}
					if err == io.EOF {
						if inGroup {
							if _, e := io.WriteString(w, "|"); e != nil {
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
		ID: "From_Hex_Content", Name: "From Hex Content", Category: "Data format",
		Description: "Translates hexadecimal bytes in |...| delimiters back to raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := string(data)
				var out []byte
				pos := 0
				for i := 0; i < len(s); {
					if s[i] != '|' {
						i++
						continue
					}
					end := strings.IndexByte(s[i+1:], '|')
					if end < 0 {
						i++
						continue
					}
					end += i + 1
					inner := s[i+1 : end]
					valid := len(inner) >= 2
					var digits []byte
					if valid {
						for j := 0; j < len(inner); j++ {
							if inner[j] == ' ' {
								continue
							}
							if dataformatAHexDigit(inner[j]) < 0 {
								valid = false
								break
							}
							digits = append(digits, inner[j])
						}
					}
					if valid && len(digits)%2 == 0 {
						out = append(out, s[pos:i]...)
						for j := 0; j < len(digits); j += 2 {
							out = append(out, byte(dataformatAHexDigit(digits[j])<<4|dataformatAHexDigit(digits[j+1])))
						}
						pos = end + 1
						i = end + 1
						continue
					}
					i++
				}
				out = append(out, s[pos:]...)
				return out, nil
			})
		},
	})
}

// ---- COBS ----

func dataformatACOBSEncode(data []byte) []byte {
	if len(data) == 0 {
		return []byte{}
	}
	out := []byte{0}
	codeIdx := 0
	code := byte(1)
	for _, b := range data {
		if b == 0 {
			out[codeIdx] = code
			codeIdx = len(out)
			out = append(out, 0)
			code = 1
			continue
		}
		out = append(out, b)
		code++
		if code == 0xff {
			out[codeIdx] = code
			codeIdx = len(out)
			out = append(out, 0)
			code = 1
		}
	}
	out[codeIdx] = code
	return out
}

func dataformatACOBSDecode(data []byte) ([]byte, error) {
	for _, b := range data {
		if b == 0 {
			return nil, fmt.Errorf("Could not decode from COBS: payload must not contain a 0x00 byte")
		}
	}
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); {
		code := data[i]
		i++
		count := int(code) - 1
		if i+count > len(data) {
			return nil, fmt.Errorf("Could not decode from COBS: truncated block")
		}
		out = append(out, data[i:i+count]...)
		i += count
		if i < len(data) && code != 0xff {
			out = append(out, 0)
		}
	}
	return out, nil
}

func registerDataFormatACOBS(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_COBS", Name: "To COBS", Category: "Data format",
		Description: "Encodes bytes in COBS (Consistent Overhead Byte Stuffing) format.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				return dataformatACOBSEncode(data), nil
			})
		},
	})
	register(reg, engine.Operation{
		ID: "From_COBS", Name: "From COBS", Category: "Data format",
		Description: "Decodes COBS encoded bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				return dataformatACOBSDecode(data)
			})
		},
	})
}
