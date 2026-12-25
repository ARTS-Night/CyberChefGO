package ops

import (
	"bufio"
	"context"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rc4"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"strconv"
	"unicode"

	"cyberchefgo/internal/engine"
)

type streamciphersLatinReader struct{ r *bufio.Reader }

func (l *streamciphersLatinReader) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		v, _, err := l.r.ReadRune()
		if err != nil {
			return n, err
		}
		if v > 255 {
			return n, fmt.Errorf("latin1 input contains a character above U+00FF")
		}
		p[n] = byte(v)
		n++
	}
	return n, nil
}

type streamciphersLatinWriter struct{ w *bufio.Writer }

func (l *streamciphersLatinWriter) Write(p []byte) (int, error) {
	for i, v := range p {
		if _, err := l.w.WriteRune(rune(v)); err != nil {
			return i, err
		}
	}
	return len(p), nil
}
func streamciphersRC4Runner(drop bool, fallback engine.Runner) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		input := engine.ArgString(args, 1, "Latin1")
		output := engine.ArgString(args, 2, "Latin1")
		// The other text encodings require cross-character validation and remain capped.
		if (input != "UTF8" && input != "Latin1") || (output != "Hex" && output != "Base64" && output != "Latin1") {
			return fallback(ctx, args, in, env)
		}
		t := engine.ArgToggle(args, 0, "UTF8", "")
		key, err := streamciphersDecode(t.String, t.Option)
		if err != nil {
			return nil, err
		}
		c, err := rc4.NewCipher(key)
		if err != nil {
			return nil, err
		}
		n := 0
		if drop {
			n = engine.ArgInt(args, 3, 192)
			if n < 0 || n > math.MaxInt/4 {
				return nil, fmt.Errorf("invalid drop count")
			}
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			var z [4096]byte
			for n *= 4; n > 0; {
				if err := ctx.Err(); err != nil {
					return err
				}
				k := n
				if k > len(z) {
					k = len(z)
				}
				c.XORKeyStream(z[:k], z[:k])
				n -= k
			}
			r = engine.CtxReader{Ctx: ctx, R: r}
			if input == "Latin1" {
				r = &streamciphersLatinReader{r: bufio.NewReaderSize(r, engine.BufSize)}
			}
			bw := bufio.NewWriterSize(w, engine.BufSize)
			var dst io.Writer = bw
			var enc io.WriteCloser
			switch output {
			case "Hex":
				dst = hex.NewEncoder(bw)
			case "Base64":
				enc = base64.NewEncoder(base64.StdEncoding, bw)
				dst = enc
			case "Latin1":
				dst = &streamciphersLatinWriter{w: bw}
			}
			if _, err := io.CopyBuffer(dst, &cipherStreamReader{r: r, c: c}, make([]byte, engine.BufSize)); err != nil {
				return err
			}
			if enc != nil {
				if err := enc.Close(); err != nil {
					return err
				}
			}
			return bw.Flush()
		}), nil
	}
}

type cipherStreamReader struct {
	r io.Reader
	c *rc4.Cipher
}

func (s *cipherStreamReader) Read(p []byte) (int, error) {
	n, err := s.r.Read(p)
	s.c.XORKeyStream(p[:n], p[:n])
	return n, err
}

// streamciphersHexReader removes whitespace between hexadecimal digits.
type streamciphersHexReader struct {
	r    *bufio.Reader
	high int
}

func (h *streamciphersHexReader) Read(p []byte) (int, error) {
	n := 0
	for n < len(p) {
		c, _, err := h.r.ReadRune()
		if err != nil {
			if err == io.EOF && h.high >= 0 {
				return n, io.ErrUnexpectedEOF
			}
			return n, err
		}
		if unicode.IsSpace(c) {
			continue
		}
		if c > 127 {
			return n, fmt.Errorf("invalid hex character %q", c)
		}
		v, ok := hexVal(byte(c))
		if !ok {
			return n, fmt.Errorf("invalid hex character %q", c)
		}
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

type streamciphersSalsaState struct {
	key, nonce []byte
	counter    uint64
	rounds     int
	chacha     bool
	block      []byte
	pos        int
}

func (s *streamciphersSalsaState) XORKeyStream(dst, src []byte) {
	for i, v := range src {
		if s.pos == len(s.block) {
			s.block = streamciphersCore(s.key, s.nonce, s.counter, s.rounds, s.chacha, false)
			s.counter++
			s.pos = 0
		}
		dst[i] = v ^ s.block[s.pos]
		s.pos++
	}
}
func streamciphersSalsaRunner(name string) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
		if err != nil {
			return nil, err
		}
		if len(key) != 16 && len(key) != 32 {
			return nil, fmt.Errorf("key must be 16 or 32 bytes")
		}
		t := engine.ArgToggle(args, 1, "Hex", "")
		var nonce []byte
		if t.Option == "Integer" {
			v, e := strconv.ParseUint(t.String, 10, 64)
			if e != nil {
				return nil, e
			}
			size := 8
			if name == "ChaCha" {
				size = 12
			} else if name == "XSalsa20" {
				size = 24
			}
			nonce = make([]byte, size)
			binary.LittleEndian.PutUint64(nonce, v)
		} else {
			nonce, err = decodeToggleBytes(t)
			if err != nil {
				return nil, err
			}
		}
		if name == "ChaCha" && len(nonce) != 8 && len(nonce) != 12 || name == "Salsa20" && len(nonce) != 8 || name == "XSalsa20" && len(nonce) != 24 {
			return nil, fmt.Errorf("invalid nonce length")
		}
		rounds, err := strconv.Atoi(engine.ArgString(args, 3, "20"))
		if err != nil || (rounds != 8 && rounds != 12 && rounds != 20) {
			return nil, fmt.Errorf("invalid rounds")
		}
		counter := engine.ArgInt(args, 2, 0)
		if counter < 0 {
			return nil, fmt.Errorf("invalid counter")
		}
		if name == "XSalsa20" {
			key = streamciphersCore(key, nonce[:16], 0, rounds, false, true)
			nonce = nonce[16:]
		}
		state := &streamciphersSalsaState{key: key, nonce: nonce, counter: uint64(counter), rounds: rounds, chacha: name == "ChaCha"}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			r = engine.CtxReader{Ctx: ctx, R: r}
			if engine.ArgString(args, 4, "Hex") == "Hex" {
				r = &streamciphersHexReader{r: bufio.NewReaderSize(r, engine.BufSize), high: -1}
			}
			bw := bufio.NewWriterSize(w, engine.BufSize)
			var dst io.Writer = bw
			if engine.ArgString(args, 5, "Raw") == "Hex" {
				dst = hex.NewEncoder(bw)
			}
			_, err := io.CopyBuffer(dst, &cipher.StreamReader{S: state, R: r}, make([]byte, engine.BufSize))
			if err != nil {
				return err
			}
			return bw.Flush()
		}), nil
	}
}

