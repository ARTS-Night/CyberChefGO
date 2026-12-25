package main

import (
	"encoding/json"
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"

	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type arg struct {
	ing     engine.Ingredient
	text    widget.Editor
	check   widget.Bool
	choose  widget.Clickable
	options []widget.Clickable
	list    widget.List
	open    bool
	option  string
}

type card struct {
	op      *engine.Operation
	raw     []any // arguments of an operation this build does not know, kept for re-export
	args    []*arg
	enabled widget.Bool
	height  int

	breakpoint           bool
	choose, bp, up, down widget.Clickable
	duplicate, remove    widget.Clickable
	handle               gesture.Drag
}

// drag remembers where a drag started, in the dragged widget's own coordinates.
type drag struct{ start f32.Point }

// held is what the pointer is carrying, shown next to it while dragging.
type held struct {
	name string
	card *card // nil when dragging from the operations list
	pos  f32.Point
}

type recipePane struct {
	cards    []*card
	selected int
	cardList widget.List

	hideArgs                            bool
	hideBtn, saveBtn, loadBtn, clearBtn widget.Clickable
	stepBtn, bakeBtn                    widget.Clickable
	autoBake                            widget.Bool
	recipeError                         string
	baking                              bool    // the BAKE! button stops it
	cleared                             []*card // what Clear removed, for undo
	undoBtn                             widget.Clickable
	listHeight                          int
	cardDrag, opDrag                    drag
	holding                             *held
	bannerHeight, listTop               int
	recipeLeft, recipeWidth             int
}

func (u *ui) initRecipe() {
	u.cardList.Axis = layout.Vertical
	u.autoBake.Value = true
	u.selected = -1
}

// newCard builds the argument widgets from a step, filling in defaults for missing arguments.
func (u *ui) newCard(step engine.Step) *card {
	def, ok := u.reg.Get(step.ID)
	if !ok {
		def = &engine.Operation{ID: step.ID, Name: step.ID}
	}
	c := &card{op: def, breakpoint: step.Breakpoint}
	c.enabled.Value = !step.Disabled
	if !ok {
		c.raw = step.Args
	}
	for i, ing := range def.Ingredients {
		a := &arg{ing: ing, options: make([]widget.Clickable, len(ing.Options))}
		a.list.Axis = layout.Vertical
		a.text.SingleLine = ing.Type != "text" && ing.Type != "binaryString" && ing.Type != "structured"
		value := defaultArg(ing)
		if i < len(step.Args) && step.Args[i] != nil {
			value = step.Args[i]
		}
		a.set(value)
		c.args = append(c.args, a)
	}
	return c
}

func (a *arg) set(value any) {
	str := func(v any) string {
		switch v := v.(type) {
		case string:
			return v
		case nil:
			return ""
		case map[string]any, []any:
			data, _ := json.Marshal(v)
			return string(data)
		}
		return fmt.Sprint(v)
	}
	switch a.ing.Type {
	case "boolean":
		a.check.Value = value == true || value == "true"
	case "option":
		a.option = str(value)
	case "toggleString":
		if m, ok := value.(map[string]any); ok {
			a.option, _ = m["option"].(string)
			a.text.SetText(str(m["string"]))
			return
		}
		if len(a.ing.Options) > 0 {
			a.option = a.ing.Options[0]
		}
		a.text.SetText(str(value))
	default:
		a.text.SetText(str(value))
	}
}

func (a *arg) value() any {
	switch a.ing.Type {
	case "boolean":
		return a.check.Value
	case "number":
		n, err := strconv.ParseFloat(strings.TrimSpace(a.text.Text()), 64)
		if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return a.text.Text()
		}
		return n
	case "option":
		return a.option
	case "toggleString":
		return map[string]any{"option": a.option, "string": a.text.Text()}
	case "structured":
		var v any
		if json.Unmarshal([]byte(a.text.Text()), &v) == nil {
			return v
		}
	}
	return a.text.Text()
}

func (c *card) step() engine.Step {
	s := engine.Step{ID: c.op.ID, Args: c.raw, Disabled: !c.enabled.Value, Breakpoint: c.breakpoint}
	for _, a := range c.args {
		s.Args = append(s.Args, a.value())
	}
	return s
}

func (u *ui) recipe() []engine.Step {
	steps := make([]engine.Step, len(u.cards))
	for i, c := range u.cards {
		steps[i] = c.step()
	}
	return steps
}

