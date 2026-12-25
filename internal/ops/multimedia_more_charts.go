package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"html"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

func registerMultimediaMoreCharts(reg *engine.Registry) {
	opt := func(n, v string, opts ...string) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "option", Value: v, Options: opts}
	}
	str := func(n, v string) engine.Ingredient { return engine.Ingredient{Name: n, Type: "string", Value: v} }
	num := func(n string, v float64) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "number", Value: v}
	}
	boo := func(n string, v bool) engine.Ingredient { return engine.Ingredient{Name: n, Type: "boolean", Value: v} }
	base := func() []engine.Ingredient {
		return []engine.Ingredient{opt("Record delimiter", "Line feed", "Line feed", "CRLF"), opt("Field delimiter", "Space", "Space", "Comma", "Semi-colon", "Colon", "Tab")}
	}
	density := func(first, second string) []engine.Ingredient {
		return append(base(), num(first, 25), num(second, 25), boo("Use column headers as labels", true), str("X label", ""), str("Y label", ""), boo("Draw bin edges", false), str("Min colour value", "white"), str("Max colour value", "black"))
	}
	heat := density("Number of vertical bins", "Number of horizontal bins")
	hex := density("Pack radius", "Draw radius")
	hex[3].Value = float64(15)
	hex[7].Name = "Draw hexagon edges"
	hex = append(hex, boo("Draw empty hexagons within data boundaries", false))
	series := append(base(), str("X label", ""), num("Point radius", 1), str("Series colours", "mediumseagreen, dodgerblue, tomato"))
	for _, e := range []struct {
		name string
		args []engine.Ingredient
	}{{"Heatmap chart", heat}, {"Hex Density chart", hex}, {"Series chart", series}} {
		name := e.name
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Multimedia", Description: "Render data as an SVG chart; density charts use a white-to-black scale and do not draw empty hexagons.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: e.args, Runner: func(ctx context.Context, a []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				data, err := io.ReadAll(io.LimitReader(r, engine.Unlimited))
				if err != nil {
					return err
				}
				if len(data) > engine.Unlimited {
					return fmt.Errorf("chart input too large")
				}
				return multimediaChart(ctx, w, name, a, string(data))
			}), nil
		}})
	}
}

type multimediaPoint struct{ x, y float64 }

