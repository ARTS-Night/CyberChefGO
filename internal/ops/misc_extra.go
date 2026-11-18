package ops

import (
	"archive/tar"
	"archive/zip"
	"compress/bzip2"
	"compress/flate"
	"context"
	"fmt"
	"io"
	"regexp"

	"cyberchefgo/internal/engine"
)

func registerMiscExtra(reg *engine.Registry) {
	types := []string{"Dynamic Huffman Coding", "Fixed Huffman Coding", "None (Store)"}
	register(reg, engine.Operation{ID: "Raw_Deflate", Name: "Raw Deflate", Category: "Compression", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Compression type", Type: "option", Value: types[0], Options: types}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		level := flate.DefaultCompression
		switch engine.ArgString(args, 0, types[0]) {
		case types[1]:
			level = flate.BestSpeed
		case types[2]:
			level = flate.NoCompression
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			z, err := flate.NewWriter(w, level)
			if err != nil {
				return err
			}
			_, err = io.CopyBuffer(z, r, make([]byte, engine.BufSize))
			if err != nil {
				_ = z.Close()
				return err
			}
			return z.Close()
		}), nil
	}})
	register(reg, engine.Operation{ID: "Raw_Inflate", Name: "Raw Inflate", Category: "Compression", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{
		{Name: "Start index", Type: "number", Value: float64(0), Min: floatPtr(0)}, {Name: "Initial output buffer size", Type: "number", Value: float64(0), Hint: "Ignored by Go"}, {Name: "Buffer expansion type", Type: "option", Value: "Adaptive", Options: []string{"Adaptive", "Block"}, Hint: "Ignored by Go"}, {Name: "Resize buffer after decompression", Type: "boolean", Value: false, Hint: "Ignored by Go"}, {Name: "Verify result", Type: "boolean", Value: false, Hint: "Ignored by Go"},
	}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		start := engine.ArgInt(args, 0, 0)
		if start < 0 {
			return nil, fmt.Errorf("invalid start index")
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			if start > 0 {
				if _, err := io.CopyN(io.Discard, r, int64(start)); err != nil {
					return fmt.Errorf("invalid start index: %w", err)
				}
			}
			z := flate.NewReader(r)
			defer z.Close()
			_, err := io.CopyBuffer(w, &engine.ExpandLimitReader{R: z, Ctx: ctx, Input: in.SizeHint - int64(start), Limit: env.MaxOutput, MaxRatio: env.MaxExpand}, make([]byte, engine.BufSize))
			return err
		}), nil
	}})
	register(reg, engine.Operation{ID: "Bzip2_Decompress", Name: "Bzip2 Decompress", Category: "Compression", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Use low-memory, slower decompression algorithm", Type: "boolean", Value: false, Hint: "Ignored by Go"}}, Runner: func(ctx context.Context, _ []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			_, err := io.CopyBuffer(w, &engine.ExpandLimitReader{R: bzip2.NewReader(r), Ctx: ctx, Input: in.SizeHint, Limit: env.MaxOutput, MaxRatio: env.MaxExpand}, make([]byte, engine.BufSize))
			return err
		}), nil
	}})
	register(reg, engine.Operation{ID: "Zip", Name: "Zip", Category: "Compression", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Filename", Type: "string", Value: "file.txt"}, {Name: "Comment", Type: "string", Value: ""}, {Name: "Password", Type: "binaryString", Value: "", Hint: "Encrypted ZIP archives are not supported"}, {Name: "Compression method", Type: "option", Value: "Deflate", Options: []string{"Deflate", "None (Store)"}}, {Name: "Operating system", Type: "option", Value: "MSDOS", Options: []string{"MSDOS", "Unix", "Macintosh"}}, {Name: "Compression type", Type: "option", Value: types[0], Options: types}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		if engine.ArgString(args, 2, "") != "" {
			return nil, fmt.Errorf("encrypted ZIP archives are not supported")
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			z := zip.NewWriter(w)
			h := &zip.FileHeader{Name: engine.ArgString(args, 0, "file.txt"), Comment: engine.ArgString(args, 1, ""), Method: zip.Deflate}
			switch engine.ArgString(args, 4, "MSDOS") {
			case "Unix":
				h.CreatorVersion = 3 << 8
			case "Macintosh":
				h.CreatorVersion = 7 << 8
			}
			if engine.ArgString(args, 3, "Deflate") == "None (Store)" {
				h.Method = zip.Store
			}
			level := flate.DefaultCompression
			switch engine.ArgString(args, 5, types[0]) {
			case types[1]:
				level = flate.BestSpeed
			case types[2]:
				level = flate.NoCompression
			}
			z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, level) })
			f, err := z.CreateHeader(h)
			if err != nil {
				return err
			}
			if _, err = io.CopyBuffer(f, r, make([]byte, engine.BufSize)); err != nil {
				_ = z.Close()
				return err
			}
			return z.Close()
		}), nil
	}})
	register(reg, engine.Operation{ID: "Tar", Name: "Tar", Category: "Compression", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: []engine.Ingredient{{Name: "Filename", Type: "string", Value: "file.txt"}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			f, obj, err := env.Temp.Create("tar-input", "")
			if err != nil {
				return err
			}
			defer func() { _ = f.Close(); _ = env.Temp.Remove(obj.ID) }()
			n, err := io.CopyBuffer(f, r, make([]byte, engine.BufSize))
			if err != nil {
				return err
			}
			if _, err = f.Seek(0, io.SeekStart); err != nil {
				return err
			}
			tw := tar.NewWriter(w)
			if err = tw.WriteHeader(&tar.Header{Name: engine.ArgString(args, 0, "file.txt"), Mode: 0664, Size: n}); err != nil {
				return err
			}
			if _, err = io.CopyBuffer(tw, f, make([]byte, engine.BufSize)); err != nil {
				return err
			}
			return tw.Close()
		}), nil
	}})
	register(reg, engine.Operation{ID: "Strip_HTML_tags", Name: "Strip HTML tags", Category: "Default", Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: []engine.Ingredient{{Name: "Remove indentation", Type: "boolean", Value: true}, {Name: "Remove excess line breaks", Type: "boolean", Value: true}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) {
			s := string(b)
			for {
				t := miscTags.ReplaceAllString(s, "")
				if t == s {
					break
				}
				s = t
			}
			if engine.ArgBool(args, 0, true) {
				s = miscIndent.ReplaceAllString(s, "\n")
			}
			if engine.ArgBool(args, 1, true) {
				s = miscFirstLine.ReplaceAllString(s, "")
				s = miscBlankLines.ReplaceAllString(s, "\n")
			}
			return []byte(s), nil
		})
	}})
}

var miscTags = regexp.MustCompile(`<[^>]+>`)
var miscIndent = regexp.MustCompile(`\n[ \f\t]+`)
var miscFirstLine = regexp.MustCompile(`^[\s]*\n`)
var miscBlankLines = regexp.MustCompile(`(\n\s*){2,}`)
