package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

func registerFinalG(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "JavaScript_Parser", Name: "JavaScript Parser", Category: "Code tidy", Description: "Parses JavaScript into an ESTree-style syntax tree. Some modern syntax and early-error checks are unsupported; tolerant recovery is best-effort.", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Ingredients: []engine.Ingredient{{Name: "Location", Type: "boolean", Value: false}, {Name: "Range", Type: "boolean", Value: false}, {Name: "Tolerant", Type: "boolean", Value: false}, {Name: "Source type", Type: "option", Value: "Script", Options: []string{"Script", "Module"}}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		b, e := materialize(ctx, in, env, engine.Unlimited)
		if e != nil {
			return nil, e
		}
		p := finalGParser{src: b, ctx: ctx, loc: engine.ArgBool(args, 0, false), ranges: engine.ArgBool(args, 1, false), tolerant: engine.ArgBool(args, 2, false), source: strings.ToLower(engine.ArgString(args, 3, "Script"))}
		if p.source != "script" && p.source != "module" {
			return nil, fmt.Errorf("invalid source type")
		}
		p.index()
		p.next()
		n := p.program()
		if p.err != nil {
			return nil, p.err
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "    ")
		e = enc.Encode(n)
		out := bytes.TrimSuffix(buf.Bytes(), []byte{'\n'})
		if e != nil {
			return nil, e
		}
		return engine.FromBytes(out), nil
	}})
}

type finalGField struct {
	k string
	v any
}
type finalGNode struct {
	fields     []finalGField
	start, end int
}

