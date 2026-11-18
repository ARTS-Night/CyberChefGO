package ops

import (
	"encoding/binary"
	"hash"
	"math/bits"
)

// hashesABLAKE2bIV is the BLAKE2b initialization vector (RFC 7693, section 2.6).
var hashesABLAKE2bIV = [8]uint64{
	0x6a09e667f3bcc908, 0xbb67ae8584caa73b,
	0x3c6ef372fe94f82b, 0xa54ff53a5f1d36f1,
	0x510e527fade682d1, 0x9b05688c2b3e6c1f,
	0x1f83d9abfb41bd6b, 0x5be0cd19137e2179,
}

// hashesABLAKE2bSigma is the message word schedule (RFC 7693, section 2.7).
// Rounds 10 and 11 repeat rounds 0 and 1.
var hashesABLAKE2bSigma = [12][16]uint8{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
	{11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4},
	{7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8},
	{9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13},
	{2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9},
	{12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11},
	{13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10},
	{6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5},
	{10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0},
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
}

// hashesABLAKE2sIV is the BLAKE2s initialization vector (RFC 7693, section 2.6).
var hashesABLAKE2sIV = [8]uint32{
	0x6a09e667, 0xbb67ae85,
	0x3c6ef372, 0xa54ff53a,
	0x510e527f, 0x9b05688c,
	0x1f83d9ab, 0x5be0cd19,
}

// hashesABLAKE2sSigma is the message word schedule (RFC 7693, section 2.7).
var hashesABLAKE2sSigma = [10][16]uint8{
	{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15},
	{14, 10, 4, 8, 9, 15, 13, 6, 1, 12, 0, 2, 11, 7, 5, 3},
	{11, 8, 12, 0, 5, 2, 15, 13, 10, 14, 3, 6, 7, 1, 9, 4},
	{7, 9, 3, 1, 13, 12, 11, 14, 2, 6, 5, 10, 4, 0, 15, 8},
	{9, 0, 5, 7, 2, 4, 10, 15, 14, 1, 11, 12, 6, 8, 3, 13},
	{2, 12, 6, 10, 0, 11, 8, 3, 4, 13, 7, 5, 15, 14, 1, 9},
	{12, 5, 1, 15, 14, 13, 4, 10, 0, 7, 6, 3, 9, 2, 8, 11},
	{13, 11, 7, 14, 12, 1, 3, 9, 5, 0, 15, 4, 8, 6, 2, 10},
	{6, 15, 14, 9, 11, 3, 0, 8, 12, 2, 13, 7, 1, 4, 10, 5},
	{10, 2, 8, 4, 7, 6, 1, 5, 15, 11, 9, 14, 3, 12, 13, 0},
}

// hashesABLAKE2b implements hash.Hash using the BLAKE2b compression function.
//
// Like the RFC reference implementation, a full input block stays buffered
// until another byte arrives or the digest is requested. That way the last
// full block is the one that receives the final-block flag.
type hashesABLAKE2b struct {
	h      [8]uint64
	buf    [128]byte
	t      uint64
	n      int
	size   int
	key    [64]byte
	keyLen int
}

// newHashesABLAKE2b returns a BLAKE2b hash with a digest of sizeBytes bytes
// (1..64) and an optional key of up to 64 bytes. An empty key means unkeyed.
func newHashesABLAKE2b(sizeBytes int, key []byte) hash.Hash {
	if sizeBytes < 1 || sizeBytes > 64 {
		panic("hashesA: BLAKE2b digest length must be in [1,64]")
	}
	if len(key) > 64 {
		panic("hashesA: BLAKE2b key length must be in [0,64]")
	}
	d := &hashesABLAKE2b{size: sizeBytes, keyLen: len(key)}
	copy(d.key[:], key)
	d.Reset()
	return d
}

