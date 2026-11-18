package ops

import (
	"encoding/binary"
	"hash"
	"math/bits"
	"strings"
)

// hashesARIPEMDZL/ZR are the message-word orders of the two parallel lines.
var hashesARIPEMDZL = [80]uint8{
	0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15,
	7, 4, 13, 1, 10, 6, 15, 3, 12, 0, 9, 5, 2, 14, 11, 8,
	3, 10, 14, 4, 9, 15, 8, 1, 2, 7, 0, 6, 13, 11, 5, 12,
	1, 9, 11, 10, 0, 8, 12, 4, 13, 3, 7, 15, 14, 5, 6, 2,
	4, 0, 5, 9, 7, 12, 2, 10, 14, 1, 3, 8, 11, 6, 15, 13,
}

var hashesARIPEMDZR = [80]uint8{
	5, 14, 7, 0, 9, 2, 11, 4, 13, 6, 15, 8, 1, 10, 3, 12,
	6, 11, 3, 7, 0, 13, 5, 10, 14, 15, 8, 12, 4, 9, 1, 2,
	15, 5, 1, 3, 7, 14, 6, 9, 11, 8, 12, 2, 10, 0, 4, 13,
	8, 6, 4, 1, 3, 11, 15, 0, 5, 12, 2, 13, 9, 7, 10, 14,
	12, 15, 10, 4, 1, 5, 8, 7, 6, 2, 13, 14, 0, 3, 9, 11,
}

// hashesARIPEMDSL/SR are the per-step rotation amounts of the two lines.
var hashesARIPEMDSL = [80]uint8{
	11, 14, 15, 12, 5, 8, 7, 9, 11, 13, 14, 15, 6, 7, 9, 8,
	7, 6, 8, 13, 11, 9, 7, 15, 7, 12, 15, 9, 11, 7, 13, 12,
	11, 13, 6, 7, 14, 9, 13, 15, 14, 8, 13, 6, 5, 12, 7, 5,
	11, 12, 14, 15, 14, 15, 9, 8, 9, 14, 5, 6, 8, 6, 5, 12,
	9, 15, 5, 11, 6, 8, 13, 12, 5, 12, 13, 14, 11, 8, 5, 6,
}

var hashesARIPEMDSR = [80]uint8{
	8, 9, 9, 11, 13, 15, 15, 5, 7, 7, 8, 11, 14, 14, 12, 6,
	9, 13, 15, 7, 12, 8, 9, 11, 7, 7, 12, 7, 6, 15, 13, 11,
	9, 7, 15, 11, 8, 6, 6, 14, 12, 13, 5, 14, 13, 13, 7, 5,
	15, 5, 8, 11, 14, 14, 6, 14, 6, 9, 12, 9, 12, 5, 15, 8,
	8, 5, 12, 9, 12, 5, 14, 6, 8, 13, 6, 5, 15, 13, 11, 11,
}

const (
	hashesARIPEMDMode128 = iota
	hashesARIPEMDMode160
	hashesARIPEMDMode256
	hashesARIPEMDMode320
)

// hashesARIPEMD implements RIPEMD-128/160/256/320 from the RIPEMD family
// specification. The two parallel lines and their constants differ between
// the 64-step (128/256) and 80-step (160/320) variants.
type hashesARIPEMD struct {
	h     [10]uint32
	x     [16]uint32
	chunk [64]byte
	n     int
	total uint64
	words int
	mode  int
}

// newHashesARIPEMD returns a hash.Hash for the requested RIPEMD size in bits.
// Unsupported sizes fall back to RIPEMD-160, matching crypto-api's default.
func newHashesARIPEMD(sizeBits int) hash.Hash {
	d := &hashesARIPEMD{}
	if sizeBits <= 0 {
		sizeBits = 160
	}
	switch sizeBits {
	case 128:
		d.words, d.mode = 4, hashesARIPEMDMode128
	case 160:
		d.words, d.mode = 5, hashesARIPEMDMode160
	case 256:
		d.words, d.mode = 8, hashesARIPEMDMode256
	case 320:
		d.words, d.mode = 10, hashesARIPEMDMode320
	default:
		d.words, d.mode = 5, hashesARIPEMDMode160
	}
	d.Reset()
	return d
}

