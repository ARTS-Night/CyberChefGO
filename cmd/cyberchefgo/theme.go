package main

import (
	"image/color"

	"gioui.org/widget/material"
)

// palette holds every theme colour; the values follow the web UI's two themes.
type palette struct {
	text, muted, pane, header, line, banner, accent, opBg, opText, bake, button, err color.NRGBA
}

var (
	darkColors = palette{
		text: rgb(0xe5ebef), muted: rgb(0xb4c1cb), pane: rgb(0x181d22), header: rgb(0x20252a),
		line: rgb(0x39434c), banner: rgb(0x202c29), accent: rgb(0x87c8fa), opBg: rgb(0x263d4c),
		opText: rgb(0xc4e4fa), bake: rgb(0x28643e), button: rgb(0x34414b), err: rgb(0xffb4ad),
	}
	lightColors = palette{
		text: rgb(0x333333), muted: rgb(0x777777), pane: rgb(0xffffff), header: rgb(0xfafafa),
		line: rgb(0xdddddd), banner: rgb(0xe0f0d8), accent: rgb(0x1680d2), opBg: rgb(0xd9edf7),
		opText: rgb(0x3179ad), bake: rgb(0x5cb85c), button: rgb(0x777777), err: rgb(0xa8261c),
	}
)

// apply sets the colours Gio's own widgets use.
func (p palette) apply(th *material.Theme) {
	th.Fg, th.Bg = p.text, p.pane
	th.ContrastBg, th.ContrastFg = p.accent, p.pane
}
