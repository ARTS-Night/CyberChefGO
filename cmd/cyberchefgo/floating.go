// What floats above the panes: the dragged item, the drop marker and the operation tooltip.
package main

import (
	"encoding/json"
	"fmt"
	"image"
	"strings"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
)

const tooltipDelay = 400 * time.Millisecond

// at draws a bordered box of at most width with its corner at p, kept inside the window.
func (u *ui) at(gtx C, p image.Point, width int, w layout.Widget) {
	gtx.Constraints = layout.Constraints{Max: image.Pt(width, u.size.Y-gtx.Dp(16))}
	macro := op.Record(gtx.Ops)
	dims := widget.Border{Color: u.colors.accent, Width: 1, CornerRadius: 8}.Layout(gtx, func(gtx C) D {
		return rounded(gtx, u.colors.header, 8, pad(10, w))
	})
	call := macro.Stop()
	p.X = max(0, min(p.X, u.size.X-dims.Size.X-gtx.Dp(8)))
	p.Y = max(0, min(p.Y, u.size.Y-dims.Size.Y-gtx.Dp(8)))
	defer op.Offset(p).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

// dropHint says what releasing the pointer would do.
func (u *ui) dropHint(h *held) (hint string, index int, ok bool) {
	if !u.overRecipe(h.pos) {
		if h.card != nil {
			return "Drop inside Recipe to move it", 0, false
		}
		return "Drag onto Recipe to add it", 0, false
	}
	index = u.dropIndex(h.pos.Y)
	if h.card == nil {
		return fmt.Sprintf("Release to insert as step %d", index+1), index, true
	}
	to := index
	for i, c := range u.cards {
		if c == h.card {
			if to > i {
				to--
			}
			if to == i {
				return "Release to leave it where it is", index, true
			}
		}
	}
	return fmt.Sprintf("Release to move it to step %d", to+1), index, true
}

// dropMarker draws the line where the held item would land.
func (u *ui) dropMarker(gtx C, index int) {
	top := u.bannerHeight + u.listTop
	y := top - u.cardList.Position.Offset
	for i := u.cardList.Position.First; i < index && i < len(u.cards); i++ {
		y += u.cards[i].height
	}
	y = max(y, top+gtx.Dp(2))
	line := image.Rect(u.recipeLeft+gtx.Dp(6), y-gtx.Dp(2), u.recipeLeft+u.recipeWidth-gtx.Dp(6), y+gtx.Dp(2))
	paint.FillShape(gtx.Ops, u.colors.accent, clip.UniformRRect(line, gtx.Dp(2)).Op(gtx.Ops))
}

func (u *ui) floating(gtx C) {
	if u.dialog != "" {
		return
	}
	if h := u.holding; h != nil {
		hint, index, ok := u.dropHint(h)
		if ok {
			u.dropMarker(gtx, index)
		}
		color := u.colors.muted
		if ok {
			color = u.colors.accent
		}
		u.at(gtx, h.pos.Round().Add(image.Pt(gtx.Dp(14), gtx.Dp(10))), gtx.Dp(260), func(gtx C) D {
			return column(gtx, layout.Rigid(u.bold(h.name, u.colors.text, 14)), layout.Rigid(u.label(hint, color, 12).Layout))
		})
		return
	}
	if t := u.tip; t.owner != nil && t.owner.Hovered() {
		if due := t.since.Add(tooltipDelay); gtx.Now.Before(due) {
			gtx.Execute(op.InvalidateCmd{At: due})
		} else {
			u.at(gtx, u.mouse.Round().Add(image.Pt(gtx.Dp(8), gtx.Dp(18))), gtx.Dp(260), u.label(t.text, u.colors.text, 12).Layout)
		}
		return
	}
	o := u.hover
	if o == nil || u.maximized {
		return
	}
	if due := u.hoverSince.Add(tooltipDelay); gtx.Now.Before(due) {
		gtx.Execute(op.InvalidateCmd{At: due})
		return
	}
	lines := []layout.FlexChild{layout.Rigid(u.bold(o.Name, u.colors.text, 14))}
	add := func(text string, muted bool) {
		c := u.colors.text
		if muted {
			c = u.colors.muted
		}
		lines = append(lines, layout.Rigid(layout.Spacer{Height: 4}.Layout), layout.Rigid(u.label(text, c, 12).Layout))
	}
	if o.Description != "" {
		add(o.Description, false)
	}
	add(fmt.Sprintf("%s → %s", o.InputType, o.OutputType), true)
	for _, ing := range o.Ingredients {
		value := ""
		if data, err := json.Marshal(ing.Value); err == nil && ing.Value != nil {
			value = ": " + string(data)
		}
		if len([]rune(value)) > 40 {
			value = string([]rune(value)[:40]) + "…"
		}
		add("• "+ing.Name+value, true)
		if len(ing.Options) > 0 {
			options := strings.Join(ing.Options, ", ")
			if len([]rune(options)) > 90 {
				options = string([]rune(options)[:90]) + "…"
			}
			add("    "+options, true)
		}
	}
	u.at(gtx, image.Pt(u.opsWidth+gtx.Dp(10), int(u.mouse.Y)-gtx.Dp(20)), gtx.Dp(340), func(gtx C) D { return column(gtx, lines...) })
}
