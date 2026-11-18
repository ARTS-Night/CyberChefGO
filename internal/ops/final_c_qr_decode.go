package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"math/bits"
)

func finalCQRDiv(a, b byte) byte {
	if a == 0 {
		return 0
	}
	for i := 0; i < 255; i++ {
		if finalCQRGFMul(b, finalCQRPower(i)) == a {
			return finalCQRPower(i)
		}
	}
	return 0
}
func finalCQRFix(p []byte, ec int) error {
	sy := make([]byte, ec)
	nonzero := false
	for i := range sy {
		x := finalCQRPower(i)
		for _, b := range p {
			sy[i] = finalCQRGFMul(sy[i], x) ^ b
		}
		nonzero = nonzero || sy[i] != 0
	}
	if !nonzero {
		return nil
	}
	c := make([]byte, ec+1)
	old := make([]byte, ec+1)
	c[0] = 1
	old[0] = 1
	length, m := 0, 1
	last := byte(1)
	for n := 0; n < ec; n++ {
		d := sy[n]
		for i := 1; i <= length; i++ {
			d ^= finalCQRGFMul(c[i], sy[n-i])
		}
		if d == 0 {
			m++
			continue
		}
		tmp := append([]byte(nil), c...)
		factor := finalCQRDiv(d, last)
		for i := 0; i+m < len(c); i++ {
			c[i+m] ^= finalCQRGFMul(factor, old[i])
		}
		if 2*length <= n {
			length = n + 1 - length
			old = tmp
			last = d
			m = 1
		} else {
			m++
		}
	}
	if length == 0 || length*2 > ec {
		return fmt.Errorf("uncorrectable QR block")
	}
	var pos []int
	for j := 0; j < len(p); j++ {
		x := finalCQRPower(-(len(p) - 1 - j))
		sum := byte(0)
		for i := length; i >= 0; i-- {
			sum = finalCQRGFMul(sum, x) ^ c[i]
		}
		if sum == 0 {
			pos = append(pos, j)
		}
	}
	if len(pos) != length {
		return fmt.Errorf("uncorrectable QR locations")
	}
	a := make([][]byte, length)
	for row := 0; row < length; row++ {
		a[row] = make([]byte, length+1)
		for col, j := range pos {
			a[row][col] = finalCQRPower(row * (len(p) - 1 - j))
		}
		a[row][length] = sy[row]
	}
	for col := 0; col < length; col++ {
		pivot := col
		for pivot < length && a[pivot][col] == 0 {
			pivot++
		}
		if pivot == length {
			return fmt.Errorf("uncorrectable QR magnitudes")
		}
		a[col], a[pivot] = a[pivot], a[col]
		z := a[col][col]
		for k := col; k <= length; k++ {
			a[col][k] = finalCQRDiv(a[col][k], z)
		}
		for row := 0; row < length; row++ {
			if row == col {
				continue
			}
			z = a[row][col]
			for k := col; k <= length; k++ {
				a[row][k] ^= finalCQRGFMul(z, a[col][k])
			}
		}
	}
	for i, j := range pos {
		p[j] ^= a[i][length]
	}
	for i := 0; i < ec; i++ {
		v := byte(0)
		for _, b := range p {
			v = finalCQRGFMul(v, finalCQRPower(i)) ^ b
		}
		if v != 0 {
			return fmt.Errorf("uncorrectable QR block")
		}
	}
	return nil
}
func finalCQRDeinterleave(v, level int, raw []byte) ([]byte, error) {
	p := finalCQRBlocks[v-1][level]
	var blocks [][]byte
	var lens []int
	for g := 1; g <= 3; g += 2 {
		for k := 0; k < p[g]; k++ {
			lens = append(lens, p[g+1])
			blocks = append(blocks, make([]byte, p[g+1]+p[0]))
		}
	}
	at := 0
	for j := 0; j <= p[2]; j++ {
		for k, b := range blocks {
			if j < lens[k] {
				if at >= len(raw) {
					return nil, fmt.Errorf("truncated QR")
				}
				b[j] = raw[at]
				at++
			}
		}
	}
	for j := 0; j < p[0]; j++ {
		for k, b := range blocks {
			if at >= len(raw) {
				return nil, fmt.Errorf("truncated QR")
			}
			b[lens[k]+j] = raw[at]
			at++
		}
	}
	var out []byte
	for i, b := range blocks {
		if e := finalCQRFix(b, p[0]); e != nil {
			return nil, e
		}
		out = append(out, b[:lens[i]]...)
	}
	return out, nil
}