func (d *hashesARIPEMD) Reset() {
	d.h = [10]uint32{}
	d.x = [16]uint32{}
	d.chunk = [64]byte{}
	d.n = 0
	d.total = 0
	switch d.mode {
	case hashesARIPEMDMode128:
		d.h[0], d.h[1], d.h[2], d.h[3] = 0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476
	case hashesARIPEMDMode160:
		d.h[0], d.h[1], d.h[2], d.h[3], d.h[4] = 0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0
	case hashesARIPEMDMode256:
		d.h[0], d.h[1], d.h[2], d.h[3] = 0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476
		d.h[4], d.h[5], d.h[6], d.h[7] = 0x76543210, 0xfedcba98, 0x89abcdef, 0x01234567
	case hashesARIPEMDMode320:
		d.h[0], d.h[1], d.h[2], d.h[3], d.h[4] = 0x67452301, 0xefcdab89, 0x98badcfe, 0x10325476, 0xc3d2e1f0
		d.h[5], d.h[6], d.h[7], d.h[8], d.h[9] = 0x76543210, 0xfedcba98, 0x89abcdef, 0x01234567, 0x3c2d1e0f
	}
}

func (d *hashesARIPEMD) Size() int      { return d.words * 4 }
func (d *hashesARIPEMD) BlockSize() int { return 64 }

func (d *hashesARIPEMD) Write(p []byte) (int, error) {
	n := len(p)
	d.total += uint64(n)
	for len(p) > 0 {
		k := copy(d.chunk[d.n:], p)
		d.n += k
		p = p[k:]
		if d.n == len(d.chunk) {
			d.process()
			d.n = 0
		}
	}
	return n, nil
}

func (d *hashesARIPEMD) Sum(in []byte) []byte {
	c := *d
	c.final()
	var out [40]byte
	for i := 0; i < c.words; i++ {
		binary.LittleEndian.PutUint32(out[i*4:], c.h[i])
	}
	return append(in, out[:c.words*4]...)
}

func (d *hashesARIPEMD) final() {
	bitLen := d.total * 8
	d.chunk[d.n] = 0x80
	d.n++
	if d.n > 56 {
		for d.n < 64 {
			d.chunk[d.n] = 0
			d.n++
		}
		d.process()
		d.n = 0
	}
	for d.n < 56 {
		d.chunk[d.n] = 0
		d.n++
	}
	binary.LittleEndian.PutUint64(d.chunk[56:], bitLen)
	d.process()
	d.n = 0
}

func (d *hashesARIPEMD) process() {
	for i := 0; i < 16; i++ {
		d.x[i] = binary.LittleEndian.Uint32(d.chunk[i*4:])
	}
	if d.mode == hashesARIPEMDMode160 || d.mode == hashesARIPEMDMode320 {
		d.process5()
	} else {
		d.process4()
	}
}

func hashesARIPEMDRotl(x uint32, n uint8) uint32 {
	return (x << n) | (x >> (32 - n))
}

func hashesARIPEMDF1(x, y, z uint32) uint32 { return x ^ y ^ z }
func hashesARIPEMDF2(x, y, z uint32) uint32 { return (x & y) | (^x & z) }
func hashesARIPEMDF3(x, y, z uint32) uint32 { return (x | ^y) ^ z }
func hashesARIPEMDF4(x, y, z uint32) uint32 { return (x & z) | (y & ^z) }
func hashesARIPEMDF5(x, y, z uint32) uint32 { return x ^ (y | ^z) }

// Left line: the step functions and constants used by all four variants.
func hashesARIPEMDLeftF(i int, b, c, d uint32) uint32 {
	switch {
	case i < 16:
		return hashesARIPEMDF1(b, c, d)
	case i < 32:
		return hashesARIPEMDF2(b, c, d)
	case i < 48:
		return hashesARIPEMDF3(b, c, d)
	case i < 64:
		return hashesARIPEMDF4(b, c, d)
	default:
		return hashesARIPEMDF5(b, c, d)
	}
}

func hashesARIPEMDLeftK(i int) uint32 {
	switch {
	case i < 16:
		return 0
	case i < 32:
		return 0x5a827999
	case i < 48:
		return 0x6ed9eba1
	case i < 64:
		return 0x8f1bbcdc
	default:
		return 0xa953fd4e
	}
}

