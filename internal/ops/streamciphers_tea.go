package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"strings"
)

func streamciphersTEABlock(b []byte, k [4]uint32, xtea, dec bool) {
	v0, v1 := binary.BigEndian.Uint32(b), binary.BigEndian.Uint32(b[4:])
	const delta uint32 = 0x9e3779b9
	var sum uint32
	if dec {
		sum = 0xc6ef3720
	}
	for i := 0; i < 32; i++ {
		if xtea {
			if dec {
				v1 -= ((v0<<4 ^ v0>>5) + v0) ^ (sum + k[(sum>>11)&3])
				sum -= delta
				v0 -= ((v1<<4 ^ v1>>5) + v1) ^ (sum + k[sum&3])
			} else {
				v0 += ((v1<<4 ^ v1>>5) + v1) ^ (sum + k[sum&3])
				sum += delta
				v1 += ((v0<<4 ^ v0>>5) + v0) ^ (sum + k[(sum>>11)&3])
			}
		} else {
			if dec {
				v1 -= ((v0 << 4) + k[2]) ^ (v0 + sum) ^ ((v0 >> 5) + k[3])
				v0 -= ((v1 << 4) + k[0]) ^ (v1 + sum) ^ ((v1 >> 5) + k[1])
				sum -= delta
			} else {
				sum += delta
				v0 += ((v1 << 4) + k[0]) ^ (v1 + sum) ^ ((v1 >> 5) + k[1])
				v1 += ((v0 << 4) + k[2]) ^ (v0 + sum) ^ ((v0 >> 5) + k[3])
			}
		}
	}
	binary.BigEndian.PutUint32(b, v0)
	binary.BigEndian.PutUint32(b[4:], v1)
}
func streamciphersRegisterTEA(r *engine.Registry) {
	for _, alg := range []string{"TEA", "XTEA"} {
		for _, dec := range []bool{false, true} {
			name := alg + " Encrypt"
			if dec {
				name = alg + " Decrypt"
			}
			runner := streamciphersRun(func(ctx context.Context, a []any, b []byte) ([]byte, error) {
				key, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
				if e != nil {
					return nil, e
				}
				if len(key) != 16 || len(b)%8 != 0 {
					return nil, fmt.Errorf("requires a 16-byte key and input in complete 8-byte blocks")
				}
				var k [4]uint32
				for i := range k {
					k[i] = binary.BigEndian.Uint32(key[i*4:])
				}
				for i := 0; i < len(b); i += 8 {
					if i%65536 == 0 {
						if e = ctx.Err(); e != nil {
							return nil, e
						}
					}
					streamciphersTEABlock(b[i:i+8], k, alg == "XTEA", dec)
				}
				return b, nil
			})
			register(r, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "Processes complete 8-byte blocks using ECB, a 16-byte key, and no padding.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{streamciphersToggle("Key", "Hex", []string{"Hex", "UTF8", "Latin1", "Base64"})}, Runner: runner})
		}
	}
}
