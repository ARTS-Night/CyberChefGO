package main

import (
	"bytes"
	"encoding/base64"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"strings"

	"gioui.org/app"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"golang.org/x/net/html"
)

// block is one row of the simplified HTML view: text, a table row, or an image.
type block struct {
	text  string
	cells []string
	head  bool
	img   image.Image
	op    *paint.ImageOp // uploaded once, on first draw
	chart *chart
}

// parseHTML keeps text, tables and data-URI images; scripts and styles are dropped.
func parseHTML(src string) []block {
	doc, err := html.Parse(strings.NewReader(src))
	if err != nil {
		return []block{{text: src}}
	}
	var out []block
	var line strings.Builder
	pixels := maxImagePixels // shared by all images, so many small files cannot exhaust memory
	flush := func() {
		if s := strings.TrimSpace(line.String()); s != "" {
			out = append(out, block{text: s})
		}
		line.Reset()
	}
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.TextNode {
			line.WriteString(n.Data)
			return
		}
		switch n.Data {
		case "script", "style":
			return
		case "tr":
			flush()
			row := block{}
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Data == "td" || c.Data == "th" {
					row.head = row.head || c.Data == "th"
					row.cells = append(row.cells, strings.TrimSpace(textOf(c)))
				}
			}
			out = append(out, row)
			return
		case "img":
			flush()
			out = append(out, imageBlock(n, &pixels))
			return
		case "svg":
			flush()
			out = append(out, block{chart: parseSVG(n)})
			return
		case "embed":
			flush()
			out = append(out, block{text: "(PDF cannot be displayed here — use Save)"})
			return
		case "br", "p", "div", "li", "h1", "h2", "h3", "pre":
			flush()
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
		switch n.Data {
		case "p", "div", "li", "h1", "h2", "h3", "pre":
			flush()
		}
	}
	walk(doc)
	flush()
	return out
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(textOf(c))
	}
	return b.String()
}

func imageBlock(n *html.Node, pixels *int) block {
	for _, a := range n.Attr {
		if _, data, ok := strings.Cut(a.Val, ";base64,"); a.Key == "src" && ok {
			raw, err := base64.StdEncoding.DecodeString(data)
			if err != nil {
				break
			}
			if img := decodeImage(bytes.NewReader(raw), *pixels); img != nil {
				*pixels -= img.Bounds().Dx() * img.Bounds().Dy()
				return block{img: img, op: new(paint.ImageOp)}
			}
		}
	}
	return block{text: "(this image cannot be displayed — use Save)"}
}

// showHTML runs the separate HTML view window until it is closed.
func showHTML(th *material.Theme, colors palette, src string) {
	w := new(app.Window)
	w.Option(app.Title("CyberChefGO - HTML"), app.Size(720, 540))
	blocks := parseHTML(src)
	list := widget.List{List: layout.List{Axis: layout.Vertical}}
	var ops op.Ops
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			paint.Fill(gtx.Ops, colors.pane)
			layout.UniformInset(12).Layout(gtx, func(gtx C) D {
				height := gtx.Constraints.Max.Y
				return material.List(th, &list).Layout(gtx, len(blocks), func(gtx C, i int) D {
					gtx.Constraints.Max.Y = height // charts fit the pane
					return layoutBlock(gtx, th, blocks[i])
				})
			})
			e.Frame(gtx.Ops)
		}
	}
}

func layoutBlock(gtx C, th *material.Theme, b block) D {
	inset := layout.UniformInset(3)
	switch {
	case b.chart != nil:
		return inset.Layout(gtx, func(gtx C) D { return b.chart.layout(gtx, th) })
	case b.img != nil:
		if b.op.Size() == (image.Point{}) {
			*b.op = paint.NewImageOp(b.img)
		}
		return inset.Layout(gtx, widget.Image{Src: *b.op, Fit: widget.ScaleDown}.Layout)
	case b.cells != nil:
		cells := make([]layout.FlexChild, len(b.cells))
		for i, text := range b.cells {
			label := material.Body2(th, text)
			if b.head {
				label.Font.Weight = bold
			}
			cells[i] = layout.Flexed(1, func(gtx C) D { return inset.Layout(gtx, label.Layout) })
		}
		return layout.Flex{}.Layout(gtx, cells...)
	default:
		return inset.Layout(gtx, material.Body2(th, b.text).Layout)
	}
}
