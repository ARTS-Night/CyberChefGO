package ops

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"
)

func TestBlockciphersAsconVector(t *testing.T) {
	key, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
	out, e := blockciphersAscon(context.Background(), key, key, nil, nil, "Ascon-128", false)
	if e != nil || hex.EncodeToString(out) != "e355159f292911f794cb1432a0103a8a" {
		t.Fatalf("%x %v", out, e)
	}
	p, e := blockciphersAscon(context.Background(), key, key, nil, out, "Ascon-128", true)
	if e != nil || len(p) != 0 {
		t.Fatalf("%x %v", p, e)
	}
	for _, variant := range []string{"Ascon-128", "Ascon-128a"} {
		for n := 0; n < 40; n++ {
			msg := bytes.Repeat([]byte{0x42}, n)
			ad := bytes.Repeat([]byte{0x38}, n)
			ct, e := blockciphersAscon(context.Background(), key, key, ad, msg, variant, false)
			if e != nil {
				t.Fatal(e)
			}
			p, e := blockciphersAscon(context.Background(), key, key, ad, ct, variant, true)
			if e != nil || !bytes.Equal(p, msg) {
				t.Fatalf("%s %d %v", variant, n, e)
			}
			ct[len(ct)-1] ^= 1
			if _, e = blockciphersAscon(context.Background(), key, key, ad, ct, variant, true); e == nil {
				t.Fatal("accepted altered tag")
			}
		}
	}
}
func TestBlockciphersAsconPublished(t *testing.T) {
	key, _ := hex.DecodeString("000102030405060708090a0b0c0d0e0f")
	pt, _ := hex.DecodeString("0001020304050607")
	for _, v := range []struct{ variant, ad, want string }{{"Ascon-128a", "", "7a834e6f09210957067b10fd831f0078"}, {"Ascon-128", "0001020304050607", "69ffee6f5505a489e897e5f141b2e4a2dad326085a79408a"}, {"Ascon-128a", "0001020304050607", "34d3b7edb89b1d5069711093b89517c4c8aaef102b8910ba"}} {
		ad, _ := hex.DecodeString(v.ad)
		msg := pt
		if v.ad == "" {
			msg = nil
		}
		out, e := blockciphersAscon(context.Background(), key, key, ad, msg, v.variant, false)
		if e != nil || hex.EncodeToString(out) != v.want {
			t.Fatalf("%s %x %v", v.variant, out, e)
		}
	}
}
