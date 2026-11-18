package ops

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"
)

func TestBlockciphersGOST89Vectors(t *testing.T) {
	key, _ := hex.DecodeString("00112233445566778899aabbccddeeff102132435465768798a9bacbdcedf0e1")
	pt, _ := hex.DecodeString("1020304050607080")
	for _, v := range []struct{ s, w string }{{"E-A", "2685b30ddb497d05"}, {"E-Z", "9810491f00ca7be0"}} {
		c, e := blockciphersNewGOST89(key, v.s)
		if e != nil {
			t.Fatal(e)
		}
		out := make([]byte, 8)
		c.Encrypt(out, pt)
		if hex.EncodeToString(out) != v.w {
			t.Fatalf("%s %x", v.s, out)
		}
		c.Decrypt(out, out)
		if !bytes.Equal(out, pt) {
			t.Fatalf("%s decrypt %x", v.s, out)
		}
	}
}

func TestBlockciphersGOST89CFBVector(t *testing.T) {
	key, _ := hex.DecodeString("546d203368656c326973652073736e62206167796967747473656865202c3d73")
	iv, _ := hex.DecodeString("1234567890abcdef")
	c, e := blockciphersNewGOST89(key, "E-TEST")
	if e != nil {
		t.Fatal(e)
	}
	out, e := blockciphersApply(context.Background(), c, make([]byte, 8), iv, "CFB", false, false)
	if e != nil || hex.EncodeToString(out) != "e8287f53f991d52b" {
		t.Fatalf("%x %v", out, e)
	}
}
func TestBlockciphersGOST89Counter(t *testing.T) {
	key, _ := hex.DecodeString("0011223344556677889900112233445566778899001122334455667788990011")
	iv, _ := hex.DecodeString("1234567890abcdef")
	p, _ := hex.DecodeString("bc350e71aa11345709acde")
	c, _ := blockciphersNewGOST89(key, "D-TEST")
	out, e := blockciphersGOSTCounter(context.Background(), c, p, iv)
	if e != nil || hex.EncodeToString(out) != "8824c124c4fd14301fb1e8" {
		t.Fatalf("%x %v", out, e)
	}
}
func TestBlockciphersGOST89CBCVector(t *testing.T) {
	key, _ := hex.DecodeString("00112233445566778899aabbccddeeff00112233445566778899aabbccddeeff")
	iv, _ := hex.DecodeString("1234567890abcdef")
	p, _ := hex.DecodeString("bc350e71aac5f5c2")
	c, _ := blockciphersNewGOST89(key, "D-TEST")
	out, e := blockciphersApply(context.Background(), c, p, iv, "CBC", false, false)
	if e != nil || hex.EncodeToString(out) != "d35ab653493b49f5" {
		t.Fatalf("%x %v", out, e)
	}
}
