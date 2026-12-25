package main

import (
	"fmt"

	"gioui.org/layout"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

type ioPane struct {
	input, output, inputHex, outputHex widget.Editor

	encoding     string
	previewBytes int
	wrap         widget.Bool

	file       *fileInput
	fileGen    int
	inputError string
	imageOf    *fileInput
	imageOp    paint.ImageOp

	out         *output
	outMode     string
	outputError string
	notice      string
	html        string
	blocks      []block
	htmlList    widget.List

	inHex     bool
	hexSource string // what inputHex currently shows

	openBtn, clearInputBtn, inText, inHexBtn widget.Clickable
	saveOut, copyOut, toInput, maxBtn        widget.Clickable
	outText, outHex, outHTML, htmlWindow     widget.Clickable
	maximized                                bool
	inScrollX, outScrollX                    widget.List
}

func (u *ui) initIO() {
	u.encoding, u.previewBytes, u.outMode = "utf-8", 256<<10, "Text"
	u.wrap.Value = true
	u.output.ReadOnly, u.inputHex.ReadOnly, u.outputHex.ReadOnly = true, true, true
	u.htmlList.Axis = layout.Vertical
}

func (u *ui) updateIO(gtx C) (dirty bool) {
	if changed(gtx, &u.input) {
		u.fileGen++ // typing wins over a file that is still loading
		u.holdLargeText()
		dirty = true
	}
	changed(gtx, &u.output)
	changed(gtx, &u.inputHex)
	changed(gtx, &u.outputHex)
	if u.openBtn.Clicked(gtx) {
		u.openDialog()
	}
	if u.clearInputBtn.Clicked(gtx) {
		u.clearInput()
		dirty = true
	}
	if u.inText.Clicked(gtx) {
		u.inHex = false
	}
	if u.inHexBtn.Clicked(gtx) {
		u.inHex = true
	}
	if u.saveOut.Clicked(gtx) {
		u.saveOutput()
	}
	if u.copyOut.Clicked(gtx) {
		u.copyOutput(gtx)
	}
	if u.toInput.Clicked(gtx) {
		u.outputToInput(gtx.Now)
	}
	if u.maxBtn.Clicked(gtx) {
		u.maximized = !u.maximized
	}
	if u.outText.Clicked(gtx) {
		u.outMode = "Text"
	}
	if u.outHex.Clicked(gtx) {
		u.outMode = "Hex"
	}
	if u.outHTML.Clicked(gtx) {
		u.outMode = "HTML"
	}
	if u.htmlWindow.Clicked(gtx) && u.html != "" {
		th := newTheme()
		u.colors.apply(th)
		go showHTML(th, u.colors, u.html)
	}
	return dirty
}

func (u *ui) refreshInputHex() {
	var key string
	if u.file != nil {
		key = "file " + u.file.id
	} else {
		key = "text " + u.encoding + " " + u.input.Text()
	}
	if key == u.hexSource {
		return
	}
	u.hexSource = key
	if u.file != nil {
		u.inputHex.SetText(hexDump(u.file.head, u.file.size, hexLimit))
		u.inputHex.ClearHistory()
		return
	}
	data := []byte(u.input.Text())
	if u.encoding != "utf-8" {
		data = data[:0]
		for _, r := range u.input.Text() {
			data = append(data, byte(r))
		}
	}
	text := hexDump(data, int64(len(data)), hexLimit)
	if text == "" {
		text = "(empty)"
	}
	u.inputHex.SetText(text)
	u.inputHex.ClearHistory()
}

func (u *ui) ioLayout(gtx C) D {
	size := gtx.Constraints.Max
	inputHeight := min(gtx.Dp(unit.Dp(u.settings.InputHeight)), size.Y-gtx.Dp(120))
	return column(gtx,
		layout.Rigid(func(gtx C) D {
			gtx.Constraints = layout.Exact(size)
			gtx.Constraints.Max.Y, gtx.Constraints.Min.Y = inputHeight, inputHeight
			return u.inputLayout(gtx)
		}),
		layout.Rigid(u.splitter(&u.ioSplit, false)),
		layout.Flexed(1, u.outputLayout),
	)
}

func (u *ui) statusBar(left, right string) layout.Widget {
	return func(gtx C) D {
		return boxed(full(gtx), u.colors.header, pad(4, func(gtx C) D {
			l := u.label(left, u.colors.muted, 11)
			l.MaxLines = 1
			return row(gtx, layout.Flexed(1, l.Layout), layout.Rigid(u.label(right, u.colors.muted, 11).Layout))
		}))
	}
}

func (u *ui) inputLayout(gtx C) D {
	text := u.colors.text
	header := u.header("Input",
		u.tipped(&u.openBtn, "Open a file (Ctrl+O)", u.flat(&u.openBtn, "Open", text)), u.flat(&u.clearInputBtn, "Clear", text),
		u.toggle(&u.inText, "Text", !u.inHex), u.toggle(&u.inHexBtn, "Hex", u.inHex))
	size := formatBytes(u.inputSize())
	if u.file != nil {
		size += " · " + u.file.name
	}
	encoding := map[string]string{"utf-8": "UTF-8", "latin1": "Latin-1", "raw": "Raw bytes"}[u.encoding]
	children := []layout.FlexChild{layout.Rigid(header)}
	if u.file != nil && u.file.img != nil {
		if u.imageOf != u.file {
			u.imageOf, u.imageOp = u.file, paint.NewImageOp(u.file.img)
		}
		children = append(children, layout.Rigid(func(gtx C) D {
			gtx.Constraints.Max.Y /= 2
			gtx.Constraints.Min.Y = 0
			return pad(8, widget.Image{Src: u.imageOp, Fit: widget.ScaleDown}.Layout)(gtx)
		}))
	}
	children = append(children, layout.Flexed(1, func(gtx C) D {
		if u.inHex {
			u.refreshInputHex()
			return u.area(&u.inputHex, "", nil)(gtx)
		}
		hint := "Type or paste input here… (or drop a file)"
		if u.file != nil {
			hint = "File loaded: " + u.file.name
		}
		return u.area(&u.input, hint, &u.inScrollX)(gtx)
	}))
	if u.inputError != "" {
		children = append(children, layout.Rigid(pad(4, u.label(u.inputError, u.colors.err, 12).Layout)))
	}
	children = append(children, layout.Rigid(u.statusBar(size, encoding)))
	return column(gtx, children...)
}

func (u *ui) outputLayout(gtx C) D {
	text := u.colors.text
	maximize := "Max"
	if u.maximized {
		maximize = "Restore"
	}
	tools := []layout.Widget{
		u.tipped(&u.saveOut, "Save the full output (Ctrl+S)", u.flat(&u.saveOut, "Save", text)), u.flat(&u.copyOut, "Copy", text),
		u.tipped(&u.toInput, "Use the output as the next input", u.flat(&u.toInput, "To input", text)), u.flat(&u.maxBtn, maximize, text),
		u.toggle(&u.outText, "Text", u.outMode == "Text"), u.toggle(&u.outHex, "Hex", u.outMode == "Hex"),
	}
	if u.html != "" {
		tools = append(tools, u.toggle(&u.outHTML, "HTML", u.outMode == "HTML"))
	}
	size := "0 B · 0 ms"
	if u.out != nil {
		size = fmt.Sprintf("%s · %d ms", formatBytes(u.out.size), u.out.took.Milliseconds())
	}
	children := []layout.FlexChild{
		layout.Rigid(u.header("Output", tools...)),
		layout.Flexed(1, func(gtx C) D {
			switch u.outMode {
			case "Hex":
				return u.area(&u.outputHex, "", nil)(gtx)
			case "HTML":
				return u.htmlLayout(gtx)
			}
			return u.area(&u.output, "Output appears here", &u.outScrollX)(gtx)
		}),
	}
	if u.notice != "" && u.outMode != "HTML" {
		children = append(children, layout.Rigid(pad(4, u.label(u.notice, u.colors.muted, 12).Layout)))
	}
	if u.outputError != "" {
		children = append(children, layout.Rigid(pad(4, u.label(u.outputError, u.colors.err, 12).Layout)))
	}
	children = append(children, layout.Rigid(u.statusBar(size, "Raw Bytes")))
	return column(gtx, children...)
}

func (u *ui) htmlLayout(gtx C) D {
	gtx.Constraints.Min = gtx.Constraints.Max
	return column(gtx,
		layout.Rigid(pad(4, func(gtx C) D {
			return row(gtx,
				layout.Rigid(u.flat(&u.htmlWindow, "Open in window", u.colors.accent)),
			)
		})),
		layout.Flexed(1, pad(8, func(gtx C) D {
			height := gtx.Constraints.Max.Y
			return material.List(u.th, &u.htmlList).Layout(gtx, len(u.blocks), func(gtx C, i int) D {
				gtx.Constraints.Max.Y = height // charts fit the pane
				return layoutBlock(gtx, u.th, u.blocks[i])
			})
		})),
	)
}
