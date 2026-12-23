package main

import (
	"syscall"
	"unsafe"

	"gioui.org/app"
	"gioui.org/io/event"
	"golang.org/x/sys/windows"
)

const (
	wmIMEComposition = 0x010F
	gcsDeltaStart    = 0x0100
)

var (
	user32         = windows.NewLazySystemDLL("user32.dll")
	setWindowLong  = user32.NewProc("SetWindowLongPtrW")
	callWindowProc = user32.NewProc("CallWindowProcW")
	setWindowPos   = user32.NewProc("SetWindowPos")
	dwmSetAttr     = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")

	mainHWND, gioProc uintptr
)

// imeProc works around Gio 0.10.3 using GCS_DELTASTART as the start of the composing
// range, which makes each IME update append instead of replace. Remove once fixed upstream.
var imeProc = syscall.NewCallback(func(hwnd, msg, wParam, lParam uintptr) uintptr {
	if msg == wmIMEComposition {
		lParam &^= gcsDeltaStart
	}
	r, _, _ := callWindowProc.Call(gioProc, hwnd, msg, wParam, lParam)
	return r
})

// nativeEvent installs the IME fix once the main window exists.
func (u *ui) nativeEvent(e event.Event) {
	view, ok := e.(app.Win32ViewEvent)
	if !ok || view.HWND == 0 || view.HWND == mainHWND {
		return
	}
	mainHWND = view.HWND
	index := -4 // GWLP_WNDPROC
	u.window.Run(func() {
		gioProc, _, _ = setWindowLong.Call(mainHWND, uintptr(index), imeProc)
	})
	darkTitle(u.window, !u.settings.Light)
}

// darkTitle matches the native title bar to the theme.
func darkTitle(w *app.Window, dark bool) {
	if mainHWND == 0 {
		return
	}
	var v int32
	if dark {
		v = 1
	}
	w.Run(func() {
		dwmSetAttr.Call(mainHWND, 20, uintptr(unsafe.Pointer(&v)), 4) // DWMWA_USE_IMMERSIVE_DARK_MODE
		setWindowPos.Call(mainHWND, 0, 0, 0, 0, 0, 0x37)              // redraw the frame
	})
}
