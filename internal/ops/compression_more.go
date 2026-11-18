package ops

import (
	"context"
	"fmt"
	"io"

	"cyberchefgo/internal/engine"
)

// registerCompressionMore registers the remaining official Compression
// operations. Unzip and Untar emit a byte-stream representation of the file
// list: one header line per entry ("name<TAB>size<TAB>type<LF>") followed by
// exactly `size` raw content bytes for regular files. This keeps the output
// self-delimiting and allows both operations to run with bounded memory.
func registerCompressionMore(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Bzip2_Compress", Name: "Bzip2 Compress", Category: "Compression",
		Description: "Compresses data with the Burrows-Wheeler bzip2 algorithm using a pure-Go encoder.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Block size (100s of kb)", Type: "number", Value: float64(9), Min: floatPtr(1), Max: floatPtr(9)},
			{Name: "Work factor", Type: "number", Value: float64(30), Hint: "Accepted for recipe compatibility; the Go encoder chooses its own work factor"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			level := engine.ArgInt(args, 0, 9)
			if level < 1 || level > 9 {
				return nil, fmt.Errorf("block size must be between 1 and 9")
			}
			return compressionMoreCompressStream(ctx, in, func(w io.Writer) (io.WriteCloser, error) {
				return compressionMoreNewBzip2Writer(w, level)
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "LZ4_Compress", Name: "LZ4 Compress", Category: "Compression",
		Description: "Compresses data into a standard LZ4 frame (4 MiB blocks, no checksums), matching CyberChef's lz4js output.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return compressionMoreCompressStream(ctx, in, compressionMoreNewLZ4Writer), nil
		},
	})
	register(reg, engine.Operation{
		ID: "LZ4_Decompress", Name: "LZ4 Decompress", Category: "Compression",
		Description: "Decompresses a standard LZ4 frame with expansion and ratio limits.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return compressionMoreDecompressStream(ctx, in, env, func(r io.Reader) (io.Reader, error) {
				return compressionMoreLZ4Reader(r), nil
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "LZMA_Compress", Name: "LZMA Compress", Category: "Compression",
		Description: "Compresses data into a classic LZMA stream with a 13-byte property header, compatible with LZMA-JS.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Compression Mode", Type: "option", Value: "7", Options: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}, Hint: "Approximate: selects the Go encoder's match finder"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			mode := 7
			switch engine.ArgString(args, 0, "7") {
			case "1", "2", "3", "4", "5", "6", "7", "8", "9":
				mode = engine.ArgInt(args, 0, 7)
			}
			return compressionMoreCompressStream(ctx, in, func(w io.Writer) (io.WriteCloser, error) {
				return compressionMoreNewLZMAWriter(w, mode)
			}), nil
		},
	})
	register(reg, engine.Operation{
		ID: "LZMA_Decompress", Name: "LZMA Decompress", Category: "Compression",
		Description: "Decompresses a classic LZMA stream with expansion and ratio limits.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return compressionMoreDecompressStream(ctx, in, env, func(r io.Reader) (io.Reader, error) {
				return compressionMoreLZMAReader(r)
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "LZNT1_Decompress", Name: "LZNT1 Decompress", Category: "Compression",
		Description: "Decompresses the MS-XCA LZNT1 format used by Windows NTFS compression (RtlDecompressBuffer).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return compressionMoreMaterialized(ctx, in, env, engine.MaxOutput, func(data []byte) ([]byte, error) {
				return compressionMoreLZNT1(data, engine.MaxOutput)
			})
		},
	})

	register(reg, engine.Operation{
		ID: "LZString_Compress", Name: "LZString Compress", Category: "Compression",
		Description: "Compresses text with lz-string. Output is the UTF-8/WTF-8 encoding of the resulting string.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Compression Format", Type: "option", Value: "default", Options: compressionMoreLZStringFormats},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			format := compressionMoreLZStringFormat(args)
			return compressionMoreMaterialized(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				units, err := compressionMoreUTF8ToUnits(data)
				if err != nil {
					return nil, err
				}
				out, err := compressionMoreLZStringCompress(units, format)
				if err != nil {
					return nil, err
				}
				return compressionMoreUnitsToUTF8(out), nil
			})
		},
	})
	register(reg, engine.Operation{
		ID: "LZString_Decompress", Name: "LZString Decompress", Category: "Compression",
		Description: "Decompresses lz-string data. Input is interpreted as the UTF-8/WTF-8 encoding of the compressed string.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Compression Format", Type: "option", Value: "default", Options: compressionMoreLZStringFormats},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			format := compressionMoreLZStringFormat(args)
			return compressionMoreMaterialized(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				units, err := compressionMoreUTF8ToUnits(data)
				if err != nil {
					return nil, err
				}
				out, err := compressionMoreLZStringDecompress(units, format)
				if err != nil {
					return nil, err
				}
				return compressionMoreUnitsToUTF8(out), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Untar", Name: "Untar", Category: "Compression",
		Description: "Unpacks a tarball into a byte stream: each entry is a 'name<TAB>size<TAB>type<LF>' line followed by exactly size raw bytes for regular files.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return compressionMoreUntar(ctx, in, env), nil
		},
	})
	register(reg, engine.Operation{
		ID: "Unzip", Name: "Unzip", Category: "Compression",
		Description: "Unpacks a ZIP archive into a byte stream: each entry is a 'name<TAB>size<TAB>type<LF>' line followed by exactly size raw bytes. Traditional ZIP password encryption is supported.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Password", Type: "binaryString", Value: ""},
			{Name: "Verify result", Type: "boolean", Value: false, Hint: "CRC-32 is always verified when the archive provides a checksum"},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			password := engine.ArgString(args, 0, "")
			return compressionMoreUnzip(ctx, in, env, []byte(password)), nil
		},
	})

	register(reg, engine.Operation{
		ID: "XPRESS_Decompress", Name: "XPRESS Decompress", Category: "Compression",
		Description: "Decompresses the MS-XCA XPRESS plain LZ77 format (RtlDecompressBuffer with COMPRESSION_FORMAT_XPRESS).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return compressionMoreMaterialized(ctx, in, env, engine.MaxOutput, func(data []byte) ([]byte, error) {
				return compressionMoreXpress(data, engine.MaxOutput)
			})
		},
	})
	register(reg, engine.Operation{
		ID: "XPRESS_LZ77+Huffman_Decompress", Name: "XPRESS LZ77+Huffman Decompress", Category: "Compression",
		Description: "Decompresses the MS-XCA XPRESS LZ77+Huffman format used by WIM and WOF; the decompressed size must be supplied.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Decompressed size", Type: "number", Value: float64(4096), Min: floatPtr(1)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			size := engine.ArgInt(args, 0, 4096)
			return compressionMoreMaterialized(ctx, in, env, engine.MaxOutput, func(data []byte) ([]byte, error) {
				return compressionMoreXpressHuffman(data, size, engine.MaxOutput)
			})
		},
	})
}

