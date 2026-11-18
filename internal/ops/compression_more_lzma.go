package ops

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"io"
	"math/bits"
)

type cmLZRange struct {
	r         *bufio.Reader
	code, rng uint32
	err       error
}

func (d *cmLZRange) byte() byte {
	if d.err != nil {
		return 0
	}
	v, e := d.r.ReadByte()
	if e != nil {
		d.err = io.ErrUnexpectedEOF
	}
	return v
}
func (d *cmLZRange) bit(p *uint16) uint32 {
	bound := (d.rng >> 11) * uint32(*p)
	var v uint32
	if d.code < bound {
		d.rng = bound
		*p += (2048 - *p) >> 5
	} else {
		d.rng -= bound
		d.code -= bound
		*p -= *p >> 5
		v = 1
	}
	if d.rng < 1<<24 {
		d.rng <<= 8
		d.code = d.code<<8 | uint32(d.byte())
	}
	return v
}
func (d *cmLZRange) direct(n uint) uint32 {
	var v uint32
	for i := uint(0); i < n; i++ {
		d.rng >>= 1
		v <<= 1
		if d.code >= d.rng {
			d.code -= d.rng
			v++
		}
		if d.rng < 1<<24 {
			d.rng <<= 8
			d.code = d.code<<8 | uint32(d.byte())
		}
	}
	return v
}
func (d *cmLZRange) tree(p []uint16, n uint) uint32 {
	v := uint32(1)
	for i := uint(0); i < n; i++ {
		v = v*2 + d.bit(&p[v])
	}
	return v - (1 << n)
}
func (d *cmLZRange) reverse(p []uint16, n uint) uint32 {
	v := uint32(1)
	var out uint32
	for i := uint(0); i < n; i++ {
		x := d.bit(&p[v])
		v = v*2 + x
		out |= x << i
	}
	return out
}

type cmLZLen struct {
	choice [2]uint16
	low    [16][8]uint16
	mid    [16][8]uint16
	high   [256]uint16
}

func (l *cmLZLen) decode(d *cmLZRange, pos uint32) uint32 {
	if d.bit(&l.choice[0]) == 0 {
		return d.tree(l.low[pos][:], 3)
	}
	if d.bit(&l.choice[1]) == 0 {
		return 8 + d.tree(l.mid[pos][:], 3)
	}
	return 16 + d.tree(l.high[:], 8)
}

type cmLZDecoder struct {
	rd                         cmLZRange
	lc, lp, pb                 uint
	size                       uint64
	done                       bool
	dict                       []byte
	dictPos, filled, dictLimit int
	err                        error
	pos                        uint64
	prev                       byte
	state                      uint32
	reps                       [4]uint32
	pending                    uint32
	isMatch                    [12][16]uint16
	isRep, isG0, isG1, isG2    [12]uint16
	isRep0Long                 [12][16]uint16
	slots                      [4][64]uint16
	distances                  [115]uint16
	align                      [16]uint16
	lit                        []uint16
	lens, repLens              cmLZLen
}

