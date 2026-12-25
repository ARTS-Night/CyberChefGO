package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strconv"
	"strings"
)

func registerForensicsExtra(reg *engine.Registry) {
	add := func(name string, ing []engine.Ingredient, fn func([]any, []byte) ([]byte, error)) {
		outputType := "string"
		if name == "Extract LSB" {
			outputType = "bytes"
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Forensics", Supported: true, InputType: "bytes", OutputType: outputType, Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, a []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxUpload, func(b []byte) ([]byte, error) { return fn(a, b) })
		}})
	}
	colors := []string{"R", "G", "B", "A"}
	optional := []string{"", "R", "G", "B", "A"}
	ing := []engine.Ingredient{pkOption("Colour Pattern #1", colors...), pkOption("Colour Pattern #2", optional...), pkOption("Colour Pattern #3", optional...), pkOption("Colour Pattern #4", optional...), pkOption("Pixel Order", "Row", "Column"), {Name: "Bit", Type: "number", Value: 0}}
	add("Extract LSB", ing, func(a []any, b []byte) ([]byte, error) {
		im, _, e := decodeImage(b)
		if e != nil {
			return nil, e
		}
		bit := engine.ArgInt(a, 5, 0)
		if bit < 0 || bit > 7 {
			return nil, fmt.Errorf("bit must be between 0 and 7")
		}
		var channels []int
		for i := 0; i < 4; i++ {
			def := ""
			if i == 0 {
				def = "R"
			}
			s := engine.ArgString(a, i, def)
			if s == "" {
				continue
			}
			n := strings.Index("RGBA", s)
			if n < 0 || len(s) != 1 {
				return nil, fmt.Errorf("invalid colour")
			}
			channels = append(channels, n)
		}
		bounds := im.Bounds()
		w, h := bounds.Dx(), bounds.Dy()
		order := engine.ArgString(a, 4, "Row")
		if order != "Row" && order != "Column" {
			return nil, fmt.Errorf("invalid pixel order")
		}
		var out []byte
		var v byte
		n := 0
		for i := 0; i < w*h; i++ {
			x, y := i%w, i/w
			if order == "Column" {
				x, y = i/h, i%h
			}
			c := color.NRGBAModel.Convert(im.At(bounds.Min.X+x, bounds.Min.Y+y)).(color.NRGBA)
			vals := [4]byte{c.R, c.G, c.B, c.A}
			for _, ch := range channels {
				v = (v << 1) | ((vals[ch] >> bit) & 1)
				n++
				if n == 8 {
					out = append(out, v)
					v = 0
					n = 0
				}
			}
		}
		if n > 0 {
			out = append(out, v)
		}
		return out, nil
	})
	add("Extract RGBA", []engine.Ingredient{{Name: "Delimiter", Type: "editableOption", Value: ",", Options: []string{",", " ", "\\r\\n", "\n"}}, {Name: "Include Alpha", Type: "boolean", Value: true}}, func(a []any, b []byte) ([]byte, error) {
		im, _, e := decodeImage(b)
		if e != nil {
			return nil, e
		}
		delim := engine.ArgString(a, 0, ",")
		alpha := engine.ArgBool(a, 1, true)
		bounds := im.Bounds()
		channels := 3
		if alpha {
			channels = 4
		}
		values := bounds.Dx() * bounds.Dy() * channels
		if len(delim) > maxBuiltOutput/values-3 {
			return nil, fmt.Errorf("output would exceed %d bytes", maxBuiltOutput)
		}
		var out strings.Builder
		write := func(v uint8) {
			if out.Len() > 0 {
				out.WriteString(delim)
			}
			out.WriteString(strconv.Itoa(int(v)))
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				c := color.NRGBAModel.Convert(im.At(x, y)).(color.NRGBA)
				write(c.R)
				write(c.G)
				write(c.B)
				if alpha {
					write(c.A)
				}
			}
		}
		return []byte(out.String()), nil
	})
	categories := []string{"Images", "Video", "Audio", "Documents", "Applications", "Archives", "Miscellaneous"}
	var cats []engine.Ingredient
	for _, c := range categories {
		cats = append(cats, engine.Ingredient{Name: c, Type: "boolean", Value: true})
	}
	add("Detect File Type", cats, func(a []any, b []byte) ([]byte, error) {
		type sig struct {
			prefix, name, ext, mime string
			cat                     int
		}
		signatures := []sig{{"\x89PNG\r\n\x1a\n", "Portable Network Graphics image", "png", "image/png", 0}, {"GIF87a", "Graphics Interchange Format image", "gif", "image/gif", 0}, {"GIF89a", "Graphics Interchange Format image", "gif", "image/gif", 0}, {"\xff\xd8\xff", "Joint Photographic Experts Group image", "jpg,jpeg,jpe,thm,mpo", "image/jpeg", 0}, {"%PDF", "Portable Document Format", "pdf", "application/pdf", 3}, {"\x1f\x8b\x08", "Gzip", "gz", "application/gzip", 5}, {"BZh", "Bzip2", "bz2", "application/x-bzip2", 5}, {"PK\x03\x04", "PKZIP archive", "zip", "application/zip", 5}, {"PK\x05\x06", "PKZIP archive", "zip", "application/zip", 5}, {"PK\x07\x08", "PKZIP archive", "zip", "application/zip", 5}}
		var results []string
		for _, s := range signatures {
			if engine.ArgBool(a, s.cat, true) && bytes.HasPrefix(b, []byte(s.prefix)) {
				results = append(results, fmt.Sprintf("File type:   %s\nExtension:   %s\nMIME type:   %s\n", s.name, s.ext, s.mime))
			}
		}
		if len(results) == 0 {
			return []byte("Unknown file type. Have you tried checking the entropy of this data to determine whether it might be encrypted or compressed?"), nil
		}
		return []byte(strings.Join(results, "\n")), nil
	})
}
