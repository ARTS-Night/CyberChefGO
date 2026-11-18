package ops

import (
	"fmt"
	"math"
	"math/big"
)

// hashesBCRCState maintains the unfinalized CRC remainder across writes.
type hashesBCRCState struct {
	model                                    hashesBCRCModel
	rem, poly, xor, mask, top                uint64
	table                                    [256]uint64
	bigRem, bigPoly, bigXor, bigMask, bigTop *big.Int
	bigTable                                 [256]*big.Int
}

func newHashesBCRCState(m hashesBCRCModel) (*hashesBCRCState, error) {
	if m.width == 0 || m.width > 512 {
		return nil, fmt.Errorf("unsupported CRC width %d", m.width)
	}
	poly, err := hashesBParseHex(m.poly)
	if err != nil {
		return nil, err
	}
	init, err := hashesBParseHex(m.init)
	if err != nil {
		return nil, err
	}
	xor, err := hashesBParseHex(m.xorOut)
	if err != nil {
		return nil, err
	}
	s := &hashesBCRCState{model: m}
	if m.width <= 64 {
		if poly.BitLen() > 64 || init.BitLen() > 64 || xor.BitLen() > 64 {
			return nil, fmt.Errorf("CRC value does not fit in 64 bits")
		}
		s.mask = math.MaxUint64
		if m.width < 64 {
			s.mask = (uint64(1) << m.width) - 1
		}
		s.top = uint64(1) << (m.width - 1)
		s.poly = poly.Uint64()
		s.rem = init.Uint64() & s.mask
		s.xor = xor.Uint64()
		if m.width >= 8 {
			for i := range s.table {
				v := uint64(i) << (m.width - 8)
				for j := 0; j < 8; j++ {
					high := v & s.top
					v = (v << 1) & s.mask
					if high != 0 {
						v ^= s.poly
					}
				}
				s.table[i] = v
			}
		}
	} else {
		s.bigPoly = poly
		s.bigXor = xor
		s.bigMask = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), m.width), big.NewInt(1))
		s.bigTop = new(big.Int).Lsh(big.NewInt(1), m.width-1)
		s.bigRem = new(big.Int).And(init, s.bigMask)
		for i := range s.bigTable {
			v := new(big.Int).Lsh(big.NewInt(int64(i)), m.width-8)
			for j := 0; j < 8; j++ {
				high := v.Bit(int(m.width - 1))
				v.Lsh(v, 1).And(v, s.bigMask)
				if high != 0 {
					v.Xor(v, poly)
				}
			}
			s.bigTable[i] = v
		}
	}
	return s, nil
}
func (s *hashesBCRCState) Write(p []byte) (int, error) {
	m := s.model
	if m.width <= 64 {
		for _, c := range p {
			if m.reflectIn {
				c = hashesBReverse8(c)
			}
			if m.width >= 8 {
				idx := byte(s.rem>>(m.width-8)) ^ c
				s.rem = (s.rem<<8)&s.mask ^ s.table[idx]
			} else {
				for bit := byte(128); bit != 0; bit >>= 1 {
					high := s.rem & s.top
					s.rem = (s.rem << 1) & s.mask
					if c&bit != 0 {
						high ^= s.top
					}
					if high != 0 {
						s.rem ^= s.poly
					}
				}
			}
		}
	} else {
		var tmp big.Int
		for _, c := range p {
			if m.reflectIn {
				c = hashesBReverse8(c)
			}
			tmp.Rsh(s.bigRem, m.width-8)
			idx := byte(tmp.Uint64()) ^ c
			s.bigRem.Lsh(s.bigRem, 8).And(s.bigRem, s.bigMask).Xor(s.bigRem, s.bigTable[idx])
		}
	}
	return len(p), nil
}
func (s *hashesBCRCState) String() string {
	width := int((s.model.width + 3) / 4)
	if s.model.width <= 64 {
		v := s.rem
		if s.model.reflectOut {
			v = bitsReverse64(v) >> (64 - s.model.width)
		}
		return fmt.Sprintf("%0*x", width, v^s.xor)
	}
	v := new(big.Int).Set(s.bigRem)
	if s.model.reflectOut {
		v.SetInt64(0)
		for i := uint(0); i < s.model.width; i++ {
			if s.bigRem.Bit(int(i)) != 0 {
				v.SetBit(v, int(s.model.width-1-i), 1)
			}
		}
	}
	v.Xor(v, s.bigXor)
	return fmt.Sprintf("%0*s", width, v.Text(16))
}

type hashesBSpecialState struct {
	kind             string
	a, b             uint64
	word, used, bits int
	pending          uint64
}

func newHashesBSpecialState(kind string) (*hashesBSpecialState, error) {
	s := &hashesBSpecialState{kind: kind}
	switch kind {
	case "adler32":
		s.a = 1
	case "fletcher8":
		s.bits = 8
		s.word = 1
	case "fletcher16":
		s.bits = 16
		s.word = 1
	case "fletcher32":
		s.bits = 32
		s.word = 2
	case "fletcher64":
		s.bits = 64
		s.word = 4
	default:
		return nil, fmt.Errorf("unknown checksum %q", kind)
	}
	return s, nil
}
func (s *hashesBSpecialState) add(v uint64) {
	mod := uint64(65521)
	if s.kind != "adler32" {
		mod = uint64(1)<<uint(s.bits/2) - 1
	}
	s.a = (s.a + v) % mod
	s.b = (s.b + s.a) % mod
}
func (s *hashesBSpecialState) Write(p []byte) (int, error) {
	for _, v := range p {
		if s.kind == "adler32" {
			s.add(uint64(v))
			continue
		}
		s.pending |= uint64(v) << uint(8*s.used)
		s.used++
		if s.used == s.word {
			s.add(s.pending)
			s.pending = 0
			s.used = 0
		}
	}
	return len(p), nil
}
func (s *hashesBSpecialState) String() string {
	c := *s
	if c.used > 0 {
		c.add(c.pending)
	}
	if c.kind == "adler32" {
		return fmt.Sprintf("%08x", c.b<<16|c.a)
	}
	return fmt.Sprintf("%0*x", c.bits/4, c.b<<uint(c.bits/2)|c.a)
}
