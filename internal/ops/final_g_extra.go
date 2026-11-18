package ops

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf16"
)

func (n *finalGNode) fieldType() string {
	if n == nil {
		return ""
	}
	return n.fields[0].v.(string)
}
func (p *finalGParser) arguments(end string) []*finalGNode {
	a := []*finalGNode{}
	for p.tok.text != end && p.tok.kind != "eof" && p.err == nil {
		a = append(a, p.expr(2))
		if !p.eat(",") {
			break
		}
	}
	p.need(end)
	return a
}
func (p *finalGParser) pattern() *finalGNode {
	switch p.tok.text {
	case "[":
		s := p.tok.start
		p.next()
		a := []*finalGNode{}
		for p.tok.text != "]" && p.err == nil {
			if p.eat(",") {
				a = append(a, nil)
				continue
			}
			a = append(a, p.param())
			if !p.eat(",") {
				break
			}
		}
		p.need("]")
		return p.node("ArrayPattern", s, p.prev.end, finalGField{"elements", a})
	case "{":
		return p.object(true)
	}
	if finalGReserved(p.tok.text) {
		p.fail()
	}
	return p.ident()
}

func finalGReserved(s string) bool {
	switch s {
	case "break", "case", "catch", "class", "const", "continue", "debugger", "default", "delete", "do", "else", "export", "extends", "finally", "for", "function", "if", "import", "in", "instanceof", "new", "return", "super", "switch", "throw", "try", "typeof", "var", "void", "while", "with", "enum":
		return true
	}
	return false
}
func (p *finalGParser) param() *finalGNode {
	if p.tok.text == "..." {
		s := p.tok.start
		p.next()
		a := p.pattern()
		return p.node("RestElement", s, a.end, finalGField{"argument", a})
	}
	a := p.pattern()
	if p.eat("=") {
		b := p.expr(2)
		return p.node("AssignmentPattern", a.start, b.end, finalGField{"left", a}, finalGField{"right", b})
	}
	return a
}
func (p *finalGParser) toPattern(n *finalGNode) *finalGNode {
	if n == nil {
		return nil
	}
	switch n.fieldType() {
	case "Identifier", "MemberExpression", "RestElement", "AssignmentPattern", "ArrayPattern", "ObjectPattern":
		return n
	case "AssignmentExpression":
		if n.fields[1].v != "=" {
			p.fail()
			return n
		}
		n.fields[0].v = "AssignmentPattern"
		n.fields = append(n.fields[:1], n.fields[2:]...)
		n.fields[1].v = p.toPattern(n.fields[1].v.(*finalGNode))
		return n
	case "SpreadElement":
		n.fields[0].v = "RestElement"
		n.fields[1].v = p.toPattern(n.fields[1].v.(*finalGNode))
		return n
	case "ArrayExpression":
		n.fields[0].v = "ArrayPattern"
		for i, x := range n.fields[1].v.([]*finalGNode) {
			if x != nil {
				n.fields[1].v.([]*finalGNode)[i] = p.toPattern(x)
			}
		}
		return n
	case "ObjectExpression":
		n.fields[0].v = "ObjectPattern"
		for _, x := range n.fields[1].v.([]*finalGNode) {
			if x.fieldType() == "SpreadElement" {
				p.toPattern(x)
			} else {
				for i, f := range x.fields {
					if f.k == "value" {
						x.fields[i].v = p.toPattern(f.v.(*finalGNode))
					}
				}
			}
		}
		return n
	}
	p.fail()
	return n
}
func (p *finalGParser) arrowParams(n *finalGNode) []*finalGNode {
	if n.fieldType() == "SequenceExpression" {
		a := n.fields[1].v.([]*finalGNode)
		for i := range a {
			a[i] = p.toPattern(a[i])
		}
		return a
	}
	return []*finalGNode{p.toPattern(n)}
}
func (p *finalGParser) object(pattern bool) *finalGNode {
	s := p.tok.start
	p.need("{")
	props := []*finalGNode{}
	for p.tok.text != "}" && p.tok.kind != "eof" && p.err == nil {
		if p.tok.text == "..." {
			st := p.tok.start
			p.next()
			var a *finalGNode
			if pattern {
				a = p.pattern()
			} else {
				a = p.expr(2)
			}
			typ := "SpreadElement"
			if pattern {
				typ = "RestElement"
			}
			props = append(props, p.node(typ, st, a.end, finalGField{"argument", a}))
		} else {
			st := p.tok.start
			computed := p.eat("[")
			var key *finalGNode
			if computed {
				key = p.expr(1)
				p.need("]")
			} else if p.tok.kind == "id" {
				key = p.ident()
			} else {
				key = p.primary()
			}
			shorthand := false
			method := false
			kind := "init"
			if !pattern && key.fieldType() == "Identifier" && (key.fields[1].v == "get" || key.fields[1].v == "set") && p.tok.text != "(" && p.tok.text != ":" && p.tok.text != "," && p.tok.text != "}" {
				kind = key.fields[1].v.(string)
				key = p.ident()
			}
			var val *finalGNode
			if p.eat(":") {
				if pattern {
					val = p.param()
				} else {
					val = p.expr(2)
				}
			} else if !pattern && p.tok.text == "(" {
				method = kind == "init"
				val = p.methodFunction(false, false)
			} else {
				shorthand = true
				val = key
				if p.eat("=") {
					rhs := p.expr(2)
					val = p.node("AssignmentPattern", key.start, rhs.end, finalGField{"left", key}, finalGField{"right", rhs})
				}
			}
			props = append(props, p.node("Property", st, val.end, finalGField{"key", key}, finalGField{"computed", computed}, finalGField{"value", val}, finalGField{"kind", kind}, finalGField{"method", method}, finalGField{"shorthand", shorthand}))
		}
		if !p.eat(",") {
			break
		}
	}
	p.need("}")
	typ := "ObjectExpression"
	if pattern {
		typ = "ObjectPattern"
	}
	return p.node(typ, s, p.prev.end, finalGField{"properties", props})
}
func (p *finalGParser) methodFunction(gen, async bool) *finalGNode {
	s := p.tok.start
	p.need("(")
	params := []*finalGNode{}
	for p.tok.text != ")" && p.err == nil {
		params = append(params, p.param())
		if !p.eat(",") {
			break
		}
	}
	p.need(")")
	if p.tok.text != "{" {
		p.fail()
	}
	p.functionDepth++
	body := p.stmt()
	p.functionDepth--
	return p.node("FunctionExpression", s, body.end, finalGField{"id", nil}, finalGField{"params", params}, finalGField{"body", body}, finalGField{"generator", gen}, finalGField{"expression", false}, finalGField{"async", async})
}
func (p *finalGParser) regex() *finalGNode {
	t := p.tok
	s := t.start
	i := s + 1
	cls := false
	escaped := false
	closed := false
	for i < len(p.src) {
		c := p.src[i]
		i++
		if c == 10 || c == 13 {
			break
		}
		if escaped {
			escaped = false
			continue
		}
		if c == 92 {
			escaped = true
			continue
		}
		if c == 91 {
			cls = true
		} else if c == 93 {
			cls = false
		} else if c == 47 && !cls {
			closed = true
			break
		}
	}
	if !closed {
		p.fail()
		return p.node("Literal", s, i, finalGField{"value", nil}, finalGField{"raw", string(p.src[s:i])})
	}
	pattern := string(p.src[s+1 : i-1])
	f := i
	for i < len(p.src) && ((p.src[i] >= 'a' && p.src[i] <= 'z') || (p.src[i] >= 'A' && p.src[i] <= 'Z')) {
		i++
	}
	flags := string(p.src[f:i])
	p.pos = i
	p.next()
	return p.node("Literal", s, i, finalGField{"value", struct{}{}}, finalGField{"raw", string(p.src[s:i])}, finalGField{"regex", struct {
		Pattern string `json:"pattern"`
		Flags   string `json:"flags"`
	}{pattern, flags}})
}
func (p *finalGParser) class(decl bool) *finalGNode {
	s := p.tok.start
	p.next()
	var id, super *finalGNode
	if p.tok.kind == "id" && p.tok.text != "extends" {
		id = p.ident()
	} else if decl {
		p.fail()
	}
	if p.eat("extends") {
		super = p.expr(15)
	}
	bs := p.tok.start
	p.need("{")
	methods := []*finalGNode{}
	for p.tok.text != "}" && p.tok.kind != "eof" && p.err == nil {
		if p.eat(";") {
			continue
		}
		st := p.tok.start
		static := false
		kind := "method"
		if p.tok.text == "static" {
			p.next()
			if p.tok.text != "(" {
				static = true
			} else {
				p.pos = p.tok.start
				p.tok = p.prev
			}
		}
		async := false
		if p.tok.text == "async" && p.peek().text != "(" && !p.peek().newline {
			async = true
			p.next()
		}
		gen := p.eat("*")
		computed := p.eat("[")
		var key *finalGNode
		if computed {
			key = p.expr(1)
			p.need("]")
		} else if p.tok.kind == "id" {
			key = p.ident()
		} else {
			key = p.primary()
		}
		if (key.fields[0].v == "Identifier") && (key.fields[1].v == "get" || key.fields[1].v == "set") && p.tok.text != "(" {
			kind = key.fields[1].v.(string)
			if p.eat("[") {
				computed = true
				key = p.expr(1)
				p.need("]")
			} else {
				key = p.ident()
			}
		}
		if key.fieldType() == "Identifier" && key.fields[1].v == "constructor" && !static {
			kind = "constructor"
		}
		fs := p.tok.start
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
		body := p.stmt()
		p.functionDepth--
		fn := p.node("FunctionExpression", fs, body.end, finalGField{"id", nil}, finalGField{"params", params}, finalGField{"body", body}, finalGField{"generator", gen}, finalGField{"expression", false}, finalGField{"async", async})
		methods = append(methods, p.node("MethodDefinition", st, body.end, finalGField{"key", key}, finalGField{"computed", computed}, finalGField{"value", fn}, finalGField{"kind", kind}, finalGField{"static", static}))
	}
	p.need("}")
	body := p.node("ClassBody", bs, p.prev.end, finalGField{"body", methods})
	typ := "ClassExpression"
	if decl {
		typ = "ClassDeclaration"
	}
	return p.node(typ, s, body.end, finalGField{"id", id}, finalGField{"superClass", super}, finalGField{"body", body})
}
func (p *finalGParser) extraStmt() *finalGNode {
	t := p.tok
	s := t.start
	p.next()
	switch t.text {
	case "debugger":
		end := p.prev.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		return p.node("DebuggerStatement", s, end)
	case "break", "continue":
		var label *finalGNode
		if !p.tok.newline && p.tok.kind == "id" {
			label = p.ident()
		}
		end := p.prev.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		typ := "BreakStatement"
		if t.text == "continue" {
			typ = "ContinueStatement"
		}
		return p.node(typ, s, end, finalGField{"label", label})
	case "do":
		body := p.stmt()
		p.need("while")
		p.need("(")
		test := p.expr(1)
		p.need(")")
		end := p.prev.end
		if p.eat(";") {
			end = p.prev.end
		}
		return p.node("DoWhileStatement", s, end, finalGField{"body", body}, finalGField{"test", test})
	case "for":
		return p.forStmt(s)
	case "switch":
		p.need("(")
		disc := p.expr(1)
		p.need(")")
		p.need("{")
		cases := []*finalGNode{}
		for p.tok.text != "}" && p.tok.kind != "eof" && p.err == nil {
			cs := p.tok.start
			var test *finalGNode
			if p.eat("case") {
				test = p.expr(1)
			} else {
				p.need("default")
			}
			p.need(":")
			body := []*finalGNode{}
			for p.tok.text != "case" && p.tok.text != "default" && p.tok.text != "}" && p.tok.kind != "eof" && p.err == nil {
				body = append(body, p.stmt())
			}
			end := p.prev.end
			cases = append(cases, p.node("SwitchCase", cs, end, finalGField{"test", test}, finalGField{"consequent", body}))
		}
		p.need("}")
		return p.node("SwitchStatement", s, p.prev.end, finalGField{"discriminant", disc}, finalGField{"cases", cases})
	case "try":
		block := p.stmt()
		var handler, fin *finalGNode
		if p.tok.text == "catch" {
			hs := p.tok.start
			p.next()
			var param *finalGNode
			if p.eat("(") {
				param = p.pattern()
				p.need(")")
			}
			b := p.stmt()
			handler = p.node("CatchClause", hs, b.end, finalGField{"param", param}, finalGField{"body", b})
		}
		if p.eat("finally") {
			fin = p.stmt()
		}
		if handler == nil && fin == nil {
			p.fail()
		}
		end := block.end
		if handler != nil {
			end = handler.end
		}
		if fin != nil {
			end = fin.end
		}
		return p.node("TryStatement", s, end, finalGField{"block", block}, finalGField{"handler", handler}, finalGField{"finalizer", fin})
	case "import", "export":
		return p.moduleStmt(t)
	}
	p.fail()
	return p.node("EmptyStatement", s, p.prev.end)
}
func (p *finalGParser) forStmt(s int) *finalGNode {
	p.need("(")
	var init *finalGNode
	if p.tok.text != ";" {
		p.noIn = true
		if p.tok.text == "var" || p.tok.text == "let" || p.tok.text == "const" {
			t := p.tok
			p.next()
			ds := []*finalGNode{}
			for {
				id := p.pattern()
				var v *finalGNode
				if p.eat("=") {
					v = p.expr(2)
				}
				end := id.end
				if v != nil {
					end = v.end
				}
				ds = append(ds, p.node("VariableDeclarator", id.start, end, finalGField{"id", id}, finalGField{"init", v}))
				if !p.eat(",") {
					break
				}
			}
			init = p.node("VariableDeclaration", t.start, p.prev.end, finalGField{"declarations", ds}, finalGField{"kind", t.text})
		} else {
			init = p.expr(1)
		}
		p.noIn = false
	}
	if p.tok.text == "in" || p.tok.text == "of" {
		op := p.tok.text
		p.next()
		right := p.expr(1)
		p.need(")")
		body := p.stmt()
		typ := "ForInStatement"
		if op == "of" {
			typ = "ForOfStatement"
		}
		return p.node(typ, s, body.end, finalGField{"left", init}, finalGField{"right", right}, finalGField{"body", body})
	}
	p.need(";")
	var test, update *finalGNode
	if p.tok.text != ";" {
		test = p.expr(1)
	}
	p.need(";")
	if p.tok.text != ")" {
		update = p.expr(1)
	}
	p.need(")")
	body := p.stmt()
	return p.node("ForStatement", s, body.end, finalGField{"init", init}, finalGField{"test", test}, finalGField{"update", update}, finalGField{"body", body})
}
func (p *finalGParser) moduleStmt(t finalGTok) *finalGNode {
	if p.source != "module" {
		p.fail()
	}
	s := t.start
	if t.text == "import" {
		spec := []*finalGNode{}
		if p.tok.kind != "string" {
			if p.tok.kind == "id" {
				id := p.ident()
				spec = append(spec, p.node("ImportDefaultSpecifier", id.start, id.end, finalGField{"local", id}))
				p.eat(",")
			}
			if p.eat("*") {
				st := p.prev.start
				p.need("as")
				id := p.ident()
				spec = append(spec, p.node("ImportNamespaceSpecifier", st, id.end, finalGField{"local", id}))
			} else if p.eat("{") {
				for p.tok.text != "}" && p.err == nil {
					imp := p.ident()
					local := imp
					if p.eat("as") {
						local = p.ident()
					}
					spec = append(spec, p.node("ImportSpecifier", imp.start, local.end, finalGField{"imported", imp}, finalGField{"local", local}))
					if !p.eat(",") {
						break
					}
				}
				p.need("}")
			}
			p.need("from")
		}
		src := p.primary()
		if src.fieldType() != "Literal" {
			p.fail()
		}
		end := src.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		return p.node("ImportDeclaration", s, end, finalGField{"specifiers", spec}, finalGField{"source", src})
	}
	if p.eat("default") {
		var d *finalGNode
		if p.tok.text == "function" {
			d = p.function(false)
			d.fields[0].v = "FunctionDeclaration"
		} else if p.tok.text == "class" {
			d = p.class(false)
			d.fields[0].v = "ClassDeclaration"
		} else {
			d = p.expr(2)
			p.semi()
		}
		return p.node("ExportDefaultDeclaration", s, p.prev.end, finalGField{"declaration", d})
	}
	if p.eat("*") {
		p.need("from")
		src := p.primary()
		end := src.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		return p.node("ExportAllDeclaration", s, end, finalGField{"source", src})
	}
	if p.tok.text == "{" {
		p.next()
		spec := []*finalGNode{}
		for p.tok.text != "}" && p.err == nil {
			local := p.ident()
			exp := local
			if p.eat("as") {
				exp = p.ident()
			}
			spec = append(spec, p.node("ExportSpecifier", local.start, exp.end, finalGField{"local", local}, finalGField{"exported", exp}))
			if !p.eat(",") {
				break
			}
		}
		p.need("}")
		var src *finalGNode
		if p.eat("from") {
			src = p.primary()
		}
		end := p.prev.end
		p.semi()
		if p.prev.text == ";" {
			end = p.prev.end
		}
		return p.node("ExportNamedDeclaration", s, end, finalGField{"declaration", nil}, finalGField{"specifiers", spec}, finalGField{"source", src})
	}
	d := p.stmt()
	return p.node("ExportNamedDeclaration", s, d.end, finalGField{"declaration", d}, finalGField{"specifiers", []*finalGNode{}}, finalGField{"source", nil})
}
func finalGUnescape(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' {
			b.WriteByte(s[i])
			continue
		}
		i++
		if i >= len(s) {
			return "", fmt.Errorf("incomplete escape")
		}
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
		case '\n':
		case '\r':
			if i+1 < len(s) && s[i+1] == '\n' {
				i++
			}
		case 'x', 'u':
			n := 2
			if s[i] == 'u' {
				n = 4
				if i+1 < len(s) && s[i+1] == '{' {
					end := strings.IndexByte(s[i+2:], '}')
					if end < 0 {
						return "", fmt.Errorf("incomplete escape")
					}
					end += i + 2
					v, e := strconv.ParseUint(s[i+2:end], 16, 32)
					if e != nil || v > 0x10ffff {
						return "", fmt.Errorf("invalid escape")
					}
					b.WriteRune(rune(v))
					i = end
					continue
				}
			}
			if i+n >= len(s) {
				return "", fmt.Errorf("incomplete escape")
			}
			v, e := strconv.ParseUint(s[i+1:i+1+n], 16, 32)
			if e != nil {
				return "", e
			}
			i += n
			if v >= 0xd800 && v <= 0xdbff && i+6 < len(s) && s[i+1] == '\\' && s[i+2] == 'u' {
				w, e := strconv.ParseUint(s[i+3:i+7], 16, 16)
				if e == nil && w >= 0xdc00 && w <= 0xdfff {
					b.WriteRune(utf16.DecodeRune(rune(v), rune(w)))
					i += 6
					continue
				}
			}
			b.WriteRune(rune(v))
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String(), nil
}