type finalCQRReader struct {
	b   []byte
	pos int
}

func (r *finalCQRReader) read(n int) (int, error) {
	if n < 0 || r.pos+n > len(r.b)*8 {
		return 0, fmt.Errorf("truncated QR segment")
	}
	v := 0
	for i := 0; i < n; i++ {
		v = v<<1 | int(r.b[r.pos/8]>>uint(7-r.pos%8)&1)
		r.pos++
	}
	return v, nil
}
func finalCQRParseData(v int, data []byte) ([]byte, error) {
	r := finalCQRReader{b: data}
	out := []byte{}
	group := 0
	if v >= 10 {
		group = 1
	}
	if v >= 27 {
		group = 2
	}
	for r.pos+4 <= len(data)*8 {
		mode, e := r.read(4)
		if e != nil {
			return nil, e
		}
		if mode == 0 {
			return out, nil
		}
		if mode == 7 {
			v, e := r.read(8)
			if e != nil {
				return nil, e
			}
			if v&128 != 0 {
				n := 8
				if v&64 != 0 {
					n = 16
				}
				if _, e = r.read(n); e != nil {
					return nil, e
				}
			}
			continue
		}
		widths, ok := map[int][3]int{1: {10, 12, 14}, 2: {9, 11, 13}, 4: {8, 16, 16}}[mode]
		if !ok {
			return nil, fmt.Errorf("unsupported QR mode %d", mode)
		}
		n, e := r.read(widths[group])
		if e != nil {
			return nil, e
		}
		if n > len(data)*3 {
			return nil, fmt.Errorf("invalid QR length")
		}
		for n > 0 {
			switch mode {
			case 1:
				k := n
				if k > 3 {
					k = 3
				}
				x, e := r.read([]int{0, 4, 7, 10}[k])
				if e != nil || x >= []int{1, 10, 100, 1000}[k] {
					return nil, fmt.Errorf("invalid numeric segment")
				}
				for i := k - 1; i >= 0; i-- {
					div := []int{1, 10, 100}[i]
					out = append(out, byte('0'+x/div%10))
				}
				n -= k
			case 2:
				k := n
				if k > 2 {
					k = 2
				}
				w := 6
				if k == 2 {
					w = 11
				}
				x, e := r.read(w)
				if e != nil || x >= 45*45 || (k == 1 && x >= 45) {
					return nil, fmt.Errorf("invalid alphanumeric segment")
				}
				if k == 2 {
					out = append(out, finalCQRAlpha[x/45])
					x %= 45
				}
				out = append(out, finalCQRAlpha[x])
				n -= k
			case 4:
				x, e := r.read(8)
				if e != nil {
					return nil, e
				}
				out = append(out, byte(x))
				n--
			}
		}
	}
	return out, nil
}
func finalCQRReadMatrix(grid [][]bool) ([]byte, error) {
	n := len(grid)
	v := (n - 17) / 4
	if v < 1 || v > 40 || v*4+17 != n {
		return nil, fmt.Errorf("invalid QR size")
	}
	format := 0
	for i := 0; i <= 5; i++ {
		if grid[i][8] {
			format |= 1 << i
		}
	}
	for _, p := range [][3]int{{8, 7, 6}, {8, 8, 7}, {7, 8, 8}} {
		if grid[p[1]][p[0]] {
			format |= 1 << p[2]
		}
	}
	for i := 9; i < 15; i++ {
		if grid[8][14-i] {
			format |= 1 << i
		}
	}
	level, mask, best := -1, -1, 16
	for l := 0; l < 4; l++ {
		for m := 0; m < 8; m++ {
			d := bits.OnesCount(uint(format ^ finalCQRFormat(l, m)))
			if d < best {
				best = d
				level = l
				mask = m
			}
		}
	}
	if best > 3 {
		return nil, fmt.Errorf("invalid QR format")
	}
	q := finalCQRNew(v)
	var raw []byte
	count := 0
	for right := n - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for z := 0; z < n; z++ {
			y := z
			if (right+1)&2 == 0 {
				y = n - 1 - z
			}
			for dx := 0; dx < 2; dx++ {
				x := right - dx
				if q.funcs[y][x] {
					continue
				}
				if count%8 == 0 {
					raw = append(raw, 0)
				}
				if grid[y][x] != finalCQRMask(mask, x, y) {
					raw[len(raw)-1] |= 1 << uint(7-count%8)
				}
				count++
			}
		}
	}
	data, e := finalCQRDeinterleave(v, level, raw)
	if e != nil {
		return nil, e
	}
	return finalCQRParseData(v, data)
}
func finalCQRRotate(g [][]bool) [][]bool {
	n := len(g)
	out := make([][]bool, n)
	for y := 0; y < n; y++ {
		out[y] = make([]bool, n)
		for x := 0; x < n; x++ {
			out[y][x] = g[n-1-x][y]
		}
	}
	return out
}
func finalCQRImage(b []byte) (image.Image, error) {
	if len(b) >= 54 && string(b[:2]) == "BM" {
		off := int(binary.LittleEndian.Uint32(b[10:]))
		w := int(int32(binary.LittleEndian.Uint32(b[18:])))
		h0 := int(int32(binary.LittleEndian.Uint32(b[22:])))
		h := h0
		if h < 0 {
			h = -h
		}
		depth := int(binary.LittleEndian.Uint16(b[28:]))
		if w <= 0 || h <= 0 || w > 16384 || h > 16384 || (depth != 24 && depth != 32) || binary.LittleEndian.Uint32(b[30:]) != 0 {
			return nil, fmt.Errorf("unsupported BMP")
		}
		stride := ((w*depth + 31) / 32) * 4
		if off < 0 || off > len(b) || h > (len(b)-off)/stride {
			return nil, fmt.Errorf("truncated BMP")
		}
		im := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			src := y
			if h0 > 0 {
				src = h - 1 - y
			}
			for x := 0; x < w; x++ {
				p := off + src*stride + x*depth/8
				im.SetRGBA(x, y, color.RGBA{R: b[p+2], G: b[p+1], B: b[p], A: 255})
			}
		}
		return im, nil
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width)*int64(cfg.Height) > 100000000 {
		return nil, fmt.Errorf("invalid image dimensions")
	}
	im, _, e := image.Decode(bytes.NewReader(b))
	return im, e
}
func finalCQRDecode(b []byte) ([]byte, error) {
	im, e := finalCQRImage(b)
	if e != nil {
		return nil, e
	}
	rect := im.Bounds()
	w, h := rect.Dx(), rect.Dy()
	if w == 0 || h == 0 || int64(w)*int64(h) > 100000000 {
		return nil, fmt.Errorf("invalid image dimensions")
	}
	hist := [256]int{}
	gray := make([]byte, w*h)
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			r, g, b, a := im.At(x+rect.Min.X, y+rect.Min.Y).RGBA()
			// RGBA components are premultiplied; composite transparent pixels on white.
			lum := (299*r+587*g+114*b)/1000 + (65535 - a)
			v := byte(lum >> 8)
			gray[y*w+x] = v
			hist[v]++
		}
	}
	total := w * h
	sum := 0
	for i, n := range hist {
		sum += i * n
	}
	var left, leftSum int
	best := -1.0
	threshold := 0
	for i, n := range hist {
		left += n
		leftSum += i * n
		if left == 0 || left == total {
			continue
		}
		diff := float64(leftSum)/float64(left) - float64(sum-leftSum)/float64(total-left)
		score := float64(left) * float64(total-left) * diff * diff
		if score > best {
			best = score
			threshold = i
		}
	}
	if best < 0 {
		return nil, fmt.Errorf("image has no contrast")
	}
	if out, ok := finalCQRDetect(gray, w, h, threshold); ok {
		return out, nil
	}
	minx, miny, maxx, maxy := w, h, -1, -1
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if int(gray[y*w+x]) <= threshold {
				if x < minx {
					minx = x
				}
				if x > maxx {
					maxx = x
				}
				if y < miny {
					miny = y
				}
				if y > maxy {
					maxy = y
				}
			}
		}
	}
	if maxx-minx != maxy-miny {
		return nil, fmt.Errorf("QR must be axis aligned and square")
	}
	span := maxx - minx + 1
	for v := 1; v <= 40; v++ {
		n := 17 + 4*v
		if span%n != 0 {
			continue
		}
		scale := span / n
		if scale < 1 {
			continue
		}
		g := make([][]bool, n)
		for y := 0; y < n; y++ {
			g[y] = make([]bool, n)
			for x := 0; x < n; x++ {
				g[y][x] = int(gray[(miny+y*scale+scale/2)*w+minx+x*scale+scale/2]) <= threshold
			}
		}
		for rot := 0; rot < 4; rot++ {
			if finalCQRFinders(g) {
				if out, e := finalCQRReadMatrix(g); e == nil {
					return out, nil
				}
			}
			g = finalCQRRotate(g)
		}
	}
	return nil, fmt.Errorf("QR code could not be decoded")
}
func finalCQRFinders(g [][]bool) bool {
	n := len(g)
	bad := 0
	for _, p := range [][2]int{{0, 0}, {n - 7, 0}, {0, n - 7}} {
		for y := 0; y < 7; y++ {
			for x := 0; x < 7; x++ {
				d := finalCQRMax(finalCQRAbs(x-3), finalCQRAbs(y-3))
				if g[p[1]+y][p[0]+x] != (d != 2) {
					bad++
				}
			}
		}
	}
	return bad <= 6
}
func finalCRegisterQRParse(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "Parse_QR_Code", Name: "Parse QR Code", Category: "Image", Description: "Decode axis-aligned QR images (PNG, JPEG, GIF and uncompressed 24/32-bit BMP), including 90-degree rotations and correctable damage. Finder scans assume axis alignment and approximately uniform module sizes; no perspective correction.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "buffer", Ingredients: []engine.Ingredient{{Name: "Normalise image", Type: "boolean", Value: false}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			b, e := io.ReadAll(r)
			if e != nil {
				return e
			}
			data, e := finalCQRDecode(b)
			if e != nil {
				return e
			}
			_, e = w.Write(data)
			return e
		}), nil
	}})
}

