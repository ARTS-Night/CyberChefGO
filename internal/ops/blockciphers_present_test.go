package ops

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestBlockciphersPresentVectors(t *testing.T) {
	for _, v := range []struct{ k, p, c string }{
		{"00000000000000000000", "0000000000000000", "5579c1387b228445"},
		{"ffffffffffffffffffff", "0000000000000000", "e72c46c0f5945049"},
		{"00000000000000000000", "ffffffffffffffff", "a112ffc72f68417b"},
		{"ffffffffffffffffffff", "ffffffffffffffff", "3333dcd3213210d2"},
		{"00000000000000000000000000000000", "0000000000000000", "96db702a2e6900af"},
	} {
		k, _ := hex.DecodeString(v.k)
		p, _ := hex.DecodeString(v.p)
		c, e := blockciphersNewPresent(k)
		if e != nil {
			t.Fatal(e)
		}
		b := make([]byte, 8)
		c.Encrypt(b, p)
		if hex.EncodeToString(b) != v.c {
			t.Fatalf("%s: %x", v.k, b)
		}
		c.Decrypt(b, b)
		if !bytes.Equal(b, p) {
			t.Fatalf("decrypt %x", b)
		}
	}
}
