package ops

import (
	"encoding/binary"
	"fmt"
	"math/big"
	"sync"
)

// Blowfish uses the first 8336 hexadecimal digits of the fractional part of pi.
// Machin's formula computes these constants once, with 128 guard bits.
var blockciphersBlowfishInitial [1042]uint32
var blockciphersBlowfishOnce sync.Once

func blockciphersBlowfishPi() {
	const precision = 1042*32 + 128
	scale := new(big.Int).Lsh(big.NewInt(1), precision)
	atan := func(q int64) *big.Int {
		power := new(big.Int).Quo(new(big.Int).Set(scale), big.NewInt(q))
		sum := new(big.Int)
		term := new(big.Int)
		q2 := big.NewInt(q * q)
		for i := int64(0); power.Sign() != 0; i++ {
			term.Quo(power, big.NewInt(2*i+1))
			if i%2 == 0 {
				sum.Add(sum, term)
			} else {
				sum.Sub(sum, term)
			}
			power.Quo(power, q2)
		}
		return sum
	}
	p := new(big.Int).Lsh(atan(5), 4)
	p.Sub(p, new(big.Int).Lsh(atan(239), 2))
	p.Sub(p, new(big.Int).Mul(big.NewInt(3), scale))
	p.Rsh(p, 128)
	data := p.FillBytes(make([]byte, 1042*4))
	for i := range blockciphersBlowfishInitial {
		blockciphersBlowfishInitial[i] = binary.BigEndian.Uint32(data[4*i:])
	}
}

type blockciphersBlowfish struct {
	p [18]uint32
	s [4][256]uint32
}

func blockciphersNewBlowfish(key []byte) (*blockciphersBlowfish, error) {
	if len(key) < 4 || len(key) > 56 {
		return nil, fmt.Errorf("Blowfish key must be 4 to 56 bytes")
	}
	blockciphersBlowfishOnce.Do(blockciphersBlowfishPi)
	c := new(blockciphersBlowfish)
	copy(c.p[:], blockciphersBlowfishInitial[:18])
	for i := 0; i < 4; i++ {
		copy(c.s[i][:], blockciphersBlowfishInitial[18+i*256:18+(i+1)*256])
	}
	j := 0
	for i := range c.p {
		var v uint32
		for k := 0; k < 4; k++ {
			v = v<<8 | uint32(key[j])
			j = (j + 1) % len(key)
		}
		c.p[i] ^= v
	}
	var l, r uint32
	for i := 0; i < 18; i += 2 {
		l, r = c.encrypt(l, r)
		c.p[i], c.p[i+1] = l, r
	}
	for i := 0; i < 4; i++ {
		for j := 0; j < 256; j += 2 {
			l, r = c.encrypt(l, r)
			c.s[i][j], c.s[i][j+1] = l, r
		}
	}
	return c, nil
}
func (c *blockciphersBlowfish) f(x uint32) uint32 {
	return ((c.s[0][byte(x>>24)] + c.s[1][byte(x>>16)]) ^ c.s[2][byte(x>>8)]) + c.s[3][byte(x)]
}
func (c *blockciphersBlowfish) encrypt(l, r uint32) (uint32, uint32) {
	for i := 0; i < 16; i++ {
		l ^= c.p[i]
		r ^= c.f(l)
		l, r = r, l
	}
	l, r = r, l
	r ^= c.p[16]
	l ^= c.p[17]
	return l, r
}
func (c *blockciphersBlowfish) decrypt(l, r uint32) (uint32, uint32) {
	for i := 17; i > 1; i-- {
		l ^= c.p[i]
		r ^= c.f(l)
		l, r = r, l
	}
	l, r = r, l
	r ^= c.p[1]
	l ^= c.p[0]
	return l, r
}
func (*blockciphersBlowfish) BlockSize() int { return 8 }
func (c *blockciphersBlowfish) Encrypt(dst, src []byte) {
	l, r := c.encrypt(binary.BigEndian.Uint32(src), binary.BigEndian.Uint32(src[4:]))
	binary.BigEndian.PutUint32(dst, l)
	binary.BigEndian.PutUint32(dst[4:], r)
}
func (c *blockciphersBlowfish) Decrypt(dst, src []byte) {
	l, r := c.decrypt(binary.BigEndian.Uint32(src), binary.BigEndian.Uint32(src[4:]))
	binary.BigEndian.PutUint32(dst, l)
	binary.BigEndian.PutUint32(dst[4:], r)
}
