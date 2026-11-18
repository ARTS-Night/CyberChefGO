package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"
)

// SM4 substitution table, GB/T 32907-2016.
var blockciphersSM4S = [256]byte{
	0xd6, 0x90, 0xe9, 0xfe, 0xcc, 0xe1, 0x3d, 0xb7, 0x16, 0xb6, 0x14, 0xc2, 0x28, 0xfb, 0x2c, 0x05,
	0x2b, 0x67, 0x9a, 0x76, 0x2a, 0xbe, 0x04, 0xc3, 0xaa, 0x44, 0x13, 0x26, 0x49, 0x86, 0x06, 0x99,
	0x9c, 0x42, 0x50, 0xf4, 0x91, 0xef, 0x98, 0x7a, 0x33, 0x54, 0x0b, 0x43, 0xed, 0xcf, 0xac, 0x62,
	0xe4, 0xb3, 0x1c, 0xa9, 0xc9, 0x08, 0xe8, 0x95, 0x80, 0xdf, 0x94, 0xfa, 0x75, 0x8f, 0x3f, 0xa6,
	0x47, 0x07, 0xa7, 0xfc, 0xf3, 0x73, 0x17, 0xba, 0x83, 0x59, 0x3c, 0x19, 0xe6, 0x85, 0x4f, 0xa8,
	0x68, 0x6b, 0x81, 0xb2, 0x71, 0x64, 0xda, 0x8b, 0xf8, 0xeb, 0x0f, 0x4b, 0x70, 0x56, 0x9d, 0x35,
	0x1e, 0x24, 0x0e, 0x5e, 0x63, 0x58, 0xd1, 0xa2, 0x25, 0x22, 0x7c, 0x3b, 0x01, 0x21, 0x78, 0x87,
	0xd4, 0x00, 0x46, 0x57, 0x9f, 0xd3, 0x27, 0x52, 0x4c, 0x36, 0x02, 0xe7, 0xa0, 0xc4, 0xc8, 0x9e,
	0xea, 0xbf, 0x8a, 0xd2, 0x40, 0xc7, 0x38, 0xb5, 0xa3, 0xf7, 0xf2, 0xce, 0xf9, 0x61, 0x15, 0xa1,
	0xe0, 0xae, 0x5d, 0xa4, 0x9b, 0x34, 0x1a, 0x55, 0xad, 0x93, 0x32, 0x30, 0xf5, 0x8c, 0xb1, 0xe3,
	0x1d, 0xf6, 0xe2, 0x2e, 0x82, 0x66, 0xca, 0x60, 0xc0, 0x29, 0x23, 0xab, 0x0d, 0x53, 0x4e, 0x6f,
	0xd5, 0xdb, 0x37, 0x45, 0xde, 0xfd, 0x8e, 0x2f, 0x03, 0xff, 0x6a, 0x72, 0x6d, 0x6c, 0x5b, 0x51,
	0x8d, 0x1b, 0xaf, 0x92, 0xbb, 0xdd, 0xbc, 0x7f, 0x11, 0xd9, 0x5c, 0x41, 0x1f, 0x10, 0x5a, 0xd8,
	0x0a, 0xc1, 0x31, 0x88, 0xa5, 0xcd, 0x7b, 0xbd, 0x2d, 0x74, 0xd0, 0x12, 0xb8, 0xe5, 0xb4, 0xb0,
	0x89, 0x69, 0x97, 0x4a, 0x0c, 0x96, 0x77, 0x7e, 0x65, 0xb9, 0xf1, 0x09, 0xc5, 0x6e, 0xc6, 0x84,
	0x18, 0xf0, 0x7d, 0xec, 0x3a, 0xdc, 0x4d, 0x20, 0x79, 0xee, 0x5f, 0x3e, 0xd7, 0xcb, 0x39, 0x48}

func blockciphersSM4Tau(x uint32) uint32 {
	return uint32(blockciphersSM4S[byte(x>>24)])<<24 | uint32(blockciphersSM4S[byte(x>>16)])<<16 | uint32(blockciphersSM4S[byte(x>>8)])<<8 | uint32(blockciphersSM4S[byte(x)])
}

type blockciphersSM4 struct{ k [32]uint32 }

