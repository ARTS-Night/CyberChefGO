package main

import (
	"image"
	"image/color"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const mono = "Cascadia Mono, Consolas, Go Mono"

func fill(gtx C, c color.NRGBA, size image.Point) {
	paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
}

// boxed draws w over a background sized to it.
func boxed(gtx C, bg color.NRGBA, w layout.Widget) D {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	fill(gtx, bg, dims.Size)
	call.Add(gtx.Ops)
	return dims
}

// rounded is boxed with rounded corners.
func rounded(gtx C, bg color.NRGBA, radius unit.Dp, w layout.Widget) D {
	macro := op.Record(gtx.Ops)
	dims := w(gtx)
	call := macro.Stop()
	paint.FillShape(gtx.Ops, bg, clip.UniformRRect(image.Rectangle{Max: dims.Size}, gtx.Dp(radius)).Op(gtx.Ops))
	call.Add(gtx.Ops)
	return dims
}

func full(gtx C) C {
	gtx.Constraints.Min.X = gtx.Constraints.Max.X
	return gtx
}

func pad(v unit.Dp, w layout.Widget) layout.Widget {
	return func(gtx C) D { return layout.UniformInset(v).Layout(gtx, w) }
}

func (u *ui) label(text string, c color.NRGBA, size unit.Sp) material.LabelStyle {
	l := material.Label(u.th, size, text)
	l.Color = c
	return l
}

func (u *ui) bold(text string, c color.NRGBA, size unit.Sp) layout.Widget {
	l := u.label(text, c, size)
	l.Font.Weight = bold
	return l.Layout
}

// flat is a borderless text button.
func (u *ui) flat(c *widget.Clickable, text string, fg color.NRGBA) layout.Widget {
	return func(gtx C) D {
		return c.Layout(gtx, func(gtx C) D {
			bg := color.NRGBA{}
			if c.Hovered() {
				bg = u.colors.line
			}
			return boxed(gtx, bg, func(gtx C) D {
				return layout.Inset{Top: 3, Bottom: 3, Left: 6, Right: 6}.Layout(gtx, u.label(text, fg, 13).Layout)
			})
		})
	}
}

// button is a filled button.
func (u *ui) button(c *widget.Clickable, text string, bg color.NRGBA) layout.Widget {
	b := material.Button(u.th, c, text)
	b.Background, b.Color, b.TextSize = bg, rgb(0xffffff), 13
	b.Inset = layout.Inset{Top: 5, Bottom: 5, Left: 10, Right: 10}
	return b.Layout
}

// toggle is one button of a segmented switch.
func (u *ui) toggle(c *widget.Clickable, text string, on bool) layout.Widget {
	if on {
		return u.button(c, text, u.colors.button)
	}
	return u.flat(c, text, u.colors.muted)
}

// row lays widgets out left to right, vertically centred.
func row(gtx C, children ...layout.FlexChild) D {
	return layout.Flex{Alignment: layout.Middle}.Layout(gtx, children...)
}

func column(gtx C, children ...layout.FlexChild) D {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx, children...)
}

// header is a pane title followed by its tool buttons.
func (u *ui) header(title string, tools ...layout.Widget) layout.Widget {
	return func(gtx C) D {
		return boxed(full(gtx), u.colors.header, pad(8, func(gtx C) D {
			children := []layout.FlexChild{layout.Flexed(1, u.bold(title, u.colors.text, 16))}
			for _, w := range tools {
				children = append(children, layout.Rigid(w))
			}
			return row(gtx, children...)
		}))
	}
}

func (u *ui) field(e *widget.Editor, hint string) layout.Widget {
	return func(gtx C) D {
		return widget.Border{Color: u.colors.line, Width: 1}.Layout(gtx, func(gtx C) D {
			return boxed(full(gtx), u.colors.pane, pad(5, material.Editor(u.th, e, hint).Layout))
		})
	}
}

// area is a text view or editor that fills the space it is given.
func (u *ui) area(e *widget.Editor, hint string, noWrap *widget.List) layout.Widget {
	return func(gtx C) D {
		size := gtx.Constraints.Max
		fill(gtx, u.colors.pane, size)
		gtx.Constraints = layout.Exact(size)
		layout.UniformInset(8).Layout(gtx, func(gtx C) D {
			style := material.Editor(u.th, e, hint)
			style.Font.Typeface = mono
			if u.wrap.Value || noWrap == nil {
				return style.Layout(gtx)
			}
			// Without wrapping, the editor gets an unbounded width inside a horizontal scroller.
			view := gtx.Constraints.Max
			return material.List(u.th, noWrap).Layout(gtx, 1, func(gtx C, _ int) D {
				gtx.Constraints = layout.Constraints{Min: view, Max: image.Pt(1<<20, view.Y)}
				return style.Layout(gtx)
			})
		})
		return D{Size: size}
	}
}

// splitter is a draggable divider; it adds the dragged distance (dp) to *value.
type splitter struct {
	drag  gesture.Drag
	start int
}

func (s *splitter) update(gtx C, vertical bool) (delta int, released bool) {
	axis := gesture.Horizontal
	if !vertical {
		axis = gesture.Vertical
	}
	for {
		e, ok := s.drag.Update(gtx.Metric, gtx.Source, axis)
		if !ok {
			return delta, released
		}
		pos := int(e.Position.X)
		if !vertical {
			pos = int(e.Position.Y)
		}
		switch e.Kind {
		case pointer.Press:
			s.start = pos
		case pointer.Drag:
			// The handle moves with the value, so each event is relative to the original grip.
			delta = int(float32(pos-s.start) / gtx.Metric.PxPerDp)
		case pointer.Release:
			released = true
		}
	}
}

func (u *ui) splitter(s *splitter, vertical bool) layout.Widget {
	return func(gtx C) D {
		size := image.Pt(gtx.Dp(7), gtx.Constraints.Max.Y)
		cursor := pointer.CursorColResize
		if !vertical {
			size = image.Pt(gtx.Constraints.Max.X, gtx.Dp(7))
			cursor = pointer.CursorRowResize
		}
		c := u.colors.line
		if s.drag.Dragging() {
			c = u.colors.accent
		}
		fill(gtx, c, size)
		defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
		cursor.Add(gtx.Ops)
		s.drag.Add(gtx.Ops)
		return D{Size: size}
	}
}
