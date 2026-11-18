package ops

import (
	"encoding/binary"
	"fmt"
	"math/bits"
)

// Twofish: q permutations and matrices from the original Twofish paper, section 4.
var blockciphersTwofishT = [2][4][16]byte{
	{{8, 1, 7, 13, 6, 15, 3, 2, 0, 11, 5, 9, 14, 12, 10, 4}, {14, 12, 11, 8, 1, 2, 3, 5, 15, 4, 10, 6, 7, 0, 9, 13}, {11, 10, 5, 14, 6, 13, 9, 0, 12, 8, 15, 3, 2, 4, 7, 1}, {13, 7, 15, 4, 1, 2, 6, 14, 9, 11, 3, 0, 8, 5, 12, 10}},
	{{2, 8, 11, 13, 15, 7, 6, 14, 3, 1, 9, 4, 0, 10, 12, 5}, {1, 14, 2, 11, 4, 12, 3, 7, 6, 13, 10, 5, 15, 9, 0, 8}, {4, 12, 7, 5, 1, 6, 9, 10, 0, 14, 13, 8, 2, 11, 3, 15}, {11, 9, 5, 1, 12, 3, 13, 14, 6, 4, 7, 15, 2, 0, 8, 10}},
}
var blockciphersTwofishMDS = [4][4]byte{{1, 0xef, 0x5b, 0x5b}, {0x5b, 0xef, 0xef, 1}, {0xef, 0x5b, 1, 0xef}, {0xef, 1, 0xef, 0x5b}}
var blockciphersTwofishRS = [4][8]byte{{1, 0xa4, 0x55, 0x87, 0x5a, 0x58, 0xdb, 0x9e}, {0xa4, 0x56, 0x82, 0xf3, 0x1e, 0xc6, 0x68, 0xe5}, {2, 0xa1, 0xfc, 0xc1, 0x47, 0xae, 0x3d, 0x19}, {0xa4, 0x55, 0x87, 0x5a, 0x58, 0xdb, 0x9e, 3}}

func blockciphersTwofishQ(which int, x byte) byte {
	t := blockciphersTwofishT[which]
	a, b := x>>4, x&15
	mix := func(a, b byte) (byte, byte) { return a ^ b, a ^ ((b >> 1) | (b<<3)&15) ^ ((a << 3) & 15) }
	a, b = mix(a, b)
	a, b = t[0][a], t[1][b]
	a, b = mix(a, b)
	return t[3][b]<<4 | t[2][a]
}
func blockciphersTwofishMul(a, b byte, poly uint16) byte {
	var v uint16 = uint16(a)
	var z uint16
	for b != 0 {
		if b&1 != 0 {
			z ^= v
		}
		v <<= 1
		if v&0x100 != 0 {
			v ^= poly
		}
		b >>= 1
	}
	return byte(z)
}
func blockciphersTwofishH(x uint32, l []uint32) uint32 {
	var y [4]byte
	for i := 0; i < 4; i++ {
		y[i] = byte(x >> uint(8*i))
	}
	if len(l) == 4 {
		for i, q := range [4]int{1, 0, 0, 1} {
			y[i] = blockciphersTwofishQ(q, y[i]) ^ byte(l[3]>>uint(8*i))
		}
	}
	if len(l) >= 3 {
		for i, q := range [4]int{1, 1, 0, 0} {
			y[i] = blockciphersTwofishQ(q, y[i]) ^ byte(l[2]>>uint(8*i))
		}
	}
	q1 := [4]int{0, 1, 0, 1}
	q2 := [4]int{0, 0, 1, 1}
	q3 := [4]int{1, 0, 1, 0}
	for i := 0; i < 4; i++ {
		y[i] = blockciphersTwofishQ(q3[i], blockciphersTwofishQ(q2[i], blockciphersTwofishQ(q1[i], y[i])^byte(l[1]>>uint(8*i)))^byte(l[0]>>uint(8*i)))
	}
	var z uint32
	for i := 0; i < 4; i++ {
		var v byte
		for j := 0; j < 4; j++ {
			v ^= blockciphersTwofishMul(blockciphersTwofishMDS[i][j], y[j], 0x169)
		}
		z |= uint32(v) << uint(8*i)
	}
	return z
}

