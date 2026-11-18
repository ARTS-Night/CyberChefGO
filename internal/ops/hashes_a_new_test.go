package ops

import (
	"encoding/hex"
	"hash"
	"testing"
)

func TestHashesANewVectors(t *testing.T) {
	cases := []struct {
		name, msg, want string
		new             func() hash.Hash
	}{
		{"MD2", "", "8350e5a3e24c153df2275c9f80692773", func() hash.Hash { return newHashesAMD2(18) }},
		{"MD2", "abc", "da853b0d3f88d99b30283a69e6ded6bb", func() hash.Hash { return newHashesAMD2(18) }},
		{"MD4", "", "31d6cfe0d16ae931b73c59d7e0c089c0", newHashesAMD4},
		{"MD4", "abc", "a448017aaf21d8525fc10ae87aa6729d", newHashesAMD4},
		{"SHA0", "abc", "0164b8a914cd2a5e74c4f7ff082c4d97f1edf880", func() hash.Hash { return newHashesASHA0(80) }},
		{"SM3", "abc", "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0", func() hash.Hash { return newHashesASM3(256, 64) }},
		{"HAS160", "abc", "975e810488cf2a3d49838478124afce4b1c78804", func() hash.Hash { return newHashesAHAS160(80) }},
	}
	for _, tc := range cases {
		t.Run(tc.name+tc.msg, func(t *testing.T) {
			h := tc.new()
			h.Write([]byte(tc.msg))
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
		})
	}
}
func TestHashesABlake3Vector(t *testing.T) {
	got := hex.EncodeToString(hashesABLAKE3Sum(nil, nil, 32))
	want := "af1349b9f5f9a1a6a0404dea36dcc9499bcb25c9adc112b7cc9a93cae41f3262"
	if got != want {
		t.Fatalf("got %s", got)
	}
}

// Test tree boundaries, keyed hashing and extended output against the official BLAKE3 vectors.
func TestHashesABlake3Official(t *testing.T) {
	cases := []struct {
		n         int
		key, want string
		size      int
	}{
		{0, "", "af1349b9f5f9a1a6a0404dea36dcc9499bcb25c9adc112b7cc9a93cae41f3262e00f03e7b69af26b7faaf09fcd333050338ddfe085b8cc869ca98b206c08243a", 64},
		{1025, "", "d00278ae47eb27b34faecf67b4fe263f82d5412916c1ffd97c8cb7fb814b8444", 32},
		{2049, "whats the Elvish word for friend", "9f29700902f7c86e514ddc4df1e3049f258b2472b6dd5267f61bf13983b78dd5", 32},
	}
	for _, tc := range cases {
		p := make([]byte, tc.n)
		for i := range p {
			p[i] = byte(i % 251)
		}
		got := hex.EncodeToString(hashesABLAKE3Sum(p, []byte(tc.key), tc.size))
		if got != tc.want {
			t.Errorf("length %d: got %s want %s", tc.n, got, tc.want)
		}
	}
}
func TestHashesAMD2RFCVectors(t *testing.T) {
	for _, v := range []struct{ msg, want string }{{"a", "32ec01ec4a6dac72c0ab96fb34c0b5d1"}, {"message digest", "ab4f496bfb2a530b219ff33031fe06b0"}, {"abcdefghijklmnopqrstuvwxyz", "4e8ddff3650292ab5a4108c3aa47940b"}, {"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789", "da33def2a42df13975352846c30338cd"}, {"12345678901234567890123456789012345678901234567890123456789012345678901234567890", "d5976f79d83d3a0dc9806c3c66f3efd8"}} {
		h := newHashesAMD2(18)
		h.Write([]byte(v.msg))
		if got := hex.EncodeToString(h.Sum(nil)); got != v.want {
			t.Errorf("%q: got %s want %s", v.msg, got, v.want)
		}
	}
}
