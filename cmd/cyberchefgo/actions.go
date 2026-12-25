// Baking, files and clipboard: what the web UI did through the HTTP API.
package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"cyberchefgo/internal/engine"

	"gioui.org/io/clipboard"
	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/x/explorer"
)

const (
	textLimit     = 64 << 10  // what a text view shows
	hexLimit      = 16 << 10  // what a hex view shows
	heldAsFile    = 256 << 10 // typed or pasted text larger than this leaves the editor
	htmlLimit     = 8 << 20
	clipLimit     = 16 << 20
	materialLimit = 256 << 10
)

// fileInput is an input that lives in the temp store instead of the editor.
type fileInput struct {
	id, name string
	size     int64
	head     []byte
	img      image.Image
}

type output struct {
	id      string
	size    int64
	preview []byte
	trunc   bool
	stopped int
	took    time.Duration
}

// post runs f on the UI goroutine at the next frame.
func (u *ui) post(f func()) {
	u.tasks <- f
	if u.window != nil {
		u.window.Invalidate()
	}
}

func bake(ctx context.Context, reg *engine.Registry, temp *engine.TempStore, req engine.BakeRequest) (out output, err error) {
	started := time.Now()
	ctx, cancel := context.WithTimeout(ctx, engine.MaxBakeDuration)
	defer cancel()
	result, err := engine.Execute(ctx, req, reg, temp)
	defer result.Cleanup()
	if err != nil {
		return out, err
	}
	spooled, err := engine.Spool(ctx, result.Stream, temp, max(req.PreviewBytes, 1024))
	if err != nil {
		return out, err
	}
	temp.Keep(spooled.Object.ID)
	return output{spooled.Object.ID, spooled.Size, spooled.Preview, spooled.PreviewTrunc, result.StoppedAt, time.Since(started)}, nil
}

func (u *ui) inputSize() int64 {
	if u.file != nil {
		return u.file.size
	}
	if u.encoding == "utf-8" {
		return int64(len(u.input.Text()))
	}
	return int64(len([]rune(u.input.Text())))
}

func (u *ui) pauseReason() string {
	if !u.autoBake.Value {
		return "Auto Bake off — press Bake!"
	}
	size := u.inputSize()
	if size > engine.MaxAutoBakeInput {
		return fmt.Sprintf("Auto Bake paused: input exceeds %s; press Bake!", formatBytes(engine.MaxAutoBakeInput))
	}
	for _, c := range u.cards {
		// Like upstream: an operation that sends data away only runs on request.
		if c.enabled.Value && c.op.ManualBake {
			return fmt.Sprintf("Auto Bake paused: %s uses the network; press Bake!", c.op.Name)
		}
	}
	for _, c := range u.cards {
		if c.enabled.Value && c.op.Mode == "materialize" && size > materialLimit {
			return fmt.Sprintf("Auto Bake paused: %s requires full input; press Bake!", c.op.Name)
		}
	}
	return ""
}

func (u *ui) invalidate() {
	u.gen++
	if u.cancel != nil {
		u.cancel()
	}
	u.pending = time.Time{}
}

// schedule debounces an auto bake after any change.
func (u *ui) schedule(now time.Time) {
	u.invalidate()
	if reason := u.pauseReason(); reason != "" {
		u.setStatus(reason, false)
		return
	}
	u.setStatus("Waiting to bake…", false)
	u.pending = now.Add(300 * time.Millisecond)
}

func (u *ui) setStatus(text string, failed bool) { u.status, u.failed = text, failed }

// startBake cancels the running bake and starts one for the current state.
func (u *ui) startBake(stopAfter int) {
	u.invalidate()
	u.recipeError = ""
	for _, c := range u.cards {
		if c.enabled.Value && !c.op.Supported {
			u.recipeError = c.op.Name + " is unsupported / 未実装 — remove it before baking."
			u.setStatus(u.recipeError, true)
			return
		}
	}
	steps, err := snapshot(u.recipe())
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}
	req := engine.BakeRequest{Recipe: steps, InputEncoding: u.encoding, PreviewBytes: u.previewBytes, StopAfter: stopAfter}
	if u.file != nil {
		req.Source = engine.Source{Kind: "file", ID: u.file.id}
	} else {
		req.Source = engine.Source{Kind: "text", Text: u.input.Text()}
	}
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	gen, reg, temp := u.gen, u.reg, u.temp
	u.setStatus("Baking…", false)
	go func() {
		defer engine.ReleaseMemory() // after the result is handed over
		out, err := bake(ctx, reg, temp, req)
		u.post(func() {
			switch {
			case gen != u.gen:
				_ = temp.Remove(out.id)
			case err != nil:
				u.outputError = err.Error()
				u.setStatus(err.Error(), true)
			default:
				u.showOutput(out)
				done := "Baked"
				if stopAfter > 0 {
					done = "Stepped"
				}
				if reason := u.pauseReason(); reason != "" {
					done += " · " + reason
				}
				u.setStatus(done, false)
			}
		})
	}()
}