type blockciphersTwofish struct {
	k     [40]uint32
	s     []uint32
	table [4][256]uint32
}

func blockciphersNewTwofish(key []byte) (*blockciphersTwofish, error) {
	if len(key) != 16 && len(key) != 24 && len(key) != 32 {
		return nil, fmt.Errorf("Twofish key must be 16, 24, or 32 bytes")
	}
	n := len(key) / 8
	even, odd := make([]uint32, n), make([]uint32, n)
	c := &blockciphersTwofish{s: make([]uint32, n)}
	for i := 0; i < n; i++ {
		even[i] = binary.LittleEndian.Uint32(key[8*i:])
		odd[i] = binary.LittleEndian.Uint32(key[8*i+4:])
		for row := 0; row < 4; row++ {
			var v byte
			for j := 0; j < 8; j++ {
				v ^= blockciphersTwofishMul(blockciphersTwofishRS[row][j], key[8*i+j], 0x14d)
			}
			c.s[n-1-i] |= uint32(v) << uint(8*row)
		}
	}
	for i := 0; i < 20; i++ {
		a := blockciphersTwofishH(uint32(2*i)*0x01010101, even)
		b := bits.RotateLeft32(blockciphersTwofishH(uint32(2*i+1)*0x01010101, odd), 8)
		c.k[2*i] = a + b
		c.k[2*i+1] = bits.RotateLeft32(a+2*b, 9)
	}
	// h consists of independent byte substitutions followed by a linear matrix.
	base := blockciphersTwofishH(0, c.s)
	for i := 0; i < 4; i++ {
		for j := 0; j < 256; j++ {
			c.table[i][j] = blockciphersTwofishH(uint32(j)<<uint(8*i), c.s) ^ base
		}
	}
	for j := 0; j < 256; j++ {
		c.table[0][j] ^= base
	}
	return c, nil
}
func (*blockciphersTwofish) BlockSize() int { return 16 }
func (c *blockciphersTwofish) g(x uint32) uint32 {
	return c.table[0][byte(x)] ^ c.table[1][byte(x>>8)] ^ c.table[2][byte(x>>16)] ^ c.table[3][byte(x>>24)]
}
func (c *blockciphersTwofish) Encrypt(dst, src []byte) {
	var x [4]uint32
	for i := 0; i < 4; i++ {
		x[i] = binary.LittleEndian.Uint32(src[4*i:]) ^ c.k[i]
	}
	for r := 0; r < 16; r++ {
		a, b := c.g(x[0]), c.g(bits.RotateLeft32(x[1], 8))
		f0, f1 := a+b+c.k[8+2*r], a+2*b+c.k[9+2*r]
		x = [4]uint32{bits.RotateLeft32(x[2]^f0, -1), bits.RotateLeft32(x[3], 1) ^ f1, x[0], x[1]}
	}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[4*i:], x[(i+2)%4]^c.k[i+4])
	}
}
func (c *blockciphersTwofish) Decrypt(dst, src []byte) {
	var x [4]uint32
	for i := 0; i < 4; i++ {
		x[(i+2)%4] = binary.LittleEndian.Uint32(src[4*i:]) ^ c.k[i+4]
	}
	for r := 15; r >= 0; r-- {
		a, b := c.g(x[2]), c.g(bits.RotateLeft32(x[3], 8))
		f0, f1 := a+b+c.k[8+2*r], a+2*b+c.k[9+2*r]
		x = [4]uint32{x[2], x[3], bits.RotateLeft32(x[0], 1) ^ f0, bits.RotateLeft32(x[1]^f1, -1)}
	}
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint32(dst[4*i:], x[i]^c.k[i])
	}
}
