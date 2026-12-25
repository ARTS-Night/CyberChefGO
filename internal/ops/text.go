package ops

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"

	"cyberchefgo/internal/engine"
)

const materializeLimit int64 = engine.Unlimited

func registerText(reg *engine.Registry) {
	registerFindReplace(reg)
	registerRegex(reg)
	registerJSON(reg)
}

func compileFindRegex(pattern string, g, i, m, s bool) (*regexp.Regexp, error) {
	flags := ""
	if i {
		flags += "i"
	}
	if m {
		flags += "m"
	}
	if s {
		flags += "s"
	}
	if flags != "" {
		pattern = "(?" + flags + ")" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("regex compile error (RE2 syntax; lookahead, backreferences and recursion are unsupported): %w", err)
	}
	return re, nil
}

// regexReplaceAll applies JavaScript-style replacement patterns ($1, ${1},
// $&, `$\“ and `$'`) because CyberChef delegates Find / Replace to
// String.replace. Go's regexp.Expand treats "$1X" as a group named "1X", so it
// cannot be used directly.
func regexReplaceAll(re *regexp.Regexp, data []byte, replacement string, global bool) []byte {
	matches := re.FindAllSubmatchIndex(data, -1)
	if len(matches) == 0 {
		return data
	}
	if !global {
		matches = matches[:1]
	}
	repl := []byte(replacement)
	out := make([]byte, 0, len(data)+len(repl))
	last := 0
	for _, m := range matches {
		out = append(out, data[last:m[0]]...)
		out = appendJSReplacement(re, out, repl, data, m)
		last = m[1]
	}
	return append(out, data[last:]...)
}

func appendJSSubmatch(out []byte, src []byte, m []int, index int) []byte {
	pos := index * 2
	if index < 0 || pos+1 >= len(m) || m[pos] < 0 {
		return out
	}
	return append(out, src[m[pos]:m[pos+1]]...)
}

func appendJSReplacement(re *regexp.Regexp, out []byte, repl, src []byte, m []int) []byte {
	for i := 0; i < len(repl); i++ {
		if repl[i] != '$' {
			out = append(out, repl[i])
			continue
		}
		if i+1 >= len(repl) {
			out = append(out, '$')
			continue
		}
		c := repl[i+1]
		switch {
		case c == '$':
			out = append(out, '$')
			i++
		case c == '&':
			out = appendJSSubmatch(out, src, m, 0)
			i++
		case c == '`':
			out = append(out, src[:m[0]]...)
			i++
		case c == '\'':
			out = append(out, src[m[1]:]...)
			i++
		case c == '<':
			if end := bytes.IndexByte(repl[i+2:], '>'); end >= 0 {
				name := string(repl[i+2 : i+2+end])
				if index := re.SubexpIndex(name); index >= 0 {
					out = appendJSSubmatch(out, src, m, index)
				}
				i += end + 2
			} else {
				out = append(out, '$')
			}
		case c >= '0' && c <= '9':
			index := int(c - '0')
			consumed := 1
			if i+2 < len(repl) && repl[i+2] >= '0' && repl[i+2] <= '9' {
				two := index*10 + int(repl[i+2]-'0')
				if two <= re.NumSubexp() {
					index, consumed = two, 2
				}
			}
			if index >= 1 && index <= re.NumSubexp() {
				out = appendJSSubmatch(out, src, m, index)
				i += consumed
			} else if index == 0 {
				out = append(out, repl[i:i+1+consumed]...)
				i += consumed
			} else {
				out = append(out, '$')
			}
		default:
			out = append(out, '$')
		}
	}
	return out
}

func registerFindReplace(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Find_/_Replace", Name: "Find / Replace", Category: "Text / Data",
		Description: "Replaces all occurrences of a string or regular expression. Regex mode uses Go's RE2 engine.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Find", Type: "toggleString", Value: map[string]any{"option": "Regex", "string": ""}, Options: []string{"Regex", "Extended (\\n, \\t, \\x...)", "Simple string"}},
			{Name: "Replace", Type: "binaryString", Value: ""},
			{Name: "Global match", Type: "boolean", Value: true},
			{Name: "Case insensitive", Type: "boolean", Value: false},
			{Name: "Multiline matching", Type: "boolean", Value: true},
			{Name: "Dot matches all", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			find := engine.ArgToggle(args, 0, "Regex", "")
			if find.String == "" {
				return in, nil
			}
			pattern := find.String
			if find.Option != "Regex" {
				if find.Option == "Extended (\\n, \\t, \\x...)" {
					parsed, err := parseEscapedChars(pattern)
					if err != nil {
						return nil, err
					}
					pattern = parsed
				}
				pattern = regexp.QuoteMeta(pattern)
			}
			re, err := compileFindRegex(pattern,
				engine.ArgBool(args, 2, true), engine.ArgBool(args, 3, false),
				engine.ArgBool(args, 4, true), engine.ArgBool(args, 5, false))
			if err != nil {
				return nil, err
			}
			replacement, err := parseEscapedChars(engine.ArgString(args, 1, ""))
			if err != nil {
				return nil, err
			}
			global := engine.ArgBool(args, 2, true)
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				return regexReplaceAll(re, data, replacement, global), nil
			})
		},
	})
}

