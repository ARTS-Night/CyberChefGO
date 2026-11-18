package ops

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"fmt"
	"math/bits"
)

func streamciphersPBKDF2Once(password, salt []byte, n int) []byte {
	out := make([]byte, 0, n)
	var counter [4]byte
	for i := uint32(1); len(out) < n; i++ {
		binary.BigEndian.PutUint32(counter[:], i)
		h := hmac.New(sha256.New, password)
		h.Write(salt)
		h.Write(counter[:])
		out = append(out, h.Sum(nil)...)
	}
	return out[:n]
}
func streamciphersSalsa8(b []byte) {
	var x [16]uint32
	for i := range x {
		x[i] = binary.LittleEndian.Uint32(b[i*4:])
	}
	orig := x
	for i := 0; i < 8; i += 2 {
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
	for i := range x {
		binary.LittleEndian.PutUint32(b[i*4:], x[i]+orig[i])
	}
}
func streamciphersBlockMix(b, tmp []byte, r int) {
	var x [64]byte
	copy(x[:], b[(2*r-1)*64:])
	for i := 0; i < 2*r; i++ {
		for j := 0; j < 64; j++ {
			x[j] ^= b[i*64+j]
		}
		streamciphersSalsa8(x[:])
		dest := i / 2
		if i%2 != 0 {
			dest += r
		}
		copy(tmp[dest*64:], x[:])
	}
	copy(b, tmp)
}
func streamciphersScrypt(ctx context.Context, password, salt []byte, n, r, p, l int) ([]byte, error) {
	if n < 2 || n&(n-1) != 0 {
		return nil, fmt.Errorf("scrypt N must be a power of two greater than one")
	}
	block := 128 * r
	b := streamciphersPBKDF2Once(password, salt, p*block)
	v := make([]byte, n*block)
	tmp := make([]byte, block)
	for part := 0; part < p; part++ {
		x := b[part*block : (part+1)*block]
		for i := 0; i < n; i++ {
			if i%256 == 0 {
				if e := ctx.Err(); e != nil {
					return nil, e
				}
			}
			copy(v[i*block:], x)
			streamciphersBlockMix(x, tmp, r)
		}
		for i := 0; i < n; i++ {
			if i%256 == 0 {
				if e := ctx.Err(); e != nil {
					return nil, e
				}
			}
			j := int(binary.LittleEndian.Uint64(x[(2*r-1)*64:]) & uint64(n-1))
			for k := range x {
				x[k] ^= v[j*block+k]
			}
			streamciphersBlockMix(x, tmp, r)
		}
	}
	return streamciphersPBKDF2Once(password, b, l), nil
}
