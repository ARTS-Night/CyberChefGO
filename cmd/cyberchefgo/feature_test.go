package main

import (
	"strings"
	"testing"

	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/widget"
)

func (h *harness) click(c *widget.Clickable) {
	c.Click()
	h.frames(3)
}

func (h *harness) key(name key.Name, mods key.Modifiers) {
	h.router.Queue(key.Event{Name: name, Modifiers: mods, State: key.Press}, key.Event{Name: name, Modifiers: mods, State: key.Release})
	h.frames(3)
}

func (h *harness) typeText(s string) {
	h.router.Queue(key.EditEvent{Text: s, Range: key.Range{Start: h.u.search.Len(), End: h.u.search.Len()}})
	h.frames(3)
}

func expect(t *testing.T, ok bool, what string) {
	t.Helper()
	if !ok {
		t.Error(what)
	}
}

func TestButtons(t *testing.T) {
	h := newHarness(t)
	u := h.u
	u.input.SetText("hi")
	u.add("To_Base64", 0)
	h.wait()
	expect(t, u.output.Text() == "aGk=", "auto bake: "+u.output.Text())

	c := u.cards[0]
	h.click(&c.duplicate)
	expect(t, h.ids() == "To_Base64,To_Base64", "duplicate")
	h.click(&u.cards[1].bp)
	h.wait()
	expect(t, u.output.Text() == "aGk=", "breakpoint stops before the step: "+u.output.Text())
	h.click(&u.cards[1].bp)
	h.click(&u.cards[1].up)
	h.click(&u.cards[0].down)
	h.click(&u.cards[1].remove)
	expect(t, h.ids() == "To_Base64", "move and remove: "+h.ids())
	h.click(&u.hideBtn)
	expect(t, u.hideArgs, "hide args")
	h.click(&u.hideBtn)

	h.click(&u.clearBtn)
	expect(t, len(u.cards) == 0, "clear")
	h.click(&u.undoBtn)
	expect(t, h.ids() == "To_Base64", "undo clear: "+h.ids())

	h.click(&u.cards[0].args[0].choose)
	expect(t, u.cards[0].args[0].open, "dropdown opens")
	h.click(&u.cards[0].args[0].options[1])
	expect(t, !u.cards[0].args[0].open && u.cards[0].args[0].option == u.cards[0].args[0].ing.Options[1], "dropdown picks")
	h.wait()

	h.click(&u.inHexBtn)
	expect(t, strings.Contains(u.inputHex.Text(), "68 69"), "input hex: "+u.inputHex.Text())
	h.click(&u.inText)
	h.click(&u.outHex)
	expect(t, u.outMode == "Hex" && u.outputHex.Text() != "", "output hex")
	h.click(&u.outText)
	h.click(&u.maxBtn)
	expect(t, u.maximized, "maximize")
	h.click(&u.maxBtn)
	u.copyOut.Click()
	h.frames(1)
	_, data, ok := h.router.WriteClipboard()
	expect(t, ok && string(data) == u.output.Text(), "copy: "+string(data)+" "+u.status)

	// Recipe library: save, clear, load, delete, import; Esc closes it.
	h.click(&u.saveBtn)
	expect(t, u.dialog == "recipes", "library opens")
	u.saveName.SetText("mine")
	h.click(&u.saveSaved)
	u.setRecipe(nil)
	h.click(&u.loadSaved)
	expect(t, h.ids() == "To_Base64", "load saved: "+u.message)
	h.click(&u.deleteSaved)
	expect(t, len(u.settings.Recipes) == 0, "delete saved")
	u.recipeJSON.SetText(`[{"op":"To_Hex"}]`)
	h.click(&u.imports)
	expect(t, h.ids() == "To_Hex", "import: "+u.message)
	h.click(&u.export)
	expect(t, strings.Contains(u.recipeJSON.Text(), "To_Hex"), "export")
	h.key(key.NameEscape, 0)
	expect(t, u.dialog == "", "Esc closes the dialog")

	h.click(&u.optionsBtn)
	h.click(&u.themeLight)
	expect(t, u.settings.Light && u.colors == lightColors, "light theme")
	h.click(&u.themeDark)
	h.click(&u.encodings[1])
	expect(t, u.encoding == "latin1", "encoding")
	h.click(&u.closeBtn)
	h.click(&u.aboutBtn)
	expect(t, u.dialog == "about", "about")
	h.click(&u.closeBtn)
}

func TestKeyboardAndSearch(t *testing.T) {
	h := newHarness(t)
	u := h.u
	u.input.SetText("hi")
	h.key("F", key.ModShortcut)
	h.typeText("base64")
	expect(t, u.search.Text() == "base64", "Ctrl+F focuses search: "+u.search.Text())
	found := matching(u.ops, "base64")
	h.key(key.NameDownArrow, 0)
	h.key(key.NameDownArrow, 0)
	h.key(key.NameUpArrow, 0)
	expect(t, u.selectedOp == found[0], "arrows move the highlight")
	h.key(key.NameDownArrow, 0)
	h.key(key.NameReturn, 0)
	expect(t, h.ids() == found[1].ID, "Enter adds the highlighted result: "+h.ids())
	u.autoBake.Value = false
	u.output.SetText("")
	h.key(key.NameReturn, key.ModShortcut)
	h.wait()
	expect(t, u.out != nil, "Ctrl+Enter bakes: "+u.status)
	h.click(&u.clearSearch)
	expect(t, u.search.Text() == "", "clear search")

	// Favourite toggle and category open/close.
	n := len(u.items)
	h.click(u.heads["Favourites"])
	expect(t, len(u.items) < n, "category closes")
	h.click(u.heads["Favourites"])
	row := u.items[1].row
	id := u.items[1].op.ID
	h.click(&row.star)
	expect(t, len(u.items) == n-1, "unfavourite "+id)
}

func TestDragAutoScroll(t *testing.T) {
	h := newHarness(t)
	u := h.u
	for range 12 {
		u.add("To_Base64", len(u.cards))
	}
	u.cardList.Position.First, u.cardList.Position.Offset = 0, 0
	h.frames(3)
	x := float32(u.recipeLeft + 16)
	h.pointer(pointer.Press, x, h.cardY(0))
	bottom := float32(u.bannerHeight + u.listTop + u.listHeight - 10)
	h.pointer(pointer.Move, x, bottom-100)
	h.pointer(pointer.Move, x, bottom)
	h.frames(60)
	expect(t, u.cardList.Position.First > 0, "list did not scroll")
	h.pointer(pointer.Release, x, bottom)
	expect(t, u.holding == nil, "still holding")
}

func TestChartsAreDrawn(t *testing.T) {
	h := newHarness(t)
	u := h.u
	u.input.SetText("1 1\n2 4\n3 9\n")
	u.add("Scatter_chart", 0)
	h.wait()
	var drawn *chart
	for _, b := range u.blocks {
		if b.chart != nil {
			drawn = b.chart
		}
	}
	if drawn == nil || len(drawn.shapes) < 4 {
		t.Fatalf("no chart: %q %s", u.output.Text(), u.status)
	}
	h.shot("chart")
}
