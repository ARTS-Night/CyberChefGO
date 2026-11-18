package ops

import (
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
)

func cmXX(b []byte) uint32 {
	const p1 uint32 = 2654435761
	const p2 uint32 = 2246822519
	const p3 uint32 = 3266489917
	const p4 uint32 = 668265263
	const p5 uint32 = 374761393
	round := func(a, v uint32) uint32 { return bits.RotateLeft32(a+v*p2, 13) * p1 }
	n := len(b)
	var h uint32
	if n >= 16 {
		v1 := p1
		v1 += p2
		v2 := p2
		v3 := uint32(0)
		v4 := ^p1 + 1
		for len(b) >= 16 {
			v1 = round(v1, binary.LittleEndian.Uint32(b))
			v2 = round(v2, binary.LittleEndian.Uint32(b[4:]))
			v3 = round(v3, binary.LittleEndian.Uint32(b[8:]))
			v4 = round(v4, binary.LittleEndian.Uint32(b[12:]))
			b = b[16:]
		}
		h = bits.RotateLeft32(v1, 1) + bits.RotateLeft32(v2, 7) + bits.RotateLeft32(v3, 12) + bits.RotateLeft32(v4, 18)
	} else {
		h = p5
	}
	h += uint32(n)
	for len(b) >= 4 {
		h = bits.RotateLeft32(h+binary.LittleEndian.Uint32(b)*p3, 17) * p4
		b = b[4:]
	}
	for _, v := range b {
		h = bits.RotateLeft32(h+uint32(v)*p5, 11) * p1
	}
	h ^= h >> 15
	h *= p2
	h ^= h >> 13
	h *= p3
	h ^= h >> 16
	return h
}

type cmLZ4Writer struct {
	w   io.Writer
	buf []byte
	err error
}

func compressionMoreNewLZ4Writer(w io.Writer) (io.WriteCloser, error) {
	h := []byte{4, 34, 77, 24, 0x60, 0x70}
	h = append(h, byte(cmXX(h[4:])>>8))
	_, err := w.Write(h)
	if err != nil {
		return nil, err
	}
	return &cmLZ4Writer{w: w}, nil
}
func (z *cmLZ4Writer) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		k := 4*1024*1024 - len(z.buf)
		if k > len(p) {
			k = len(p)
		}
		z.buf = append(z.buf, p[:k]...)
		p = p[k:]
		if len(z.buf) == 4*1024*1024 {
			if err := z.flush(); err != nil {
				return n - len(p), err
			}
		}
	}
	return n, nil
}
func (z *cmLZ4Writer) flush() error {
	if len(z.buf) == 0 {
		return nil
	}
	b := cmLZ4Encode(z.buf)
	var h [4]byte
	if len(b) >= len(z.buf) {
		b = z.buf
		binary.LittleEndian.PutUint32(h[:], uint32(len(b))|0x80000000)
	} else {
		binary.LittleEndian.PutUint32(h[:], uint32(len(b)))
	}
	if _, z.err = z.w.Write(h[:]); z.err == nil {
		_, z.err = z.w.Write(b)
	}
	z.buf = z.buf[:0]
	return z.err
}
func (z *cmLZ4Writer) Close() error {
	if err := z.flush(); err != nil {
		return err
	}
	_, err := z.w.Write([]byte{0, 0, 0, 0})
	return err
}
func cmLZ4Encode(src []byte) []byte {
	table := make([]int, 1<<16)
	for i := range table {
		table[i] = -1
	}
	out := make([]byte, 0, len(src))
	anchor := 0
	emitLen := func(n int) {
		for n >= 255 {
			out = append(out, 255)
			n -= 255
		}
		out = append(out, byte(n))
	}
	for i := 0; i+12 <= len(src); {
		v := binary.LittleEndian.Uint32(src[i:])
		h := int((v * 2654435761) >> 16)
		j := table[h]
		table[h] = i
		if j < 0 || i-j > 65535 || binary.LittleEndian.Uint32(src[j:]) != v {
			i++
			continue
		}
		end := i + 4
		for end < len(src)-5 && src[j+end-i] == src[end] {
			end++
		}
		lit := i - anchor
		match := end - i - 4
		token := len(out)
		out = append(out, byte(min(lit, 15)<<4|min(match, 15)))
		if lit >= 15 {
			emitLen(lit - 15)
		}
		out = append(out, src[anchor:i]...)
		out = append(out, byte(i-j), byte((i-j)>>8))
		if match >= 15 {
			emitLen(match - 15)
		}
		_ = token
		i = end
		anchor = i
	}
	lit := len(src) - anchor
	out = append(out, byte(min(lit, 15)<<4))
	if lit >= 15 {
		emitLen(lit - 15)
	}
	return append(out, src[anchor:]...)
}

type cmLZ4Reader struct {
	r             io.Reader
	data          []byte
	off           int
	dict          []byte
	flg           byte
	max           int
	started, done bool
	total         uint64
	hash          []byte
}

