package ops

import (
	"context"
	"encoding/hex"
	"fmt"
	"hash"
	"hash/adler32"
	"io"

	"cyberchefgo/internal/engine"
)

func registerHashesExtra(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "Adler-32_Checksum", Name: "Adler-32 Checksum", Category: "Hashing", Description: "Adler-32 checksum.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return hashRunner(ctx, args, in, func() hash.Hash { return adler32.New() })
	}})
	for _, e := range []struct {
		id, name   string
		bits, word int
	}{{"Fletcher-8_Checksum", "Fletcher-8 Checksum", 8, 1}, {"Fletcher-16_Checksum", "Fletcher-16 Checksum", 16, 1}, {"Fletcher-32_Checksum", "Fletcher-32 Checksum", 32, 2}, {"Fletcher-64_Checksum", "Fletcher-64 Checksum", 64, 4}} {
		e := e
		register(reg, engine.Operation{ID: e.id, Name: e.name, Category: "Hashing", Description: "Fletcher checksum.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				half := uint(e.bits / 2)
				mod := uint64(1)<<half - 1
				var a, b uint64
				buf := make([]byte, e.word)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := io.ReadFull(r, buf)
					if n > 0 {
						var v uint64
						for i := 0; i < n; i++ {
							v |= uint64(buf[i]) << uint(8*i)
						}
						a = (a + v) % mod
						b = (b + a) % mod
					}
					if err == io.EOF || err == io.ErrUnexpectedEOF {
						break
					}
					if err != nil {
						return err
					}
				}
				_, err := fmt.Fprintf(w, "%0*x", e.bits/4, b<<half|a)
				return err
			}), nil
		}})
	}
	register(reg, engine.Operation{ID: "TCP/IP_Checksum", Name: "TCP/IP Checksum", Category: "Hashing", Description: "Internet checksum.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			var sum uint32
			buf := make([]byte, 2)
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				n, err := io.ReadFull(r, buf)
				if n > 0 {
					v := uint32(buf[0]) << 8
					if n == 2 {
						v |= uint32(buf[1])
					}
					sum += v
					sum = (sum & 0xffff) + (sum >> 16)
				}
				if err == io.EOF || err == io.ErrUnexpectedEOF {
					break
				}
				if err != nil {
					return err
				}
			}
			sum = (sum & 0xffff) + (sum >> 16)
			_, err := fmt.Fprintf(w, "%04x", uint16(^sum))
			return err
		}), nil
	}})
	register(reg, engine.Operation{ID: "XOR_Checksum", Name: "XOR Checksum", Category: "Hashing", Description: "XOR checksum over blocks.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Blocksize", Type: "number", Value: float64(4)}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		size := engine.ArgInt(args, 0, 4)
		if size <= 0 || size > engine.MaxOutput/2 {
			return nil, fmt.Errorf("invalid block size")
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			out := make([]byte, size)
			buf := make([]byte, engine.BufSize)
			pos := 0
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				n, err := r.Read(buf)
				for _, v := range buf[:n] {
					out[pos] ^= v
					pos++
					if pos == size {
						pos = 0
					}
				}
				if err == io.EOF {
					break
				}
				if err != nil {
					return err
				}
			}
			_, err := fmt.Fprint(w, hex.EncodeToString(out))
			return err
		}), nil
	}})
}
