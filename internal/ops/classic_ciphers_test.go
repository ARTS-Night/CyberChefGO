package ops_test

import "testing"

func TestClassicCipherKnownAnswers(t *testing.T) {
	cases := []struct {
		id, input, want string
		args            []any
	}{
		{"Atbash_Cipher", "Hello, Z!", "Svool, A!", nil},
		{"Affine_Cipher_Encode", "Affine Cipher!", "Ihhwvc Swfrcp!", []any{5, 8}},
		{"Affine_Cipher_Decode", "Ihhwvc Swfrcp!", "Affine Cipher!", []any{5, 8}},
		{"A1Z26_Cipher_Encode", "Ab Z!", "1 2 26", nil},
		{"A1Z26_Cipher_Decode", "1,2,26", "abz", []any{"Comma"}},
		{"Rail_Fence_Cipher_Encode", "WEAREDISCOVEREDFLEEATONCE", "WECRLTEERDSOEEFEAOCAIVDEN", []any{3, 0}},
		{"Rail_Fence_Cipher_Decode", "WECRLTEERDSOEEFEAOCAIVDEN", "WEAREDISCOVEREDFLEEATONCE", []any{3, 0}},
		{"Vigenère_Encode", "Attack at dawn!", "Lxfopv ef rnhr!", []any{"LEMON"}},
		{"Vigenère_Decode", "Lxfopv ef rnhr!", "Attack at dawn!", []any{"LEMON"}},
		{"Bacon_Cipher_Encode", "ABC", "00000 00001 00010", nil},
		{"Bacon_Cipher_Decode", "AAAAA AAAAB AAABA", "ABC", []any{"Complete", "A/B", false}},
		{"Bifid_Cipher_Encode", "FLEE AT ONCE", "HADN AA ZDSP", nil},
		{"Bifid_Cipher_Decode", "HADN AA ZDSP", "FLEE AT ONCE", nil},
		{"Caesar_Box_Cipher", "abcdefghi", "adgbehcfi", []any{3}},
		{"ROT47", "Hello, World!", "w6==@[ (@C=5P", nil},
		{"ROT8000", "A ", "籊 ", nil},
		{"ROT13_Brute_Force", "Uryyb", "Amount = 13: Hello", []any{true, true, false, 100, 0, true, "hello"}},
		{"ROT47_Brute_Force", "w6==@", "Amount = 47: Hello", []any{100, 0, true, "hello"}},
		{"To_Morse_Code", "SOS 2", "... --- ...\n..---", nil},
		{"From_Morse_Code", "... --- ...\n..---", "SOS 2", nil},
		{"Substitute", "ABC xyz", "XYZ xyz", nil},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
