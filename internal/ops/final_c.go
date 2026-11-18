package ops

import (
	"archive/zip"
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func registerFinalC(reg *engine.Registry) {
	finalCRegisterQR(reg)
	finalCRegisterQRParse(reg)
	cats := []string{"Images", "Video", "Audio", "Documents", "Applications", "Archives", "Miscellaneous"}
	ing := make([]engine.Ingredient, 0, 9)
	for i, n := range cats {
		ing = append(ing, engine.Ingredient{Name: n, Type: "boolean", Value: i != 6})
	}
	ing = append(ing, engine.Ingredient{Name: "Ignore failed extractions", Type: "boolean", Value: true}, engine.Ingredient{Name: "Minimum File Size", Type: "number", Value: float64(100)})
	register(reg, engine.Operation{ID: "Extract_Files", Name: "Extract Files", Category: "Forensics", Description: "Carves files with recognizable boundaries into a ZIP archive. Supports PNG, JPEG, GIF, BMP, WAV, PDF, ZIP, GZIP, 7z, RAR4/5, ELF, PE, TIFF, MP3, OGG, MP4 and SQLite; some variants are unsupported.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "buffer", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, e := io.ReadAll(r)
			if e != nil {
				return e
			}
			z := zip.NewWriter(w)
			min := engine.ArgInt(args, 8, 100)
			ignore := engine.ArgBool(args, 7, true)
			for i := 0; i < len(b); i++ {
				if i%4096 == 0 {
					if e := ctx.Err(); e != nil {
						return e
					}
				}
				ext, cat, end, matched := finalCCarve(b, i)
				if !matched || !engine.ArgBool(args, cat, cat != 6) {
					continue
				}
				if end == 0 {
					if !ignore {
						return fmt.Errorf("invalid or truncated %s at offset %d", ext, i)
					}
					continue
				}
				if end-i < min {
					continue
				}
				f, e := z.Create(fmt.Sprintf("%08x.%s", i, ext))
				if e != nil {
					return e
				}
				if _, e = f.Write(b[i:end]); e != nil {
					return e
				}
				i = end - 1
			}
			if e = z.Close(); e != nil {
				return e
			}
			return nil
		}), nil
	}})
	register(reg, engine.Operation{ID: "Extract_Audio_Metadata", Name: "Extract Audio Metadata", Category: "Forensics", Description: "Extracts basic ID3v1/ID3v2, FLAC and OGG Vorbis/Opus comments, WAV INFO and MP4 text tags as JSON. Other audio metadata is not supported.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "buffer", Ingredients: []engine.Ingredient{{Name: "Filename (optional)", Type: "string", Value: ""}, {Name: "Max embedded text bytes (iXML/axml/etc)", Type: "number", Value: float64(524288)}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, e := io.ReadAll(r)
			if e != nil {
				return e
			}
			if len(b) == 0 {
				return fmt.Errorf("no input data")
			}
			tags, kind, e := finalCAudio(b)
			if e != nil {
				return e
			}
			return json.NewEncoder(w).Encode(map[string]any{"filename": engine.ArgString(args, 0, ""), "container": kind, "tags": tags})
		}), nil
	}})
}
func finalCCarve(b []byte, i int) (string, int, int, bool) {
	p := b[i:]
	if ext, cat, end, ok := finalCCarveMore(p); ok {
		if end > 0 {
			end += i
		}
		return ext, cat, end, true
	}
	end := 0
	switch {
	case bytes.HasPrefix(p, []byte("\x89PNG\r\n\x1a\n")):
		pos := 8
		for pos+12 <= len(p) {
			n := int(binary.BigEndian.Uint32(p[pos:]))
			if n > len(p)-pos-12 {
				break
			}
			typ := string(p[pos+4 : pos+8])
			pos += 12 + n
			if typ == "IEND" && n == 0 {
				end = i + pos
				break
			}
		}
		return "png", 0, end, true
	case bytes.HasPrefix(p, []byte("\xff\xd8\xff")):
		// JPEG markers permit escaped 0xff bytes in entropy data; EOI is unambiguous.
		if j := bytes.Index(p[3:], []byte("\xff\xd9")); j >= 0 {
			end = i + 3 + j + 2
		}
		return "jpg", 0, end, true
	case bytes.HasPrefix(p, []byte("BM")):
		if len(p) >= 14 {
			n := int(binary.LittleEndian.Uint32(p[2:]))
			if n >= 14 && n <= len(p) {
				end = i + n
			}
		}
		return "bmp", 0, end, true
	case bytes.HasPrefix(p, []byte("RIFF")) && len(p) >= 12 && string(p[8:12]) == "WAVE":
		n := uint64(binary.LittleEndian.Uint32(p[4:])) + 8
		if n >= 12 && n <= uint64(len(p)) {
			end = i + int(n)
		}
		return "wav", 2, end, true
	case bytes.HasPrefix(p, []byte("%PDF-")):
		if j := bytes.Index(p, []byte("%%EOF")); j >= 0 {
			end = i + j + 5
		}
		return "pdf", 3, end, true
	}
	return "", 0, 0, false
}
func finalCAudio(b []byte) (map[string]string, string, error) {
	t := map[string]string{}
	kind := ""
	if k, ok, e := finalCAudioExtra(b, t); ok {
		return t, k, e
	}
	trim := func(p []byte) string { return strings.TrimSpace(strings.TrimRight(string(p), "\x00")) }
	if len(b) >= 128 && string(b[len(b)-128:len(b)-125]) == "TAG" {
		p := b[len(b)-128:]
		for _, x := range []struct {
			k    string
			a, z int
		}{{"title", 3, 33}, {"artist", 33, 63}, {"album", 63, 93}, {"year", 93, 97}, {"comment", 97, 127}} {
			if v := trim(p[x.a:x.z]); v != "" {
				t[x.k] = v
			}
		}
		kind = "mp3"
	}
	if len(b) >= 10 && string(b[:3]) == "ID3" {
		kind = "mp3"
		v := b[3]
		if v != 3 && v != 4 {
			return t, kind, nil
		}
		size := finalCSync(b[6:10])
		if size < 0 || size > len(b)-10 {
			return nil, "", fmt.Errorf("truncated ID3 tag")
		}
		p := b[10 : 10+size]
		if b[5]&0xc0 != 0 {
			return t, kind, nil
		}
		for len(p) >= 10 && p[0] != 0 {
			n := int(binary.BigEndian.Uint32(p[4:8]))
			if v == 4 {
				n = finalCSync(p[4:8])
			}
			if n < 0 || n > len(p)-10 {
				return nil, "", fmt.Errorf("truncated ID3 frame")
			}
			id := string(p[:4])
			if n > 1 && id[0] == 'T' && (p[10] == 0 || p[10] == 3) {
				t[id] = trim(p[11 : 10+n])
			}
			p = p[10+n:]
		}
	}
	if len(b) >= 12 && string(b[:4]) == "RIFF" && string(b[8:12]) == "WAVE" {
		kind = "wav"
		size := uint64(binary.LittleEndian.Uint32(b[4:8])) + 8
		if size > uint64(len(b)) || size < 12 {
			return nil, "", fmt.Errorf("truncated WAV")
		}
		p := b[12:int(size)]
		for len(p) >= 8 {
			n := int(binary.LittleEndian.Uint32(p[4:8]))
			if n > len(p)-8 {
				return nil, "", fmt.Errorf("truncated WAV chunk")
			}
			if string(p[:4]) == "LIST" && n >= 4 && string(p[8:12]) == "INFO" {
				q := p[12 : 8+n]
				for len(q) >= 8 {
					m := int(binary.LittleEndian.Uint32(q[4:8]))
					if m > len(q)-8 {
						break
					}
					t[string(q[:4])] = trim(q[8 : 8+m])
					step := 8 + m + (m & 1)
					if step > len(q) {
						break
					}
					q = q[step:]
				}
			}
			step := 8 + n + (n & 1)
			if step > len(p) {
				break
			}
			p = p[step:]
		}
	}
	if len(b) >= 4 && string(b[:4]) == "fLaC" {
		kind = "flac"
		p := b[4:]
		for len(p) >= 4 {
			last := p[0]&128 != 0
			typ := p[0] & 127
			n := int(p[1])<<16 | int(p[2])<<8 | int(p[3])
			if n > len(p)-4 {
				return nil, "", fmt.Errorf("truncated FLAC block")
			}
			if typ == 4 {
				if e := finalCVorbis(p[4:4+n], t); e != nil {
					return nil, "", e
				}
			}
			p = p[4+n:]
			if last {
				break
			}
		}
	}
	if kind == "" {
		return nil, "", fmt.Errorf("unsupported audio container")
	}
	return t, kind, nil
}
func finalCSync(p []byte) int {
	n := 0
	for _, v := range p {
		if v&128 != 0 {
			return -1
		}
		n = n<<7 | int(v)
	}
	return n
}
func finalCVorbis(p []byte, t map[string]string) error {
	read := func() (uint32, bool) {
		if len(p) < 4 {
			return 0, false
		}
		n := binary.LittleEndian.Uint32(p)
		p = p[4:]
		return n, true
	}
	n, ok := read()
	if !ok || uint64(n) > uint64(len(p)) {
		return fmt.Errorf("invalid Vorbis vendor")
	}
	p = p[n:]
	count, ok := read()
	if !ok {
		return fmt.Errorf("invalid Vorbis comments")
	}
	for j := uint32(0); j < count; j++ {
		n, ok = read()
		if !ok || uint64(n) > uint64(len(p)) {
			return fmt.Errorf("invalid Vorbis comment")
		}
		s := string(p[:n])
		p = p[n:]
		if k, v, ok := strings.Cut(s, "="); ok {
			t[k] = v
		}
	}
	return nil
}
