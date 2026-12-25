// The native (Gio) CyberChefGO window.
package main

import (
	"context"
	"flag"
	"image"
	"image/color"
	"log"
	"os"
	"slices"
	"sync"
	"time"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/font/opentype"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
	"gioui.org/x/explorer"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
)

type (
	C = layout.Context
	D = layout.Dimensions
)

const (
	bold    = font.Bold
	version = "0.4.0"
)

func rgb(v uint32) color.NRGBA { return color.NRGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 255} }

type ui struct {
	th      *material.Theme
	window  *app.Window
	dialogs *explorer.Explorer
	reg     *engine.Registry
	temp    *engine.TempStore
	tasks   chan func()

	settings     settings
	settingsPath string
	colors       palette

	// root tracks where the pointer went down, so drags know window coordinates.
	root  int
	mouse f32.Point
	press f32.Point
	size  image.Point

	opsPane
	recipePane
	ioPane
	overlay

	gen     int
	cancel  context.CancelFunc
	pending time.Time // when the debounced auto bake is due
	status  string
	failed  bool

	tip                   hint
	optionsBtn, aboutBtn  widget.Clickable
	leftSplit, rightSplit splitter
	ioSplit               splitter
}

func main() {
	demo := flag.Bool("demo", false, "start with a sample recipe")
	flag.Parse()

	temp, err := engine.NewTempStore()
	if err != nil {
		log.Fatal(err)
	}
	u := newUI(ops.NewRegistry(), temp, settingsPath())
	if *demo {
		u.input.SetText("名前,説明\r\nCyberChefGO,日本語の表示テスト\r\n")
		u.add("To_Table", len(u.cards))
		u.cards[0].args[3].option = "HTML"
		u.pending = time.Now()
	}

	go func() {
		err := u.run()
		temp.RemoveAll()
		if err != nil {
			log.Print(err)
			os.Exit(1)
		}
		os.Exit(0)
	}()
	app.Main()
}

// newTheme returns a theme with its own shaper; shapers are not safe to share between windows.
func newTheme() *material.Theme {
	th := material.NewTheme()
	th.Shaper = text.NewShaper(text.WithCollection(fonts()))
	th.Face = "Segoe UI, Go"
	th.TextSize = 13
	return th
}

func newUI(reg *engine.Registry, temp *engine.TempStore, path string) *ui {
	u := &ui{th: newTheme(), reg: reg, temp: temp, tasks: make(chan func(), 64), settingsPath: path, status: "Ready"}
	var err error
	if u.settings, err = loadSettings(path); err != nil {
		u.setStatus("Settings were unreadable (kept as .bak): "+err.Error(), true)
	}
	u.applyTheme()
	u.initOps()
	u.initRecipe()
	u.initIO()
	u.initOverlay()
	return u
}

func (u *ui) applyTheme() {
	u.colors = darkColors
	if u.settings.Light {
		u.colors = lightColors
	}
	u.colors.apply(u.th)
}

func (u *ui) persist() {
	if u.settingsPath == "" {
		return
	}
	if err := saveSettings(u.settingsPath, u.settings); err != nil {
		u.setStatus("Cannot save settings: "+err.Error(), true)
	}
}

func (u *ui) run() error {
	u.window = new(app.Window)
	u.window.Option(app.Title("CyberChefGO"), app.Size(1280, 800), app.MinSize(960, 600))
	u.dialogs = explorer.NewExplorer(u.window)
	var o op.Ops
	for {
		var e event.Event = u.window.Event()
		u.dialogs.ListenEvents(e)
		u.nativeEvent(e)
		switch e := e.(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&o, e)
			u.frame(gtx)
			e.Frame(gtx.Ops)
		}
	}
}

func (u *ui) frame(gtx C) {
	u.update(gtx)
	u.layout(gtx)
}

// update handles all widget events before drawing.
func (u *ui) update(gtx C) {
	for len(u.tasks) > 0 {
		(<-u.tasks)()
	}
	for {
		e, ok := gtx.Event(pointer.Filter{Target: &u.root, Kinds: pointer.Press | pointer.Move})
		if !ok {
			break
		}
		if p, ok := e.(pointer.Event); ok {
			u.mouse = p.Position
			if p.Kind == pointer.Press {
				u.press = p.Position
			}
		}
	}
	u.updateDrop(gtx)
	if u.updateOverlay(gtx) {
		return
	}
	u.shortcuts(gtx)
	u.searchKeys(gtx)
	if u.optionsBtn.Clicked(gtx) {
		u.show("options")
	}
	if u.aboutBtn.Clicked(gtx) {
		u.show("about")
	}
	u.updateSplitters(gtx)
	dirty := u.updateOps(gtx)
	dirty = u.updateRecipe(gtx) || dirty
	dirty = u.updateIO(gtx) || dirty
	u.autoScroll(gtx)
	if dirty {
		u.schedule(gtx.Now)
	}
	switch {
	case u.pending.IsZero():
	case !gtx.Now.Before(u.pending):
		u.startBake(0)
	default:
		gtx.Execute(op.InvalidateCmd{At: u.pending})
	}
}