func multimediaChart(ctx context.Context, w io.Writer, name string, a []any, input string) error {
	record := "\n"
	if engine.ArgString(a, 0, "Line feed") == "CRLF" {
		record = "\r\n"
	}
	fields := map[string]string{"Space": " ", "Comma": ",", "Semi-colon": ";", "Colon": ":", "Tab": "\t"}
	sep, ok := fields[engine.ArgString(a, 1, "Space")]
	if !ok {
		return fmt.Errorf("invalid field delimiter")
	}
	rows := strings.Split(strings.TrimSuffix(input, record), record)
	if len(rows) > 100000 {
		return fmt.Errorf("too many records")
	}
	if name == "Series chart" {
		return multimediaSeries(ctx, w, a, rows, sep)
	}
	xlabel, ylabel := engine.ArgString(a, 5, ""), engine.ArgString(a, 6, "")
	if engine.ArgBool(a, 4, true) {
		if len(rows) < 2 {
			return fmt.Errorf("chart has no data")
		}
		h := strings.Split(rows[0], sep)
		if len(h) != 2 {
			return fmt.Errorf("expected two columns")
		}
		if xlabel == "" {
			xlabel = h[0]
		}
		if ylabel == "" {
			ylabel = h[1]
		}
		rows = rows[1:]
	}
	if len(rows) == 0 {
		return fmt.Errorf("chart has no data")
	}
	points := make([]multimediaPoint, 0, len(rows))
	xmin, xmax, ymin, ymax := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		f := strings.Split(row, sep)
		if len(f) != 2 {
			return fmt.Errorf("expected two fields")
		}
		x, e := strconv.ParseFloat(strings.TrimSpace(f[0]), 64)
		if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
			return fmt.Errorf("invalid x value")
		}
		y, e := strconv.ParseFloat(strings.TrimSpace(f[1]), 64)
		if e != nil || math.IsNaN(y) || math.IsInf(y, 0) {
			return fmt.Errorf("invalid y value")
		}
		points = append(points, multimediaPoint{x, y})
		xmin = math.Min(xmin, x)
		xmax = math.Max(xmax, x)
		ymin = math.Min(ymin, y)
		ymax = math.Max(ymax, y)
	}
	if xmin == xmax {
		xmin--
		xmax++
	}
	if ymin == ymax {
		ymin--
		ymax++
	}
	p1, p2 := engine.ArgInt(a, 2, 25), engine.ArgInt(a, 3, 25)
	if p1 < 1 || p1 > 200 || p2 < 1 || p2 > 200 {
		return fmt.Errorf("invalid bin size")
	}
	if name == "Hex Density chart" && engine.ArgBool(a, 10, false) {
		return fmt.Errorf("empty hexagons are unavailable")
	}
	if engine.ArgString(a, 8, "white") != "white" || engine.ArgString(a, 9, "black") != "black" {
		return fmt.Errorf("only white-to-black colour scale is supported")
	}
	fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="480"><rect width="640" height="480" fill="white"/>`)
	type key struct{ x, y int }
	bins := map[key]int{}
	maximum := 0
	for _, p := range points {
		var k key
		if name == "Heatmap chart" {
			k = key{min(p2-1, int((p.x-xmin)/(xmax-xmin)*float64(p2))), min(p1-1, int((p.y-ymin)/(ymax-ymin)*float64(p1)))}
		} else {
			px := (p.x - xmin) / (xmax - xmin) * 560
			py := (p.y - ymin) / (ymax - ymin) * 400
			row := int(math.Round(py / (float64(p1) * 1.5)))
			col := int(math.Round(px/(math.Sqrt(3)*float64(p1)) - float64(row%2)/2))
			k = key{col, row}
		}
		bins[k]++
		maximum = max(maximum, bins[k])
	}
	edges := engine.ArgBool(a, 7, false)
	stroke := "none"
	if edges {
		stroke = "black"
	}
	keys := make([]key, 0, len(bins))
	for k := range bins {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].y == keys[j].y {
			return keys[i].x < keys[j].x
		}
		return keys[i].y < keys[j].y
	})
	for _, k := range keys {
		shade := 255 - (255 * bins[k] / maximum)
		if name == "Heatmap chart" {
			bw, bh := 560/float64(p2), 400/float64(p1)
			fmt.Fprintf(w, `<rect x="%.3f" y="%.3f" width="%.3f" height="%.3f" fill="rgb(%d,%d,%d)" stroke="%s"/>`, 60+float64(k.x)*bw, 420-float64(k.y+1)*bh, bw, bh, shade, shade, shade, stroke)
		} else {
			cx := 60 + (float64(k.x)+float64(k.y%2)/2)*math.Sqrt(3)*float64(p1)
			cy := 420 - float64(k.y)*float64(p1)*1.5
			fmt.Fprint(w, `<polygon points="`)
			for i := 0; i < 6; i++ {
				ang := math.Pi / 180 * float64(60*i-30)
				fmt.Fprintf(w, "%.3f,%.3f ", cx+float64(p2)*math.Cos(ang), cy+float64(p2)*math.Sin(ang))
			}
			fmt.Fprintf(w, `" fill="rgb(%d,%d,%d)" stroke="%s"/>`, shade, shade, shade, stroke)
		}
	}
	_, err := fmt.Fprintf(w, `<path d="M60 20V420H620" stroke="black" fill="none"/><text x="340" y="460" text-anchor="middle">%s</text><text x="15" y="220" transform="rotate(-90 15 220)" text-anchor="middle">%s</text></svg>`, html.EscapeString(xlabel), html.EscapeString(ylabel))
	return err
}
func multimediaSeries(ctx context.Context, w io.Writer, a []any, rows []string, sep string) error {
	type item struct {
		x string
		y float64
	}
	groups := map[string][]item{}
	names := []string{}
	xs := []string{}
	seen := map[string]bool{}
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return err
		}
		f := strings.Split(row, sep)
		if len(f) != 3 {
			return fmt.Errorf("expected series, x, value")
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(f[2]), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return fmt.Errorf("invalid series value")
		}
		if _, ok := groups[f[0]]; !ok {
			names = append(names, f[0])
		}
		groups[f[0]] = append(groups[f[0]], item{f[1], v})
		if !seen[f[1]] {
			xs = append(xs, f[1])
			seen[f[1]] = true
		}
	}
	if len(names) == 0 || len(names) > 100 {
		return fmt.Errorf("invalid series count")
	}
	radius := multimediaFloat(a, 3, 1)
	if math.IsNaN(radius) || radius < 0 || radius > 100 {
		return fmt.Errorf("invalid point radius")
	}
	colours := strings.Split(engine.ArgString(a, 4, "mediumseagreen, dodgerblue, tomato"), ",")
	fmt.Fprintf(w, `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="%d"><rect width="100%%" height="100%%" fill="white"/>`, 60+len(names)*120)
	for i, name := range names {
		values := groups[name]
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, p := range values {
			lo = math.Min(lo, p.y)
			hi = math.Max(hi, p.y)
		}
		if lo == hi {
			lo--
			hi++
		}
		positions := map[string]int{}
		for j, x := range xs {
			positions[x] = j
		}
		sort.SliceStable(values, func(i, j int) bool { return positions[values[i].x] < positions[values[j].x] })
		colour := html.EscapeString(strings.TrimSpace(colours[i%len(colours)]))
		fmt.Fprintf(w, `<text x="5" y="%d">%s</text><polyline fill="none" stroke="%s" points="`, 80+i*120, html.EscapeString(name), colour)
		for _, v := range values {
			x := 60 + float64(positions[v.x])*550/float64(max(1, len(xs)-1))
			y := float64(140+i*120) - (v.y-lo)/(hi-lo)*100
			fmt.Fprintf(w, "%.3f,%.3f ", x, y)
		}
		fmt.Fprint(w, `"/>`)
		for _, v := range values {
			x := 60 + float64(positions[v.x])*550/float64(max(1, len(xs)-1))
			y := float64(140+i*120) - (v.y-lo)/(hi-lo)*100
			fmt.Fprintf(w, `<circle cx="%.3f" cy="%.3f" r="%.3f" fill="%s"/>`, x, y, radius, colour)
		}
	}
	_, err := fmt.Fprintf(w, `<text x="320" y="20" text-anchor="middle">%s</text></svg>`, html.EscapeString(engine.ArgString(a, 2, "")))
	return err
}