type streamciphersSaberState struct {
	state [256]byte
	i, j  int
}

func (s *streamciphersSaberState) XORKeyStream(dst, src []byte) {
	for n, v := range src {
		s.i = (s.i + 1) & 255
		s.j = (s.j + int(s.state[s.i])) & 255
		s.state[s.i], s.state[s.j] = s.state[s.j], s.state[s.i]
		dst[n] = v ^ s.state[(int(s.state[s.i])+int(s.state[s.j]))&255]
	}
}
func streamciphersSaberRunner(dec bool) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
		if err != nil {
			return nil, err
		}
		rounds := engine.ArgInt(args, 1, 20)
		if rounds < 1 || rounds > 100000 {
			return nil, fmt.Errorf("invalid rounds")
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			r = engine.CtxReader{Ctx: ctx, R: r}
			iv := make([]byte, 10)
			if dec {
				if _, err := io.ReadFull(r, iv); err != nil {
					return fmt.Errorf("missing IV: %w", err)
				}
			} else {
				if _, err := rand.Read(iv); err != nil {
					return err
				}
				if _, err := w.Write(iv); err != nil {
					return err
				}
			}
			k := append(append([]byte{}, key...), iv...)
			s := &streamciphersSaberState{}
			for i := range s.state {
				s.state[i] = byte(i)
			}
			j := 0
			for n := 0; n < rounds; n++ {
				if n%256 == 0 {
					if err := ctx.Err(); err != nil {
						return err
					}
				}
				for i := 0; i < 256; i++ {
					j = (j + int(s.state[i]) + int(k[i%len(k)])) & 255
					s.state[i], s.state[j] = s.state[j], s.state[i]
				}
			}
			_, err := io.CopyBuffer(w, &cipher.StreamReader{S: s, R: r}, make([]byte, engine.BufSize))
			return err
		}), nil
	}
}
func streamciphersRabbitRunner() engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
		if err != nil {
			return nil, err
		}
		iv, err := decodeToggleBytes(engine.ArgToggle(args, 1, "Hex", ""))
		if err != nil {
			return nil, err
		}
		if len(key) != 16 || len(iv) != 0 && len(iv) != 8 {
			return nil, fmt.Errorf("Rabbit requires a 16-byte key and a 0- or 8-byte IV")
		}
		little := engine.ArgString(args, 2, "Big") == "Little"
		state := streamciphersRabbitInit(key, iv, little)
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			r = engine.CtxReader{Ctx: ctx, R: r}
			if engine.ArgString(args, 3, "Raw") == "Hex" {
				r = &streamciphersHexReader{r: bufio.NewReaderSize(r, engine.BufSize), high: -1}
			}
			br := bufio.NewReaderSize(r, engine.BufSize)
			bw := bufio.NewWriterSize(w, engine.BufSize)
			var dst io.Writer = bw
			if engine.ArgString(args, 4, "Raw") == "Hex" {
				dst = hex.NewEncoder(bw)
			}
			var data [16]byte
			for {
				n, err := io.ReadFull(br, data[:])
				if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
					return err
				}
				if n > 0 {
					block := state.block(little)
					offset := 0
					if !little && n < 16 {
						offset = 16 - n
					}
					for i := 0; i < n; i++ {
						data[i] ^= block[offset+i]
					}
					if _, e := dst.Write(data[:n]); e != nil {
						return e
					}
				}
				if err != nil {
					return bw.Flush()
				}
			}
		}), nil
	}
}
