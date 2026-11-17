// Package ops contains the initial CyberChefGO operation implementations.
package ops

import (
	"context"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

func register(reg *engine.Registry, op engine.Operation) {
	reg.Register(op)
}

// transform applies fn to fixed-size chunks. Ops with cross-chunk state use
// their own reader implementations instead of this helper.
func transform(ctx context.Context, in *engine.Stream, fn func([]byte) ([]byte, error)) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		buf := make([]byte, engine.BufSize)
		out := make([]byte, 0, engine.BufSize+64)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			n, err := r.Read(buf)
			if n > 0 {
				out = out[:0]
				out, err2 := fnInto(fn, buf[:n], out)
				if err2 != nil {
					return err2
				}
				if _, werr := w.Write(out); werr != nil {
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
	})
}

func fnInto(fn func([]byte) ([]byte, error), p []byte, dst []byte) ([]byte, error) {
	b, err := fn(p)
	if err != nil {
		return dst, err
	}
	return append(dst, b...), nil
}

// decodeToggleBytes converts a CyberChef toggleString ingredient to bytes.
func decodeToggleBytes(t engine.ToggleValue) ([]byte, error) {
	s := strings.TrimSpace(t.String)
	switch strings.ToLower(t.Option) {
	case "", "utf8", "utf-8":
		return []byte(t.String), nil
	case "latin1":
		out := make([]byte, 0, len(t.String))
		for _, r := range t.String {
			if r > 255 {
				return nil, fmt.Errorf("latin1 key contains a character above U+00FF")
			}
			out = append(out, byte(r))
		}
		return out, nil
	case "hex":
		s = strings.NewReplacer(" ", "", "\n", "", "\t", "", "\r", "", "0x", "", "\\x", "").Replace(s)
		if len(s)%2 != 0 {
			return nil, fmt.Errorf("hex key must have an even number of digits")
		}
		return hex.DecodeString(s)
	case "base64":
		return base64DecodeAll(s, "A-Za-z0-9+/=", true)
	case "binary":
		s = strings.NewReplacer(" ", "", "\n", "", "\t", "", "\r", "", ",", "").Replace(s)
		if len(s)%8 != 0 {
			return nil, fmt.Errorf("binary key length must be a multiple of 8")
		}
		out := make([]byte, 0, len(s)/8)
		for i := 0; i < len(s); i += 8 {
			v, err := strconv.ParseUint(s[i:i+8], 2, 8)
			if err != nil {
				return nil, err
			}
			out = append(out, byte(v))
		}
		return out, nil
	case "decimal":
		parts := strings.FieldsFunc(s, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' })
		out := make([]byte, 0, len(parts))
		for _, part := range parts {
			v, err := strconv.ParseUint(strings.TrimSpace(part), 10, 8)
			if err != nil {
				return nil, err
			}
			out = append(out, byte(v))
		}
		return out, nil
	default:
		return nil, fmt.Errorf("unknown key encoding %q", t.Option)
	}
}

// parseEscapedChars implements CyberChef's binaryString / extended string
// notation for the commonly used escapes.
func parseEscapedChars(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 >= len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case '\\':
			b.WriteByte('\\')
		case 'x':
			if i+2 >= len(s) {
				return "", fmt.Errorf("incomplete \\x escape")
			}
			v, err := hex.DecodeString(s[i+1 : i+3])
			if err != nil {
				return "", fmt.Errorf("invalid \\x escape: %w", err)
			}
			b.WriteByte(v[0])
			i += 2
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String(), nil
}

// materialize writes a stream to a temporary file and reads it back. It is
// used only by operations whose semantics require the whole input.
func materialize(ctx context.Context, in *engine.Stream, env *engine.Env, max int64) ([]byte, error) {
	f, obj, err := env.Temp.Create("materialize", "")
	if err != nil {
		return nil, err
	}
	defer func() {
		_ = f.Close()
		_ = env.Temp.Remove(obj.ID)
	}()
	buf := make([]byte, engine.BufSize)
	var n int64
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		nr, err := in.Reader.Read(buf)
		if nr > 0 {
			n += int64(nr)
			if n > max {
				return nil, fmt.Errorf("%w: operation needs whole input but input exceeds %d bytes", engine.ErrLimitExceeded, max)
			}
			if _, err := f.Write(buf[:nr]); err != nil {
				return nil, err
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	data, err := os.ReadFile(obj.Path)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// materializeOut is a convenience for operations that materialize and then
// return transformed bytes.
func materializeOut(ctx context.Context, in *engine.Stream, env *engine.Env, max int64, fn func([]byte) ([]byte, error)) (*engine.Stream, error) {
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
