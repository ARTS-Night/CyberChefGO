package ops

import (
	"context"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"cyberchefgo/internal/engine"
)

// registerUtilsMore registers the Utils, Language and Date / Time operations
// implemented in the utils_more* files.
func registerUtilsMore(reg *engine.Registry) {
	utilsMoreRegisterConversions(reg)
	utilsMoreRegisterText(reg)
	utilsMoreRegisterRich(reg)
	utilsMoreRegisterMisc(reg)
	utilsMoreRegisterDateTime(reg)
}

// utilsMoreStringOp builds a whole-input operation whose result is text.
func utilsMoreStringOp(id, name, category string, ingredients []engine.Ingredient, fn func([]byte, []any) (string, error)) engine.Operation {
	return engine.Operation{
		ID: id, Name: name, Category: category,
		Supported: true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) {
				s, err := fn(b, args)
				if err != nil {
					return nil, err
				}
				return []byte(s), nil
			})
		},
	}
}

// utilsMoreHTMLOp is a string operation that renders HTML.
func utilsMoreHTMLOp(id, name, category string, ingredients []engine.Ingredient, fn func([]byte, []any) (string, error)) engine.Operation {
	op := utilsMoreStringOp(id, name, category, ingredients, fn)
	op.OutputType = "html"
	return op
}

// utilsMoreBytesOp builds a whole-input operation whose result is raw bytes.
func utilsMoreBytesOp(id, name, category string, ingredients []engine.Ingredient, fn func([]byte, []any) ([]byte, error)) engine.Operation {
	return engine.Operation{
		ID: id, Name: name, Category: category,
		Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) {
				return fn(b, args)
			})
		},
	}
}

func utilsMoreOption(name string, values []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: values[0], Options: values}
}

func utilsMoreNumber(name string, value int) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "number", Value: value}
}

func utilsMoreBool(name string, value bool) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "boolean", Value: value}
}

func utilsMoreBinaryString(name, value string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "binaryString", Value: value}
}

// utilsMoreInputDelims matches CyberChef's INPUT_DELIM_OPTIONS.
var utilsMoreInputDelims = []string{
	"Line feed", "CRLF", "Space", "Comma", "Semi-colon", "Colon", "Nothing (separate chars)",
}

func utilsMoreDelim(name string) string {
	switch name {
	case "Line feed", "\\n", "\n":
		return "\n"
	case "CRLF", "\\r\\n", "\r\n":
		return "\r\n"
	case "Space":
		return " "
	case "Comma":
		return ","
	case "Semi-colon":
		return ";"
	case "Colon":
		return ":"
	case "Nothing (separate chars)", "":
		return ""
	default:
		return utilsMoreParseBinaryString(name)
	}
}

// utilsMoreParseBinaryString decodes CyberChef's binaryString / binaryShortString
// escape notation (\\n, \\r, \\t, \\xNN, \\uNNNN, ...).
func utilsMoreParseBinaryString(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'v':
			b.WriteByte('\v')
		case '0':
			b.WriteByte(0)
		case '\\':
			b.WriteByte('\\')
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteByte('"')
		case 'x':
			if i+2 < len(s) {
				if v, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
					b.WriteByte(byte(v))
					i += 2
					continue
				}
			}
			b.WriteString("\\x")
		case 'u':
			if i+4 < len(s) {
				if v, err := strconv.ParseUint(s[i+1:i+5], 16, 32); err == nil && v <= utf8.MaxRune {
					b.WriteRune(rune(v))
					i += 4
					continue
				}
			}
			b.WriteString("\\u")
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

var utilsMoreExponentZeros = regexp.MustCompile(`e([+-])0+(\d)`)

// utilsMoreFormatNumber renders a float in the style of bignumber.js toString().
func utilsMoreFormatNumber(f float64) string {
	switch {
	case math.IsNaN(f):
		return "NaN"
	case math.IsInf(f, 1):
		return "Infinity"
	case math.IsInf(f, -1):
		return "-Infinity"
	case f == 0:
		return "0"
	}
	a := math.Abs(f)
	if a >= 1e21 || a < 1e-7 {
		s := strconv.FormatFloat(f, 'e', -1, 64)
		return utilsMoreExponentZeros.ReplaceAllString(s, "e$1$2")
	}
	return strconv.FormatFloat(f, 'f', -1, 64)
}

func utilsMoreParseNumber(s string) (float64, error) {
	v, err := strconv.ParseFloat(strings.TrimSpace(s), 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid number: %q", s)
	}
	return v, nil
}

// utilsMoreSplitKeep splits text on a delimiter, preserving the delimiter in
// the result (used by Diff tokenizers).
func utilsMoreSplitKeep(s, delim string) []string {
	if delim == "" {
		return []string{s}
	}
	var out []string
	start := 0
	for {
		i := strings.Index(s[start:], delim)
		if i < 0 {
			out = append(out, s[start:])
			return out
		}
		i += start
		out = append(out, s[start:i], delim)
		start = i + len(delim)
	}
}

func utilsMoreEscapeHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#39;")
	return r.Replace(s)
}
