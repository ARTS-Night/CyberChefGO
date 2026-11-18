package ops

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"

	"cyberchefgo/internal/engine"
)

func registerPGPPubKey(reg *engine.Registry) {
	for _, spec := range []struct {
		name        string
		ingredients []engine.Ingredient
		fn          func([]byte, []any) ([]byte, error)
	}{
		{"Generate PGP Key Pair", []engine.Ingredient{{Name: "Key type", Type: "option", Value: "RSA-1024", Options: []string{"RSA-1024", "RSA-2048", "RSA-4096", "ECC-256", "ECC-384", "ECC-521"}}, {Name: "Password (optional)", Type: "string", Value: ""}, {Name: "Name (optional)", Type: "string", Value: ""}, {Name: "Email (optional)", Type: "string", Value: ""}}, pgpPubKeyGenerate},
		{"PGP Encrypt", pgpPubKeyArgs("Public key of recipient"), func(b []byte, a []any) ([]byte, error) { return pgpPubKeyEncrypt(b, a, false) }},
		{"PGP Decrypt", pgpPubKeyArgs("Private key of recipient", "Private key passphrase"), func(b []byte, a []any) ([]byte, error) { return pgpPubKeyDecrypt(b, a, false) }},
		{"PGP Sign", pgpPubKeyArgs("Private key of signer", "Private key passphrase"), pgpPubKeySign},
		{"PGP Verify", pgpPubKeyArgs("Public key of signer"), pgpPubKeyVerify},
		{"PGP Encrypt and Sign", pgpPubKeyArgs("Private key of signer", "Private key passphrase", "Public key of recipient"), func(b []byte, a []any) ([]byte, error) { return pgpPubKeyEncrypt(b, a, true) }},
		{"PGP Decrypt and Verify", pgpPubKeyArgs("Public key of signer", "Private key of recipient", "Private key password"), func(b []byte, a []any) ([]byte, error) { return pgpPubKeyDecrypt(b, a, true) }},
		{"Parse PGP Key", nil, pgpPubKeyParse},
		{"Parse X.509 certificate bundles", nil, pgpPubKeyBundle},
		{"SM2 Encrypt", []engine.Ingredient{{Name: "Public Key X", Type: "string", Value: "DEADBEEF"}, {Name: "Public Key Y", Type: "string", Value: "DEADBEEF"}, {Name: "Output Format", Type: "option", Value: "C1C3C2", Options: []string{"C1C3C2", "C1C2C3"}}, {Name: "Curve", Type: "option", Value: "sm2p256v1", Options: []string{"sm2p256v1"}}}, pgpPubKeySM2Encrypt},
		{"SM2 Decrypt", []engine.Ingredient{{Name: "Private Key", Type: "string", Value: "DEADBEEF"}, {Name: "Input Format", Type: "option", Value: "C1C3C2", Options: []string{"C1C3C2", "C1C2C3"}}, {Name: "Curve", Type: "option", Value: "sm2p256v1", Options: []string{"sm2p256v1"}}}, pgpPubKeySM2Decrypt},
		{"Parse CSR", []engine.Ingredient{{Name: "Input format", Type: "option", Value: "PEM", Options: []string{"PEM"}}}, pgpPubKeyCSR},
		{"Parse X.509 certificate", pgpPubKeyFormats(), pgpPubKeyCert},
		{"Parse X.509 CRL", pgpPubKeyFormats(), pgpPubKeyCRL},
		{"JWK to PEM", nil, pgpPubKeyJWKToPEM},
		{"PEM to JWK", nil, pgpPubKeyPEMToJWK},
		{"Parse SSH Host Key", []engine.Ingredient{{Name: "Input Format", Type: "option", Value: "Auto", Options: []string{"Auto", "Base64", "Hex"}}}, pgpPubKeySSH},
	} {
		s := spec
		description := s.name
		if strings.Contains(s.name, "PGP") {
			description += ": RFC 4880 subset; version 4 RSA keys, AES-128/256, SHA-1/SHA-256 and zlib; partial packet lengths, subkeys and other algorithms are unsupported."
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(s.name, " ", "_"), Name: s.name, Category: "Public Key", Description: description, Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "memory", Ingredients: s.ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return transform(ctx, in, func(b []byte) ([]byte, error) { return s.fn(b, args) }), nil
		}})
	}
}