// Right line of the 64-step variants (RIPEMD-128/256).
func hashesARIPEMDRight64F(i int, b, c, d uint32) uint32 {
	switch {
	case i < 16:
		return hashesARIPEMDF4(b, c, d)
	case i < 32:
		return hashesARIPEMDF3(b, c, d)
	case i < 48:
		return hashesARIPEMDF2(b, c, d)
	default:
		return hashesARIPEMDF1(b, c, d)
	}
}

func hashesARIPEMDRight64K(i int) uint32 {
	switch {
	case i < 16:
		return 0x50a28be6
	case i < 32:
		return 0x5c4dd124
	case i < 48:
		return 0x6d703ef3
	default:
		return 0
	}
}

// Right line of the 80-step variants (RIPEMD-160/320).
func hashesARIPEMDRight80F(i int, b, c, d uint32) uint32 {
	switch {
	case i < 16:
		return hashesARIPEMDF5(b, c, d)
	case i < 32:
		return hashesARIPEMDF4(b, c, d)
	case i < 48:
		return hashesARIPEMDF3(b, c, d)
	case i < 64:
		return hashesARIPEMDF2(b, c, d)
	default:
		return hashesARIPEMDF1(b, c, d)
	}
}

func hashesARIPEMDRight80K(i int) uint32 {
	switch {
	case i < 16:
		return 0x50a28be6
	case i < 32:
		return 0x5c4dd124
	case i < 48:
		return 0x6d703ef3
	case i < 64:
		return 0x7a6d76e9
	default:
		return 0
	}
}

func (d *hashesARIPEMD) process4() {
	al, bl, cl, dl := d.h[0], d.h[1], d.h[2], d.h[3]
	ar, br, cr, dr := al, bl, cl, dl
	if d.mode == hashesARIPEMDMode256 {
		ar, br, cr, dr = d.h[4], d.h[5], d.h[6], d.h[7]
	}
	for i := 0; i < 64; i++ {
		t := al + d.x[hashesARIPEMDZL[i]] + hashesARIPEMDLeftF(i, bl, cl, dl) + hashesARIPEMDLeftK(i)
		t = hashesARIPEMDRotl(t, hashesARIPEMDSL[i])
		al, dl, cl, bl = dl, cl, bl, t

		t = ar + d.x[hashesARIPEMDZR[i]] + hashesARIPEMDRight64F(i, br, cr, dr) + hashesARIPEMDRight64K(i)
		t = hashesARIPEMDRotl(t, hashesARIPEMDSR[i])
		ar, dr, cr, br = dr, cr, br, t

		if d.mode == hashesARIPEMDMode256 {
			switch i {
			case 15:
				al, ar = ar, al
			case 31:
				bl, br = br, bl
			case 47:
				cl, cr = cr, cl
			case 63:
				dl, dr = dr, dl
			}
		}
	}
	if d.mode == hashesARIPEMDMode256 {
		d.h[0] += al
		d.h[1] += bl
		d.h[2] += cl
		d.h[3] += dl
		d.h[4] += ar
		d.h[5] += br
		d.h[6] += cr
		d.h[7] += dr
		return
	}
	t := d.h[1] + cl + dr
	d.h[1] = d.h[2] + dl + ar
	d.h[2] = d.h[3] + al + br
	d.h[3] = d.h[0] + bl + cr
	d.h[0] = t
}

