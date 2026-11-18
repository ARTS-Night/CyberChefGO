package ops

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestFinalGParser(t *testing.T) {
	p := finalGParser{src: []byte("let x = 1 + 2 * 3;"), ctx: context.Background(), source: "script"}
	p.index()
	p.next()
	n := p.program()
	if p.err != nil {
		t.Fatal(p.err)
	}
	b, e := json.Marshal(n)
	if e != nil {
		t.Fatal(e)
	}
	want := `{"type":"Program","body":[{"type":"VariableDeclaration","declarations":[{"type":"VariableDeclarator","id":{"type":"Identifier","name":"x"},"init":{"type":"BinaryExpression","operator":"+","left":{"type":"Literal","value":1,"raw":"1"},"right":{"type":"BinaryExpression","operator":"*","left":{"type":"Literal","value":2,"raw":"2"},"right":{"type":"Literal","value":3,"raw":"3"}}}}],"kind":"let"}],"sourceType":"script"}`
	if string(b) != want {
		t.Fatalf("got %s", b)
	}
}
func TestFinalGLocationAndError(t *testing.T) {
	p := finalGParser{src: []byte("😀\nlet x = 1;"), ctx: context.Background(), source: "script", loc: true, ranges: true}
	p.index()
	if line, col := p.position(5); line != 2 || col != 0 {
		t.Fatalf("position %d %d", line, col)
	}
	if p.utf16(4) != 2 {
		t.Fatal("UTF-16 offset")
	}
	p = finalGParser{src: []byte("let = ;"), ctx: context.Background(), source: "script"}
	p.index()
	p.next()
	p.program()
	if p.err == nil || !strings.Contains(p.err.Error(), "Line 1:") {
		t.Fatalf("error: %v", p.err)
	}
}
func TestFinalGDepthLimit(t *testing.T) {
	p := finalGParser{src: []byte(strings.Repeat("(", 600) + "x" + strings.Repeat(")", 600)), ctx: context.Background(), source: "script"}
	p.index()
	p.next()
	p.program()
	if p.err == nil {
		t.Fatal("expected depth error")
	}
}

func TestFinalGModernSyntax(t *testing.T) {
	tests := []struct{ src, source, contains string }{
		{`const {a, b: [c = 1], ...rest} = obj;`, "script", `"ObjectPattern"`},
		{`const f = (x, y = 2, ...z) => x + y;`, "script", `"ArrowFunctionExpression"`},
		{`class A extends B { static f(x) { return x; } get x() { return 1; } set x(v) { this.y = v; } }`, "script", `"MethodDefinition"`},
		{"const x = tag`hello ${name}!`;", "script", `"TaggedTemplateExpression"`},
		{`let r = /a[b]\/c/gi; let x = 4 / 2;`, "script", `"regex"`},
		{`async function f(x) { return await x; } function* g() { yield 1; }`, "script", `"YieldExpression"`},
		{`for (let x of xs) { if (x) continue; } for (let k in obj) break;`, "script", `"ForOfStatement"`},
		{`label: while (x) { switch (x) { case 1: break; default: x--; } }`, "script", `"LabeledStatement"`},
		{`try { f(); } catch ({message}) { throw message; } finally { g(); }`, "script", `"CatchClause"`},
		{`import x, {a as b} from 'm'; export {b}; export default x;`, "module", `"ImportDeclaration"`},
		{`const x = foo?.bar ?? 1;`, "script", `"optional":true`},
	}
	for _, tt := range tests {
		t.Run(tt.src, func(t *testing.T) {
			p := finalGParser{src: []byte(tt.src), ctx: context.Background(), source: tt.source}
			p.index()
			p.next()
			n := p.program()
			if p.err != nil {
				t.Fatal(p.err)
			}
			b, e := json.Marshal(n)
			if e != nil || !strings.Contains(string(b), tt.contains) {
				t.Fatalf("%v %s", e, b)
			}
		})
	}
}
func TestFinalGTolerant(t *testing.T) {
	p := finalGParser{src: []byte("let = ; let ok = 1;"), ctx: context.Background(), source: "script", tolerant: true}
	p.index()
	p.next()
	n := p.program()
	if p.err != nil || len(p.errors) != 1 {
		t.Fatalf("%v %v", p.err, p.errors)
	}
	b, _ := json.Marshal(n)
	if !strings.Contains(string(b), `"errors":[{`) {
		t.Fatal(string(b))
	}
}

func TestFinalGSyntaxFailures(t *testing.T) {
	for _, src := range []string{"const x;", "return 1;", "function f() 1;", "let if = 2;", "const f = (x =>;"} {
		t.Run(src, func(t *testing.T) {
			p := finalGParser{src: []byte(src), ctx: context.Background(), source: "script"}
			p.index()
			p.next()
			p.program()
			if p.err == nil {
				t.Fatalf("accepted %q", src)
			}
		})
	}
}
func TestFinalGObjectAndEscapes(t *testing.T) {
	p := finalGParser{src: []byte(`const x = { f(a) { return a; }, text: 'a\n\x42' };`), ctx: context.Background(), source: "script"}
	p.index()
	p.next()
	n := p.program()
	if p.err != nil {
		t.Fatal(p.err)
	}
	b, _ := json.Marshal(n)
	if !strings.Contains(string(b), `"method":true`) || !strings.Contains(string(b), `a\nB`) {
		t.Fatal(string(b))
	}
}
