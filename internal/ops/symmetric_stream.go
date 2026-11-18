package ops

import (
	"bufio"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"cyberchefgo/internal/engine"
)

// symHexReader accepts whitespace around, but not within, a hex string.
type symHexReader struct {
	r                 *bufio.Reader
	started, trailing bool
	high              int
}

func (h *symHexReader) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		c, err := h.r.ReadByte()
		if err != nil {
			if err == io.EOF && h.high >= 0 {
				return n, fmt.Errorf("odd-length hex input")
			}
			return n, err
		}
		if isSpace(c) {
			if h.started {
				h.trailing = true
			}
			continue
		}
		if h.trailing {
			return n, fmt.Errorf("invalid whitespace in hex input")
		}
		v, ok := hexVal(c)
		if !ok {
			return n, fmt.Errorf("invalid hex byte %q", c)
		}
		h.started = true
		if h.high < 0 {
			h.high = int(v)
		} else {
			p[n] = byte(h.high<<4) | v
			n++
			h.high = -1
		}
	}
	return n, nil
}

// symBlockStream processes cipher blocks with at most one retained plaintext block.
func symBlockStream(ctx context.Context, in *engine.Stream, block cipher.Block, iv []byte, mode string, dec bool, input, output string, options ...bool) (*engine.Stream, error) {
	base := strings.Split(mode, "/")[0]
	size := block.BlockSize()
	if base != "ECB" && len(iv) != size {
		return nil, fmt.Errorf("invalid IV length")
	}
	if base != "ECB" && base != "CBC" && base != "CTR" && base != "CFB" && base != "OFB" {
		return nil, fmt.Errorf("unsupported mode %q", mode)
	}
	return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
		r = engine.CtxReader{Ctx: ctx, R: r}
		if input == "Hex" {
			r = &symHexReader{r: bufio.NewReaderSize(r, engine.BufSize), high: -1}
		}
		if len(options) > 0 && options[0] {
			br := bufio.NewReaderSize(r, engine.BufSize)
			if _, err := br.Peek(1); err != nil {
				if err == io.EOF {
					return nil
				}
				return err
			}
			r = br
		}
		bw := bufio.NewWriterSize(w, engine.BufSize)
		var dst io.Writer = bw
		if output == "Hex" {
			dst = hex.NewEncoder(bw)
		}
		if base == "CTR" || base == "CFB" || base == "OFB" {
			var stream cipher.Stream
			switch base {
			case "CTR":
				if len(options) > 1 && options[1] {
					stream = &symLowCounter{block: block, counter: append([]byte(nil), iv...), used: size}
				} else {
					stream = cipher.NewCTR(block, iv)
				}
			case "OFB":
				stream = cipher.NewOFB(block, iv)
			case "CFB":
				if dec {
					stream = cipher.NewCFBDecrypter(block, iv)
				} else {
					stream = cipher.NewCFBEncrypter(block, iv)
				}
			}
			if _, err := io.CopyBuffer(dst, &cipher.StreamReader{S: stream, R: r}, make([]byte, engine.BufSize)); err != nil {
				return err
			}
			return bw.Flush()
		}
		br := bufio.NewReaderSize(r, engine.BufSize)
		var bm cipher.BlockMode
		if base == "CBC" {
			if dec {
				bm = cipher.NewCBCDecrypter(block, iv)
			} else {
				bm = cipher.NewCBCEncrypter(block, iv)
			}
		}
		src := make([]byte, size)
		out := make([]byte, size)
		last := make([]byte, size)
		have := false
		noPadding := strings.HasSuffix(mode, "/NoPadding")
		process := func() {
			if bm != nil {
				bm.CryptBlocks(out, src)
			} else if dec {
				block.Decrypt(out, src)
			} else {
				block.Encrypt(out, src)
			}
		}
		for {
			n, err := io.ReadFull(br, src)
			if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
				return err
			}
			if n < size {
				if dec {
					if n != 0 || !have {
						return fmt.Errorf("invalid block length")
					}
					if !noPadding {
						pad := int(last[size-1])
						if pad == 0 || pad > size {
							return fmt.Errorf("invalid padding")
						}
						for _, v := range last[size-pad:] {
							if int(v) != pad {
								return fmt.Errorf("invalid padding")
							}
						}
						last = last[:size-pad]
					}
					if _, e := dst.Write(last); e != nil {
						return e
					}
					return bw.Flush()
				}
				if noPadding {
					if n != 0 {
						return fmt.Errorf("invalid block length")
					}
					return bw.Flush()
				}
				pad := size - n
				for i := n; i < size; i++ {
					src[i] = byte(pad)
				}
				process()
				if _, e := dst.Write(out); e != nil {
					return e
				}
				return bw.Flush()
			}
			process()
			if dec {
				if have {
					if _, e := dst.Write(last); e != nil {
						return e
					}
				}
				copy(last, out)
				have = true
			} else {
				if _, e := dst.Write(out); e != nil {
					return e
				}
			}
		}
	}), nil
}