// isHTML reports whether the last step that ran produces HTML.
func (u *ui) isHTML(stoppedAt int) bool {
	ran := u.cards
	if stoppedAt > 0 && stoppedAt <= len(ran) {
		ran = ran[:stoppedAt]
	}
	for i := len(ran) - 1; i >= 0; i-- {
		if ran[i].enabled.Value {
			return strings.EqualFold(ran[i].op.OutputType, "html")
		}
	}
	return false
}

func (u *ui) showOutput(out output) {
	if u.out != nil {
		_ = u.temp.Remove(u.out.id)
	}
	u.out, u.outputError, u.html, u.blocks = &out, "", "", nil
	shown := out.preview[:min(len(out.preview), textLimit)]
	u.output.SetText(strings.ToValidUTF8(string(shown), "\uFFFD"))
	u.outputHex.SetText(hexDump(out.preview, out.size, hexLimit))
	u.output.ClearHistory()
	u.outputHex.ClearHistory()
	u.notice = ""
	if out.size > int64(len(shown)) {
		u.notice = fmt.Sprintf("text view shows the first %s — save for full data", formatBytes(int64(len(shown))))
	}
	u.outMode = "Text"
	// chart steps declare bytes output, so SVG is recognised by content
	if !(u.isHTML(out.stopped) || bytes.HasPrefix(out.preview, []byte("<svg "))) || out.size > htmlLimit {
		return
	}
	data, err := u.readOutput(htmlLimit)
	if err != nil {
		u.outputError = err.Error()
		return
	}
	u.html, u.blocks, u.outMode, u.notice = string(data), parseHTML(string(data)), "HTML", ""
}

func (u *ui) openOutput() (*os.File, error) {
	if u.out == nil {
		return nil, errors.New("bake first — there is no output")
	}
	obj, ok := u.temp.Get(u.out.id)
	if !ok {
		return nil, errors.New("output not found")
	}
	return os.Open(obj.Path)
}

func (u *ui) readOutput(limit int64) ([]byte, error) {
	f, err := u.openOutput()
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if u.out.size > limit {
		return nil, fmt.Errorf("output exceeds %s — use Save", formatBytes(limit))
	}
	return io.ReadAll(f)
}

func (u *ui) copyOutput(gtx layout.Context) {
	data, err := u.readOutput(clipLimit)
	if err != nil {
		u.setStatus("Copy failed: "+err.Error(), true)
		return
	}
	text := strings.ToValidUTF8(string(data), "\uFFFD")
	gtx.Execute(clipboard.WriteCmd{Type: "application/text", Data: io.NopCloser(strings.NewReader(text))})
	u.setStatus("Output copied", false)
}

func (u *ui) saveOutput() {
	f, err := u.openOutput()
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}
	dialog := u.dialogs
	go func() {
		defer f.Close()
		w, err := dialog.CreateFile("cyberchefgo-output.bin")
		if err == nil {
			_, err = io.Copy(w, f)
			if closeErr := w.Close(); err == nil {
				err = closeErr
			}
		}
		u.post(func() {
			switch {
			case errors.Is(err, explorer.ErrUserDecline):
			case err != nil:
				u.setStatus("Save failed: "+err.Error(), true)
			default:
				u.setStatus("Output saved", false)
			}
		})
	}()
}

// outputToInput hands the output object over to the input.
func (u *ui) outputToInput(now time.Time) {
	f, err := u.openOutput()
	if err != nil {
		u.setStatus(err.Error(), true)
		return
	}
	defer f.Close()
	head := make([]byte, hexLimit)
	n, _ := io.ReadFull(f, head)
	in := &fileInput{id: u.out.id, name: "cyberchefgo-output.bin", size: u.out.size, head: head[:n]}
	u.out = nil // the input owns the object now
	u.setFile(in)
	u.schedule(now)
}

