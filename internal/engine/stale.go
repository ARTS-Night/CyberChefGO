package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// staleAfter is far longer than the heartbeat, so a running program is safe.
const staleAfter = 24 * time.Hour

// ownTempDir matches only the names os.MkdirTemp gives our directories.
var ownTempDir = regexp.MustCompile(`^cyberchefgo-(ocr-)?[0-9]+$`)

// removeStale deletes temporary directories, which hold input and output, left
// behind by a run that was killed.
func removeStale(root string, now time.Time) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return
	}
	for _, e := range entries {
		if !e.IsDir() || !ownTempDir.MatchString(e.Name()) {
			continue
		}
		// A time of zero means the file system keeps none (the browser build).
		if info, err := e.Info(); err == nil && info.ModTime().Unix() > 0 && now.Sub(info.ModTime()) > staleAfter {
			_ = os.RemoveAll(filepath.Join(root, e.Name()))
		}
	}
}
