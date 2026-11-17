//go:build !windows

package main

func openBrowser(url string) {
	// On non-Windows platforms the URL is printed by main(); no external
	// command is executed.
}