// finalCQRDetect scans horizontal 1:1:3:1:1 runs and cross-checks the
// vertical finder pattern, then samples axis-aligned triples.
type finalCQRFinder struct {
	x, y, scale float64
	hits        int
}

func finalCQRDetect(gray []byte, w, h, threshold int) ([]byte, bool) {
	black := func(x, y int) bool { return x >= 0 && y >= 0 && x < w && y < h && int(gray[y*w+x]) <= threshold }
	var candidates []finalCQRFinder
	add := func(x, y, s float64) {
		for i := range candidates {
			c := &candidates[i]
			if finalCQRFloatAbs(c.x-x) < s && finalCQRFloatAbs(c.y-y) < s && finalCQRFloatAbs(c.scale-s) < s*.5 {
				c.x = (c.x*float64(c.hits) + x) / float64(c.hits+1)
				c.y = (c.y*float64(c.hits) + y) / float64(c.hits+1)
				c.scale = (c.scale*float64(c.hits) + s) / float64(c.hits+1)
				c.hits++
				return
			}
		}
		if len(candidates) < 256 {
			candidates = append(candidates, finalCQRFinder{x, y, s, 1})
		}
	}
	for y := 0; y < h; y++ {
		runs := []int{}
		colors := []bool{}
		starts := []int{}
		for x := 0; x < w; {
			v := black(x, y)
			end := x + 1
			for end < w && black(end, y) == v {
				end++
			}
			runs = append(runs, end-x)
			colors = append(colors, v)
			starts = append(starts, x)
			x = end
		}
		for k := 0; k+4 < len(runs); k++ {
			if !colors[k] || !colors[k+2] || !colors[k+4] {
				continue
			}
			total := 0
			for j := 0; j < 5; j++ {
				total += runs[k+j]
			}
			s := float64(total) / 7
			if s < .7 {
				continue
			}
			good := true
			for j := 0; j < 5; j++ {
				target := s
				if j == 2 {
					target = 3 * s
				}
				if finalCQRFloatAbs(float64(runs[k+j])-target) > s*.8 {
					good = false
				}
			}
			if !good {
				continue
			}
			cx := float64(starts[k]) + float64(runs[k]+runs[k+1]) + float64(runs[k+2])/2
			xi := int(cx)
			if !black(xi, y) {
				continue
			}
			up := y
			for up >= 0 && black(xi, up) {
				up--
			}
			down := y + 1
			for down < h && black(xi, down) {
				down++
			}
			mid := down - up - 1
			u := up
			for u >= 0 && !black(xi, u) {
				u--
			}
			v := down
			for v < h && !black(xi, v) {
				v++
			}
			white1, white2 := up-u, v-down
			u2 := u
			for u2 >= 0 && black(xi, u2) {
				u2--
			}
			v2 := v
			for v2 < h && black(xi, v2) {
				v2++
			}
			r := [5]int{u - u2, white1, mid, white2, v2 - v}
			good = true
			for j := 0; j < 5; j++ {
				target := s
				if j == 2 {
					target = 3 * s
				}
				if finalCQRFloatAbs(float64(r[j])-target) > s*.9 {
					good = false
				}
			}
			if good {
				add(cx, float64(up+1+down)/2, s)
			}
		}
	}
	for _, a := range candidates {
		for _, b := range candidates {
			dx := b.x - a.x
			if dx <= 0 || finalCQRFloatAbs(b.y-a.y) > a.scale*1.5 {
				continue
			}
			for _, c := range candidates {
				dy := c.y - a.y
				if dy <= 0 || finalCQRFloatAbs(c.x-a.x) > a.scale*1.5 || finalCQRFloatAbs(dx-dy) > a.scale*2 {
					continue
				}
				scale := (a.scale + b.scale + c.scale) / 3
				n := int((dx+dy)/(2*scale) + 7.5)
				if n < 21 || n > 177 || (n-17)%4 != 0 {
					continue
				}
				sx := dx / float64(n-7)
				sy := dy / float64(n-7)
				originX := a.x - 3.5*sx
				originY := a.y - 3.5*sy
				g := make([][]bool, n)
				valid := true
				for y := 0; y < n; y++ {
					g[y] = make([]bool, n)
					for x := 0; x < n; x++ {
						px, py := int(originX+(float64(x)+.5)*sx), int(originY+(float64(y)+.5)*sy)
						if px < 0 || py < 0 || px >= w || py >= h {
							valid = false
							break
						}
						g[y][x] = black(px, py)
					}
				}
				if !valid {
					continue
				}
				for rot := 0; rot < 4; rot++ {
					if finalCQRFinders(g) {
						if out, e := finalCQRReadMatrix(g); e == nil {
							return out, true
						}
					}
					g = finalCQRRotate(g)
				}
			}
		}
	}
	return nil, false
}
func finalCQRFloatAbs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
