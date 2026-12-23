// Keyboard shortcuts, button hints and drag auto-scroll.
package main

import (
	"slices"
	"strings"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/widget"
)

const shortcutHelp = "Ctrl+Enter bake · Ctrl+F search · ↑↓ and Enter pick a result · Ctrl+O open · Ctrl+S save · Esc close"

type hint struct {
	owner *widget.Clickable
	text  string
	since time.Time
}

// tipped shows text next to the pointer while it rests on the button.
func (u *ui) tipped(c *widget.Clickable, text string, w layout.Widget) layout.Widget {
	return func(gtx C) D {
		if c.Hovered() && u.tip.owner != c {
			u.tip = hint{c, text, gtx.Now}
		} else if !c.Hovered() && u.tip.owner == c {
			u.tip = hint{}
		}
		return w(gtx)
	}
}

func pressed(gtx C, filters ...key.Filter) (name key.Name, ok bool) {
	for _, f := range filters {
		for {
			e, more := gtx.Event(f)
			if !more {
				break
			}
			if k, is := e.(key.Event); is && k.State == key.Press {
				name, ok = k.Name, true
			}
		}
	}
	return name, ok
}

// shortcuts handles window-wide keys.
func (u *ui) shortcuts(gtx C) {
	name, ok := pressed(gtx,
		key.Filter{Name: key.NameReturn, Required: key.ModShortcut},
		key.Filter{Name: key.NameEnter, Required: key.ModShortcut},
		key.Filter{Name: "F", Required: key.ModShortcut},
		key.Filter{Name: "O", Required: key.ModShortcut},
		key.Filter{Name: "S", Required: key.ModShortcut})
	if !ok {
		return
	}
	switch name {
	case key.NameReturn, key.NameEnter:
		u.startBake(0)
	case "F":
		u.maximized = false
		gtx.Execute(key.FocusCmd{Tag: &u.search})
		u.search.SetCaret(u.search.Len(), 0)
	case "O":
		if u.dialogs != nil {
			u.openDialog()
		}
	case "S":
		if u.dialogs != nil {
			u.saveOutput()
		}
	}
}

// searchKeys moves the highlighted search result with the arrow keys.
func (u *ui) searchKeys(gtx C) {
	name, ok := pressed(gtx,
		key.Filter{Focus: &u.search, Name: key.NameUpArrow},
		key.Filter{Focus: &u.search, Name: key.NameDownArrow})
	query := strings.TrimSpace(u.search.Text())
	if !ok || query == "" {
		return
	}
	found := matching(u.ops, query)
	if len(found) == 0 {
		return
	}
	i := slices.Index(found, u.selectedOp)
	switch {
	case i < 0:
		i = 0
	case name == key.NameDownArrow:
		i = min(i+1, len(found)-1)
	default:
		i = max(i-1, 0)
	}
	u.selectedOp = found[i]
	// Item 0 is the section header; keep the highlight a few rows from the top.
	u.list.Position = layout.Position{First: max(0, i-3), BeforeEnd: true}
}

// autoScroll scrolls the recipe while something is held near its top or bottom edge.
func (u *ui) autoScroll(gtx C) {
	h := u.holding
	if h == nil || !u.overRecipe(h.pos) {
		return
	}
	top := float32(u.bannerHeight + u.listTop)
	edge, step := float32(gtx.Dp(48)), gtx.Dp(12)
	switch {
	case h.pos.Y < top+edge:
		u.cardList.Position.Offset -= step
	case h.pos.Y > top+float32(u.listHeight)-edge:
		u.cardList.Position.Offset += step
	default:
		return
	}
	u.cardList.Position.BeforeEnd = true
	gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(30 * time.Millisecond)})
}
