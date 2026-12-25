package ops

import (
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"math/bits"

	"cyberchefgo/internal/engine"
)

func finalABcrypt(ctx context.Context, password, salt []byte, rounds int) (string, error) {
	if len(salt) != 16 || rounds < 4 || rounds > maxBcryptCost {
		return "", fmt.Errorf("bcrypt requires a 16-byte salt and rounds between 4 and %d", maxBcryptCost)
	}
	hash := hashesBBcryptHash(ctx, password, salt, rounds)
	return fmt.Sprintf("$2a$%02d$%s%s", rounds, hashesBBcryptEncoding.EncodeToString(salt), hash), ctx.Err()
}

func registerFinalA(reg *engine.Registry) {
	finalARegisterGOSTMAC(reg, false)
	finalARegisterGOSTMAC(reg, true)
	register(reg, engine.Operation{ID: "Bcrypt", Name: "Bcrypt", Category: "Hashing", Description: "Hash a password using bcrypt with a random salt. Passwords are limited to their first 72 bytes.", Supported: true, InputType: "string", OutputType: "string", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Rounds", Type: "number", Value: 10}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		rounds := engine.ArgInt(args, 0, 10)
		if rounds < 4 || rounds > maxBcryptCost {
			return nil, fmt.Errorf("bcrypt rounds must be between 4 and %d", maxBcryptCost)
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			password, err := io.ReadAll(io.LimitReader(r, 72))
			if err != nil {
				return err
			}
			salt := make([]byte, 16)
			if _, err = io.ReadFull(rand.Reader, salt); err != nil {
				return err
			}
			hash, err := finalABcrypt(ctx, password, salt, rounds)
			if err != nil {
				return err
			}
			_, err = io.WriteString(w, hash)
			return err
		}), nil
	}})
	register(reg, engine.Operation{ID: "Pseudo-Random_Prime_Generator", Name: "Pseudo-Random Prime Generator", Category: "Maths", Description: "Generate random probable primes using the system cryptographic random source; input is ignored.", Supported: true, InputType: "string", OutputType: "string", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Number of primes", Type: "number", Value: 1}, {Name: "Size in bits", Type: "number", Value: 128}, {Name: "Output format", Type: "option", Value: "Decimal", Options: []string{"Decimal", "Hex"}}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		count, size, format := engine.ArgInt(args, 0, 1), engine.ArgInt(args, 1, 128), engine.ArgString(args, 2, "Decimal")
		if count < 1 || count > 1000 || size < 2 || size > 16384 {
			return nil, fmt.Errorf("prime count must be 1 to 1000 and size 2 to 16384 bits")
		}
		if format != "Decimal" && format != "Hex" {
			return nil, fmt.Errorf("unknown prime output format %q", format)
		}
		return engine.PipeTransform(ctx, in, func(_ io.Reader, w io.Writer) error {
			for i := 0; i < count; i++ {
				if err := ctx.Err(); err != nil {
					return err
				}
				p, err := rand.Prime(engine.CtxReader{Ctx: ctx, R: rand.Reader}, size)
				if err != nil {
					return err
				}
				base := 10
				if format == "Hex" {
					base = 16
				}
				if i > 0 {
					if _, err = io.WriteString(w, "\n"); err != nil {
						return err
					}
				}
				if _, err = io.WriteString(w, p.Text(base)); err != nil {
					return err
				}
			}
			return nil
		}), nil
	}})
	register(reg, engine.Operation{ID: "ROR13", Name: "ROR13", Category: "Hashing", Description: "Windows API name hash: rotate the 32-bit accumulator right by 13 and add each input byte, returning eight lowercase hexadecimal digits.", Supported: true, InputType: "bytes", OutputType: "string", Mode: "stream", Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			var h uint32
			buf := make([]byte, engine.BufSize)
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				n, err := r.Read(buf)
				for _, b := range buf[:n] {
					h = bits.RotateLeft32(h, -13) + uint32(b)
				}
				if err == io.EOF {
					_, err = io.WriteString(w, fmt.Sprintf("%08x", h))
					return err
				}
				if err != nil {
					return err
				}
			}
		}), nil
	}})

}
