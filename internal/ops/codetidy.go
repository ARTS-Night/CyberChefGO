package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

func registerCodeTidy(reg *engine.Registry) {
	registerCodeTidyExtra(reg)
	registerCodeTidyBSON(reg)
	registerCodeTidyFormat(reg)
	for _, item := range []struct{ name, sep string }{{"To Camel case", ""}, {"To Kebab case", "-"}, {"To Snake case", "_"}} {
		item := item
		register(reg, engine.Operation{ID: strings.ReplaceAll(item.name, " ", "_"), Name: item.name, Category: "Code tidy", Description: "Convert words to the selected identifier case.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Attempt to be context aware", Type: "boolean", Value: false}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return codetidyWhole(ctx, in, func(b []byte) ([]byte, error) {
				s := string(b)
				if engine.ArgBool(args, 0, false) {
					s = codetidySmart(s, item.sep)
				} else {
					s = codetidyCase(s, item.sep)
				}
				return []byte(s), nil
			}), nil
		}})
	}
	register(reg, engine.Operation{ID: "PHP_Serialize", Name: "PHP Serialize", Category: "Code tidy", Description: "Serialize JSON as PHP values.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return codetidyWhole(ctx, in, func(b []byte) ([]byte, error) {
			var v any
			if err := json.Unmarshal(b, &v); err != nil {
				return nil, err
			}
			var s strings.Builder
			if err := codetidyPHPWrite(&s, v, 0); err != nil {
				return nil, err
			}
			return []byte(s.String()), nil
		}), nil
	}})
	register(reg, engine.Operation{ID: "PHP_Deserialize", Name: "PHP Deserialize", Category: "Code tidy", Description: "Deserialize PHP values into JSON.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Output valid JSON", Type: "boolean", Value: true}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return codetidyWhole(ctx, in, func(b []byte) ([]byte, error) {
			p := codetidyPHPParser{s: string(b), valid: engine.ArgBool(args, 0, true)}
			out, err := p.value(0)
			if err != nil {
				return nil, err
			}
			if p.pos != len(p.s) {
				return nil, fmt.Errorf("trailing serialized data")
			}
			return []byte(out), nil
		}), nil
	}})
}

