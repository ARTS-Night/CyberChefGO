package ops

import (
	"context"
	"crypto/rand"
	"crypto/rc4"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strings"
	"unicode/utf16"
	"unicode/utf8"
)

func streamciphersRun(fn func(context.Context, []any, []byte) ([]byte, error)) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, e := io.ReadAll(io.LimitReader(r, engine.MaxTextInput+1))
			if e != nil {
				return e
			}
			if len(b) > engine.MaxTextInput {
				return engine.ErrLimitExceeded
			}
			b, e = fn(ctx, args, b)
			if e != nil {
				return e
			}
			_, e = w.Write(b)
			return e
		}), nil
	}
}
func streamciphersReg(r *engine.Registry, name string, ing []engine.Ingredient, fn func(context.Context, []any, []byte) ([]byte, error)) {
	runner := streamciphersRun(fn)
	if name == "RC4" || name == "RC4 Drop" {
		runner = streamciphersRC4Runner(name == "RC4 Drop", runner)
	}
	mode := "materialize"
	if name == "ChaCha" || name == "Salsa20" || name == "XSalsa20" {
		runner = streamciphersSalsaRunner(name)
		mode = "stream"
	}
	if name == "Rabbit" {
		runner = streamciphersRabbitRunner()
		mode = "stream"
	}
	if name == "CipherSaber2 Encrypt" || name == "CipherSaber2 Decrypt" {
		runner = streamciphersSaberRunner(name == "CipherSaber2 Decrypt")
		mode = "stream"
	}
	register(r, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: mode, Ingredients: ing, Runner: runner})
}
func streamciphersToggle(name, def string, opts []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "toggleString", Value: map[string]any{"option": def, "string": ""}, Options: opts}
}
func streamciphersOpt(name string, opts []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: opts[0], Options: opts}
}
func streamciphersDecode(s, f string) ([]byte, error) {
	switch f {
	case "UTF16", "UTF16BE", "UTF16LE":
		u := utf16.Encode([]rune(s))
		b := make([]byte, len(u)*2)
		for i, v := range u {
			if f == "UTF16LE" {
				binary.LittleEndian.PutUint16(b[i*2:], v)
			} else {
				binary.BigEndian.PutUint16(b[i*2:], v)
			}
		}
		return b, nil
	default:
		return decodeToggleBytes(engine.ToggleValue{Option: f, String: s})
	}
}
func streamciphersEncode(b []byte, f string) ([]byte, error) {
	switch f {
	case "Hex":
		return []byte(hex.EncodeToString(b)), nil
	case "Base64":
		return []byte(base64.StdEncoding.EncodeToString(b)), nil
	case "UTF8":
		if !utf8.Valid(b) {
			return nil, fmt.Errorf("invalid UTF8 output")
		}
		return b, nil
	case "Latin1":
		var s strings.Builder
		for _, v := range b {
			s.WriteRune(rune(v))
		}
		return []byte(s.String()), nil
	case "UTF16", "UTF16BE", "UTF16LE":
		if len(b)%2 != 0 {
			return nil, fmt.Errorf("odd UTF16 output length")
		}
		u := make([]uint16, len(b)/2)
		for i := range u {
			if f == "UTF16LE" {
				u[i] = binary.LittleEndian.Uint16(b[i*2:])
			} else {
				u[i] = binary.BigEndian.Uint16(b[i*2:])
			}
		}
		return []byte(string(utf16.Decode(u))), nil
	}
	return nil, fmt.Errorf("unknown format %q", f)
}
func registerStreamCiphers(reg *engine.Registry) {
	streamciphersRegisterMore(reg)
	formats := []string{"Latin1", "UTF8", "UTF16", "UTF16LE", "UTF16BE", "Hex", "Base64"}
	keys := []string{"UTF8", "UTF16", "UTF16LE", "UTF16BE", "Latin1", "Hex", "Base64"}
	for _, drop := range []bool{false, true} {
		name := "RC4"
		ing := []engine.Ingredient{streamciphersToggle("Passphrase", "UTF8", keys), streamciphersOpt("Input format", formats), streamciphersOpt("Output format", formats)}
		if drop {
			name = "RC4 Drop"
			ing = append(ing, engine.Ingredient{Name: "Number of dwords to drop", Type: "number", Value: 192})
		}
		streamciphersReg(reg, name, ing, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			t := engine.ArgToggle(a, 0, "UTF8", "")
			k, e := streamciphersDecode(t.String, t.Option)
			if e != nil {
				return nil, e
			}
			c, e := rc4.NewCipher(k)
			if e != nil {
				return nil, e
			}
			n := 0
			if drop {
				n = engine.ArgInt(a, 3, 192)
				if n < 0 || n > 1<<24 {
					return nil, fmt.Errorf("invalid drop count")
				}
			}
			z := make([]byte, 4096)
			for n *= 4; n > 0; {
				if e = ctx.Err(); e != nil {
					return nil, e
				}
				m := n
				if m > len(z) {
					m = len(z)
				}
				c.XORKeyStream(z[:m], z[:m])
				n -= m
			}
			b, e = streamciphersDecode(string(b), engine.ArgString(a, 1, "Latin1"))
			if e != nil {
				return nil, e
			}
			c.XORKeyStream(b, b)
			return streamciphersEncode(b, engine.ArgString(a, 2, "Latin1"))
		})
	}
	for _, decode := range []bool{false, true} {
		name := "Cetacean Cipher Encode"
		if decode {
			name = "Cetacean Cipher Decode"
		}
		streamciphersReg(reg, name, nil, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			var u []uint16
			if !decode {
				for _, v := range utf16.Encode([]rune(string(b))) {
					if v == 32 {
						u = append(u, 32)
						continue
					}
					for i := 15; i >= 0; i-- {
						if v&(1<<i) != 0 {
							u = append(u, 'e')
						} else {
							u = append(u, 'E')
						}
					}
				}
			} else {
				var v uint16
				n := 0
				for _, c := range string(b) {
					if c == ' ' && n == 0 {
						u = append(u, 32)
						continue
					}
					if c != 'e' && c != 'E' {
						return nil, fmt.Errorf("invalid cetacean character")
					}
					v <<= 1
					if c == 'e' {
						v++
					}
					n++
					if n == 16 {
						u = append(u, v)
						v = 0
						n = 0
					}
				}
				if n != 0 {
					return nil, fmt.Errorf("incomplete cetacean character")
				}
			}
			return []byte(string(utf16.Decode(u))), nil
		})
	}
	for _, decode := range []bool{false, true} {
		name := "Citrix CTX1 Encode"
		if decode {
			name = "Citrix CTX1 Decode"
		}
		streamciphersReg(reg, name, nil, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
			if !decode {
				u := utf16.Encode([]rune(string(b)))
				o := make([]byte, 0, len(u)*4)
				var prev byte
				for _, v := range u {
					for _, x := range []byte{byte(v), byte(v >> 8)} {
						prev = x ^ 0xa5 ^ prev
						o = append(o, 'A'+prev>>4, 'A'+prev&15)
					}
				}
				return o, nil
			}
			if len(b)%4 != 0 {
				return nil, fmt.Errorf("incorrect CTX1 length")
			}
			raw := make([]byte, len(b)/2)
			var prev byte
			for i := range raw {
				x, y := b[i*2], b[i*2+1]
				if x < 'A' || x > 'P' || y < 'A' || y > 'P' {
					return nil, fmt.Errorf("invalid CTX1 character")
				}
				v := (x-'A')<<4 | (y - 'A')
				raw[i] = v ^ 0xa5 ^ prev
				prev = v
			}
			u := make([]uint16, len(raw)/2)
			for i := range u {
				u[i] = binary.LittleEndian.Uint16(raw[i*2:])
			}
			return []byte(string(utf16.Decode(u))), nil
		})
	}
	streamciphersReg(reg, "JWT Decode", nil, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		p := strings.Split(string(b), ".")
		if len(p) != 3 {
			return nil, fmt.Errorf("invalid JWT")
		}
		h, e := base64.RawURLEncoding.DecodeString(p[0])
		if e != nil || !json.Valid(h) {
			return nil, fmt.Errorf("invalid JWT header")
		}
		v, e := base64.RawURLEncoding.DecodeString(p[1])
		if e != nil || !json.Valid(v) {
			return nil, fmt.Errorf("invalid JWT payload")
		}
		var out any
		if e = json.Unmarshal(v, &out); e != nil {
			return nil, e
		}
		return json.MarshalIndent(out, "", "  ")
	})
	streamciphersReg(reg, "Derive EVP key", []engine.Ingredient{streamciphersToggle("Passphrase", "UTF8", []string{"UTF8", "Latin1", "Hex", "Base64"}), {Name: "Key size", Type: "number", Value: 128}, {Name: "Iterations", Type: "number", Value: 1}, streamciphersOpt("Hashing function", []string{"SHA1", "SHA256", "SHA384", "SHA512", "MD5"}), streamciphersToggle("Salt", "Hex", []string{"Hex", "UTF8", "Latin1", "Base64"})}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		t := engine.ArgToggle(a, 0, "UTF8", "")
		pass, e := streamciphersDecode(t.String, t.Option)
		if e != nil {
			return nil, e
		}
		t = engine.ArgToggle(a, 4, "Hex", "")
		salt, e := streamciphersDecode(t.String, t.Option)
		if e != nil {
			return nil, e
		}
		size, it := engine.ArgInt(a, 1, 128), engine.ArgInt(a, 2, 1)
		if size < 0 || size%8 != 0 || size > 65536 || it < 1 || it > 10000000 {
			return nil, fmt.Errorf("invalid key size or iterations")
		}
		h, e := symHash(engine.ArgString(a, 3, "SHA1"))
		if e != nil {
			return nil, e
		}
		var out, prev []byte
		for len(out) < size/8 {
			if e = ctx.Err(); e != nil {
				return nil, e
			}
			x := h()
			x.Write(prev)
			x.Write(pass)
			x.Write(salt)
			prev = x.Sum(nil)
			for i := 1; i < it; i++ {
				if i%1024 == 0 {
					if e = ctx.Err(); e != nil {
						return nil, e
					}
				}
				x = h()
				x.Write(prev)
				prev = x.Sum(nil)
			}
			out = append(out, prev...)
		}
		return []byte(hex.EncodeToString(out[:size/8])), nil
	})
	streamciphersReg(reg, "Pseudo-Random Number Generator", []engine.Ingredient{{Name: "Number of bytes", Type: "number", Value: 32}, streamciphersOpt("Output as", []string{"Hex", "Integer", "Byte array", "Raw"})}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		n := engine.ArgInt(a, 0, 32)
		if n < 0 || n > engine.MaxTextInput {
			return nil, fmt.Errorf("invalid byte count")
		}
		out := make([]byte, n)
		if _, e := rand.Read(out); e != nil {
			return nil, e
		}
		switch engine.ArgString(a, 1, "Hex") {
		case "Hex":
			return []byte(hex.EncodeToString(out)), nil
		case "Raw":
			return out, nil
		case "Integer":
			for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
				out[i], out[j] = out[j], out[i]
			}
			return []byte(new(big.Int).SetBytes(out).String()), nil
		case "Byte array":
			v := make([]int, len(out))
			for i, x := range out {
				v[i] = int(x)
			}
			return json.Marshal(v)
		default:
			return nil, fmt.Errorf("unknown output format")
		}
	})
}
