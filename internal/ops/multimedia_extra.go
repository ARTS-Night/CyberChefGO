package ops

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"strings"

	"cyberchefgo/internal/engine"
)

func registerMultimediaExtra(reg *engine.Registry) {
	num := func(n string, v float64) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "number", Value: v}
	}
	opt := func(n, v string, o ...string) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "option", Value: v, Options: o}
	}
	boo := func(n string, v bool) engine.Ingredient { return engine.Ingredient{Name: n, Type: "boolean", Value: v} }
	alg := func() engine.Ingredient {
		return opt("Resizing algorithm", "Bilinear", "Nearest Neighbour", "Bilinear", "Bicubic", "Hermite", "Bezier")
	}
	dims := func() []engine.Ingredient { return []engine.Ingredient{num("Width", 100), num("Height", 100)} }
	aligned := func() []engine.Ingredient {
		return append(dims(), opt("Horizontal align", "Center", "Left", "Center", "Right"), opt("Vertical align", "Middle", "Top", "Middle", "Bottom"), alg())
	}
	entries := []struct {
		name string
		args []engine.Ingredient
	}{
		{"Add Text To Image", []engine.Ingredient{{Name: "Text", Type: "string", Value: ""}, opt("Horizontal align", "None", "None", "Left", "Center", "Right"), opt("Vertical align", "None", "None", "Top", "Middle", "Bottom"), num("X position", 0), num("Y position", 0), num("Size", 32), opt("Font face", "Roboto", "Roboto", "Roboto Black", "Roboto Mono", "Roboto Slab"), num("Red", 255), num("Green", 255), num("Blue", 255), num("Alpha", 255)}},
		{"Split Colour Channels", nil},
		{"Resize Image", append(dims(), opt("Unit type", "Pixels", "Pixels", "Percent"), boo("Maintain aspect ratio", false), alg())},
		{"Contain Image", append(aligned(), boo("Opaque background", true))}, {"Cover Image", aligned()},
		{"Rotate Image", []engine.Ingredient{num("Rotation amount (degrees)", 90)}},
		{"Crop Image", []engine.Ingredient{num("X Position", 0), num("Y Position", 0), num("Width", 10), num("Height", 10), boo("Autocrop", false), num("Autocrop tolerance (%)", .02), boo("Only autocrop frames", true), boo("Symmetric autocrop", false), num("Autocrop keep border (px)", 0)}},
		{"Convert Image Format", []engine.Ingredient{opt("Output Format", "JPEG", "JPEG", "PNG", "BMP", "TIFF", "GIF"), num("JPEG Quality", 80), opt("PNG Filter Type", "Auto", "Auto", "None", "Sub", "Up", "Average", "Paeth"), num("PNG Deflate Level", 9)}},
		{"Image Brightness / Contrast", []engine.Ingredient{num("Brightness", 0), num("Contrast", 0)}},
		{"Image Hue/Saturation/Lightness", []engine.Ingredient{num("Hue", 0), num("Saturation", 0), num("Lightness", 0)}}, {"Normalise Image", nil}, {"Dither Image", nil},
		{"Blur Image", []engine.Ingredient{num("Amount", 5), opt("Type", "Fast", "Fast", "Gaussian")}},
		{"Sharpen Image", []engine.Ingredient{num("Radius", 2), num("Amount", 1), num("Threshold", 10)}},
	}
	for _, entry := range entries {
		name := entry.name
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Multimedia", Description: "Transform an image. Output is PNG, except format conversion and channel splitting (ZIP); font faces use a built-in bitmap font. Hermite, Bezier, TIFF and explicit PNG filters are unavailable.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: entry.args, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				data, err := io.ReadAll(io.LimitReader(r, engine.Unlimited))
				if err != nil {
					return err
				}
				if len(data) > engine.Unlimited {
					return fmt.Errorf("image input exceeds 64 MiB")
				}
				cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
				if err != nil {
					return fmt.Errorf("invalid image: %w", err)
				}
				if !multimediaSize(cfg.Width, cfg.Height) {
					return fmt.Errorf("invalid image dimensions")
				}
				src, _, err := image.Decode(bytes.NewReader(data))
				if err != nil {
					return err
				}
				out, err := multimediaApply(ctx, name, args, src)
				if err != nil {
					return err
				}
				if name == "Split Colour Channels" {
					z := zip.NewWriter(w)
					for channel, label := range []string{"red.png", "green.png", "blue.png"} {
						f, e := z.Create(label)
						if e != nil {
							return e
						}
						img := image.NewNRGBA(out.Bounds())
						for y := 0; y < out.Bounds().Dy(); y++ {
							if e := ctx.Err(); e != nil {
								return e
							}
							for x := 0; x < out.Bounds().Dx(); x++ {
								p := out.NRGBAAt(x, y)
								switch channel {
								case 0:
									p.G = 0
									p.B = 0
								case 1:
									p.R = 0
									p.B = 0
								case 2:
									p.R = 0
									p.G = 0
								}
								img.SetNRGBA(x, y, p)
							}
						}
						if e := png.Encode(f, img); e != nil {
							return e
						}
					}
					return z.Close()
				}
				if name == "Convert Image Format" {
					switch engine.ArgString(args, 0, "JPEG") {
					case "JPEG":
						q := engine.ArgInt(args, 1, 80)
						if q < 1 || q > 100 {
							return fmt.Errorf("invalid JPEG quality")
						}
						return jpeg.Encode(w, out, &jpeg.Options{Quality: q})
					case "GIF":
						return gif.Encode(w, out, nil)
					case "BMP":
						return multimediaBMP(ctx, w, out)
					case "PNG":
						if engine.ArgString(args, 2, "Auto") != "Auto" {
							return fmt.Errorf("PNG filter selection is unavailable")
						}
						level := engine.ArgInt(args, 3, 9)
						if level < 0 || level > 9 {
							return fmt.Errorf("invalid PNG compression level")
						}
						enc := png.Encoder{CompressionLevel: png.DefaultCompression}
						if level == 0 {
							enc.CompressionLevel = png.NoCompression
						}
						return enc.Encode(w, out)
					default:
						return fmt.Errorf("unsupported output format (TIFF encoding is unavailable)")
					}
				}
				return png.Encode(w, out)
			}), nil
		}})
	}
}
func multimediaSize(w, h int) bool { return w > 0 && h > 0 && int64(w)*int64(h) <= multimediaMaxPixels }
func multimediaFloat(a []any, i int, d float64) float64 {
	if i >= len(a) || a[i] == nil {
		return d
	}
	switch v := a[i].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		var x float64
		if _, err := fmt.Sscan(v, &x); err == nil {
			return x
		}
	}
	return d
}
func multimediaApply(ctx context.Context, name string, a []any, src image.Image) (*image.NRGBA, error) {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	src0 := image.NewNRGBA(image.Rect(0, 0, sw, sh))
	draw.Draw(src0, src0.Bounds(), src, b.Min, draw.Src)
	if name == "Convert Image Format" || name == "Split Colour Channels" {
		return src0, nil
	}
	if name == "Add Text To Image" {
		if err := multimediaText(ctx, src0, a); err != nil {
			return nil, err
		}
		return src0, nil
	}
	if name == "Image Hue/Saturation/Lightness" {
		if err := multimediaHSL(ctx, src0, a); err != nil {
			return nil, err
		}
		return src0, nil
	}
	if name == "Resize Image" || name == "Contain Image" || name == "Cover Image" {
		w, h := engine.ArgInt(a, 0, 100), engine.ArgInt(a, 1, 100)
		if w <= 0 || h <= 0 || w > multimediaMaxPixels || h > multimediaMaxPixels {
			return nil, fmt.Errorf("invalid output dimensions")
		}
		if name == "Resize Image" && engine.ArgString(a, 2, "Pixels") == "Percent" {
			w = int(float64(sw) * float64(w) / 100)
			h = int(float64(sh) * float64(h) / 100)
		}
		if !multimediaSize(w, h) {
			return nil, fmt.Errorf("invalid output dimensions")
		}
		ai := 4
		if name != "Resize Image" {
			ai = 4
		}
		method := engine.ArgString(a, ai, "Bilinear")
		if method != "Bilinear" && method != "Nearest Neighbour" && method != "Bicubic" {
			return nil, fmt.Errorf("resizing algorithm %q unavailable", method)
		}
		rw, rh := w, h
		if name != "Resize Image" || engine.ArgBool(a, 3, false) {
			ratio := math.Min(float64(w)/float64(sw), float64(h)/float64(sh))
			if name == "Cover Image" {
				ratio = math.Max(float64(w)/float64(sw), float64(h)/float64(sh))
			}
			rw = int(math.Round(float64(sw) * ratio))
			rh = int(math.Round(float64(sh) * ratio))
			if !multimediaSize(rw, rh) {
				return nil, fmt.Errorf("scaled image exceeds limit")
			}
		}
		scaled, err := multimediaScale(ctx, src0, rw, rh, method)
		if err != nil {
			return nil, err
		}
		if name == "Resize Image" {
			return scaled, nil
		}
		out := image.NewNRGBA(image.Rect(0, 0, w, h))
		if name == "Contain Image" && engine.ArgBool(a, 5, true) {
			draw.Draw(out, out.Bounds(), image.NewUniform(color.NRGBA{A: 255}), image.Point{}, draw.Src)
		}
		x, y := (w-rw)/2, (h-rh)/2
		switch engine.ArgString(a, 2, "Center") {
		case "Left":
			x = 0
		case "Right":
			x = w - rw
		}
		switch engine.ArgString(a, 3, "Middle") {
		case "Top":
			y = 0
		case "Bottom":
			y = h - rh
		}
		draw.Draw(out, image.Rect(x, y, x+rw, y+rh), scaled, image.Point{}, draw.Over)
		return out, nil
	}
	if name == "Crop Image" {
		if engine.ArgBool(a, 4, false) {
			return multimediaAutocrop(ctx, src0, a)
		}
		x, y, w, h := engine.ArgInt(a, 0, 0), engine.ArgInt(a, 1, 0), engine.ArgInt(a, 2, 10), engine.ArgInt(a, 3, 10)
		if x < 0 || y < 0 || !multimediaSize(w, h) || x > sw || y > sh || w > sw-x || h > sh-y {
			return nil, fmt.Errorf("crop outside image")
		}
		out := image.NewNRGBA(image.Rect(0, 0, w, h))
		draw.Draw(out, out.Bounds(), src0, image.Pt(x, y), draw.Src)
		return out, nil
	}
	if name == "Rotate Image" {
		angle := multimediaFloat(a, 0, 90)
		if math.IsNaN(angle) || math.IsInf(angle, 0) {
			return nil, fmt.Errorf("invalid angle")
		}
		rad := angle * math.Pi / 180
		c, s := math.Cos(rad), math.Sin(rad)
		w, h := int(math.Ceil(math.Abs(float64(sw)*c)+math.Abs(float64(sh)*s)-1e-9)), int(math.Ceil(math.Abs(float64(sw)*s)+math.Abs(float64(sh)*c)-1e-9))
		if !multimediaSize(w, h) {
			return nil, fmt.Errorf("invalid output dimensions")
		}
		out := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			for x := 0; x < w; x++ {
				dx, dy := float64(x)-float64(w-1)/2, float64(y)-float64(h-1)/2
				sx := int(math.Round(c*dx - s*dy + float64(sw-1)/2))
				sy := int(math.Round(s*dx + c*dy + float64(sh-1)/2))
				if sx >= 0 && sx < sw && sy >= 0 && sy < sh {
					out.SetNRGBA(x, y, src0.NRGBAAt(sx, sy))
				}
			}
		}
		return out, nil
	}
	if name == "Blur Image" || name == "Sharpen Image" {
		radius := engine.ArgInt(a, 0, 5)
		if radius < 1 || radius > 100 {
			return nil, fmt.Errorf("radius must be 1..100")
		}
		kind := engine.ArgString(a, 1, "Fast")
		if name == "Blur Image" && kind != "Fast" && kind != "Gaussian" {
			return nil, fmt.Errorf("unknown blur type %q", kind)
		}
		if int64(sw)*int64(sh)*int64(radius) > 100000000 {
			return nil, fmt.Errorf("blur workload exceeds limit")
		}
		var blur *image.NRGBA
		var err error
		if name == "Blur Image" && kind == "Gaussian" {
			blur, err = multimediaGaussian(ctx, src0, radius)
		} else {
			blur, err = multimediaBlur(ctx, src0, radius)
		}
		if err != nil {
			return nil, err
		}
		if name == "Blur Image" {
			return blur, nil
		}
		amount := multimediaFloat(a, 1, 1)
		threshold := multimediaFloat(a, 2, 10)
		if amount < 0 || amount > 10 || threshold < 0 || threshold > 100 {
			return nil, fmt.Errorf("invalid sharpening parameters")
		}
		for y := 0; y < sh; y++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			for x := 0; x < sw; x++ {
				p, q := src0.NRGBAAt(x, y), blur.NRGBAAt(x, y)
				f := func(v, u uint8) uint8 {
					d := float64(v) - float64(u)
					if math.Abs(d) < threshold {
						return v
					}
					return multimediaClamp(float64(v) + amount*d)
				}
				p.R = f(p.R, q.R)
				p.G = f(p.G, q.G)
				p.B = f(p.B, q.B)
				src0.SetNRGBA(x, y, p)
			}
		}
		return src0, nil
	}
	mins, maxs := [3]uint8{255, 255, 255}, [3]uint8{}
	if name == "Normalise Image" {
		for y := 0; y < sh; y++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			for x := 0; x < sw; x++ {
				p := src0.NRGBAAt(x, y)
				for i, v := range []uint8{p.R, p.G, p.B} {
					if v < mins[i] {
						mins[i] = v
					}
					if v > maxs[i] {
						maxs[i] = v
					}
				}
			}
		}
	}

	brightness, contrast := multimediaFloat(a, 0, 0), multimediaFloat(a, 1, 0)
	if name == "Image Brightness / Contrast" && (math.Abs(brightness) > 100 || math.Abs(contrast) > 100 || math.IsNaN(brightness) || math.IsNaN(contrast)) {
		return nil, fmt.Errorf("brightness and contrast must be between -100 and 100")
	}
	matrix := [4][4]int{{1, 9, 3, 11}, {13, 5, 15, 7}, {4, 12, 2, 10}, {16, 8, 14, 6}}
	for y := 0; y < sh; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := 0; x < sw; x++ {
			p := src0.NRGBAAt(x, y)
			fn := func(v uint8, channel int) uint8 {
				switch name {
				case "Normalise Image":
					if maxs[channel] > mins[channel] {
						return uint8((int(v) - int(mins[channel])) * 255 / (int(maxs[channel]) - int(mins[channel])))
					}
				case "Dither Image":
					return multimediaClamp(float64(v) + float64(matrix[y%4][x%4]))
				case "Image Brightness / Contrast":
					f := float64(v)
					if brightness != 0 {
						f = float64(multimediaClamp(f * brightness / 100))
					}
					if contrast == 100 {
						if f > 127 {
							return 255
						}
						return 0
					}
					c := (100 + contrast) / (100 - contrast)
					f = (f-127)*c + 127
					return multimediaClamp(f)
				}
				return v
			}
			p.R = fn(p.R, 0)
			p.G = fn(p.G, 1)
			p.B = fn(p.B, 2)
			src0.SetNRGBA(x, y, p)
		}
	}
	return src0, nil
}
func multimediaScale(ctx context.Context, src *image.NRGBA, w, h int, method string) (*image.NRGBA, error) {
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < h; y++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		for x := 0; x < w; x++ {
			if method == "Bicubic" {
				out.SetNRGBA(x, y, multimediaBicubic(src, x, y, w, h))
				continue
			}
			if method == "Nearest Neighbour" {
				out.SetNRGBA(x, y, src.NRGBAAt(x*sw/w, y*sh/h))
				continue
			}
			fx := (float64(x)+.5)*float64(sw)/float64(w) - .5
			fy := (float64(y)+.5)*float64(sh)/float64(h) - .5
			ix, iy := int(math.Floor(fx)), int(math.Floor(fy))
			tx, ty := fx-float64(ix), fy-float64(iy)
			var sums [4]float64
			for dy := 0; dy < 2; dy++ {
				for dx := 0; dx < 2; dx++ {
					xx, yy := ix+dx, iy+dy
					if xx < 0 {
						xx = 0
					}
					if yy < 0 {
						yy = 0
					}
					if xx >= sw {
						xx = sw - 1
					}
					if yy >= sh {
						yy = sh - 1
					}
					p := src.NRGBAAt(xx, yy)
					weight := math.Abs(float64(dx)-1+tx) * math.Abs(float64(dy)-1+ty)
					sums[0] += float64(p.R) * weight
					sums[1] += float64(p.G) * weight
					sums[2] += float64(p.B) * weight
					sums[3] += float64(p.A) * weight
				}
			}
			out.SetNRGBA(x, y, color.NRGBA{multimediaClamp(sums[0]), multimediaClamp(sums[1]), multimediaClamp(sums[2]), multimediaClamp(sums[3])})
		}
	}
	return out, nil
}
func multimediaBlur(ctx context.Context, src *image.NRGBA, r int) (*image.NRGBA, error) {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	tmp := image.NewNRGBA(src.Bounds())
	out := image.NewNRGBA(src.Bounds())
	for pass := 0; pass < 2; pass++ {
		from, to := src, tmp
		if pass == 1 {
			from, to = tmp, out
		}
		for y := 0; y < h; y++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			for x := 0; x < w; x++ {
				var sum [4]int
				n := 0
				for k := -r; k <= r; k++ {
					xx, yy := x, y
					if pass == 0 {
						xx += k
					} else {
						yy += k
					}
					if xx < 0 || xx >= w || yy < 0 || yy >= h {
						continue
					}
					p := from.NRGBAAt(xx, yy)
					sum[0] += int(p.R)
					sum[1] += int(p.G)
					sum[2] += int(p.B)
					sum[3] += int(p.A)
					n++
				}
				to.SetNRGBA(x, y, color.NRGBA{uint8(sum[0] / n), uint8(sum[1] / n), uint8(sum[2] / n), uint8(sum[3] / n)})
			}
		}
	}
	return out, nil
}