func (n *finalGNode) MarshalJSON() ([]byte, error) {
	var b strings.Builder
	b.WriteByte('{')
	for i, f := range n.fields {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(f.k)
		var out bytes.Buffer
		enc := json.NewEncoder(&out)
		enc.SetEscapeHTML(false)
		e := enc.Encode(f.v)
		v := bytes.TrimSuffix(out.Bytes(), []byte{'\n'})
		if e != nil {
			return nil, e
		}
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return []byte(b.String()), nil
}

type finalGTok struct {
	text, kind            string
	start, end, line, col int
	newline               bool
}
type finalGParser struct {
	src                   []byte
	pos, line, col        int
	tok, prev             finalGTok
	err                   error
	ctx                   context.Context
	loc, ranges, tolerant bool
	source                string
	depth                 int
	noIn                  bool
	functionDepth         int
	errors                []any
	lines                 []int
	nonascii              []int
	excess                []int
}

func (p *finalGParser) index() {
	p.lines = []int{0}
	extra := 0
	for i := 0; i < len(p.src); {
		if i%65536 == 0 {
			if err := p.ctx.Err(); err != nil {
				p.err = err
				return
			}
		}
		r, n := utf8.DecodeRune(p.src[i:])
		if n > 1 {
			delta := n - 1
			if r > 0xffff {
				delta--
			}
			extra += delta
			p.nonascii = append(p.nonascii, i+n)
			p.excess = append(p.excess, extra)
		}
		i += n
		if r == '\r' {
			if i < len(p.src) && p.src[i] == '\n' {
				i++
			}
			p.lines = append(p.lines, i)
		} else if r == '\n' {
			p.lines = append(p.lines, i)
		}
	}
}
func (p *finalGParser) position(i int) (int, int) {
	n := sort.Search(len(p.lines), func(j int) bool { return p.lines[j] > i }) - 1
	return n + 1, p.utf16(i) - p.utf16(p.lines[n])
}
func (p *finalGParser) node(t string, s, e int, f ...finalGField) *finalGNode {
	n := &finalGNode{start: s, end: e, fields: append([]finalGField{{"type", t}}, f...)}
	if p.loc {
		sl, sc := p.position(s)
		el, ec := p.position(e)
		type position struct {
			Line   int `json:"line"`
			Column int `json:"column"`
		}
		n.fields = append(n.fields, finalGField{"loc", struct {
			Start position `json:"start"`
			End   position `json:"end"`
		}{position{sl, sc}, position{el, ec}}})
	}
	if p.ranges {
		n.fields = append(n.fields, finalGField{"range", []int{p.utf16(s), p.utf16(e)}})
	}
	return n
}
func (p *finalGParser) utf16(i int) int {
	n := sort.Search(len(p.nonascii), func(j int) bool { return p.nonascii[j] > i })
	if n == 0 {
		return i
	}
	return i - p.excess[n-1]
}
func (p *finalGParser) fail() {
	if p.err != nil {
		return
	}
	t := p.tok
	what := t.text
	if t.kind == "eof" {
		what = "end of input"
	} else if t.kind == "id" {
		what = "identifier"
	} else if t.kind == "number" {
		what = "number"
	} else if t.kind == "string" {
		what = "string"
	}
	p.err = fmt.Errorf("Line %d: Unexpected token %s (column %d)", t.line, what, t.col+1)
}
func (p *finalGParser) next() {
	p.prev = p.tok
	if p.err != nil {
		return
	}
	if e := p.ctx.Err(); e != nil {
		p.err = e
		return
	}
	s := p.src
	nl := false
	for p.pos < len(s) {
		c := s[p.pos]
		if c == ' ' || c == '\t' || c == '\r' || c == '\n' {
			if c == '\r' || c == '\n' {
				nl = true
			}
			p.pos++
			continue
		}
		if c == '/' && p.pos+1 < len(s) && s[p.pos+1] == '/' {
			p.pos += 2
			for p.pos < len(s) && s[p.pos] != '\n' && s[p.pos] != '\r' {
				p.pos++
			}
			continue
		}
		if c == '/' && p.pos+1 < len(s) && s[p.pos+1] == '*' {
			p.pos += 2
			closed := false
			for p.pos+1 < len(s) {
				if s[p.pos] == '\n' || s[p.pos] == '\r' {
					nl = true
				}
				if s[p.pos] == '*' && s[p.pos+1] == '/' {
					p.pos += 2
					closed = true
					break
				}
				p.pos++
			}
			if !closed {
				p.tok = finalGTok{kind: "eof", line: 1}
				p.fail()
				return
			}
			continue
		}
		break
	}
	start := p.pos
	line, col := p.position(start)
	t := finalGTok{start: start, line: line, col: col, newline: nl}
	if start == len(s) {
		t.kind = "eof"
		p.tok = t
		return
	}
	c := s[p.pos]
	r, n := utf8.DecodeRune(s[p.pos:])
	if unicode.IsLetter(r) || c == '_' || c == '$' {
		p.pos += n
		for p.pos < len(s) {
			r, n = utf8.DecodeRune(s[p.pos:])
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != '$' {
				break
			}
			p.pos += n
		}
		t.kind = "id"
	} else if c >= '0' && c <= '9' {
		p.pos++
		for p.pos < len(s) && ((s[p.pos] >= '0' && s[p.pos] <= '9') || strings.ContainsRune("abcdefABCDEFxXoObBeE._", rune(s[p.pos])) || ((s[p.pos] == '+' || s[p.pos] == '-') && (s[p.pos-1] == 'e' || s[p.pos-1] == 'E'))) {
			p.pos++
		}
		t.kind = "number"
	} else if c == '\'' || c == '"' {
		p.pos++
		closed := false
		for p.pos < len(s) {
			x := s[p.pos]
			p.pos++
			if x == '\\' && p.pos < len(s) {
				p.pos++
				continue
			}
			if x == c {
				closed = true
				break
			}
			if x == '\n' || x == '\r' {
				break
			}
		}
		t.kind = "string"
		if !closed {
			p.tok = t
			p.fail()
			return
		}
	} else {
		p.pos++
		t.kind = "punct"
		for _, op := range []string{"===", "!==", ">>>", "**=", "...", "=>", "==", "!=", "<=", ">=", "&&", "||", "??", "?.", "++", "--", "+=", "-=", "*=", "/=", "%=", "**", "<<", ">>", "&=", "|=", "^="} {
			if bytes.HasPrefix(s[start:], []byte(op)) {
				p.pos = start + len(op)
				break
			}
		}
	}
	t.end = p.pos
	t.text = string(s[start:p.pos])
	p.tok = t
}
func (p *finalGParser) eat(s string) bool {
	if p.tok.text == s {
		p.next()
		return true
	}
	return false
}
func (p *finalGParser) need(s string) {
	if !p.eat(s) {
		p.fail()
	}
}
func (p *finalGParser) ident() *finalGNode {
	t := p.tok
	if t.kind != "id" {
		p.fail()
		return p.node("Identifier", t.start, t.end, finalGField{"name", ""})
	}
	p.next()
	return p.node("Identifier", t.start, t.end, finalGField{"name", t.text})
}
func (p *finalGParser) semi() {
	if p.eat(";") || p.tok.kind == "eof" || p.tok.text == "}" || p.tok.newline {
		return
	}
	p.fail()
}
func (p *finalGParser) program() *finalGNode {
	body := []*finalGNode{}
	for p.tok.kind != "eof" && p.err == nil {
		n := p.stmt()
		if p.err != nil && p.tolerant && p.ctx.Err() == nil && !strings.Contains(p.err.Error(), "nesting depth") {
			t := p.tok
			p.errors = append(p.errors, struct {
				Index       int    `json:"index"`
				LineNumber  int    `json:"lineNumber"`
				Column      int    `json:"column"`
				Description string `json:"description"`
			}{p.utf16(t.start), t.line, t.col + 1, p.err.Error()})
			p.err = nil
			for p.tok.kind != "eof" && p.tok.text != ";" && p.tok.text != "}" {
				p.next()
			}
			if p.tok.kind != "eof" {
				p.next()
			}
			continue
		}
		body = append(body, n)
	}
	end := len(p.src)
	if len(body) > 0 {
		end = body[len(body)-1].end
	}
	n := p.node("Program", 0, end, finalGField{"body", body}, finalGField{"sourceType", p.source})
	if p.tolerant {
		if p.errors == nil {
			p.errors = []any{}
		}
		i := len(n.fields)
		for j, f := range n.fields {
			if f.k == "loc" || f.k == "range" {
				i = j
				break
			}
		}
		n.fields = append(n.fields, finalGField{})
		copy(n.fields[i+1:], n.fields[i:])
		n.fields[i] = finalGField{"errors", p.errors}
	}
	return n
}
func (p *finalGParser) enter() bool {
	p.depth++
	if p.depth > 512 {
		p.err = fmt.Errorf("Line %d: maximum nesting depth exceeded", p.tok.line)
		p.depth--
		return false
	}
	return true
}
func (p *finalGParser) stmt() *finalGNode {
	if !p.enter() {
		return p.node("EmptyStatement", p.tok.start, p.tok.end)
	}
	defer func() { p.depth-- }()
	t := p.tok
	s := t.start
	switch t.text {
	case ";":
		p.next()
		return p.node("EmptyStatement", s, p.prev.end)
	case "{":
		p.next()
		body := []*finalGNode{}
		for p.tok.text != "}" && p.tok.kind != "eof" && p.err == nil {
			body = append(body, p.stmt())
		}
		p.need("}")
		return p.node("BlockStatement", s, p.prev.end, finalGField{"body", body})
	case "var", "let", "const":
		p.next()
		ds := []*finalGNode{}
		for {
			id := p.pattern()
			var init *finalGNode
			if p.eat("=") {
				init = p.expr(2)
			}
			if t.text == "const" && init == nil {
				p.fail()
			}
			end := id.end
			if init != nil {
				end = init.end
			}
			ds = append(ds, p.node("VariableDeclarator", id.start, end, finalGField{"id", id}, finalGField{"init", init}))
			if !p.eat(",") {
				break
			}
		}
		end := p.prev.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		return p.node("VariableDeclaration", s, end, finalGField{"declarations", ds}, finalGField{"kind", t.text})
	case "return", "throw":
		p.next()
		if t.text == "return" && p.functionDepth == 0 {
			p.fail()
		}
		var a *finalGNode
		if !p.tok.newline && p.tok.text != ";" && p.tok.text != "}" && p.tok.kind != "eof" {
			a = p.expr(1)
		}
		if t.text == "throw" && a == nil {
			p.fail()
		}
		end := p.prev.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		typ := "ReturnStatement"
		if t.text == "throw" {
			typ = "ThrowStatement"
		}
		return p.node(typ, s, end, finalGField{"argument", a})
	case "if":
		p.next()
		p.need("(")
		test := p.expr(1)
		p.need(")")
		cons := p.stmt()
		var alt *finalGNode
		if p.eat("else") {
			alt = p.stmt()
		}
		end := cons.end
		if alt != nil {
			end = alt.end
		}
		return p.node("IfStatement", s, end, finalGField{"test", test}, finalGField{"consequent", cons}, finalGField{"alternate", alt})
	case "while":
		p.next()
		p.need("(")
		test := p.expr(1)
		p.need(")")
		body := p.stmt()
		return p.node("WhileStatement", s, body.end, finalGField{"test", test}, finalGField{"body", body})
	case "function":
		return p.function(true)
	case "async":
		if p.peek().text == "function" && !p.peek().newline {
			s := p.tok.start
			p.next()
			n := p.function(true)
			p.setAsync(n, s)
			return n
		}
	case "class":
		return p.class(true)
	case "for", "do", "switch", "try", "break", "continue", "debugger", "import", "export":
		return p.extraStmt()
	}
	x := p.expr(1)
	if p.tok.text == ":" && x.fieldType() == "Identifier" {
		p.next()
		body := p.stmt()
		return p.node("LabeledStatement", s, body.end, finalGField{"label", x}, finalGField{"body", body})
	}
	end := x.end
	p.semi()
	if p.prev.text == ";" {
		end = p.prev.end
	}
	return p.node("ExpressionStatement", s, end, finalGField{"expression", x})
}
func (p *finalGParser) function(decl bool) *finalGNode {
	s := p.tok.start
	p.next()
	gen := p.eat("*")
	var id *finalGNode
	if p.tok.kind == "id" {
		id = p.ident()
	} else if decl {
		p.fail()
	}
	p.need("(")
	params := []*finalGNode{}
	for p.tok.text != ")" && p.err == nil {
		params = append(params, p.param())
		if !p.eat(",") {
			break
		}
	}
	p.need(")")
	p.functionDepth++
	if p.tok.text != "{" {
		p.fail()
	}
	body := p.stmt()
	p.functionDepth--
	typ := "FunctionExpression"
	if decl {
		typ = "FunctionDeclaration"
	}
	return p.node(typ, s, body.end, finalGField{"id", id}, finalGField{"params", params}, finalGField{"body", body}, finalGField{"generator", gen}, finalGField{"expression", false}, finalGField{"async", false})
}

var finalGPrec = map[string]int{",": 1, "=": 2, "+=": 2, "-=": 2, "*=": 2, "/=": 2, "??": 4, "||": 4, "&&": 5, "|": 6, "^": 7, "&": 8, "==": 9, "!=": 9, "===": 9, "!==": 9, "<": 10, ">": 10, "<=": 10, ">=": 10, "in": 10, "instanceof": 10, "<<": 11, ">>": 11, ">>>": 11, "+": 12, "-": 12, "*": 13, "/": 13, "%": 13, "**": 14}

func (p *finalGParser) expr(min int) *finalGNode {
	if !p.enter() {
		return p.node("Identifier", p.tok.start, p.tok.end, finalGField{"name", ""})
	}
	defer func() { p.depth-- }()
	start := p.tok.start
	left := p.primary()
	chain := false
	for p.err == nil {
		t := p.tok
		if chain && t.text != "." && t.text != "?." && t.text != "[" && t.text != "(" {
			left = p.node("ChainExpression", left.start, left.end, finalGField{"expression", left})
			chain = false
		}
		if p.noIn && t.text == "in" {
			break
		}
		switch t.text {
		case ".", "?.":
			optional := t.text == "?."
			chain = chain || optional
			p.next()
			if optional && p.eat("(") {
				args := p.arguments(")")
				left = p.node("CallExpression", left.start, p.prev.end, finalGField{"callee", left}, finalGField{"arguments", args}, finalGField{"optional", true})
				continue
			}
			if optional && p.eat("[") {
				prop := p.expr(1)
				p.need("]")
				left = p.node("MemberExpression", left.start, p.prev.end, finalGField{"computed", true}, finalGField{"object", left}, finalGField{"property", prop}, finalGField{"optional", true})
				continue
			}
			prop := p.ident()
			fields := []finalGField{{"computed", false}, {"object", left}, {"property", prop}}
			if chain {
				fields = append(fields, finalGField{"optional", optional})
			}
			left = p.node("MemberExpression", left.start, prop.end, fields...)
			continue
		case "[":
			p.next()
			prop := p.expr(1)
			p.need("]")
			fields := []finalGField{{"computed", true}, {"object", left}, {"property", prop}}
			if chain {
				fields = append(fields, finalGField{"optional", false})
			}
			left = p.node("MemberExpression", left.start, p.prev.end, fields...)
			continue
		case "(":
			p.next()
			args := p.arguments(")")
			fields := []finalGField{{"callee", left}, {"arguments", args}}
			if chain {
				fields = append(fields, finalGField{"optional", false})
			}
			left = p.node("CallExpression", left.start, p.prev.end, fields...)
			continue
		case "++", "--":
			if p.tok.newline {
				return left
			}
			p.next()
			left = p.node("UpdateExpression", left.start, p.prev.end, finalGField{"operator", t.text}, finalGField{"argument", left}, finalGField{"prefix", false})
			continue
		case "=>":
			if min > 2 {
				return left
			}
			p.next()
			params := p.arrowParams(left)
			expression := p.tok.text != "{"
			var body *finalGNode
			if expression {
				body = p.expr(2)
			} else {
				p.functionDepth++
				body = p.stmt()
				p.functionDepth--
			}
			left = p.node("ArrowFunctionExpression", start, body.end, finalGField{"id", nil}, finalGField{"params", params}, finalGField{"body", body}, finalGField{"generator", false}, finalGField{"expression", expression}, finalGField{"async", false})
			continue
		case "`":
			quasi := p.template()
			left = p.node("TaggedTemplateExpression", left.start, quasi.end, finalGField{"tag", left}, finalGField{"quasi", quasi})
			continue
		case "?":
			if min > 3 {
				return left
			}
			p.next()
			a := p.expr(2)
			p.need(":")
			b := p.expr(2)
			left = p.node("ConditionalExpression", left.start, b.end, finalGField{"test", left}, finalGField{"consequent", a}, finalGField{"alternate", b})
			continue
		}
		prec := finalGPrec[t.text]
		if prec < min || prec == 0 {
			break
		}
		p.next()
		next := prec + 1
		if prec == 2 || t.text == "**" {
			next = prec
		}
		right := p.expr(next)
		typ := "BinaryExpression"
		if t.text == "&&" || t.text == "||" || t.text == "??" {
			typ = "LogicalExpression"
		}
		if prec == 2 {
			typ = "AssignmentExpression"
		}
		if t.text == "," {
			items := []*finalGNode{left, right}
			if left.fieldType() == "SequenceExpression" {
				items = append(left.fields[1].v.([]*finalGNode), right)
			}
			left = p.node("SequenceExpression", left.start, right.end, finalGField{"expressions", items})
		} else {
			left = p.node(typ, left.start, right.end, finalGField{"operator", t.text}, finalGField{"left", left}, finalGField{"right", right})
		}
	}
	if chain {
		left = p.node("ChainExpression", left.start, left.end, finalGField{"expression", left})
	}
	return left
}
func (p *finalGParser) primary() *finalGNode {
	t := p.tok
	s := t.start
	switch t.text {
	case "!", "~", "+", "-", "typeof", "void", "delete":
		p.next()
		a := p.expr(14)
		return p.node("UnaryExpression", s, a.end, finalGField{"operator", t.text}, finalGField{"argument", a}, finalGField{"prefix", true})
	case "++", "--":
		p.next()
		a := p.expr(14)
		return p.node("UpdateExpression", s, a.end, finalGField{"operator", t.text}, finalGField{"argument", a}, finalGField{"prefix", true})
	case "function":
		return p.function(false)
	case "async":
		if p.peek().text == "function" && !p.peek().newline {
			p.next()
			n := p.function(false)
			p.setAsync(n, s)
			return n
		}
		if p.peek().kind == "id" && !p.peek().newline {
			p.next()
			param := p.ident()
			p.need("=>")
			var body *finalGNode
			expression := p.tok.text != "{"
			if expression {
				body = p.expr(2)
			} else {
				p.functionDepth++
				body = p.stmt()
				p.functionDepth--
			}
			return p.node("ArrowFunctionExpression", s, body.end, finalGField{"id", nil}, finalGField{"params", []*finalGNode{param}}, finalGField{"body", body}, finalGField{"generator", false}, finalGField{"expression", expression}, finalGField{"async", true})
		}
		if p.peek().text == "(" && p.asyncArrowAhead() {
			p.next()
			p.need("(")
			params := []*finalGNode{}
			for p.tok.text != ")" && p.err == nil {
				params = append(params, p.param())
				if !p.eat(",") {
					break
				}
			}
			p.need(")")
			p.need("=>")
			var body *finalGNode
			expression := p.tok.text != "{"
			if expression {
				body = p.expr(2)
			} else {
				p.functionDepth++
				body = p.stmt()
				p.functionDepth--
			}
			return p.node("ArrowFunctionExpression", s, body.end, finalGField{"id", nil}, finalGField{"params", params}, finalGField{"body", body}, finalGField{"generator", false}, finalGField{"expression", expression}, finalGField{"async", true})
		}
		return p.ident()
	case "class":
		return p.class(false)
	case "new":
		p.next()
		callee := p.expr(15)
		args := []*finalGNode{}
		end := callee.end
		if callee.fieldType() == "CallExpression" {
			args = callee.fields[2].v.([]*finalGNode)
			callee = callee.fields[1].v.(*finalGNode)
		}
		return p.node("NewExpression", s, end, finalGField{"callee", callee}, finalGField{"arguments", args})
	case "{":
		return p.object(false)
	case "/", "/=":
		return p.regex()
	case "`":
		return p.template()
	case "...":
		p.next()
		a := p.expr(2)
		return p.node("SpreadElement", s, a.end, finalGField{"argument", a})
	case "await", "yield":
		p.next()
		delegate := t.text == "yield" && p.eat("*")
		var a *finalGNode
		if !p.tok.newline && p.tok.text != ";" && p.tok.text != "}" && p.tok.kind != "eof" {
			a = p.expr(2)
		}
		end := p.prev.end
		typ := "AwaitExpression"
		fields := []finalGField{{"argument", a}}
		if t.text == "yield" {
			typ = "YieldExpression"
			fields = append(fields, finalGField{"delegate", delegate})
		}
		return p.node(typ, s, end, fields...)
	case "this":
		p.next()
		return p.node("ThisExpression", s, t.end)
	case "super":
		p.next()
		return p.node("Super", s, t.end)
	case "(":
		p.next()
		if p.eat(")") {
			if p.tok.text != "=>" {
				p.fail()
			}
			return p.node("SequenceExpression", s, p.prev.end, finalGField{"expressions", []*finalGNode{}})
		}
		x := p.expr(1)
		p.need(")")
		return x
	case "[":
		p.next()
		items := []*finalGNode{}
		for p.tok.text != "]" && p.err == nil {
			if p.eat(",") {
				items = append(items, nil)
				continue
			}
			items = append(items, p.expr(2))
			if !p.eat(",") {
				break
			}
		}
		p.need("]")
		return p.node("ArrayExpression", s, p.prev.end, finalGField{"elements", items})
	case "true", "false", "null":
		p.next()
		var v any
		if t.text == "true" {
			v = true
		} else if t.text == "false" {
			v = false
		}
		return p.node("Literal", s, t.end, finalGField{"value", v}, finalGField{"raw", t.text})
	}
	if t.kind == "number" {
		p.next()
		v, e := strconv.ParseFloat(t.text, 64)
		if e != nil {
			if i, e2 := strconv.ParseInt(t.text, 0, 64); e2 == nil {
				v = float64(i)
			} else {
				p.err = fmt.Errorf("Line %d: Invalid numeric literal", t.line)
			}
		}
		return p.node("Literal", s, t.end, finalGField{"value", v}, finalGField{"raw", t.text})
	}
	if t.kind == "string" {
		p.next()
		raw := t.text
		val, err := finalGUnescape(raw[1 : len(raw)-1])
		if err != nil {
			p.err = fmt.Errorf("Line %d: Invalid string escape", t.line)
		}
		return p.node("Literal", s, t.end, finalGField{"value", val}, finalGField{"raw", raw})
	}
	if t.kind == "id" {
		if finalGReserved(t.text) {
			p.fail()
			return p.node("Identifier", s, t.end, finalGField{"name", ""})
		}
		return p.ident()
	}
	p.fail()
	return p.node("Identifier", s, t.end, finalGField{"name", ""})
}
