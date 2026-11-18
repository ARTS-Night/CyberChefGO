package ops_test

import "testing"

func TestTextExtraOperations(t *testing.T) {
	cases := []struct {
		id, input, want string
		args            []any
	}{
		{"Head", "a\nb\nc", "a\nb", []any{"Line feed", 2}},
		{"Tail", "a\nb\nc", "b\nc", []any{"Line feed", 2}},
		{"Unique", "a\nb\na", "2 a\n1 b", []any{"Line feed", true}},
		{"Filter", "abc\ndef", "abc", []any{"Line feed", "a", false}},
		{"To_Upper_case", "Abc é", "ABC É", nil},
		{"To_Lower_case", "AbC É", "abc é", nil},
		{"Swap_case", "AbC!", "aBc!", nil},
		{"Alternating_Caps", "AB 12 CD", "aB 12 cD", nil},
		{"Reverse", "a🙂b", "b🙂a", nil},
		{"Reverse", "one\ntwo", "two\none", []any{"Line"}},
		{"Remove_null_bytes", "a\x00b", "ab", nil},
		{"Remove_whitespace", "a \tb\n.c", "ab.c", nil},
		{"Add_line_numbers", "a\nb", "1 a\n2 b", nil},
		{"Remove_line_numbers", "1 a\n 2: b", "a\n b", nil},
		{"Unescape_string", `a\nb`, "a\nb", nil},
		{"Convert_to_NATO_alphabet", "Ab1.", "Alfa Bravo One Full stop ", nil},
		{"Convert_Leet_Speak", "Sail", "541l", nil},
		{"Convert_Leet_Speak", "541l", "sail", []any{"From Leet Speak"}},
		{"Take_nth_bytes", "abcdefgh", "ae", nil},
		{"Drop_nth_bytes", "abcdefgh", "bcdfgh", nil},
		{"Take_nth_bytes", "abcd\nefgh", "ac\neg", []any{2, 0, true}},
	}
	for _, tc := range cases {
		t.Run(tc.id+tc.input, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
