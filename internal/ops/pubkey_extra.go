package ops

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"cyberchefgo/internal/engine"
	"encoding/asn1"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

func pkOption(name string, options ...string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: options[0], Options: options}
}
func pkText(name, value string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "text", Value: value}
}
func pkDigest(name string, b []byte) (crypto.Hash, []byte, error) {
	switch name {
	case "SHA-1":
		h := sha1.Sum(b)
		return crypto.SHA1, h[:], nil
	case "MD5":
		h := md5.Sum(b)
		return crypto.MD5, h[:], nil
	case "SHA-256":
		h := sha256.Sum256(b)
		return crypto.SHA256, h[:], nil
	case "SHA-384":
		h := sha512.Sum384(b)
		return crypto.SHA384, h[:], nil
	case "SHA-512":
		h := sha512.Sum512(b)
		return crypto.SHA512, h[:], nil
	}
	return 0, nil, fmt.Errorf("unknown digest %q", name)
}
func pkPrivate(data []byte, password string) (any, error) {
	b, _ := pem.Decode(data)
	if b == nil {
		return nil, fmt.Errorf("invalid PEM private key")
	}
	der := b.Bytes
	if x509.IsEncryptedPEMBlock(b) {
		var e error
		der, e = x509.DecryptPEMBlock(b, []byte(password))
		if e != nil {
			return nil, e
		}
	}
	switch b.Type {
	case "RSA PRIVATE KEY":
		return x509.ParsePKCS1PrivateKey(der)
	case "EC PRIVATE KEY":
		return x509.ParseECPrivateKey(der)
	case "PRIVATE KEY":
		return x509.ParsePKCS8PrivateKey(der)
	}
	return nil, fmt.Errorf("unsupported private key format")
}
func pkPublic(data []byte) (any, error) {
	b, _ := pem.Decode(data)
	if b == nil {
		return nil, fmt.Errorf("invalid PEM public key")
	}
	switch b.Type {
	case "RSA PUBLIC KEY":
		return x509.ParsePKCS1PublicKey(b.Bytes)
	case "PUBLIC KEY":
		return x509.ParsePKIXPublicKey(b.Bytes)
	case "CERTIFICATE":
		c, e := x509.ParseCertificate(b.Bytes)
		if e != nil {
			return nil, e
		}
		return c.PublicKey, nil
	}
	return nil, fmt.Errorf("unsupported public key format")
}
func pkPubPEM(key any) ([]byte, error) {
	der, e := x509.MarshalPKIXPublicKey(key)
	if e != nil {
		return nil, e
	}
	return pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}), nil
}
func pkMessage(s, format string) ([]byte, error) {
	switch format {
	case "Raw":
		return []byte(s), nil
	case "Hex":
		return hex.DecodeString(strings.ReplaceAll(s, " ", ""))
	case "Base64":
		return base64.StdEncoding.DecodeString(s)
	}
	return nil, fmt.Errorf("unknown message format")
}
func registerPubKeyExtra(reg *engine.Registry) {
	add := func(name string, ingredients []engine.Ingredient, fn func([]any, []byte) ([]byte, error)) {
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Public Key", Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) { return fn(args, b) })
		}})
	}
	for _, decode := range []bool{false, true} {
		decode := decode
		name := "Object Identifier to Hex"
		if decode {
			name = "Hex to Object Identifier"
		}
		add(name, nil, func(_ []any, b []byte) ([]byte, error) {
			if decode {
				raw, e := hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
				if e != nil {
					return nil, e
				}
				der, e := asn1.Marshal(asn1.RawValue{Class: 0, Tag: 6, Bytes: raw})
				if e != nil {
					return nil, e
				}
				var oid asn1.ObjectIdentifier
				rest, e := asn1.Unmarshal(der, &oid)
				if e != nil || len(rest) > 0 {
					return nil, fmt.Errorf("invalid OID: %v", e)
				}
				return []byte(oid.String()), nil
			}
			parts := strings.Split(string(b), ".")
			oid := make(asn1.ObjectIdentifier, len(parts))
			for i, p := range parts {
				v, e := strconv.Atoi(p)
				if e != nil || v < 0 {
					return nil, fmt.Errorf("invalid OID")
				}
				oid[i] = v
			}
			der, e := asn1.Marshal(oid)
			if e != nil {
				return nil, e
			}
			var raw asn1.RawValue
			_, e = asn1.Unmarshal(der, &raw)
			return []byte(hex.EncodeToString(raw.Bytes)), e
		})
	}
	for _, cert := range []bool{false, true} {
		cert := cert
		name := "Public Key from Private Key"
		if cert {
			name = "Public Key from Certificate"
		}
		add(name, nil, func(_ []any, b []byte) ([]byte, error) {
			var out []byte
			for {
				block, rest := pem.Decode(b)
				if block == nil {
					break
				}
				b = rest
				var pub any
				if cert {
					if block.Type != "CERTIFICATE" {
						continue
					}
					c, e := x509.ParseCertificate(block.Bytes)
					if e != nil {
						return nil, e
					}
					pub = c.PublicKey
				} else {
					if !strings.Contains(block.Type, "PRIVATE KEY") {
						continue
					}
					k, e := pkPrivate(pem.EncodeToMemory(block), "")
					if e != nil {
						return nil, e
					}
					signer, ok := k.(crypto.Signer)
					if !ok {
						return nil, fmt.Errorf("unsupported private key")
					}
					pub = signer.Public()
				}
				p, e := pkPubPEM(pub)
				if e != nil {
					return nil, e
				}
				out = append(out, p...)
			}
			return out, nil
		})
	}
	rsaDig := []string{"SHA-1", "MD5", "SHA-256", "SHA-384", "SHA-512"}
	ecDig := []string{"SHA-256", "SHA-384", "SHA-512", "SHA-1", "MD5"}
	schemes := []string{"RSA-OAEP", "RSAES-PKCS1-V1_5", "RAW"}
	add("Generate RSA Key Pair", []engine.Ingredient{pkOption("RSA Key Length", "1024", "2048", "4096"), pkOption("Output Format", "PEM", "JSON", "DER")}, func(a []any, _ []byte) ([]byte, error) {
		bits, e := strconv.Atoi(engine.ArgString(a, 0, "1024"))
		if e != nil || (bits != 1024 && bits != 2048 && bits != 4096) {
			return nil, fmt.Errorf("invalid RSA key length")
		}
		k, e := rsa.GenerateKey(rand.Reader, bits)
		if e != nil {
			return nil, e
		}
		switch engine.ArgString(a, 1, "PEM") {
		case "PEM":
			p, e := pkPubPEM(&k.PublicKey)
			if e != nil {
				return nil, e
			}
			return append(append(p, '\n'), pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(k)})...), nil
		case "DER":
			return x509.MarshalPKCS1PrivateKey(k), nil
		default:
			return nil, fmt.Errorf("JSON RSA key output is unsupported")
		}
	})
	add("Generate ECDSA Key Pair", []engine.Ingredient{pkOption("Elliptic Curve", "P-256", "P-384", "P-521"), pkOption("Output Format", "PEM", "DER", "JWK")}, func(a []any, _ []byte) ([]byte, error) {
		var c elliptic.Curve
		switch engine.ArgString(a, 0, "P-256") {
		case "P-256":
			c = elliptic.P256()
		case "P-384":
			c = elliptic.P384()
		case "P-521":
			c = elliptic.P521()
		default:
			return nil, fmt.Errorf("unsupported curve")
		}
		k, e := ecdsa.GenerateKey(c, rand.Reader)
		if e != nil {
			return nil, e
		}
		switch engine.ArgString(a, 1, "PEM") {
		case "PEM":
			pub, e := pkPubPEM(&k.PublicKey)
			if e != nil {
				return nil, e
			}
			der, e := x509.MarshalPKCS8PrivateKey(k)
			if e != nil {
				return nil, e
			}
			return append(append(pub, '\n'), pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})...), nil
		case "DER":
			return []byte(hex.EncodeToString(k.D.FillBytes(make([]byte, (c.Params().N.BitLen()+7)/8)))), nil
		default:
			return nil, fmt.Errorf("JWK output is unsupported")
		}
	})
	for _, decrypt := range []bool{false, true} {
		decrypt := decrypt
		name := "RSA Encrypt"
		ing := []engine.Ingredient{pkText("RSA Public Key (PEM)", "-----BEGIN RSA PUBLIC KEY-----"), pkOption("Encryption Scheme", schemes...), pkOption("Message Digest Algorithm", rsaDig...)}
		if decrypt {
			name = "RSA Decrypt"
			ing = []engine.Ingredient{pkText("RSA Private Key (PEM)", "-----BEGIN RSA PRIVATE KEY-----"), pkText("Key Password", ""), pkOption("Encryption Scheme", schemes...), pkOption("Message Digest Algorithm", rsaDig...)}
		}
		add(name, ing, func(a []any, b []byte) ([]byte, error) {
			idx := 1
			var pub *rsa.PublicKey
			var priv *rsa.PrivateKey
			if decrypt {
				k, e := pkPrivate([]byte(engine.ArgString(a, 0, "")), engine.ArgString(a, 1, ""))
				if e != nil {
					return nil, e
				}
				var ok bool
				priv, ok = k.(*rsa.PrivateKey)
				if !ok {
					return nil, fmt.Errorf("not an RSA private key")
				}
				pub = &priv.PublicKey
				idx = 2
			} else {
				k, e := pkPublic([]byte(engine.ArgString(a, 0, "")))
				if e != nil {
					return nil, e
				}
				var ok bool
				pub, ok = k.(*rsa.PublicKey)
				if !ok {
					return nil, fmt.Errorf("not an RSA public key")
				}
			}
			scheme := engine.ArgString(a, idx, "RSA-OAEP")
			h, _, e := pkDigest(engine.ArgString(a, idx+1, "SHA-1"), nil)
			if e != nil {
				return nil, e
			}
			switch scheme {
			case "RSA-OAEP":
				if decrypt {
					return rsa.DecryptOAEP(h.New(), rand.Reader, priv, b, nil)
				}
				return rsa.EncryptOAEP(h.New(), rand.Reader, pub, b, nil)
			case "RSAES-PKCS1-V1_5":
				if decrypt {
					return rsa.DecryptPKCS1v15(rand.Reader, priv, b)
				}
				return rsa.EncryptPKCS1v15(rand.Reader, pub, b)
			case "RAW":
				x := new(big.Int).SetBytes(b)
				if x.Cmp(pub.N) >= 0 {
					return nil, fmt.Errorf("RSA input too large")
				}
				exponent := big.NewInt(int64(pub.E))
				if decrypt {
					exponent = priv.D
				}
				return new(big.Int).Exp(x, exponent, pub.N).FillBytes(make([]byte, pub.Size())), nil
			}
			return nil, fmt.Errorf("unknown RSA scheme")
		})
	}
	add("RSA Sign", []engine.Ingredient{pkText("RSA Private Key (PEM)", "-----BEGIN RSA PRIVATE KEY-----"), pkText("Key Password", ""), pkOption("Message Digest Algorithm", rsaDig...)}, func(a []any, b []byte) ([]byte, error) {
		k, e := pkPrivate([]byte(engine.ArgString(a, 0, "")), engine.ArgString(a, 1, ""))
		if e != nil {
			return nil, e
		}
		priv, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("not an RSA private key")
		}
		h, d, e := pkDigest(engine.ArgString(a, 2, "SHA-1"), b)
		if e != nil {
			return nil, e
		}
		return rsa.SignPKCS1v15(rand.Reader, priv, h, d)
	})
	add("RSA Verify", []engine.Ingredient{pkText("RSA Public Key (PEM)", "-----BEGIN RSA PUBLIC KEY-----"), pkText("Message", ""), pkOption("Message format", "Raw", "Hex", "Base64"), pkOption("Message Digest Algorithm", rsaDig...)}, func(a []any, b []byte) ([]byte, error) {
		k, e := pkPublic([]byte(engine.ArgString(a, 0, "")))
		if e != nil {
			return nil, e
		}
		pub, ok := k.(*rsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("not an RSA public key")
		}
		msg, e := pkMessage(engine.ArgString(a, 1, ""), engine.ArgString(a, 2, "Raw"))
		if e != nil {
			return nil, e
		}
		h, d, e := pkDigest(engine.ArgString(a, 3, "SHA-1"), msg)
		if e != nil {
			return nil, e
		}
		if rsa.VerifyPKCS1v15(pub, h, d, b) != nil {
			return []byte("Verification Failure"), nil
		}
		return []byte("Verified OK"), nil
	})
	formats := []string{"ASN.1 HEX", "P1363 HEX", "JSON Web Signature", "Raw JSON"}
	inputFormats := append([]string{"Auto"}, formats...)
	add("ECDSA Signature Conversion", []engine.Ingredient{pkOption("Input Format", inputFormats...), pkOption("Output Format", formats...)}, func(a []any, b []byte) ([]byte, error) {
		r, s, e := pkParseSignature(string(b), engine.ArgString(a, 0, "Auto"))
		if e != nil {
			return nil, e
		}
		return pkFormatSignature(r, s, engine.ArgString(a, 1, "ASN.1 HEX"), 0)
	})
	add("ECDSA Sign", []engine.Ingredient{pkText("ECDSA Private Key (PEM)", "-----BEGIN EC PRIVATE KEY-----"), pkOption("Message Digest Algorithm", ecDig...), pkOption("Output Format", formats...)}, func(a []any, b []byte) ([]byte, error) {
		k, e := pkPrivate([]byte(engine.ArgString(a, 0, "")), "")
		if e != nil {
			return nil, e
		}
		priv, ok := k.(*ecdsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("not an EC private key")
		}
		_, digest, e := pkDigest(engine.ArgString(a, 1, "SHA-256"), b)
		if e != nil {
			return nil, e
		}
		r, s, e := ecdsa.Sign(rand.Reader, priv, digest)
		if e != nil {
			return nil, e
		}
		return pkFormatSignature(r, s, engine.ArgString(a, 2, "ASN.1 HEX"), (priv.Curve.Params().BitSize+7)/8)
	})
	add("ECDSA Verify", []engine.Ingredient{pkOption("Input Format", inputFormats...), pkOption("Message Digest Algorithm", ecDig...), pkText("ECDSA Public Key (PEM)", "-----BEGIN PUBLIC KEY-----"), pkText("Message", ""), pkOption("Message format", "Raw", "Hex", "Base64")}, func(a []any, b []byte) ([]byte, error) {
		k, e := pkPublic([]byte(engine.ArgString(a, 2, "")))
		if e != nil {
			return nil, e
		}
		pub, ok := k.(*ecdsa.PublicKey)
		if !ok {
			return nil, fmt.Errorf("not an EC public key")
		}
		r, s, e := pkParseSignature(string(b), engine.ArgString(a, 0, "Auto"))
		if e != nil {
			return nil, e
		}
		msg, e := pkMessage(engine.ArgString(a, 3, ""), engine.ArgString(a, 4, "Raw"))
		if e != nil {
			return nil, e
		}
		_, digest, e := pkDigest(engine.ArgString(a, 1, "SHA-256"), msg)
		if e != nil {
			return nil, e
		}
		if ecdsa.Verify(pub, digest, r, s) {
			return []byte("Verified OK"), nil
		}
		return []byte("Verification Failure"), nil
	})
}

