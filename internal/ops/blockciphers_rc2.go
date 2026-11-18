package ops

import (
	"context"
	"crypto/cipher"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"
)

// RFC 2268's PI permutation.
var blockciphersRC2Pi = [256]byte{
	0xd9, 0x78, 0xf9, 0xc4, 0x19, 0xdd, 0xb5, 0xed, 0x28, 0xe9, 0xfd, 0x79, 0x4a, 0xa0, 0xd8, 0x9d,
	0xc6, 0x7e, 0x37, 0x83, 0x2b, 0x76, 0x53, 0x8e, 0x62, 0x4c, 0x64, 0x88, 0x44, 0x8b, 0xfb, 0xa2,
	0x17, 0x9a, 0x59, 0xf5, 0x87, 0xb3, 0x4f, 0x13, 0x61, 0x45, 0x6d, 0x8d, 0x09, 0x81, 0x7d, 0x32,
	0xbd, 0x8f, 0x40, 0xeb, 0x86, 0xb7, 0x7b, 0x0b, 0xf0, 0x95, 0x21, 0x22, 0x5c, 0x6b, 0x4e, 0x82,
	0x54, 0xd6, 0x65, 0x93, 0xce, 0x60, 0xb2, 0x1c, 0x73, 0x56, 0xc0, 0x14, 0xa7, 0x8c, 0xf1, 0xdc,
	0x12, 0x75, 0xca, 0x1f, 0x3b, 0xbe, 0xe4, 0xd1, 0x42, 0x3d, 0xd4, 0x30, 0xa3, 0x3c, 0xb6, 0x26,
	0x6f, 0xbf, 0x0e, 0xda, 0x46, 0x69, 0x07, 0x57, 0x27, 0xf2, 0x1d, 0x9b, 0xbc, 0x94, 0x43, 0x03,
	0xf8, 0x11, 0xc7, 0xf6, 0x90, 0xef, 0x3e, 0xe7, 0x06, 0xc3, 0xd5, 0x2f, 0xc8, 0x66, 0x1e, 0xd7,
	0x08, 0xe8, 0xea, 0xde, 0x80, 0x52, 0xee, 0xf7, 0x84, 0xaa, 0x72, 0xac, 0x35, 0x4d, 0x6a, 0x2a,
	0x96, 0x1a, 0xd2, 0x71, 0x5a, 0x15, 0x49, 0x74, 0x4b, 0x9f, 0xd0, 0x5e, 0x04, 0x18, 0xa4, 0xec,
	0xc2, 0xe0, 0x41, 0x6e, 0x0f, 0x51, 0xcb, 0xcc, 0x24, 0x91, 0xaf, 0x50, 0xa1, 0xf4, 0x70, 0x39,
	0x99, 0x7c, 0x3a, 0x85, 0x23, 0xb8, 0xb4, 0x7a, 0xfc, 0x02, 0x36, 0x5b, 0x25, 0x55, 0x97, 0x31,
	0x2d, 0x5d, 0xfa, 0x98, 0xe3, 0x8a, 0x92, 0xae, 0x05, 0xdf, 0x29, 0x10, 0x67, 0x6c, 0xba, 0xc9,
	0xd3, 0x00, 0xe6, 0xcf, 0xe1, 0x9e, 0xa8, 0x2c, 0x63, 0x16, 0x01, 0x3f, 0x58, 0xe2, 0x89, 0xa9,
	0x0d, 0x38, 0x34, 0x1b, 0xab, 0x33, 0xff, 0xb0, 0xbb, 0x48, 0x0c, 0x5f, 0xb9, 0xb1, 0xcd, 0x2e,
	0xc5, 0xf3, 0xdb, 0x47, 0xe5, 0xa5, 0x9c, 0x77, 0x0a, 0xa6, 0x20, 0x68, 0xfe, 0x7f, 0xc1, 0xad}

type blockciphersRC2 struct{ k [64]uint16 }

