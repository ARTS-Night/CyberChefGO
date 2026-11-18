package ops

import (
	"context"
	"crypto/rand"
	"cyberchefgo/internal/engine"
	"fmt"
	"math/big"
	"math/bits"
	"strings"
)

// RC6 parameters P and Q are derived from e and the golden ratio; the
// 256-bit values and vectors are in draft-krovetz-rc6-rc5-vectors-00.
const blockciphersRC6P = "b7e151628aed2a6abf7158809cf4f3c762e7160f38b4da56a784d9045190cfef"
const blockciphersRC6Q = "9e3779b97f4a7c15f39cc0605cedc8341082276bf3a27251f86c6a11d0c18e95"

type blockciphersRC6 struct {
	w, rounds, lg int
	mask          *big.Int
	key           []*big.Int
}

func (c *blockciphersRC6) norm(x *big.Int) *big.Int   { return new(big.Int).And(x, c.mask) }
func (c *blockciphersRC6) add(x, y *big.Int) *big.Int { return c.norm(new(big.Int).Add(x, y)) }
func (c *blockciphersRC6) sub(x, y *big.Int) *big.Int { return c.norm(new(big.Int).Sub(x, y)) }
func (c *blockciphersRC6) rot(x, n *big.Int, right bool) *big.Int {
	shift := int(n.Uint64()&uint64((1<<c.lg)-1)) % c.w
	if right && shift != 0 {
		shift = c.w - shift
	}
	a := new(big.Int).Lsh(x, uint(shift))
	b := new(big.Int).Rsh(x, uint(c.w-shift))
	return c.norm(a.Or(a, b))
}
func (c *blockciphersRC6) nonlinear(x *big.Int) *big.Int {
	v := new(big.Int).Lsh(x, 1)
	v.Add(v, big.NewInt(1))
	v.Mul(v, x)
	return c.rot(c.norm(v), big.NewInt(int64(c.lg)), false)
}
func blockciphersNewRC6(key []byte, w, rounds int) (*blockciphersRC6, error) {
	if w < 8 || w > 256 || w%8 != 0 || rounds < 1 || rounds > 255 {
		return nil, fmt.Errorf("invalid RC6 word size or rounds")
	}
	if len(key) > 255 {
		return nil, fmt.Errorf("RC6 key exceeds 255 bytes")
	}
	c := &blockciphersRC6{w: w, rounds: rounds, lg: bits.Len(uint(w)) - 1, mask: new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), uint(w)), big.NewInt(1))}
	p, _ := new(big.Int).SetString(blockciphersRC6P, 16)
	q, _ := new(big.Int).SetString(blockciphersRC6Q, 16)
	p.Rsh(p, uint(256-w))
	q.Rsh(q, uint(256-w))
	p.SetBit(p, 0, 1)
	q.SetBit(q, 0, 1)
	c.key = make([]*big.Int, 2*rounds+4)
	c.key[0] = p
	for i := 1; i < len(c.key); i++ {
		c.key[i] = c.add(c.key[i-1], q)
	}
	n := (len(key) + w/8 - 1) / (w / 8)
	if n == 0 {
		n = 1
	}
	l := make([]*big.Int, n)
	for i := range l {
		l[i] = new(big.Int)
	}
	for i, v := range key {
		part := new(big.Int).Lsh(big.NewInt(int64(v)), uint((i%(w/8))*8))
		l[i/(w/8)].Or(l[i/(w/8)], part)
	}
	a, b := new(big.Int), new(big.Int)
	count := len(c.key)
	if n > count {
		count = n
	}
	for i := 0; i < 3*count; i++ {
		j, k := i%len(c.key), i%n
		a = c.rot(c.add(c.add(c.key[j], a), b), big.NewInt(3), false)
		c.key[j] = a
		b = c.rot(c.add(c.add(l[k], a), b), new(big.Int).Add(a, b), false)
		l[k] = b
	}
	return c, nil
}
func (c *blockciphersRC6) BlockSize() int          { return c.w / 2 }
func (c *blockciphersRC6) Encrypt(dst, src []byte) { c.crypt(dst, src, false) }
func (c *blockciphersRC6) Decrypt(dst, src []byte) { c.crypt(dst, src, true) }
func (c *blockciphersRC6) crypt(dst, src []byte, dec bool) {
	sz := c.w / 8
	var v [4]*big.Int
	for i := 0; i < 4; i++ {
		tmp := make([]byte, sz)
		for j := range tmp {
			tmp[sz-1-j] = src[i*sz+j]
		}
		v[i] = new(big.Int).SetBytes(tmp)
	}
	a, b, d, e := v[0], v[1], v[2], v[3]
	if !dec {
		b = c.add(b, c.key[0])
		e = c.add(e, c.key[1])
		for i := 1; i <= c.rounds; i++ {
			t, u := c.nonlinear(b), c.nonlinear(e)
			a = c.add(c.rot(new(big.Int).Xor(a, t), u, false), c.key[2*i])
			d = c.add(c.rot(new(big.Int).Xor(d, u), t, false), c.key[2*i+1])
			a, b, d, e = b, d, e, a
		}
		a = c.add(a, c.key[2*c.rounds+2])
		d = c.add(d, c.key[2*c.rounds+3])
	} else {
		d = c.sub(d, c.key[2*c.rounds+3])
		a = c.sub(a, c.key[2*c.rounds+2])
		for i := c.rounds; i >= 1; i-- {
			a, b, d, e = e, a, b, d
			t, u := c.nonlinear(b), c.nonlinear(e)
			d = new(big.Int).Xor(c.rot(c.sub(d, c.key[2*i+1]), t, true), u)
			a = new(big.Int).Xor(c.rot(c.sub(a, c.key[2*i]), u, true), t)
		}
		e = c.sub(e, c.key[1])
		b = c.sub(b, c.key[0])
	}
	v = [4]*big.Int{a, b, d, e}
	for i, x := range v {
		tmp := x.FillBytes(make([]byte, sz))
		for j := range tmp {
			dst[i*sz+j] = tmp[sz-1-j]
		}
	}
}
func blockciphersRegisterRC6(reg *engine.Registry, dec bool) {
	action, inFmt, outFmt := "Encrypt", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Decrypt", "Hex", "Raw"
	}
	name := "RC6 " + action
	ing := []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("IV", ""), blockciphersOption("Mode", "CBC", "CFB", "OFB", "CTR", "ECB"), blockciphersOption("Input", inFmt, outFmt), blockciphersOption("Output", outFmt, inFmt), blockciphersOption("Padding", "PKCS5", "NO", "ZERO", "RANDOM", "BIT"), {Name: "Word Size", Type: "number", Value: 32, Min: floatPtr(8), Max: floatPtr(256)}, {Name: "Rounds", Type: "number", Value: 20, Min: floatPtr(1), Max: floatPtr(255)}}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "RC6 with configurable word size and rounds.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ing, Runner: blockciphersRC6Runner(dec, inFmt, outFmt, blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		c, e := blockciphersNewRC6(key, engine.ArgInt(args, 6, 32), engine.ArgInt(args, 7, 20))
		if e != nil {
			return nil, e
		}
		iv, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		if len(iv) == 0 {
			iv = make([]byte, c.BlockSize())
		}
		mode := engine.ArgString(args, 2, "CBC")
		padding := engine.ArgString(args, 5, "PKCS5")
		b, e = blockciphersInput(b, engine.ArgString(args, 3, inFmt))
		if e != nil {
			return nil, e
		}
		if len(b) == 0 {
			return blockciphersOutput(b, engine.ArgString(args, 4, outFmt))
		}
		blockMode := mode == "ECB" || mode == "CBC"
		if blockMode && !dec {
			n := c.BlockSize() - len(b)%c.BlockSize()
			if n == c.BlockSize() && padding != "PKCS5" {
				n = 0
			}
			switch padding {
			case "NO":
				if n != 0 {
					return nil, fmt.Errorf("unaligned input")
				}
			case "PKCS5":
				for i := 0; i < n; i++ {
					b = append(b, byte(n))
				}
			case "ZERO":
				b = append(b, make([]byte, n)...)
			case "BIT":
				if n > 0 {
					b = append(b, 0x80)
					b = append(b, make([]byte, n-1)...)
				}
			case "RANDOM":
				p := make([]byte, n)
				if _, e = rand.Read(p); e != nil {
					return nil, e
				}
				b = append(b, p...)
			default:
				return nil, fmt.Errorf("unknown padding")
			}
		}
		b, e = blockciphersApply(ctx, c, b, iv, mode, dec, false)
		if e != nil {
			return nil, e
		}
		if blockMode && dec {
			switch padding {
			case "NO", "ZERO", "RANDOM":
			case "PKCS5":
				n := int(b[len(b)-1])
				if n == 0 || n > c.BlockSize() {
					return nil, fmt.Errorf("invalid padding")
				}
				for _, v := range b[len(b)-n:] {
					if int(v) != n {
						return nil, fmt.Errorf("invalid padding")
					}
				}
				b = b[:len(b)-n]
			case "BIT":
				i := len(b) - 1
				for i >= 0 && b[i] == 0 {
					i--
				}
				if i < 0 || b[i] != 0x80 {
					return nil, fmt.Errorf("invalid padding")
				}
				b = b[:i]
			default:
				return nil, fmt.Errorf("unknown padding")
			}
		}
		return blockciphersOutput(b, engine.ArgString(args, 4, outFmt))
	}))})
}