func (p *finalGParser) peek() finalGTok { q := *p; q.next(); return q.tok }
func (p *finalGParser) setAsync(n *finalGNode, s int) {
	for i := range n.fields {
		if n.fields[i].k == "async" {
			n.fields[i].v = true
		}
	}
	n.start = s
	if p.loc {
		for i := range n.fields {
			if n.fields[i].k == "loc" {
				sl, sc := p.position(s)
				el, ec := p.position(n.end)
				type pos struct {
					Line   int `json:"line"`
					Column int `json:"column"`
				}
				n.fields[i].v = struct {
					Start pos `json:"start"`
					End   pos `json:"end"`
				}{pos{sl, sc}, pos{el, ec}}
			}
		}
	}
	if p.ranges {
		for i := range n.fields {
			if n.fields[i].k == "range" {
				n.fields[i].v = []int{p.utf16(s), p.utf16(n.end)}
			}
		}
	}
}
func (p *finalGParser) template() *finalGNode {
	s := p.tok.start
	start := s
	i := p.tok.end
	quasis := []*finalGNode{}
	expressions := []*finalGNode{}
	for p.err == nil {
		content := i
		escaped := false
		for i < len(p.src) {
			c := p.src[i]
			if escaped {
				escaped = false
				i++
				continue
			}
			if c == 92 {
				escaped = true
				i++
				continue
			}
			if c == 96 || (c == 36 && i+1 < len(p.src) && p.src[i+1] == 123) {
				break
			}
			i++
		}
		if i >= len(p.src) {
			p.fail()
			break
		}
		raw := string(p.src[content:i])
		cooked, err := finalGUnescape(raw)
		if err != nil {
			p.fail()
			break
		}
		tail := p.src[i] == 96
		end := i + 1
		if !tail {
			end = i + 2
		}
		value := struct {
			Raw    string `json:"raw"`
			Cooked string `json:"cooked"`
		}{raw, cooked}
		quasis = append(quasis, p.node("TemplateElement", start, end, finalGField{"value", value}, finalGField{"tail", tail}))
		p.pos = end
		p.next()
		if tail {
			return p.node("TemplateLiteral", s, end, finalGField{"quasis", quasis}, finalGField{"expressions", expressions})
		}
		expressions = append(expressions, p.expr(1))
		if p.tok.text != "}" {
			p.fail()
			break
		}
		start = p.tok.start
		i = p.tok.end
	}
	return p.node("TemplateLiteral", s, p.prev.end, finalGField{"quasis", quasis}, finalGField{"expressions", expressions})
}

func (p *finalGParser) asyncArrowAhead() bool {
	q := *p
	q.next()
	if q.tok.text != "(" {
		return false
	}
	depth := 0
	for q.err == nil && q.tok.kind != "eof" {
		if q.tok.text == "(" {
			depth++
		}
		if q.tok.text == ")" {
			depth--
			if depth == 0 {
				q.next()
				return q.tok.text == "=>" && !q.tok.newline
			}
		}
		q.next()
	}
	return false
}
