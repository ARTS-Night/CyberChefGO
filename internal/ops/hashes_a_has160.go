package ops

import (
	"encoding/binary"
	"hash"
	"math/bits"
)

func newHashesAHAS160(rounds int) hash.Hash {
	return &hashesASimple{size: 20, block: 64, sum: func(data []byte) []byte {
		order := [4][20]int{{18, 0, 1, 2, 3, 19, 4, 5, 6, 7, 16, 8, 9, 10, 11, 17, 12, 13, 14, 15}, {18, 3, 6, 9, 12, 19, 15, 2, 5, 8, 16, 11, 14, 1, 4, 17, 7, 10, 13, 0}, {18, 12, 5, 14, 7, 19, 0, 9, 2, 11, 16, 4, 13, 6, 15, 17, 8, 1, 10, 3}, {18, 7, 2, 13, 8, 19, 3, 14, 9, 4, 16, 15, 10, 5, 0, 17, 11, 6, 1, 12}}
		expand := [4][16]int{{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}, {3, 6, 9, 12, 15, 2, 5, 8, 11, 14, 1, 4, 7, 10, 13, 0}, {12, 5, 14, 7, 0, 9, 2, 11, 4, 13, 6, 15, 8, 1, 10, 3}, {7, 2, 13, 8, 3, 14, 9, 4, 15, 10, 5, 0, 11, 6, 1, 12}}
		shifts := [20]int{5, 11, 7, 15, 6, 13, 8, 14, 7, 12, 9, 11, 8, 15, 6, 12, 9, 14, 5, 13}
		rot := [4]int{10, 17, 25, 30}
		k := [4]uint32{0, 0x5a827999, 0x6ed9eba1, 0x8f1bbcdc}
		h := [5]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0}
		p := hashesAPad(data, true)
		for len(p) > 0 {
			var w [20]uint32
			for i := 0; i < 16; i++ {
				w[i] = binary.LittleEndian.Uint32(p[4*i:])
			}
			a, b, c, d, e := h[0], h[1], h[2], h[3], h[4]
			for r := 0; r < 4; r++ {
				for i := 0; i < 4; i++ {
					j := i * 4
					w[16+i] = w[expand[r][j]] ^ w[expand[r][j+1]] ^ w[expand[r][j+2]] ^ w[expand[r][j+3]]
				}
				for i := 0; i < 20 && r*20+i < rounds; i++ {
					f := b ^ c ^ d
					if r == 0 {
						f = (b & c) | (^b & d)
					} else if r == 2 {
						f = (b | ^d) ^ c
					}
					a, b, c, d, e = bits.RotateLeft32(a, shifts[i])+f+e+w[order[r][i]]+k[r], a, bits.RotateLeft32(b, rot[r]), c, d
				}
			}
			h[0] += a
			h[1] += b
			h[2] += c
			h[3] += d
			h[4] += e
			p = p[64:]
		}
		out := make([]byte, 20)
		for i, v := range h {
			binary.LittleEndian.PutUint32(out[i*4:], v)
		}
		return out
	}}
}
