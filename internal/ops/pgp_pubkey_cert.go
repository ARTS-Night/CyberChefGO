package ops

import (
	"crypto/x509"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"strings"
)

func pgpPubKeyDER(b []byte, format string) ([]byte, error) {
	switch format {
	case "PEM":
		p, _ := pem.Decode(b)
		if p == nil {
			return nil, fmt.Errorf("invalid PEM input")
		}
		return p.Bytes, nil
	case "DER Hex":
		return hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	case "Base64":
		return base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	case "Raw":
		return b, nil
	default:
		return nil, fmt.Errorf("unknown input format %q", format)
	}
}
func pgpPubKeyCert(b []byte, args []any) ([]byte, error) {
	if len(b) == 0 {
		return []byte("No input"), nil
	}
	der, e := pgpPubKeyDER(b, engine.ArgString(args, 0, "PEM"))
	if e != nil {
		return nil, e
	}
	c, e := x509.ParseCertificate(der)
	if e != nil {
		return nil, e
	}
	return []byte(fmt.Sprintf("Certificate\n  Version: %d\n  Serial Number: %s\n  Signature Algorithm: %s\n  Issuer: %s\n  Validity\n    Not Before: %s\n    Not After: %s\n  Subject: %s\n  Public Key Algorithm: %s\n  DNS Names: %s\n", c.Version, c.SerialNumber.Text(16), c.SignatureAlgorithm, c.Issuer.String(), c.NotBefore.UTC(), c.NotAfter.UTC(), c.Subject.String(), c.PublicKeyAlgorithm, strings.Join(c.DNSNames, ", "))), nil
}
func pgpPubKeyCSR(b []byte, args []any) ([]byte, error) {
	if len(b) == 0 {
		return []byte("No input"), nil
	}
	der, e := pgpPubKeyDER(b, engine.ArgString(args, 0, "PEM"))
	if e != nil {
		return nil, e
	}
	c, e := x509.ParseCertificateRequest(der)
	if e != nil {
		return nil, e
	}
	return []byte(fmt.Sprintf("Subject\n  %s\nPublic Key\n  Algorithm: %s\nSignature\n  Algorithm: %s\nRequested Extensions\n  DNS Names: %s\n", c.Subject.String(), c.PublicKeyAlgorithm, c.SignatureAlgorithm, strings.Join(c.DNSNames, ", "))), nil
}
func pgpPubKeyCRL(b []byte, args []any) ([]byte, error) {
	if len(b) == 0 {
		return []byte("No input"), nil
	}
	der, e := pgpPubKeyDER(b, engine.ArgString(args, 0, "PEM"))
	if e != nil {
		return nil, e
	}
	c, e := x509.ParseRevocationList(der)
	if e != nil {
		return nil, e
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Certificate Revocation List\n  Issuer: %s\n  Signature Algorithm: %s\n  This Update: %s\n  Next Update: %s\n", c.Issuer.String(), c.SignatureAlgorithm, c.ThisUpdate.UTC(), c.NextUpdate.UTC())
	for _, r := range c.RevokedCertificateEntries {
		fmt.Fprintf(&out, "  Serial Number: %s\n    Revocation Date: %s\n    Reason: %d\n", r.SerialNumber.Text(16), r.RevocationTime.UTC(), r.ReasonCode)
	}
	return []byte(out.String()), nil
}
func pgpPubKeyFormats() []engine.Ingredient {
	return []engine.Ingredient{{Name: "Input format", Type: "option", Value: "PEM", Options: []string{"PEM", "DER Hex", "Base64", "Raw"}}}
}
func pgpPubKeyBundle(b []byte, _ []any) ([]byte, error) {
	var out strings.Builder
	count := 0
	for len(b) > 0 {
		block, rest := pem.Decode(b)
		if block == nil {
			if len(strings.TrimSpace(string(b))) != 0 {
				return nil, fmt.Errorf("invalid certificate bundle")
			}
			break
		}
		b = rest
		if block.Type != "CERTIFICATE" {
			return nil, fmt.Errorf("unexpected PEM type %q", block.Type)
		}
		text, err := pgpPubKeyCert(pem.EncodeToMemory(block), nil)
		if err != nil {
			return nil, err
		}
		count++
		if count > 1 {
			out.WriteByte('\n')
		}
		fmt.Fprintf(&out, "Certificate %d\n%s", count, text)
	}
	if count == 0 {
		return nil, fmt.Errorf("no certificates in bundle")
	}
	return []byte(out.String()), nil
}
