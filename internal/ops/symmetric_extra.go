package ops

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"strings"
)

var symEnc = []string{"Hex", "UTF8", "Latin1", "Base64"}

func symToggle(name, def string, options []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "toggleString", Value: map[string]any{"option": def, "string": ""}, Options: options}
}
func symOption(name, def string, options []string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: def, Options: options}
}
func symBytes(args []any, i int, def string) ([]byte, error) {
	return decodeToggleBytes(engine.ArgToggle(args, i, def, ""))
}
func symRunner(fn func([]any, []byte) ([]byte, error)) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, e := io.ReadAll(io.LimitReader(r, engine.MaxTextInput+1))
			if e != nil {
				return e
			}
			if len(b) > engine.MaxTextInput {
				return engine.ErrLimitExceeded
			}
			b, e = fn(args, b)
			if e != nil {
				return e
			}
			_, e = w.Write(b)
			return e
		}), nil
	}
}
func symHash(s string) (func() hash.Hash, error) {
	switch s {
	case "MD5":
		return md5.New, nil
	case "SHA1":
		return sha1.New, nil
	case "SHA224":
		return sha256.New224, nil
	case "SHA256":
		return sha256.New, nil
	case "SHA384":
		return sha512.New384, nil
	case "SHA512":
		return sha512.New, nil
	case "SHA512/224":
		return sha512.New512_224, nil
	case "SHA512/256":
		return sha512.New512_256, nil
	}
	return nil, fmt.Errorf("unsupported hash %q", s)
}
func registerSymmetricExtra(reg *engine.Registry) {
	for _, alg := range []string{"AES", "DES", "Triple DES"} {
		for _, dec := range []bool{false, true} {
			symRegisterBlock(reg, alg, dec)
		}
	}
	symRegisterKDF(reg)
	symRegisterHKDF(reg)
}
func symRegisterBlock(reg *engine.Registry, alg string, dec bool) {
	action := "Encrypt"
	input, output := "Raw", "Hex"
	if dec {
		action = "Decrypt"
		input, output = "Hex", "Raw"
	}
	name := alg + " " + action
	modes := []string{"CBC", "CFB", "OFB", "CTR", "ECB"}
	if alg == "AES" {
		modes = []string{"CBC", "CFB", "OFB", "CTR", "GCM", "ECB", "CBC/NoPadding", "ECB/NoPadding"}
	}
	ing := []engine.Ingredient{symToggle("Key", "Hex", symEnc), symToggle("IV", "Hex", symEnc), symOption("Mode", "CBC", modes), symOption("Input", input, []string{input, output}), symOption("Output", output, []string{output, input})}
	if alg == "AES" {
		if dec {
			ing = append(ing, symToggle("GCM Tag", "Hex", symEnc))
		}
		ing = append(ing, symToggle("Additional Authenticated Data", "Hex", symEnc))
	}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ing, Runner: symStreamingRunner(alg, dec, input, output, symRunner(func(args []any, b []byte) ([]byte, error) {
		key, e := symBytes(args, 0, "Hex")
		if e != nil {
			return nil, e
		}
		iv, e := symBytes(args, 1, "Hex")
		if e != nil {
			return nil, e
		}
		mode := engine.ArgString(args, 2, "CBC")
		if engine.ArgString(args, 3, input) == "Hex" {
			b, e = hex.DecodeString(strings.TrimSpace(string(b)))
			if e != nil {
				return nil, e
			}
		}
		var block cipher.Block
		switch alg {
		case "AES":
			block, e = aes.NewCipher(key)
		case "DES":
			block, e = des.NewCipher(key)
		case "Triple DES":
			if len(key) == 16 {
				key = append(append([]byte{}, key...), key[:8]...)
			}
			block, e = des.NewTripleDESCipher(key)
		}
		if e != nil {
			return nil, e
		}
		size := block.BlockSize()
		if mode == "GCM" {
			if len(iv) == 0 {
				return nil, fmt.Errorf("empty GCM nonce")
			}
			var a cipher.AEAD
			a, e = cipher.NewGCMWithNonceSize(block, len(iv))
			if e != nil {
				return nil, e
			}
			ai := 5
			var tag []byte
			if dec {
				tag, e = symBytes(args, 5, "Hex")
				if e != nil {
					return nil, e
				}
				ai = 6
			}
			aad, e := symBytes(args, ai, "Hex")
			if e != nil {
				return nil, e
			}
			if dec {
				b = append(b, tag...)
				b, e = a.Open(nil, iv, b, aad)
				if e != nil {
					return nil, e
				}
			} else {
				b = a.Seal(nil, iv, b, aad)
				tag = b[len(b)-a.Overhead():]
				b = b[:len(b)-a.Overhead()]
				if engine.ArgString(args, 4, output) == "Hex" {
					return []byte(hex.EncodeToString(b) + "\n\nTag: " + hex.EncodeToString(tag)), nil
				}
				return append(append(b, []byte("\n\nTag: ")...), tag...), nil
			}
		} else {
			base := strings.Split(mode, "/")[0]
			if base != "ECB" && len(iv) != size {
				return nil, fmt.Errorf("invalid IV length")
			}
			switch base {
			case "CBC", "ECB":
				if !dec && !strings.HasSuffix(mode, "/NoPadding") {
					n := size - len(b)%size
					for i := 0; i < n; i++ {
						b = append(b, byte(n))
					}
				}
				if len(b)%size != 0 || (dec && len(b) == 0) {
					return nil, fmt.Errorf("invalid block length")
				}
				out := make([]byte, len(b))
				if base == "CBC" {
					if dec {
						cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, b)
					} else {
						cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, b)
					}
				} else {
					for i := 0; i < len(b); i += size {
						if dec {
							block.Decrypt(out[i:], b[i:])
						} else {
							block.Encrypt(out[i:], b[i:])
						}
					}
				}
				b = out
				if dec && !strings.HasSuffix(mode, "/NoPadding") {
					n := int(b[len(b)-1])
					if n == 0 || n > size || n > len(b) {
						return nil, fmt.Errorf("invalid padding")
					}
					for _, v := range b[len(b)-n:] {
						if int(v) != n {
							return nil, fmt.Errorf("invalid padding")
						}
					}
					b = b[:len(b)-n]
				}
			case "CTR", "CFB", "OFB":
				out := make([]byte, len(b))
				var stream cipher.Stream
				switch base {
				case "CTR":
					stream = cipher.NewCTR(block, iv)
				case "OFB":
					stream = cipher.NewOFB(block, iv)
				case "CFB":
					if dec {
						stream = cipher.NewCFBDecrypter(block, iv)
					} else {
						stream = cipher.NewCFBEncrypter(block, iv)
					}
				}
				stream.XORKeyStream(out, b)
				b = out
			default:
				return nil, fmt.Errorf("unsupported mode %q", mode)
			}
		}
		if engine.ArgString(args, 4, output) == "Hex" {
			return []byte(hex.EncodeToString(b)), nil
		}
		return b, nil
	}))})
}
func symRegisterKDF(reg *engine.Registry) {
	hashes := []string{"SHA1", "SHA256", "SHA384", "SHA512", "MD5"}
	for _, name := range []string{"Derive PBKDF2 key", "Derive EVP key"} {
		name := name
		ing := []engine.Ingredient{symToggle("Passphrase", "UTF8", []string{"UTF8", "Latin1", "Hex", "Base64"}), {Name: "Key size", Type: "number", Value: 128}, {Name: "Iterations", Type: "number", Value: 1}, symOption("Hashing function", "SHA1", hashes), symToggle("Salt", "Hex", symEnc)}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Key derivation", Supported: name == "Derive PBKDF2 key", InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return symRunner(func(args []any, _ []byte) ([]byte, error) {
				pass, e := symBytes(args, 0, "UTF8")
				if e != nil {
					return nil, e
				}
				bits := engine.ArgInt(args, 1, 128)
				iter := engine.ArgInt(args, 2, 1)
				if bits <= 0 || bits%8 != 0 || iter <= 0 {
					return nil, fmt.Errorf("invalid key size or iterations")
				}
				h, e := symHash(engine.ArgString(args, 3, "SHA1"))
				if e != nil {
					return nil, e
				}
				salt, e := symBytes(args, 4, "Hex")
				if e != nil {
					return nil, e
				}
				var out []byte
				if name == "Derive PBKDF2 key" {
					out, e = symPBKDF2(ctx, h, pass, salt, iter, bits/8)
					if e != nil {
						return nil, e
					}
				} else {
					var prev []byte
					for len(out) < bits/8 {
						if ctx.Err() != nil {
							return nil, ctx.Err()
						}
						x := h()
						x.Write(prev)
						x.Write(pass)
						x.Write(salt)
						prev = x.Sum(nil)
						for i := 1; i < iter; i++ {
							if i%1024 == 0 && ctx.Err() != nil {
								return nil, ctx.Err()
							}
							x = h()
							x.Write(prev)
							prev = x.Sum(nil)
						}
						out = append(out, prev...)
					}
					out = out[:bits/8]
				}
				return []byte(hex.EncodeToString(out)), nil
			})(ctx, args, in, env)
		}})
	}
}

