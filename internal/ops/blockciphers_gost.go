package ops

import (
	"context"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"

	"cyberchefgo/internal/engine"
)

// Magma substitutions and round function from RFC 8891, sections 4 and 5.
var blockciphersMagmaS = [8][16]byte{
	{12, 4, 6, 2, 10, 5, 11, 9, 14, 8, 13, 7, 0, 3, 15, 1},
	{6, 8, 2, 3, 9, 10, 5, 12, 1, 14, 4, 7, 11, 13, 0, 15},
	{11, 3, 5, 8, 2, 15, 10, 13, 14, 1, 7, 4, 12, 9, 6, 0},
	{12, 8, 2, 1, 13, 4, 15, 6, 7, 0, 10, 5, 3, 14, 9, 11},
	{7, 15, 5, 10, 8, 1, 6, 13, 0, 9, 3, 14, 11, 4, 2, 12},
	{5, 13, 15, 6, 9, 2, 12, 10, 11, 7, 8, 1, 4, 3, 14, 0},
	{8, 14, 2, 5, 6, 9, 1, 12, 15, 4, 11, 0, 13, 10, 3, 7},
	{1, 7, 14, 13, 0, 5, 8, 3, 4, 15, 10, 6, 9, 12, 11, 2},
}

type blockciphersMagma struct{ k [32]uint32 }

func blockciphersNewMagma(key []byte) (*blockciphersMagma, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("Magma key must be 32 bytes")
	}
	c := new(blockciphersMagma)
	for i := 0; i < 32; i++ {
		j := i % 8
		if i >= 24 {
			j = 7 - j
		}
		c.k[i] = binary.BigEndian.Uint32(key[j*4:])
	}
	return c, nil
}
func (*blockciphersMagma) BlockSize() int            { return 8 }
func (c *blockciphersMagma) Encrypt(dst, src []byte) { c.crypt(dst, src, false) }
func (c *blockciphersMagma) Decrypt(dst, src []byte) { c.crypt(dst, src, true) }
func (c *blockciphersMagma) crypt(dst, src []byte, dec bool) {
	a, b := binary.BigEndian.Uint32(src), binary.BigEndian.Uint32(src[4:])
	for i := 0; i < 32; i++ {
		j := i
		if dec {
			j = 31 - i
		}
		x := b + c.k[j]
		var y uint32
		for n := 0; n < 8; n++ {
			y |= uint32(blockciphersMagmaS[n][(x>>uint(4*n))&15]) << uint(4*n)
		}
		a, b = b, a^bits.RotateLeft32(y, 11)
	}
	binary.BigEndian.PutUint32(dst, b)
	binary.BigEndian.PutUint32(dst[4:], a)
}
func blockciphersRegisterGOST(reg *engine.Registry, dec bool) {
	action, inFmt, outFmt := "Encrypt", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Decrypt", "Hex", "Raw"
	}
	name := "GOST " + action
	algorithms := []string{"GOST 28147 (1989)", "GOST R 34.12 (Magma, 2015)", "GOST R 34.12 (Kuznyechik, 2015)"}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "Magma ECB without padding only; other GOST algorithms, modes, and padding are not supported.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{
		blockciphersToggle("Key", ""), blockciphersToggle("IV", ""), blockciphersOption("Input type", inFmt, outFmt), blockciphersOption("Output type", outFmt, inFmt),
		{Name: "Algorithm", Type: "argSelector", Value: algorithms[0], Options: algorithms},
		blockciphersOption("sBox", "E-TEST", "E-A", "E-B", "E-C", "E-D", "E-SC", "E-Z", "D-TEST", "D-A", "D-SC"),
		blockciphersOption("Block mode", "ECB", "CFB", "OFB", "CTR", "CBC"), blockciphersOption("Key meshing mode", "NO", "CP"), blockciphersOption("Padding", "NO", "PKCS5", "ZERO", "RANDOM", "BIT"),
	}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		if engine.ArgString(args, 4, algorithms[0]) != algorithms[1] || engine.ArgString(args, 6, "ECB") != "ECB" || engine.ArgString(args, 7, "NO") != "NO" || engine.ArgString(args, 8, "NO") != "NO" {
			return nil, fmt.Errorf("only Magma ECB without key meshing or padding is supported")
		}
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		c, e := blockciphersNewMagma(key)
		if e != nil {
			return nil, e
		}
		b, e = blockciphersInput(b, engine.ArgString(args, 2, inFmt))
		if e != nil {
			return nil, e
		}
		if len(b)%8 != 0 {
			return nil, fmt.Errorf("input length must be a multiple of 8")
		}
		out := make([]byte, len(b))
		for i := 0; i < len(b); i += 8 {
			if i%65536 == 0 {
				if e = ctx.Err(); e != nil {
					return nil, e
				}
			}
			if dec {
				c.Decrypt(out[i:], b[i:])
			} else {
				c.Encrypt(out[i:], b[i:])
			}
		}
		return blockciphersOutput(out, engine.ArgString(args, 3, outFmt))
	})})
}