// add inserts an operation at index; it reports whether the recipe changed.
func (u *ui) add(id string, index int) bool {
	def, ok := u.reg.Get(id)
	switch {
	case !ok:
		u.recipeError = "Unknown operation: " + id
	case !def.Supported:
		u.recipeError = def.Name + " is unsupported / 未実装 and cannot be added to the recipe."
	case len(u.cards) >= engine.MaxRecipeSteps:
		u.recipeError = "The recipe is full."
	default:
		u.recipeError, u.hideArgs = "", false
		u.selected = min(max(index, 0), len(u.cards))
		u.cards = slices.Insert(u.cards, u.selected, u.newCard(engine.Step{ID: id}))
		return true
	}
	u.setStatus(u.recipeError, true)
	return false
}

// move takes the card at from and puts it at to, an index after its removal.
func (u *ui) move(from, to int) bool {
	to = min(max(to, 0), len(u.cards)-1)
	if from < 0 || from >= len(u.cards) || from == to {
		return false
	}
	c := u.cards[from]
	u.cards = slices.Insert(slices.Delete(u.cards, from, from+1), to, c)
	u.selected = to
	return true
}

func (u *ui) setRecipe(steps []engine.Step) {
	u.cards = nil
	for _, s := range steps {
		u.cards = append(u.cards, u.newCard(s))
	}
	u.selected, u.recipeError = min(0, len(u.cards)-1), ""
}

// dragged tracks a drag of name and returns the window position where it was dropped.
func (u *ui) dragged(gtx C, g *gesture.Drag, d *drag, name string, c *card) (end f32.Point, ok bool) {
	for {
		e, more := g.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !more {
			return end, ok
		}
		moved := e.Position.Sub(d.start)
		far := math.Hypot(float64(moved.X), float64(moved.Y)) > float64(gtx.Dp(8))
		switch e.Kind {
		case pointer.Press:
			d.start = e.Position
		case pointer.Drag:
			if far || u.holding != nil {
				u.holding = &held{name, c, u.press.Add(moved)}
			}
		case pointer.Release:
			u.holding = nil
			if far {
				end, ok = u.press.Add(moved), true
			}
		case pointer.Cancel:
			u.holding = nil
		}
	}
}

func (u *ui) overRecipe(p f32.Point) bool {
	return !u.maximized && p.X >= float32(u.recipeLeft) && p.X < float32(u.recipeLeft+u.recipeWidth) && p.Y > float32(u.bannerHeight)
}

// dropIndex is the insert position for a drop at window height y.
func (u *ui) dropIndex(y float32) int {
	top := float32(u.bannerHeight + u.listTop - u.cardList.Position.Offset)
	for i := u.cardList.Position.First; i < len(u.cards); i++ {
		if y < top+float32(u.cards[i].height)/2 {
			return i
		}
		top += float32(u.cards[i].height)
	}
	return len(u.cards)
}

func (u *ui) updateRecipe(gtx C) (dirty bool) {
	if u.hideBtn.Clicked(gtx) {
		u.hideArgs = !u.hideArgs
	}
	if u.saveBtn.Clicked(gtx) || u.loadBtn.Clicked(gtx) {
		u.show("recipes")
	}
	if u.clearBtn.Clicked(gtx) && len(u.cards) > 0 {
		u.cleared = u.cards
		u.setRecipe(nil)
		dirty = true
	}
	if u.undoBtn.Clicked(gtx) && len(u.cards) == 0 {
		u.cards, u.cleared, u.selected = u.cleared, nil, 0
		dirty = true
	}
	for i := 0; i < len(u.cards); i++ {
		c := u.cards[i]
		dirty = c.enabled.Update(gtx) || dirty
		for _, a := range c.args {
			dirty = changed(gtx, &a.text) || dirty
			dirty = a.check.Update(gtx) || dirty
			if a.choose.Clicked(gtx) {
				open := !a.open
				u.closeOptions()
				a.open = open
			}
			for j := range a.options {
				if a.options[j].Clicked(gtx) {
					a.option, a.open, dirty = a.ing.Options[j], false, true
				}
			}
		}
		if c.choose.Clicked(gtx) {
			u.selected = i
		}
		if c.bp.Clicked(gtx) {
			c.breakpoint, dirty = !c.breakpoint, true
		}
		if c.up.Clicked(gtx) {
			dirty = u.move(i, i-1) || dirty
		}
		if c.down.Clicked(gtx) {
			dirty = u.move(i, i+1) || dirty
		}
		if c.duplicate.Clicked(gtx) && len(u.cards) < engine.MaxRecipeSteps {
			u.cards = slices.Insert(u.cards, i+1, u.newCard(c.step()))
			u.selected, dirty = i+1, true
		}
		if c.remove.Clicked(gtx) {
			u.cards = slices.Delete(u.cards, i, i+1)
			u.selected, dirty = min(i, len(u.cards)-1), true
			i--
			continue
		}
		if end, ok := u.dragged(gtx, &c.handle, &u.cardDrag, c.op.Name, c); ok && u.overRecipe(end) {
			to := u.dropIndex(end.Y)
			if to > i {
				to--
			}
			dirty = u.move(i, to) || dirty
		}
	}
	if u.autoBake.Update(gtx) {
		if !u.autoBake.Value {
			u.invalidate()
		}
		dirty = true
	}
	if u.bakeBtn.Clicked(gtx) {
		if u.baking {
			u.invalidate()
			u.setStatus("Stopped", false)
		} else {
			u.startBake(0)
		}
		dirty = false
	}
	if u.stepBtn.Clicked(gtx) {
		if len(u.cards) == 0 {
			u.recipeError = "Add a step before pressing Step."
			u.setStatus(u.recipeError, true)
		} else {
			selected := u.selected
			if selected < 0 || selected >= len(u.cards) {
				selected = len(u.cards) - 1
			}
			u.startBake(selected + 1)
			dirty = false
		}
	}
	return dirty
}

