package ops_test

import (
	"cyberchefgo/internal/engine"
	"testing"
)

func TestExtractorsMoreStandardLibraryQueries(t *testing.T) {
	tests := []struct {
		name, input string
		step        engine.Step
		want        string
	}{
		{"xpath position", `<r><a x="v">one</a><a x="v">two</a><a x="z">three</a></r>`, step("XPath_expression", `/r/a[@x='v'][position()=2]/text()`, `|`), `two`},
		{"xpath contains", `<r><a x="hello"/><a x="bye"/></r>`, step("XPath_expression", `//a[contains(@x,'ell')]/@x`, `|`), `hello`},
		{"jpath filter", `{"a":[{"n":1},{"n":2}]}`, step("JPath_expression", `$.a[?(@.n==1)].n`, `|`), `1`},
		{"jpath recursive", `{"a":{"n":1},"n":2}`, step("JPath_expression", `$..n`, `|`), `2|1`},
		{"jpath quoted", `{"a.b":[3]}`, step("JPath_expression", `$['a.b'][0]`, `|`), `3`},
		{"jsonata sum", `{"v":[1,2,3]}`, step("Jsonata_Query", `$sum($.v)`), `6`},
		{"jsonata filter", `{"v":[{"n":1},{"n":2}]}`, step("Jsonata_Query", `$.v[n=2].n`), `2`},
		{"jsonata map", `{"v":[{"n":1},{"n":2}]}`, step("Jsonata_Query", `$map($.v, function($x){$x.n})`), `[1,2]`},
		{"jsonata count", `{"v":[1,2,3]}`, step("Jsonata_Query", `$count($.v)`), `3`},
		{"css combinators", `<div><p id="a" class="x y" data-v="ok">A</p><section><p class="x">B</p></section></div>`, step("CSS_selector", `div > p.x[data-v=ok], #a`, `|`), `<p id="a" class="x y" data-v="ok">A</p>`},
		{"css descendant", `<div><section><p>B</p></section></div>`, step("CSS_selector", `div p`, `|`), `<p>B</p>`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, tc.step)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
