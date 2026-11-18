package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"fmt"
	"html"
	"io"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

func codetidyWhole(ctx context.Context, in *engine.Stream, fn func([]byte) ([]byte, error)) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		b, e := io.ReadAll(io.LimitReader(r, materializeLimit+1))
		if e != nil {
			return e
		}
		if int64(len(b)) > materializeLimit {
			return engine.ErrLimitExceeded
		}
		out, e := fn(b)
		if e != nil {
			return e
		}
		_, e = w.Write(out)
		return e
	})
}
func codetidyAdd(reg *engine.Registry, name string, ingredients []engine.Ingredient, fn func(context.Context, []any, []byte) ([]byte, error)) {
	desc := name
	switch name {
	case "Jq":
		desc = "Subset: identity, field and index paths, iteration, pipes, select, map, length, keys and comparisons; returns the last result."
	case "Render Markdown":
		desc = "Render a subset of Markdown: headings, paragraphs, lists, fenced code, links, emphasis and inline code."
	case "Syntax highlighter":
		desc = "Simple lexical highlighting for JavaScript, JSON, CSS, Go, Python and SQL."
	case "JavaScript Minify", "CSS Minify", "XML Minify":
		desc = "Conservative lexical minification; preserves literals and significant whitespace."
	}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Code tidy", Description: desc, Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return codetidyWhole(ctx, in, func(b []byte) ([]byte, error) { return fn(ctx, args, b) }), nil
	}})
}
func registerCodeTidyExtra(reg *engine.Registry) {
	codetidyAdd(reg, "Jq", []engine.Ingredient{{Name: "Query", Type: "string", Value: ""}, {Name: "Raw", Type: "boolean", Value: false}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		var v any
		if e := json.Unmarshal(b, &v); e != nil {
			return nil, e
		}
		vs, e := codetidyJQ(ctx, engine.ArgString(a, 0, ""), v, 0)
		if e != nil {
			return nil, e
		}
		if len(vs) == 0 {
			return nil, nil
		}
		v = vs[len(vs)-1]
		if s, ok := v.(string); ok && engine.ArgBool(a, 1, false) {
			return []byte(s), nil
		}
		return json.Marshal(v)
	})
	for _, name := range []string{"CSS Minify", "JavaScript Minify", "XML Minify"} {
		name := name
		var ing []engine.Ingredient
		if name != "JavaScript Minify" {
			ing = []engine.Ingredient{{Name: "Preserve comments", Type: "boolean", Value: false}}
		}
		codetidyAdd(reg, name, ing, func(_ context.Context, a []any, b []byte) ([]byte, error) {
			return codetidyMinify(string(b), name, engine.ArgBool(a, 0, false))
		})
	}
	codetidyAdd(reg, "Syntax highlighter", []engine.Ingredient{{Name: "Language", Type: "option", Value: "auto detect", Options: []string{"auto detect", "javascript", "json", "css", "go", "python", "sql"}}}, func(_ context.Context, a []any, b []byte) ([]byte, error) {
		s, e := codetidyHighlight(string(b), engine.ArgString(a, 0, "auto detect"))
		return []byte(s), e
	})
	codetidyAdd(reg, "Render Markdown", []engine.Ingredient{{Name: "Autoconvert URLs to links", Type: "boolean", Value: false}, {Name: "Enable syntax highlighting", Type: "boolean", Value: true}, {Name: "Open links in new tab.", Type: "boolean", Value: false}}, codetidyMarkdown)
}
func codetidyWord(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '$' || c >= 128
}
func codetidyMinify(s, kind string, preserve bool) ([]byte, error) {
	if kind == "XML Minify" {
		var out strings.Builder
		for i := 0; i < len(s); {
			if strings.HasPrefix(s[i:], "<!--") {
				j := strings.Index(s[i+4:], "-->")
				if j < 0 {
					return nil, fmt.Errorf("unterminated XML comment")
				}
				j += i + 7
				if preserve {
					out.WriteString(s[i:j])
				}
				i = j
				continue
			}
			if s[i] == '<' {
				j := i + 1
				q := byte(0)
				for ; j < len(s); j++ {
					c := s[j]
					if q != 0 {
						if c == q {
							q = 0
						}
					} else if c == '\'' || c == '"' {
						q = c
					} else if c == '>' {
						j++
						break
					}
				}
				if j > len(s) || j == len(s) && s[j-1] != '>' {
					return nil, fmt.Errorf("unterminated XML tag")
				}
				out.WriteString(s[i:j])
				i = j
				continue
			}
			j := strings.IndexByte(s[i:], '<')
			if j < 0 {
				j = len(s)
			} else {
				j += i
			}
			t := s[i:j]
			out.WriteString(t)
			i = j
		}
		return []byte(out.String()), nil
	}
	var out strings.Builder
	pending := false
	newline := false
	prev := byte(0)
	lastWord := ""
	js := kind == "JavaScript Minify"
	emit := func(t string) {
		if t == "" {
			return
		}
		c := t[0]
		if pending && out.Len() > 0 {
			if !js {
				out.WriteByte(' ')
			} else if newline {
				out.WriteByte('\n')
			} else if codetidyWord(prev) && codetidyWord(c) || prev == '+' && c == '+' || prev == '-' && c == '-' || prev == '/' && c == '/' {
				out.WriteByte(' ')
			}
		}
		out.WriteString(t)
		prev = t[len(t)-1]
		pending = false
		newline = false
	}
	for i := 0; i < len(s); {
		c := s[i]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			pending = true
			if c == '\n' || c == '\r' {
				newline = true
			}
			i++
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			j := strings.Index(s[i+2:], "*/")
			if j < 0 {
				return nil, fmt.Errorf("unterminated comment")
			}
			j += i + 4
			if preserve {
				emit(s[i:j])
			} else {
				pending = true
				if strings.ContainsAny(s[i:j], "\r\n") {
					newline = true
				}
			}
			i = j
			continue
		}
		if js && c == '/' && i+1 < len(s) && s[i+1] == '/' {
			j := strings.IndexByte(s[i+2:], '\n')
			if j < 0 {
				break
			}
			i += j + 2
			pending = true
			newline = true
			continue
		}
		if c == '\'' || c == '"' || js && c == '`' {
			q := c
			j := i + 1
			for j < len(s) {
				if s[j] == '\\' {
					j += 2
					continue
				}
				if s[j] == q {
					j++
					break
				}
				j++
			}
			if j > len(s) || j == len(s) && s[j-1] != q {
				return nil, fmt.Errorf("unterminated string")
			}
			emit(s[i:j])
			i = j
			lastWord = ""
			continue
		}
		if js && c == '/' && (out.Len() == 0 || strings.ContainsRune("=(:,[!&|?{};", rune(prev)) || lastWord == "return" || lastWord == "throw" || lastWord == "case") {
			j := i + 1
			class := false
			for j < len(s) {
				if s[j] == '\\' {
					j += 2
					continue
				}
				if s[j] == '[' {
					class = true
				}
				if s[j] == ']' {
					class = false
				}
				if s[j] == '/' && !class {
					j++
					for j < len(s) && codetidyWord(s[j]) {
						j++
					}
					break
				}
				if s[j] == '\n' {
					return nil, fmt.Errorf("unterminated regex")
				}
				j++
			}
			if j > len(s) || j == len(s) && s[j-1] != '/' && !codetidyWord(s[j-1]) {
				return nil, fmt.Errorf("unterminated regex")
			}
			emit(s[i:j])
			i = j
			lastWord = ""
			continue
		}
		if codetidyWord(c) {
			j := i + 1
			for j < len(s) && codetidyWord(s[j]) {
				j++
			}
			lastWord = s[i:j]
			emit(s[i:j])
			i = j
			continue
		}
		lastWord = ""
		emit(s[i : i+1])
		i++
	}
	return []byte(out.String()), nil
}

