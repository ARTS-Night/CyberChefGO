package ops

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/subtle"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"cyberchefgo/internal/engine"
)

var blockciphersFormats = []string{"Hex", "UTF8", "Latin1", "Base64"}

func blockciphersToggle(name, value string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "toggleString", Value: map[string]any{"option": "Hex", "string": value}, Options: blockciphersFormats}
}
func blockciphersOption(name string, values ...string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: values[0], Options: values}
}
func blockciphersRunner(fn func(context.Context, []any, []byte) ([]byte, error)) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, e := io.ReadAll(io.LimitReader(r, engine.MaxTextInput+1))
			if e != nil {
				return e
			}
			if len(b) > engine.MaxTextInput {
				return engine.ErrLimitExceeded
			}
			if e = ctx.Err(); e != nil {
				return e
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
func blockciphersBytes(args []any, i int, def string) ([]byte, error) {
	return decodeToggleBytes(engine.ArgToggle(args, i, "Hex", def))
}
func blockciphersInput(b []byte, format string) ([]byte, error) {
	switch format {
	case "Raw":
		return b, nil
	case "Hex":
		return hex.DecodeString(strings.TrimSpace(string(b)))
	default:
		return nil, fmt.Errorf("invalid input format %q", format)
	}
}
func blockciphersOutput(b []byte, format string) ([]byte, error) {
	switch format {
	case "Raw":
		return b, nil
	case "Hex":
		return []byte(hex.EncodeToString(b)), nil
	default:
		return nil, fmt.Errorf("invalid output format %q", format)
	}
}
func registerBlockCiphers(reg *engine.Registry) {
	for _, dec := range []bool{false, true} {
		blockciphersRegisterBlowfish(reg, dec)
		blockciphersRegisterRC2(reg, dec)
		blockciphersRegisterRC6(reg, dec)
		blockciphersRegisterSM4(reg, dec)
		blockciphersRegisterLS(reg, dec)
		blockciphersRegisterWrap(reg, dec)
		blockciphersRegisterGOST(reg, dec)
		blockciphersRegisterGOSTWrap(reg, dec)
		blockciphersRegisterAscon(reg, dec)
		blockciphersRegisterGeneric(reg, "Twofish", dec, func(k []byte) (cipher.Block, error) { return blockciphersNewTwofish(k) })
		blockciphersRegisterGeneric(reg, "PRESENT", dec, func(k []byte) (cipher.Block, error) { return blockciphersNewPresent(k) })
	}
}
func blockciphersRegisterBlowfish(reg *engine.Registry, dec bool) {
	action, inFmt, outFmt := "Encrypt", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Decrypt", "Hex", "Raw"
	}
	name := "Blowfish " + action
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "Blowfish encryption with selectable block mode.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("IV", ""), blockciphersOption("Mode", "CBC", "CFB", "OFB", "CTR", "ECB"), blockciphersOption("Input", inFmt, outFmt), blockciphersOption("Output", outFmt, inFmt)}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		if len(key) < 4 || len(key) > 56 {
			return nil, fmt.Errorf("Blowfish key must be 4 to 56 bytes")
		}
		iv, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		mode := engine.ArgString(args, 2, "CBC")
		b, e = blockciphersInput(b, engine.ArgString(args, 3, inFmt))
		if e != nil {
			return nil, e
		}
		block, e := blockciphersNewBlowfish(key)
		if e != nil {
			return nil, e
		}
		if mode != "ECB" && len(iv) != block.BlockSize() {
			return nil, fmt.Errorf("IV must be 8 bytes")
		}
		size := block.BlockSize()
		switch mode {
		case "CBC", "ECB":
			if !dec {
				n := size - len(b)%size
				for i := 0; i < n; i++ {
					b = append(b, byte(n))
				}
			}
			if len(b)%size != 0 || (dec && len(b) == 0) {
				return nil, fmt.Errorf("invalid block length")
			}
			out := make([]byte, len(b))
			if mode == "CBC" {
				if dec {
					cipher.NewCBCDecrypter(block, iv).CryptBlocks(out, b)
				} else {
					cipher.NewCBCEncrypter(block, iv).CryptBlocks(out, b)
				}
			} else {
				for i := 0; i < len(b); i += size {
					if i%65536 == 0 {
						if e := ctx.Err(); e != nil {
							return nil, e
						}
					}
					if dec {
						block.Decrypt(out[i:], b[i:])
					} else {
						block.Encrypt(out[i:], b[i:])
					}
				}
			}
			b = out
			if dec {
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
		case "CFB", "OFB", "CTR":
			out := make([]byte, len(b))
			var s cipher.Stream
			switch mode {
			case "CFB":
				if dec {
					s = cipher.NewCFBDecrypter(block, iv)
				} else {
					s = cipher.NewCFBEncrypter(block, iv)
				}
			case "OFB":
				s = cipher.NewOFB(block, iv)
			case "CTR":
				s = cipher.NewCTR(block, iv)
			}
			for i := 0; i < len(b); {
				if e := ctx.Err(); e != nil {
					return nil, e
				}
				end := i + 65536
				if end > len(b) {
					end = len(b)
				}
				s.XORKeyStream(out[i:end], b[i:end])
				i = end
			}
			b = out
		default:
			return nil, fmt.Errorf("invalid mode %q", mode)
		}
		return blockciphersOutput(b, engine.ArgString(args, 4, outFmt))
	})})
}
func blockciphersRegisterWrap(reg *engine.Registry, dec bool) {
	name := "AES Key Wrap"
	if dec {
		name = "AES Key Unwrap"
	}
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "RFC 3394 AES key wrap.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key (KEK)", ""), blockciphersToggle("IV", "a6a6a6a6a6a6a6a6"), blockciphersOption("Input", "Hex", "Raw"), blockciphersOption("Output", "Hex", "Raw")}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		block, e := aes.NewCipher(key)
		if e != nil {
			return nil, e
		}
		iv, e := blockciphersBytes(args, 1, "a6a6a6a6a6a6a6a6")
		if e != nil {
			return nil, e
		}
		if len(iv) != 8 {
			return nil, fmt.Errorf("IV must be 8 bytes")
		}
		b, e = blockciphersInput(b, engine.ArgString(args, 2, "Hex"))
		if e != nil {
			return nil, e
		}
		min := 16
		if dec {
			min = 24
		}
		if len(b) < min || len(b)%8 != 0 {
			return nil, fmt.Errorf("invalid key data length")
		}
		var a [8]byte
		var r []byte
		if dec {
			copy(a[:], b[:8])
			r = append([]byte(nil), b[8:]...)
		} else {
			copy(a[:], iv)
			r = append([]byte(nil), b...)
		}
		n := len(r) / 8
		var x [16]byte
		for j := 0; j < 6; j++ {
			for k := 0; k < n; k++ {
				if k%8192 == 0 {
					if e := ctx.Err(); e != nil {
						return nil, e
					}
				}
				i := k
				t := uint64(j*n + k + 1)
				if dec {
					i = n - 1 - k
					t = uint64((5-j)*n + i + 1)
				}
				copy(x[:8], a[:])
				if dec {
					binary.BigEndian.PutUint64(x[:8], binary.BigEndian.Uint64(x[:8])^t)
				}
				copy(x[8:], r[i*8:i*8+8])
				if dec {
					block.Decrypt(x[:], x[:])
				} else {
					block.Encrypt(x[:], x[:])
				}
				copy(a[:], x[:8])
				if !dec {
					binary.BigEndian.PutUint64(a[:], binary.BigEndian.Uint64(a[:])^t)
				}
				copy(r[i*8:i*8+8], x[8:])
			}
		}
		if dec {
			if subtle.ConstantTimeCompare(a[:], iv) != 1 {
				return nil, fmt.Errorf("IV mismatch")
			}
			b = r
		} else {
			b = append(a[:], r...)
		}
		return blockciphersOutput(b, engine.ArgString(args, 3, "Hex"))
	})})
}