// store copies r into the temp store, refusing anything over the upload limit.
func store(temp *engine.TempStore, name string, r io.Reader) (*fileInput, error) {
	f, obj, err := temp.Create("upload", name)
	if err != nil {
		return nil, err
	}
	n, err := io.Copy(f, io.LimitReader(r, engine.MaxUpload+1))
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err == nil && n > engine.MaxUpload {
		err = fmt.Errorf("file exceeds the %s limit", formatBytes(engine.MaxUpload))
	}
	if err != nil {
		_ = temp.Remove(obj.ID)
		return nil, err
	}
	temp.UpdateSize(obj.ID, n)
	temp.Keep(obj.ID)
	in := &fileInput{id: obj.ID, name: name, size: n}
	if saved, err := os.Open(obj.Path); err == nil {
		head := make([]byte, hexLimit)
		got, _ := io.ReadFull(saved, head)
		in.head = head[:got]
		if _, err := saved.Seek(0, io.SeekStart); err == nil {
			in.img = decodeImage(saved, maxImagePixels)
		}
		_ = saved.Close()
	}
	return in, nil
}

const (
	maxImagePixels = 16 << 20
	// shortcut: larger sides can exceed the GPU's texture size, which makes Gio
	// panic; downscale instead if such images need a preview.
	maxImageSide = 8192
)

// decodeImage returns nil for non-images and refuses huge dimensions before allocating.
func decodeImage(r io.ReadSeeker, maxPixels int) image.Image {
	cfg, _, err := image.DecodeConfig(r)
	if err != nil || cfg.Width > maxImageSide || cfg.Height > maxImageSide || cfg.Width*cfg.Height > maxPixels {
		return nil
	}
	if _, err := r.Seek(0, io.SeekStart); err != nil {
		return nil
	}
	img, _, err := image.Decode(r)
	if err != nil {
		return nil
	}
	return img
}

func (u *ui) removeFile() {
	if u.file != nil {
		_ = u.temp.Remove(u.file.id)
		u.file = nil
		u.imageOf, u.imageOp = nil, paint.ImageOp{} // the decoded picture can be 64 MB
	}
}

func (u *ui) setFile(in *fileInput) {
	u.removeFile()
	u.file, u.inputError = in, ""
	u.input.SetText("")
	u.input.ClearHistory() // it would hold the text that moved to the file
	u.input.ReadOnly = true
}

func (u *ui) clearInput() {
	u.fileGen++
	u.removeFile()
	u.inputError = ""
	u.input.ReadOnly = false
	u.input.SetText("")
}

// load opens a file in the background; open returns the reader and its name.
func (u *ui) load(open func() (io.ReadCloser, string, error)) {
	u.fileGen++
	gen, temp := u.fileGen, u.temp
	go func() {
		var in *fileInput
		r, name, err := open()
		if err == nil {
			in, err = store(temp, name, r)
			_ = r.Close()
		}
		u.post(func() {
			switch {
			case errors.Is(err, explorer.ErrUserDecline):
			case gen != u.fileGen:
				if in != nil {
					_ = temp.Remove(in.id)
				}
			case err != nil:
				u.inputError = "Load failed: " + err.Error()
				u.setStatus(u.inputError, true)
			default:
				u.setFile(in)
				u.schedule(time.Now())
			}
		})
	}()
}

func (u *ui) openDialog() {
	dialog := u.dialogs
	u.load(func() (io.ReadCloser, string, error) {
		r, err := dialog.ChooseFile()
		if err != nil {
			return nil, "", err
		}
		name := "input.bin"
		if f, ok := r.(interface{ Name() string }); ok {
			name = filepath.Base(f.Name())
		}
		return r, name, nil
	})
}

func (u *ui) loadPath(path string) {
	u.load(func() (io.ReadCloser, string, error) {
		f, err := os.Open(path)
		return f, filepath.Base(path), err
	})
}

// holdLargeText moves a huge paste out of the editor, which would shape all of it.
func (u *ui) holdLargeText() {
	if u.file != nil || len(u.input.Text()) <= heldAsFile {
		return
	}
	data, err := engine.EncodeText(u.input.Text(), u.encoding)
	if err == nil {
		var in *fileInput
		if in, err = store(u.temp, "pasted-text", bytes.NewReader(data)); err == nil {
			u.setFile(in)
		}
	}
	if err != nil {
		u.inputError = err.Error()
	}
}
