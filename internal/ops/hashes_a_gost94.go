package ops

import "encoding/binary"

// hashesAGOST94 implements the GOST R 34.11-94 compression function used by
// CyberChef. It works with the GOST 28147 cipher and the selected S-box set.
type hashesAGOST94 struct {
	box   *[128]byte
	h     [32]byte
	sum   [32]byte
	chunk [32]byte
	n     int
	total uint64
}

func newHashesAGOST94(box *[128]byte) *hashesAGOST94 {
	return &hashesAGOST94{box: box}
}

func (d *hashesAGOST94) Reset() {
	d.h = [32]byte{}
	d.sum = [32]byte{}
	d.chunk = [32]byte{}
	d.n = 0
	d.total = 0
}

func (d *hashesAGOST94) Size() int      { return 32 }
func (d *hashesAGOST94) BlockSize() int { return 32 }

func (d *hashesAGOST94) addSum(block []byte) {
	carry := 0
	for i := 0; i < 32; i++ {
		s := int(d.sum[i]) + int(block[i]) + carry
		d.sum[i] = byte(s)
		carry = s >> 8
	}
}

func (d *hashesAGOST94) Write(p []byte) (int, error) {
	for _, b := range p {
		d.total++
		d.chunk[d.n] = b
		d.n++
		if d.n == 32 {
			d.addSum(d.chunk[:])
			d.process(d.chunk[:])
			d.n = 0
		}
	}
	return len(p), nil
}

func (d *hashesAGOST94) Sum(in []byte) []byte {
	c := *d
	if c.n != 0 {
		var padded [32]byte
		copy(padded[:], c.chunk[:c.n])
		c.addSum(padded[:])
		c.process(padded[:])
	}
	var length [32]byte
	binary.LittleEndian.PutUint64(length[:8], c.total*8)
	c.process(length[:])
	var sum [32]byte
	copy(sum[:], c.sum[:])
	c.process(sum[:])
	out := [32]byte(c.h)
	return append(in, out[:]...)
}

func gost94P(src [32]byte) [32]byte {
	var out [32]byte
	for k := 0; k < 8; k++ {
		out[4*k] = src[k]
		out[4*k+1] = src[8+k]
		out[4*k+2] = src[16+k]
		out[4*k+3] = src[24+k]
	}
	return out
}

func gost94A(v []byte) [32]byte {
	var a [8]byte
	for j := 0; j < 8; j++ {
		a[j] = v[j] ^ v[j+8]
	}
	copy(v[0:24], v[8:32])
	copy(v[24:32], a[:])
	var out [32]byte
	copy(out[:], v)
	return out
}

func gost94FW(v []byte) {
	w := make([]uint16, 16)
	for i := range w {
		w[i] = binary.LittleEndian.Uint16(v[i*2:])
	}
	last := w[0] ^ w[1] ^ w[2] ^ w[3] ^ w[12] ^ w[15]
	copy(w[0:15], w[1:16])
	w[15] = last
	for i, x := range w {
		binary.LittleEndian.PutUint16(v[i*2:], x)
	}
}

var hashesAGOST94C2 = [32]byte{
	0x00, 0xFF, 0x00, 0xFF, 0x00, 0xFF, 0x00, 0xFF,
	0xFF, 0x00, 0xFF, 0x00, 0xFF, 0x00, 0xFF, 0x00,
	0x00, 0xFF, 0xFF, 0x00, 0xFF, 0x00, 0x00, 0xFF,
	0xFF, 0x00, 0x00, 0x00, 0xFF, 0xFF, 0x00, 0xFF,
}

func (d *hashesAGOST94) process(block []byte) {
	var u, v, w, s [32]byte
	copy(u[:], d.h[:])
	copy(v[:], block)
	for j := 0; j < 32; j++ {
		w[j] = u[j] ^ v[j]
	}
	var sBlock [8]byte
	key := gost94P(w)
	cipher := newHashesAGOSTCipher(key[:], d.box)
	cipher.Encrypt(sBlock[:], d.h[0:8])
	copy(s[0:8], sBlock[:])

	for i := 1; i < 4; i++ {
		tmp := gost94A(u[:])
		copy(u[:], tmp[:])
		if i == 2 {
			for j := 0; j < 32; j++ {
				u[j] ^= hashesAGOST94C2[j]
			}
		}
		gost94A(v[:])
		gost94A(v[:])
		for j := 0; j < 32; j++ {
			w[j] = u[j] ^ v[j]
		}
		key = gost94P(w)
		cipher = newHashesAGOSTCipher(key[:], d.box)
		cipher.Encrypt(sBlock[:], d.h[i*8:i*8+8])
		copy(s[i*8:i*8+8], sBlock[:])
	}

	for i := 0; i < 12; i++ {
		gost94FW(s[:])
	}
	for j := 0; j < 32; j++ {
		s[j] ^= block[j]
	}
	gost94FW(s[:])
	for j := 0; j < 32; j++ {
		s[j] ^= d.h[j]
	}
	for i := 0; i < 61; i++ {
		gost94FW(s[:])
	}
	d.h = s
}
