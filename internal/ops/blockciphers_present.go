package ops

import (
	"context"
	"crypto/cipher"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"math/big"
	"strings"
)

var blockciphersPresentS = [16]byte{12, 5, 6, 11, 9, 0, 10, 13, 3, 14, 15, 8, 4, 7, 1, 2}

type blockciphersPresent struct{ keys [32]uint64 }

func blockciphersNewPresent(key []byte) (*blockciphersPresent, error) {
	if len(key) != 10 && len(key) != 16 {
		return nil, fmt.Errorf("PRESENT key must be 10 or 16 bytes")
	}
	n := uint(len(key) * 8)
	k := new(big.Int).SetBytes(key)
	mask := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), n), big.NewInt(1))
	c := new(blockciphersPresent)
	for r := 0; r < 32; r++ {
		c.keys[r] = new(big.Int).Rsh(new(big.Int).Set(k), n-64).Uint64()
		if r == 31 {
			break
		}
		k.Or(new(big.Int).And(new(big.Int).Lsh(new(big.Int).Set(k), 61), mask), new(big.Int).Rsh(new(big.Int).Set(k), n-61))
		for j := uint(0); j < 1+(n-80)/48; j++ {
			shift := n - 4 - 4*j
			v := new(big.Int).Rsh(new(big.Int).Set(k), shift).Uint64() & 15
			k.Xor(k, new(big.Int).Lsh(big.NewInt(int64(v^uint64(blockciphersPresentS[v]))), shift))
		}
		shift := uint(15)
		if n == 128 {
			shift = 62
		}
		k.Xor(k, new(big.Int).Lsh(big.NewInt(int64(r+1)), shift))
	}
	return c, nil
}
func (*blockciphersPresent) BlockSize() int { return 8 }
func (c *blockciphersPresent) Encrypt(dst, src []byte) {
	x := binary.BigEndian.Uint64(src)
	for r := 0; r < 31; r++ {
		x ^= c.keys[r]
		var y, z uint64
		for i := uint(0); i < 16; i++ {
			y |= uint64(blockciphersPresentS[(x>>(4*i))&15]) << (4 * i)
		}
		for i := uint(0); i < 64; i++ {
			j := i
			if i < 63 {
				j = i * 16 % 63
			}
			z |= ((y >> i) & 1) << j
		}
		x = z
	}
	binary.BigEndian.PutUint64(dst, x^c.keys[31])
}
func (c *blockciphersPresent) Decrypt(dst, src []byte) {
	x := binary.BigEndian.Uint64(src) ^ c.keys[31]
	var inv [16]byte
	for i, v := range blockciphersPresentS {
		inv[v] = byte(i)
	}
	for r := 30; r >= 0; r-- {
		var y, z uint64
		for i := uint(0); i < 64; i++ {
			j := i
			if i < 63 {
				j = i * 16 % 63
			}
			y |= ((x >> j) & 1) << i
		}
		for i := uint(0); i < 16; i++ {
			z |= uint64(inv[(y>>(4*i))&15]) << (4 * i)
		}
		x = z ^ c.keys[r]
	}
	binary.BigEndian.PutUint64(dst, x)
}
func blockciphersRegisterGeneric(reg *engine.Registry, name string, dec bool, newCipher func([]byte) (cipher.Block, error)) {
	action, inFmt, outFmt := "Encrypt", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Decrypt", "Hex", "Raw"
	}
	name += " " + action
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: name + " using PKCS#7 padding for CBC and ECB.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("IV", ""), blockciphersOption("Mode", "CBC", "CFB", "OFB", "CTR", "ECB"), blockciphersOption("Input", inFmt, outFmt), blockciphersOption("Output", outFmt, inFmt)}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		c, e := newCipher(key)
		if e != nil {
			return nil, e
		}
		iv, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		mode := engine.ArgString(args, 2, "CBC")
		if mode != "ECB" && len(iv) != c.BlockSize() {
			return nil, fmt.Errorf("IV must be %d bytes", c.BlockSize())
		}
		b, e = blockciphersInput(b, engine.ArgString(args, 3, inFmt))
		if e != nil {
			return nil, e
		}
		b, e = blockciphersApply(ctx, c, b, iv, mode, dec, true)
		if e != nil {
			return nil, e
		}
		return blockciphersOutput(b, engine.ArgString(args, 4, outFmt))
	})})
}
