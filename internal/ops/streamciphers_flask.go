package ops

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"strings"
	"time"
)

func streamciphersFlaskParts(b []byte) ([]string, any, int64, error) {
	parts := strings.Split(strings.TrimSpace(string(b)), ".")
	if len(parts) != 3 {
		return nil, nil, 0, fmt.Errorf("invalid Flask token")
	}
	p, e := base64.RawURLEncoding.DecodeString(parts[0])
	if e != nil {
		return nil, nil, 0, e
	}
	var payload any
	if e = json.Unmarshal(p, &payload); e != nil {
		return nil, nil, 0, e
	}
	t, e := base64.RawURLEncoding.DecodeString(parts[1])
	if e != nil || len(t) != 4 {
		return nil, nil, 0, fmt.Errorf("invalid timestamp")
	}
	return parts, payload, int64(int32(binary.BigEndian.Uint32(t))), nil
}
func streamciphersFlaskMAC(a []any, data string) ([]byte, error) {
	key, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
	if e != nil || len(key) == 0 {
		return nil, fmt.Errorf("secret key required")
	}
	salt, e := decodeToggleBytes(engine.ArgToggle(a, 1, "UTF8", "cookie-session"))
	if e != nil {
		return nil, e
	}
	if len(salt) == 0 {
		salt = []byte("cookie-session")
	}
	var h func() hash.Hash
	switch engine.ArgString(a, 2, "sha1") {
	case "sha1":
		h = sha1.New
	case "sha256":
		h = sha256.New
	default:
		return nil, fmt.Errorf("invalid algorithm")
	}
	m := hmac.New(h, key)
	m.Write(salt)
	m = hmac.New(h, m.Sum(nil))
	m.Write([]byte(data))
	return m.Sum(nil), nil
}
func streamciphersRegisterFlask(r *engine.Registry) {
	args := []engine.Ingredient{streamciphersToggle("Key", "Hex", []string{"Hex", "Decimal", "Binary", "Base64", "UTF8", "Latin1"}), streamciphersToggle("Salt", "UTF8", []string{"UTF8", "Hex", "Decimal", "Binary", "Base64", "Latin1"}), streamciphersOpt("Algorithm", []string{"sha1", "sha256"})}
	args[1].Value = map[string]any{"option": "UTF8", "string": "cookie-session"}
	streamciphersReg(r, "Flask Session Sign", args, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		var obj any
		if e := json.Unmarshal(b, &obj); e != nil {
			return nil, e
		}
		p, e := json.Marshal(obj)
		if e != nil {
			return nil, e
		}
		var t [4]byte
		binary.BigEndian.PutUint32(t[:], uint32(time.Now().Unix()+1))
		data := base64.RawURLEncoding.EncodeToString(p) + "." + base64.RawURLEncoding.EncodeToString(t[:])
		sig, e := streamciphersFlaskMAC(a, data)
		if e != nil {
			return nil, e
		}
		return []byte(data + "." + base64.RawURLEncoding.EncodeToString(sig)), nil
	})
	streamciphersReg(r, "Flask Session Decode", []engine.Ingredient{{Name: "View TimeStamp", Type: "boolean", Value: false}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		_, p, t, e := streamciphersFlaskParts(b)
		if e != nil {
			return nil, e
		}
		if engine.ArgBool(a, 0, false) {
			p = map[string]any{"payload": p, "timestamp": t}
		}
		return json.MarshalIndent(p, "", "  ")
	})
	verifyargs := append(append([]engine.Ingredient{}, args...), engine.Ingredient{Name: "View TimeStamp", Type: "boolean", Value: true})
	streamciphersReg(r, "Flask Session Verify", verifyargs, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		parts, p, t, e := streamciphersFlaskParts(b)
		if e != nil {
			return nil, e
		}
		sig, e := base64.RawURLEncoding.DecodeString(parts[2])
		if e != nil {
			return nil, e
		}
		want, e := streamciphersFlaskMAC(a, parts[0]+"."+parts[1])
		if e != nil {
			return nil, e
		}
		if !hmac.Equal(sig, want) {
			return nil, fmt.Errorf("invalid signature")
		}
		out := map[string]any{"valid": true, "payload": p}
		if engine.ArgBool(a, 3, true) {
			out["timestamp"] = t
		}
		return json.MarshalIndent(out, "", "  ")
	})
}
