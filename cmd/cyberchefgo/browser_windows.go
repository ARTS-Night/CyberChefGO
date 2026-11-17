//go:build windows

package main

import "os/exec"

func openBrowser(url string) {
	// Use the shell handler so the user's default browser is used.
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}