func (d *hashesARIPEMD) process5() {
	al, bl, cl, dl, el := d.h[0], d.h[1], d.h[2], d.h[3], d.h[4]
	ar, br, cr, dr, er := al, bl, cl, dl, el
	if d.mode == hashesARIPEMDMode320 {
		ar, br, cr, dr, er = d.h[5], d.h[6], d.h[7], d.h[8], d.h[9]
	}
	for i := 0; i < 80; i++ {
		t := hashesARIPEMDRotl(al+d.x[hashesARIPEMDZL[i]]+hashesARIPEMDLeftF(i, bl, cl, dl)+hashesARIPEMDLeftK(i), hashesARIPEMDSL[i]) + el
		al, el, dl, cl, bl = el, dl, hashesARIPEMDRotl(cl, 10), bl, t

		t = hashesARIPEMDRotl(ar+d.x[hashesARIPEMDZR[i]]+hashesARIPEMDRight80F(i, br, cr, dr)+hashesARIPEMDRight80K(i), hashesARIPEMDSR[i]) + er
		ar, er, dr, cr, br = er, dr, hashesARIPEMDRotl(cr, 10), br, t

		if d.mode == hashesARIPEMDMode320 {
			switch i {
			case 15:
				bl, br = br, bl
			case 31:
				dl, dr = dr, dl
			case 47:
				al, ar = ar, al
			case 63:
				cl, cr = cr, cl
			case 79:
				el, er = er, el
			}
		}
	}
	if d.mode == hashesARIPEMDMode320 {
		d.h[0] += al
		d.h[1] += bl
		d.h[2] += cl
		d.h[3] += dl
		d.h[4] += el
		d.h[5] += ar
		d.h[6] += br
		d.h[7] += cr
		d.h[8] += dr
		d.h[9] += er
		return
	}
	t := d.h[1] + cl + dr
	d.h[1] = d.h[2] + dl + er
	d.h[2] = d.h[3] + el + ar
	d.h[3] = d.h[4] + al + br
	d.h[4] = d.h[0] + bl + cr
	d.h[0] = t
}

// Whirlpool constants. The S-box of the original Whirlpool (variant 0) is
// fixed, while the tweaked S-box is generated from the E and R boxes.
var hashesAWhirlpoolEBox = [16]uint8{
	0x1, 0xb, 0x9, 0xc, 0xd, 0x6, 0xf, 0x3,
	0xe, 0x8, 0x7, 0x4, 0xa, 0x2, 0x5, 0x0,
}

var hashesAWhirlpoolRBox = [16]uint8{
	0x7, 0xc, 0xb, 0xd, 0xe, 0x4, 0x9, 0xf,
	0x6, 0x3, 0x8, 0xa, 0x2, 0x5, 0x1, 0x0,
}

var hashesAWhirlpoolTheta = [8]uint8{1, 1, 4, 1, 8, 5, 2, 9}
var hashesAWhirlpoolTheta0 = [8]uint8{1, 1, 3, 1, 5, 8, 9, 5}

var hashesAWhirlpoolSBox0 = [256]uint8{
	0x68, 0xd0, 0xeb, 0x2b, 0x48, 0x9d, 0x6a, 0xe4, 0xe3, 0xa3, 0x56, 0x81,
	0x7d, 0xf1, 0x85, 0x9e, 0x2c, 0x8e, 0x78, 0xca, 0x17, 0xa9, 0x61, 0xd5,
	0x5d, 0x0b, 0x8c, 0x3c, 0x77, 0x51, 0x22, 0x42, 0x3f, 0x54, 0x41, 0x80,
	0xcc, 0x86, 0xb3, 0x18, 0x2e, 0x57, 0x06, 0x62, 0xf4, 0x36, 0xd1, 0x6b,
	0x1b, 0x65, 0x75, 0x10, 0xda, 0x49, 0x26, 0xf9, 0xcb, 0x66, 0xe7, 0xba,
	0xae, 0x50, 0x52, 0xab, 0x05, 0xf0, 0x0d, 0x73, 0x3b, 0x04, 0x20, 0xfe,
	0xdd, 0xf5, 0xb4, 0x5f, 0x0a, 0xb5, 0xc0, 0xa0, 0x71, 0xa5, 0x2d, 0x60,
	0x72, 0x93, 0x39, 0x08, 0x83, 0x21, 0x5c, 0x87, 0xb1, 0xe0, 0x00, 0xc3,
	0x12, 0x91, 0x8a, 0x02, 0x1c, 0xe6, 0x45, 0xc2, 0xc4, 0xfd, 0xbf, 0x44,
	0xa1, 0x4c, 0x33, 0xc5, 0x84, 0x23, 0x7c, 0xb0, 0x25, 0x15, 0x35, 0x69,
	0xff, 0x94, 0x4d, 0x70, 0xa2, 0xaf, 0xcd, 0xd6, 0x6c, 0xb7, 0xf8, 0x09,
	0xf3, 0x67, 0xa4, 0xea, 0xec, 0xb6, 0xd4, 0xd2, 0x14, 0x1e, 0xe1, 0x24,
	0x38, 0xc6, 0xdb, 0x4b, 0x7a, 0x3a, 0xde, 0x5e, 0xdf, 0x95, 0xfc, 0xaa,
	0xd7, 0xce, 0x07, 0x0f, 0x3d, 0x58, 0x9a, 0x98, 0x9c, 0xf2, 0xa7, 0x11,
	0x7e, 0x8b, 0x43, 0x03, 0xe2, 0xdc, 0xe5, 0xb2, 0x4e, 0xc7, 0x6d, 0xe9,
	0x27, 0x40, 0xd8, 0x37, 0x92, 0x8f, 0x01, 0x1d, 0x53, 0x3e, 0x59, 0xc1,
	0x4f, 0x32, 0x16, 0xfa, 0x74, 0xfb, 0x63, 0x9f, 0x34, 0x1a, 0x2a, 0x5a,
	0x8d, 0xc9, 0xcf, 0xf6, 0x90, 0x28, 0x88, 0x9b, 0x31, 0x0e, 0xbd, 0x4a,
	0xe8, 0x96, 0xa6, 0x0c, 0xc8, 0x79, 0xbc, 0xbe, 0xef, 0x6e, 0x46, 0x97,
	0x5b, 0xed, 0x19, 0xd9, 0xac, 0x99, 0xa8, 0x29, 0x64, 0x1f, 0xad, 0x55,
	0x13, 0xbb, 0xf7, 0x6f, 0xb9, 0x47, 0x2f, 0xee, 0xb8, 0x7b, 0x89, 0x30,
	0xd3, 0x7f, 0x76, 0x82,
}

