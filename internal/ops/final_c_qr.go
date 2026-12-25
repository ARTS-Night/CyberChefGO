package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
)

const finalCQRAlpha = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"

type finalCQRBits []bool

func (b *finalCQRBits) add(v, n int) {
	for i := n - 1; i >= 0; i-- {
		*b = append(*b, v>>i&1 != 0)
	}
}
func finalCQRGFMul(a, b byte) byte {
	var r byte
	for b != 0 {
		if b&1 != 0 {
			r ^= a
		}
		hi := a & 128
		a <<= 1
		if hi != 0 {
			a ^= 0x1d
		}
		b >>= 1
	}
	return r
}
func finalCQRPower(n int) byte {
	n = (n%255 + 255) % 255
	v := byte(1)
	for i := 0; i < n; i++ {
		v = finalCQRGFMul(v, 2)
	}
	return v
}
func finalCQRRS(data []byte, n int) []byte {
	g := []byte{1}
	for i := 0; i < n; i++ {
		next := make([]byte, len(g)+1)
		for j, x := range g {
			next[j] ^= x
			next[j+1] ^= finalCQRGFMul(x, finalCQRPower(i))
		}
		g = next
	}
	r := make([]byte, n)
	for _, v := range data {
		v ^= r[0]
		copy(r, r[1:])
		r[n-1] = 0
		for j := range r {
			r[j] ^= finalCQRGFMul(g[j+1], v)
		}
	}
	return r
}
func finalCQRData(input []byte, level int) (int, []byte, error) {
	mode := 1
	for _, c := range input {
		if c < '0' || c > '9' {
			mode = 2
			break
		}
	}
	if mode == 2 {
		for _, c := range input {
			if !strings.ContainsRune(finalCQRAlpha, rune(c)) {
				mode = 4
				break
			}
		}
	}
	for version := 1; version <= 40; version++ {
		grp := 0
		if version >= 10 {
			grp = 1
		}
		if version >= 27 {
			grp = 2
		}
		width := map[int][3]int{1: {10, 12, 14}, 2: {9, 11, 13}, 4: {8, 16, 16}}[mode][grp]
		if len(input) >= 1<<width {
			continue
		}
		bits := finalCQRBits{}
		bits.add(mode, 4)
		bits.add(len(input), width)
		switch mode {
		case 1:
			for i := 0; i < len(input); {
				n := len(input) - i
				if n > 3 {
					n = 3
				}
				v := 0
				for j := 0; j < n; j++ {
					v = v*10 + int(input[i+j]-'0')
				}
				bits.add(v, []int{0, 4, 7, 10}[n])
				i += n
			}
		case 2:
			for i := 0; i < len(input); i += 2 {
				v := strings.IndexByte(finalCQRAlpha, input[i])
				if i+1 < len(input) {
					bits.add(v*45+strings.IndexByte(finalCQRAlpha, input[i+1]), 11)
				} else {
					bits.add(v, 6)
				}
			}
		case 4:
			for _, c := range input {
				bits.add(int(c), 8)
			}
		}
		spec := finalCQRBlocks[version-1][level]
		cap := (spec[1]*spec[2] + spec[3]*spec[4]) * 8
		if len(bits) > cap {
			continue
		}
		for i := 0; i < 4 && len(bits) < cap; i++ {
			bits = append(bits, false)
		}
		for len(bits)%8 != 0 {
			bits = append(bits, false)
		}
		data := make([]byte, len(bits)/8, cap/8)
		for i, v := range bits {
			if v {
				data[i/8] |= 1 << uint(7-i%8)
			}
		}
		for len(data) < cap/8 {
			data = append(data, []byte{0xec, 0x11}[(len(data)-len(bits)/8)%2])
		}
		return version, data, nil
	}
	return 0, nil, fmt.Errorf("input too large for QR code")
}
func finalCQRInterleave(version, level int, data []byte) []byte {
	p := finalCQRBlocks[version-1][level]
	var blocks, ecs [][]byte
	off := 0
	for g := 1; g <= 3; g += 2 {
		for k := 0; k < p[g]; k++ {
			n := p[g+1]
			blocks = append(blocks, data[off:off+n])
			ecs = append(ecs, finalCQRRS(data[off:off+n], p[0]))
			off += n
		}
	}
	out := make([]byte, 0)
	for j := 0; j <= p[2]; j++ {
		for _, b := range blocks {
			if j < len(b) {
				out = append(out, b[j])
			}
		}
	}
	for j := 0; j < p[0]; j++ {
		for _, b := range ecs {
			out = append(out, b[j])
		}
	}
	return out
}

