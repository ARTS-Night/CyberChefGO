package ops

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestFinalFFormatting(t *testing.T) {
	cases := []struct{ in, want string }{
		{"if(x){foo();}else{bar();}", "if (x) {\n    foo();\n} else {\n    bar();\n}"},
		{"let x=a/b;let r=/a[b\\/]c/g;", "let x = a / b;\nlet r = /a[b\\/]c/g;"},
		{"const s=`a${`b${x}`}c`;", "const s = `a${`b${x}`}c`;"},
		{"switch(x){case 1:foo();break;default:bar();}", "switch (x) {\n    case 1:\n        foo();\n        break;\n    default:\n        bar();\n}"},
		{"function f(){// hi\nreturn\nx;}", "function f() {\n    // hi\n    return\n    x;\n}"},
	}
	for _, tt := range cases {
		var out bytes.Buffer
		err := finalFFormat(context.Background(), []byte(tt.in), &out, "    ", "Auto", true, true)
		if err != nil || out.String() != tt.want {
			t.Errorf("input %q: got %q, error %v; want %q", tt.in, out.String(), err, tt.want)
		}
	}
}
func TestFinalFOptions(t *testing.T) {
	var out bytes.Buffer
	err := finalFFormat(context.Background(), []byte(`if(x){/*comment*/foo("abc");}`), &out, "\t", "Single", false, false)
	if err != nil || out.String() != "if (x) {\n\tfoo('abc')\n}" {
		t.Fatalf("got %q: %v", out.String(), err)
	}
	out.Reset()
	err = finalFFormat(context.Background(), []byte("if (x {"), &out, " ", "Auto", true, true)
	if err == nil || !strings.Contains(err.Error(), "unclosed") {
		t.Fatalf("expected delimiter error: %v", err)
	}
}
