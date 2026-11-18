package ops

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"strings"

	"cyberchefgo/internal/engine"
)

const multimediaMaxPixels = 16000000

func registerMultimedia(reg *engine.Registry) {
	registerMultimediaExtra(reg)
	registerMultimediaCharts(reg)
	registerMultimediaMoreCharts(reg)
	option := func(name, value string, options ...string) engine.Ingredient {
		return engine.Ingredient{Name: name, Type: "option", Value: value, Options: options}
	}
	number := func(name string, value float64) engine.Ingredient {
		return engine.Ingredient{Name: name, Type: "number", Value: value}
	}
	entries := []struct {
		name string
		args []engine.Ingredient
	}{
		{"Flip Image", []engine.Ingredient{option("Axis", "Horizontal", "Horizontal", "Vertical")}},
		{"Invert Image", nil},
		{"Image Opacity", []engine.Ingredient{number("Opacity (%)", 100)}},
		{"Image Filter", []engine.Ingredient{option("Filter type", "Greyscale", "Greyscale", "Sepia")}},
		{"Generate Image", []engine.Ingredient{option("Mode", "Greyscale", "Greyscale", "RG", "RGB", "RGBA", "Bits"), number("Pixel Scale Factor", 8), number("Pixels per row", 64)}},
		{"Render Image", []engine.Ingredient{option("Input format", "Raw", "Raw", "Base64", "Hex")}},
	}
	for _, e := range entries {
		name := e.name
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Multimedia", Description: "Process image data.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", Ingredients: e.args,
			Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
				return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
					data, err := io.ReadAll(io.LimitReader(r, 64<<20+1))
					if err != nil {
						return err
					}
					if len(data) > 64<<20 {
						return fmt.Errorf("image input exceeds 64 MiB")
					}
					if name == "Generate Image" {
						img, err := multimediaGenerate(ctx, data, args)
						if err != nil {
							return err
						}
						return png.Encode(w, img)
					}
					if name == "Render Image" {
						switch engine.ArgString(args, 0, "Raw") {
						case "Raw":
						case "Hex":
							data, err = hex.DecodeString(strings.Join(strings.Fields(string(data)), ""))
						case "Base64":
							data, err = base64.StdEncoding.DecodeString(strings.Join(strings.Fields(string(data)), ""))
						default:
							return fmt.Errorf("unknown input format")
						}
						if err != nil {
							return err
						}
						if len(data) == 0 {
							return nil
						}
					}
					cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
					if err != nil {
						return fmt.Errorf("invalid image: %w", err)
					}
					if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > multimediaMaxPixels {
						return fmt.Errorf("image dimensions exceed limit")
					}
					src, _, err := image.Decode(bytes.NewReader(data))
					if err != nil {
						return fmt.Errorf("invalid image: %w", err)
					}
					if name == "Render Image" {
						_, err = w.Write(data)
						return err
					}
					axis := engine.ArgString(args, 0, "Horizontal")
					if name == "Flip Image" && axis != "Horizontal" && axis != "Vertical" {
						return fmt.Errorf("invalid axis %q", axis)
					}
					filter := engine.ArgString(args, 0, "Greyscale")
					if name == "Image Filter" && filter != "Greyscale" && filter != "Sepia" {
						return fmt.Errorf("invalid filter %q", filter)
					}
					opacity := engine.ArgInt(args, 0, 100)
					if name == "Image Opacity" && (opacity < 0 || opacity > 100) {
						return fmt.Errorf("opacity must be between 0 and 100")
					}
					b := src.Bounds()
					out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
					for y := 0; y < b.Dy(); y++ {
						if err := ctx.Err(); err != nil {
							return err
						}
						for x := 0; x < b.Dx(); x++ {
							sx, sy := x, y
							if name == "Flip Image" {
								if axis == "Horizontal" {
									sx = b.Dx() - 1 - x
								} else {
									sy = b.Dy() - 1 - y
								}
							}
							c := color.NRGBAModel.Convert(src.At(b.Min.X+sx, b.Min.Y+sy)).(color.NRGBA)
							switch name {
							case "Invert Image":
								c.R = 255 - c.R
								c.G = 255 - c.G
								c.B = 255 - c.B
							case "Image Opacity":
								c.A = uint8(int(c.A) * opacity / 100)
							case "Image Filter":
								if filter == "Greyscale" {
									v := uint8(0.2126*float64(c.R) + 0.7152*float64(c.G) + 0.0722*float64(c.B))
									c.R = v
									c.G = v
									c.B = v
								} else {
									r, g, bb := float64(c.R), float64(c.G), float64(c.B)
									c.R = multimediaClamp(.393*r + .769*g + .189*bb)
									c.G = multimediaClamp(.349*r + .686*g + .168*bb)
									c.B = multimediaClamp(.272*r + .534*g + .131*bb)
								}
							}
							out.SetNRGBA(x, y, c)
						}
					}
					return png.Encode(w, out)
				}), nil
			}})
	}
}
func multimediaClamp(v float64) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
func multimediaGenerate(ctx context.Context, data []byte, args []any) (*image.NRGBA, error) {
	mode := engine.ArgString(args, 0, "Greyscale")
	scale := engine.ArgInt(args, 1, 8)
	width := engine.ArgInt(args, 2, 64)
	n := 1
	switch mode {
	case "Greyscale", "Bits":
	case "RG":
		n = 2
	case "RGB":
		n = 3
	case "RGBA":
		n = 4
	default:
		return nil, fmt.Errorf("unknown pixel mode %q", mode)
	}
	if scale <= 0 || width <= 0 || scale > multimediaMaxPixels || width > multimediaMaxPixels {
		return nil, fmt.Errorf("invalid image dimensions")
	}
	if len(data)%n != 0 {
		return nil, fmt.Errorf("incomplete pixel")
	}
	count := len(data) / n
	if mode == "Bits" {
		count = len(data) * 8
	}
	if count == 0 {
		return nil, fmt.Errorf("empty image")
	}
	height := (count + width - 1) / width
	if int64(width)*int64(scale) > multimediaMaxPixels || int64(height)*int64(scale) > multimediaMaxPixels || int64(width)*int64(scale)*int64(height)*int64(scale) > multimediaMaxPixels {
		return nil, fmt.Errorf("image dimensions exceed limit")
	}
	out := image.NewNRGBA(image.Rect(0, 0, width*scale, height*scale))
	for i := 0; i < count; i++ {
		if i%width == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		c := color.NRGBA{A: 255}
		switch mode {
		case "Bits":
			if data[i/8]&(0x80>>uint(i%8)) == 0 {
				c.R = 255
				c.G = 255
				c.B = 255
			}
		case "Greyscale":
			c.R = data[i]
			c.G = c.R
			c.B = c.R
		case "RG":
			c.R = data[i*2]
			c.G = data[i*2+1]
		case "RGB":
			c.R = data[i*3]
			c.G = data[i*3+1]
			c.B = data[i*3+2]
		case "RGBA":
			c.R = data[i*4]
			c.G = data[i*4+1]
			c.B = data[i*4+2]
			c.A = data[i*4+3]
		}
		x, y := (i%width)*scale, (i/width)*scale
		for dy := 0; dy < scale; dy++ {
			for dx := 0; dx < scale; dx++ {
				out.SetNRGBA(x+dx, y+dy, c)
			}
		}
	}
	return out, nil
}
