package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
)

const finalEMax = 32 << 20

func registerFinalE(reg *engine.Registry) {
	for _, name := range []string{"Play Media", "Render PDF"} {
		ing := []engine.Ingredient{{Name: "Input format", Type: "option", Value: "Raw", Options: []string{"Raw", "Base64", "Hex"}}}
		if name == "Render PDF" {
			ing = nil
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Multimedia", Supported: true, InputType: "bytes", OutputType: "html", Mode: "materialize", Ingredients: ing, Runner: finalERunner(name)})
	}
}
func finalERunner(kind string) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			format := "Raw"
			if kind != "Render PDF" {
				format = engine.ArgString(args, 0, "Raw")
			}
			maxBytes := int64(finalEMax)
			if kind == "Render Image" {
				maxBytes = 1 << 40 // shortcut: no image size cap by request; memory use follows the input size, upgrade to streaming if needed
			}
			limit := maxBytes
			if format == "Base64" || format == "Hex" {
				limit = maxBytes*2 + 1024
			}
			data, err := io.ReadAll(io.LimitReader(r, limit+1))
			if err != nil {
				return err
			}
			if int64(len(data)) > limit {
				return fmt.Errorf("media input exceeds %d byte limit", limit)
			}
			switch format {
			case "Raw":
			case "Hex":
				data, err = hex.DecodeString(strings.Join(strings.Fields(string(data)), ""))
			case "Base64":
				data, err = base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(data)), ""))
			default:
				return fmt.Errorf("unknown input format %q", format)
			}
			if err != nil {
				return fmt.Errorf("invalid %s input: %w", format, err)
			}
			if int64(len(data)) > maxBytes {
				return fmt.Errorf("media input exceeds %d byte limit", maxBytes)
			}
			if len(data) == 0 {
				return nil
			}
			mime := http.DetectContentType(data)
			if len(data) >= 12 && string(data[4:8]) == "ftyp" {
				mime = "video/mp4"
			}
			if bytes.HasPrefix(data, []byte("ID3")) || len(data) > 1 && data[0] == 0xff && data[1]&0xe0 == 0xe0 {
				mime = "audio/mpeg"
			}
			if bytes.HasPrefix(data, []byte("OggS")) {
				mime = "audio/ogg"
			}
			if len(data) >= 12 && string(data[:4]) == "RIFF" && string(data[8:12]) == "WAVE" {
				mime = "audio/wav"
			}
			var tag string
			switch kind {
			case "Render Image":
				if !strings.HasPrefix(mime, "image/") {
					return fmt.Errorf("invalid or unrecognised image type")
				}
				tag = "img"
			case "Render PDF":
				if !bytes.HasPrefix(data, []byte("%PDF-")) {
					return fmt.Errorf("invalid or unrecognised PDF")
				}
				mime = "application/pdf"
				tag = "embed"
			case "Play Media":
				if strings.HasPrefix(mime, "audio/") {
					tag = "audio"
				} else if strings.HasPrefix(mime, "video/") {
					tag = "video"
				} else {
					return fmt.Errorf("invalid or unrecognised media type")
				}
			}
			uri := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
			switch tag {
			case "img":
				_, err = fmt.Fprintf(w, `<img src="%s" alt="Rendered image">`, uri)
			case "embed":
				_, err = fmt.Fprintf(w, `<embed type="application/pdf" src="%s">`, uri)
			default:
				_, err = fmt.Fprintf(w, `<%s controls src="%s"></%s>`, tag, uri, tag)
			}
			return err
		}), nil
	}
}
