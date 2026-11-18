package ops

import (
	"encoding/hex"
	"hash"
	"testing"
)

func TestHashesABLAKE2(t *testing.T) {
	keyB := make([]byte, 64)
	keyS := make([]byte, 32)
	for i := range keyB {
		keyB[i] = byte(i)
	}
	for i := range keyS {
		keyS[i] = byte(i)
	}

	tests := []struct {
		name      string
		newHash   func() hash.Hash
		msg       []byte
		want      string
		blockSize int
	}{
		// RFC 7693, Appendix A and B.
		{"BLAKE2b-512(abc)", func() hash.Hash { return newHashesABLAKE2b(64, nil) }, []byte("abc"),
			"ba80a53f981c4d0d6a2797b69f12f6e94c212f14685ac4b74b12bb6fdbffa2d17d87c5392aab792dc252d5de4533cc9518d38aa8dbf1925ab92386edd4009923", 128},
		{"BLAKE2b-256(abc)", func() hash.Hash { return newHashesABLAKE2b(32, nil) }, []byte("abc"),
			"bddd813c634239723171ef3fee98579b94964e3bb1cb3e427262c8c068d52319", 128},
		{"BLAKE2s-256(abc)", func() hash.Hash { return newHashesABLAKE2s(32, nil) }, []byte("abc"),
			"508c5e8c327c14e2e1a72ba34eeb452f37458b209ed63a294d999b4c86675982", 64},
		{"BLAKE2s-128(abc)", func() hash.Hash { return newHashesABLAKE2s(16, nil) }, []byte("abc"),
			"aa4938119b1dc7b87cbad0ffd200d0ae", 64},

		// Keyed: full-length key (0x00..0x3f / 0x00..0x1f) over the empty
		// message, exercising the key block as the final block.
		{"BLAKE2b-512(key 00..3f, empty)", func() hash.Hash { return newHashesABLAKE2b(64, keyB) }, nil,
			"10ebb67700b1868efb4417987acf4690ae9d972fb7a590c2f02871799aaa4786b5e996e8f0f4eb981fc214b005f42d2ff4233499391653df7aefcbc13fc51568", 128},
		{"BLAKE2s-256(key 00..1f, empty)", func() hash.Hash { return newHashesABLAKE2s(32, keyS) }, nil,
			"48a8997da407876b3d79c0d92325ad3b89cbb754d86ab71aee047ad345fd2c49", 64},

		// Additional coverage: empty messages, multi-block inputs, keyed
		// messages and non-standard digest lengths.
		{"BLAKE2b-512(empty)", func() hash.Hash { return newHashesABLAKE2b(64, nil) }, nil,
			"786a02f742015903c6c6fd852552d272912f4740e15847618a86e217f71f5419d25e1031afee585313896444934eb04b903a685b1448b755d56f701afe9be2ce", 128},
		{"BLAKE2s-256(empty)", func() hash.Hash { return newHashesABLAKE2s(32, nil) }, nil,
			"69217a3079908094e11121d042354a7c1f55b6482ca1a51e1b250dfd1ed0eef9", 64},
		{"BLAKE2b-512(200*a)", func() hash.Hash { return newHashesABLAKE2b(64, nil) }, hashesABLAKE2BytesRepeat('a', 200),
			"932355851d75f09c18646a9da87c25e055bc57f113121ad1ec63d45e7a1d62ab9133f8b7d1d7de9e0afa784eb6a8a11d78683013d0a672611f17668d9577d209", 128},
		{"BLAKE2s-256(200*a)", func() hash.Hash { return newHashesABLAKE2s(32, nil) }, hashesABLAKE2BytesRepeat('a', 200),
			"2b033f9f5ba9cf20671da79e492f41545e673b562603945ffed09662fd92321a", 64},
		{"BLAKE2b-512(key 00..3f, abc)", func() hash.Hash { return newHashesABLAKE2b(64, keyB) }, []byte("abc"),
			"06bbc3dedf13a31139498655251b7588ccd3bb5aaa071b2d44d8e0a04095579ed590fbfdcf941f4370ce5ce623624e7a76d33e7a8109dcda9b57d72f8f8efa51", 128},
		{"BLAKE2s-256(key 00..1f, abc)", func() hash.Hash { return newHashesABLAKE2s(32, keyS) }, []byte("abc"),
			"a281f725754969a702f6fe36fc591b7def866e4b70173ece402fc01c064d6b65", 64},
		{"BLAKE2b-64(abc)", func() hash.Hash { return newHashesABLAKE2b(8, nil) }, []byte("abc"),
			"d8bb14d833d59559", 128},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := tc.newHash()
			if h.Size() != len(tc.want)/2 {
				t.Fatalf("Size() = %d, want %d", h.Size(), len(tc.want)/2)
			}
			if h.BlockSize() != tc.blockSize {
				t.Fatalf("BlockSize() = %d, want %d", h.BlockSize(), tc.blockSize)
			}

			if _, err := h.Write(tc.msg); err != nil {
				t.Fatal(err)
			}
			got := hex.EncodeToString(h.Sum(nil))
			if got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}

			// Sum leaves the hash usable and appends to its argument.
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
				t.Fatalf("second Sum() = %s, want %s", got, tc.want)
			}
			prefix := []byte("prefix:")
			withPrefix := h.Sum(prefix)
			if string(withPrefix[:len(prefix)]) != "prefix:" ||
				hex.EncodeToString(withPrefix[len(prefix):]) != tc.want {
				t.Fatalf("Sum(prefix) = %x", withPrefix)
			}

			// Byte-at-a-time writes must match a single Write.
			h.Reset()
			for _, b := range tc.msg {
				if _, err := h.Write([]byte{b}); err != nil {
					t.Fatal(err)
				}
			}
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
				t.Fatalf("byte-wise writes = %s, want %s", got, tc.want)
			}

			// Odd-sized chunks must match too.
			h.Reset()
			for off := 0; off < len(tc.msg); {
				end := off + 37
				if end > len(tc.msg) {
					end = len(tc.msg)
				}
				if _, err := h.Write(tc.msg[off:end]); err != nil {
					t.Fatal(err)
				}
				off = end
			}
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
				t.Fatalf("chunked writes = %s, want %s", got, tc.want)
			}
		})
	}
}

func hashesABLAKE2BytesRepeat(b byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = b
	}
	return out
}
