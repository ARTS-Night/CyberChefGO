package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"html"
	"io"
	"math"
	"strconv"
	"strings"
)

func registerMultimediaCharts(reg *engine.Registry) {
	opt := func(n, v string, opts ...string) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "option", Value: v, Options: opts}
	}
	str := func(n, v string) engine.Ingredient { return engine.Ingredient{Name: n, Type: "string", Value: v} }
	num := func(n string, v float64) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "number", Value: v}
	}
	boo := func(n string, v bool) engine.Ingredient { return engine.Ingredient{Name: n, Type: "boolean", Value: v} }
	ing := []engine.Ingredient{opt("Record delimiter", "Line feed", "Line feed", "CRLF"), opt("Field delimiter", "Space", "Space", "Comma", "Semi-colon", "Colon", "Tab"), boo("Use column headers as labels", true), str("X label", ""), str("Y label", ""), str("Colour", "black"), num("Point radius", 10), boo("Use colour from third column", false)}
	register(reg, engine.Operation{ID: "Scatter_chart", Name: "Scatter chart", Category: "Multimedia", Description: "Plot numeric pairs as an SVG scatter chart.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
			data, err := io.ReadAll(io.LimitReader(r, engine.Unlimited))
			if err != nil {
				return err
			}
			if len(data) > engine.Unlimited {
				return fmt.Errorf("chart input too large")
			}
			record := "\n"
			if engine.ArgString(args, 0, "Line feed") == "CRLF" {
				record = "\r\n"
			}
			fields := map[string]string{"Space": " ", "Comma": ",", "Semi-colon": ";", "Colon": ":", "Tab": "\t"}
			sep, ok := fields[engine.ArgString(args, 1, "Space")]
			if !ok {
				return fmt.Errorf("unknown field delimiter")
			}
			rows := strings.Split(strings.TrimSuffix(string(data), record), record)
			header := engine.ArgBool(args, 2, true)
			xlabel, ylabel := engine.ArgString(args, 3, ""), engine.ArgString(args, 4, "")
			if header {
				if len(rows) < 2 {
					return fmt.Errorf("chart has no data")
				}
				h := strings.Split(rows[0], sep)
				if len(h) >= 2 {
					if xlabel == "" {
						xlabel = h[0]
					}
					if ylabel == "" {
						ylabel = h[1]
					}
				}
				rows = rows[1:]
			}
			if len(rows) == 0 || len(rows) > 100000 {
				return fmt.Errorf("invalid chart data size")
			}
			type point struct {
				x, y float64
				c    string
			}
			points := make([]point, 0, len(rows))
			xmin, xmax, ymin, ymax := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
			hasColour := engine.ArgBool(args, 7, false)
			for _, row := range rows {
				if err := ctx.Err(); err != nil {
					return err
				}
				f := strings.Split(row, sep)
				n := 2
				if hasColour {
					n = 3
				}
				if len(f) != n {
					return fmt.Errorf("expected %d fields per row", n)
				}
				x, e := strconv.ParseFloat(strings.TrimSpace(f[0]), 64)
				if e != nil || math.IsNaN(x) || math.IsInf(x, 0) {
					return fmt.Errorf("invalid x value")
				}
				y, e := strconv.ParseFloat(strings.TrimSpace(f[1]), 64)
				if e != nil || math.IsNaN(y) || math.IsInf(y, 0) {
					return fmt.Errorf("invalid y value")
				}
				c := engine.ArgString(args, 5, "black")
				if hasColour {
					c = f[2]
				}
				points = append(points, point{x, y, c})
				xmin = math.Min(xmin, x)
				xmax = math.Max(xmax, x)
				ymin = math.Min(ymin, y)
				ymax = math.Max(ymax, y)
			}
			radius := multimediaFloat(args, 6, 10)
			if math.IsNaN(radius) || radius < 0 || radius > 100 {
				return fmt.Errorf("invalid point radius")
			}
			if xmin == xmax {
				xmin--
				xmax++
			}
			if ymin == ymax {
				ymin--
				ymax++
			}
			_, err = fmt.Fprint(w, `<svg xmlns="http://www.w3.org/2000/svg" width="640" height="480" viewBox="0 0 640 480"><rect width="640" height="480" fill="white"/><path d="M60 20V420H620" stroke="black" fill="none"/>`)
			if err != nil {
				return err
			}
			for _, p := range points {
				x := 60 + (p.x-xmin)/(xmax-xmin)*560
				y := 420 - (p.y-ymin)/(ymax-ymin)*400
				if _, err = fmt.Fprintf(w, `<circle cx="%.3f" cy="%.3f" r="%.3f" fill="%s"/>`, x, y, radius, html.EscapeString(p.c)); err != nil {
					return err
				}
			}
			_, err = fmt.Fprintf(w, `<text x="340" y="460" text-anchor="middle">%s</text><text x="15" y="220" transform="rotate(-90 15 220)" text-anchor="middle">%s</text></svg>`, html.EscapeString(xlabel), html.EscapeString(ylabel))
			return err
		}), nil
	}})
}
