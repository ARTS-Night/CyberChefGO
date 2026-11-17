package engine

import (
	"context"
	"fmt"
	"io"
	"os"
)

// SpooledOutput is the result of streaming data into a temporary file.
type SpooledOutput struct {
	Object       *TempObject
	Size         int64
	Preview      []byte
	PreviewTrunc bool
}

// spoolWriter writes to a file while retaining the first previewLimit bytes.
type spoolWriter struct {
	w     io.Writer
	head  []byte
	limit int
}

func (s *spoolWriter) Write(p []byte) (int, error) {
	n, err := s.w.Write(p)
	if n > 0 && len(s.head) < s.limit {
		remaining := s.limit - len(s.head)
		if n < remaining {
			remaining = n
		}
		s.head = append(s.head, p[:remaining]...)
	}
	return n, err
}

// Spool consumes a stream into a temporary file with a hard size limit and
// returns a bounded preview. Full data is served from the returned object.
func Spool(ctx context.Context, stream *Stream, store *TempStore, previewLimit int) (*SpooledOutput, error) {
	if previewLimit < 0 || previewLimit > MaxPreview {
		previewLimit = DefaultPreview
	}
	f, obj, err := store.Create("output", "output.bin")
	if err != nil {
		return nil, err
	}
	success := false
	defer func() {
		if !success {
			_ = f.Close()
			_ = store.Remove(obj.ID)
		}
	}()

	sw := &spoolWriter{w: f, limit: previewLimit}
	buf := make([]byte, BufSize)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n, readErr := stream.Reader.Read(buf)
		if n > 0 {
			total += int64(n)
			if total > MaxOutput {
				return nil, fmt.Errorf("%w: output exceeds %d bytes", ErrLimitExceeded, MaxOutput)
			}
			if _, err := sw.Write(buf[:n]); err != nil {
				return nil, err
			}
		}
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, readErr
		}
	}
	if err := f.Sync(); err != nil {
		// A failed sync is acceptable on some filesystems, but a failed close
		// is not ignored below.
		_ = err
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	store.UpdateSize(obj.ID, total)
	success = true
	return &SpooledOutput{
		Object:       obj,
		Size:         total,
		Preview:      sw.head,
		PreviewTrunc: total > int64(len(sw.head)),
	}, nil
}

// ReadFilePreview is a small helper used by tests and uploads.
func ReadFilePreview(path string, limit int) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	buf := make([]byte, limit)
	n, err := f.Read(buf)
	if err != nil && err != io.EOF {
		return nil, err
	}
	return buf[:n], nil
}
