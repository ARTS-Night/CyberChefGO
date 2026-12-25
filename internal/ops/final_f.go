package ops

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"strings"

	"cyberchefgo/internal/engine"
)

func registerFinalF(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "JavaScript_Beautify", Name: "JavaScript Beautify", Category: "Code tidy", Description: "Formats JavaScript with a token-based formatter. Complex syntax is formatted heuristically; this is not a JavaScript parser.", Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: []engine.Ingredient{
		{Name: "Indent string", Type: "binaryShortString", Value: `\t`},
		{Name: "Quotes", Type: "option", Value: "Auto", Options: []string{"Auto", "Single", "Double"}},
		{Name: "Semicolons before closing braces", Type: "boolean", Value: true},
		{Name: "Include comments", Type: "boolean", Value: true},
	}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		data, err := materialize(ctx, in, env, engine.Unlimited)
		if err != nil {
			return nil, err
		}
		indent, err := parseEscapedChars(engine.ArgString(args, 0, `\t`))
		if err != nil {
			return nil, err
		}
		if indent == "" {
			indent = "\t"
		}
		quotes := engine.ArgString(args, 1, "Auto")
		if quotes != "Auto" && quotes != "Single" && quotes != "Double" {
			return nil, fmt.Errorf("invalid Quotes option %q", quotes)
		}
		semi := engine.ArgBool(args, 2, true)
		comments := engine.ArgBool(args, 3, true)
		return engine.PipeTransform(ctx, engine.FromBytes(data), func(r io.Reader, w io.Writer) error {
			return finalFFormat(ctx, data, w, indent, quotes, semi, comments)
		}), nil
	}})
}

type finalFToken struct {
	text  string
	kind  byte
	lines int
}
type finalFScanner struct {
	s    []byte
	i    int
	prev finalFToken
}

func finalFWord(c byte) bool {
	return c == '_' || c == '$' || c > 127 || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}
func finalFRegex(p finalFToken) bool {
	if p.text == "" {
		return true
	}
	if p.kind == 'w' {
		switch p.text {
		case "return", "throw", "case", "delete", "void", "typeof", "instanceof", "in", "of", "yield", "await", "else", "do":
			return true
		}
		return false
	}
	if p.kind == 's' || p.kind == 'r' {
		return false
	}
	switch p.text {
	case ")", "]", "}", "++", "--":
		return false
	}
	return true
}

