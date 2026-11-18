package ops_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"strings"
	"testing"
)

func TestPublicKeyExtra(t *testing.T) {
	for _, tc := range []struct{ id, input, want string }{{"Object_Identifier_to_Hex", "1.2.840.113549.1.1.1", "2a864886f70d010101"}, {"Hex_to_Object_Identifier", "2a 86 48 86 f7 0d 01 01 01", "1.2.840.113549.1.1.1"}} {
		got, _, _, e := bake(t, tc.input, step(tc.id))
		if e != nil || got != tc.want {
			t.Fatalf("%s: %q %v", tc.id, got, e)
		}
	}
	key, e := rsa.GenerateKey(rand.Reader, 1024)
	if e != nil {
		t.Fatal(e)
	}
	priv := string(pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}))
	der, e := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if e != nil {
		t.Fatal(e)
	}
	pub := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	extracted, _, _, e := bake(t, priv, step("Public_Key_from_Private_Key"))
	if e != nil || extracted != pub {
		t.Fatalf("public extraction %v", e)
	}
	encrypted, _, _, e := bake(t, "hello", step("RSA_Encrypt", pub, "RSA-OAEP", "SHA-256"))
	if e != nil {
		t.Fatal(e)
	}
	plain, _, _, e := bake(t, encrypted, step("RSA_Decrypt", priv, "", "RSA-OAEP", "SHA-256"))
	if e != nil || plain != "hello" {
		t.Fatalf("RSA round trip: %q %v", plain, e)
	}
	sig, _, _, e := bake(t, "hello", step("RSA_Sign", priv, "", "SHA-256"))
	if e != nil {
		t.Fatal(e)
	}
	verified, _, _, e := bake(t, sig, step("RSA_Verify", pub, "hello", "Raw", "SHA-256"))
	if e != nil || verified != "Verified OK" {
		t.Fatalf("verify %q %v", verified, e)
	}
	verified, _, _, e = bake(t, sig, step("RSA_Verify", pub, "other", "Raw", "SHA-256"))
	if e != nil || verified != "Verification Failure" {
		t.Fatalf("verify failure %q %v", verified, e)
	}
	generated, _, _, e := bake(t, "", step("Generate_RSA_Key_Pair", "1024", "PEM"))
	if e != nil || !strings.Contains(generated, "PRIVATE KEY") {
		t.Fatalf("RSA generation %v", e)
	}
	generated, _, _, e = bake(t, "", step("Generate_ECDSA_Key_Pair", "P-256", "PEM"))
	if e != nil || !strings.Contains(generated, "PRIVATE KEY") {
		t.Fatalf("EC generation %v", e)
	}
	ec, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	certder, e := x509.CreateCertificate(rand.Reader, &x509.Certificate{SerialNumber: key.N, Subject: pkix.Name{CommonName: "example"}}, &x509.Certificate{SerialNumber: key.N, Subject: pkix.Name{CommonName: "example"}}, &ec.PublicKey, ec)
	if e != nil {
		t.Fatal(e)
	}
	cert := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: certder}))
	extracted, _, _, e = bake(t, cert, step("Public_Key_from_Certificate"))
	if e != nil || !strings.Contains(extracted, "BEGIN PUBLIC KEY") {
		t.Fatalf("certificate public key %v", e)
	}
}
func TestECDSAExtra(t *testing.T) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	der, e := x509.MarshalPKCS8PrivateKey(key)
	if e != nil {
		t.Fatal(e)
	}
	priv := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	der, e = x509.MarshalPKIXPublicKey(&key.PublicKey)
	if e != nil {
		t.Fatal(e)
	}
	pub := string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
	for _, format := range []string{"ASN.1 HEX", "P1363 HEX", "JSON Web Signature", "Raw JSON"} {
		sig, _, _, e := bake(t, "hello", step("ECDSA_Sign", priv, "SHA-256", format))
		if e != nil {
			t.Fatal(e)
		}
		v, _, _, e := bake(t, sig, step("ECDSA_Verify", format, "SHA-256", pub, "hello", "Raw"))
		if e != nil || v != "Verified OK" {
			t.Fatalf("%s: %q %v", format, v, e)
		}
		converted, _, _, e := bake(t, sig, step("ECDSA_Signature_Conversion", format, "ASN.1 HEX"))
		if e != nil {
			t.Fatal(e)
		}
		v, _, _, e = bake(t, converted, step("ECDSA_Verify", "Auto", "SHA-256", pub, "hello", "Raw"))
		if e != nil || v != "Verified OK" {
			t.Fatalf("converted %s: %q %v", format, v, e)
		}
	}
}
