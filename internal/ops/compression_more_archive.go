package ops

import (
	"archive/tar"
	"archive/zip"
	"compress/flate"
	"context"
	"fmt"
	"io"
	"strconv"

	"cyberchefgo/internal/engine"
)

// compressionMoreLimitedWriter enforces the absolute output budget shared by
// all entries produced by Unzip or Untar.
type compressionMoreLimitedWriter struct {
	W    io.Writer
	Left int64
}

func (l *compressionMoreLimitedWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > l.Left {
		return 0, fmt.Errorf("%w: archive output exceeds %d bytes", engine.ErrLimitExceeded, l.Left)
	}
	n, err := l.W.Write(p)
	l.Left -= int64(n)
	return n, err
}

func compressionMoreEntryType(typeflag byte, linkname string) string {
	switch typeflag {
	case tar.TypeReg, tar.TypeRegA:
		return "file"
	case tar.TypeDir:
		return "dir"
	case tar.TypeSymlink:
		return "symlink:" + linkname
	case tar.TypeLink:
		return "link:" + linkname
	default:
		return "other"
	}
}

func compressionMoreEntryHeader(name string, size int64, typeflag byte, linkname string) string {
	return name + "\t" + strconv.FormatInt(size, 10) + "\t" + compressionMoreEntryType(typeflag, linkname) + "\n"
}

// compressionMoreUntar streams a tar archive into the documented listing +
// contents representation. Only a fixed-size buffer is held in memory.
func compressionMoreUntar(ctx context.Context, in *engine.Stream, env *engine.Env) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		expanded := &engine.ExpandLimitReader{
			R: r, Ctx: ctx, Input: in.SizeHint,
			Limit: env.MaxOutput, MaxRatio: env.MaxExpand,
		}
		tr := tar.NewReader(expanded)
		out := &compressionMoreLimitedWriter{W: w, Left: env.MaxOutput}
		buf := make([]byte, engine.BufSize)
		for {
			if err := ctx.Err(); err != nil {
				return err
			}
			hdr, err := tr.Next()
			if err == io.EOF {
				return nil
			}
			if err != nil {
				return fmt.Errorf("invalid tar archive: %w", err)
			}
			if _, err := io.WriteString(out, compressionMoreEntryHeader(hdr.Name, hdr.Size, hdr.Typeflag, hdr.Linkname)); err != nil {
				return err
			}
			if hdr.Typeflag != tar.TypeReg && hdr.Typeflag != tar.TypeRegA && hdr.Typeflag != 0 {
				continue
			}
			remaining := hdr.Size
			for remaining > 0 {
				want := int64(len(buf))
				if remaining < want {
					want = remaining
				}
				n, readErr := tr.Read(buf[:want])
				if n > 0 {
					if _, err := out.Write(buf[:n]); err != nil {
						return err
					}
					remaining -= int64(n)
				}
				if readErr == io.EOF {
					if remaining == 0 {
						break
					}
					return fmt.Errorf("invalid tar archive: truncated file %q", hdr.Name)
				}
				if readErr != nil {
					return readErr
				}
			}
		}
	})
}

// compressionMoreUnzip spools the archive to a temporary file because archive/zip
// needs random access. Memory use stays bounded regardless of archive size.
func compressionMoreUnzip(ctx context.Context, in *engine.Stream, env *engine.Env, password []byte) *engine.Stream {
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		f, obj, err := env.Temp.Create("unzip-input", "")
		if err != nil {
			return err
		}
		defer func() { _ = f.Close(); _ = env.Temp.Remove(obj.ID) }()
		buf := make([]byte, engine.BufSize)
		limitedInput := &engine.LimitReader{R: r, Left: engine.MaxUpload}
		size, err := io.CopyBuffer(f, limitedInput, buf)
		if err != nil {
			return err
		}
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return err
		}
		zr, err := zip.NewReader(f, size)
		if err != nil {
			return fmt.Errorf("invalid zip archive: %w", err)
		}
		out := &compressionMoreLimitedWriter{W: w, Left: env.MaxOutput}
		for _, zf := range zr.File {
			if err := ctx.Err(); err != nil {
				return err
			}
			if _, err := io.WriteString(out, compressionMoreEntryHeader(zf.Name, int64(zf.UncompressedSize64), 0, "")); err != nil {
				return err
			}
			rc, err := compressionMoreOpenZipEntry(zf, password)
			if err != nil {
				return err
			}
			expanded := &engine.ExpandLimitReader{
				R: rc, Ctx: ctx, Input: size,
				Limit: env.MaxOutput, MaxRatio: env.MaxExpand,
			}
			_, copyErr := io.CopyBuffer(out, expanded, buf)
			closeErr := rc.Close()
			if copyErr != nil {
				return fmt.Errorf("zip entry %q: %w", zf.Name, copyErr)
			}
			if closeErr != nil {
				return fmt.Errorf("zip entry %q: %w", zf.Name, closeErr)
			}
		}
		return nil
	})
}

