package main

import (
	"path/filepath"
	"testing"
)

func TestDroppedPath(t *testing.T) {
	for _, c := range []struct {
		list    string
		windows bool
		want    string
	}{
		{"# comment\r\nhttps://example.com/z\r\nfile:///tmp/a%20b.txt\r\n", false, "/tmp/a b.txt"},
		{"file://elsewhere/y\r\nfile://localhost/x\r\n", false, "/x"},
		{"file://me/%E6%97%A5\n", false, "/日"},
		{"file:///C:/a%20b.txt\r\n", true, "C:/a b.txt"},
		{"file://server/share/f\r\n", true, "//server/share/f"},
		{"", false, ""},
	} {
		want := c.want
		if c.windows {
			want = filepath.FromSlash(want)
		}
		if got := droppedPath(c.list, "me", c.windows); got != want {
			t.Errorf("droppedPath(%q, windows=%v) = %q, want %q", c.list, c.windows, got, want)
		}
	}
}