func symRegisterHKDF(reg *engine.Registry) {
	opts := []string{"Hex", "Decimal", "Base64", "UTF8", "Latin1"}
	hashes := []string{"MD2", "MD4", "MD5", "SHA0", "SHA1", "SHA224", "SHA256", "SHA384", "SHA512", "SHA512/224", "SHA512/256", "RIPEMD128", "RIPEMD160", "RIPEMD256", "RIPEMD320", "HAS160", "Whirlpool", "Whirlpool-0", "Whirlpool-T", "Snefru"}
	register(reg, engine.Operation{ID: "Derive_HKDF_key", Name: "Derive HKDF key", Category: "Key derivation", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{symToggle("Salt", "Hex", opts), symToggle("Info", "Hex", opts), symOption("Hashing function", "SHA256", hashes), symOption("Extract mode", "with salt", []string{"with salt", "no salt", "skip"}), {Name: "L (number of output octets)", Type: "number", Value: 16}}, Runner: symRunner(func(args []any, b []byte) ([]byte, error) {
		salt, e := symBytes(args, 0, "Hex")
		if e != nil {
			return nil, e
		}
		info, e := symBytes(args, 1, "Hex")
		if e != nil {
			return nil, e
		}
		h, e := symHash(engine.ArgString(args, 2, "SHA256"))
		if e != nil {
			return nil, e
		}
		n := engine.ArgInt(args, 4, 16)
		if n < 0 || n > 255*h().Size() {
			return nil, fmt.Errorf("invalid output length")
		}
		mode := engine.ArgString(args, 3, "with salt")
		var out []byte
		switch mode {
		case "skip":
			out, e = symHKDFExpand(h, b, info, n)
		case "no salt":
			out, e = symHKDF(h, b, nil, info, n)
		case "with salt":
			out, e = symHKDF(h, b, salt, info, n)
		default:
			return nil, fmt.Errorf("invalid extract mode")
		}
		if e != nil {
			return nil, e
		}
		return []byte(hex.EncodeToString(out)), nil
	})})
}