func cmLZInit(v []uint16) {
	for i := range v {
		v[i] = 1024
	}
}
func compressionMoreLZMAReader(r io.Reader) (io.Reader, error) {
	br := bufio.NewReader(r)
	var h [13]byte
	if _, err := io.ReadFull(br, h[:]); err != nil {
		return nil, fmt.Errorf("invalid LZMA header: %w", err)
	}
	v := uint(h[0])
	if v >= 225 {
		return nil, fmt.Errorf("invalid LZMA properties")
	}
	lc := v % 9
	v /= 9
	lp := v % 5
	pb := v / 5
	if lc+lp > 12 {
		return nil, fmt.Errorf("LZMA literal context too large")
	}
	dict := binary.LittleEndian.Uint32(h[1:])
	if dict < 4096 {
		dict = 4096
	}
	// The engine limits output to 512 MiB, so older history cannot be used.
	limit := min(uint64(dict), uint64(512<<20))
	z := &cmLZDecoder{lc: lc, lp: lp, pb: pb, size: binary.LittleEndian.Uint64(h[5:]), dictLimit: int(limit), dict: make([]byte, 0, min(int(limit), 4096)), lit: make([]uint16, 0x300<<uint(lc+lp))}
	z.rd = cmLZRange{r: br, rng: 0xffffffff}
	if z.rd.byte() != 0 {
		return nil, fmt.Errorf("invalid LZMA range header")
	}
	for i := 0; i < 4; i++ {
		z.rd.code = z.rd.code<<8 | uint32(z.rd.byte())
	}
	if z.rd.err != nil {
		return nil, z.rd.err
	}
	for i := range z.isMatch {
		cmLZInit(z.isMatch[i][:])
		cmLZInit(z.isRep0Long[i][:])
	}
	cmLZInit(z.isRep[:])
	cmLZInit(z.isG0[:])
	cmLZInit(z.isG1[:])
	cmLZInit(z.isG2[:])
	for i := range z.slots {
		cmLZInit(z.slots[i][:])
	}
	cmLZInit(z.distances[:])
	cmLZInit(z.align[:])
	cmLZInit(z.lit)
	for _, l := range []*cmLZLen{&z.lens, &z.repLens} {
		cmLZInit(l.choice[:])
		for i := range l.low {
			cmLZInit(l.low[i][:])
			cmLZInit(l.mid[i][:])
		}
		cmLZInit(l.high[:])
	}
	return z, nil
}
func (z *cmLZDecoder) put(v byte) {
	if len(z.dict) < z.dictLimit {
		z.dict = append(z.dict, v)
		z.dictPos = len(z.dict)
		z.filled = len(z.dict)
		if z.dictPos == z.dictLimit {
			z.dictPos = 0
		}
	} else {
		z.dict[z.dictPos] = v
		z.dictPos++
		if z.dictPos == z.dictLimit {
			z.dictPos = 0
		}
	}
	z.prev = v
	z.pos++
}
func (z *cmLZDecoder) back(distance uint32) (byte, error) {
	if uint64(distance) >= uint64(z.filled) {
		return 0, fmt.Errorf("invalid LZMA distance")
	}
	i := z.dictPos - int(distance) - 1
	if i < 0 {
		i += len(z.dict)
	}
	return z.dict[i], nil
}
func (z *cmLZDecoder) next() (byte, error) {
	d := &z.rd
	if z.pending > 0 {
		v, e := z.back(z.reps[0])
		if e != nil {
			return 0, e
		}
		z.pending--
		z.put(v)
		return v, nil
	}
	ps := uint32(z.pos) & ((1 << z.pb) - 1)
	if d.bit(&z.isMatch[z.state][ps]) == 0 {
		ctx := ((uint32(z.pos) & ((1 << z.lp) - 1)) << z.lc) | uint32(z.prev)>>(8-z.lc)
		p := z.lit[int(ctx)*0x300:]
		symbol := uint32(1)
		if z.state >= 7 {
			match, e := z.back(z.reps[0])
			if e != nil {
				return 0, e
			}
			for symbol < 256 {
				m := uint32(match >> 7)
				match <<= 1
				b := d.bit(&p[((1+m)<<8)+symbol])
				symbol = symbol*2 + b
				if m != b {
					break
				}
			}
		}
		for symbol < 256 {
			symbol = symbol*2 + d.bit(&p[symbol])
		}
		if z.state < 4 {
			z.state = 0
		} else if z.state < 10 {
			z.state -= 3
		} else {
			z.state -= 6
		}
		if d.err != nil {
			return 0, d.err
		}
		v := byte(symbol)
		z.put(v)
		return v, nil
	}
	var length uint32
	if d.bit(&z.isRep[z.state]) == 1 {
		if d.bit(&z.isG0[z.state]) == 0 {
			if d.bit(&z.isRep0Long[z.state][ps]) == 0 {
				if z.state < 7 {
					z.state = 9
				} else {
					z.state = 11
				}
				length = 1
			}
		} else {
			var dist uint32
			if d.bit(&z.isG1[z.state]) == 0 {
				dist = z.reps[1]
			} else {
				if d.bit(&z.isG2[z.state]) == 0 {
					dist = z.reps[2]
				} else {
					dist = z.reps[3]
					z.reps[3] = z.reps[2]
				}
				z.reps[2] = z.reps[1]
			}
			z.reps[1] = z.reps[0]
			z.reps[0] = dist
		}
		if length == 0 {
			length = z.repLens.decode(d, ps) + 2
			if z.state < 7 {
				z.state = 8
			} else {
				z.state = 11
			}
		}
	} else {
		z.reps[3] = z.reps[2]
		z.reps[2] = z.reps[1]
		z.reps[1] = z.reps[0]
		length = z.lens.decode(d, ps) + 2
		if z.state < 7 {
			z.state = 7
		} else {
			z.state = 10
		}
		slot := d.tree(z.slots[min(length-2, 3)][:], 6)
		if slot < 4 {
			z.reps[0] = slot
		} else {
			n := (slot >> 1) - 1
			dist := (2 | (slot & 1)) << n
			if slot < 14 {
				dist += d.reverse(z.distances[int(dist-slot):], uint(n))
			} else {
				dist += d.direct(uint(n-4)) << 4
				dist += d.reverse(z.align[:], 4)
			}
			z.reps[0] = dist
		}
		if z.reps[0] == 0xffffffff {
			if z.size != ^uint64(0) && z.pos != z.size {
				return 0, fmt.Errorf("premature LZMA end marker")
			}
			z.done = true
			if d.err != nil {
				return 0, d.err
			}
			return 0, io.EOF
		}
	}
	if d.err != nil {
		return 0, d.err
	}
	if z.size != ^uint64(0) && uint64(length) > z.size-z.pos {
		return 0, fmt.Errorf("LZMA match exceeds declared size")
	}
	z.pending = length
	return z.next()
}
func (z *cmLZDecoder) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n := 0
	for n < len(p) {
		if z.err != nil {
			return n, z.err
		}
		if z.done || z.pos == z.size {
			return n, io.EOF
		}
		v, e := z.next()
		if e != nil {
			z.err = e
			if n > 0 {
				return n, nil
			}
			return n, e
		}
		p[n] = v
		n++
	}
	return n, nil
}