func (d *hashesABLAKE2b) Reset() {
	d.h = hashesABLAKE2bIV
	d.h[0] ^= 0x01010000 ^ (uint64(d.keyLen) << 8) ^ uint64(d.size)
	d.t = 0
	d.n = 0
	d.buf = [128]byte{}
	if d.keyLen > 0 {
		// The zero-padded key block is the first message block. It is
		// compressed when more input arrives, or as the final block.
		copy(d.buf[:], d.key[:d.keyLen])
		d.n = 128
	}
}

func (d *hashesABLAKE2b) Size() int      { return d.size }
func (d *hashesABLAKE2b) BlockSize() int { return 128 }

func (d *hashesABLAKE2b) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		if d.n == 128 {
			d.t += 128
			d.compress(d.buf[:], false)
			d.n = 0
		}
		take := 128 - d.n
		if take > len(p) {
			take = len(p)
		}
		copy(d.buf[d.n:], p[:take])
		d.n += take
		p = p[take:]
	}
	return n, nil
}

func (d *hashesABLAKE2b) Sum(in []byte) []byte {
	c := *d
	c.t += uint64(c.n)
	for i := c.n; i < 128; i++ {
		c.buf[i] = 0
	}
	c.compress(c.buf[:], true)

	var out [64]byte
	for i, w := range c.h {
		binary.LittleEndian.PutUint64(out[i*8:], w)
	}
	return append(in, out[:c.size]...)
}

// hashesABLAKE2bG is the BLAKE2b mixing function (RFC 7693, section 3.1).
func hashesABLAKE2bG(v *[16]uint64, a, b, c, d int, x, y uint64) {
	v[a] += v[b] + x
	v[d] = bits.RotateLeft64(v[d]^v[a], -32)
	v[c] += v[d]
	v[b] = bits.RotateLeft64(v[b]^v[c], -24)
	v[a] += v[b] + y
	v[d] = bits.RotateLeft64(v[d]^v[a], -16)
	v[c] += v[d]
	v[b] = bits.RotateLeft64(v[b]^v[c], -63)
}

func (d *hashesABLAKE2b) compress(block []byte, final bool) {
	var m [16]uint64
	for i := 0; i < 16; i++ {
		m[i] = binary.LittleEndian.Uint64(block[i*8:])
	}

	var v [16]uint64
	copy(v[:8], d.h[:])
	copy(v[8:], hashesABLAKE2bIV[:])
	v[12] ^= d.t // low 64 bits of the byte counter
	if final {
		v[14] = ^v[14]
	}

	for r := 0; r < 12; r++ {
		s := &hashesABLAKE2bSigma[r]
		hashesABLAKE2bG(&v, 0, 4, 8, 12, m[s[0]], m[s[1]])
		hashesABLAKE2bG(&v, 1, 5, 9, 13, m[s[2]], m[s[3]])
		hashesABLAKE2bG(&v, 2, 6, 10, 14, m[s[4]], m[s[5]])
		hashesABLAKE2bG(&v, 3, 7, 11, 15, m[s[6]], m[s[7]])
		hashesABLAKE2bG(&v, 0, 5, 10, 15, m[s[8]], m[s[9]])
		hashesABLAKE2bG(&v, 1, 6, 11, 12, m[s[10]], m[s[11]])
		hashesABLAKE2bG(&v, 2, 7, 8, 13, m[s[12]], m[s[13]])
		hashesABLAKE2bG(&v, 3, 4, 9, 14, m[s[14]], m[s[15]])
	}

	for i := 0; i < 8; i++ {
		d.h[i] ^= v[i] ^ v[i+8]
	}
}

// hashesABLAKE2s implements hash.Hash using the BLAKE2s compression function.
type hashesABLAKE2s struct {
	h      [8]uint32
	buf    [64]byte
	t      uint64
	n      int
	size   int
	key    [32]byte
	keyLen int
}