var codetidyHighlightRE = regexp.MustCompile(`(?m)(//[^\n]*|/\*[\s\S]*?\*/|#[^\n]*|"(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*'|` + "`(?:\\\\.|[^`\\\\])*`" + `|\b[0-9]+(?:\.[0-9]+)?\b|\b[A-Za-z_$][\w$]*\b)`)

func codetidyHighlight(code, lang string) (string, error) {
	switch strings.ToLower(lang) {
	case "", "auto detect", "javascript", "js", "json", "css", "go", "golang", "python", "py", "sql":
	default:
		return "", fmt.Errorf("unsupported language %q", lang)
	}
	keywords := map[string]bool{}
	for _, w := range strings.Fields("var let const function return if else for while class new true false null undefined import from export package func type struct range def print SELECT FROM WHERE AND OR select from where and or") {
		keywords[w] = true
	}
	var out strings.Builder
	last := 0
	for _, m := range codetidyHighlightRE.FindAllStringIndex(code, -1) {
		out.WriteString(html.EscapeString(code[last:m[0]]))
		t := code[m[0]:m[1]]
		class := ""
		switch {
		case strings.HasPrefix(t, "//"), strings.HasPrefix(t, "/*"), strings.HasPrefix(t, "#"):
			class = "c"
		case t[0] == '\'' || t[0] == '"' || t[0] == '`':
			class = "s"
		case t[0] >= '0' && t[0] <= '9':
			class = "m"
		case keywords[t]:
			class = "k"
		}
		if class != "" {
			out.WriteString(`<span class="` + class + `">`)
		}
		out.WriteString(html.EscapeString(t))
		if class != "" {
			out.WriteString("</span>")
		}
		last = m[1]
	}
	out.WriteString(html.EscapeString(code[last:]))
	return out.String(), nil
}

