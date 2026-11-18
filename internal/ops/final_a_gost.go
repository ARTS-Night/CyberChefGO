package ops

import (
	"context"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
	"fmt"
	"math/bits"

	"cyberchefgo/internal/engine"
)

const finalAGOST89 = "GOST 28147 (1989)"
const finalAMagma = "GOST R 34.12 (Magma, 2015)"
const finalAKuz = "GOST R 34.12 (Kuznyechik, 2015)"

// finalADouble computes multiplication by x in GF(2^64), for CMAC.
func finalADouble(x [8]byte) (out [8]byte) {
	carry := x[0] >> 7
	for i := 0; i < 8; i++ {
		out[i] = x[i] << 1
		if i < 7 {
			out[i] |= x[i+1] >> 7
		}
	}
	if carry != 0 {
		out[7] ^= 0x1b
	}
	return
}

func finalAMagmaMAC(ctx context.Context, c cipher.Block, iv, data []byte) ([]byte, error) {
	var zero, l, state, last [8]byte
	c.Encrypt(l[:], zero[:])
	k1 := finalADouble(l)
	k2 := finalADouble(k1)
	copy(state[:], iv)
	n := (len(data) + 7) / 8
	if n == 0 {
		n = 1
	}
	for i := 0; i < n-1; i++ {
		if i%8192 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for j := 0; j < 8; j++ {
			state[j] ^= data[i*8+j]
		}
		c.Encrypt(state[:], state[:])
	}
	tail := data[(n-1)*8:]
	copy(last[:], tail)
	if len(tail) == 8 {
		for j := range last {
			last[j] ^= k1[j]
		}
	} else {
		last[len(tail)] = 0x80
		for j := range last {
			last[j] ^= k2[j]
		}
	}
	for j := range last {
		state[j] ^= last[j]
	}
	c.Encrypt(state[:], state[:])
	return state[:], nil
}

func finalAGOST89MAC(ctx context.Context, c *blockciphersGOST89, iv, data []byte) ([]byte, error) {
	var state [8]byte
	copy(state[:], iv)
	n := (len(data) + 7) / 8
	if n == 0 {
		n = 1
	}
	for i := 0; i < n; i++ {
		if i%8192 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		start := i * 8
		end := start + 8
		if end > len(data) {
			end = len(data)
		}
		for j, b := range data[start:end] {
			state[j] ^= b
		}
		a, b := binary.LittleEndian.Uint32(state[:]), binary.LittleEndian.Uint32(state[4:])
		for round := 0; round < 16; round++ {
			x := a + c.k[round]
			var y uint32
			for j := 0; j < 8; j++ {
				y |= uint32(c.s[j][(x>>uint(4*j))&15]) << uint(4*j)
			}
			a, b = b^bits.RotateLeft32(y, 11), a
		}
		binary.LittleEndian.PutUint32(state[:], a)
		binary.LittleEndian.PutUint32(state[4:], b)
	}
	return state[:], nil
}

func finalARegisterGOSTMAC(reg *engine.Registry, verify bool) {
	name := "GOST Sign"
	ingredients := []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("IV", "")}
	if verify {
		name = "GOST Verify"
		ingredients = append(ingredients, blockciphersToggle("MAC", ""))
	}
	ingredients = append(ingredients, blockciphersOption("Input type", "Raw", "Hex"))
	if !verify {
		ingredients = append(ingredients, blockciphersOption("Output type", "Hex", "Raw"))
	}
	ingredients = append(ingredients, engine.Ingredient{Name: "Algorithm", Type: "argSelector", Value: finalAGOST89, Options: []string{finalAGOST89, finalAMagma, finalAKuz}}, blockciphersOption("sBox", "E-TEST", "E-A", "E-B", "E-C", "E-D", "E-SC", "E-Z", "D-TEST", "D-A", "D-SC"))
	if !verify {
		ingredients = append(ingredients, engine.Ingredient{Name: "MAC length", Type: "number", Value: 32})
	}
	id := "GOST_Sign"
	if verify {
		id = "GOST_Verify"
	}
	register(reg, engine.Operation{ID: id, Name: name, Category: "Encryption / Encoding", Description: "Compute or verify a GOST 28147-89 MAC or Magma CMAC. Kuznyechik and SC S-boxes are unsupported; input is limited to 8 MiB.", Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: ingredients, Runner: blockciphersRunner(func(ctx context.Context, args []any, data []byte) ([]byte, error) {
		key, err := blockciphersBytes(args, 0, "")
		if err != nil {
			return nil, err
		}
		iv, err := blockciphersBytes(args, 1, "")
		if err != nil {
			return nil, err
		}
		if len(iv) != 0 && len(iv) != 8 {
			return nil, fmt.Errorf("IV must be empty or 8 bytes")
		}
		inputIndex := 2
		if verify {
			inputIndex = 3
		}
		data, err = blockciphersInput(data, engine.ArgString(args, inputIndex, "Raw"))
		if err != nil {
			return nil, err
		}
		var expected []byte
		length := engine.ArgInt(args, 6, 32)
		if verify {
			expected, err = blockciphersBytes(args, 2, "")
			if err != nil {
				return nil, err
			}
			length = len(expected) * 8
		}
		if length < 8 || length > 64 || length%8 != 0 {
			return nil, fmt.Errorf("MAC length must be a multiple of 8 between 8 and 64 bits")
		}
		alg := engine.ArgString(args, 4, finalAGOST89)
		var mac []byte
		switch alg {
		case finalAGOST89:
			var c *blockciphersGOST89
			c, err = blockciphersNewGOST89(key, engine.ArgString(args, 5, "E-TEST"))
			if err == nil {
				mac, err = finalAGOST89MAC(ctx, c, iv, data)
			}
		case finalAMagma:
			var c *blockciphersMagma
			c, err = blockciphersNewMagma(key)
			if err == nil {
				mac, err = finalAMagmaMAC(ctx, c, iv, data)
			}
		case finalAKuz:
			return nil, fmt.Errorf("Kuznyechik MAC is not supported")
		default:
			return nil, fmt.Errorf("unsupported GOST algorithm %q", alg)
		}
		if err != nil {
			return nil, err
		}
		mac = mac[:length/8]
		if verify {
			if subtle.ConstantTimeCompare(mac, expected) == 1 {
				return []byte("The signature matches"), nil
			}
			return []byte("The signature does not match"), nil
		}
		return blockciphersOutput(mac, engine.ArgString(args, 3, "Hex"))
	})})
}