func compressionMoreLZ4Reader(r io.Reader) io.Reader { return &cmLZ4Reader{r: r} }
func (z *cmLZ4Reader) read(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := io.ReadFull(z.r, b)
	return b, err
}
func (z *cmLZ4Reader) next() error {
	if !z.started {
		h, e := z.read(6)
		if e != nil {
			return e
		}
		if binary.LittleEndian.Uint32(h) != 0x184d2204 || h[4]>>6 != 1 || h[4]&2 != 0 || h[5]&0x8f != 0 {
			return fmt.Errorf("invalid LZ4 frame header")
		}
		z.flg = h[4]
		switch (h[5] >> 4) & 7 {
		case 4:
			z.max = 64 << 10
		case 5:
			z.max = 256 << 10
		case 6:
			z.max = 1 << 20
		case 7:
			z.max = 4 << 20
		default:
			return fmt.Errorf("invalid LZ4 block size")
		}
		desc := h[4:]
		if z.flg&8 != 0 {
			b, e := z.read(8)
			if e != nil {
				return e
			}
			desc = append(desc, b...)
		}
		if z.flg&1 != 0 {
			return fmt.Errorf("LZ4 external dictionary unsupported")
		}
		c, e := z.read(1)
		if e != nil {
			return e
		}
		if c[0] != byte(cmXX(desc)>>8) {
			return fmt.Errorf("invalid LZ4 header checksum")
		}
		z.started = true
	}
	h, e := z.read(4)
	if e != nil {
		return e
	}
	v := binary.LittleEndian.Uint32(h)
	if v == 0 {
		if z.flg&4 != 0 {
			c, e := z.read(4)
			if e != nil {
				return e
			}
			if binary.LittleEndian.Uint32(c) != cmXX(z.hash) {
				return fmt.Errorf("invalid LZ4 content checksum")
			}
		}
		z.done = true
		return io.EOF
	}
	n := int(v & 0x7fffffff)
	if n == 0 || n > z.max {
		return fmt.Errorf("invalid LZ4 block length")
	}
	b, e := z.read(n)
	if e != nil {
		return e
	}
	if z.flg&16 != 0 {
		c, e := z.read(4)
		if e != nil {
			return e
		}
		if binary.LittleEndian.Uint32(c) != cmXX(b) {
			return fmt.Errorf("invalid LZ4 block checksum")
		}
	}
	if z.flg&32 != 0 {
		z.dict = nil
	}
	if v&0x80000000 == 0 {
		b, e = cmLZ4Decode(b, z.dict, z.max)
		if e != nil {
			return e
		}
	}
	z.data = b
	z.off = 0
	z.total += uint64(len(b))
	if z.flg&4 != 0 {
		z.hash = append(z.hash, b...)
	}
	z.dict = append(z.dict, b...)
	if len(z.dict) > 65536 {
		z.dict = append([]byte(nil), z.dict[len(z.dict)-65536:]...)
	}
	return nil
}
func (z *cmLZ4Reader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	for z.off == len(z.data) {
		if z.done {
			return 0, io.EOF
		}
		if err := z.next(); err != nil {
			return 0, err
		}
	}
	n := copy(p, z.data[z.off:])
	z.off += n
	return n, nil
}
func cmLZ4Decode(b, dict []byte, maxSize int) ([]byte, error) {
	out := make([]byte, 0)
	length := func(n int) (int, error) {
		if n == 15 {
			for {
				if len(b) == 0 {
					return 0, io.ErrUnexpectedEOF
				}
				v := int(b[0])
				b = b[1:]
				n += v
				if n > maxSize {
					return 0, fmt.Errorf("LZ4 block too large")
				}
				if v != 255 {
					break
				}
			}
		}
		return n, nil
	}
	for len(b) > 0 {
		t := b[0]
		b = b[1:]
		n, e := length(int(t >> 4))
		if e != nil {
			return nil, e
		}
		if n > len(b) || n > maxSize-len(out) {
			return nil, fmt.Errorf("invalid LZ4 literals")
		}
		out = append(out, b[:n]...)
		b = b[n:]
		if len(b) == 0 {
			break
		}
		if len(b) < 2 {
			return nil, io.ErrUnexpectedEOF
		}
		offset := int(binary.LittleEndian.Uint16(b))
		b = b[2:]
		if offset == 0 || offset > len(dict)+len(out) {
			return nil, fmt.Errorf("invalid LZ4 offset")
		}
		n, e = length(int(t & 15))
		if e != nil {
			return nil, e
		}
		n += 4
		if n > maxSize-len(out) {
			return nil, fmt.Errorf("LZ4 block too large")
		}
		for k := 0; k < n; k++ {
			pos := len(dict) + len(out) - offset
			if pos < len(dict) {
				out = append(out, dict[pos])
			} else {
				out = append(out, out[pos-len(dict)])
			}
		}
	}
	return out, nil
}