// compressionMoreMaterialized materializes the input with a default limit and
// applies fn to it. It is the shared entry point for the non-streaming codecs.
func compressionMoreMaterialized(ctx context.Context, in *engine.Stream, env *engine.Env, max int64, fn func([]byte) ([]byte, error)) (*engine.Stream, error) {
	data, err := materialize(ctx, in, env, max)
	if err != nil {
		return nil, err
	}
	out, err := fn(data)
	if err != nil {
		return nil, err
	}
	return engine.FromBytes(out), nil
}

// compressionMoreCompressStream pipes the input through a streaming compressor.
func compressionMoreCompressStream(ctx context.Context, in *engine.Stream, newWriter func(io.Writer) (io.WriteCloser, error)) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		zw, err := newWriter(w)
		if err != nil {
			return err
		}
		buf := make([]byte, engine.BufSize)
		for {
			if err := ctx.Err(); err != nil {
				_ = zw.Close()
				return err
			}
			n, rerr := r.Read(buf)
			if n > 0 {
				if _, err := zw.Write(buf[:n]); err != nil {
					_ = zw.Close()
					return err
				}
			}
			if rerr == io.EOF {
				return zw.Close()
			}
			if rerr != nil {
				_ = zw.Close()
				return rerr
			}
		}
	})
}

// compressionMoreDecompressStream builds a decompressing reader from r and
// copies it to the output through the standard expansion limiter.
func compressionMoreDecompressStream(ctx context.Context, in *engine.Stream, env *engine.Env, newReader func(io.Reader) (io.Reader, error)) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		dec, err := newReader(r)
		if err != nil {
			return err
		}
		limited := &engine.ExpandLimitReader{
			R: dec, Ctx: ctx, Input: in.SizeHint,
			Limit: env.MaxOutput, MaxRatio: env.MaxExpand,
		}
		_, err = io.CopyBuffer(w, limited, make([]byte, engine.BufSize))
		return err
	})
}