type finalCQRMatrix struct {
	size       int
	val, funcs [][]bool
}

func finalCQRNew(v int) *finalCQRMatrix {
	n := v*4 + 17
	q := &finalCQRMatrix{size: n, val: make([][]bool, n), funcs: make([][]bool, n)}
	for y := range q.val {
		q.val[y] = make([]bool, n)
		q.funcs[y] = make([]bool, n)
	}
	set := func(x, y int, b bool) {
		if x >= 0 && y >= 0 && x < n && y < n {
			q.val[y][x] = b
			q.funcs[y][x] = true
		}
	}
	for i := 0; i < n; i++ {
		set(6, i, i%2 == 0)
		set(i, 6, i%2 == 0)
	}
	for _, p := range [][2]int{{3, 3}, {n - 4, 3}, {3, n - 4}} {
		for dy := -4; dy <= 4; dy++ {
			for dx := -4; dx <= 4; dx++ {
				d := finalCQRMax(finalCQRAbs(dx), finalCQRAbs(dy))
				set(p[0]+dx, p[1]+dy, d != 2 && d != 4)
			}
		}
	}
	a := finalCQRAlign[v-1]
	for yi, y := range a {
		for xi, x := range a {
			if (xi == 0 && yi == 0) || (xi == 0 && yi == len(a)-1) || (xi == len(a)-1 && yi == 0) {
				continue
			}
			for dy := -2; dy <= 2; dy++ {
				for dx := -2; dx <= 2; dx++ {
					set(x+dx, y+dy, finalCQRMax(finalCQRAbs(dx), finalCQRAbs(dy)) != 1)
				}
			}
		}
	}
	q.format(0, 0)
	if v >= 7 {
		bits := v << 12
		rem := bits
		for i := 17; i >= 12; i-- {
			if rem>>i&1 != 0 {
				rem ^= 0x1f25 << uint(i-12)
			}
		}
		bits |= rem
		for i := 0; i < 18; i++ {
			b := bits>>i&1 != 0
			x := n - 11 + i%3
			y := i / 3
			set(x, y, b)
			set(y, x, b)
		}
	}
	return q
}
func finalCQRAbs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func finalCQRMax(a, b int) int {
	if a > b {
		return a
	}
	return b
}
func finalCQRFormat(level, mask int) int {
	v := []int{1, 0, 3, 2}[level]<<3 | mask
	r := v << 10
	for i := 14; i >= 10; i-- {
		if r>>i&1 != 0 {
			r ^= 0x537 << uint(i-10)
		}
	}
	return (v<<10 | r) ^ 0x5412
}
func (q *finalCQRMatrix) format(level, mask int) {
	bits := finalCQRFormat(level, mask)
	set := func(x, y, i int) { q.val[y][x] = bits>>i&1 != 0; q.funcs[y][x] = true }
	n := q.size
	for i := 0; i <= 5; i++ {
		set(8, i, i)
	}
	set(8, 7, 6)
	set(8, 8, 7)
	set(7, 8, 8)
	for i := 9; i < 15; i++ {
		set(14-i, 8, i)
	}
	for i := 0; i < 8; i++ {
		set(n-1-i, 8, i)
	}
	for i := 8; i < 15; i++ {
		set(8, n-15+i, i)
	}
	q.val[n-8][8] = true
	q.funcs[n-8][8] = true
}
func finalCQRMask(m, x, y int) bool {
	switch m {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (y/2+x/3)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}
func (q *finalCQRMatrix) place(data []byte, mask int) {
	bit := 0
	for right := q.size - 1; right >= 1; right -= 2 {
		if right == 6 {
			right = 5
		}
		for v := 0; v < q.size; v++ {
			y := v
			if (right+1)&2 == 0 {
				y = q.size - 1 - v
			}
			for dx := 0; dx < 2; dx++ {
				x := right - dx
				if q.funcs[y][x] {
					continue
				}
				b := false
				if bit < len(data)*8 {
					b = data[bit/8]>>uint(7-bit%8)&1 != 0
				}
				q.val[y][x] = b != finalCQRMask(mask, x, y)
				bit++
			}
		}
	}
}
func (q *finalCQRMatrix) penalty() int {
	n := q.size
	s := 0
	dark := 0
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			if q.val[y][x] {
				dark++
			}
			if x+1 < n && y+1 < n && q.val[y][x] == q.val[y][x+1] && q.val[y][x] == q.val[y+1][x] && q.val[y][x] == q.val[y+1][x+1] {
				s += 3
			}
		}
	}
	for dir := 0; dir < 2; dir++ {
		for a := 0; a < n; a++ {
			run := 0
			last := false
			pattern := 0
			for b := 0; b < n; b++ {
				v := q.val[a][b]
				if dir == 1 {
					v = q.val[b][a]
				}
				if b == 0 || v != last {
					run = 1
					last = v
				} else {
					run++
					if run == 5 {
						s += 3
					} else if run > 5 {
						s++
					}
				}
				pattern = (pattern << 1) & 2047
				if v {
					pattern |= 1
				}
				if b >= 10 && (pattern == 0x05d || pattern == 0x5d0) {
					s += 40
				}
			}
		}
	}
	s += finalCQRAbs(dark*20-n*n*10) / (n * n) * 10
	return s
}
func finalCQRMake(input []byte, level int) (*finalCQRMatrix, error) {
	v, data, e := finalCQRData(input, level)
	if e != nil {
		return nil, e
	}
	words := finalCQRInterleave(v, level, data)
	best := int(^uint(0) >> 1)
	var out *finalCQRMatrix
	for m := 0; m < 8; m++ {
		q := finalCQRNew(v)
		q.format(level, m)
		q.place(words, m)
		if score := q.penalty(); score < best {
			best = score
			out = q
		}
	}
	return out, nil
}
func finalCRegisterQR(reg *engine.Registry) {
	register(reg, engine.Operation{ID: "Generate_QR_Code", Name: "Generate QR Code", Category: "Image", Description: "Generate a QR code as a PNG image using numeric, alphanumeric or byte mode, versions 1–40.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "buffer", Ingredients: []engine.Ingredient{{Name: "Image Format", Type: "option", Value: "PNG", Options: []string{"PNG", "SVG", "EPS", "PDF"}}, {Name: "Module size (px)", Type: "number", Value: float64(5)}, {Name: "Margin (num modules)", Type: "number", Value: float64(4)}, {Name: "Error correction", Type: "option", Value: "Medium", Options: []string{"Low", "Medium", "Quartile", "High"}}}, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		if engine.ArgString(args, 0, "PNG") != "PNG" {
			return nil, fmt.Errorf("only PNG is supported")
		}
		scale, margin := engine.ArgInt(args, 1, 5), engine.ArgInt(args, 2, 4)
		if scale < 1 || margin < 0 || scale > 100 || margin > 100 {
			return nil, fmt.Errorf("invalid module size or margin")
		}
		level := -1
		for i, s := range []string{"Low", "Medium", "Quartile", "High"} {
			if engine.ArgString(args, 3, "Medium") == s {
				level = i
			}
		}
		if level < 0 {
			return nil, fmt.Errorf("invalid error correction")
		}
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			data, e := io.ReadAll(io.LimitReader(r, 10000))
			if e != nil {
				return e
			}
			q, e := finalCQRMake(data, level)
			if e != nil {
				return e
			}
			n := (q.size + 2*margin) * scale
			if !multimediaSize(n, n) {
				return fmt.Errorf("QR image too large")
			}
			im := image.NewGray(image.Rect(0, 0, n, n))
			for y := 0; y < n; y++ {
				for x := 0; x < n; x++ {
					mx, my := x/scale-margin, y/scale-margin
					c := uint8(255)
					if mx >= 0 && my >= 0 && mx < q.size && my < q.size && q.val[my][mx] {
						c = 0
					}
					im.SetGray(x, y, color.Gray{Y: c})
				}
			}
			return png.Encode(w, im)
		}), nil
	}})
}