type cmLZRangeEncoder struct {
	w      io.Writer
	low    uint64
	rng    uint32
	cache  byte
	cached uint64
	err    error
}

func (e *cmLZRangeEncoder) shift() {
	lo := uint32(e.low)
	hi := uint32(e.low >> 32)
	if lo < 0xff000000 || hi != 0 {
		c := e.cache
		for e.cached > 0 {
			if e.err == nil {
				_, e.err = e.w.Write([]byte{c + byte(hi)})
			}
			c = 0xff
			e.cached--
		}
		e.cache = byte(lo >> 24)
	}
	e.cached++
	e.low = uint64(lo << 8)
}
func (e *cmLZRangeEncoder) bit(p *uint16, b uint32) {
	bound := (e.rng >> 11) * uint32(*p)
	if b == 0 {
		e.rng = bound
		*p += (2048 - *p) >> 5
	} else {
		e.low += uint64(bound)
		e.rng -= bound
		*p -= *p >> 5
	}
	if e.rng < 1<<24 {
		e.rng <<= 8
		e.shift()
	}
}
func (e *cmLZRangeEncoder) tree(p []uint16, n uint, v uint32) {
	node := uint32(1)
	for i := int(n) - 1; i >= 0; i-- {
		b := (v >> uint(i)) & 1
		e.bit(&p[node], b)
		node = node*2 + b
	}
}
func (e *cmLZRangeEncoder) reverse(p []uint16, n uint, v uint32) {
	node := uint32(1)
	for i := uint(0); i < n; i++ {
		b := (v >> i) & 1
		e.bit(&p[node], b)
		node = node*2 + b
	}
}
func (e *cmLZRangeEncoder) direct(n uint, v uint32) {
	for i := int(n) - 1; i >= 0; i-- {
		e.rng >>= 1
		if v>>uint(i)&1 != 0 {
			e.low += uint64(e.rng)
		}
		if e.rng < 1<<24 {
			e.rng <<= 8
			e.shift()
		}
	}
}
func (l *cmLZLen) encode(e *cmLZRangeEncoder, pos uint32, n uint32) {
	if n < 8 {
		e.bit(&l.choice[0], 0)
		e.tree(l.low[pos][:], 3, n)
	} else {
		e.bit(&l.choice[0], 1)
		if n < 16 {
			e.bit(&l.choice[1], 0)
			e.tree(l.mid[pos][:], 3, n-8)
		} else {
			e.bit(&l.choice[1], 1)
			e.tree(l.high[:], 8, n-16)
		}
	}
}

type cmLZWriter struct {
	w    io.Writer
	data []byte
}