// closeOptions keeps a single dropdown open at a time.
func (u *ui) closeOptions() {
	for _, c := range u.cards {
		for _, a := range c.args {
			a.open = false
		}
	}
}

// changed reports whether the editor's text was edited since the last frame.
func changed(gtx C, e *widget.Editor) (dirty bool) {
	for {
		ev, ok := e.Update(gtx)
		if !ok {
			return dirty
		}
		if _, ok := ev.(widget.ChangeEvent); ok {
			dirty = true
		}
	}
}

func (u *ui) recipeLayout(gtx C) D {
	hide := "Hide args"
	if u.hideArgs {
		hide = "Show args"
	}
	header := u.header("Recipe",
		u.flat(&u.hideBtn, hide, u.colors.text), u.flat(&u.saveBtn, "Save", u.colors.text),
		u.flat(&u.loadBtn, "Load", u.colors.text), u.flat(&u.clearBtn, "Clear", u.colors.text))
	return column(gtx,
		layout.Rigid(func(gtx C) D {
			d := header(gtx)
			u.listTop = d.Size.Y
			return d
		}),
		layout.Flexed(1, func(gtx C) D {
			if len(u.cards) == 0 {
				gtx.Constraints.Min = gtx.Constraints.Max
				pad(16, func(gtx C) D {
					children := []layout.FlexChild{
						layout.Rigid(u.label("Drag an operation here from the left, or double-click one in the list.", u.colors.muted, 13).Layout),
						layout.Rigid(pad(6, u.label(shortcutHelp, u.colors.muted, 11).Layout)),
					}
					if len(u.cleared) > 0 {
						children = append(children, layout.Rigid(func(gtx C) D {
							gtx.Constraints.Min = image.Point{}
							return u.button(&u.undoBtn, "Undo clear", u.colors.button)(gtx)
						}))
					}
					return column(gtx, children...)
				})(gtx)
				return D{Size: gtx.Constraints.Max}
			}
			gtx.Constraints.Min = gtx.Constraints.Max
			u.listHeight = gtx.Constraints.Max.Y
			return material.List(u.th, &u.cardList).Layout(gtx, len(u.cards), func(gtx C, i int) D {
				d := pad(4, func(gtx C) D { return u.cardLayout(gtx, i) })(gtx)
				u.cards[i].height = d.Size.Y
				return d
			})
		}),
		layout.Rigid(u.controls),
	)
}

func (u *ui) controls(gtx C) D {
	return boxed(full(gtx), u.colors.header, pad(10, func(gtx C) D {
		children := []layout.FlexChild{layout.Rigid(func(gtx C) D {
			return row(gtx,
				layout.Rigid(u.tipped(&u.stepBtn, "Run up to the selected step", u.button(&u.stepBtn, "Step", u.colors.button))),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Flexed(1, u.tipped(&u.bakeBtn, "Ctrl+Enter", func(gtx C) D {
					label := "BAKE!"
					if u.baking {
						label = "STOP"
					}
					return u.button(&u.bakeBtn, label, u.colors.bake)(full(gtx))
				})),
				layout.Rigid(layout.Spacer{Width: 10}.Layout),
				layout.Rigid(material.CheckBox(u.th, &u.autoBake, "Auto Bake").Layout),
			)
		})}
		if u.recipeError != "" {
			children = append(children, layout.Rigid(pad(4, u.label(u.recipeError, u.colors.err, 12).Layout)))
		}
		return column(gtx, children...)
	}))
}

