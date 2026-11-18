package ops

import (
	"encoding/json"
	"fmt"
	"html"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

func extractorsMoreDelimiter(args []any, i int, def string) (string, error) {
	return parseEscapedChars(engine.ArgString(args, i, def))
}

func extractorsMoreJPath(data []byte, args []any) ([]byte, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("invalid input JSON: %w", err)
	}
	q := engine.ArgString(args, 0, "")
	vals, err := extractorsMoreJSONQuery(v, q)
	if err != nil {
		return nil, err
	}
	d, err := extractorsMoreDelimiter(args, 1, `\n`)
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, v := range vals {
		b, e := json.Marshal(v)
		if e != nil {
			return nil, e
		}
		out = append(out, string(b))
	}
	return []byte(strings.Join(out, d)), nil
}
func extractorsMoreChildren(v any) []any {
	switch x := v.(type) {
	case []any:
		return x
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		a := []any{}
		for _, k := range keys {
			a = append(a, x[k])
		}
		return a
	}
	return nil
}
func extractorsMoreField(v any, k string) []any {
	if m, ok := v.(map[string]any); ok {
		if x, ok := m[k]; ok {
			return []any{x}
		}
	}
	return nil
}
func extractorsMoreCompare(a, b any, op string) bool {
	af, aok := a.(float64)
	bf, bok := b.(float64)
	if aok && bok {
		switch op {
		case "=", "==":
			return af == bf
		case "!=":
			return af != bf
		case ">":
			return af > bf
		case "<":
			return af < bf
		case ">=":
			return af >= bf
		case "<=":
			return af <= bf
		}
	}
	as := fmt.Sprint(a)
	bs := fmt.Sprint(b)
	switch op {
	case "=", "==":
		return as == bs
	case "!=":
		return as != bs
	case ">":
		return as > bs
	case "<":
		return as < bs
	case ">=":
		return as >= bs
	case "<=":
		return as <= bs
	}
	return false
}

var extractorsMoreFilterRE = regexp.MustCompile(`^\s*@?\.?([\w.-]+)\s*(==|!=|>=|<=|=|>|<)\s*(.*?)\s*$`)

func extractorsMoreFilter(v any, s string) (bool, error) {
	m := extractorsMoreFilterRE.FindStringSubmatch(s)
	if m == nil {
		return false, fmt.Errorf("invalid filter: %s", s)
	}
	var b any
	if len(m[3]) >= 2 && m[3][0] == '\'' && m[3][len(m[3])-1] == '\'' {
		b = m[3][1 : len(m[3])-1]
	} else if err := json.Unmarshal([]byte(m[3]), &b); err != nil {
		return false, fmt.Errorf("invalid filter value: %s", m[3])
	}
	cur := []any{v}
	for _, k := range strings.Split(m[1], ".") {
		next := []any{}
		for _, x := range cur {
			next = append(next, extractorsMoreField(x, k)...)
		}
		cur = next
	}
	return len(cur) > 0 && extractorsMoreCompare(cur[0], b, m[2]), nil
}
func extractorsMoreJSONQuery(v any, q string) ([]any, error) {
	if !strings.HasPrefix(q, "$") {
		return nil, fmt.Errorf("invalid path: %s", q)
	}
	vals := []any{v}
	q = q[1:]
	for len(q) > 0 {
		recursive := false
		key := ""
		bracket := false
		if strings.HasPrefix(q, "..") {
			recursive = true
			q = q[2:]
		} else if q[0] == '.' {
			q = q[1:]
		} else if q[0] == '[' {
			bracket = true
		} else {
			return nil, fmt.Errorf("invalid path near %s", q)
		}
		if bracket {
			end := -1
			quote := byte(0)
			for i := 1; i < len(q); i++ {
				c := q[i]
				if quote != 0 {
					if c == quote && q[i-1] != '\\' {
						quote = 0
					}
				} else if c == '\'' || c == '"' {
					quote = c
				} else if c == ']' {
					end = i
					break
				}
			}
			if end < 0 {
				return nil, fmt.Errorf("unclosed bracket")
			}
			key = strings.TrimSpace(q[1:end])
			q = q[end+1:]
		} else {
			i := 0
			for i < len(q) && q[i] != '.' && q[i] != '[' {
				i++
			}
			key = q[:i]
			q = q[i:]
			if key == "" {
				return nil, fmt.Errorf("empty path component")
			}
		}
		next := []any{}
		var visit func(any)
		visit = func(x any) {
			if key == "*" {
				next = append(next, extractorsMoreChildren(x)...)
			} else {
				next = append(next, extractorsMoreField(x, key)...)
			}
			if recursive {
				for _, c := range extractorsMoreChildren(x) {
					visit(c)
				}
			}
		}
		if bracket && len(key) >= 2 && (key[0] == '\'' || key[0] == '"') {
			if key[len(key)-1] != key[0] {
				return nil, fmt.Errorf("invalid quoted key")
			}
			key = key[1 : len(key)-1]
			for _, x := range vals {
				visit(x)
			}
		} else if bracket && strings.HasPrefix(key, "?(") && strings.HasSuffix(key, ")") {
			for _, x := range vals {
				for _, c := range extractorsMoreChildren(x) {
					ok, e := extractorsMoreFilter(c, key[2:len(key)-1])
					if e != nil {
						return nil, e
					}
					if ok {
						next = append(next, c)
					}
				}
			}
		} else if bracket && key != "*" {
			n, e := strconv.Atoi(key)
			if e != nil {
				return nil, fmt.Errorf("invalid array index: %s", key)
			}
			for _, x := range vals {
				if a, ok := x.([]any); ok && n >= 0 && n < len(a) {
					next = append(next, a[n])
				}
			}
		} else {
			for _, x := range vals {
				visit(x)
			}
		}
		vals = next
	}
	return vals, nil
}
func extractorsMoreJsonata(data []byte, args []any) ([]byte, error) {
	var v any
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, err
	}
	q := strings.TrimSpace(engine.ArgString(args, 0, "string"))
	result, err := extractorsMoreJSONataEval(v, q)
	if err != nil {
		return nil, err
	}
	return json.Marshal(result)
}