func blockciphersNewSM4(key []byte) (*blockciphersSM4, error) {
	if len(key) != 16 {
		return nil, fmt.Errorf("SM4 key must be 16 bytes")
	}
	fk := [4]uint32{0xa3b1bac6, 0x56aa3350, 0x677d9197, 0xb27022dc}
	var k [36]uint32
	for i := 0; i < 4; i++ {
		k[i] = binary.BigEndian.Uint32(key[i*4:]) ^ fk[i]
	}
	c := new(blockciphersSM4)
	for i := 0; i < 32; i++ {
		var ck uint32
		for j := 0; j < 4; j++ {
			ck = ck<<8 | uint32(byte((4*i+j)*7))
		}
		x := blockciphersSM4Tau(k[i+1] ^ k[i+2] ^ k[i+3] ^ ck)
		k[i+4] = k[i] ^ x ^ bits.RotateLeft32(x, 13) ^ bits.RotateLeft32(x, 23)
		c.k[i] = k[i+4]
	}
	return c, nil
}
func (*blockciphersSM4) BlockSize() int            { return 16 }
func (c *blockciphersSM4) Encrypt(dst, src []byte) { c.crypt(dst, src, false) }
func (c *blockciphersSM4) Decrypt(dst, src []byte) { c.crypt(dst, src, true) }
func (c *blockciphersSM4) crypt(dst, src []byte, dec bool) {
	var x [36]uint32
	for i := 0; i < 4; i++ {
		x[i] = binary.BigEndian.Uint32(src[i*4:])
	}
	for i := 0; i < 32; i++ {
		j := i
		if dec {
			j = 31 - i
		}
		v := blockciphersSM4Tau(x[i+1] ^ x[i+2] ^ x[i+3] ^ c.k[j])
		x[i+4] = x[i] ^ v ^ bits.RotateLeft32(v, 2) ^ bits.RotateLeft32(v, 10) ^ bits.RotateLeft32(v, 18) ^ bits.RotateLeft32(v, 24)
	}
	for i := 0; i < 4; i++ {
		binary.BigEndian.PutUint32(dst[i*4:], x[35-i])
	}
}
func blockciphersRegisterSM4(reg *engine.Registry, dec bool) {
	action := "Encrypt"
	if dec {
		action = "Decrypt"
	}
	name := "SM4 " + action
	modes := []string{"CBC", "CFB", "OFB", "CTR", "ECB"}
	if dec {
		modes = append(modes, "CBC/NoPadding", "ECB/NoPadding")
	}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "SM4 block cipher.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("IV", ""), blockciphersOption("Mode", modes...), blockciphersOption("Input", "Raw", "Hex"), blockciphersOption("Output", "Hex", "Raw")}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		c, e := blockciphersNewSM4(key)
		if e != nil {
			return nil, e
		}
		iv, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		mode := engine.ArgString(args, 2, "CBC")
		b, e = blockciphersInput(b, engine.ArgString(args, 3, "Raw"))
		if e != nil {
			return nil, e
		}
		if mode != "ECB" && mode != "ECB/NoPadding" && len(iv) != 16 {
			return nil, fmt.Errorf("IV must be 16 bytes")
		}
		if len(b) == 0 {
			return blockciphersOutput(b, engine.ArgString(args, 4, "Hex"))
		}
		// CyberChef increments only the low 32 bits of the CTR block.
		if mode == "CTR" {
			out := make([]byte, len(b))
			var counter, stream [16]byte
			copy(counter[:], iv)
			initial := binary.BigEndian.Uint32(counter[12:])
			for i := 0; i < len(b); i += 16 {
				if i%65536 == 0 {
					if e := ctx.Err(); e != nil {
						return nil, e
					}
				}
				binary.BigEndian.PutUint32(counter[12:], initial+uint32(i/16))
				c.Encrypt(stream[:], counter[:])
				for j := 0; j < 16 && i+j < len(b); j++ {
					out[i+j] = b[i+j] ^ stream[j]
				}
			}
			return blockciphersOutput(out, engine.ArgString(args, 4, "Hex"))
		}
		b, e = blockciphersApply(ctx, c, b, iv, strings.Split(mode, "/")[0], dec, !strings.HasSuffix(mode, "/NoPadding"))
		if e != nil {
			return nil, e
		}
		return blockciphersOutput(b, engine.ArgString(args, 4, "Hex"))
	})})
}