// Split only at top-level delimiters, respecting strings and parentheses.
func codetidySplit(s string, sep byte) []string {
	var out []string
	start, depth := 0, 0
	q := byte(0)
	escape := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if q != 0 {
			if escape {
				escape = false
			} else if c == '\\' {
				escape = true
			} else if c == q {
				q = 0
			}
			continue
		}
		if c == '"' {
			q = c
			continue
		}
		if c == '(' || c == '[' {
			depth++
		}
		if c == ')' || c == ']' {
			depth--
		}
		if c == sep && depth == 0 {
			out = append(out, strings.TrimSpace(s[start:i]))
			start = i + 1
		}
	}
	return append(out, strings.TrimSpace(s[start:]))
}
func codetidyJQ(ctx context.Context, q string, v any, depth int) ([]any, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if depth > 64 {
		return nil, fmt.Errorf("query nesting too deep")
	}
	q = strings.TrimSpace(q)
	if q == "" {
		return nil, fmt.Errorf("empty query")
	}
	parts := codetidySplit(q, '|')
	if len(parts) > 1 {
		vs := []any{v}
		for _, p := range parts {
			var next []any
			for _, x := range vs {
				r, e := codetidyJQ(ctx, p, x, depth+1)
				if e != nil {
					return nil, e
				}
				next = append(next, r...)
				if len(next) > 100000 {
					return nil, fmt.Errorf("too many results")
				}
			}
			vs = next
		}
		return vs, nil
	}
	if strings.HasPrefix(q, "select(") && strings.HasSuffix(q, ")") {
		r, e := codetidyJQ(ctx, q[7:len(q)-1], v, depth+1)
		if e != nil {
			return nil, e
		}
		if len(r) > 0 && r[0] != nil && r[0] != false {
			return []any{v}, nil
		}
		return nil, nil
	}
	if strings.HasPrefix(q, "map(") && strings.HasSuffix(q, ")") {
		arr, ok := v.([]any)
		if !ok {
			return nil, fmt.Errorf("map requires array")
		}
		out := []any{}
		for _, x := range arr {
			r, e := codetidyJQ(ctx, q[4:len(q)-1], x, depth+1)
			if e != nil {
				return nil, e
			}
			out = append(out, r...)
		}
		return []any{out}, nil
	}
	for _, op := range []string{"==", "!=", ">=", "<=", ">", "<"} {
		if i := strings.Index(q, op); i > 0 {
			l, e := codetidyJQ(ctx, q[:i], v, depth+1)
			if e != nil {
				return nil, e
			}
			r, e := codetidyJQ(ctx, q[i+len(op):], v, depth+1)
			if e != nil {
				return nil, e
			}
			if len(l) == 0 || len(r) == 0 {
				return nil, nil
			}
			lb, _ := json.Marshal(l[0])
			rb, _ := json.Marshal(r[0])
			cmp := strings.Compare(string(lb), string(rb))
			if a, ok := l[0].(float64); ok {
				if b, ok := r[0].(float64); ok {
					cmp = 0
					if a < b {
						cmp = -1
					} else if a > b {
						cmp = 1
					}
				}
			}
			result := false
			switch op {
			case "==":
				result = cmp == 0
			case "!=":
				result = cmp != 0
			case ">":
				result = cmp > 0
			case "<":
				result = cmp < 0
			case ">=":
				result = cmp >= 0
			case "<=":
				result = cmp <= 0
			}
			return []any{result}, nil
		}
	}
	if q == "length" {
		switch x := v.(type) {
		case []any:
			return []any{len(x)}, nil
		case map[string]any:
			return []any{len(x)}, nil
		case string:
			return []any{len([]rune(x))}, nil
		case nil:
			return []any{0}, nil
		default:
			return nil, fmt.Errorf("length requires array, object, string or null")
		}
	}
	if q == "keys" {
		switch x := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(x))
			for k := range x {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			return []any{keys}, nil
		case []any:
			keys := make([]int, len(x))
			for i := range x {
				keys[i] = i
			}
			return []any{keys}, nil
		default:
			return nil, fmt.Errorf("keys requires array or object")
		}
	}
	if q[0] != '.' {
		var x any
		if e := json.Unmarshal([]byte(q), &x); e != nil {
			return nil, fmt.Errorf("unsupported query %q", q)
		}
		return []any{x}, nil
	}
	vs := []any{v}
	for i := 1; i < len(q); {
		if q[i] == '.' {
			i++
			continue
		}
		if q[i] == '[' {
			j := strings.IndexByte(q[i:], ']')
			if j < 0 {
				return nil, fmt.Errorf("unclosed index")
			}
			j += i
			key := strings.TrimSpace(q[i+1 : j])
			var next []any
			for _, x := range vs {
				if key == "" {
					switch a := x.(type) {
					case []any:
						next = append(next, a...)
					case map[string]any:
						ks := make([]string, 0, len(a))
						for k := range a {
							ks = append(ks, k)
						}
						sort.Strings(ks)
						for _, k := range ks {
							next = append(next, a[k])
						}
					default:
						return nil, fmt.Errorf("cannot iterate value")
					}
				} else if strings.HasPrefix(key, `"`) {
					var k string
					if json.Unmarshal([]byte(key), &k) != nil {
						return nil, fmt.Errorf("invalid key")
					}
					a, ok := x.(map[string]any)
					if !ok {
						return nil, fmt.Errorf("cannot index value with key")
					}
					next = append(next, a[k])
				} else {
					n, e := strconv.Atoi(key)
					if e != nil {
						return nil, fmt.Errorf("invalid index")
					}
					a, ok := x.([]any)
					if !ok {
						return nil, fmt.Errorf("cannot index non-array")
					}
					if n < 0 {
						n += len(a)
					}
					if n < 0 || n >= len(a) {
						next = append(next, nil)
					} else {
						next = append(next, a[n])
					}
				}
			}
			vs = next
			i = j + 1
			continue
		}
		j := i
		for j < len(q) && codetidyWord(q[j]) {
			j++
		}
		if j == i {
			return nil, fmt.Errorf("unsupported path %q", q[i:])
		}
		key := q[i:j]
		for n, x := range vs {
			if x == nil {
				vs[n] = nil
				continue
			}
			a, ok := x.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("cannot index non-object")
			}
			vs[n] = a[key]
		}
		i = j
	}
	return vs, nil
}