var extractorsMoreJSONataMap = regexp.MustCompile(`^\$map\(([^,]+),\s*function\(\s*\$([\w]+)\s*\)\s*\{\s*\$[\w]+((?:\.[\w-]+)*)\s*\}\s*\)$`)
var extractorsMoreJSONataFilter = regexp.MustCompile(`\[\s*([\w.-]+\s*(?:==|!=|>=|<=|=|>|<)\s*(?:[^\]]+))\]`)

func extractorsMoreJSONataEval(v any, q string) (any, error) {
	if m := extractorsMoreJSONataMap.FindStringSubmatch(q); m != nil {
		x, e := extractorsMoreJSONataEval(v, strings.TrimSpace(m[1]))
		if e != nil {
			return nil, e
		}
		a, ok := x.([]any)
		if !ok {
			return nil, fmt.Errorf("map requires an array")
		}
		out := make([]any, 0, len(a))
		for _, item := range a {
			z, e := extractorsMoreJSONataEval(item, "$"+m[3])
			if e != nil {
				return nil, e
			}
			out = append(out, z)
		}
		return out, nil
	}

	for _, fn := range []string{"$sum(", "$count(", "$keys("} {
		if strings.HasPrefix(q, fn) && strings.HasSuffix(q, ")") {
			x, e := extractorsMoreJSONataEval(v, strings.TrimSpace(q[len(fn):len(q)-1]))
			if e != nil {
				return nil, e
			}
			a, ok := x.([]any)
			if !ok {
				a = []any{x}
			}
			switch fn {
			case "$count(":
				return len(a), nil
			case "$sum(":
				var n float64
				for _, z := range a {
					f, ok := z.(float64)
					if !ok {
						return nil, fmt.Errorf("sum requires numbers")
					}
					n += f
				}
				return n, nil
			case "$keys(":
				m, ok := x.(map[string]any)
				if !ok {
					return nil, fmt.Errorf("keys requires object")
				}
				keys := make([]string, 0, len(m))
				for k := range m {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				return keys, nil
			}
		}
	}
	if q == "$" {
		return v, nil
	}
	if !strings.HasPrefix(q, "$") {
		q = "$." + q
	}
	q = extractorsMoreJSONataFilter.ReplaceAllString(q, "[?(@.$1)]")
	vals, e := extractorsMoreJSONQuery(v, q)
	if e != nil {
		return nil, e
	}
	if len(vals) == 0 {
		return "", nil
	}
	if len(vals) == 1 {
		return vals[0], nil
	}
	return vals, nil
}
func extractorsMoreTemplate(data []byte, args []any) ([]byte, error) {
	var v any
	if e := json.Unmarshal(data, &v); e != nil {
		return nil, e
	}
	s, e := extractorsMoreRender(engine.ArgString(args, 0, ""), v)
	return []byte(s), e
}
func extractorsMoreRender(t string, v any) (string, error) {
	var out strings.Builder
	for {
		i := strings.Index(t, "{{")
		if i < 0 {
			out.WriteString(t)
			break
		}
		out.WriteString(t[:i])
		t = t[i+2:]
		j := strings.Index(t, "}}")
		if j < 0 {
			return "", fmt.Errorf("unclosed template tag")
		}
		tag := strings.TrimSpace(t[:j])
		t = t[j+2:]
		if strings.HasPrefix(tag, "#each ") {
			end := strings.Index(t, "{{/each}}")
			if end < 0 {
				return "", fmt.Errorf("unclosed each")
			}
			key := strings.TrimSpace(strings.TrimPrefix(tag, "#each "))
			a := extractorsMoreField(v, key)
			if len(a) > 0 {
				for _, x := range extractorsMoreChildren(a[0]) {
					s, e := extractorsMoreRender(t[:end], x)
					if e != nil {
						return "", e
					}
					out.WriteString(s)
				}
			}
			t = t[end+len("{{/each}}"):]
			continue
		}
		if strings.HasPrefix(tag, "#") || strings.HasPrefix(tag, "/") {
			return "", fmt.Errorf("unsupported template tag %s", tag)
		}
		var x any = v
		if tag != "this" && tag != "." {
			for _, k := range strings.Split(tag, ".") {
				a := extractorsMoreField(x, k)
				if len(a) == 0 {
					x = nil
					break
				}
				x = a[0]
			}
		}
		if x != nil {
			out.WriteString(html.EscapeString(fmt.Sprint(x)))
		}
	}
	return out.String(), nil
}
