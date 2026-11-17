package ops

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/hex"
	"fmt"
	"hash"
	"io"

	"cyberchefgo/internal/engine"
)

func registerCrypto(reg *engine.Registry) {
	registerXOR(reg)
	registerROT13(reg)
	registerHashes(reg)
}

func registerXOR(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "XOR", Name: "XOR", Category: "Encryption / Logic",
		Description: "XOR the input with a repeating key. Supports the four CyberChef schemes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Key", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": ""}, Options: []string{"Hex", "Decimal", "Binary", "Base64", "UTF8", "Latin1"}},
			{Name: "Scheme", Type: "option", Value: "Standard", Options: []string{"Standard", "Input differential", "Output differential", "Cascade"}},
			{Name: "Null preserving", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
			if err != nil {
				return nil, fmt.Errorf("XOR key: %w", err)
			}
			if len(key) == 0 {
				key = []byte{0}
			}
			scheme := engine.ArgString(args, 1, "Standard")
			nullPreserving := engine.ArgBool(args, 2, false)
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				idx := 0
				buf := make([]byte, engine.BufSize)
				// Cascade needs one byte of lookahead.
				var cascadeCurrent byte
				var cascadeHave bool
				process := func(b, k byte) error {
					x := b ^ k
					preserve := nullPreserving && (b == 0 || b == k)
					if preserve {
						x = b
					}
					if _, err := w.Write([]byte{x}); err != nil {
						return err
					}
					if scheme == "Input differential" && !preserve {
						key[idx] = b
					} else if scheme == "Output differential" && !preserve {
						key[idx] = x
					}
					idx = (idx + 1) % len(key)
					return nil
				}
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					for i := 0; i < n; i++ {
						if scheme == "Cascade" {
							if cascadeHave {
								if e := process(cascadeCurrent, buf[i]); e != nil {
									return e
								}
							}
							cascadeCurrent, cascadeHave = buf[i], true
							continue
						}
						k := key[idx]
						if e := process(buf[i], k); e != nil {
							return e
						}
					}
					if err == io.EOF {
						if scheme == "Cascade" && cascadeHave {
							if e := process(cascadeCurrent, 0); e != nil {
								return e
							}
						}
						return nil
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})
}

func registerROT13(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "ROT13", Name: "ROT13", Category: "Encryption / Logic",
		Description: "Caesar rotation of alphabetic characters (and optionally digits).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Rotate lower case chars", Type: "boolean", Value: true},
			{Name: "Rotate upper case chars", Type: "boolean", Value: true},
			{Name: "Rotate numbers", Type: "boolean", Value: false},
			{Name: "Amount", Type: "number", Value: float64(13)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			lower := engine.ArgBool(args, 0, true)
			upper := engine.ArgBool(args, 1, true)
			numbers := engine.ArgBool(args, 2, false)
			amount := engine.ArgInt(args, 3, 13)
			amountNumbers := amount
			if amount < 0 {
				amount = 26 - ((-amount) % 26)
				amountNumbers = 10 - ((-amountNumbers) % 10)
			}
			return transform(ctx, in, func(b []byte) ([]byte, error) {
				out := make([]byte, len(b))
				copy(out, b)
				for i, c := range out {
					switch {
					case upper && c >= 'A' && c <= 'Z':
						out[i] = 'A' + (c-'A'+byte(amount%26))%26
					case lower && c >= 'a' && c <= 'z':
						out[i] = 'a' + (c-'a'+byte(amount%26))%26
					case numbers && c >= '0' && c <= '9':
						out[i] = '0' + (c-'0'+byte(amountNumbers%10))%10
					}
				}
				return out, nil
			}), nil
		},
	})
}

func hashRunner(ctx context.Context, args []any, in *engine.Stream, newHash func() hash.Hash) (*engine.Stream, error) {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		h := newHash()
		buf := make([]byte, engine.BufSize)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			n, err := r.Read(buf)
			if n > 0 {
				if _, werr := h.Write(buf[:n]); werr != nil {
					return werr
				}
			}
			if err == io.EOF {
				_, werr := fmt.Fprint(w, hex.EncodeToString(h.Sum(nil)))
				return werr
			}
			if err != nil {
				return err
			}
		}
	}), nil
}

func registerHashes(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "MD5", Name: "MD5", Category: "Hashing",
		Description: "MD5 message digest (not collision resistant).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return hashRunner(ctx, args, in, md5.New)
		},
	})
	register(reg, engine.Operation{
		ID: "SHA1", Name: "SHA1", Category: "Hashing",
		Description: "SHA-1 message digest.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return hashRunner(ctx, args, in, sha1.New)
		},
	})
	register(reg, engine.Operation{
		ID: "SHA2", Name: "SHA2", Category: "Hashing",
		Description: "SHA-2 family. Go's standard implementation uses the standard round counts.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "option", Value: "512", Options: []string{"512", "384", "256", "224", "512/256", "512/224"}},
			{Name: "Rounds (SHA-256)", Type: "number", Value: float64(64), Min: floatPtr(16), Hint: "Fixed in Go; accepted for recipe compatibility"},
			{Name: "Rounds (SHA-512)", Type: "number", Value: float64(160), Min: floatPtr(32), Hint: "Fixed in Go; accepted for recipe compatibility"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			size := engine.ArgString(args, 0, "512")
			var fn func() hash.Hash
			switch size {
			case "512":
				fn = sha512.New
			case "384":
				fn = sha512.New384
			case "256":
				fn = sha256.New
			case "224":
				fn = sha256.New224
			case "512/256":
				fn = sha512.New512_256
			case "512/224":
				fn = sha512.New512_224
			default:
				return nil, fmt.Errorf("unsupported SHA2 size %q", size)
			}
			return hashRunner(ctx, args, in, fn)
		},
	})
	for _, entry := range []struct {
		id, name, size string
	}{{"SHA256", "SHA-256", "256"}, {"SHA512", "SHA-512", "512"}} {
		id, name, size := entry.id, entry.name, entry.size
		register(reg, engine.Operation{
			ID: id, Name: name, Category: "Hashing",
			Description: "Convenience alias for SHA2 with a fixed digest size.",
			Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
			Ingredients: []engine.Ingredient{},
			Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
				return reg.GetMust("SHA2").Runner(ctx, []any{size}, in, env)
			},
		})
	}
}