func symPBKDF2(ctx context.Context, h func() hash.Hash, pass, salt []byte, iterations, length int) ([]byte, error) {
	var out []byte // grows, so that a huge key size can still be stopped
	// One HMAC, so a long passphrase is hashed once and not in every iteration.
	mac := hmac.New(h, pass)
	for block := uint32(1); len(out) < length; block++ {
		if ctx.Err() != nil {
			return nil, ctx.Err() // few iterations but a long key still has many blocks
		}
		mac.Reset()
		mac.Write(salt)
		mac.Write([]byte{byte(block >> 24), byte(block >> 16), byte(block >> 8), byte(block)})
		u := mac.Sum(nil)
		t := append([]byte(nil), u...)
		for i := 1; i < iterations; i++ {
			if i%1024 == 0 && ctx.Err() != nil {
				return nil, ctx.Err()
			}
			mac.Reset()
			mac.Write(u)
			u = mac.Sum(nil)
			for j := range t {
				t[j] ^= u[j]
			}
		}
		out = append(out, t...)
	}
	return out[:length], nil
}
func symHKDF(h func() hash.Hash, input, salt, info []byte, n int) ([]byte, error) {
	mac := hmac.New(h, salt)
	mac.Write(input)
	return symHKDFExpand(h, mac.Sum(nil), info, n)
}
func symHKDFExpand(h func() hash.Hash, key, info []byte, n int) ([]byte, error) {
	out := make([]byte, 0, n)
	var last []byte
	for i := 1; len(out) < n; i++ {
		mac := hmac.New(h, key)
		mac.Write(last)
		mac.Write(info)
		mac.Write([]byte{byte(i)})
		last = mac.Sum(nil)
		out = append(out, last...)
	}
	return out[:n], nil
}
