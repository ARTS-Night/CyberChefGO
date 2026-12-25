// Package ops contains the Data format operations implemented for this slice.
package ops

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

func registerDataFormatBText(reg *engine.Registry) {
	charsetNames := dataformat_bCharsetNames()
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Decode text"), Name: "Decode text", Category: "Data format",
		InputType: "ArrayBuffer", OutputType: "string",
		Ingredients: []engine.Ingredient{{Name: "Encoding", Type: "option", Value: charsetNames[0], Options: charsetNames}},
		Runner:      dataformat_bDecodeText,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Encode text"), Name: "Encode text", Category: "Data format",
		InputType: "string", OutputType: "ArrayBuffer",
		Ingredients: []engine.Ingredient{{Name: "Encoding", Type: "option", Value: charsetNames[0], Options: charsetNames}},
		Runner:      dataformat_bEncodeText,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Text Encoding Brute Force"), Name: "Text Encoding Brute Force", Category: "Data format",
		InputType: "string", OutputType: "json",
		Ingredients: []engine.Ingredient{{Name: "Mode", Type: "option", Value: "Encode", Options: []string{"Encode", "Decode"}}},
		Runner:      dataformat_bTextEncodingBruteForce,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Normalise Unicode"), Name: "Normalise Unicode", Category: "Data format",
		Description: "Normalises a limited selection of Latin, Greek and compatibility characters.",
		InputType:   "string", OutputType: "string",
		Ingredients: []engine.Ingredient{{Name: "Normal Form", Type: "option", Value: "NFD", Options: []string{"NFD", "NFC", "NFKD", "NFKC"}}},
		Runner:      dataformat_bNormaliseUnicode,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("MIME Decoding"), Name: "MIME Decoding", Category: "Data format",
		InputType: "byteArray", OutputType: "string",
		Runner: dataformat_bMIMEDecoding,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Caret/M-decode"), Name: "Caret/M-decode", Category: "Data format",
		InputType: "string", OutputType: "byteArray",
		Runner: dataformat_bCaretMDecode,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Text-Integer Conversion"), Name: "Text-Integer Conversion", Category: "Data format",
		InputType: "string", OutputType: "string",
		Ingredients: []engine.Ingredient{{Name: "Output format", Type: "option", Value: "String", Options: []string{"String", "Decimal", "Hexadecimal"}}},
		Runner:      dataformat_bTextIntegerConversion,
	})
}

func dataformat_bDecodeText(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	enc := engine.ArgString(args, 0, dataformat_bCharsetNames()[0])
	cp, ok := dataformat_bCharsetPage(enc)
	if !ok {
		return nil, fmt.Errorf("unknown character encoding %q", enc)
	}
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		s, err := dataformat_bDecodeCharset(cp, data)
		if err != nil {
			return nil, err
		}
		return []byte(s), nil
	})
}

func dataformat_bEncodeText(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	enc := engine.ArgString(args, 0, dataformat_bCharsetNames()[0])
	cp, ok := dataformat_bCharsetPage(enc)
	if !ok {
		return nil, fmt.Errorf("unknown character encoding %q", enc)
	}
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		return dataformat_bEncodeCharset(cp, string(data))
	})
}

func dataformat_bTextEncodingBruteForce(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	mode := engine.ArgString(args, 0, "Encode")
	data, err := materialize(ctx, in, env, materializeLimit)
	if err != nil {
		return nil, err
	}
	text := string(data)
	out := map[string]string{}
	for _, c := range dataformat_bCharsets {
		value := "Could not decode."
		if mode == "Decode" {
			// CyberChef treats the incoming JS string as a byte array here.
			raw := make([]byte, 0, len(text))
			valid := true
			for _, r := range text {
				if r > 255 {
					valid = false
					break
				}
				raw = append(raw, byte(r))
			}
			if valid {
				if decoded, err := dataformat_bDecodeCharset(c.cp, raw); err == nil {
					value = decoded
				}
			}
		} else if encoded, err := dataformat_bEncodeCharset(c.cp, text); err == nil {
			var sb strings.Builder
			for _, x := range encoded {
				sb.WriteRune(rune(x))
			}
			value = sb.String()
		}
		out[c.name] = value
	}
	b, err := json.MarshalIndent(out, "", "    ")
	if err != nil {
		return nil, err
	}
	return engine.FromBytes(b), nil
}

