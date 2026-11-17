package ops

import (
	"compress/gzip"
	"compress/zlib"
	"context"
	"fmt"
	"io"

	"cyberchefgo/internal/engine"
)

func registerCompression(reg *engine.Registry) {
	compressionTypes := []string{"Dynamic Huffman Coding", "Fixed Huffman Coding", "None (Store)"}
	register(reg, engine.Operation{
		ID: "Gzip", Name: "Gzip", Category: "Compression",
		Description: "Compresses data with gzip headers using a streaming deflate writer.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Compression type", Type: "option", Value: "Dynamic Huffman Coding", Options: compressionTypes},
			{Name: "Filename (optional)", Type: "string", Value: ""},
			{Name: "Comment (optional)", Type: "string", Value: ""},
			{Name: "Include file checksum", Type: "boolean", Value: false, Hint: "Not supported by Go's gzip writer"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			level := gzip.DefaultCompression
			switch engine.ArgString(args, 0, "Dynamic Huffman Coding") {
			case "Fixed Huffman Coding":
				level = gzip.BestSpeed
			case "None (Store)":
				level = gzip.NoCompression
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				gw, err := gzip.NewWriterLevel(w, level)
				if err != nil {
					return err
				}
				gw.Header.Name = engine.ArgString(args, 1, "")
				gw.Header.Comment = engine.ArgString(args, 2, "")
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						_ = gw.Close()
						return err
					}
					n, err := r.Read(buf)
					if n > 0 {
						if _, werr := gw.Write(buf[:n]); werr != nil {
							_ = gw.Close()
							return werr
						}
					}
					if err == io.EOF {
						return gw.Close()
					}
					if err != nil {
						_ = gw.Close()
						return err
					}
				}
			}), nil
		},
	})
	register(reg, engine.Operation{
		ID: "Gunzip", Name: "Gunzip", Category: "Compression",
		Description: "Decompresses gzip data with expansion and ratio limits.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				gr, err := gzip.NewReader(r)
				if err != nil {
					return fmt.Errorf("invalid gzip data: %w", err)
				}
				defer gr.Close()
				limited := &engine.ExpandLimitReader{
					R: gr, Ctx: ctx, Input: in.SizeHint,
					Limit: env.MaxOutput, MaxRatio: env.MaxExpand,
				}
				buf := make([]byte, engine.BufSize)
				for {
					n, err := limited.Read(buf)
					if n > 0 {
						if _, werr := w.Write(buf[:n]); werr != nil {
							return werr
						}
					}
					if err == io.EOF {
						return nil
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "Zlib_Deflate", Name: "Zlib Deflate", Category: "Compression",
		Description: "Compresses data with zlib headers using a streaming deflate writer.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Compression type", Type: "option", Value: "Dynamic Huffman Coding", Options: compressionTypes},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			level := zlib.DefaultCompression
			switch engine.ArgString(args, 0, "Dynamic Huffman Coding") {
			case "Fixed Huffman Coding":
				level = zlib.BestSpeed
			case "None (Store)":
				level = zlib.NoCompression
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				zw, err := zlib.NewWriterLevel(w, level)
				if err != nil {
					return err
				}
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						_ = zw.Close()
						return err
					}
					n, err := r.Read(buf)
					if n > 0 {
						if _, werr := zw.Write(buf[:n]); werr != nil {
							_ = zw.Close()
							return werr
						}
					}
					if err == io.EOF {
						return zw.Close()
					}
					if err != nil {
						_ = zw.Close()
						return err
					}
				}
			}), nil
		},
	})
	register(reg, engine.Operation{
		ID: "Zlib_Inflate", Name: "Zlib Inflate", Category: "Compression",
		Description: "Decompresses zlib data with expansion and ratio limits.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Start index", Type: "number", Value: float64(0), Min: floatPtr(0)},
			{Name: "Initial output buffer size", Type: "number", Value: float64(0), Hint: "Accepted for recipe compatibility; ignored by Go"},
			{Name: "Buffer expansion type", Type: "option", Value: "Adaptive", Options: []string{"Adaptive", "Block"}, Hint: "Ignored by Go"},
			{Name: "Resize buffer after decompression", Type: "boolean", Value: false, Hint: "Ignored by Go"},
			{Name: "Verify result", Type: "boolean", Value: false, Hint: "Ignored by Go"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			start := engine.ArgInt(args, 0, 0)
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				if start > 0 {
					if _, err := io.CopyN(io.Discard, r, int64(start)); err != nil {
						return fmt.Errorf("invalid start index: %w", err)
					}
				}
				zr, err := zlib.NewReader(r)
				if err != nil {
					return fmt.Errorf("invalid zlib data: %w", err)
				}
				defer zr.Close()
				limited := &engine.ExpandLimitReader{
					R: zr, Ctx: ctx, Input: in.SizeHint - int64(start),
					Limit: env.MaxOutput, MaxRatio: env.MaxExpand,
				}
				buf := make([]byte, engine.BufSize)
				for {
					n, err := limited.Read(buf)
					if n > 0 {
						if _, werr := w.Write(buf[:n]); werr != nil {
							return werr
						}
					}
					if err == io.EOF {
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
