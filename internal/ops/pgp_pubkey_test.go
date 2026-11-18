package ops

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"encoding/pem"
	"math/big"
	"strings"
	"testing"
	"time"
)

func TestPGPPubKeyJWK(t *testing.T) {
	j := pgpPubKeyJWK{Kty: "EC", Crv: "P-256", X: "axfR8uEsQkf4vOblY6RA8ncDfYEt6zOg9KE5RdiYwpY", Y: "T-NC4v4af5uO5-tKfA-eFivOM1drMV7Oy7ZAaDe_UfU"}
	b, _ := json.Marshal(j)
	p, e := pgpPubKeyJWKToPEM(b, nil)
	if e != nil {
		t.Fatal(e)
	}
	back, e := pgpPubKeyPEMToJWK(p, nil)
	if e != nil {
		t.Fatal(e)
	}
	var got pgpPubKeyJWK
	if e = json.Unmarshal(back, &got); e != nil || got != j {
		t.Fatalf("got %s, %v", back, e)
	}
	j.Y = "AQ"
	b, _ = json.Marshal(j)
	if _, e = pgpPubKeyJWKToPEM(b, nil); e == nil {
		t.Fatal("invalid point accepted")
	}
}
func TestPGPPubKeySSH(t *testing.T) {
	var b []byte
	for _, v := range [][]byte{[]byte("ssh-rsa"), {1, 0, 1}, {1, 2, 3}} {
		var n [4]byte
		binary.BigEndian.PutUint32(n[:], uint32(len(v)))
		b = append(b, n[:]...)
		b = append(b, v...)
	}
	out, e := pgpPubKeySSH([]byte(base64.StdEncoding.EncodeToString(b)), nil)
	if e != nil || string(out) != "Key type: ssh-rsa\nExponent: 0x010001\nModulus: 0x010203" {
		t.Fatalf("%s %v", out, e)
	}
	if _, e = pgpPubKeySSH([]byte("AAAA/g=="), nil); e == nil {
		t.Fatal("truncated key accepted")
	}
}
func TestPGPPubKeyCertificates(t *testing.T) {
	key, e := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC().Truncate(time.Second)
	tmpl := &x509.Certificate{SerialNumber: big.NewInt(42), Subject: pkix.Name{CommonName: "example.test"}, NotBefore: now, NotAfter: now.Add(time.Hour), KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign, BasicConstraintsValid: true, IsCA: true}
	der, e := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if e != nil {
		t.Fatal(e)
	}
	cert, e := x509.ParseCertificate(der)
	if e != nil {
		t.Fatal(e)
	}
	p := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	out, e := pgpPubKeyCert(p, nil)
	if e != nil || !strings.Contains(string(out), "example.test") {
		t.Fatalf("%s %v", out, e)
	}
	bundle, e := pgpPubKeyBundle(append(append([]byte{}, p...), p...), nil)
	if e != nil || !strings.Contains(string(bundle), "Certificate 2\n") {
		t.Fatalf("bundle: %s %v", bundle, e)
	}
	csr, e := x509.CreateCertificateRequest(rand.Reader, &x509.CertificateRequest{Subject: tmpl.Subject}, key)
	if e != nil {
		t.Fatal(e)
	}
	out, e = pgpPubKeyCSR(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE REQUEST", Bytes: csr}), nil)
	if e != nil || !strings.Contains(string(out), "example.test") {
		t.Fatalf("%s %v", out, e)
	}
	crl, e := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(1), ThisUpdate: now, NextUpdate: now.Add(time.Hour), RevokedCertificateEntries: []x509.RevocationListEntry{{SerialNumber: big.NewInt(42), RevocationTime: now}}}, cert, key)
	if e != nil {
		t.Fatal(e)
	}
	out, e = pgpPubKeyCRL(pem.EncodeToMemory(&pem.Block{Type: "X509 CRL", Bytes: crl}), nil)
	if e != nil || !strings.Contains(string(out), "2a") {
		t.Fatalf("%s %v", out, e)
	}
}