func dataformat_bNormaliseUnicode(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	form := engine.ArgString(args, 0, "NFD")
	switch form {
	case "NFD", "NFC", "NFKD", "NFKC":
	default:
		return nil, fmt.Errorf("unknown normalisation form %q", form)
	}
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		return []byte(dataformat_bNormalise(string(data), form)), nil
	})
}

var dataformat_bMIMEEncodedWord = regexp.MustCompile(`=\?([^?]+)\?([bBqQ])\?([^?]*)\?=`)

func dataformat_bMIMEDecoding(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		text := strings.ReplaceAll(string(data), "\r\n", "\n")
		matches := dataformat_bMIMEEncodedWord.FindAllStringSubmatchIndex(text, -1)
		if len(matches) == 0 {
			return []byte(text), nil
		}
		var b strings.Builder
		pos := 0
		betweenWords := false
		for _, m := range matches {
			gap := text[pos:m[0]]
			if betweenWords {
				if strings.TrimSpace(gap) != "" {
					b.WriteString(gap)
				}
			} else {
				b.WriteString(gap)
			}
			charset := text[m[2]:m[3]]
			encoding := strings.ToLower(text[m[4]:m[5]])
			payload := text[m[6]:m[7]]
			var decoded []byte
			var err error
			switch encoding {
			case "b":
				decoded, err = base64.StdEncoding.DecodeString(payload)
			case "q":
				decoded, err = dataformat_bParseQEncoded(payload)
			default:
				return nil, fmt.Errorf("unsupported MIME encoding %q", encoding)
			}
			if err != nil {
				return nil, err
			}
			s, err := dataformat_bMIMECharset(charset, decoded)
			if err != nil {
				return nil, err
			}
			b.WriteString(s)
			pos = m[1]
			betweenWords = true
		}
		b.WriteString(text[pos:])
		return []byte(b.String()), nil
	})
}

func dataformat_bParseQEncoded(s string) ([]byte, error) {
	var out []byte
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '_':
			out = append(out, ' ')
		case s[i] == '=':
			if i+2 >= len(s) {
				return nil, fmt.Errorf("incorrectly encoded MIME word")
			}
			b, err := hex.DecodeString(s[i+1 : i+3])
			if err != nil {
				return nil, fmt.Errorf("incorrectly encoded MIME word: %w", err)
			}
			out = append(out, b[0])
			i += 2
		case (s[i] >= ' ' && s[i] <= '~') || s[i] == '\n' || s[i] == '\r' || s[i] == '\t':
			out = append(out, s[i])
		default:
			return nil, fmt.Errorf("incorrectly encoded MIME word")
		}
	}
	return out, nil
}

func dataformat_bMIMECharset(charset string, data []byte) (string, error) {
	name := strings.ToLower(charset)
	switch name {
	case "utf-8":
		return string(data), nil
	case "us-ascii":
		for _, b := range data {
			if b > 0x7f {
				return "", fmt.Errorf("invalid US-ASCII byte")
			}
		}
		return string(data), nil
	}
	parts := strings.Split(name, "-")
	if len(parts) == 3 && parts[0] == "iso" && parts[1] == "8859" {
		n, err := strconv.Atoi(parts[2])
		if err != nil || n < 1 || n > 16 {
			return "", fmt.Errorf("unhandled charset %q", charset)
		}
		cp := 28590 + n
		if cp == 28591 || (cp >= 28593 && cp <= 28600) || cp == 28603 || cp == 28604 || cp == 28605 || cp == 28606 {
			return dataformat_bDecodeCharset(cp, data)
		}
		if cp == 28592 {
			return dataformat_bDecodeCharset(cp, data)
		}
		return "", fmt.Errorf("unhandled charset %q", charset)
	}
	return "", fmt.Errorf("unhandled charset %q", charset)
}

