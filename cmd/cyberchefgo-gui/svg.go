// Draws the small SVG subset the chart operations emit, so charts need no browser.
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
	"golang.org/x/image/colornames"
	"golang.org/x/net/html"
)

const maxShapes = 20000

type shape struct {
	kind         string // path, ellipse or text
	points       []f32.Point
	closed       bool
	box          [4]float32 // ellipse: min and max corner
	fill, stroke color.NRGBA
	text, anchor string
	rotate       float32 // degrees, around pivot
	pivot        f32.Point
}

type chart struct {
	w, h   float32
	shapes []shape
}

// svgColor understands names, #rrggbb and rgb(); anything else (including none) is transparent.
func svgColor(s string) color.NRGBA {
	s = strings.ToLower(strings.TrimSpace(s))
	if c, ok := colornames.Map[s]; ok {
		return color.NRGBA(c)
	}
	var r, g, b uint8
	if _, err := fmt.Sscanf(s, "#%02x%02x%02x", &r, &g, &b); err == nil {
		return color.NRGBA{r, g, b, 255}
	}
	if _, err := fmt.Sscanf(s, "rgb(%d,%d,%d)", &r, &g, &b); err == nil {
		return color.NRGBA{r, g, b, 255}
	}
	return color.NRGBA{}
}

func number(s string, percentOf float32) float32 {
	s, percent := strings.CutSuffix(strings.TrimSpace(s), "%")
	v, err := strconv.ParseFloat(s, 32)
	if err != nil || math.IsNaN(v) || math.Abs(v) > 1e6 {
		return 0
	}
	if percent {
		return float32(v) / 100 * percentOf
	}
	return float32(v)
}

// svgPoints reads "x,y x,y" and the absolute M, L, H and V path commands.
func svgPoints(s string) (points []f32.Point) {
	for _, c := range "MLHVZ" {
		s = strings.ReplaceAll(s, string(c), " "+string(c)+" ")
	}
	fields := strings.Fields(strings.ReplaceAll(s, ",", " "))
	var at f32.Point
	command := "L"
	for i := 0; i < len(fields) && len(points) < maxShapes; i++ {
		switch fields[i] {
		case "M", "L", "H", "V":
			command = fields[i]
			continue
		case "Z":
			continue
		}
		switch command {
		case "H":
			at.X = number(fields[i], 0)
		case "V":
			at.Y = number(fields[i], 0)
		default:
			if i+1 >= len(fields) {
				return points
			}
			at = f32.Pt(number(fields[i], 0), number(fields[i+1], 0))
			i++
		}
		points = append(points, at)
	}
	return points
}

func parseSVG(root *html.Node) *chart {
	attr := func(n *html.Node, key string) string {
		for _, a := range n.Attr {
			if strings.EqualFold(a.Key, key) {
				return a.Val
			}
		}
		return ""
	}
	c := &chart{w: number(attr(root, "width"), 0), h: number(attr(root, "height"), 0)}
	if c.w <= 0 || c.h <= 0 {
		c.w, c.h = 640, 480
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for child := n.FirstChild; child != nil && len(c.shapes) < maxShapes; child = child.NextSibling {
			x, y := number(attr(child, "x"), c.w), number(attr(child, "y"), c.h)
			s := shape{kind: "path", fill: svgColor(attr(child, "fill")), stroke: svgColor(attr(child, "stroke"))}
			if attr(child, "fill") == "" {
				s.fill = color.NRGBA{A: 255} // SVG fills black by default
			}
			switch child.Data {
			case "rect":
				w, h := number(attr(child, "width"), c.w), number(attr(child, "height"), c.h)
				s.points, s.closed = []f32.Point{{X: x, Y: y}, {X: x + w, Y: y}, {X: x + w, Y: y + h}, {X: x, Y: y + h}}, true
			case "polygon":
				s.points, s.closed = svgPoints(attr(child, "points")), true
			case "polyline":
				s.points = svgPoints(attr(child, "points"))
			case "path":
				s.points = svgPoints(attr(child, "d"))
			case "circle":
				cx, cy, r := number(attr(child, "cx"), c.w), number(attr(child, "cy"), c.h), number(attr(child, "r"), c.w)
				s.kind, s.box = "ellipse", [4]float32{cx - r, cy - r, cx + r, cy + r}
			case "text":
				s.kind, s.text, s.anchor = "text", textOf(child), attr(child, "text-anchor")
				s.points = []f32.Point{{X: x, Y: y}}
				_, _ = fmt.Sscanf(attr(child, "transform"), "rotate(%f %f %f)", &s.rotate, &s.pivot.X, &s.pivot.Y)
			default:
				walk(child)
				continue
			}
			c.shapes = append(c.shapes, s)
		}
	}
	walk(root)
	return c
}

// layout draws the chart on white, scaled down to the available space.
func (c *chart) layout(gtx C, th *material.Theme) D {
	scale := min(float32(gtx.Constraints.Max.X)/c.w, float32(gtx.Constraints.Max.Y)/c.h, gtx.Metric.PxPerDp)
	size := image.Pt(int(c.w*scale), int(c.h*scale))
	defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
	paint.FillShape(gtx.Ops, rgb(0xffffff), clip.Rect{Max: size}.Op())
	for _, s := range c.shapes {
		switch s.kind {
		case "path":
			if len(s.points) < 2 {
				continue
			}
			outline := func() clip.PathSpec {
				var p clip.Path
				p.Begin(gtx.Ops)
				p.MoveTo(s.points[0].Mul(scale))
				for _, pt := range s.points[1:] {
					p.LineTo(pt.Mul(scale))
				}
				if s.closed {
					p.Close()
				}
				return p.End()
			}
			if s.fill.A > 0 && s.closed {
				paint.FillShape(gtx.Ops, s.fill, clip.Outline{Path: outline()}.Op())
			}
			if s.stroke.A > 0 {
				paint.FillShape(gtx.Ops, s.stroke, clip.Stroke{Path: outline(), Width: max(1, scale)}.Op())
			}
		case "ellipse":
			r := image.Rect(int(s.box[0]*scale), int(s.box[1]*scale), int(math.Ceil(float64(s.box[2]*scale))), int(math.Ceil(float64(s.box[3]*scale))))
			paint.FillShape(gtx.Ops, s.fill, clip.Ellipse(r).Op(gtx.Ops))
		case "text":
			l := material.Label(th, unit.Sp(13*scale/gtx.Metric.PxPerSp), s.text)
			l.Color, l.MaxLines = s.fill, 1
			g := gtx
			g.Constraints.Min, g.Constraints.Max = image.Point{}, image.Pt(1<<16, 1<<16)
			macro := op.Record(gtx.Ops)
			dims := l.Layout(g)
			call := macro.Stop()
			at := s.points[0].Mul(scale)
			switch s.anchor {
			case "middle":
				at.X -= float32(dims.Size.X) / 2
			case "end":
				at.X -= float32(dims.Size.X)
			}
			at.Y -= float32(dims.Size.Y - dims.Baseline)
			turn := op.Affine(f32.AffineId().Rotate(s.pivot.Mul(scale), s.rotate*math.Pi/180)).Push(gtx.Ops)
			move := op.Offset(at.Round()).Push(gtx.Ops)
			call.Add(gtx.Ops)
			move.Pop()
			turn.Pop()
		}
	}
	return D{Size: size}
}
