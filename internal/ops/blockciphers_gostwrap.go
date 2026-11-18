package ops

import (
	"context"
	"crypto/cipher"
	"crypto/subtle"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"
)

func blockciphersGOSTMac(c *blockciphersGOST89, ukm, data []byte) []byte {
	var state [8]byte
	copy(state[:], ukm)
	for pos := 0; pos < len(data); pos += 8 {
		for j := 0; j < 8; j++ {
			state[j] ^= data[pos+j]
		}
		a, b := binary.LittleEndian.Uint32(state[:]), binary.LittleEndian.Uint32(state[4:])
		for i := 0; i < 16; i++ {
			x := a + c.k[i]
			var y uint32
			for n := 0; n < 8; n++ {
				y |= uint32(c.s[n][(x>>uint(4*n))&15]) << uint(4*n)
			}
			a, b = b^bits.RotateLeft32(y, 11), a
		}
		binary.LittleEndian.PutUint32(state[:], a)
		binary.LittleEndian.PutUint32(state[4:], b)
	}
	return state[:4]
}
func blockciphersGOSTWrap(key, ukm, data []byte, sbox, method string, dec bool) ([]byte, error) {
	if len(key) != 32 || len(ukm) != 8 {
		return nil, fmt.Errorf("key must be 32 bytes and UKM must be 8 bytes")
	}
	if (!dec && len(data) != 32) || (dec && len(data) != 36) {
		return nil, fmt.Errorf("invalid wrapped or unwrapped key length")
	}
	key = append([]byte(nil), key...)
	if method == "CP" {
		for i := 0; i < 8; i++ {
			var a, b uint32
			for j := 0; j < 8; j++ {
				v := binary.LittleEndian.Uint32(key[4*j:])
				if ukm[i]&(1<<uint(j)) != 0 {
					a += v
				} else {
					b += v
				}
			}
			iv := make([]byte, 8)
			binary.LittleEndian.PutUint32(iv, a)
			binary.LittleEndian.PutUint32(iv[4:], b)
			c, e := blockciphersNewGOST89(key, sbox)
			if e != nil {
				return nil, e
			}
			cipher.NewCFBEncrypter(c, iv).XORKeyStream(key, key)
		}
	} else if method != "NO" {
		return nil, fmt.Errorf("unsupported key wrapping %q", method)
	}
	c, e := blockciphersNewGOST89(key, sbox)
	if e != nil {
		return nil, e
	}
	out := make([]byte, 32)
	for i := 0; i < 32; i += 8 {
		if dec {
			c.Decrypt(out[i:], data[i:])
		} else {
			c.Encrypt(out[i:], data[i:])
		}
	}
	msg := data
	if dec {
		msg = out
	}
	mac := blockciphersGOSTMac(c, ukm, msg[:32])
	if dec {
		if subtle.ConstantTimeCompare(mac, data[32:]) != 1 {
			return nil, fmt.Errorf("GOST key wrap authentication failed")
		}
		return out, nil
	}
	return append(out, mac...), nil
}
func blockciphersRegisterGOSTWrap(reg *engine.Registry, dec bool) {
	action, inFmt, outFmt := "Wrap", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Unwrap", "Hex", "Raw"
	}
	name := "GOST Key " + action
	algs := []string{"GOST 28147 (1989)", "GOST R 34.12 (Magma, 2015)", "GOST R 34.12 (Kuznyechik, 2015)"}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "GOST 28147-89 and CryptoPro key wrapping; UKM is supplied separately. SC and 2015 algorithms are unsupported.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("User Key Material", ""), blockciphersOption("Input type", inFmt, outFmt), blockciphersOption("Output type", outFmt, inFmt), {Name: "Algorithm", Type: "argSelector", Value: algs[0], Options: algs}, blockciphersOption("sBox", "E-TEST", "E-A", "E-B", "E-C", "E-D", "E-SC", "E-Z", "D-TEST", "D-A", "D-SC"), blockciphersOption("Key wrapping", "NO", "CP", "SC")}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		if engine.ArgString(args, 4, algs[0]) != algs[0] {
			return nil, fmt.Errorf("only GOST 28147-89 key wrapping is supported")
		}
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		ukm, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		b, e = blockciphersInput(b, engine.ArgString(args, 2, inFmt))
		if e != nil {
			return nil, e
		}
		b, e = blockciphersGOSTWrap(key, ukm, b, engine.ArgString(args, 5, "E-TEST"), engine.ArgString(args, 6, "NO"), dec)
		if e != nil {
			return nil, e
		}
		return blockciphersOutput(b, engine.ArgString(args, 3, outFmt))
	})})
}
