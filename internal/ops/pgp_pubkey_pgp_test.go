package ops

import (
	"bytes"
	"encoding/base64"
	"strings"
	"testing"
)

func TestPGPPubKeyHandBuiltArmor(t *testing.T) {
	// Version 4 RSA public key: creation time zero, n=3233, e=17, user ID A.
	packet := []byte{0xc6, 13, 4, 0, 0, 0, 0, 1, 0, 12, 0x0c, 0xa1, 0, 5, 17, 0xcd, 1, 'A'}
	armor := "-----BEGIN PGP PUBLIC KEY BLOCK-----\n\n" + base64.StdEncoding.EncodeToString(packet) + "\n-----END PGP PUBLIC KEY BLOCK-----\n"
	got, err := pgpPubKeyParse([]byte(armor), nil)
	if err != nil || !strings.Contains(string(got), "User ID: A") || !strings.Contains(string(got), "Algorithm: RSA") {
		t.Fatalf("%s: %v", got, err)
	}
	if pgpCRC([]byte("123456789")) != 0x21cf02 {
		t.Fatal("incorrect CRC-24")
	}
	corrupt := bytes.Replace(pgpArmor("PGP PUBLIC KEY BLOCK", packet), []byte("=0"), []byte("=1"), 1)
	// Change the encoded CRC without depending on its first character.
	i := bytes.Index(corrupt, []byte("\n="))
	if i < 0 {
		t.Fatal("missing CRC")
	}
	corrupt[i+2] = 'A'
	if corrupt[i+2] == pgpArmor("PGP PUBLIC KEY BLOCK", packet)[i+2] {
		corrupt[i+2] = 'B'
	}
	if _, err := pgpPubKeyParse(corrupt, nil); err == nil {
		t.Fatal("bad CRC accepted")
	}
}
