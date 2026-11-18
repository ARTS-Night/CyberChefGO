package ops

import (
	"encoding/binary"
	"math/bits"
)

// hashesAGOSTCipher is the GOST 28147-89 block cipher used by the 1994 hash.
// The factory receives a 32-byte key; words and blocks are little-endian.
type hashesAGOSTCipher struct {
	box  *[128]byte
	key  [8]uint32
	plan [32]uint32
}

func newHashesAGOSTCipher(key []byte, box *[128]byte) *hashesAGOSTCipher {
	c := &hashesAGOSTCipher{box: box}
	for i := 0; i < 8; i++ {
		c.key[i] = binary.LittleEndian.Uint32(key[i*4 : i*4+4])
	}
	copy(c.plan[:8], c.key[:])
	copy(c.plan[8:16], c.key[:])
	copy(c.plan[16:24], c.key[:])
	for i := 0; i < 8; i++ {
		c.plan[24+i] = c.key[7-i]
	}
	return c
}

func (c *hashesAGOSTCipher) BlockSize() int { return 32 }

func (c *hashesAGOSTCipher) Encrypt(dst, src []byte) {
	m0 := binary.LittleEndian.Uint32(src[0:4])
	m1 := binary.LittleEndian.Uint32(src[4:8])
	for i := 0; i < 32; i++ {
		cm := m0 + c.plan[i]
		var om uint32
		for n := 0; n < 8; n++ {
			idx := int(cm>>(4*n)) & 0xf
			om |= uint32(c.box[n*16+idx]) << (4 * n)
		}
		cm = bits.RotateLeft32(om, 11) ^ m1
		m1, m0 = m0, cm
	}
	m0, m1 = m1, m0
	binary.LittleEndian.PutUint32(dst[0:4], m0)
	binary.LittleEndian.PutUint32(dst[4:8], m1)
}

func (c *hashesAGOSTCipher) Decrypt(dst, src []byte) {
	m0 := binary.LittleEndian.Uint32(src[0:4])
	m1 := binary.LittleEndian.Uint32(src[4:8])
	for i := 31; i >= 0; i-- {
		cm := m0 + c.plan[i]
		var om uint32
		for n := 0; n < 8; n++ {
			idx := int(cm>>(4*n)) & 0xf
			om |= uint32(c.box[n*16+idx]) << (4 * n)
		}
		cm = bits.RotateLeft32(om, 11) ^ m1
		m1, m0 = m0, cm
	}
	m0, m1 = m1, m0
	binary.LittleEndian.PutUint32(dst[0:4], m0)
	binary.LittleEndian.PutUint32(dst[4:8], m1)
}
