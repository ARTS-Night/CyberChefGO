package ops

import (
	"crypto/elliptic"
	"crypto/rand"
	"crypto/subtle"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/big"
	"math/bits"
	"strings"
)

func pgpPubKeySM3(data []byte) [32]byte {
	h := [8]uint32{0x7380166f, 0x4914b2b9, 0x172442d7, 0xda8a0600, 0xa96f30bc, 0x163138aa, 0xe38dee4d, 0xb0fb0e4e}
	n := uint64(len(data)) * 8
	p := append([]byte(nil), data...)
	p = append(p, 0x80)
	for len(p)%64 != 56 {
		p = append(p, 0)
	}
	var size [8]byte
	binary.BigEndian.PutUint64(size[:], n)
	p = append(p, size[:]...)
	for len(p) > 0 {
		var w [68]uint32
		for i := 0; i < 16; i++ {
			w[i] = binary.BigEndian.Uint32(p[i*4:])
		}
		for i := 16; i < 68; i++ {
			x := w[i-16] ^ w[i-9] ^ bits.RotateLeft32(w[i-3], 15)
			w[i] = x ^ bits.RotateLeft32(x, 15) ^ bits.RotateLeft32(x, 23) ^ bits.RotateLeft32(w[i-13], 7) ^ w[i-6]
		}
		a, b, c, d, e, f, g, hh := h[0], h[1], h[2], h[3], h[4], h[5], h[6], h[7]
		for j := 0; j < 64; j++ {
			t := uint32(0x7a879d8a)
			ff := a ^ b ^ c
			gg := e ^ f ^ g
			if j < 16 {
				t = 0x79cc4519
			} else {
				ff = (a & b) | (a & c) | (b & c)
				gg = (e & f) | (^e & g)
			}
			ss1 := bits.RotateLeft32(bits.RotateLeft32(a, 12)+e+bits.RotateLeft32(t, j), 7)
			ss2 := ss1 ^ bits.RotateLeft32(a, 12)
			tt1 := ff + d + ss2 + (w[j] ^ w[j+4])
			tt2 := gg + hh + ss1 + w[j]
			d = c
			c = bits.RotateLeft32(b, 9)
			b = a
			a = tt1
			hh = g
			g = bits.RotateLeft32(f, 19)
			f = e
			e = tt2 ^ bits.RotateLeft32(tt2, 9) ^ bits.RotateLeft32(tt2, 17)
		}
		for i, v := range []uint32{a, b, c, d, e, f, g, hh} {
			h[i] ^= v
		}
		p = p[64:]
	}
	var out [32]byte
	for i, v := range h {
		binary.BigEndian.PutUint32(out[i*4:], v)
	}
	return out
}
func pgpPubKeySM2Curve() *elliptic.CurveParams {
	c := &elliptic.CurveParams{Name: "sm2p256v1", BitSize: 256}
	from := func(s string) *big.Int { n, _ := new(big.Int).SetString(s, 16); return n }
	c.P = from("FFFFFFFEFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF00000000FFFFFFFFFFFFFFFF")
	c.N = from("FFFFFFFEFFFFFFFFFFFFFFFFFFFFFFFF7203DF6B21C6052B53BBF40939D54123")
	c.B = from("28E9FA9E9D9F5E344D5A9E4BCF6509A7F39789F515AB8F92DDBCBD414D940E93")
	c.Gx = from("32C4AE2C1F1981195F9904466A39C9948FE30BBFF2660BE1715A4589334C74C7")
	c.Gy = from("BC3736A2F4F6779C59BDCEE36B692153D0A9877CC62A474002DF32E52139F0A0")
	return c
}
func pgpPubKeySM2Point(x, y *big.Int) []byte {
	out := make([]byte, 64)
	x.FillBytes(out[:32])
	y.FillBytes(out[32:])
	return out
}
func pgpPubKeySM2KDF(z []byte, n int) []byte {
	out := make([]byte, 0, n)
	for counter := uint32(1); len(out) < n; counter++ {
		v := make([]byte, len(z)+4)
		copy(v, z)
		binary.BigEndian.PutUint32(v[len(z):], counter)
		h := pgpPubKeySM3(v)
		take := n - len(out)
		if take > 32 {
			take = 32
		}
		out = append(out, h[:take]...)
	}
	return out
}
func pgpPubKeySM2EncryptWithK(msg []byte, x, y, k *big.Int, format string) ([]byte, error) {
	c := pgpPubKeySM2Curve()
	if !c.IsOnCurve(x, y) || k.Sign() <= 0 || k.Cmp(c.N) >= 0 {
		return nil, fmt.Errorf("invalid SM2 key or scalar")
	}
	x1, y1 := c.ScalarBaseMult(k.Bytes())
	x2, y2 := c.ScalarMult(x, y, k.Bytes())
	z := pgpPubKeySM2Point(x2, y2)
	mask := pgpPubKeySM2KDF(z, len(msg))
	var nonzero byte
	for _, v := range mask {
		nonzero |= v
	}
	if len(msg) > 0 && nonzero == 0 {
		return nil, fmt.Errorf("SM2 derived an all-zero mask")
	}
	input := append(append(append([]byte{}, z[:32]...), msg...), z[32:]...)
	h := pgpPubKeySM3(input)
	cipher := make([]byte, len(msg))
	for i := range msg {
		cipher[i] = msg[i] ^ mask[i]
	}
	out := pgpPubKeySM2Point(x1, y1)
	switch format {
	case "C1C3C2":
		out = append(out, h[:]...)
		out = append(out, cipher...)
	case "C1C2C3":
		out = append(out, cipher...)
		out = append(out, h[:]...)
	default:
		return nil, fmt.Errorf("unknown SM2 format %q", format)
	}
	return out, nil
}
func pgpPubKeySM2Encrypt(b []byte, args []any) ([]byte, error) {
	xs, ys := engine.ArgString(args, 0, "DEADBEEF"), engine.ArgString(args, 1, "DEADBEEF")
	if len(xs) != 64 || len(ys) != 64 {
		return nil, fmt.Errorf("SM2 public key coordinates must each be 32 bytes in hex")
	}
	x, ok := new(big.Int).SetString(xs, 16)
	if !ok {
		return nil, fmt.Errorf("invalid public key")
	}
	y, ok := new(big.Int).SetString(ys, 16)
	if !ok {
		return nil, fmt.Errorf("invalid public key")
	}
	if engine.ArgString(args, 3, "sm2p256v1") != "sm2p256v1" {
		return nil, fmt.Errorf("unsupported SM2 curve")
	}
	c := pgpPubKeySM2Curve()
	if !c.IsOnCurve(x, y) {
		return nil, fmt.Errorf("invalid SM2 public key")
	}
	for {
		k, e := rand.Int(rand.Reader, c.N)
		if e != nil {
			return nil, e
		}
		if k.Sign() == 0 {
			continue
		}
		out, e := pgpPubKeySM2EncryptWithK(b, x, y, k, engine.ArgString(args, 2, "C1C3C2"))
		if e != nil && strings.Contains(e.Error(), "all-zero") {
			continue
		}
		if e != nil {
			return nil, e
		}
		return []byte(hex.EncodeToString(out)), nil
	}
}
func pgpPubKeySM2Decrypt(b []byte, args []any) ([]byte, error) {
	s := engine.ArgString(args, 0, "DEADBEEF")
	if len(s) != 64 {
		return nil, fmt.Errorf("SM2 private key must be 32 bytes in hex")
	}
	d, ok := new(big.Int).SetString(s, 16)
	c := pgpPubKeySM2Curve()
	if !ok || d.Sign() <= 0 || d.Cmp(c.N) >= 0 {
		return nil, fmt.Errorf("invalid SM2 private key")
	}
	if engine.ArgString(args, 2, "sm2p256v1") != "sm2p256v1" {
		return nil, fmt.Errorf("unsupported SM2 curve")
	}
	raw, e := hex.DecodeString(strings.TrimSpace(string(b)))
	if e != nil || len(raw) < 96 {
		return nil, fmt.Errorf("invalid SM2 ciphertext")
	}
	x, y := new(big.Int).SetBytes(raw[:32]), new(big.Int).SetBytes(raw[32:64])
	if !c.IsOnCurve(x, y) {
		return nil, fmt.Errorf("invalid SM2 ciphertext point")
	}
	var hash, ct []byte
	switch engine.ArgString(args, 1, "C1C3C2") {
	case "C1C3C2":
		hash, ct = raw[64:96], raw[96:]
	case "C1C2C3":
		hash, ct = raw[len(raw)-32:], raw[64:len(raw)-32]
	default:
		return nil, fmt.Errorf("unknown SM2 format")
	}
	x, y = c.ScalarMult(x, y, d.Bytes())
	z := pgpPubKeySM2Point(x, y)
	mask := pgpPubKeySM2KDF(z, len(ct))
	var nz byte
	for _, v := range mask {
		nz |= v
	}
	if len(ct) > 0 && nz == 0 {
		return nil, fmt.Errorf("invalid SM2 mask")
	}
	m := make([]byte, len(ct))
	for i := range ct {
		m[i] = ct[i] ^ mask[i]
	}
	v := append(append(append([]byte{}, z[:32]...), m...), z[32:]...)
	h := pgpPubKeySM3(v)
	if subtle.ConstantTimeCompare(hash, h[:]) != 1 {
		return nil, fmt.Errorf("SM2 integrity check failed")
	}
	return m, nil
}
