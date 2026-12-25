//go:build !js

package ops

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

const ocrNeeds = "Needs Tesseract OCR with English data installed on this computer."

func ocrExecutable() (string, error) {
	// LookPath refuses a match in the current directory.
	if path, err := exec.LookPath("tesseract"); err == nil {
		return path, nil
	}
	if runtime.GOOS == "windows" {
		// The usual installer does not add itself to PATH.
		path := filepath.Join(os.Getenv("ProgramFiles"), "Tesseract-OCR", "tesseract.exe")
		if _, err := os.Stat(path); err == nil && filepath.IsAbs(path) {
			return path, nil
		}
	}
	return "", fmt.Errorf("Tesseract is not installed. Windows: github.com/UB-Mannheim/tesseract/wiki, Debian/Ubuntu: apt install tesseract-ocr tesseract-ocr-eng")
}

func ocrRecognize(ctx context.Context, data []byte, mode int) (string, float64, error) {
	program, err := ocrExecutable()
	if err != nil {
		return "", 0, err
	}
	dir, err := os.MkdirTemp("", "cyberchefgo-ocr-")
	if err != nil {
		return "", 0, err
	}
	defer os.RemoveAll(dir)
	input, base := filepath.Join(dir, "input"), filepath.Join(dir, "output")
	if err := os.WriteFile(input, data, 0o600); err != nil {
		return "", 0, err
	}
	cmd := exec.CommandContext(ctx, program, input, base, "-l", "eng", "--oem", strconv.Itoa(mode), "txt", "tsv")
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		if ctx.Err() != nil {
			return "", 0, ctx.Err()
		}
		return "", 0, fmt.Errorf("tesseract: %v: %s", err, strings.TrimSpace(string(out)))
	}
	text, err := os.ReadFile(base + ".txt")
	if err != nil {
		return "", 0, err
	}
	table, err := os.ReadFile(base + ".tsv")
	if err != nil {
		return "", 0, err
	}
	return strings.ReplaceAll(string(text), "\r\n", "\n"), ocrConfidence(string(table)), nil
}

// ocrConfidence averages the word rows (level 5) of Tesseract's TSV output.
func ocrConfidence(tsv string) float64 {
	sum, words := 0.0, 0
	for _, line := range strings.Split(tsv, "\n") {
		f := strings.Split(strings.TrimRight(line, "\r"), "\t")
		if len(f) < 12 || f[0] != "5" {
			continue
		}
		if c, err := strconv.ParseFloat(f[10], 64); err == nil && c >= 0 {
			sum, words = sum+c, words+1
		}
	}
	if words == 0 {
		return 0
	}
	return sum / float64(words)
}