type hashesAWhirlpoolTables struct {
	c  [8][256]uint64
	rc [11]uint64
}

func hashesAWhirlpoolGMul2(x uint8) uint8 {
	if x&0x80 != 0 {
		return x<<1 ^ 0x1d
	}
	return x << 1
}

func hashesAWhirlpoolRotr64(x uint64, n uint) uint64 {
	return x>>n | x<<(64-n)
}

func hashesAWhirlpoolGenerateSBox(e, r [16]uint8) [256]uint8 {
	var inv [16]uint8
	for i := 0; i < 16; i++ {
		inv[e[i]] = uint8(i)
	}
	var s [256]uint8
	for i := 0; i < 256; i++ {
		left := e[i>>4]
		right := inv[i&0xf]
		temp := r[left^right]
		s[i] = e[left^temp]<<4 | inv[right^temp]
	}
	return s
}

func hashesAWhirlpoolBuildTables(sbox [256]uint8, theta [8]uint8) hashesAWhirlpoolTables {
	var t hashesAWhirlpoolTables
	for x := 0; x < 256; x++ {
		var v [10]uint8
		v[1] = sbox[x]
		v[2] = hashesAWhirlpoolGMul2(v[1])
		v[3] = v[2] ^ v[1]
		v[4] = hashesAWhirlpoolGMul2(v[2])
		v[5] = v[4] ^ v[1]
		v[8] = hashesAWhirlpoolGMul2(v[4])
		v[9] = v[8] ^ v[1]
		var word uint64
		for j := 0; j < 8; j++ {
			word = word<<8 | uint64(v[theta[j]])
		}
		t.c[0][x] = word
		for shift := 1; shift < 8; shift++ {
			t.c[shift][x] = hashesAWhirlpoolRotr64(word, uint(shift*8))
		}
	}
	for r := 1; r <= 10; r++ {
		for _, b := range sbox[(r-1)*8 : r*8] {
			t.rc[r] = t.rc[r]<<8 | uint64(b)
		}
	}
	return t
}

var hashesAWhirlpoolTweakSBox = hashesAWhirlpoolGenerateSBox(hashesAWhirlpoolEBox, hashesAWhirlpoolRBox)

var hashesAWhirlpoolTablesStandard = hashesAWhirlpoolBuildTables(hashesAWhirlpoolTweakSBox, hashesAWhirlpoolTheta)
var hashesAWhirlpoolTablesT = hashesAWhirlpoolBuildTables(hashesAWhirlpoolTweakSBox, hashesAWhirlpoolTheta0)
var hashesAWhirlpoolTables0 = hashesAWhirlpoolBuildTables(hashesAWhirlpoolSBox0, hashesAWhirlpoolTheta0)

