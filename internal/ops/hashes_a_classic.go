package ops

import (
	"encoding/binary"
	"hash"
	"math/bits"
)

// hashesABlock retains only a partial block and the chaining state.
type hashesABlock struct {
	state, initial [8]uint32
	buf            [64]byte
	used           int
	length         uint64
	size           int
	little         bool
	compress       func(*[8]uint32, []byte)
}

func (h *hashesABlock) Write(p []byte) (int, error) {
	n := len(p)
	h.length += uint64(n)
	if h.used > 0 {
		k := copy(h.buf[h.used:], p)
		h.used += k
		p = p[k:]
		if h.used == 64 {
			h.compress(&h.state, h.buf[:])
			h.used = 0
		} else {
			return n, nil
		}
	}
	for len(p) >= 64 {
		h.compress(&h.state, p[:64])
		p = p[64:]
	}
	h.used = copy(h.buf[:], p)
	return n, nil
}
func (h *hashesABlock) Sum(p []byte) []byte {
	c := *h
	bits := c.length * 8
	var pad [128]byte
	pad[0] = 0x80
	n := 56 - c.used
	if n <= 0 {
		n += 64
	}
	c.Write(pad[:n])
	if c.little {
		binary.LittleEndian.PutUint64(pad[:8], bits)
	} else {
		binary.BigEndian.PutUint64(pad[:8], bits)
	}
	c.Write(pad[:8])
	var out [32]byte
	for i, v := range c.state {
		if c.little {
			binary.LittleEndian.PutUint32(out[4*i:], v)
		} else {
			binary.BigEndian.PutUint32(out[4*i:], v)
		}
	}
	return append(p, out[:c.size]...)
}
func (h *hashesABlock) Reset()         { h.state = h.initial; h.used = 0; h.length = 0 }
func (h *hashesABlock) Size() int      { return h.size }
func (h *hashesABlock) BlockSize() int { return 64 }
func hashesANewBlock(size int, little bool, initial [8]uint32, compress func(*[8]uint32, []byte)) hash.Hash {
	return &hashesABlock{state: initial, initial: initial, size: size, little: little, compress: compress}
}
func newHashesAMD4() hash.Hash {
	return hashesANewBlock(16, true, [8]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476}, func(h *[8]uint32, p []byte) {
		for len(p) > 0 {
			var x [16]uint32
			for i := range x {
				x[i] = binary.LittleEndian.Uint32(p[4*i:])
			}
			a, b, c, d := h[0], h[1], h[2], h[3]
			for i := 0; i < 48; i++ {
				var f, k uint32
				var j, s int
				switch {
				case i < 16:
					f = (b & c) | (^b & d)
					j = i
					s = []int{3, 7, 11, 19}[i%4]
				case i < 32:
					f = (b & c) | (b & d) | (c & d)
					k = 0x5a827999
					j = (i%16%4)*4 + (i%16)/4
					s = []int{3, 5, 9, 13}[i%4]
				default:
					f = b ^ c ^ d
					k = 0x6ed9eba1
					j = []int{0, 8, 4, 12, 2, 10, 6, 14, 1, 9, 5, 13, 3, 11, 7, 15}[i-32]
					s = []int{3, 9, 11, 15}[i%4]
				}
				a = bits.RotateLeft32(a+f+x[j]+k, s)
				a, b, c, d = d, a, b, c
			}
			h[0] += a
			h[1] += b
			h[2] += c
			h[3] += d
			p = p[64:]
		}
	})
}

func newHashesASHA0(rounds int) hash.Hash {
	return hashesANewBlock(20, false, [8]uint32{0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0}, func(h *[8]uint32, p []byte) {
		for len(p) > 0 {
			var words [256]uint32
			w := words[:rounds]
			for i := 0; i < 16; i++ {
				w[i] = binary.BigEndian.Uint32(p[4*i:])
			}
			for i := 16; i < rounds; i++ {
				w[i] = w[i-3] ^ w[i-8] ^ w[i-14] ^ w[i-16]
			}
			a, b, c, d, e := h[0], h[1], h[2], h[3], h[4]
			for i := 0; i < rounds; i++ {
				var f, k uint32
				switch {
				case i < 20:
					f = (b & c) | (^b & d)
					k = 0x5a827999
				case i < 40:
					f = b ^ c ^ d
					k = 0x6ed9eba1
				case i < 60:
					f = (b & c) | (b & d) | (c & d)
					k = 0x8f1bbcdc
				default:
					f = b ^ c ^ d
					k = 0xca62c1d6
				}
				a, b, c, d, e = bits.RotateLeft32(a, 5)+f+e+k+w[i], a, bits.RotateLeft32(b, 30), c, d
			}
			h[0] += a
			h[1] += b
			h[2] += c
			h[3] += d
			h[4] += e
			p = p[64:]
		}
	})
}

func newHashesASM3(length, rounds int) hash.Hash {
	if length < 0 {
		length = 0
	}
	if length > 256 {
		length = 256
	}
	n := length / 8
	return hashesANewBlock(n, false, [8]uint32{0x7380166f, 0x4914b2b9, 0x172442d7, 0xda8a0600, 0xa96f30bc, 0x163138aa, 0xe38dee4d, 0xb0fb0e4e}, func(h *[8]uint32, p []byte) {
		for len(p) > 0 {
			var words [260]uint32
			w := words[:rounds+4]
			for i := 0; i < 16; i++ {
				w[i] = binary.BigEndian.Uint32(p[i*4:])
			}
			for i := 16; i < len(w); i++ {
				x := w[i-16] ^ w[i-9] ^ bits.RotateLeft32(w[i-3], 15)
				w[i] = x ^ bits.RotateLeft32(x, 15) ^ bits.RotateLeft32(x, 23) ^ bits.RotateLeft32(w[i-13], 7) ^ w[i-6]
			}
			a, b, c, d, e, f, g, hh := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
			for j := 0; j < rounds; j++ {
				t := uint32(0x7a879d8a)
				ff, gg := (a&b)|(a&c)|(b&c), (e&f)|(^e&g)
				if j < 16 {
					t = 0x79cc4519
					ff = a ^ b ^ c
					gg = e ^ f ^ g
				}
				ss1 := bits.RotateLeft32(bits.RotateLeft32(a, 12)+e+bits.RotateLeft32(t, j), 7)
				ss2 := ss1 ^ bits.RotateLeft32(a, 12)
				tt1 := ff + d + ss2 + (w[j] ^ w[j+4])
				tt2 := gg + hh + ss1 + w[j]
				d = c
				c = bits.RotateLeft32(b, 9)
				b = a
				a = tt1
				hh = g
				g = bits.RotateLeft32(f, 19)
				f = e
				e = tt2 ^ bits.RotateLeft32(tt2, 9) ^ bits.RotateLeft32(tt2, 17)
			}
			h[0] ^= a
			h[1] ^= b
			h[2] ^= c
			h[3] ^= d
			h[4] ^= e
			h[5] ^= f
			h[6] ^= g
			h[7] ^= hh
			p = p[64:]
		}
	})
}