func symStreamingRunner(alg string, dec bool, input, output string, fallback engine.Runner) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		mode := engine.ArgString(args, 2, "CBC")
		if mode == "GCM" {
			return fallback(ctx, args, in, env)
		}
		key, err := symBytes(args, 0, "Hex")
		if err != nil {
			return nil, err
		}
		iv, err := symBytes(args, 1, "Hex")
		if err != nil {
			return nil, err
		}
		var block cipher.Block
		switch alg {
		case "AES":
			block, err = aes.NewCipher(key)
		case "DES":
			block, err = des.NewCipher(key)
		case "Triple DES":
			if len(key) == 16 {
				key = append(append([]byte{}, key...), key[:8]...)
			}
			block, err = des.NewTripleDESCipher(key)
		}
		if err != nil {
			return nil, err
		}
		return symBlockStream(ctx, in, block, iv, mode, dec, engine.ArgString(args, 3, input), engine.ArgString(args, 4, output))
	}
}
func blockciphersStreamingRunner(dec bool, input, output string, newCipher func([]byte) (cipher.Block, error), rc2 bool) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		key, err := blockciphersBytes(args, 0, "")
		if err != nil {
			return nil, err
		}
		block, err := newCipher(key)
		if err != nil {
			return nil, err
		}
		iv, err := blockciphersBytes(args, 1, "")
		if err != nil {
			return nil, err
		}
		mode := engine.ArgString(args, 2, "CBC")
		inIndex, outIndex := 3, 4
		if rc2 {
			mode = "CBC"
			if len(iv) == 0 {
				mode = "ECB"
			}
			inIndex, outIndex = 2, 3
		}
		inFormat := engine.ArgString(args, inIndex, input)
		outFormat := engine.ArgString(args, outIndex, output)
		if inFormat != "Raw" && inFormat != "Hex" {
			return nil, fmt.Errorf("invalid input format %q", inFormat)
		}
		if outFormat != "Raw" && outFormat != "Hex" {
			return nil, fmt.Errorf("invalid output format %q", outFormat)
		}
		return symBlockStream(ctx, in, block, iv, mode, dec, inFormat, outFormat)
	}
}

// SM4 uses a counter that wraps only its final 32 bits.
type symLowCounter struct {
	block        cipher.Block
	counter, buf []byte
	used         int
}

func (s *symLowCounter) XORKeyStream(dst, src []byte) {
	for i, v := range src {
		if s.used == len(s.counter) {
			if s.buf == nil {
				s.buf = make([]byte, len(s.counter))
			}
			s.block.Encrypt(s.buf, s.counter)
			n := len(s.counter)
			binary.BigEndian.PutUint32(s.counter[n-4:], binary.BigEndian.Uint32(s.counter[n-4:])+1)
			s.used = 0
		}
		dst[i] = v ^ s.buf[s.used]
		s.used++
	}
}
func blockciphersSM4Runner(dec bool) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		key, err := blockciphersBytes(args, 0, "")
		if err != nil {
			return nil, err
		}
		block, err := blockciphersNewSM4(key)
		if err != nil {
			return nil, err
		}
		iv, err := blockciphersBytes(args, 1, "")
		if err != nil {
			return nil, err
		}
		return symBlockStream(ctx, in, block, iv, engine.ArgString(args, 2, "CBC"), dec, engine.ArgString(args, 3, "Raw"), engine.ArgString(args, 4, "Hex"), true, true)
	}
}
func blockciphersRC6Runner(dec bool, input, output string, fallback engine.Runner) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		mode := engine.ArgString(args, 2, "CBC")
		padding := engine.ArgString(args, 5, "PKCS5")
		if (mode == "CBC" || mode == "ECB") && padding != "PKCS5" && padding != "NO" {
			return fallback(ctx, args, in, env)
		}
		key, err := blockciphersBytes(args, 0, "")
		if err != nil {
			return nil, err
		}
		block, err := blockciphersNewRC6(key, engine.ArgInt(args, 6, 32), engine.ArgInt(args, 7, 20))
		if err != nil {
			return nil, err
		}
		iv, err := blockciphersBytes(args, 1, "")
		if err != nil {
			return nil, err
		}
		if len(iv) == 0 {
			iv = make([]byte, block.BlockSize())
		}
		if (mode == "CBC" || mode == "ECB") && padding == "NO" {
			mode += "/NoPadding"
		}
		return symBlockStream(ctx, in, block, iv, mode, dec, engine.ArgString(args, 3, input), engine.ArgString(args, 4, output), true)
	}
}
