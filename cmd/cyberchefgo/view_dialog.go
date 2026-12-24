package main

import (
	"fmt"
	"image"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"cyberchefgo/internal/engine"

	"gioui.org/io/key"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

// overlay is the modal layer: the Options menu, the recipe library and About.
type overlay struct {
	dialog         string
	scrim, blocker widget.Clickable
	closeBtn       widget.Clickable

	themeDark, themeLight widget.Clickable
	encodings             [3]widget.Clickable
	previewEdit           widget.Editor

	names                             map[string]*widget.Clickable
	nameList                          widget.List
	picked                            string
	saveName, recipeJSON              widget.Editor
	loadSaved, deleteSaved, saveSaved widget.Clickable
	export, imports                   widget.Clickable
	message                           string
	blur                              bool // drop keyboard focus from the window behind
}

var encodingNames = [3][2]string{{"utf-8", "UTF-8"}, {"latin1", "Latin-1"}, {"raw", "Raw bytes"}}

func (u *ui) initOverlay() {
	u.previewEdit.SingleLine, u.saveName.SingleLine = true, true
	u.previewEdit.SetText(strconv.Itoa(u.previewBytes))
	u.nameList.Axis = layout.Vertical
	u.names = map[string]*widget.Clickable{}
}

func (u *ui) show(dialog string) {
	u.dialog, u.message, u.blur = dialog, "", true
	if dialog == "recipes" {
		u.recipeJSON.SetText(serializeRecipe(u.recipe()))
	}
}

func (u *ui) applyRecipeText(text string, now time.Time) error {
	steps, err := parseRecipe(text)
	if err != nil {
		return err
	}
	u.setRecipe(steps)
	u.schedule(now)
	return nil
}

// updateOverlay handles the open dialog and reports whether one is blocking the window.
func (u *ui) updateOverlay(gtx C) bool {
	if u.dialog == "" {
		return false
	}
	if u.blur {
		u.blur = false
		gtx.Execute(key.FocusCmd{})
	}
	_, escape := pressed(gtx, key.Filter{Name: key.NameEscape})
	for u.blocker.Clicked(gtx) {
	}
	if escape || u.scrim.Clicked(gtx) || u.closeBtn.Clicked(gtx) {
		u.dialog = ""
		gtx.Execute(op.InvalidateCmd{})
		return true
	}
	switch u.dialog {
	case "options":
		u.updateOptions(gtx)
	case "recipes":
		u.updateLibrary(gtx)
	}
	return true
}

func (u *ui) updateOptions(gtx C) {
	light := u.settings.Light
	if u.themeDark.Clicked(gtx) {
		light = false
	}
	if u.themeLight.Clicked(gtx) {
		light = true
	}
	if light != u.settings.Light {
		u.settings.Light = light
		u.applyTheme()
		if u.window != nil {
			darkTitle(u.window, !light)
		}
		u.persist()
	}
	for i := range u.encodings {
		if u.encodings[i].Clicked(gtx) {
			u.encoding = encodingNames[i][0]
			u.schedule(gtx.Now)
		}
	}
	if changed(gtx, &u.previewEdit) {
		if n, err := strconv.Atoi(strings.TrimSpace(u.previewEdit.Text())); err == nil && n != u.previewBytes {
			u.previewBytes = min(max(n, 1024), engine.MaxPreview)
			u.schedule(gtx.Now)
		}
	}
	u.wrap.Update(gtx)
}

func (u *ui) updateLibrary(gtx C) {
	for name, c := range u.names {
		if c.Clicked(gtx) {
			u.picked = name
			u.saveName.SetText(name)
		}
	}
	changed(gtx, &u.saveName)
	changed(gtx, &u.recipeJSON)
	saved, ok := u.settings.Recipes[u.picked]
	if u.loadSaved.Clicked(gtx) {
		switch {
		case !ok:
			u.message = "No saved recipe selected."
		default:
			if err := u.applyRecipeText(saved, gtx.Now); err != nil {
				u.message = "Invalid recipe: " + err.Error()
			} else {
				u.recipeJSON.SetText(saved)
				u.message = "Loaded “" + u.picked + "”."
			}
		}
	}
	if u.deleteSaved.Clicked(gtx) && ok {
		delete(u.settings.Recipes, u.picked)
		delete(u.names, u.picked)
		u.message, u.picked = "Deleted “"+u.picked+"”.", ""
		u.persist()
	}
	if u.saveSaved.Clicked(gtx) {
		name := strings.TrimSpace(u.saveName.Text())
		if name == "" {
			u.message = "Enter a recipe name first."
		} else {
			u.settings.Recipes[name] = serializeRecipe(u.recipe())
			u.picked, u.message = name, "Saved “"+name+"”."
			u.persist()
		}
	}
	if u.export.Clicked(gtx) {
		u.recipeJSON.SetText(serializeRecipe(u.recipe()))
		u.message = "Current recipe exported as JSON."
	}
	if u.imports.Clicked(gtx) {
		if err := u.applyRecipeText(u.recipeJSON.Text(), gtx.Now); err != nil {
			u.message = "Invalid recipe: " + err.Error()
		} else {
			u.message = "Recipe imported."
		}
	}
}

func (u *ui) overlayLayout(gtx C) {
	if u.dialog == "" {
		return
	}
	size := gtx.Constraints.Max
	gtx.Constraints = layout.Exact(size)
	u.scrim.Layout(gtx, func(gtx C) D {
		c := rgb(0)
		c.A = 0x90
		paint.FillShape(gtx.Ops, c, clip.Rect{Max: size}.Op())
		return D{Size: size}
	})
	layout.Center.Layout(gtx, func(gtx C) D {
		width := min(gtx.Dp(620), size.X-gtx.Dp(40))
		gtx.Constraints = layout.Constraints{Min: image.Pt(width, 0), Max: image.Pt(width, size.Y-gtx.Dp(40))}
		return u.blocker.Layout(gtx, func(gtx C) D {
			return boxed(gtx, u.colors.header, pad(14, u.dialogBody))
		})
	})
}

func (u *ui) dialogBody(gtx C) D {
	title := map[string]string{"options": "Workbench options", "recipes": "Recipe library", "about": "About CyberChefGO"}[u.dialog]
	children := []layout.FlexChild{layout.Rigid(func(gtx C) D {
		return row(gtx, layout.Flexed(1, u.bold(title, u.colors.text, 15)), layout.Rigid(u.flat(&u.closeBtn, "✕", u.colors.text)))
	})}
	add := func(w layout.Widget) { children = append(children, layout.Rigid(pad(4, w))) }
	text := func(s string) { add(u.label(s, u.colors.text, 13).Layout) }
	buttons := func(items ...layout.Widget) {
		add(func(gtx C) D {
			var line []layout.FlexChild
			for _, w := range items {
				line = append(line, layout.Rigid(w), layout.Rigid(layout.Spacer{Width: 6}.Layout))
			}
			return row(gtx, line...)
		})
	}
	switch u.dialog {
	case "options":
		text("Theme")
		buttons(u.toggle(&u.themeDark, "Dark", !u.settings.Light), u.toggle(&u.themeLight, "Light", u.settings.Light))
		text("Input encoding")
		var encodings []layout.Widget
		for i, e := range encodingNames {
			encodings = append(encodings, u.toggle(&u.encodings[i], e[1], u.encoding == e[0]))
		}
		buttons(encodings...)
		text("Preview bytes (1024 – 1048576)")
		add(u.field(&u.previewEdit, ""))
		add(material.CheckBox(u.th, &u.wrap, "Word wrap in text views").Layout)
	case "about":
		text("CyberChefGO — a low-memory, CyberChef-compatible workbench. All processing runs inside this program; it makes no network requests.")
		text("Unofficial reimplementation of GCHQ CyberChef. Not affiliated with or endorsed by GCHQ. Original: github.com/gchq/CyberChef")
		text("License: Apache-2.0. Third party notices: github.com/ARTS-Night/CyberChefGO")
		text("Version: " + version)
		text(fmt.Sprintf("Supported operations: %d of %d", u.supported, len(u.ops)))
		text("File limit: " + formatBytes(engine.MaxUpload))
		text("Auto Bake input limit: " + formatBytes(engine.MaxAutoBakeInput))
		text("Shortcuts: " + shortcutHelp)
	case "recipes":
		text("Saved recipes")
		saved := slices.Sorted(maps.Keys(u.settings.Recipes))
		add(func(gtx C) D {
			gtx.Constraints.Max.Y = gtx.Dp(110)
			gtx.Constraints.Min.Y = 0
			return material.List(u.th, &u.nameList).Layout(gtx, len(saved), func(gtx C, i int) D {
				c := u.names[saved[i]]
				if c == nil {
					c = new(widget.Clickable)
					u.names[saved[i]] = c
				}
				return u.toggle(c, saved[i], u.picked == saved[i])(gtx)
			})
		})
		buttons(u.button(&u.loadSaved, "Load", u.colors.button), u.button(&u.deleteSaved, "Delete", u.colors.button))
		add(u.field(&u.saveName, "Recipe name"))
		buttons(u.button(&u.saveSaved, "Save current", u.colors.button))
		text("JSON — official [{op,args}] format")
		add(func(gtx C) D {
			height := min(gtx.Dp(180), gtx.Constraints.Max.Y)
			gtx.Constraints.Max.Y = height
			return widget.Border{Color: u.colors.line, Width: 1}.Layout(gtx, u.area(&u.recipeJSON, "", nil))
		})
		buttons(u.button(&u.export, "Export current", u.colors.button), u.button(&u.imports, "Import from text", u.colors.button))
		if u.message != "" {
			add(u.label(u.message, u.colors.accent, 12).Layout)
		}
	}
	gtx.Constraints.Min.Y = 0
	return column(gtx, children...)
}
