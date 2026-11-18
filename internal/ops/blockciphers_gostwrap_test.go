package ops

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestBlockciphersGOSTWrapVectors(t *testing.T) {
	decode := func(s string) []byte {
		b, e := hex.DecodeString(s)
		if e != nil {
			t.Fatal(e)
		}
		return b
	}
	key := decode("aafd12f659cae63489b479e5076ddec2f06cb58faafd12f659cae63489b479e5")
	ukm := decode("1234567890abcdef")
	data := decode("6d145dc993f4019e104280df6fcd8cd8e01e101e4c113d7ec4f469ce6dcd9e49")
	for _, v := range []struct{ m, w string }{{"NO", "af502015229a831dc82b4d32dc00173f5d43d921e5e09cc09ce947c777414397022a90c7"}, {"CP", "16256f060dd3b3d8734a9fcc9ab4c3d04e777dc5c46a2f4c3e411e3597a5bfc32b41e492"}} {
		out, e := blockciphersGOSTWrap(key, ukm, data, "D-TEST", v.m, false)
		if e != nil || hex.EncodeToString(out) != v.w {
			t.Errorf("%s: %x %v", v.m, out, e)
			continue
		}
		p, e := blockciphersGOSTWrap(key, ukm, out, "D-TEST", v.m, true)
		if e != nil || !bytes.Equal(p, data) {
			t.Errorf("unwrap %s %x %v", v.m, p, e)
		}
		out[35] ^= 1
		if _, e = blockciphersGOSTWrap(key, ukm, out, "D-TEST", v.m, true); e == nil {
			t.Error("accepted invalid MAC")
		}
	}
}
