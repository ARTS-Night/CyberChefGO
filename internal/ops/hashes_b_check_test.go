package ops

import (
	"strings"
	"testing"
)

func TestHashesBCheckAscon(t *testing.T) {
	cases := []struct{ in, want string }{
		{"", "0b3be5850f2f6b98caf29f8fdea89b64a1fa70aa249b8f839bd53baa304d92b2"},
		{"a", "d6943d8cddc8c3565cfbcfe27bf05cba039f0808d86ac3ac1289ce2261840e05"},
		{"abc", "45aa03431c3c829b3b066f33e844b0cc4d20a45af92d3dcfdf34f40fc20935cf"},
		{"hello world", "d63452725153dd2207b941e7f53f3a98c1122b1b05a309b112110f62c750f0ae"},
	}
	for _, c := range cases {
		if got := hashesBAsconHash256([]byte(c.in)); got != c.want {
			t.Errorf("ascon hash(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHashesBCheckAsconMAC(t *testing.T) {
	key := []byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
	cases := []struct{ in, want string }{
		{"", "eac9d74bbedf8bf1eba2862b26aa6d39"},
		{"a", "83b0f3935938cf40c895e90e5924639a"},
		{"abc", "e933995ce1813cafc9524644322523e8"},
		{"hello world", "2d27d11aabece44f20be938142d76abc"},
	}
	for _, c := range cases {
		if got := hashesBAsconMAC(key, []byte(c.in)); got != c.want {
			t.Errorf("ascon mac(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestHashesBCheckFuzzy(t *testing.T) {
	cases := []struct {
		in, ssdeep, ctph string
	}{
		{"", "3::", "A::"},
		{"a", "3:E:E", "A:F:F"},
		{"abc", "3:uG:uG", "A:CH:CH"},
		{"hello world", "3:iKFSMPn:rJPn", "A:cLETi8:M38"},
		{"The quick brown fox jumps over the lazy dog", "3:FJKKIUKact:FHIGi", "A:5ELdJ9Ludf:5TJ1n"},
		{strings.Repeat("a", 100), "3:tjx:D", "A:BZ9:N"},
		{strings.Repeat("a", 1000), "6:/:/", "A:BZ5:p"},
	}
	for _, c := range cases {
		if got := hashesBSSDeep([]byte(c.in)); got != c.ssdeep {
			t.Errorf("ssdeep(%q) = %q, want %q", c.in, got, c.ssdeep)
		}
		if got := hashesBCTPH([]byte(c.in)); got != c.ctph {
			t.Errorf("ctph(%q) = %q, want %q", c.in, got, c.ctph)
		}
	}
}