// finalFQuoted consumes strings and nested template interpolations as a single token.
func finalFQuoted(s []byte, i int, quote byte) (int, error) {
	i++
	for i < len(s) {
		c := s[i]
		if c == '\\' {
			i += 2
			continue
		}
		if c == quote {
			return i + 1, nil
		}
		if quote == '`' && c == '$' && i+1 < len(s) && s[i+1] == '{' {
			var err error
			i, err = finalFInterpolation(s, i+2)
			if err != nil {
				return i, err
			}
			continue
		}
		if quote != '`' && (c == '\n' || c == '\r') {
			return i, fmt.Errorf("unterminated JavaScript string")
		}
		i++
	}
	return i, fmt.Errorf("unterminated JavaScript literal")
}
func finalFInterpolation(s []byte, i int) (int, error) {
	depth := 1
	for i < len(s) {
		c := s[i]
		if c == '\'' || c == '"' || c == '`' {
			var e error
			i, e = finalFQuoted(s, i, c)
			if e != nil {
				return i, e
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			i += 2
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			if i+1 >= len(s) {
				return i, fmt.Errorf("unterminated comment")
			}
			i += 2
			continue
		}
		if c == '{' {
			depth++
		}
		if c == '}' {
			depth--
			if depth == 0 {
				return i + 1, nil
			}
		}
		i++
	}
	return i, fmt.Errorf("unterminated template interpolation")
}
func (z *finalFScanner) next() (finalFToken, error) {
	s := z.s
	lines := 0
	for z.i < len(s) {
		c := s[z.i]
		if c == '\n' {
			lines++
			z.i++
		} else if c == ' ' || c == '\t' || c == '\r' || c == '\f' {
			z.i++
		} else {
			break
		}
	}
	if z.i >= len(s) {
		return finalFToken{lines: lines}, nil
	}
	start := z.i
	c := s[z.i]
	z.i++
	kind := byte('p')
	switch {
	case c == '\'' || c == '"' || c == '`':
		var err error
		z.i, err = finalFQuoted(s, start, c)
		if err != nil {
			return finalFToken{}, err
		}
		kind = 's'
	case c == '/' && z.i < len(s) && s[z.i] == '/':
		z.i++
		for z.i < len(s) && s[z.i] != '\n' {
			z.i++
		}
		kind = 'c'
	case c == '/' && z.i < len(s) && s[z.i] == '*':
		z.i++
		for z.i+1 < len(s) && !(s[z.i] == '*' && s[z.i+1] == '/') {
			z.i++
		}
		if z.i+1 >= len(s) {
			return finalFToken{}, fmt.Errorf("unterminated JavaScript comment")
		}
		z.i += 2
		kind = 'c'
	case c == '/' && finalFRegex(z.prev):
		inClass := false
		closed := false
		for z.i < len(s) {
			x := s[z.i]
			z.i++
			if x == '\\' {
				z.i++
				continue
			}
			if x == '\n' || x == '\r' {
				break
			}
			if x == '[' {
				inClass = true
			}
			if x == ']' {
				inClass = false
			}
			if x == '/' && !inClass {
				closed = true
				break
			}
		}
		if !closed {
			return finalFToken{}, fmt.Errorf("unterminated JavaScript regex")
		}
		for z.i < len(s) && finalFWord(s[z.i]) {
			z.i++
		}
		kind = 'r'
	case finalFWord(c):
		for z.i < len(s) && finalFWord(s[z.i]) {
			z.i++
		}
		kind = 'w'
	default:
		for _, op := range []string{"===", "!==", ">>>", "**=", "&&=", "||=", "??=", "=>", "==", "!=", "<=", ">=", "++", "--", "&&", "||", "??", "?.", "+=", "-=", "*=", "/=", "%=", "**", "<<", ">>", "...", "&=", "|=", "^="} {
			if bytes.HasPrefix(s[start:], []byte(op)) {
				z.i = start + len(op)
				break
			}
		}
	}
	t := finalFToken{text: string(s[start:z.i]), kind: kind, lines: lines}
	if kind != 'c' {
		z.prev = t
	}
	return t, nil
}

type finalFFrame struct {
	kind        byte
	switchBlock bool
	caseBody    bool
	control     bool
}

func finalFFormat(ctx context.Context, data []byte, out io.Writer, indent, quotes string, semis, comments bool) error {
	z := finalFScanner{s: data}
	w := bufio.NewWriter(out)
	depth := 0
	lineStart := true
	pendingSpace := false
	pendingLines := 0
	wrote := false
	var prev finalFToken
	var frames []finalFFrame
	casePending := false
	switchPending := false
	controlClose := false
	newline := func(n int) {
		if n > pendingLines {
			pendingLines = n
		}
		pendingSpace = false
	}
	emit := func(s string) {
		if pendingLines > 0 && wrote {
			for i := 0; i < pendingLines; i++ {
				w.WriteByte('\n')
			}
			lineStart = true
		}
		pendingLines = 0
		if lineStart {
			for i := 0; i < depth; i++ {
				w.WriteString(indent)
			}
			lineStart = false
		} else if pendingSpace {
			w.WriteByte(' ')
		}
		pendingSpace = false
		w.WriteString(s)
		wrote = true
	}
	peek, err := z.next()
	if err != nil {
		return err
	}
	for peek.text != "" {
		if err := ctx.Err(); err != nil {
			return err
		}
		t := peek
		peek, err = z.next()
		if err != nil {
			return err
		}
		if t.kind == 'c' {
			if comments {
				if t.lines > 0 {
					newline(min(t.lines, 3))
				} else if wrote && !lineStart {
					pendingSpace = true
				}
				emit(t.text)
				if strings.HasPrefix(t.text, "//") {
					newline(1)
				} else {
					pendingSpace = true
				}
			} else if t.lines > 0 {
				newline(min(t.lines, 3))
			}
			continue
		}
		if t.lines > 0 && wrote {
			newline(min(t.lines, 3))
		}
		switch t.text {
		case "{":
			if prev.text != "" && prev.text != "(" && prev.text != "[" && prev.text != "." {
				pendingSpace = true
			}
			emit("{")
			isSwitch := switchPending
			switchPending = false
			frames = append(frames, finalFFrame{kind: '{', switchBlock: isSwitch})
			depth++
			if peek.text != "}" {
				newline(1)
			}
		case "}":
			if len(frames) == 0 || frames[len(frames)-1].kind != '{' {
				return fmt.Errorf("unmatched JavaScript closing brace")
			}
			f := frames[len(frames)-1]
			frames = frames[:len(frames)-1]
			if f.caseBody {
				depth--
			}
			depth--
			if prev.text != "{" {
				newline(1)
			}
			emit("}")
			if peek.text == "else" || peek.text == "catch" || peek.text == "finally" {
				pendingSpace = true
			} else if peek.text != ";" && peek.text != "," && peek.text != ")" && peek.text != "]" && peek.text != "(" && peek.text != "." && peek.text != "?." && peek.text != "=" {
				newline(1)
			}
		case "(":
			control := prev.text == "if" || prev.text == "for" || prev.text == "while" || prev.text == "switch" || prev.text == "catch" || prev.text == "with"
			if control {
				pendingSpace = true
			}
			emit("(")
			frames = append(frames, finalFFrame{kind: '(', control: control})
		case ")":
			if len(frames) == 0 || frames[len(frames)-1].kind != '(' {
				return fmt.Errorf("unmatched JavaScript closing parenthesis")
			}
			controlClose = frames[len(frames)-1].control
			frames = frames[:len(frames)-1]
			pendingSpace = false
			emit(")")
		case "[":
			if prev.kind == 'w' && (prev.text == "return" || prev.text == "const" || prev.text == "let" || prev.text == "var") {
				pendingSpace = true
			}
			emit("[")
			frames = append(frames, finalFFrame{kind: '['})
		case "]":
			if len(frames) == 0 || frames[len(frames)-1].kind != '[' {
				return fmt.Errorf("unmatched JavaScript closing bracket")
			}
			frames = frames[:len(frames)-1]
			pendingSpace = false
			emit("]")
		case ";":
			if semis || peek.text != "}" {
				pendingSpace = false
				emit(";")
			}
			if len(frames) > 0 && frames[len(frames)-1].kind == '(' {
				pendingSpace = true
			} else {
				newline(1)
			}
		case ",":
			pendingSpace = false
			emit(",")
			pendingSpace = true
		case ".", "?.":
			pendingSpace = false
			emit(t.text)
		case ":":
			pendingSpace = false
			emit(":")
			if casePending {
				casePending = false
				if len(frames) > 0 && frames[len(frames)-1].switchBlock {
					frames[len(frames)-1].caseBody = true
					depth++
				}
				newline(1)
			} else {
				pendingSpace = true
			}
		default:
			if t.text == "case" || t.text == "default" {
				if len(frames) > 0 && frames[len(frames)-1].switchBlock {
					if frames[len(frames)-1].caseBody {
						depth--
						frames[len(frames)-1].caseBody = false
					}
					newline(1)
					casePending = true
				}
			}
			if t.text == "switch" {
				switchPending = true
			}
			op := t.kind == 'p' && t.text != "!" && t.text != "~" && t.text != "++" && t.text != "--" && t.text != "..."
			if op {
				pendingSpace = true
				emit(t.text)
				pendingSpace = true
			} else {
				if (t.kind == 'w' || t.kind == 's' || t.kind == 'r') && (prev.kind == 'w' || prev.kind == 's' || prev.kind == 'r' || prev.text == ")" && controlClose || prev.text == "}") {
					pendingSpace = true
				}
				if t.kind == 's' && len(t.text) >= 2 && t.text[0] != '`' && quotes != "Auto" {
					target := byte('\'')
					if quotes == "Double" {
						target = '"'
					}
					if t.text[0] != target && !strings.ContainsAny(t.text[1:len(t.text)-1], string([]byte{target, '\\'})) {
						t.text = string(target) + t.text[1:len(t.text)-1] + string(target)
					}
				}
				emit(t.text)
			}
		}
		if t.text != ")" {
			controlClose = false
		}
		prev = t
	}
	if len(frames) != 0 {
		return fmt.Errorf("unclosed JavaScript delimiter")
	}
	return w.Flush()
}