// hashesAWhirlpool implements the 512-bit Whirlpool family with the
// Miyaguchi-Preneel compression function and a configurable round count.
type hashesAWhirlpool struct {
	tbl    *hashesAWhirlpoolTables
	rounds int
	h      [8]uint64
	chunk  [64]byte
	n      int
	length [4]uint64
}

// newHashesAWhirlpool returns a Whirlpool hash.Hash. Recongized variants are
// "Whirlpool", "Whirlpool-T" and "Whirlpool-0"; unknown names use the
// standard variant. Rounds are clamped to 1..10, with 10 as the default.
func newHashesAWhirlpool(variant string, rounds int) hash.Hash {
	var tbl *hashesAWhirlpoolTables
	switch strings.ToLower(variant) {
	case "whirlpool-t", "t":
		tbl = &hashesAWhirlpoolTablesT
	case "whirlpool-0", "0":
		tbl = &hashesAWhirlpoolTables0
	default:
		tbl = &hashesAWhirlpoolTablesStandard
	}
	if rounds <= 0 {
		rounds = 10
	}
	if rounds > 10 {
		rounds = 10
	}
	d := &hashesAWhirlpool{tbl: tbl, rounds: rounds}
	d.Reset()
	return d
}

func (d *hashesAWhirlpool) Reset() {
	d.h = [8]uint64{}
	d.chunk = [64]byte{}
	d.n = 0
	d.length = [4]uint64{}
}

func (d *hashesAWhirlpool) Size() int      { return 64 }
func (d *hashesAWhirlpool) BlockSize() int { return 64 }

func (d *hashesAWhirlpool) Write(p []byte) (int, error) {
	n := len(p)
	// Count bits in a 256-bit big-endian length field.
	var carry uint64
	d.length[3], carry = bits.Add64(d.length[3], uint64(n)<<3, 0)
	d.length[2], carry = bits.Add64(d.length[2], uint64(n)>>61, carry)
	d.length[1], carry = bits.Add64(d.length[1], 0, carry)
	d.length[0], _ = bits.Add64(d.length[0], 0, carry)
	for len(p) > 0 {
		k := copy(d.chunk[d.n:], p)
		d.n += k
		p = p[k:]
		if d.n == len(d.chunk) {
			d.process()
			d.n = 0
		}
	}
	return n, nil
}

func (d *hashesAWhirlpool) Sum(in []byte) []byte {
	c := *d
	c.final()
	var out [64]byte
	for i := 0; i < 8; i++ {
		binary.BigEndian.PutUint64(out[i*8:], c.h[i])
	}
	return append(in, out[:]...)
}

func (d *hashesAWhirlpool) final() {
	d.chunk[d.n] = 0x80
	d.n++
	if d.n > 32 {
		for d.n < 64 {
			d.chunk[d.n] = 0
			d.n++
		}
		d.process()
		d.n = 0
	}
	for d.n < 32 {
		d.chunk[d.n] = 0
		d.n++
	}
	for i, word := range d.length {
		binary.BigEndian.PutUint64(d.chunk[32+i*8:], word)
	}
	d.process()
	d.n = 0
}

func (d *hashesAWhirlpool) process() {
	var block [8]uint64
	for i := 0; i < 8; i++ {
		block[i] = binary.BigEndian.Uint64(d.chunk[i*8:])
	}
	key := d.h
	var state [8]uint64
	for i := 0; i < 8; i++ {
		state[i] = block[i] ^ key[i]
	}
	for r := 1; r <= d.rounds; r++ {
		var nextKey [8]uint64
		for i := 0; i < 8; i++ {
			var v uint64
			for t := 0; t < 8; t++ {
				row := key[(i-t+8)&7]
				b := uint8(row >> (8 * (7 - t)))
				v ^= d.tbl.c[t][b]
			}
			nextKey[i] = v
		}
		nextKey[0] ^= d.tbl.rc[r]
		key = nextKey

		var nextState [8]uint64
		for i := 0; i < 8; i++ {
			var v uint64
			for t := 0; t < 8; t++ {
				row := state[(i-t+8)&7]
				b := uint8(row >> (8 * (7 - t)))
				v ^= d.tbl.c[t][b]
			}
			nextState[i] = v ^ key[i]
		}
		state = nextState
	}
	for i := 0; i < 8; i++ {
		d.h[i] ^= state[i] ^ block[i]
	}
}
