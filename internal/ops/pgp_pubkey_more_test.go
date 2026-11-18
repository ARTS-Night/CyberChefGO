package ops

import (
	"bytes"
	"encoding/hex"
	"math/big"
	"strings"
	"testing"
)

// GM/T 0003.5-2012, Annex C.2; CyberChef omits the uncompressed point prefix.
func TestPGPPubKeySM2Vector(t *testing.T) {
	parse := func(s string) *big.Int {
		n, ok := new(big.Int).SetString(s, 16)
		if !ok {
			t.Fatal(s)
		}
		return n
	}
	x := parse("09F9DF311E5421A150DD7D161E4BC5C672179FAD1833FC076BB08FF356F35020")
	y := parse("CCEA490CE26775A52DC6EA718CC1AA600AED05FBF35E084A6632F6072DA9AD13")
	k := parse("59276E27D506861A16680F3AD9C02DCCEF3CC1FA3CDBE4CE6D54B80DEAC1BC21")
	want := "04ebfc718e8d1798620432268e77feb6415e2ede0e073c0f4f640ecd2e149a73e858f9d81e5430a57b36daab8f950a3c64e6ee6a63094d99283aff767e124df059983c18f809e262923c53aec295d30383b54e39d609d160afcb1908d0bd876621886ca989ca9c7d58087307ca93092d651efa"
	got, e := pgpPubKeySM2EncryptWithK([]byte("encryption standard"), x, y, k, "C1C3C2")
	if e != nil || hex.EncodeToString(got) != want {
		t.Fatalf("%x %v", got, e)
	}
	key := "3945208F7B2144B13F36E38AC6D39F95889393692860B51A42FB81EF4DF7C5B8"
	plain, e := pgpPubKeySM2Decrypt([]byte(want), []any{key})
	if e != nil || string(plain) != "encryption standard" {
		t.Fatalf("%s %v", plain, e)
	}
	got[80] ^= 1
	if _, e = pgpPubKeySM2Decrypt([]byte(hex.EncodeToString(got)), []any{key}); e == nil {
		t.Fatal("tampering accepted")
	}
	h := pgpPubKeySM3([]byte("abc"))
	if hex.EncodeToString(h[:]) != "66c7f0f462eeedd9d1f2d46bdc10e4e24167c4875cf2f7a2297da02b8f4ba8e0" {
		t.Fatalf("SM3: %x", h)
	}
}
func TestPGPPubKeyPGP(t *testing.T) {
	pair, e := pgpPubKeyGenerate(nil, []any{"RSA-1024", "", "Alice", "alice@example.org"})
	if e != nil {
		t.Fatal(e)
	}
	i := bytes.Index(pair, []byte("-----BEGIN PGP PUBLIC KEY BLOCK-----"))
	if i < 0 {
		t.Fatal("missing public key")
	}
	priv, pub := string(pair[:i]), string(pair[i:])
	if _, e = pgpPubKeyParse([]byte(pub), nil); e != nil {
		t.Fatal(e)
	}
	msg := []byte("hello world\n")
	enc, e := pgpPubKeyEncrypt(msg, []any{pub}, false)
	if e != nil {
		t.Fatal(e)
	}
	dec, e := pgpPubKeyDecrypt(enc, []any{priv, ""}, false)
	if e != nil || !bytes.Equal(msg, dec) {
		t.Fatalf("%q %v", dec, e)
	}
	signed, e := pgpPubKeySign(msg, []any{priv, ""})
	if e != nil {
		t.Fatal(e)
	}
	report, e := pgpPubKeyVerify(signed, []any{pub})
	if e != nil || !strings.Contains(string(report), "hello world") {
		t.Fatalf("%s %v", report, e)
	}
	signed = bytes.Replace(signed, []byte("hello"), []byte("jello"), 1)
	if _, e = pgpPubKeyVerify(signed, []any{pub}); e == nil {
		t.Fatal("tampered signature accepted")
	}
	enc, e = pgpPubKeyEncrypt(msg, []any{priv, "", pub}, true)
	if e != nil {
		t.Fatal(e)
	}
	report, e = pgpPubKeyDecrypt(enc, []any{pub, priv, ""}, true)
	if e != nil || !strings.Contains(string(report), "hello world") {
		t.Fatalf("%s %v", report, e)
	}
}
func TestPGPPubKeyProtected(t *testing.T) {
	pair, e := pgpPubKeyGenerate(nil, []any{"RSA-1024", "correct horse", "Alice", "alice@example.org"})
	if e != nil {
		t.Fatal(e)
	}
	i := bytes.Index(pair, []byte("-----BEGIN PGP PUBLIC KEY BLOCK-----"))
	if i < 0 {
		t.Fatal("no public key")
	}
	priv, pub := string(pair[:i]), string(pair[i:])
	if _, e = pgpPubKeyRead(priv, "wrong", true); e == nil {
		t.Fatal("wrong password accepted")
	}
	enc, e := pgpPubKeyEncrypt([]byte("secret"), []any{pub}, false)
	if e != nil {
		t.Fatal(e)
	}
	out, e := pgpPubKeyDecrypt(enc, []any{priv, "correct horse"}, false)
	if e != nil || string(out) != "secret" {
		t.Fatalf("%q %v", out, e)
	}
}
