package ops

import (
	"bytes"
	"hash"
	"testing"
)

func TestClassicHashesIncremental(t *testing.T) {
	cases := []struct {
		name    string
		newHash func() hash.Hash
	}{
		{"MD2", func() hash.Hash { return newHashesAMD2(18) }},
		{"MD4", newHashesAMD4},
		{"SHA0", func() hash.Hash { return newHashesASHA0(80) }},
		{"SM3", func() hash.Hash { return newHashesASM3(256, 64) }},
		{"HAS160", func() hash.Hash { return newHashesAHAS160(80) }},
	}
	data := bytes.Repeat([]byte("incremental hash boundary test"), 17)
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			whole := tc.newHash()
			whole.Write(data)
			want := whole.Sum(nil)
			h := tc.newHash()
			for _, b := range data {
				h.Write([]byte{b})
			}
			if !bytes.Equal(h.Sum(nil), want) {
				t.Fatal("chunked digest differs")
			}
			if !bytes.Equal(h.Sum(nil), want) {
				t.Fatal("Sum changed state")
			}
			h.Reset()
			h.Write(data)
			if !bytes.Equal(h.Sum(nil), want) {
				t.Fatal("Reset changed digest")
			}
		})
	}
}