type compressionMoreReadCloser struct {
	io.Reader
	closeFn func() error
}

func (r *compressionMoreReadCloser) Close() error {
	if r.closeFn != nil {
		return r.closeFn()
	}
	return nil
}

// compressionMoreOpenZipEntry returns a reader for one entry, transparently
// decrypting traditional (ZipCrypto) entries when a password is supplied.
func compressionMoreOpenZipEntry(zf *zip.File, password []byte) (io.ReadCloser, error) {
	if zf.Flags&0x1 == 0 {
		rc, err := zf.Open()
		if err != nil {
			return nil, err
		}
		return rc, nil
	}
	if len(password) == 0 {
		return nil, fmt.Errorf("zip entry %q is password protected", zf.Name)
	}
	raw, err := zf.OpenRaw()
	if err != nil {
		return nil, err
	}
	crypto := compressionMoreNewZipCrypto(raw, password)
	header := make([]byte, 12)
	if _, err := io.ReadFull(crypto, header); err != nil {
		return nil, fmt.Errorf("zip entry %q: invalid encryption header: %w", zf.Name, err)
	}
	// The verification byte is normally the high byte of the CRC-32. When
	// bit 3 is set the MS-DOS time from the local header is used instead;
	// accept either so archives produced by different tools still work.
	crcCheck := byte(zf.CRC32 >> 24)
	dosTime := uint16(zf.Modified.Hour())<<11 | uint16(zf.Modified.Minute())<<5 | uint16(zf.Modified.Second()/2)
	timeCheck := byte(dosTime >> 8)
	if header[11] != crcCheck && header[11] != timeCheck {
		return nil, fmt.Errorf("zip entry %q: incorrect password", zf.Name)
	}

	var body io.Reader = crypto
	var closer func() error
	switch zf.Method {
	case zip.Store:
	case zip.Deflate:
		fr := flate.NewReader(crypto)
		body = fr
		closer = fr.Close
	default:
		return nil, fmt.Errorf("zip entry %q: unsupported compression method %d", zf.Name, zf.Method)
	}
	return &compressionMoreReadCloser{Reader: body, closeFn: closer}, nil
}

// compressionMoreZipCrypto implements the traditional PKZIP stream cipher.
type compressionMoreZipCrypto struct {
	R                io.Reader
	key0, key1, key2 uint32
	table            [256]uint32
}

func compressionMoreNewZipCrypto(r io.Reader, password []byte) *compressionMoreZipCrypto {
	c := &compressionMoreZipCrypto{R: r, key0: 0x12345678, key1: 0x23456789, key2: 0x34567890}
	for i := 0; i < 256; i++ {
		crc := uint32(i)
		for k := 0; k < 8; k++ {
			if crc&1 != 0 {
				crc = 0xEDB88320 ^ (crc >> 1)
			} else {
				crc >>= 1
			}
		}
		c.table[i] = crc
	}
	for _, b := range password {
		c.updateKey(b)
	}
	return c
}

func (c *compressionMoreZipCrypto) updateKey(b byte) {
	c.key0 = (c.key0 >> 8) ^ c.table[(byte(c.key0)^b)&0xff]
	c.key1 = (c.key1+(c.key0&0xff))*134775813 + 1
	c.key2 = (c.key2 >> 8) ^ c.table[byte(c.key1>>24)&0xff]
}

func (c *compressionMoreZipCrypto) decryptByte() byte {
	temp := c.key2 | 2
	return byte((temp * (temp ^ 1)) >> 8)
}

func (c *compressionMoreZipCrypto) Read(p []byte) (int, error) {
	n, err := c.R.Read(p)
	for i := 0; i < n; i++ {
		p[i] ^= c.decryptByte()
		c.updateKey(p[i])
	}
	return n, err
}
