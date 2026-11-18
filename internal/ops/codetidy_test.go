package ops_test

import "testing"

func TestCodeTidyOperations(t *testing.T) {
	tests := []struct {
		id, input, want string
		args            []any
	}{
		{"To_Camel_case", "hello world", "helloWorld", nil},
		{"To_Kebab_case", "XMLHttpRequest foo_bar", "xml-http-request-foo-bar", nil},
		{"To_Snake_case", "helloWorld", "hello_world", nil},
		{"To_Snake_case", `helloWorld = "keep This"`, `hello_world = "keep This"`, []any{true}},
		{"PHP_Serialize", `[5,"abc",true]`, `a:3:{i:0;i:5;i:1;s:3:"abc";i:2;b:1;}`, nil},
		{"PHP_Deserialize", `a:2:{s:1:"a";i:10;i:0;a:1:{s:2:"ab";b:1;}}`, `{"a": 10,"0": {"ab": true}}`, nil},
	}
	for _, tc := range tests {
		t.Run(tc.id, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil || got != tc.want {
				t.Fatalf("got %q, error %v, want %q", got, err, tc.want)
			}
		})
	}
	for _, s := range []string{`s:4:"ab";`, `a:1:{i:0;`, `O:1:"x":0:{}`} {
		if _, _, _, err := bake(t, s, step("PHP_Deserialize")); err == nil {
			t.Errorf("accepted invalid input %q", s)
		}
	}
}