var codetidyMDLink = regexp.MustCompile(`\[([^\]]+)\]\(([^ )]+)\)`)
var codetidyMDBold = regexp.MustCompile(`\*\*([^*]+)\*\*`)
var codetidyMDItalic = regexp.MustCompile(`\*([^*]+)\*`)
var codetidyMDCode = regexp.MustCompile("`([^`]+)`")
var codetidyMDURL = regexp.MustCompile(`https?://[^\s<>"']+`)

func codetidyInline(s string, auto, blank bool) string {
	s = html.EscapeString(s)
	target := ""
	if blank {
		target = ` target="_blank" rel="noopener noreferrer"`
	}
	s = codetidyMDCode.ReplaceAllString(s, "<code>$1</code>")
	s = codetidyMDBold.ReplaceAllString(s, "<strong>$1</strong>")
	s = codetidyMDItalic.ReplaceAllString(s, "<em>$1</em>")
	if auto {
		s = codetidyMDURL.ReplaceAllStringFunc(s, func(u string) string { return `<a href="` + u + `"` + target + `>` + u + `</a>` })
	}
	return codetidyMDLink.ReplaceAllStringFunc(s, func(m string) string {
		parts := codetidyMDLink.FindStringSubmatch(m)
		dest := strings.ToLower(html.UnescapeString(parts[2]))
		if strings.HasPrefix(dest, "javascript:") || strings.HasPrefix(dest, "vbscript:") || strings.HasPrefix(dest, "data:") {
			return parts[1]
		}
		return `<a href="` + parts[2] + `"` + target + `>` + parts[1] + `</a>`
	})
}
func codetidyMarkdown(ctx context.Context, a []any, b []byte) ([]byte, error) {
	lines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	var out strings.Builder
	out.WriteString(`<div style="font-family: var(--primary-font-family)">`)
	auto := engine.ArgBool(a, 0, false)
	highlight := engine.ArgBool(a, 1, true)
	blank := engine.ArgBool(a, 2, false)
	inline := func(s string) string { return codetidyInline(s, auto, blank) }
	for i := 0; i < len(lines); {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		line := lines[i]
		if strings.TrimSpace(line) == "" {
			i++
			continue
		}
		if strings.HasPrefix(line, "```") {
			lang := strings.TrimSpace(line[3:])
			i++
			var code strings.Builder
			for i < len(lines) && !strings.HasPrefix(lines[i], "```") {
				code.WriteString(lines[i])
				code.WriteByte('\n')
				i++
			}
			if i < len(lines) {
				i++
			}
			s := html.EscapeString(code.String())
			if highlight && lang != "" {
				if h, e := codetidyHighlight(code.String(), lang); e == nil {
					s = h
				}
			}
			if lang != "" {
				fmt.Fprintf(&out, "<pre><code class=\"language-%s\">%s</code></pre>\n", html.EscapeString(lang), s)
			} else {
				fmt.Fprintf(&out, "<pre><code>%s</code></pre>\n", s)
			}
			continue
		}
		n := 0
		for n < len(line) && n < 6 && line[n] == '#' {
			n++
		}
		if n > 0 && n < len(line) && line[n] == ' ' {
			fmt.Fprintf(&out, "<h%d>%s</h%d>\n", n, inline(strings.TrimSpace(line[n:])), n)
			i++
			continue
		}
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			out.WriteString("<ul>\n")
			for i < len(lines) && (strings.HasPrefix(lines[i], "- ") || strings.HasPrefix(lines[i], "* ")) {
				fmt.Fprintf(&out, "<li>%s</li>\n", inline(lines[i][2:]))
				i++
			}
			out.WriteString("</ul>\n")
			continue
		}
		var para []string
		for i < len(lines) && strings.TrimSpace(lines[i]) != "" && !strings.HasPrefix(lines[i], "```") {
			para = append(para, lines[i])
			i++
		}
		fmt.Fprintf(&out, "<p>%s</p>\n", inline(strings.Join(para, "\n")))
	}
	out.WriteString("</div>")
	return []byte(out.String()), nil
}