func compressionMoreNewLZMAWriter(w io.Writer, mode int) (io.WriteCloser, error) {
	return &cmLZWriter{w: w}, nil
}
func (z *cmLZWriter) Write(p []byte) (int, error) { z.data = append(z.data, p...); return len(p), nil }
func (z *cmLZWriter) Close() error {
	var h [13]byte
	h[0] = 0x5d
	binary.LittleEndian.PutUint32(h[1:], 8<<20)
	binary.LittleEndian.PutUint64(h[5:], uint64(len(z.data)))
	if _, e := z.w.Write(h[:]); e != nil {
		return e
	}
	enc := cmLZRangeEncoder{w: z.w, rng: 0xffffffff, cached: 1}
	var m cmLZDecoder
	for i := range m.isMatch {
		cmLZInit(m.isMatch[i][:])
	}
	cmLZInit(m.isRep[:])
	for i := range m.slots {
		cmLZInit(m.slots[i][:])
	}
	cmLZInit(m.distances[:])
	cmLZInit(m.align[:])
	cmLZInit(m.lens.choice[:])
	for i := range m.lens.low {
		cmLZInit(m.lens.low[i][:])
		cmLZInit(m.lens.mid[i][:])
	}
	cmLZInit(m.lens.high[:])
	lit := make([]uint16, 8*0x300)
	cmLZInit(lit)
	heads := make([]int, 1<<16)
	for i := range heads {
		heads[i] = -1
	}
	state := uint32(0)
	rep := 0
	var prev byte
	data := z.data
	hash := func(i int) int { return int((binary.LittleEndian.Uint32(data[i:]) * 2654435761) >> 16) }
	for i := 0; i < len(data); {
		ps := uint32(i & 3)
		length, dist := 0, 0
		if i+4 <= len(data) {
			key := hash(i)
			j := heads[key]
			heads[key] = i
			if j >= 0 && i-j <= 8<<20 {
				limit := min(273, len(data)-i)
				for length < limit && data[j+length] == data[i+length] {
					length++
				}
				if length >= 4 {
					dist = i - j - 1
				} else {
					length = 0
				}
			}
		}
		if length >= 4 {
			enc.bit(&m.isMatch[state][ps], 1)
			enc.bit(&m.isRep[state], 0)
			m.lens.encode(&enc, ps, uint32(length-2))
			if state < 7 {
				state = 7
			} else {
				state = 10
			}
			rep = dist
			var slot uint32
			if dist < 4 {
				slot = uint32(dist)
			} else {
				n := uint(0)
				for (1 << (n + 1)) <= dist {
					n++
				}
				slot = uint32(n*2) + uint32((dist>>(n-1))&1)
			}
			enc.tree(m.slots[min(length-2, 3)][:], 6, slot)
			if slot >= 4 {
				n := (slot >> 1) - 1
				base := (2 | (slot & 1)) << n
				v := uint32(dist) - base
				if slot < 14 {
					enc.reverse(m.distances[int(base-slot):], uint(n), v)
				} else {
					enc.direct(uint(n-4), v>>4)
					enc.reverse(m.align[:], 4, v&15)
				}
			}
			for k := 1; k < length; k++ {
				if i+k+4 <= len(data) {
					heads[hash(i+k)] = i + k
				}
			}
			i += length
			prev = data[i-1]
			continue
		}
		enc.bit(&m.isMatch[state][ps], 0)
		p := lit[int(prev>>5)*0x300:]
		symbol := uint32(1)
		v := data[i]
		if state >= 7 {
			match := data[i-rep-1]
			for k := 7; k >= 0; k-- {
				mb := uint32(match >> uint(k) & 1)
				b := uint32(v >> uint(k) & 1)
				enc.bit(&p[((1+mb)<<8)+symbol], b)
				symbol = symbol*2 + b
				if mb != b {
					break
				}
			}
		}
		for symbol < 256 {
			bitIndex := 7 - (bits.Len32(symbol) - 1)
			b := uint32(v >> uint(bitIndex) & 1)
			enc.bit(&p[symbol], b)
			symbol = symbol*2 + b
		}
		if state < 4 {
			state = 0
		} else if state < 10 {
			state -= 3
		} else {
			state -= 6
		}
		prev = v
		i++
	}
	for i := 0; i < 5; i++ {
		enc.shift()
	}
	return enc.err
}
