package ops

import (
	"context"
	"crypto"
	"crypto/ecdsa"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"math/big"
	"strings"
	"time"
)

var streamciphersJWTAlgs = []string{"HS256", "HS384", "HS512", "RS256", "RS384", "RS512", "ES256", "ES384", "ES512", "None"}

func streamciphersJWTHash(alg string) (crypto.Hash, error) {
	switch alg {
	case "HS256", "RS256", "ES256":
		return crypto.SHA256, nil
	case "HS384", "RS384", "ES384":
		return crypto.SHA384, nil
	case "HS512", "RS512", "ES512":
		return crypto.SHA512, nil
	}
	return 0, fmt.Errorf("unsupported JWT algorithm")
}
func streamciphersJWTKey(s string, private bool) (any, error) {
	p, _ := pem.Decode([]byte(s))
	if p == nil {
		return nil, fmt.Errorf("invalid PEM key")
	}
	if private {
		if k, e := x509.ParsePKCS8PrivateKey(p.Bytes); e == nil {
			return k, nil
		}
		if k, e := x509.ParsePKCS1PrivateKey(p.Bytes); e == nil {
			return k, nil
		}
		if k, e := x509.ParseECPrivateKey(p.Bytes); e == nil {
			return k, nil
		}
	} else {
		if k, e := x509.ParsePKIXPublicKey(p.Bytes); e == nil {
			return k, nil
		}
		if k, e := x509.ParsePKCS1PublicKey(p.Bytes); e == nil {
			return k, nil
		}
		if c, e := x509.ParseCertificate(p.Bytes); e == nil {
			return c.PublicKey, nil
		}
	}
	return nil, fmt.Errorf("invalid key")
}
func streamciphersJWTSignature(alg, key string, data, sig []byte, verify bool) ([]byte, error) {
	if strings.EqualFold(alg, "none") {
		if verify {
			return nil, fmt.Errorf("unsigned JWT cannot be verified")
		}
		return nil, nil
	}
	// A PEM key used as an HMAC secret is the classic RS/ES -> HS algorithm confusion attack.
	if verify && strings.HasPrefix(strings.ToUpper(alg), "HS") && strings.Contains(key, "-----BEGIN") {
		return nil, fmt.Errorf("refusing to verify an HMAC token with a PEM key")
	}
	h, e := streamciphersJWTHash(alg)
	if e != nil {
		return nil, e
	}
	var digest []byte
	switch h {
	case crypto.SHA256:
		v := sha256.Sum256(data)
		digest = v[:]
	case crypto.SHA384:
		v := sha512.Sum384(data)
		digest = v[:]
	case crypto.SHA512:
		v := sha512.Sum512(data)
		digest = v[:]
	}
	if strings.HasPrefix(alg, "HS") {
		if strings.Contains(key, "-----BEGIN ") {
			return nil, fmt.Errorf("HMAC requires a symmetric secret")
		}
		m := hmac.New(h.New, []byte(key))
		m.Write(data)
		v := m.Sum(nil)
		if verify && !hmac.Equal(v, sig) {
			return nil, fmt.Errorf("invalid signature")
		}
		return v, nil
	}
	k, e := streamciphersJWTKey(key, !verify)
	if e != nil {
		return nil, e
	}
	switch alg[:2] {
	case "RS":
		if verify {
			p, ok := k.(*rsa.PublicKey)
			if !ok {
				return nil, fmt.Errorf("RSA public key required")
			}
			return nil, rsa.VerifyPKCS1v15(p, h, digest, sig)
		}
		p, ok := k.(*rsa.PrivateKey)
		if !ok {
			return nil, fmt.Errorf("RSA private key required")
		}
		return rsa.SignPKCS1v15(rand.Reader, p, h, digest)
	case "ES":
		bits := 256
		if alg == "ES384" {
			bits = 384
		} else if alg == "ES512" {
			bits = 521
		}
		n := (bits + 7) / 8
		if verify {
			p, ok := k.(*ecdsa.PublicKey)
			if !ok || p.Curve.Params().BitSize != bits || len(sig) != 2*n {
				return nil, fmt.Errorf("invalid ECDSA signature or key")
			}
			if !ecdsa.Verify(p, digest, new(big.Int).SetBytes(sig[:n]), new(big.Int).SetBytes(sig[n:])) {
				return nil, fmt.Errorf("invalid signature")
			}
			return nil, nil
		}
		p, ok := k.(*ecdsa.PrivateKey)
		if !ok || p.Curve.Params().BitSize != bits {
			return nil, fmt.Errorf("invalid ECDSA key")
		}
		x, y, e := ecdsa.Sign(rand.Reader, p, digest)
		if e != nil {
			return nil, e
		}
		out := make([]byte, n*2)
		x.FillBytes(out[:n])
		y.FillBytes(out[n:])
		return out, nil
	}
	return nil, fmt.Errorf("unsupported algorithm")
}
func streamciphersRegisterJWT(r *engine.Registry) {
	streamciphersReg(r, "JWT Sign", []engine.Ingredient{{Name: "Private/Secret Key", Type: "text", Value: "secret"}, streamciphersOpt("Signing algorithm", streamciphersJWTAlgs), {Name: "Header", Type: "text", Value: "{}"}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		var payload map[string]any
		if e := json.Unmarshal(b, &payload); e != nil || payload == nil {
			return nil, fmt.Errorf("JWT payload must be a JSON object")
		}
		if _, ok := payload["iat"]; !ok {
			payload["iat"] = time.Now().Unix()
		}
		alg := engine.ArgString(a, 1, "HS256")
		header := map[string]any{"alg": alg, "typ": "JWT"}
		if alg == "None" {
			header["alg"] = "none"
		}
		var extras map[string]any
		if e := json.Unmarshal([]byte(engine.ArgString(a, 2, "{}")), &extras); e != nil {
			return nil, e
		}
		for k, v := range extras {
			header[k] = v
		}
		actual, ok := header["alg"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid algorithm")
		}
		hb, _ := json.Marshal(header)
		pb, _ := json.Marshal(payload)
		base := base64.RawURLEncoding.EncodeToString(hb) + "." + base64.RawURLEncoding.EncodeToString(pb)
		sig, e := streamciphersJWTSignature(actual, engine.ArgString(a, 0, "secret"), []byte(base), nil, false)
		if e != nil {
			return nil, e
		}
		return []byte(base + "." + base64.RawURLEncoding.EncodeToString(sig)), nil
	})
	streamciphersReg(r, "JWT Verify", []engine.Ingredient{{Name: "Public/Secret Key", Type: "text", Value: "secret"}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		parts := strings.Split(string(b), ".")
		if len(parts) != 3 {
			return nil, fmt.Errorf("invalid JWT")
		}
		h, e := base64.RawURLEncoding.DecodeString(parts[0])
		if e != nil {
			return nil, e
		}
		var header struct {
			Alg string `json:"alg"`
		}
		if e = json.Unmarshal(h, &header); e != nil {
			return nil, e
		}
		if strings.EqualFold(header.Alg, "none") {
			return nil, fmt.Errorf("unsigned JWT cannot be verified with a key")
		}
		sig, e := base64.RawURLEncoding.DecodeString(parts[2])
		if e != nil {
			return nil, e
		}
		if _, e = streamciphersJWTSignature(header.Alg, engine.ArgString(a, 0, "secret"), []byte(parts[0]+"."+parts[1]), sig, true); e != nil {
			return nil, e
		}
		p, e := base64.RawURLEncoding.DecodeString(parts[1])
		if e != nil {
			return nil, e
		}
		var obj map[string]any
		if e = json.Unmarshal(p, &obj); e != nil {
			return nil, e
		}
		now := float64(time.Now().Unix())
		for _, name := range []string{"exp", "nbf"} {
			if v, ok := obj[name]; ok {
				n, ok := v.(float64)
				if !ok || name == "exp" && now >= n || name == "nbf" && now < n {
					return nil, fmt.Errorf("invalid or inactive JWT %s claim", name)
				}
			}
		}
		return json.MarshalIndent(obj, "", "  ")
	})
}
