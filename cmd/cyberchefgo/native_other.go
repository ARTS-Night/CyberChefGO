//go:build !windows

package main

import (
	"gioui.org/app"
	"gioui.org/io/event"
)

func (u *ui) nativeEvent(event.Event) {}

func darkTitle(*app.Window, bool) {}