func codetidyCase(s, sep string) string {
	r := []rune(s)
	var words []string
	var word []rune
	flush := func() {
		if len(word) > 0 {
			words = append(words, strings.ToLower(string(word)))
			word = nil
		}
	}
	for i, c := range r {
		if !unicode.IsLetter(c) && !unicode.IsDigit(c) {
			if c != '\'' && c != '’' {
				flush()
			}
			continue
		}
		if len(word) > 0 {
			prev := r[i-1]
			nextLower := i+1 < len(r) && unicode.IsLower(r[i+1])
			if (unicode.IsUpper(c) && (unicode.IsLower(prev) || unicode.IsDigit(prev) || unicode.IsUpper(prev) && nextLower)) || (unicode.IsDigit(c) && unicode.IsLetter(prev)) || (unicode.IsLetter(c) && unicode.IsDigit(prev)) {
				flush()
			}
		}
		word = append(word, c)
	}
	flush()
	if sep != "" {
		return strings.Join(words, sep)
	}
	for i := 1; i < len(words); i++ {
		x := []rune(words[i])
		if len(x) > 0 {
			x[0] = unicode.ToUpper(x[0])
			words[i] = string(x)
		}
	}
	return strings.Join(words, "")
}
func codetidySmart(s, sep string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '"' {
			start := i
			i++
			for i < len(s) {
				if s[i] == '\\' && i+1 < len(s) {
					i += 2
					continue
				}
				if s[i] == '"' {
					i++
					break
				}
				i++
			}
			out.WriteString(s[start:i])
			continue
		}
		c := s[i]
		if c == '\\' && i+1 < len(s) && s[i+1] == '"' {
			out.WriteString(s[i : i+2])
			i += 2
			continue
		}
		if c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' {
			start := i
			for i < len(s) {
				c = s[i]
				if !(c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || c == '_' || c == '-') {
					break
				}
				i++
			}
			out.WriteString(codetidyCase(s[start:i], sep))
			continue
		}
		out.WriteByte(c)
		i++
	}
	return out.String()
}
func codetidyPHPWrite(out *strings.Builder, v any, depth int) error {
	if depth > 256 {
		return fmt.Errorf("PHP nesting too deep")
	}
	switch x := v.(type) {
	case nil:
		out.WriteString("N;")
	case bool:
		if x {
			out.WriteString("b:1;")
		} else {
			out.WriteString("b:0;")
		}
	case float64:
		if x == float64(int64(x)) && x < 1e18 && x > -1e18 {
			fmt.Fprintf(out, "i:%s;", strconv.FormatFloat(x, 'f', -1, 64))
		} else {
			fmt.Fprintf(out, "d:%s;", strconv.FormatFloat(x, 'g', -1, 64))
		}
	case string:
		fmt.Fprintf(out, "s:%d:\"%s\";", len(utf16.Encode([]rune(x))), x)
	case []any:
		fmt.Fprintf(out, "a:%d:{", len(x))
		for i, e := range x {
			fmt.Fprintf(out, "i:%d;", i)
			if err := codetidyPHPWrite(out, e, depth+1); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	case map[string]any:
		fmt.Fprintf(out, "a:%d:{", len(x))
		for k, e := range x {
			if err := codetidyPHPWrite(out, k, depth+1); err != nil {
				return err
			}
			if err := codetidyPHPWrite(out, e, depth+1); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	default:
		return fmt.Errorf("unsupported PHP value")
	}
	return nil
}

type codetidyPHPParser struct {
	s     string
	pos   int
	valid bool
}

func (p *codetidyPHPParser) take(t string) error {
	if !strings.HasPrefix(p.s[p.pos:], t) {
		return fmt.Errorf("invalid PHP serialization at byte %d", p.pos)
	}
	p.pos += len(t)
	return nil
}
func (p *codetidyPHPParser) until(c byte) (string, error) {
	i := strings.IndexByte(p.s[p.pos:], c)
	if i < 0 {
		return "", fmt.Errorf("truncated PHP serialization")
	}
	s := p.s[p.pos : p.pos+i]
	p.pos += i + 1
	return s, nil
}
func (p *codetidyPHPParser) value(depth int) (string, error) {
	if depth > 256 || p.pos >= len(p.s) {
		return "", fmt.Errorf("invalid PHP nesting or truncated input")
	}
	kind := p.s[p.pos]
	p.pos++
	if kind == 'N' {
		return "null", p.take(";")
	}
	if err := p.take(":"); err != nil {
		return "", err
	}
	switch kind {
	case 'i', 'd', 'b':
		s, e := p.until(';')
		if e != nil {
			return "", e
		}
		if kind == 'b' {
			if s == "1" {
				return "true", nil
			}
			if s == "0" {
				return "false", nil
			}
			return "", fmt.Errorf("invalid boolean")
		}
		if _, e := strconv.ParseFloat(s, 64); e != nil {
			return "", e
		}
		return s, nil
	case 's':
		nstr, e := p.until(':')
		if e != nil {
			return "", e
		}
		n, e := strconv.Atoi(nstr)
		if e != nil || n < 0 {
			return "", fmt.Errorf("invalid string length")
		}
		if e = p.take("\""); e != nil {
			return "", e
		}
		start := p.pos
		units := 0
		for p.pos < len(p.s) && units < n {
			r, size := utf8.DecodeRuneInString(p.s[p.pos:])
			units += len(utf16.Encode([]rune{r}))
			p.pos += size
		}
		if units != n {
			return "", fmt.Errorf("invalid string length")
		}
		s := p.s[start:p.pos]
		if e = p.take("\";"); e != nil {
			return "", e
		}
		if !p.valid {
			return "\"" + s + "\"", nil
		}
		b, _ := json.Marshal(s)
		return string(b), nil
	case 'a':
		nstr, e := p.until(':')
		if e != nil {
			return "", e
		}
		n, e := strconv.Atoi(nstr)
		if e != nil || n < 0 || n > len(p.s)/4 {
			return "", fmt.Errorf("invalid array length")
		}
		if e = p.take("{"); e != nil {
			return "", e
		}
		parts := make([]string, 0, n)
		for i := 0; i < n; i++ {
			k, e := p.value(depth + 1)
			if e != nil {
				return "", e
			}
			v, e := p.value(depth + 1)
			if e != nil {
				return "", e
			}
			if p.valid && !strings.HasPrefix(k, "\"") {
				k = strconv.Quote(k)
			}
			parts = append(parts, k+": "+v)
		}
		if e = p.take("}"); e != nil {
			return "", e
		}
		return "{" + strings.Join(parts, ",") + "}", nil
	}
	return "", fmt.Errorf("unsupported PHP type %q", kind)
}
