package main

import (
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"gioui.org/io/transfer"
)

const uriList = "text/uri-list"

// updateDrop loads the first file dropped anywhere on the window.
func (u *ui) updateDrop(gtx C) {
	for {
		e, ok := gtx.Event(transfer.TargetFilter{Target: &u.root, Type: uriList})
		if !ok {
			return
		}
		data, ok := e.(transfer.DataEvent)
		if !ok {
			continue
		}
		r := data.Open()
		list, err := io.ReadAll(io.LimitReader(r, 1<<20))
		r.Close()
		host, _ := os.Hostname()
		if path := droppedPath(string(list), host, runtime.GOOS == "windows"); err == nil && path != "" {
			u.loadPath(path)
		}
	}
}

// droppedPath returns the first openable file in a text/uri-list. Another
// machine's files are only reachable on Windows, as UNC paths.
func droppedPath(list, host string, windows bool) string {
	for _, line := range strings.Split(list, "\n") {
		u, err := url.Parse(strings.TrimRight(line, "\r\x00"))
		if err != nil || u.Scheme != "file" || u.Path == "" {
			continue
		}
		local := u.Host == "" || u.Host == "localhost" || u.Host == host
		switch {
		case windows && !local:
			return filepath.FromSlash("//" + u.Host + u.Path)
		case windows:
			return filepath.FromSlash(strings.TrimPrefix(u.Path, "/"))
		case local:
			return u.Path
		}
	}
	return ""
}
