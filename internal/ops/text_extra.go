package ops

import (
	"bytes"
	"context"
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

func registerTextExtra(reg *engine.Registry) {
	add := func(name string, ingredients []engine.Ingredient, fn func([]byte, []any) ([]byte, error)) {
		id := catalog.ID(name)
		if _, exists := reg.Get(id); exists {
			return
		}
		register(reg, engine.Operation{ID: id, Name: name, Category: "Text / Data", Description: name, Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(b []byte) ([]byte, error) { return fn(b, args) })
		}})
	}
	simple := func(name string, fn func(string) string) {
		add(name, nil, func(b []byte, _ []any) ([]byte, error) { return []byte(fn(string(b))), nil })
	}
	simple("To Upper case", strings.ToUpper)
	simple("To Lower case", strings.ToLower)
	simple("Swap case", func(s string) string {
		return strings.Map(func(r rune) rune {
			if unicode.IsUpper(r) {
				return unicode.ToLower(r)
			}
			if unicode.IsLower(r) {
				return unicode.ToUpper(r)
			}
			return r
		}, s)
	})
	simple("Alternating Caps", func(s string) string {
		upper := false
		return strings.Map(func(r rune) rune {
			if !unicode.IsLetter(r) {
				return r
			}
			upper = !upper
			if upper {
				return unicode.ToLower(r)
			}
			return unicode.ToUpper(r)
		}, s)
	})
	add("Reverse", []engine.Ingredient{{Name: "By", Type: "option", Value: "Character", Options: []string{"Byte", "Character", "Line"}}}, func(b []byte, a []any) ([]byte, error) {
		switch engine.ArgString(a, 0, "Character") {
		case "Byte":
			for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
				b[i], b[j] = b[j], b[i]
			}
			return b, nil
		case "Line":
			p := bytes.Split(b, []byte("\n"))
			for i, j := 0, len(p)-1; i < j; i, j = i+1, j-1 {
				p[i], p[j] = p[j], p[i]
			}
			return bytes.Join(p, []byte("\n")), nil
		default:
			r := []rune(string(b))
			for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
				r[i], r[j] = r[j], r[i]
			}
			return []byte(string(r)), nil
		}
	})
	add("Remove null bytes", nil, func(b []byte, _ []any) ([]byte, error) { return bytes.ReplaceAll(b, []byte{0}, nil), nil })
	ws := []engine.Ingredient{}
	for i, n := range []string{"Spaces", "Carriage returns (\\r)", "Line feeds (\\n)", "Tabs", "Form feeds (\\f)", "Full stops"} {
		ws = append(ws, engine.Ingredient{Name: n, Type: "boolean", Value: i < 5})
	}
	add("Remove whitespace", ws, func(b []byte, a []any) ([]byte, error) {
		for i, c := range []byte{' ', '\r', '\n', '\t', '\f', '.'} {
			if engine.ArgBool(a, i, i < 5) {
				b = bytes.ReplaceAll(b, []byte{c}, nil)
			}
		}
		return b, nil
	})
	add("Add line numbers", []engine.Ingredient{{Name: "Offset", Type: "number", Value: 0}}, func(b []byte, a []any) ([]byte, error) {
		p := strings.Split(string(b), "\n")
		w := len(fmt.Sprint(len(p)))
		for i := range p {
			p[i] = fmt.Sprintf("%*d %s", w, i+1+engine.ArgInt(a, 0, 0), p[i])
		}
		return []byte(strings.Join(p, "\n")), nil
	})
	lineNum := regexp.MustCompile(`(?m)^[ \t]{0,5}[0-9]+[\s:|,.)\]-]`)
	simple("Remove line numbers", func(s string) string { return lineNum.ReplaceAllString(s, "") })
	add("Unescape string", nil, func(b []byte, _ []any) ([]byte, error) { s, e := parseEscapedChars(string(b)); return []byte(s), e })
	nato := strings.Split("Alfa Bravo Charlie Delta Echo Foxtrot Golf Hotel India Juliett Kilo Lima Mike November Oscar Papa Quebec Romeo Sierra Tango Uniform Victor Whiskey X-ray Yankee Zulu Zero One Two Three Four Five Six Seven Eight Nine", " ")
	simple("Convert to NATO alphabet", func(s string) string {
		var out strings.Builder
		for _, r := range s {
			c := unicode.ToUpper(r)
			switch {
			case c >= 'A' && c <= 'Z':
				out.WriteString(nato[c-'A'] + " ")
			case c >= '0' && c <= '9':
				out.WriteString(nato[26+c-'0'] + " ")
			case c == ',':
				out.WriteString("Comma ")
			case c == '/':
				out.WriteString("Fraction bar ")
			case c == '.':
				out.WriteString("Full stop ")
			default:
				out.WriteRune(r)
			}
		}
		return out.String()
	})
	add("Convert Leet Speak", []engine.Ingredient{{Name: "Direction", Type: "option", Value: "To Leet Speak", Options: []string{"To Leet Speak", "From Leet Speak"}}}, func(b []byte, a []any) ([]byte, error) {
		from, to := "aAeEiIoOsStT", "443311005577"
		if engine.ArgString(a, 0, "To Leet Speak") == "From Leet Speak" {
			from, to = "431057", "aeiost"
		}
		return []byte(strings.Map(func(r rune) rune {
			if i := strings.IndexRune(from, r); i >= 0 {
				return rune(to[i])
			}
			return r
		}, string(b))), nil
	})
	for _, take := range []bool{true, false} {
		name := "Drop nth bytes"
		arg := "Drop every"
		if take {
			name = "Take nth bytes"
			arg = "Take every"
		}
		add(name, []engine.Ingredient{{Name: arg, Type: "number", Value: 4}, {Name: "Starting at", Type: "number", Value: 0}, {Name: "Apply to each line", Type: "boolean", Value: false}}, func(b []byte, a []any) ([]byte, error) {
			n, start := engine.ArgInt(a, 0, 4), engine.ArgInt(a, 1, 0)
			if n <= 0 || start < 0 {
				return nil, fmt.Errorf("invalid byte interval")
			}
			each := engine.ArgBool(a, 2, false)
			out := make([]byte, 0, len(b))
			pos := 0
			for _, c := range b {
				if each && c == '\n' {
					out = append(out, c)
					pos = 0
					continue
				}
				selected := pos >= start && (pos-start)%n == 0
				if selected == take {
					out = append(out, c)
				}
				pos++
			}
			return out, nil
		})
	}
	delimiters := []string{"Line feed", "CRLF", "Space", "Comma", "Semi-colon", "Colon", "Nothing (separate chars)"}
	delimArg := engine.Ingredient{Name: "Delimiter", Type: "option", Value: "Line feed", Options: delimiters}
	delim := func(a []any) string {
		switch engine.ArgString(a, 0, "Line feed") {
		case "CRLF":
			return "\r\n"
		case "Space":
			return " "
		case "Comma":
			return ","
		case "Semi-colon":
			return ";"
		case "Colon":
			return ":"
		case "Nothing (separate chars)":
			return ""
		default:
			return "\n"
		}
	}
	for _, head := range []bool{true, false} {
		name := "Tail"
		if head {
			name = "Head"
		}
		add(name, []engine.Ingredient{delimArg, {Name: "Number", Type: "number", Value: 10}}, func(b []byte, a []any) ([]byte, error) {
			d := delim(a)
			p := strings.Split(string(b), d)
			n := engine.ArgInt(a, 1, 10)
			cut := n
			if !head {
				if n >= 0 {
					cut = len(p) - n
				} else {
					cut = -n
				}
			} else if n < 0 {
				cut = len(p) + n
			}
			if cut < 0 {
				cut = 0
			}
			if cut > len(p) {
				cut = len(p)
			}
			if head {
				p = p[:cut]
			} else {
				p = p[cut:]
			}
			return []byte(strings.Join(p, d)), nil
		})
	}
	add("Unique", []engine.Ingredient{delimArg, {Name: "Display count", Type: "boolean", Value: false}}, func(b []byte, a []any) ([]byte, error) {
		d := delim(a)
		p := strings.Split(string(b), d)
		counts := map[string]int{}
		order := []string{}
		for _, s := range p {
			if counts[s] == 0 {
				order = append(order, s)
			}
			counts[s]++
		}
		if engine.ArgBool(a, 1, false) {
			for i, s := range order {
				order[i] = fmt.Sprintf("%d %s", counts[s], s)
			}
		}
		return []byte(strings.Join(order, d)), nil
	})
	add("Filter", []engine.Ingredient{delimArg, {Name: "Regex", Type: "string", Value: ""}, {Name: "Invert condition", Type: "boolean", Value: false}}, func(b []byte, a []any) ([]byte, error) {
		re, e := regexp.Compile(engine.ArgString(a, 1, ""))
		if e != nil {
			return nil, e
		}
		d := delim(a)
		p := strings.Split(string(b), d)
		out := make([]string, 0, len(p))
		for _, s := range p {
			if re.MatchString(s) != engine.ArgBool(a, 2, false) {
				out = append(out, s)
			}
		}
		return []byte(strings.Join(out, d)), nil
	})

}