func dataformat_bCaretMDecode(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		input := string(data)
		var out []byte
		prev := byte(0)
		for i := 0; i < len(input); i++ {
			cur := input[i]
			switch prev {
			case 'M':
				prev = 0
				if cur == '-' {
					prev = 'm'
				} else {
					out = append(out, 'M', cur)
				}
			case 'm': // "M-"
				prev = 0
				if cur == '^' {
					prev = 'c'
				} else if cur >= 32 && cur <= 126 {
					out = append(out, cur+128)
				} else {
					out = append(out, 'M', '-', cur)
				}
			case 'c': // "M-^"
				prev = 0
				if cur > 63 && cur <= 95 {
					out = append(out, cur+64)
				} else if cur == 63 {
					out = append(out, 255)
				} else {
					out = append(out, 'M', '-', '^', cur)
				}
			case '^':
				prev = 0
				if cur > 63 && cur <= 126 {
					out = append(out, cur-64)
				} else if cur == 63 {
					out = append(out, 127)
				} else {
					out = append(out, '^', cur)
				}
			default:
				if cur == 'M' {
					prev = 'M'
				} else if cur == '^' {
					prev = '^'
				} else {
					out = append(out, cur)
				}
			}
		}
		if prev == 'M' {
			out = append(out, 'M')
		} else if prev == 'm' {
			out = append(out, 'M', '-')
		} else if prev == 'c' {
			out = append(out, 'M', '-', '^')
		} else if prev == '^' {
			out = append(out, '^')
		}
		return out, nil
	})
}

var (
	dataformat_bIntHex   = regexp.MustCompile(`^0[xX][0-9a-fA-F]+$`)
	dataformat_bIntDec   = regexp.MustCompile(`^[+-]?[0-9]+$`)
	dataformat_bIntQuote = regexp.MustCompile(`^["'].*["']$`)
)

func dataformat_bTextIntegerConversion(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	format := engine.ArgString(args, 0, "String")
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		trimmed := strings.TrimSpace(string(data))
		v := new(big.Int)
		if trimmed == "" {
			v.SetInt64(0)
		} else if dataformat_bIntHex.MatchString(trimmed) {
			if _, ok := v.SetString(trimmed[2:], 16); !ok {
				return nil, fmt.Errorf("invalid hexadecimal integer")
			}
		} else if dataformat_bIntDec.MatchString(trimmed) {
			if _, ok := v.SetString(trimmed, 10); !ok {
				return nil, fmt.Errorf("invalid decimal integer")
			}
		} else {
			if dataformat_bIntQuote.MatchString(trimmed) {
				trimmed = trimmed[1 : len(trimmed)-1]
			}
			raw := make([]byte, 0, len(trimmed))
			for _, r := range trimmed {
				if r > 255 {
					return nil, fmt.Errorf("character at position exceeds Latin-1 range (0-255)")
				}
				raw = append(raw, byte(r))
			}
			v.SetBytes(raw)
		}
		switch format {
		case "String":
			if v.Sign() <= 0 {
				return nil, nil
			}
			bytes := v.Bytes()
			out := make([]byte, len(bytes))
			for i, b := range bytes {
				if b > 127 {
					return nil, fmt.Errorf("character outside Latin-1 range")
				}
				out[i] = b
			}
			return out, nil
		case "Decimal":
			return []byte(v.String()), nil
		case "Hexadecimal":
			if v.Sign() < 0 {
				return []byte("0x-" + strings.TrimPrefix(v.Text(16), "-")), nil
			}
			return []byte("0x" + v.Text(16)), nil
		default:
			return nil, fmt.Errorf("unknown output format %q", format)
		}
	})
}