func registerRegex(reg *engine.Registry) {
	builtins := []string{
		"",
		`(?:(?:[01]?\d\d|2[0-4]\d|25[0-5]|\d)\.){3}(?:25[0-5]|2[0-4]\d|[01]?\d\d|\d)`,
		`[A-Za-z0-9._%+\-]+@[A-Za-z0-9.\-]+\.[A-Za-z]{2,}`,
		`[A-Fa-f\d]{2}(?:[:-][A-Fa-f\d]{2}){5}`,
		`[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}`,
	}
	register(reg, engine.Operation{
		ID: "Regular_expression", Name: "Regular expression", Category: "Text / Data",
		Description: "Finds regex matches. Output is a plain offset/match list (the official operation renders HTML highlights).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Built in regexes", Type: "option", Value: "", Options: builtins, Hint: "Empty = user defined"},
			{Name: "Regex", Type: "text", Value: ""},
			{Name: "Case insensitive", Type: "boolean", Value: true},
			{Name: "^ and $ match at newlines", Type: "boolean", Value: true},
			{Name: "Dot matches all", Type: "boolean", Value: false},
			{Name: "Unicode support", Type: "boolean", Value: false, Hint: "Always enabled in Go's RE2"},
			{Name: "Astral support", Type: "boolean", Value: false, Hint: "Always enabled in Go's RE2"},
			{Name: "Display total", Type: "boolean", Value: false},
			{Name: "Output format", Type: "option", Value: "Match list", Options: []string{"Match list", "Count"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			pattern := engine.ArgString(args, 1, "")
			if pattern == "" {
				pattern = engine.ArgString(args, 0, "")
			}
			if pattern == "" {
				return nil, fmt.Errorf("regex pattern must not be empty")
			}
			re, err := compileFindRegex(pattern, true,
				engine.ArgBool(args, 2, true), engine.ArgBool(args, 3, true), engine.ArgBool(args, 4, false))
			if err != nil {
				return nil, err
			}
			showTotal := engine.ArgBool(args, 7, false)
			countOnly := engine.ArgString(args, 8, "Match list") == "Count"
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				matches := re.FindAllSubmatchIndex(data, -1)
				var out bytes.Buffer
				if countOnly {
					fmt.Fprintln(&out, len(matches))
					return out.Bytes(), nil
				}
				for _, m := range matches {
					fmt.Fprintf(&out, "%d\t%s\n", m[0], data[m[0]:m[1]])
				}
				if showTotal {
					fmt.Fprintf(&out, "Total: %d\n", len(matches))
				}
				return out.Bytes(), nil
			})
		},
	})
}

func registerJSON(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "JSON_Beautify", Name: "JSON Beautify", Category: "Text / Data",
		Description: "Indents JSON. Sorting keys materializes and re-encodes the document.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Indent string", Type: "string", Value: "    "},
			{Name: "Sort Object Keys", Type: "boolean", Value: false},
			{Name: "Formatted", Type: "boolean", Value: true},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			indent := engine.ArgString(args, 0, "    ")
			sortKeys := engine.ArgBool(args, 1, false)
			formatted := engine.ArgBool(args, 2, true)
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				if sortKeys {
					var value any
					if err := json.Unmarshal(data, &value); err != nil {
						return nil, fmt.Errorf("invalid JSON: %w", err)
					}
					if formatted {
						return json.MarshalIndent(value, "", indent)
					}
					return json.Marshal(value)
				}
				var out bytes.Buffer
				if formatted {
					if err := json.Indent(&out, data, "", indent); err != nil {
						return nil, fmt.Errorf("invalid JSON: %w", err)
					}
				} else {
					if err := json.Compact(&out, data); err != nil {
						return nil, fmt.Errorf("invalid JSON: %w", err)
					}
				}
				return out.Bytes(), nil
			})
		},
	})
	register(reg, engine.Operation{
		ID: "JSON_Minify", Name: "JSON Minify", Category: "Text / Data",
		Description: "Removes insignificant whitespace from JSON.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				var out bytes.Buffer
				if err := json.Compact(&out, data); err != nil {
					return nil, fmt.Errorf("invalid JSON: %w", err)
				}
				return out.Bytes(), nil
			})
		},
	})
}