// newHashesABLAKE2s returns a BLAKE2s hash with a digest of sizeBytes bytes
// (1..32) and an optional key of up to 32 bytes. An empty key means unkeyed.
func newHashesABLAKE2s(sizeBytes int, key []byte) hash.Hash {
	if sizeBytes < 1 || sizeBytes > 32 {
		panic("hashesA: BLAKE2s digest length must be in [1,32]")
	}
	if len(key) > 32 {
		panic("hashesA: BLAKE2s key length must be in [0,32]")
	}
	d := &hashesABLAKE2s{size: sizeBytes, keyLen: len(key)}
	copy(d.key[:], key)
	d.Reset()
	return d
}

func (d *hashesABLAKE2s) Reset() {
	d.h = hashesABLAKE2sIV
	d.h[0] ^= 0x01010000 ^ (uint32(d.keyLen) << 8) ^ uint32(d.size)
	d.t = 0
	d.n = 0
	d.buf = [64]byte{}
	if d.keyLen > 0 {
		copy(d.buf[:], d.key[:d.keyLen])
		d.n = 64
	}
}

func (d *hashesABLAKE2s) Size() int      { return d.size }
func (d *hashesABLAKE2s) BlockSize() int { return 64 }

func (d *hashesABLAKE2s) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		if d.n == 64 {
			d.t += 64
			d.compress(d.buf[:], false)
			d.n = 0
		}
		take := 64 - d.n
		if take > len(p) {
			take = len(p)
		}
		copy(d.buf[d.n:], p[:take])
		d.n += take
		p = p[take:]
	}
	return n, nil
}

func (d *hashesABLAKE2s) Sum(in []byte) []byte {
	c := *d
	c.t += uint64(c.n)
	for i := c.n; i < 64; i++ {
		c.buf[i] = 0
	}
	c.compress(c.buf[:], true)

	var out [32]byte
	for i, w := range c.h {
		binary.LittleEndian.PutUint32(out[i*4:], w)
	}
	return append(in, out[:c.size]...)
}

// hashesABLAKE2sG is the BLAKE2s mixing function (RFC 7693, section 3.1).
func hashesABLAKE2sG(v *[16]uint32, a, b, c, d int, x, y uint32) {
	v[a] += v[b] + x
	v[d] = bits.RotateLeft32(v[d]^v[a], -16)
	v[c] += v[d]
	v[b] = bits.RotateLeft32(v[b]^v[c], -12)
	v[a] += v[b] + y
	v[d] = bits.RotateLeft32(v[d]^v[a], -8)
	v[c] += v[d]
	v[b] = bits.RotateLeft32(v[b]^v[c], -7)
}

func (d *hashesABLAKE2s) compress(block []byte, final bool) {
	var m [16]uint32
	for i := 0; i < 16; i++ {
		m[i] = binary.LittleEndian.Uint32(block[i*4:])
	}

	var v [16]uint32
	copy(v[:8], d.h[:])
	copy(v[8:], hashesABLAKE2sIV[:])
	v[12] ^= uint32(d.t)       // low 32 bits of the byte counter
	v[13] ^= uint32(d.t >> 32) // high 32 bits
	if final {
		v[14] = ^v[14]
	}

	for r := 0; r < 10; r++ {
		s := &hashesABLAKE2sSigma[r]
		hashesABLAKE2sG(&v, 0, 4, 8, 12, m[s[0]], m[s[1]])
		hashesABLAKE2sG(&v, 1, 5, 9, 13, m[s[2]], m[s[3]])
		hashesABLAKE2sG(&v, 2, 6, 10, 14, m[s[4]], m[s[5]])
		hashesABLAKE2sG(&v, 3, 7, 11, 15, m[s[6]], m[s[7]])
		hashesABLAKE2sG(&v, 0, 5, 10, 15, m[s[8]], m[s[9]])
		hashesABLAKE2sG(&v, 1, 6, 11, 12, m[s[10]], m[s[11]])
		hashesABLAKE2sG(&v, 2, 7, 8, 13, m[s[12]], m[s[13]])
		hashesABLAKE2sG(&v, 3, 4, 9, 14, m[s[14]], m[s[15]])
	}

	for i := 0; i < 8; i++ {
		d.h[i] ^= v[i] ^ v[i+8]
	}
}
