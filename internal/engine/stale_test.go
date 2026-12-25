package engine

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestRemoveStale(t *testing.T) {
	root := t.TempDir()
	old := time.Now().Add(-48 * time.Hour)
	for name, age := range map[string]time.Time{"cyberchefgo-123": old, "cyberchefgo-ocr-9": old, "cyberchefgo-456": time.Now(), "cyberchefgo-7": time.Unix(0, 0), "cyberchefgo-backup": old, "other-1": old} {
		dir := filepath.Join(root, name)
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(dir, age, age); err != nil {
			t.Fatal(err)
		}
	}
	removeStale(root, time.Now())
	for name, want := range map[string]bool{"cyberchefgo-123": false, "cyberchefgo-ocr-9": false, "cyberchefgo-456": true, "cyberchefgo-7": true, "cyberchefgo-backup": true, "other-1": true} {
		_, err := os.Stat(filepath.Join(root, name))
		if kept := err == nil; kept != want {
			t.Errorf("%s: kept = %v, want %v", name, kept, want)
		}
	}
}
