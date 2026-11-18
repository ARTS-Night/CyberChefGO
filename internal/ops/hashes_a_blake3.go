package ops

import (
	"encoding/binary"
	"math/bits"
)

var hashesAB3IV = [8]uint32{0x6a09e667, 0xbb67ae85, 0x3c6ef372, 0xa54ff53a, 0x510e527f, 0x9b05688c, 0x1f83d9ab, 0x5be0cd19}

type hashesAB3Output struct {
	cv            [8]uint32
	block         [16]uint32
	counter       uint64
	length, flags uint32
}

func hashesAB3Compress(o hashesAB3Output, counter uint64, flags uint32) [16]uint32 {
	v := [16]uint32{}
	copy(v[:8], o.cv[:])
	copy(v[8:12], hashesAB3IV[:4])
	v[12] = uint32(counter)
	v[13] = uint32(counter >> 32)
	v[14] = o.length
	v[15] = flags
	m := o.block
	g := func(a, b, c, d int, x, y uint32) {
		v[a] += v[b] + x
		v[d] = bits.RotateLeft32(v[d]^v[a], -16)
		v[c] += v[d]
		v[b] = bits.RotateLeft32(v[b]^v[c], -12)
		v[a] += v[b] + y
		v[d] = bits.RotateLeft32(v[d]^v[a], -8)
		v[c] += v[d]
		v[b] = bits.RotateLeft32(v[b]^v[c], -7)
	}
	perm := [16]int{2, 6, 3, 10, 7, 0, 4, 13, 1, 11, 12, 5, 9, 14, 15, 8}
	for r := 0; r < 7; r++ {
		g(0, 4, 8, 12, m[0], m[1])
		g(1, 5, 9, 13, m[2], m[3])
		g(2, 6, 10, 14, m[4], m[5])
		g(3, 7, 11, 15, m[6], m[7])
		g(0, 5, 10, 15, m[8], m[9])
		g(1, 6, 11, 12, m[10], m[11])
		g(2, 7, 8, 13, m[12], m[13])
		g(3, 4, 9, 14, m[14], m[15])
		var n [16]uint32
		for i := range n {
			n[i] = m[perm[i]]
		}
		m = n
	}
	for i := 0; i < 8; i++ {
		v[i] ^= v[i+8]
		v[i+8] ^= o.cv[i]
	}
	return v
}
func (o hashesAB3Output) chaining() [8]uint32 {
	v := hashesAB3Compress(o, o.counter, o.flags)
	var c [8]uint32
	copy(c[:], v[:8])
	return c
}
func hashesAB3Chunk(p []byte, counter uint64, key [8]uint32, flags uint32) hashesAB3Output {
	cv := key
	for i := 0; ; i++ {
		n := len(p)
		if n > 64 {
			n = 64
		}
		var buf [64]byte
		copy(buf[:], p[:n])
		o := hashesAB3Output{cv: cv, counter: counter, length: uint32(n), flags: flags}
		if i == 0 {
			o.flags |= 1
		}
		for j := 0; j < 16; j++ {
			o.block[j] = binary.LittleEndian.Uint32(buf[j*4:])
		}
		p = p[n:]
		if len(p) == 0 {
			o.flags |= 2
			return o
		}
		cv = o.chaining()
	}
}
func hashesAB3Parent(a, b [8]uint32, key [8]uint32, flags uint32) hashesAB3Output {
	o := hashesAB3Output{cv: key, length: 64, flags: flags | 4}
	copy(o.block[:8], a[:])
	copy(o.block[8:], b[:])
	return o
}
func hashesABLAKE3Sum(data, keyBytes []byte, size int) []byte {
	key := hashesAB3IV
	var flags uint32
	if len(keyBytes) == 32 {
		flags = 16
		for i := range key {
			key[i] = binary.LittleEndian.Uint32(keyBytes[i*4:])
		}
	}
	var stack [][8]uint32
	var counter uint64
	for len(data) > 1024 {
		o := hashesAB3Chunk(data[:1024], counter, key, flags)
		v := o.chaining()
		counter++
		for n := counter; n&1 == 0; n >>= 1 {
			v = hashesAB3Parent(stack[len(stack)-1], v, key, flags).chaining()
			stack = stack[:len(stack)-1]
		}
		stack = append(stack, v)
		data = data[1024:]
	}
	o := hashesAB3Chunk(data, counter, key, flags)
	for i := len(stack) - 1; i >= 0; i-- {
		o = hashesAB3Parent(stack[i], o.chaining(), key, flags)
	}
	out := make([]byte, size)
	for i := 0; i < size; i += 64 {
		v := hashesAB3Compress(o, uint64(i/64), o.flags|8)
		var block [64]byte
		for j := range v {
			binary.LittleEndian.PutUint32(block[j*4:], v[j])
		}
		copy(out[i:], block[:])
	}
	return out
}
