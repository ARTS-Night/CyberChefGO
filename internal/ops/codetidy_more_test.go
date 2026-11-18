package ops_test

import (
	"strings"
	"testing"
)

func TestCodeTidyAdditional(t *testing.T) {
	cases := []struct {
		id, in, want string
		args         []any
	}{
		{"Jq", `{"a":"hello"}`, `hello`, []any{".a", true}},
		{"CSS_Minify", `a { color: red; }`, `a { color: red; }`, nil},
		{"JavaScript_Minify", `let x = 1;`, `let x=1`, nil},
		{"XML_Minify", `<a> <b/> </a>`, `<a> <b/> </a>`, nil},
		{"Render_Markdown", `# Hello`, `<h1>Hello</h1>`, nil},
		{"CSS_Beautify", `a{color:red;}`, `color:red;`, nil},
		{"SQL_Minify", `select  'a  b'   from  t`, `select 'a  b' from t`, nil},
		{"XML_Beautify", `<a><b/></a>`, `<b/>`, nil},
		{"Generic_Code_Beautify", `a{b;}`, `b;`, nil},
		{"Syntax_highlighter", `var x=1;`, `span`, []any{"javascript"}},
	}
	for _, c := range cases {
		t.Run(c.id, func(t *testing.T) {
			got, _, _, err := bake(t, c.in, step(c.id, c.args...))
			if err != nil || !strings.Contains(got, c.want) {
				t.Fatalf("got %q err %v want %q", got, err, c.want)
			}
		})
	}
	got, _, _, e := bake(t, `{"x":1}`, step("BSON_serialise"), step("BSON_deserialise"))
	if e != nil || !strings.Contains(got, `"x": 1`) {
		t.Fatalf("BSON %q %v", got, e)
	}
}
func TestCodeTidyEdges(t *testing.T) {
	tests := []struct {
		id, input, want string
		args            []any
	}{
		{"CSS_Minify", `/* note */ a { color: red; }`, `/* note */`, []any{true}},
		{"XML_Minify", `<a><!-- note --><b/></a>`, `<!-- note -->`, []any{true}},
		{"XML_Beautify", `<p>one <b>two</b> three</p>`, `<p>one <b>two</b> three</p>`, nil},
		{"Render_Markdown", "```javascript\nlet x = 1;\n```", `<span`, nil},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil || !strings.Contains(got, tc.want) {
				t.Fatalf("got %q err %v expected %q", got, err, tc.want)
			}
		})
	}
}

func TestCodeTidySubsets(t *testing.T) {
	tests := []struct {
		id, input, want string
		args            []any
	}{
		{"Jq", `{"items":[{"n":1},{"n":3}]}`, `3`, []any{`.items[] | select(.n > 1) | .n`, false}},
		{"Jq", `[{"n":1},{"n":2}]`, `[1,2]`, []any{`map(.n)`, false}},
		{"Jq", `{"z":1,"a":2}`, `["a","z"]`, []any{`keys`, false}},
		{"JavaScript_Minify", `const r = /a[\/]b/; const s = "//x";`, `const r=/a[\/]b/;const s="//x";`, nil},
		{"CSS_Minify", `a { content: "/*x*/"; /* comment */ color: red; }`, `"/*x*/"`, nil},
		{"XML_Minify", `<p><b>x</b> <b>y</b></p>`, `<p><b>x</b> <b>y</b></p>`, nil},
		{"Render_Markdown", `**bold** and [site](https://example.com)`, `<strong>bold</strong>`, nil},
	}
	for _, tc := range tests {
		t.Run(tc.id+tc.want, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil || !strings.Contains(got, tc.want) {
				t.Fatalf("got %q error %v, want %q", got, err, tc.want)
			}
		})
	}
}
