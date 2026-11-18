package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"github.com/tdewolff/parse/v2"
	pjs "github.com/tdewolff/parse/v2/js"
	"io"
	"strings"
)

func registerCodeTidyFormat(r *engine.Registry) {
	indent := []engine.Ingredient{{Name: "Indent string", Type: "binaryShortString", Value: "\t"}}
	for _, name := range []string{"CSS Beautify", "Generic Code Beautify"} {
		name := name
		ing := indent
		if name == "Generic Code Beautify" {
			ing = nil
		}
		codetidyAdd(r, name, ing, func(_ context.Context, a []any, b []byte) ([]byte, error) {
			tab := "    "
			if name != "Generic Code Beautify" {
				tab = engine.ArgString(a, 0, "\t")
			}
			return []byte(codetidyBraces(string(b), tab)), nil
		})
	}
	codetidyAdd(r, "XML Beautify", indent, codetidyXMLPretty)
	codetidyAdd(r, "SQL Minify", nil, func(_ context.Context, _ []any, b []byte) ([]byte, error) {
		return []byte(codetidySQL(string(b), false)), nil
	})
	codetidyAdd(r, "SQL Beautify", indent, func(_ context.Context, a []any, b []byte) ([]byte, error) {
		return []byte(codetidySQL(string(b), true)), nil
	})
	var pa []engine.Ingredient
	for _, name := range []string{"Location info", "Range info", "Include tokens array", "Include comments array", "Report errors and try to continue"} {
		pa = append(pa, engine.Ingredient{Name: name, Type: "boolean", Value: false})
	}
	codetidyAdd(r, "JavaScript Parser", pa, codetidyJSParse)
}
func codetidyBraces(s, indent string) string {
	var out strings.Builder
	depth := 0
	line := true
	quote := byte(0)
	escape := false
	paren := 0
	space := false
	write := func(c byte) {
		if line {
			out.WriteString(strings.Repeat(indent, depth))
			line = false
		}
		if space && out.Len() > 0 {
			out.WriteByte(' ')
		}
		space = false
		out.WriteByte(c)
	}
	newline := func() {
		space = false
		if !line {
			out.WriteByte('\n')
			line = true
		}
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if quote != 0 {
			write(c)
			if escape {
				escape = false
			} else if c == '\\' {
				escape = true
			} else if c == quote {
				quote = 0
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			quote = c
			write(c)
			continue
		}
		if c == '/' && i+1 < len(s) && (s[i+1] == '/' || s[i+1] == '*') {
			if s[i+1] == '/' {
				for i < len(s) && s[i] != '\n' {
					write(s[i])
					i++
				}
				newline()
			} else {
				write('/')
				i++
				write('*')
				for i+1 < len(s) {
					i++
					write(s[i])
					if s[i] == '*' && s[i+1] == '/' {
						i++
						write('/')
						break
					}
				}
			}
			continue
		}
		switch c {
		case ' ', '\n', '\t', '\r':
			if !line {
				space = true
			}
		case '(':
			paren++
			write(c)
		case ')':
			if paren > 0 {
				paren--
			}
			write(c)
		case '{':
			write(c)
			depth++
			newline()
		case '}':
			newline()
			if depth > 0 {
				depth--
			}
			write(c)
			if i+1 < len(s) && s[i+1] != ';' && s[i+1] != ',' && s[i+1] != ')' {
				newline()
			}
		case ';':
			write(c)
			if paren == 0 {
				newline()
			} else {
				space = true
			}
		default:
			write(c)
		}
	}
	return strings.TrimSpace(out.String())
}

type codetidyXMLToken struct {
	raw    string
	kind   int
	depth  int
	mixed  bool
	parent int
}

func codetidyXMLPretty(_ context.Context, a []any, b []byte) ([]byte, error) {
	d := xml.NewDecoder(bytes.NewReader(b))
	var tokens []codetidyXMLToken
	var stack []int
	var last int64
	for {
		t, e := d.Token()
		end := d.InputOffset()
		if e == io.EOF {
			break
		}
		if e != nil {
			return nil, e
		}
		parent := -1
		if len(stack) > 0 {
			parent = stack[len(stack)-1]
		}
		item := codetidyXMLToken{raw: string(b[last:end]), depth: len(stack), parent: parent}
		last = end
		switch v := t.(type) {
		case xml.StartElement:
			item.kind = 1
			tokens = append(tokens, item)
			stack = append(stack, len(tokens)-1)
			continue
		case xml.EndElement:
			item.kind = 2
			if len(stack) == 0 {
				return nil, fmt.Errorf("unexpected closing element")
			}
			item.depth = len(stack) - 1
			item.parent = tokens[stack[len(stack)-1]].parent
			item.mixed = tokens[stack[len(stack)-1]].mixed
			stack = stack[:len(stack)-1]
		case xml.CharData:
			item.kind = 3
			if strings.TrimSpace(string(v)) != "" && parent >= 0 {
				tokens[parent].mixed = true
			}
		}
		tokens = append(tokens, item)
	}
	if len(stack) != 0 {
		return nil, fmt.Errorf("unclosed XML element")
	}
	var out strings.Builder
	indent := engine.ArgString(a, 0, "\t")
	for i, t := range tokens {
		if t.raw == "" {
			continue
		}
		if t.kind == 3 && strings.TrimSpace(t.raw) == "" && t.parent >= 0 && !tokens[t.parent].mixed {
			continue
		}
		if i > 0 && t.kind != 3 && !t.mixed && (t.parent < 0 || !tokens[t.parent].mixed) {
			out.WriteByte('\n')
			out.WriteString(strings.Repeat(indent, t.depth))
		}
		out.WriteString(t.raw)
	}
	return []byte(out.String()), nil
}
func codetidySQL(s string, pretty bool) string {
	var out strings.Builder
	var tok strings.Builder
	flush := func() {
		if tok.Len() == 0 {
			return
		}
		v := tok.String()
		tok.Reset()
		switch strings.ToUpper(v) {
		case "SELECT", "FROM", "WHERE", "GROUP", "ORDER", "HAVING", "LIMIT", "JOIN", "LEFT", "RIGHT", "INNER", "VALUES", "SET", "UNION":
			if pretty && out.Len() > 0 {
				out.WriteByte('\n')
			}
		}
		out.WriteString(v)
	}
	space := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c == '-' && i+1 < len(s) && s[i+1] == '-') || c == '#' {
			flush()
			if space && out.Len() > 0 {
				out.WriteByte(' ')
			}
			space = false
			for i < len(s) && s[i] != '\n' {
				out.WriteByte(s[i])
				i++
			}
			out.WriteByte('\n')
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			flush()
			if space && out.Len() > 0 {
				out.WriteByte(' ')
			}
			space = false
			out.WriteString("/*")
			i += 2
			for i < len(s) {
				if s[i] == '*' && i+1 < len(s) && s[i+1] == '/' {
					out.WriteString("*/")
					i++
					break
				}
				out.WriteByte(s[i])
				i++
			}
			continue
		}
		if c == '\'' || c == '"' || c == '`' {
			flush()
			if space && out.Len() > 0 {
				out.WriteByte(' ')
			}
			space = false
			q := c
			out.WriteByte(c)
			for i++; i < len(s); i++ {
				out.WriteByte(s[i])
				if s[i] == '\\' && i+1 < len(s) {
					i++
					out.WriteByte(s[i])
					continue
				}
				if s[i] == q {
					if i+1 < len(s) && s[i+1] == q {
						i++
						out.WriteByte(s[i])
						continue
					}
					break
				}
			}
			continue
		}
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			flush()
			space = true
			continue
		}
		if space {
			if out.Len() > 0 {
				out.WriteByte(' ')
			}
			space = false
		}
		tok.WriteByte(c)
	}
	flush()
	return strings.TrimSpace(out.String())
}
func codetidyJSParse(_ context.Context, a []any, b []byte) ([]byte, error) {
	ast, e := pjs.Parse(parse.NewInputBytes(b), pjs.Options{})
	if e != nil {
		return nil, e
	}
	body := make([]map[string]string, 0, len(ast.List))
	for _, st := range ast.List {
		body = append(body, map[string]string{"type": strings.TrimPrefix(fmt.Sprintf("%T", st), "*js."), "source": st.String()})
	}
	out := map[string]any{"type": "Program", "sourceType": "script", "body": body}
	if engine.ArgBool(a, 2, false) || engine.ArgBool(a, 3, false) {
		l := pjs.NewLexer(parse.NewInputBytes(b))
		var tokens, comments []map[string]any
		pos := 0
		for {
			tt, data := l.Next()
			if tt == pjs.ErrorToken {
				if e := l.Err(); e != nil && e != io.EOF {
					return nil, e
				}
				break
			}
			start := pos
			pos += len(data)
			if tt == pjs.WhitespaceToken || tt == pjs.LineTerminatorToken {
				continue
			}
			t := map[string]any{"type": tt.String(), "value": string(data)}
			if engine.ArgBool(a, 1, false) {
				t["range"] = []int{start, pos}
			}
			if engine.ArgBool(a, 0, false) {
				line := 1 + bytes.Count(b[:start], []byte("\n"))
				endline := 1 + bytes.Count(b[:pos], []byte("\n"))
				t["loc"] = map[string]any{"start": map[string]int{"line": line, "column": start - (bytes.LastIndexByte(b[:start], '\n') + 1)}, "end": map[string]int{"line": endline, "column": pos - (bytes.LastIndexByte(b[:pos], '\n') + 1)}}
			}
			if tt == pjs.CommentToken || tt == pjs.CommentLineTerminatorToken {
				comments = append(comments, t)
			} else {
				tokens = append(tokens, t)
			}
		}
		if engine.ArgBool(a, 2, false) {
			if tokens == nil {
				tokens = []map[string]any{}
			}
			out["tokens"] = tokens
		}
		if engine.ArgBool(a, 3, false) {
			if comments == nil {
				comments = []map[string]any{}
			}
			out["comments"] = comments
		}
	}
	return json.MarshalIndent(out, "", "  ")
}
