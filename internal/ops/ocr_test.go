//go:build !js

package ops

import (
	"context"
	"io"
	"os"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
)

func ocrBake(input string, args ...any) (string, error) {
	res, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: input}, InputEncoding: "latin1", Recipe: []engine.Step{{ID: "Optical_Character_Recognition", Args: args}}}, NewRegistry(), nil)
	if err != nil {
		return "", err
	}
	defer res.Cleanup()
	out, err := io.ReadAll(res.Stream.Reader)
	return string(out), err
}

func TestOCRRejectsNonImages(t *testing.T) {
	if _, err := ocrBake("not an image"); err == nil || !strings.Contains(err.Error(), "Unsupported file type") {
		t.Fatalf("got %v", err)
	}
}

func TestOCRConfidence(t *testing.T) {
	tsv := "level\tp\tb\tp\tl\tw\tl\tt\tw\th\tconf\ttext\n1\t1\t0\t0\t0\t0\t0\t0\t9\t9\t-1\t\n5\t1\t1\t1\t1\t1\t0\t0\t9\t9\t90\ta\n5\t1\t1\t1\t1\t2\t0\t0\t9\t9\t80\tb\n"
	if got := ocrConfidence(tsv); got != 85 {
		t.Fatalf("confidence = %v", got)
	}
}

// Needs a real tesseract; CI installs one.
func TestOCRReadsEnglish(t *testing.T) {
	if _, err := ocrExecutable(); err != nil {
		t.Skip("tesseract is not installed")
	}
	image, err := os.ReadFile("testdata/ocr.png")
	if err != nil {
		t.Fatal(err)
	}
	// Latin-1 maps each byte to one rune, so the file survives the text source.
	runes := make([]rune, len(image))
	for i, b := range image {
		runes[i] = rune(b)
	}
	got, err := ocrBake(string(runes))
	if err != nil || !strings.HasPrefix(got, "Confidence: ") || !strings.Contains(got, "CyberChef") || !strings.Contains(got, "12345") {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestOCRDimensions(t *testing.T) {
	photo, err := os.ReadFile("testdata/ocr.png")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		data string
		w, h int
	}{
		{string(photo), 640, 160},
		{"P1\n# comment\n3 2\n", 3, 2},
		{"BM" + strings.Repeat("\x00", 12) + "\x28\x00\x00\x00\x03\x00\x00\x00\xfe\xff\xff\xff", 3, 2},
	} {
		if w, h, ok := ocrDimensions([]byte(c.data)); !ok || w != c.w || h != c.h {
			t.Errorf("%.6q: %dx%d %v, want %dx%d", c.data, w, h, ok, c.w, c.h)
		}
	}
}

// Headers that another reader could take differently are refused.
func TestOCRDimensionsRefusesAmbiguousHeaders(t *testing.T) {
	for _, data := range []string{
		"P4\n#" + strings.Repeat("x", 4089) + "\n1 1" + "00000000 ",
		"P4\n1 2", "P4\n1 2x ", "P4\n#never ends",
		"BM" + strings.Repeat("\x00", 12) + "\x0c\x00\x00\x00\x03\x00\x02\x00\x01\x00\x01\x00",
	} {
		if w, h, ok := ocrDimensions([]byte(data)); ok && w*h < ocrMaxPixels {
			t.Errorf("%.8q accepted as %dx%d", data, w, h)
		}
	}
	if w, h, ok := ocrDimensions([]byte("P4\n#" + strings.Repeat("x", 8000) + "\n5 7\n")); !ok || w != 5 || h != 7 {
		t.Errorf("long comment: %dx%d %v", w, h, ok)
	}
}