type pkSignature struct {
	R *big.Int
	S *big.Int
}

func pkParseSignature(input, format string) (*big.Int, *big.Int, error) {
	if format == "Auto" {
		if strings.HasPrefix(strings.TrimSpace(input), "{") {
			format = "Raw JSON"
		} else if b, e := hex.DecodeString(input); e == nil {
			var sig pkSignature
			if len(b) > 0 && b[0] == 0x30 {
				if rest, e := asn1.Unmarshal(b, &sig); e == nil && len(rest) == 0 && sig.R != nil && sig.S != nil {
					return sig.R, sig.S, nil
				}
			}
			format = "P1363 HEX"
		} else {
			format = "JSON Web Signature"
		}
	}
	var raw []byte
	var e error
	switch format {
	case "Raw JSON":
		var v struct {
			R string `json:"r"`
			S string `json:"s"`
		}
		if e = json.Unmarshal([]byte(input), &v); e != nil {
			return nil, nil, e
		}
		r, ok := new(big.Int).SetString(v.R, 16)
		if !ok {
			return nil, nil, fmt.Errorf("invalid r")
		}
		s, ok := new(big.Int).SetString(v.S, 16)
		if !ok {
			return nil, nil, fmt.Errorf("invalid s")
		}
		return r, s, nil
	case "ASN.1 HEX":
		raw, e = hex.DecodeString(input)
		if e != nil {
			return nil, nil, e
		}
		var sig pkSignature
		rest, e := asn1.Unmarshal(raw, &sig)
		if e != nil || len(rest) != 0 || sig.R == nil || sig.S == nil {
			return nil, nil, fmt.Errorf("invalid signature")
		}
		return sig.R, sig.S, nil
	case "P1363 HEX":
		raw, e = hex.DecodeString(input)
	case "JSON Web Signature":
		raw, e = base64.RawURLEncoding.DecodeString(strings.TrimRight(input, "="))
	default:
		return nil, nil, fmt.Errorf("invalid signature format")
	}
	if e != nil {
		return nil, nil, e
	}
	if len(raw) == 0 || len(raw)%2 != 0 {
		return nil, nil, fmt.Errorf("invalid signature length")
	}
	return new(big.Int).SetBytes(raw[:len(raw)/2]), new(big.Int).SetBytes(raw[len(raw)/2:]), nil
}
func pkFormatSignature(r, s *big.Int, format string, width int) ([]byte, error) {
	if r.Sign() < 0 || s.Sign() < 0 {
		return nil, fmt.Errorf("invalid signature")
	}
	switch format {
	case "ASN.1 HEX":
		der, e := asn1.Marshal(pkSignature{r, s})
		return []byte(hex.EncodeToString(der)), e
	case "Raw JSON":
		return json.Marshal(struct {
			R string `json:"r"`
			S string `json:"s"`
		}{fmt.Sprintf("%x", r), fmt.Sprintf("%x", s)})
	case "P1363 HEX", "JSON Web Signature":
		if width == 0 {
			width = (max(r.BitLen(), s.BitLen()) + 7) / 8
		}
		if width < (max(r.BitLen(), s.BitLen())+7)/8 {
			return nil, fmt.Errorf("invalid signature size")
		}
		raw := append(r.FillBytes(make([]byte, width)), s.FillBytes(make([]byte, width))...)
		if format == "P1363 HEX" {
			return []byte(hex.EncodeToString(raw)), nil
		}
		return []byte(base64.RawURLEncoding.EncodeToString(raw)), nil
	}
	return nil, fmt.Errorf("invalid signature format")
}