type pgpPubKeyJWK struct {
	Kty string `json:"kty"`
	Crv string `json:"crv,omitempty"`
	N   string `json:"n,omitempty"`
	E   string `json:"e,omitempty"`
	X   string `json:"x,omitempty"`
	Y   string `json:"y,omitempty"`
	D   string `json:"d,omitempty"`
	P   string `json:"p,omitempty"`
	Q   string `json:"q,omitempty"`
	DP  string `json:"dp,omitempty"`
	DQ  string `json:"dq,omitempty"`
	QI  string `json:"qi,omitempty"`
}

func pgpPubKeyInt(s string) (*big.Int, error) {
	if s == "" {
		return nil, fmt.Errorf("missing JWK integer")
	}
	b, e := base64.RawURLEncoding.DecodeString(s)
	if e != nil || len(b) == 0 {
		return nil, fmt.Errorf("invalid JWK integer")
	}
	return new(big.Int).SetBytes(b), nil
}
func pgpPubKeyEnc(n *big.Int) string { return base64.RawURLEncoding.EncodeToString(n.Bytes()) }
func pgpPubKeyCurve(s string) elliptic.Curve {
	switch s {
	case "P-256":
		return elliptic.P256()
	case "P-384":
		return elliptic.P384()
	case "P-521":
		return elliptic.P521()
	}
	return nil
}
func pgpPubKeyDecode(j pgpPubKeyJWK) (any, error) {
	switch j.Kty {
	case "RSA":
		n, e := pgpPubKeyInt(j.N)
		if e != nil {
			return nil, e
		}
		ex, e := pgpPubKeyInt(j.E)
		if e != nil || !ex.IsInt64() || ex.Int64() < 3 || ex.Int64() > 2147483647 {
			return nil, fmt.Errorf("invalid RSA exponent")
		}
		pub := rsa.PublicKey{N: n, E: int(ex.Int64())}
		if n.Sign() <= 0 {
			return nil, fmt.Errorf("invalid RSA modulus")
		}
		if j.D == "" {
			return &pub, nil
		}
		d, e := pgpPubKeyInt(j.D)
		if e != nil {
			return nil, e
		}
		p, e := pgpPubKeyInt(j.P)
		if e != nil {
			return nil, e
		}
		q, e := pgpPubKeyInt(j.Q)
		if e != nil {
			return nil, e
		}
		k := &rsa.PrivateKey{PublicKey: pub, D: d, Primes: []*big.Int{p, q}}
		if e = k.Validate(); e != nil {
			return nil, e
		}
		return k, nil
	case "EC":
		c := pgpPubKeyCurve(j.Crv)
		if c == nil {
			return nil, fmt.Errorf("unsupported EC curve %q", j.Crv)
		}
		x, e := pgpPubKeyInt(j.X)
		if e != nil {
			return nil, e
		}
		y, e := pgpPubKeyInt(j.Y)
		if e != nil {
			return nil, e
		}
		if !c.IsOnCurve(x, y) {
			return nil, fmt.Errorf("invalid EC point")
		}
		pub := ecdsa.PublicKey{Curve: c, X: x, Y: y}
		if j.D == "" {
			return &pub, nil
		}
		d, e := pgpPubKeyInt(j.D)
		if e != nil {
			return nil, e
		}
		if d.Sign() <= 0 || d.Cmp(c.Params().N) >= 0 {
			return nil, fmt.Errorf("invalid EC private key")
		}
		xx, yy := c.ScalarBaseMult(d.Bytes())
		if xx.Cmp(x) != 0 || yy.Cmp(y) != 0 {
			return nil, fmt.Errorf("EC private key does not match public key")
		}
		return &ecdsa.PrivateKey{PublicKey: pub, D: d}, nil
	}
	return nil, fmt.Errorf("unsupported JWK type %q", j.Kty)
}
func pgpPubKeyJWKToPEM(b []byte, _ []any) ([]byte, error) {
	var v json.RawMessage
	if e := json.Unmarshal(b, &v); e != nil {
		return nil, e
	}
	var keys []pgpPubKeyJWK
	if len(v) > 0 && v[0] == '[' {
		if e := json.Unmarshal(v, &keys); e != nil {
			return nil, e
		}
	} else {
		var set struct {
			Keys []pgpPubKeyJWK `json:"keys"`
		}
		if e := json.Unmarshal(v, &set); e != nil {
			return nil, e
		}
		if set.Keys != nil {
			keys = set.Keys
		} else {
			var j pgpPubKeyJWK
			if e := json.Unmarshal(v, &j); e != nil {
				return nil, e
			}
			keys = []pgpPubKeyJWK{j}
		}
	}
	var out []byte
	for _, j := range keys {
		k, e := pgpPubKeyDecode(j)
		if e != nil {
			return nil, e
		}
		var der []byte
		var typ string
		switch k.(type) {
		case *rsa.PrivateKey, *ecdsa.PrivateKey:
			der, e = x509.MarshalPKCS8PrivateKey(k)
			typ = "PRIVATE KEY"
		default:
			der, e = x509.MarshalPKIXPublicKey(k)
			typ = "PUBLIC KEY"
		}
		if e != nil {
			return nil, e
		}
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: der})...)
	}
	return out, nil
}
func pgpPubKeyEncode(k any) (pgpPubKeyJWK, error) {
	var j pgpPubKeyJWK
	switch v := k.(type) {
	case *rsa.PrivateKey:
		var e error
		j, e = pgpPubKeyEncode(&v.PublicKey)
		if e != nil {
			return j, e
		}
		if len(v.Primes) != 2 {
			return j, fmt.Errorf("multi-prime RSA unsupported")
		}
		v.Precompute()
		j.D = pgpPubKeyEnc(v.D)
		j.P = pgpPubKeyEnc(v.Primes[0])
		j.Q = pgpPubKeyEnc(v.Primes[1])
		j.DP = pgpPubKeyEnc(v.Precomputed.Dp)
		j.DQ = pgpPubKeyEnc(v.Precomputed.Dq)
		j.QI = pgpPubKeyEnc(v.Precomputed.Qinv)
	case *rsa.PublicKey:
		j.Kty = "RSA"
		j.N = pgpPubKeyEnc(v.N)
		j.E = pgpPubKeyEnc(big.NewInt(int64(v.E)))
	case *ecdsa.PrivateKey:
		var e error
		j, e = pgpPubKeyEncode(&v.PublicKey)
		if e != nil {
			return j, e
		}
		j.D = base64.RawURLEncoding.EncodeToString(v.D.FillBytes(make([]byte, (v.Curve.Params().BitSize+7)/8)))
	case *ecdsa.PublicKey:
		j.Kty = "EC"
		switch v.Curve {
		case elliptic.P256():
			j.Crv = "P-256"
		case elliptic.P384():
			j.Crv = "P-384"
		case elliptic.P521():
			j.Crv = "P-521"
		default:
			return j, fmt.Errorf("unsupported curve")
		}
		n := (v.Curve.Params().BitSize + 7) / 8
		j.X = base64.RawURLEncoding.EncodeToString(v.X.FillBytes(make([]byte, n)))
		j.Y = base64.RawURLEncoding.EncodeToString(v.Y.FillBytes(make([]byte, n)))
	default:
		return j, fmt.Errorf("unsupported key type %T", k)
	}
	return j, nil
}
func pgpPubKeyPEMToJWK(b []byte, _ []any) ([]byte, error) {
	var lines []string
	for len(b) > 0 {
		p, rest := pem.Decode(b)
		if p == nil {
			if strings.Contains(string(b), "-----BEGIN ") {
				return nil, fmt.Errorf("invalid PEM block")
			}
			break
		}
		b = rest
		var k any
		var e error
		switch p.Type {
		case "PUBLIC KEY":
			k, e = x509.ParsePKIXPublicKey(p.Bytes)
		case "PRIVATE KEY":
			k, e = x509.ParsePKCS8PrivateKey(p.Bytes)
		case "RSA PRIVATE KEY":
			k, e = x509.ParsePKCS1PrivateKey(p.Bytes)
		case "EC PRIVATE KEY":
			k, e = x509.ParseECPrivateKey(p.Bytes)
		case "CERTIFICATE":
			var c *x509.Certificate
			c, e = x509.ParseCertificate(p.Bytes)
			if e == nil {
				k = c.PublicKey
			}
		default:
			return nil, fmt.Errorf("unsupported PEM type %q", p.Type)
		}
		if e != nil {
			return nil, e
		}
		j, e := pgpPubKeyEncode(k)
		if e != nil {
			return nil, e
		}
		v, e := json.Marshal(j)
		if e != nil {
			return nil, e
		}
		lines = append(lines, string(v))
	}
	return []byte(strings.Join(lines, "\n")), nil
}
func pgpPubKeySSH(b []byte, args []any) ([]byte, error) {
	s := strings.TrimSpace(string(b))
	format := engine.ArgString(args, 0, "Auto")
	var data []byte
	var err error
	if format == "Hex" {
		s = strings.NewReplacer(" ", "", ":", "", ",", "", ";", "").Replace(s)
		data, err = hex.DecodeString(s)
	} else if format == "Base64" || format == "Auto" {
		if format == "Auto" {
			clean := strings.NewReplacer(" ", "", ":", "", ",", "", ";", "").Replace(s)
			data, err = hex.DecodeString(clean)
			if err != nil {
				data, err = base64.StdEncoding.DecodeString(s)
			}
		} else {
			data, err = base64.StdEncoding.DecodeString(s)
		}
	} else {
		return nil, fmt.Errorf("unknown input format %q", format)
	}
	if err != nil {
		return nil, err
	}
	var fields [][]byte
	for len(data) > 0 {
		if len(data) < 4 {
			return nil, fmt.Errorf("truncated SSH field")
		}
		n := binary.BigEndian.Uint32(data)
		data = data[4:]
		if uint64(n) > uint64(len(data)) {
			return nil, fmt.Errorf("truncated SSH field")
		}
		fields = append(fields, data[:n])
		data = data[n:]
	}
	if len(fields) == 0 {
		return nil, fmt.Errorf("empty SSH key")
	}
	kind := string(fields[0])
	out := "Key type: " + kind
	names := []string{}
	switch {
	case kind == "ssh-rsa":
		names = []string{"Exponent", "Modulus"}
	case kind == "ssh-dss":
		names = []string{"p", "q", "g", "y"}
	case kind == "ssh-ed25519":
		names = []string{"x"}
	case strings.HasPrefix(kind, "ecdsa-sha2-"):
		if len(fields) != 3 {
			return nil, fmt.Errorf("invalid ECDSA key")
		}
		return []byte(out + "\nCurve: " + string(fields[1]) + "\nPoint: 0x" + hex.EncodeToString(fields[2])), nil
	default:
		return nil, fmt.Errorf("unsupported SSH key type %q", kind)
	}
	if len(fields) != len(names)+1 {
		return nil, fmt.Errorf("invalid SSH key fields")
	}
	for i, n := range names {
		out += "\n" + n + ": 0x" + hex.EncodeToString(fields[i+1])
	}
	return []byte(out), nil
}