func (u *ui) updateSplitters(gtx C) {
	s := &u.settings
	move := func(sp *splitter, vertical bool, value *int, sign int) {
		delta, released := sp.update(gtx, vertical)
		if delta != 0 {
			// The handle moves with the pane, so deltas accumulate on the current value.
			*value += sign * delta
		}
		if released {
			u.persist()
		}
	}
	width := int(float32(u.size.X) / gtx.Metric.PxPerDp)
	height := int(float32(u.size.Y) / gtx.Metric.PxPerDp)
	move(&u.leftSplit, true, &s.OpsWidth, 1)
	move(&u.rightSplit, true, &s.IOWidth, -1)
	if s.InputHeight <= 0 {
		s.InputHeight = height / 2
	}
	move(&u.ioSplit, false, &s.InputHeight, 1)
	if width > 0 {
		s.OpsWidth = min(max(s.OpsWidth, 180), max(180, width-620))
		s.IOWidth = min(max(s.IOWidth, 340), max(340, width-s.OpsWidth-280))
		s.InputHeight = min(max(s.InputHeight, 100), max(100, height-240))
	}
}

func (u *ui) layout(gtx C) D {
	u.size = gtx.Constraints.Max
	defer clip.Rect{Max: u.size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, &u.root)
	fill(gtx, u.colors.line, u.size)

	pane := func(width int, w layout.Widget) layout.FlexChild {
		return layout.Rigid(func(gtx C) D {
			size := image.Pt(width, gtx.Constraints.Max.Y)
			gtx.Constraints = layout.Exact(size)
			fill(gtx, u.colors.pane, size)
			defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
			w(gtx)
			return D{Size: size}
		})
	}
	column(gtx,
		layout.Rigid(func(gtx C) D {
			d := u.banner(gtx)
			u.bannerHeight = d.Size.Y
			return d
		}),
		layout.Flexed(1, func(gtx C) D {
			if u.maximized {
				gtx.Constraints = layout.Exact(gtx.Constraints.Max)
				fill(gtx, u.colors.pane, gtx.Constraints.Max)
				return u.ioLayout(gtx)
			}
			ops, io := gtx.Dp(unit.Dp(u.settings.OpsWidth)), gtx.Dp(unit.Dp(u.settings.IOWidth))
			recipe := max(0, gtx.Constraints.Max.X-ops-io-2*gtx.Dp(7))
			u.opsWidth, u.recipeLeft, u.recipeWidth = ops, ops+gtx.Dp(7), recipe
			return row(gtx,
				pane(ops, u.opsLayout),
				layout.Rigid(u.splitter(&u.leftSplit, true)),
				pane(recipe, u.recipeLayout),
				layout.Rigid(u.splitter(&u.rightSplit, true)),
				pane(io, u.ioLayout),
			)
		}),
	)
	u.floating(gtx)
	u.overlayLayout(gtx)
	return D{Size: u.size}
}

func (u *ui) banner(gtx C) D {
	status := u.colors.accent
	if u.failed {
		status = u.colors.err
	}
	return boxed(full(gtx), u.colors.banner, pad(4, func(gtx C) D {
		return row(gtx,
			layout.Rigid(pad(4, u.label("CyberChefGO (unofficial)", u.colors.accent, 14).Layout)),
			layout.Flexed(1, func(gtx C) D {
				l := u.label(u.status, status, 12)
				l.MaxLines, l.Alignment = 1, text.Middle
				return l.Layout(full(gtx))
			}),
			layout.Rigid(u.flat(&u.optionsBtn, "Options", u.colors.accent)),
			layout.Rigid(u.flat(&u.aboutBtn, "About", u.colors.accent)),
		)
	}))
}

// fonts is the three faces the window uses. gofont.Collection would parse all
// twelve at start, which took about three times the memory.
var fonts = sync.OnceValue(func() []font.FontFace {
	faces := slices.Clip(gofont.Regular())
	for _, ttf := range [][]byte{gobold.TTF, gomono.TTF} {
		face, err := opentype.ParseCollection(ttf)
		if err != nil {
			panic(err) // the fonts are compiled in
		}
		faces = append(faces, face...)
	}
	return faces
})
