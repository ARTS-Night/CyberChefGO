package ops

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash"
	"io"

	"cyberchefgo/internal/engine"
)

// hashesAHashRunner streams input through h and writes the digest in the
// requested format. Most hashing operations use lowercase hex; BLAKE2 also
// supports Base64 and raw bytes.
func hashesAHashRunner(ctx context.Context, in *engine.Stream, newHash func() hash.Hash, encoding string) (*engine.Stream, error) {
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
				out, encErr := hashesAEncodeDigest(h.Sum(nil), encoding)
				if encErr != nil {
					return encErr
				}
				_, werr := w.Write(out)
				return werr
			}
			if err != nil {
				return err
			}
		}
	}), nil
}

func hashesAEncodeDigest(sum []byte, encoding string) ([]byte, error) {
	switch encoding {
	case "", "Hex":
		return []byte(hex.EncodeToString(sum)), nil
	case "Base64":
		return []byte(base64.StdEncoding.EncodeToString(sum)), nil
	case "Raw":
		out := make([]byte, len(sum))
		copy(out, sum)
		return out, nil
	default:
		return nil, fmt.Errorf("unsupported output encoding %q", encoding)
	}
}