func blockciphersNewRC2(key []byte, effective int) (*blockciphersRC2, error) {
	if len(key) < 1 || len(key) > 128 || effective < 1 || effective > 1024 {
		return nil, fmt.Errorf("invalid RC2 key or effective key length")
	}
	var l [128]byte
	copy(l[:], key)
	for i := len(key); i < 128; i++ {
		l[i] = blockciphersRC2Pi[byte(int(l[i-1])+int(l[i-len(key)]))]
	}
	n := (effective + 7) / 8
	l[128-n] = blockciphersRC2Pi[l[128-n]&byte(255>>(8*n-effective))]
	for i := 127 - n; i >= 0; i-- {
		l[i] = blockciphersRC2Pi[l[i+1]^l[i+n]]
	}
	c := new(blockciphersRC2)
	for i := range c.k {
		c.k[i] = binary.LittleEndian.Uint16(l[2*i:])
	}
	return c, nil
}
func (*blockciphersRC2) BlockSize() int            { return 8 }
func (c *blockciphersRC2) Encrypt(dst, src []byte) { c.crypt(dst, src, false) }
func (c *blockciphersRC2) Decrypt(dst, src []byte) { c.crypt(dst, src, true) }
func (c *blockciphersRC2) crypt(dst, src []byte, dec bool) {
	var r [4]uint16
	for i := range r {
		r[i] = binary.LittleEndian.Uint16(src[2*i:])
	}
	rot := [4]int{1, 2, 3, 5}
	j := 0
	if dec {
		j = 63
	}
	for round := 0; round < 16; round++ {
		if !dec {
			for i := 0; i < 4; i++ {
				r[i] = bits.RotateLeft16(r[i]+c.k[j]+(r[(i+3)%4]&r[(i+2)%4])+(^r[(i+3)%4]&r[(i+1)%4]), rot[i])
				j++
			}
			if round == 4 || round == 10 {
				for i := 0; i < 4; i++ {
					r[i] += c.k[r[(i+3)%4]&63]
				}
			}
		} else {
			if round == 5 || round == 11 {
				for i := 3; i >= 0; i-- {
					r[i] -= c.k[r[(i+3)%4]&63]
				}
			}
			for i := 3; i >= 0; i-- {
				r[i] = bits.RotateLeft16(r[i], -rot[i]) - c.k[j] - (r[(i+3)%4] & r[(i+2)%4]) - (^r[(i+3)%4] & r[(i+1)%4])
				j--
			}
		}
	}
	for i := range r {
		binary.LittleEndian.PutUint16(dst[2*i:], r[i])
	}
}

func blockciphersApply(ctx context.Context, c cipher.Block, b, iv []byte, mode string, dec, pad bool) ([]byte, error) {
	size := c.BlockSize()
	if mode != "ECB" && len(iv) != size {
		return nil, fmt.Errorf("IV must be %d bytes", size)
	}
	switch mode {
	case "ECB", "CBC":
		if !dec && pad {
			n := size - len(b)%size
			for i := 0; i < n; i++ {
				b = append(b, byte(n))
			}
		}
		if len(b)%size != 0 || (dec && pad && len(b) == 0) {
			return nil, fmt.Errorf("invalid block length")
		}
		out := make([]byte, len(b))
		var chain cipher.BlockMode
		if mode == "CBC" {
			if dec {
				chain = cipher.NewCBCDecrypter(c, iv)
			} else {
				chain = cipher.NewCBCEncrypter(c, iv)
			}
		}
		for i := 0; i < len(b); i += size {
			if i%65536 == 0 {
				if e := ctx.Err(); e != nil {
					return nil, e
				}
			}
			if mode == "CBC" {
				chain.CryptBlocks(out[i:i+size], b[i:i+size])
			} else if dec {
				c.Decrypt(out[i:], b[i:])
			} else {
				c.Encrypt(out[i:], b[i:])
			}
		}
		if dec && pad {
			n := int(out[len(out)-1])
			if n == 0 || n > size {
				return nil, fmt.Errorf("invalid padding")
			}
			for _, x := range out[len(out)-n:] {
				if int(x) != n {
					return nil, fmt.Errorf("invalid padding")
				}
			}
			out = out[:len(out)-n]
		}
		return out, nil
	case "CFB", "CTR", "OFB":
		var s cipher.Stream
		switch mode {
		case "CFB":
			if dec {
				s = cipher.NewCFBDecrypter(c, iv)
			} else {
				s = cipher.NewCFBEncrypter(c, iv)
			}
		case "CTR":
			s = cipher.NewCTR(c, iv)
		case "OFB":
			s = cipher.NewOFB(c, iv)
		}
		out := make([]byte, len(b))
		for i := 0; i < len(b); {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
			end := i + 65536
			if end > len(b) {
				end = len(b)
			}
			s.XORKeyStream(out[i:end], b[i:end])
			i = end
		}
		return out, nil
	default:
		return nil, fmt.Errorf("invalid mode %q", mode)
	}
}
func blockciphersRegisterRC2(reg *engine.Registry, dec bool) {
	action, inFmt, outFmt := "Encrypt", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Decrypt", "Hex", "Raw"
	}
	name := "RC2 " + action
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "RC2 with ECB or CBC and PKCS padding.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("IV", ""), blockciphersOption("Input", inFmt, outFmt), blockciphersOption("Output", outFmt, inFmt)}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		c, e := blockciphersNewRC2(key, 128)
		if e != nil {
			return nil, e
		}
		iv, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		mode := "CBC"
		if len(iv) == 0 {
			mode = "ECB"
		}
		b, e = blockciphersInput(b, engine.ArgString(args, 2, inFmt))
		if e != nil {
			return nil, e
		}
		b, e = blockciphersApply(ctx, c, b, iv, mode, dec, true)
		if e != nil {
			return nil, e
		}
		return blockciphersOutput(b, engine.ArgString(args, 3, outFmt))
	})})
}