func (u *ui) cardLayout(gtx C, i int) D {
	c := u.cards[i]
	border := u.colors.line
	if i == u.selected {
		border = u.colors.accent
	}
	small := func(btn *widget.Clickable, label, tip string) layout.FlexChild {
		return layout.Rigid(u.tipped(btn, tip, u.flat(btn, label, u.colors.muted)))
	}
	bp := u.colors.muted
	if c.breakpoint {
		bp = u.colors.err
	}
	title := c.op.Name
	if !c.op.Supported {
		title += "  (unsupported / 未実装)"
	}
	titleColor := u.colors.text
	if !c.enabled.Value {
		titleColor = u.colors.muted
	}
	if h := u.holding; h != nil && h.card == c {
		border, titleColor = u.colors.accent, u.colors.muted
	}
	return widget.Border{Color: border, Width: 1, CornerRadius: 8}.Layout(gtx, func(gtx C) D {
		children := []layout.FlexChild{layout.Rigid(func(gtx C) D {
			return rounded(full(gtx), u.colors.header, 8, pad(4, func(gtx C) D {
				return row(gtx,
					layout.Rigid(func(gtx C) D {
						d := pad(4, func(gtx C) D {
							return row(gtx,
								layout.Rigid(u.label("⠿", u.colors.muted, 14).Layout),
								layout.Rigid(layout.Spacer{Width: 6}.Layout),
								layout.Rigid(u.bold(fmt.Sprint(i+1), u.colors.accent, 13)),
							)
						})(gtx)
						defer clip.Rect{Max: d.Size}.Push(gtx.Ops).Pop()
						pointer.CursorGrab.Add(gtx.Ops)
						c.handle.Add(gtx.Ops)
						return d
					}),
					layout.Rigid(material.CheckBox(u.th, &c.enabled, "").Layout),
					layout.Rigid(u.tipped(&c.bp, "Breakpoint: stop before this step", u.flat(&c.bp, "●", bp))),
					layout.Flexed(1, func(gtx C) D {
						return c.choose.Layout(gtx, func(gtx C) D {
							l := u.label(title, titleColor, 14)
							l.Font.Weight, l.MaxLines = bold, 1
							return pad(3, l.Layout)(full(gtx))
						})
					}),
					small(&c.up, "↑", "Move up"), small(&c.down, "↓", "Move down"), small(&c.duplicate, "×2", "Duplicate"), small(&c.remove, "✕", "Remove"),
				)
			}))
		})}
		if !u.hideArgs {
			for _, a := range c.args {
				children = append(children, layout.Rigid(pad(4, func(gtx C) D { return u.argLayout(gtx, a) })))
			}
		}
		return column(gtx, children...)
	})
}

func (u *ui) argLayout(gtx C, a *arg) D {
	choice := func(gtx C) D {
		children := []layout.FlexChild{layout.Rigid(u.button(&a.choose, a.option+" ▾", u.colors.button))}
		if a.open {
			children = append(children, layout.Rigid(func(gtx C) D {
				gtx.Constraints.Max.Y = gtx.Dp(220)
				gtx.Constraints.Min = image.Pt(gtx.Constraints.Max.X, 0)
				return material.List(u.th, &a.list).Layout(gtx, len(a.options), func(gtx C, i int) D {
					return material.Clickable(gtx, &a.options[i], func(gtx C) D {
						fg, bg := u.colors.text, u.colors.pane
						if a.ing.Options[i] == a.option {
							fg, bg = u.colors.accent, u.colors.opBg
						}
						return boxed(full(gtx), bg, pad(4, u.label(a.ing.Options[i], fg, 13).Layout))
					})
				})
			}))
		}
		return column(gtx, children...)
	}
	return layout.Flex{}.Layout(gtx,
		layout.Flexed(0.36, pad(5, u.label(a.ing.Name, u.colors.muted, 12).Layout)),
		layout.Flexed(0.64, func(gtx C) D {
			switch a.ing.Type {
			case "boolean":
				return material.CheckBox(u.th, &a.check, "").Layout(gtx)
			case "option":
				return choice(gtx)
			case "toggleString":
				return layout.Flex{}.Layout(gtx,
					layout.Flexed(0.6, u.field(&a.text, "value")),
					layout.Flexed(0.4, choice),
				)
			}
			return u.field(&a.text, a.ing.Hint)(gtx)
		}),
	)
}
