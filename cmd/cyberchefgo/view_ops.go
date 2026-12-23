package main

import (
	"fmt"
	"image/color"
	"slices"
	"strings"
	"time"

	"cyberchefgo/internal/engine"

	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type opRow struct {
	click, star, add widget.Clickable
	drag             gesture.Drag
}

// opItem is one line of the operations list: a category header or an operation.
type opItem struct {
	category string
	count    int
	op       *engine.Operation
	row      *opRow
}

type opsPane struct {
	ops         []*engine.Operation
	supported   int
	categories  []string
	search      widget.Editor
	clearSearch widget.Clickable
	list        widget.List
	items       []opItem
	rows        map[string]*opRow // keyed by section and id: an operation can be listed twice
	heads       map[string]*widget.Clickable
	open        map[string]bool
	selectedOp  *engine.Operation
	hover       *engine.Operation
	hoverRow    *opRow
	hoverSince  time.Time
	opsWidth    int
}

func (u *ui) initOps() {
	u.ops = u.reg.List()
	for _, o := range u.ops {
		if o.Supported {
			u.supported++
		}
		if !slices.Contains(u.categories, o.Category) {
			u.categories = append(u.categories, o.Category)
		}
	}
	u.search.SingleLine, u.search.Submit = true, true
	u.list.Axis = layout.Vertical
	u.rows, u.heads = map[string]*opRow{}, map[string]*widget.Clickable{}
	u.open = map[string]bool{"Favourites": true}
	u.rebuildOps()
}

func (u *ui) rebuildOps() {
	u.hover, u.hoverRow = nil, nil
	u.items = u.items[:0]
	section := func(name string, ops []*engine.Operation, open bool) {
		u.items = append(u.items, opItem{category: name, count: len(ops)})
		if !open {
			return
		}
		for _, o := range ops {
			key := name + "\x00" + o.ID
			if u.rows[key] == nil {
				u.rows[key] = new(opRow)
			}
			u.items = append(u.items, opItem{op: o, row: u.rows[key]})
		}
	}
	if query := strings.TrimSpace(u.search.Text()); query != "" {
		section("Search results", matching(u.ops, query), true)
		return
	}
	var favourites []*engine.Operation
	for _, o := range u.ops {
		if slices.Contains(u.settings.Favourites, o.ID) {
			favourites = append(favourites, o)
		}
	}
	section("Favourites", favourites, u.open["Favourites"])
	for _, name := range u.categories {
		var ops []*engine.Operation
		for _, o := range u.ops {
			if o.Category == name {
				ops = append(ops, o)
			}
		}
		section(name, ops, u.open[name])
	}
}

func (u *ui) toggleFavourite(id string) {
	if i := slices.Index(u.settings.Favourites, id); i >= 0 {
		u.settings.Favourites = slices.Delete(u.settings.Favourites, i, i+1)
	} else {
		u.settings.Favourites = append(u.settings.Favourites, id)
	}
	u.persist()
}

func (u *ui) updateOps(gtx C) (dirty bool) {
	rebuild := false
	for {
		e, ok := u.search.Update(gtx)
		if !ok {
			break
		}
		switch e.(type) {
		case widget.ChangeEvent:
			rebuild, u.selectedOp = true, nil
			u.list.Position = layout.Position{}
		case widget.SubmitEvent:
			u.rebuildOps()
			if query := strings.TrimSpace(u.search.Text()); query != "" {
				target := u.selectedOp
				if found := matching(u.ops, query); target == nil && len(found) > 0 {
					target = found[0]
				}
				if target != nil {
					dirty = u.add(target.ID, len(u.cards)) || dirty
				}
			}
		}
	}
	if u.clearSearch.Clicked(gtx) {
		u.search.SetText("")
		rebuild = true
	}
	for _, item := range u.items {
		if item.op == nil {
			if head := u.heads[item.category]; head != nil && head.Clicked(gtx) {
				u.open[item.category] = !u.open[item.category]
				rebuild = true
			}
			continue
		}
		if item.row.star.Clicked(gtx) {
			u.toggleFavourite(item.op.ID)
			rebuild = true
		}
		if item.row.add.Clicked(gtx) {
			dirty = u.add(item.op.ID, len(u.cards)) || dirty
		}
		for {
			click, ok := item.row.click.Update(gtx)
			if !ok {
				break
			}
			u.selectedOp = item.op
			if click.NumClicks == 2 {
				dirty = u.add(item.op.ID, len(u.cards)) || dirty
			}
		}
		if end, ok := u.dragged(gtx, &item.row.drag, &u.opDrag, item.op.Name, nil); ok && u.overRecipe(end) {
			dirty = u.add(item.op.ID, u.dropIndex(end.Y)) || dirty
		}
	}
	if rebuild {
		u.rebuildOps()
	}
	return dirty
}

func (u *ui) opsLayout(gtx C) D {
	count := u.label(fmt.Sprintf("%d/%d", u.supported, len(u.ops)), u.colors.muted, 11).Layout
	return column(gtx,
		layout.Rigid(u.header("Operations", count)),
		layout.Rigid(func(gtx C) D {
			return row(gtx,
				layout.Flexed(1, u.field(&u.search, "Search...")),
				layout.Rigid(u.flat(&u.clearSearch, "✕", u.colors.muted)),
			)
		}),
		layout.Flexed(1, func(gtx C) D {
			return material.List(u.th, &u.list).Layout(gtx, len(u.items), func(gtx C, i int) D {
				if item := u.items[i]; item.op != nil {
					return u.opLayout(gtx, item)
				}
				return u.categoryLayout(gtx, u.items[i])
			})
		}),
	)
}

func (u *ui) categoryLayout(gtx C, item opItem) D {
	head := u.heads[item.category]
	if head == nil {
		head = new(widget.Clickable)
		u.heads[item.category] = head
	}
	return head.Layout(gtx, func(gtx C) D {
		mark := "▸"
		if u.open[item.category] || item.category == "Search results" {
			mark = "▾"
		}
		gtx = full(gtx)
		return pad(9, func(gtx C) D {
			return row(gtx,
				layout.Flexed(1, u.bold(mark+" "+item.category, u.colors.accent, 13)),
				layout.Rigid(u.label(fmt.Sprint(item.count), u.colors.muted, 11).Layout),
			)
		})(gtx)
	})
}

func (u *ui) opLayout(gtx C, item opItem) D {
	o, r := item.op, item.row
	hovered := r.click.Hovered() || r.star.Hovered() || r.add.Hovered()
	// The description would cover the button hint.
	if (r.star.Hovered() || r.add.Hovered()) && u.hoverRow == r {
		u.hover, u.hoverRow = nil, nil
	}
	if r.click.Hovered() && u.hoverRow != r {
		u.hover, u.hoverRow, u.hoverSince = o, r, gtx.Now
	} else if !hovered && u.hoverRow == r {
		u.hover, u.hoverRow = nil, nil
	}
	bg := color.NRGBA{}
	switch {
	case u.selectedOp == o:
		bg = u.colors.opBg
	case hovered:
		bg = u.colors.line
	}
	fg, name := u.colors.text, o.Name
	switch {
	case !o.Supported:
		fg, name = u.colors.muted, name+"  (unsupported / 未実装)"
	case o.FlowControl:
		name += "  (flow)"
	}
	// The star and + stay clickable but only show on hover, so the names are easy to scan.
	star, starColor, addColor := "☆", color.NRGBA{}, color.NRGBA{}
	if hovered {
		starColor, addColor = u.colors.muted, u.colors.accent
	}
	if slices.Contains(u.settings.Favourites, o.ID) {
		star, starColor = "★", u.colors.accent
	}
	return layout.Inset{Left: 6, Right: 10, Bottom: 1}.Layout(gtx, func(gtx C) D {
		return rounded(full(gtx), bg, 6, func(gtx C) D {
			return row(gtx,
				layout.Flexed(1, func(gtx C) D {
					return r.click.Layout(gtx, func(gtx C) D {
						l := u.label(name, fg, 13)
						l.MaxLines = 1
						d := layout.Inset{Top: 6, Bottom: 6, Left: 14, Right: 4}.Layout(full(gtx), l.Layout)
						defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
						pointer.CursorPointer.Add(gtx.Ops)
						r.drag.Add(gtx.Ops)
						return d
					})
				}),
				layout.Rigid(u.tipped(&r.add, "Add to recipe", u.flat(&r.add, "+", addColor))),
				layout.Rigid(u.tipped(&r.star, "Favourite", u.flat(&r.star, star, starColor))),
			)
		})
	})
}
