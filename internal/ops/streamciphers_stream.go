package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"strconv"
	"strings"
)

func streamciphersCore(key, nonce []byte, counter uint64, rounds int, chacha, hsalsa bool) []byte {
	var s [16]uint32
	c := "expand 32-byte k"
	if len(key) == 16 {
		c = "expand 16-byte k"
	}
	var k [32]byte
	copy(k[:], key)
	if len(key) == 16 {
		copy(k[16:], key)
	}
	if chacha {
		for i := 0; i < 4; i++ {
			s[i] = binary.LittleEndian.Uint32([]byte(c)[4*i:])
		}
		for i := 0; i < 8; i++ {
			s[4+i] = binary.LittleEndian.Uint32(k[4*i:])
		}
		s[12] = uint32(counter)
		if len(nonce) == 8 {
			s[13] = uint32(counter >> 32)
			s[14] = binary.LittleEndian.Uint32(nonce)
			s[15] = binary.LittleEndian.Uint32(nonce[4:])
		} else {
			for i := 0; i < 3; i++ {
				s[13+i] = binary.LittleEndian.Uint32(nonce[4*i:])
			}
		}
	} else {
		for i, j := range []int{0, 5, 10, 15} {
			s[j] = binary.LittleEndian.Uint32([]byte(c)[4*i:])
		}
		for i := 0; i < 4; i++ {
			s[1+i] = binary.LittleEndian.Uint32(k[4*i:])
			s[11+i] = binary.LittleEndian.Uint32(k[16+4*i:])
		}
		s[6] = binary.LittleEndian.Uint32(nonce)
		s[7] = binary.LittleEndian.Uint32(nonce[4:])
		if hsalsa {
			s[8] = binary.LittleEndian.Uint32(nonce[8:])
			s[9] = binary.LittleEndian.Uint32(nonce[12:])
		} else {
			s[8] = uint32(counter)
			s[9] = uint32(counter >> 32)
		}
	}
	x := s
	for i := 0; i < rounds; i += 2 {
		if chacha {
			q := func(a, b, c, d int) {
				x[a] += x[b]
				x[d] = bits.RotateLeft32(x[d]^x[a], 16)
				x[c] += x[d]
				x[b] = bits.RotateLeft32(x[b]^x[c], 12)
				x[a] += x[b]
				x[d] = bits.RotateLeft32(x[d]^x[a], 8)
				x[c] += x[d]
				x[b] = bits.RotateLeft32(x[b]^x[c], 7)
			}
			q(0, 4, 8, 12)
			q(1, 5, 9, 13)
			q(2, 6, 10, 14)
			q(3, 7, 11, 15)
			q(0, 5, 10, 15)
			q(1, 6, 11, 12)
			q(2, 7, 8, 13)
			q(3, 4, 9, 14)
		} else {
			q := func(a, b, c, d int) {
				x[b] ^= bits.RotateLeft32(x[a]+x[d], 7)
				x[c] ^= bits.RotateLeft32(x[b]+x[a], 9)
				x[d] ^= bits.RotateLeft32(x[c]+x[b], 13)
				x[a] ^= bits.RotateLeft32(x[d]+x[c], 18)
			}
			q(0, 4, 8, 12)
			q(5, 9, 13, 1)
			q(10, 14, 2, 6)
			q(15, 3, 7, 11)
			q(0, 1, 2, 3)
			q(5, 6, 7, 4)
			q(10, 11, 8, 9)
			q(15, 12, 13, 14)
		}
	}
	if hsalsa {
		out := make([]byte, 32)
		for i, j := range []int{0, 5, 10, 15, 6, 7, 8, 9} {
			binary.LittleEndian.PutUint32(out[i*4:], x[j])
		}
		return out
	}
	out := make([]byte, 64)
	for i := range x {
		binary.LittleEndian.PutUint32(out[i*4:], x[i]+s[i])
	}
	return out
}
func streamciphersRegisterStreams(r *engine.Registry) {
	for _, name := range []string{"ChaCha", "Salsa20", "XSalsa20"} {
		streamciphersReg(r, name, []engine.Ingredient{streamciphersToggle("Key", "Hex", []string{"Hex", "UTF8", "Latin1", "Base64"}), streamciphersToggle("Nonce", "Hex", []string{"Hex", "UTF8", "Latin1", "Base64", "Integer"}), {Name: "Counter", Type: "number", Value: 0}, streamciphersOpt("Rounds", []string{"20", "12", "8"}), streamciphersOpt("Input", []string{"Hex", "Raw"}), streamciphersOpt("Output", []string{"Raw", "Hex"})}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			k, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
			if e != nil {
				return nil, e
			}
			if len(k) != 16 && len(k) != 32 {
				return nil, fmt.Errorf("key must be 16 or 32 bytes")
			}
			t := engine.ArgToggle(a, 1, "Hex", "")
			var nonce []byte
			if t.Option == "Integer" {
				v, e := strconv.ParseUint(t.String, 10, 64)
				if e != nil {
					return nil, e
				}
				size := 8
				if name == "ChaCha" {
					size = 12
				} else if name == "XSalsa20" {
					size = 24
				}
				nonce = make([]byte, size)
				binary.LittleEndian.PutUint64(nonce, v)
			} else {
				nonce, e = decodeToggleBytes(t)
				if e != nil {
					return nil, e
				}
			}
			if name == "ChaCha" && len(nonce) != 8 && len(nonce) != 12 || name == "Salsa20" && len(nonce) != 8 || name == "XSalsa20" && len(nonce) != 24 {
				return nil, fmt.Errorf("invalid nonce length")
			}
			rounds, e := strconv.Atoi(engine.ArgString(a, 3, "20"))
			if e != nil || (rounds != 8 && rounds != 12 && rounds != 20) {
				return nil, fmt.Errorf("invalid rounds")
			}
			counter := engine.ArgInt(a, 2, 0)
			if counter < 0 {
				return nil, fmt.Errorf("invalid counter")
			}
			if engine.ArgString(a, 4, "Hex") == "Hex" {
				b, e = hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
				if e != nil {
					return nil, e
				}
			}
			if name == "XSalsa20" {
				k = streamciphersCore(k, nonce[:16], 0, rounds, false, true)
				nonce = nonce[16:]
			}
			for i := 0; i < len(b); i += 64 {
				if e = ctx.Err(); e != nil {
					return nil, e
				}
				s := streamciphersCore(k, nonce, uint64(counter)+uint64(i/64), rounds, name == "ChaCha", false)
				for j := 0; j < 64 && i+j < len(b); j++ {
					b[i+j] ^= s[j]
				}
			}
			if engine.ArgString(a, 5, "Raw") == "Hex" {
				return []byte(hex.EncodeToString(b)), nil
			}
			return b, nil
		})
	}
}
