package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
)

func streamciphersXX(data, key []byte, dec bool) ([]byte, error) {
	if len(data) == 0 {
		return []byte{}, nil
	}
	if dec && (len(data) < 8 || len(data)%4 != 0) {
		return nil, fmt.Errorf("invalid ciphertext length")
	}
	n := (len(data) + 3) / 4
	if !dec {
		n++
	}
	v := make([]uint32, n)
	for i, x := range data {
		v[i/4] |= uint32(x) << uint((i%4)*8)
	}
	if !dec {
		v[n-1] = uint32(len(data))
	}
	var k [4]uint32
	for i, x := range key {
		if i >= 16 {
			break
		}
		k[i/4] |= uint32(x) << uint((i%4)*8)
	}
	mx := func(sum, y, z uint32, p int, e uint32) uint32 {
		return ((z>>5 ^ y<<2) + (y>>3 ^ z<<4)) ^ ((sum ^ y) + (k[(p&3)^int(e)] ^ z))
	}
	const delta uint32 = 0x9e3779b9
	q := 6 + 52/n
	if !dec {
		var sum uint32
		z := v[n-1]
		for i := 0; i < q; i++ {
			sum += delta
			e := sum >> 2 & 3
			for p := 0; p < n; p++ {
				y := v[(p+1)%n]
				v[p] += mx(sum, y, z, p, e)
				z = v[p]
			}
		}
	} else {
		sum := uint32(uint64(q) * uint64(delta))
		y := v[0]
		for i := 0; i < q; i++ {
			e := sum >> 2 & 3
			for p := n - 1; p >= 0; p-- {
				z := v[(p+n-1)%n]
				v[p] -= mx(sum, y, z, p, e)
				y = v[p]
			}
			sum -= delta
		}
	}
	out := make([]byte, n*4)
	for i, x := range v {
		binary.LittleEndian.PutUint32(out[i*4:], x)
	}
	if dec {
		l := int(v[n-1])
		if l < (n-1)*4-3 || l > (n-1)*4 {
			return nil, fmt.Errorf("invalid XXTEA key or ciphertext")
		}
		out = out[:l]
	}
	return out, nil
}
func streamciphersRegisterXXTEA(r *engine.Registry) {
	for _, dec := range []bool{false, true} {
		name := "XXTEA Encrypt"
		if dec {
			name = "XXTEA Decrypt"
		}
		streamciphersReg(r, name, []engine.Ingredient{streamciphersToggle("Key", "Hex", []string{"Hex", "UTF8", "Latin1", "Base64"})}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			k, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
			if e != nil {
				return nil, e
			}
			return streamciphersXX(b, k, dec)
		})
	}
}
