package ops

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"time"
)

func streamciphersRegisterMore(r *engine.Registry) {
	streamciphersRegisterJWT(r)
	streamciphersRegisterXXTEA(r)
	streamciphersRegisterStreams(r)
	streamciphersRegisterFlask(r)
	streamciphersRegisterXORBrute(r)
	streamciphersRegisterRabbit(r)
	streamciphersRegisterTEA(r)
	enc := []string{"Hex", "UTF8", "Latin1", "Base64"}
	streamciphersReg(r, "Scrypt", []engine.Ingredient{streamciphersToggle("Salt", "Hex", []string{"Hex", "Base64", "UTF8", "Latin1"}), {Name: "Iterations (N)", Type: "number", Value: 16384}, {Name: "Memory factor (r)", Type: "number", Value: 8}, {Name: "Parallelization factor (p)", Type: "number", Value: 1}, {Name: "Key length", Type: "number", Value: 64}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		salt, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
		if e != nil {
			return nil, e
		}
		n, r, p, l := engine.ArgInt(a, 1, 16384), engine.ArgInt(a, 2, 8), engine.ArgInt(a, 3, 1), engine.ArgInt(a, 4, 64)
		if n < 2 || r < 1 || p < 1 || l < 1 || l > 65536 || n > 1<<20 || r > 1024 || p > 1024 || int64(n)*int64(r) > 1<<21 || int64(r)*int64(p) > 1<<20 {
			return nil, fmt.Errorf("invalid or excessive scrypt parameters")
		}
		key, e := streamciphersScrypt(ctx, b, salt, n, r, p, l)
		if e != nil {
			return nil, e
		}
		return []byte(hex.EncodeToString(key)), nil
	})
	for _, dec := range []bool{false, true} {
		name := "CipherSaber2 Encrypt"
		if dec {
			name = "CipherSaber2 Decrypt"
		}
		streamciphersReg(r, name, []engine.Ingredient{streamciphersToggle("Key", "Hex", enc), {Name: "Rounds", Type: "number", Value: 20}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			key, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
			if e != nil {
				return nil, e
			}
			rounds := engine.ArgInt(a, 1, 20)
			if rounds < 1 || rounds > 100000 {
				return nil, fmt.Errorf("invalid rounds")
			}
			iv := make([]byte, 10)
			if dec {
				if len(b) < 10 {
					return nil, fmt.Errorf("missing IV")
				}
				copy(iv, b[:10])
				b = b[10:]
			} else if _, e = rand.Read(iv); e != nil {
				return nil, e
			}
			k := append(append([]byte{}, key...), iv...)
			var state [256]byte
			for i := range state {
				state[i] = byte(i)
			}
			j := 0
			for n := 0; n < rounds; n++ {
				if n%256 == 0 {
					if e = ctx.Err(); e != nil {
						return nil, e
					}
				}
				for i := 0; i < 256; i++ {
					j = (j + int(state[i]) + int(k[i%len(k)])) & 255
					state[i], state[j] = state[j], state[i]
				}
			}
			out := make([]byte, len(b))
			i := 0
			j = 0
			for n, v := range b {
				i = (i + 1) & 255
				j = (j + int(state[i])) & 255
				state[i], state[j] = state[j], state[i]
				out[n] = v ^ state[(int(state[i])+int(state[j]))&255]
			}
			if !dec {
				return append(iv, out...), nil
			}
			return out, nil
		})
	}
	for _, dec := range []bool{false, true} {
		name := "Fernet Encrypt"
		if dec {
			name = "Fernet Decrypt"
		}
		streamciphersReg(r, name, []engine.Ingredient{{Name: "Key", Type: "string", Value: ""}}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			k, e := base64.URLEncoding.DecodeString(engine.ArgString(a, 0, ""))
			if e != nil || len(k) != 32 {
				return nil, fmt.Errorf("Fernet key must be 32 URL-safe base64 encoded bytes")
			}
			block, e := aes.NewCipher(k[16:])
			if e != nil {
				return nil, e
			}
			if !dec {
				iv := make([]byte, 16)
				if _, e = rand.Read(iv); e != nil {
					return nil, e
				}
				pad := 16 - len(b)%16
				plain := append(append([]byte{}, b...), bytes.Repeat([]byte{byte(pad)}, pad)...)
				token := make([]byte, 25+len(plain))
				token[0] = 0x80
				binary.BigEndian.PutUint64(token[1:9], uint64(time.Now().Unix()))
				copy(token[9:25], iv)
				cipher.NewCBCEncrypter(block, iv).CryptBlocks(token[25:], plain)
				mac := hmac.New(sha256.New, k[:16])
				mac.Write(token)
				token = mac.Sum(token)
				out := make([]byte, base64.URLEncoding.EncodedLen(len(token)))
				base64.URLEncoding.Encode(out, token)
				return out, nil
			}
			token, e := base64.URLEncoding.DecodeString(string(b))
			if e != nil || len(token) < 73 || token[0] != 0x80 || (len(token)-57)%16 != 0 {
				return nil, fmt.Errorf("invalid Fernet token")
			}
			msg, sig := token[:len(token)-32], token[len(token)-32:]
			mac := hmac.New(sha256.New, k[:16])
			mac.Write(msg)
			if !hmac.Equal(sig, mac.Sum(nil)) {
				return nil, fmt.Errorf("invalid Fernet signature")
			}
			out := make([]byte, len(msg)-25)
			cipher.NewCBCDecrypter(block, msg[9:25]).CryptBlocks(out, msg[25:])
			p := int(out[len(out)-1])
			if p < 1 || p > 16 || !bytes.Equal(out[len(out)-p:], bytes.Repeat([]byte{byte(p)}, p)) {
				return nil, fmt.Errorf("invalid Fernet padding")
			}
			return out[:len(out)-p], nil
		})
	}
}
