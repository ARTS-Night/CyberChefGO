package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"math"
	"strings"
)

func multimediaBMP(ctx context.Context, w io.Writer, img *image.NRGBA) error {
	width, height := img.Bounds().Dx(), img.Bounds().Dy()
	stride := (width*3 + 3) &^ 3
	size := 54 + stride*height
	hdr := make([]byte, 54)
	copy(hdr, "BM")
	binary.LittleEndian.PutUint32(hdr[2:], uint32(size))
	binary.LittleEndian.PutUint32(hdr[10:], 54)
	binary.LittleEndian.PutUint32(hdr[14:], 40)
	binary.LittleEndian.PutUint32(hdr[18:], uint32(width))
	binary.LittleEndian.PutUint32(hdr[22:], uint32(height))
	binary.LittleEndian.PutUint16(hdr[26:], 1)
	binary.LittleEndian.PutUint16(hdr[28:], 24)
	binary.LittleEndian.PutUint32(hdr[34:], uint32(stride*height))
	if _, err := w.Write(hdr); err != nil {
		return err
	}
	row := make([]byte, stride)
	for y := height - 1; y >= 0; y-- {
		if err := ctx.Err(); err != nil {
			return err
		}
		for x := 0; x < width; x++ {
			p := img.NRGBAAt(x, y)
			row[x*3] = p.B
			row[x*3+1] = p.G
			row[x*3+2] = p.R
		}
		if _, err := w.Write(row); err != nil {
			return err
		}
	}
	return nil
}
func multimediaGaussian(ctx context.Context, src *image.NRGBA, r int) (*image.NRGBA, error) {
	weights := make([]float64, 2*r+1)
	sigma := math.Max(0.5, float64(r)/2)
	for k := -r; k <= r; k++ {
		weights[k+r] = math.Exp(-float64(k*k) / (2 * sigma * sigma))
	}
	tmp := image.NewNRGBA(src.Bounds())
	out := image.NewNRGBA(src.Bounds())
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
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
				var sums [4]float64
				total := 0.0
				for k := -r; k <= r; k++ {
					xx, yy := x, y
					if pass == 0 {
						xx += k
					} else {
						yy += k
					}
					if xx < 0 || yy < 0 || xx >= w || yy >= h {
						continue
					}
					p := from.NRGBAAt(xx, yy)
					v := weights[k+r]
					total += v
					sums[0] += float64(p.R) * v
					sums[1] += float64(p.G) * v
					sums[2] += float64(p.B) * v
					sums[3] += float64(p.A) * v
				}
				to.SetNRGBA(x, y, color.NRGBA{multimediaClamp(sums[0] / total), multimediaClamp(sums[1] / total), multimediaClamp(sums[2] / total), multimediaClamp(sums[3] / total)})
			}
		}
	}
	return out, nil
}
func multimediaBicubic(src *image.NRGBA, x, y, w, h int) color.NRGBA {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	fx := (float64(x)+.5)*float64(sw)/float64(w) - .5
	fy := (float64(y)+.5)*float64(sh)/float64(h) - .5
	ix, iy := int(math.Floor(fx)), int(math.Floor(fy))
	kernel := func(v float64) float64 {
		v = math.Abs(v)
		if v < 1 {
			return 1.5*v*v*v - 2.5*v*v + 1
		}
		if v < 2 {
			return -.5*v*v*v + 2.5*v*v - 4*v + 2
		}
		return 0
	}
	var sums [4]float64
	for dy := -1; dy <= 2; dy++ {
		for dx := -1; dx <= 2; dx++ {
			xx, yy := ix+dx, iy+dy
			weight := kernel(fx-float64(xx)) * kernel(fy-float64(yy))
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
			sums[0] += float64(p.R) * weight
			sums[1] += float64(p.G) * weight
			sums[2] += float64(p.B) * weight
			sums[3] += float64(p.A) * weight
		}
	}
	return color.NRGBA{multimediaClamp(sums[0]), multimediaClamp(sums[1]), multimediaClamp(sums[2]), multimediaClamp(sums[3])}
}
func multimediaAutocrop(ctx context.Context, src *image.NRGBA, a []any) (*image.NRGBA, error) {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	tol := multimediaFloat(a, 5, .02)
	keep := engine.ArgInt(a, 8, 0)
	if math.IsNaN(tol) || tol < 0 || tol > 100 || keep < 0 {
		return nil, fmt.Errorf("invalid autocrop options")
	}
	base := src.NRGBAAt(0, 0)
	same := func(p color.NRGBA) bool {
		return math.Abs(float64(p.R)-float64(base.R))+math.Abs(float64(p.G)-float64(base.G))+math.Abs(float64(p.B)-float64(base.B))+math.Abs(float64(p.A)-float64(base.A)) <= tol*4*255/100
	}
	l, t, r, b := 0, 0, w, h
	for t < b {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ok := true
		for x := l; x < r; x++ {
			if !same(src.NRGBAAt(x, t)) {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		t++
	}
	for b > t {
		ok := true
		for x := l; x < r; x++ {
			if !same(src.NRGBAAt(x, b-1)) {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		b--
	}
	for l < r {
		ok := true
		for y := t; y < b; y++ {
			if !same(src.NRGBAAt(l, y)) {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		l++
	}
	for r > l {
		ok := true
		for y := t; y < b; y++ {
			if !same(src.NRGBAAt(r-1, y)) {
				ok = false
				break
			}
		}
		if !ok {
			break
		}
		r--
	}
	if t == b || l == r {
		return src, nil
	}
	if engine.ArgBool(a, 6, true) && (l == 0 || t == 0 || r == w || b == h) {
		return src, nil
	}
	if engine.ArgBool(a, 7, false) {
		dx := min(l, w-r)
		dy := min(t, h-b)
		l = dx
		r = w - dx
		t = dy
		b = h - dy
	}
	l = max(0, l-keep)
	t = max(0, t-keep)
	r = min(w, r+keep)
	b = min(h, b+keep)
	out := image.NewNRGBA(image.Rect(0, 0, r-l, b-t))
	draw.Draw(out, out.Bounds(), src, image.Pt(l, t), draw.Src)
	return out, nil
}

// Glyphs are seven rows of five binary pixels. Lowercase uses uppercase shapes.
var multimediaGlyphs = map[rune][7]string{
	'A': {"01110", "10001", "10001", "11111", "10001", "10001", "10001"}, 'B': {"11110", "10001", "10001", "11110", "10001", "10001", "11110"}, 'C': {"01111", "10000", "10000", "10000", "10000", "10000", "01111"}, 'D': {"11110", "10001", "10001", "10001", "10001", "10001", "11110"}, 'E': {"11111", "10000", "10000", "11110", "10000", "10000", "11111"}, 'F': {"11111", "10000", "10000", "11110", "10000", "10000", "10000"}, 'G': {"01111", "10000", "10000", "10111", "10001", "10001", "01111"}, 'H': {"10001", "10001", "10001", "11111", "10001", "10001", "10001"}, 'I': {"11111", "00100", "00100", "00100", "00100", "00100", "11111"}, 'J': {"00111", "00010", "00010", "00010", "10010", "10010", "01100"}, 'K': {"10001", "10010", "10100", "11000", "10100", "10010", "10001"}, 'L': {"10000", "10000", "10000", "10000", "10000", "10000", "11111"}, 'M': {"10001", "11011", "10101", "10101", "10001", "10001", "10001"}, 'N': {"10001", "11001", "10101", "10011", "10001", "10001", "10001"}, 'O': {"01110", "10001", "10001", "10001", "10001", "10001", "01110"}, 'P': {"11110", "10001", "10001", "11110", "10000", "10000", "10000"}, 'Q': {"01110", "10001", "10001", "10001", "10101", "10010", "01101"}, 'R': {"11110", "10001", "10001", "11110", "10100", "10010", "10001"}, 'S': {"01111", "10000", "10000", "01110", "00001", "00001", "11110"}, 'T': {"11111", "00100", "00100", "00100", "00100", "00100", "00100"}, 'U': {"10001", "10001", "10001", "10001", "10001", "10001", "01110"}, 'V': {"10001", "10001", "10001", "10001", "10001", "01010", "00100"}, 'W': {"10001", "10001", "10001", "10101", "10101", "10101", "01010"}, 'X': {"10001", "10001", "01010", "00100", "01010", "10001", "10001"}, 'Y': {"10001", "10001", "01010", "00100", "00100", "00100", "00100"}, 'Z': {"11111", "00001", "00010", "00100", "01000", "10000", "11111"},
	'0': {"01110", "10001", "10011", "10101", "11001", "10001", "01110"}, '1': {"00100", "01100", "00100", "00100", "00100", "00100", "01110"}, '2': {"01110", "10001", "00001", "00010", "00100", "01000", "11111"}, '3': {"11110", "00001", "00001", "01110", "00001", "00001", "11110"}, '4': {"00010", "00110", "01010", "10010", "11111", "00010", "00010"}, '5': {"11111", "10000", "10000", "11110", "00001", "00001", "11110"}, '6': {"01110", "10000", "10000", "11110", "10001", "10001", "01110"}, '7': {"11111", "00001", "00010", "00100", "01000", "01000", "01000"}, '8': {"01110", "10001", "10001", "01110", "10001", "10001", "01110"}, '9': {"01110", "10001", "10001", "01111", "00001", "00001", "01110"}, '?': {"01110", "10001", "00001", "00010", "00100", "00000", "00100"}, '!': {"00100", "00100", "00100", "00100", "00100", "00000", "00100"}, '.': {"00000", "00000", "00000", "00000", "00000", "00110", "00110"}, '-': {"00000", "00000", "00000", "11111", "00000", "00000", "00000"}, ' ': {}}

func multimediaText(ctx context.Context, img *image.NRGBA, a []any) error {
	text := strings.ToUpper(engine.ArgString(a, 0, ""))
	size := engine.ArgInt(a, 5, 32)
	if size < 8 || size > 4096 {
		return fmt.Errorf("invalid font size")
	}
	scale := max(1, size/7)
	lines := strings.Split(text, "\n")
	wid := 0
	for _, line := range lines {
		wid = max(wid, len([]rune(line))*6*scale)
	}
	height := len(lines) * 8 * scale
	x, y := engine.ArgInt(a, 3, 0), engine.ArgInt(a, 4, 0)
	switch engine.ArgString(a, 1, "None") {
	case "Left":
		x = 0
	case "Center":
		x = (img.Bounds().Dx() - wid) / 2
	case "Right":
		x = img.Bounds().Dx() - wid
	}
	switch engine.ArgString(a, 2, "None") {
	case "Top":
		y = 0
	case "Middle":
		y = (img.Bounds().Dy() - height) / 2
	case "Bottom":
		y = img.Bounds().Dy() - height
	}
	vals := [4]uint8{}
	for i := 0; i < 4; i++ {
		v := engine.ArgInt(a, 7+i, 255)
		if v < 0 || v > 255 {
			return fmt.Errorf("invalid text colour")
		}
		vals[i] = uint8(v)
	}
	ink := image.NewUniform(color.NRGBA{vals[0], vals[1], vals[2], vals[3]})
	for li, line := range lines {
		if err := ctx.Err(); err != nil {
			return err
		}
		for col, ch := range []rune(line) {
			glyph, ok := multimediaGlyphs[ch]
			if !ok {
				glyph = multimediaGlyphs['?']
			}
			for gy, row := range glyph {
				for gx, v := range row {
					if v == '1' {
						rect := image.Rect(x+(col*6+gx)*scale, y+(li*8+gy)*scale, x+(col*6+gx+1)*scale, y+(li*8+gy+1)*scale)
						draw.Draw(img, rect, ink, image.Point{}, draw.Over)
					}
				}
			}
		}
	}
	return nil
}
