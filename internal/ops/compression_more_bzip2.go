package ops

import (
	"io"
	"math/bits"
)

type cmBZBits struct {
	w   io.Writer
	acc uint64
	n   uint
	err error
}

func (b *cmBZBits) put(v uint32, n uint) {
	if b.err != nil {
		return
	}
	b.acc = b.acc<<n | uint64(v)
	b.n += n
	for b.n >= 8 {
		b.n -= 8
		_, b.err = b.w.Write([]byte{byte(b.acc >> b.n)})
		if b.err != nil {
			return
		}
		if b.n == 0 {
			b.acc = 0
		} else {
			b.acc &= (uint64(1) << b.n) - 1
		}
	}
}
func (b *cmBZBits) finish() error {
	if b.n > 0 {
		b.put(0, 8-b.n)
	}
	return b.err
}

type cmBZWriter struct {
	bits  cmBZBits
	block []byte
	limit int
	crc   uint32
}

func compressionMoreNewBzip2Writer(w io.Writer, level int) (io.WriteCloser, error) {
	z := &cmBZWriter{limit: level*80000 - 20}
	z.bits.w = w
	_, err := w.Write([]byte{'B', 'Z', 'h', byte('0' + level)})
	return z, err
}
func (z *cmBZWriter) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		k := z.limit - len(z.block)
		if k > len(p) {
			k = len(p)
		}
		z.block = append(z.block, p[:k]...)
		p = p[k:]
		if len(z.block) == z.limit {
			if err := z.flush(); err != nil {
				return n - len(p), err
			}
		}
	}
	return n, nil
}
func cmBZCRC(p []byte) uint32 {
	c := uint32(0xffffffff)
	for _, x := range p {
		c ^= uint32(x) << 24
		for i := 0; i < 8; i++ {
			if c&0x80000000 != 0 {
				c = c<<1 ^ 0x04c11db7
			} else {
				c <<= 1
			}
		}
	}
	return ^c
}
func cmBZBWT(s []byte) ([]byte, int) {
	n := len(s)
	order := make([]int, n)
	rank := make([]int, n)
	tmp := make([]int, n)
	counts := make([]int, max(n, 256))
	for _, c := range s {
		counts[c]++
	}
	for i := 1; i < 256; i++ {
		counts[i] += counts[i-1]
	}
	for i := n - 1; i >= 0; i-- {
		v := int(s[i])
		counts[v]--
		order[counts[v]] = i
	}
	classes := 0
	last := -1
	for _, i := range order {
		if int(s[i]) != last {
			last = int(s[i])
			classes++
		}
		rank[i] = classes - 1
	}
	for step := 1; step < n && classes < n; step *= 2 {
		for i := 0; i < classes; i++ {
			counts[i] = 0
			tmp[i] = 0
		}
		for _, v := range order {
			j := v - step
			if j < 0 {
				j += n
			}
			tmp[rank[j]]++
		}
		sum := 0
		for i := 0; i < classes; i++ {
			x := tmp[i]
			tmp[i] = sum
			sum += x
		}
		for _, v := range order {
			j := v - step
			if j < 0 {
				j += n
			}
			c := rank[j]
			counts[tmp[c]] = j
			tmp[c]++
		}
		copy(order, counts[:n])
		newrank := make([]int, n)
		newclasses := 1
		for i := 1; i < n; i++ {
			a, b := order[i-1], order[i]
			if rank[a] != rank[b] || rank[(a+step)%n] != rank[(b+step)%n] {
				newclasses++
			}
			newrank[b] = newclasses - 1
		}
		rank = newrank
		classes = newclasses
	}
	out := make([]byte, n)
	origin := 0
	for j, i := range order {
		if i == 0 {
			origin = j
		}
		out[j] = s[(i+n-1)%n]
	}
	return out, origin
}
func (z *cmBZWriter) flush() error {
	if len(z.block) == 0 {
		return nil
	}
	crc := cmBZCRC(z.block)
	z.crc = bits.RotateLeft32(z.crc, 1) ^ crc
	// RLE1 runs are split at 255 bytes.
	r := make([]byte, 0, len(z.block))
	for i := 0; i < len(z.block); {
		j := i + 1
		for j < len(z.block) && z.block[j] == z.block[i] && j-i < 255 {
			j++
		}
		n := j - i
		if n < 4 {
			for k := 0; k < n; k++ {
				r = append(r, z.block[i])
			}
		} else {
			r = append(r, z.block[i], z.block[i], z.block[i], z.block[i], byte(n-4))
		}
		i = j
	}
	z.block = z.block[:0]
	bwt, origin := cmBZBWT(r)
	var used [256]bool
	for _, v := range bwt {
		used[v] = true
	}
	alphabet := make([]byte, 0, 256)
	for i, v := range used {
		if v {
			alphabet = append(alphabet, byte(i))
		}
	}
	mtf := append([]byte(nil), alphabet...)
	syms := make([]int, 0, len(bwt)+1)
	run := 0
	emitRun := func() {
		if run == 0 {
			return
		}
		v := run - 1
		for {
			syms = append(syms, v&1)
			if v < 2 {
				break
			}
			v = (v - 2) / 2
		}
		run = 0
	}
	for _, v := range bwt {
		i := 0
		for mtf[i] != v {
			i++
		}
		if i == 0 {
			run++
			continue
		}
		emitRun()
		syms = append(syms, i+1)
		copy(mtf[1:i+1], mtf[:i])
		mtf[0] = v
	}
	emitRun()
	syms = append(syms, len(alphabet)+1)
	b := &z.bits
	b.put(0x314159, 24)
	b.put(0x265359, 24)
	b.put(crc, 32)
	b.put(0, 1)
	b.put(uint32(origin), 24)
	var groups [16]bool
	for i, v := range used {
		if v {
			groups[i/16] = true
		}
	}
	for _, v := range groups {
		if v {
			b.put(1, 1)
		} else {
			b.put(0, 1)
		}
	}
	for i, g := range groups {
		if g {
			for j := 0; j < 16; j++ {
				if used[i*16+j] {
					b.put(1, 1)
				} else {
					b.put(0, 1)
				}
			}
		}
	}
	nselectors := (len(syms) + 49) / 50
	b.put(2, 3)
	b.put(uint32(nselectors), 15)
	for i := 0; i < nselectors; i++ {
		b.put(0, 1)
	}
	count := len(alphabet) + 2
	width := uint(bits.Len(uint(count - 1)))
	short := (1 << width) - count
	for table := 0; table < 2; table++ {
		current := width - 1
		if short == 0 {
			current = width
		}
		b.put(uint32(current), 5)
		for i := 0; i < count; i++ {
			if i == short && short != 0 {
				b.put(2, 2)
				current++
			}
			b.put(0, 1)
		}
	}
	for _, sym := range syms {
		if sym < short {
			b.put(uint32(sym), width-1)
		} else {
			b.put(uint32(short*2+sym-short), width)
		}
	}
	return b.err
}
func (z *cmBZWriter) Close() error {
	if err := z.flush(); err != nil {
		return err
	}
	z.bits.put(0x177245, 24)
	z.bits.put(0x385090, 24)
	z.bits.put(z.crc, 32)
	return z.bits.finish()
}
