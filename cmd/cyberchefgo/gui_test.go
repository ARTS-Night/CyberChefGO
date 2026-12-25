package main

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

type harness struct {
	t      *testing.T
	u      *ui
	router input.Router
	ops    op.Ops
	now    time.Time
}

func newHarness(t *testing.T) *harness {
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(temp.RemoveAll)
	h := &harness{t: t, u: newUI(ops.NewRegistry(), temp, filepath.Join(t.TempDir(), "settings.json")), now: time.Now()}
	h.frames(3)
	return h
}

func (h *harness) frames(n int) {
	for range n {
		h.ops.Reset()
		h.u.frame(layout.Context{Ops: &h.ops, Source: h.router.Source(), Now: h.now,
			Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1280, 800))})
		h.router.Frame(&h.ops)
	}
}

// wait advances past the debounce and runs frames until the bake has finished.
func (h *harness) wait() {
	for range 500 {
		h.now = h.now.Add(time.Second) // past the auto bake debounce
		h.frames(2)
		if h.u.pending.IsZero() && h.u.status != "Baking…" && len(h.u.tasks) == 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	h.t.Fatal("bake did not finish: " + h.u.status)
}

func (h *harness) pointer(kind pointer.Kind, x, y float32) {
	e := pointer.Event{Kind: kind, Source: pointer.Mouse, Position: f32.Pt(x, y), Time: time.Duration(h.now.UnixNano())}
	if kind != pointer.Release {
		e.Buttons = pointer.ButtonPrimary
	}
	h.router.Queue(e)
	h.frames(1)
}

func (h *harness) drag(x0, y0, x1, y1 float32) {
	h.pointer(pointer.Press, x0, y0)
	h.pointer(pointer.Move, (x0+x1)/2, (y0+y1)/2)
	h.pointer(pointer.Move, x1, y1)
	h.pointer(pointer.Release, x1, y1)
	h.frames(2)
}

func (h *harness) ids() string {
	var ids []string
	for _, c := range h.u.cards {
		ids = append(ids, c.op.ID)
	}
	return strings.Join(ids, ",")
}

func (h *harness) cardY(i int) float32 {
	y := h.u.bannerHeight + h.u.listTop
	for _, c := range h.u.cards[:i] {
		y += c.height
	}
	return float32(y + 20)
}

func (h *harness) shot(name string) {
	dir := os.Getenv("SHOTS")
	if dir == "" {
		return
	}
	h.frames(2)
	win, err := headless.NewWindow(1280, 800)
	if err != nil {
		h.t.Fatal(err)
	}
	defer win.Release()
	img := image.NewRGBA(image.Rect(0, 0, 1280, 800))
	if err := win.Frame(&h.ops); err != nil {
		h.t.Fatal(err)
	}
	_ = win.Screenshot(img)
	f, err := os.Create(filepath.Join(dir, name+".png"))
	if err != nil {
		h.t.Fatal(err)
	}
	defer f.Close()
	_ = png.Encode(f, img)
}

func TestModel(t *testing.T) {
	steps, err := parseRecipe(`[{"op":"To_Base64","args":["A-Za-z0-9+/="],"breakpoint":true},{"id":"To_Hex","disabled":true}]`)
	if err != nil || len(steps) != 2 || !steps[0].Breakpoint || !steps[1].Disabled {
		t.Fatalf("%+v %v", steps, err)
	}
	again, err := parseRecipe(serializeRecipe(steps))
	if err != nil || again[1].ID != "To_Hex" || !again[1].Disabled {
		t.Fatalf("%+v %v", again, err)
	}
	if _, err := parseRecipe(`{"x":1}`); err == nil {
		t.Fatal("accepted a non-recipe")
	}
	reg := ops.NewRegistry()
	if got := matching(reg.List(), "to base64"); got[0].ID != "To_Base64" {
		t.Fatal(got[0].ID)
	}
	if got := hexDump([]byte("AB"), 5, 16); !strings.HasPrefix(got, "00000000  41 42 ") || !strings.Contains(got, "3 more bytes") {
		t.Fatal(got)
	}
}

func TestSettings(t *testing.T) {
	path := filepath.Join(t.TempDir(), "d", "s.json")
	s := defaultSettings()
	s.Recipes["x"] = "[]"
	if err := saveSettings(path, s); err != nil {
		t.Fatal(err)
	}
	if got, err := loadSettings(path); err != nil || got.Recipes["x"] != "[]" {
		t.Fatal(got, err)
	}
	_ = os.WriteFile(path, []byte("broken"), 0o600)
	if _, err := loadSettings(path); err == nil {
		t.Fatal("expected an error")
	}
	if data, _ := os.ReadFile(path + ".bak"); string(data) != "broken" {
		t.Fatal("unreadable settings were not kept")
	}
}

func TestBakeStepAndHandOver(t *testing.T) {
	h := newHarness(t)
	u := h.u
	u.input.SetText("hi")
	u.add("To_Base64", 0)
	u.add("To_Hex", 1)
	u.bakeBtn.Click()
	h.wait()
	if got := u.output.Text(); got != "61476b3d" {
		t.Fatalf("output %q (%s)", got, u.status)
	}
	u.selected = 0
	u.stepBtn.Click()
	h.wait()
	if got := u.output.Text(); got != "aGk=" {
		t.Fatalf("step %q (%s)", got, u.status)
	}
	u.toInput.Click()
	h.wait()
	if u.file == nil || u.file.size != 4 {
		t.Fatalf("%+v", u.file)
	}
	// The input owns the old output object, so a later bake must not delete it.
	for range 2 {
		u.bakeBtn.Click()
		h.wait()
		if got := u.output.Text(); got != "5955647250513d3d" {
			t.Fatalf("from file %q (%s)", got, u.status)
		}
	}
	u.clearInputBtn.Click()
	h.wait()
	if u.file != nil || u.input.ReadOnly {
		t.Fatal("input not cleared")
	}
}

func TestFileLoadAndLargeText(t *testing.T) {
	h := newHarness(t)
	u := h.u
	path := filepath.Join(t.TempDir(), "a.txt")
	_ = os.WriteFile(path, []byte("hi"), 0o600)
	u.add("To_Base64", 0)
	u.loadPath(path)
	for u.file == nil {
		h.frames(1)
		time.Sleep(time.Millisecond)
	}
	h.wait()
	if u.file.name != "a.txt" || u.output.Text() != "aGk=" {
		t.Fatal(u.file.name, u.output.Text(), u.status)
	}
	u.clearInput()
	u.input.SetText(strings.Repeat("a", heldAsFile+1))
	u.holdLargeText()
	if u.file == nil || u.file.size != heldAsFile+1 || u.input.Len() != 0 {
		t.Fatal("large text stayed in the editor")
	}
}

func TestPointer(t *testing.T) {
	h := newHarness(t)
	u := h.u
	u.add("To_Base64", 0)
	u.add("To_Hex", 1)
	u.add("To_Binary", 2)
	h.frames(3)
	x := float32(u.recipeLeft + 16)

	h.drag(x, h.cardY(0), x, h.cardY(2)+60)
	if h.ids() != "To_Hex,To_Binary,To_Base64" {
		t.Fatal("drag down: " + h.ids())
	}
	h.drag(x, h.cardY(2), x, h.cardY(0)-10)
	if h.ids() != "To_Base64,To_Hex,To_Binary" {
		t.Fatal("drag up: " + h.ids())
	}

	// The left splitter widens the operations pane.
	before := u.settings.OpsWidth
	sx := float32(u.opsWidth + 3)
	h.drag(sx, 400, sx+60, 400)
	if u.settings.OpsWidth != before+60 {
		t.Fatalf("splitter %d -> %d", before, u.settings.OpsWidth)
	}

	// The first favourite row: double-click adds it, dragging it onto the recipe inserts it.
	h.frames(2)
	rowY := float32(u.bannerHeight + 110)
	n := len(u.cards)
	for range 2 {
		h.pointer(pointer.Press, 120, rowY)
		h.pointer(pointer.Release, 120, rowY)
	}
	h.frames(2)
	if len(u.cards) != n+1 {
		h.shot("fail")
		t.Fatal("double-click did not add: " + h.ids())
	}
	// Hovering shows the tooltip; dragging says what is held and where it would go.
	h.now = h.now.Add(2 * time.Second)
	h.pointer(pointer.Move, 100, rowY)
	h.frames(2)
	if u.hover == nil {
		t.Fatal("no hover on the operations list")
	}
	h.now = h.now.Add(time.Second)
	h.shot("tooltip")
	h.pointer(pointer.Press, 120, rowY)
	h.pointer(pointer.Move, x+100, h.cardY(1)-10)
	h.pointer(pointer.Move, x+100, h.cardY(1)-10)
	if u.holding == nil {
		t.Fatal("nothing held while dragging")
	}
	if hint, index, ok := u.dropHint(u.holding); !ok || index != 1 {
		t.Fatal(hint, index, ok)
	}
	h.shot("dragging")
	h.pointer(pointer.Release, x+100, h.cardY(1)-10)
	h.frames(2)
	if u.holding != nil || u.selected != 1 {
		t.Fatal("drop: " + h.ids())
	}
	u.cards = slices.Delete(u.cards, 1, 2)
	n = len(u.cards) - 1
	h.frames(2)
	h.drag(120, rowY, x+100, h.cardY(0)-10)
	if len(u.cards) != n+2 || u.selected != 0 {
		h.shot("fail")
		t.Fatal("drag from list: " + h.ids())
	}
}

func TestShots(t *testing.T) {
	if os.Getenv("SHOTS") == "" {
		t.Skip("set SHOTS to a directory to write screenshots")
	}
	h := newHarness(t)
	u := h.u
	u.input.SetText("name,note\r\nGio,native\r\n")
	u.add("To_Table", 0)
	u.cards[0].args[3].option = "HTML"
	u.add("To_Base64", 1)
	u.cards[1].enabled.Value = false
	for _, o := range u.ops {
		if o.ID == "To_Table" {
			u.selectedOp = o
		}
	}
	u.bakeBtn.Click()
	h.wait()
	h.shot("main")
	u.show("options")
	h.shot("options")
	u.show("recipes")
	h.shot("recipes")
}

// A recipe from someone else must not send the input away as it is typed.
func TestNetworkOperationsDoNotAutoBake(t *testing.T) {
	reg := ops.NewRegistry()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	u := newUI(reg, temp, "")
	u.add("HTTP_request", 0)
	u.schedule(time.Now())
	if !u.pending.IsZero() || !strings.Contains(u.status, "uses the network") {
		t.Fatalf("auto bake was scheduled: %q", u.status)
	}
}

// There is no time limit, so the button that started a long bake has to stop it.
func TestStopButton(t *testing.T) {
	h := newHarness(t)
	u := h.u
	u.add("Sleep", 0)
	u.cards[0].args[0].text.SetText("60000")
	h.frames(3) // let the edit events arrive before baking
	u.startBake(0)
	h.frames(1)
	u.bakeBtn.Click()
	h.frames(3)
	if u.baking || u.status != "Stopped" {
		t.Fatalf("baking=%v status %q", u.baking, u.status)
	}
}
