package main

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"strings"
	"testing"
)

func pngBytes(t *testing.T, w, h int) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewGray(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestImageLimits(t *testing.T) {
	if decodeImage(bytes.NewReader(pngBytes(t, maxImageSide+1, 1)), maxImagePixels) != nil {
		t.Error("an image wider than a texture was decoded")
	}
	// Each image fits on its own; only four of them fit the shared budget.
	tag := `<img src="data:image/png;base64,` + base64.StdEncoding.EncodeToString(pngBytes(t, 2048, 2048)) + `">`
	shown := 0
	for _, b := range parseHTML(strings.Repeat(tag, 6)) {
		if b.img != nil {
			shown++
		}
	}
	if shown != 4 {
		t.Errorf("decoded %d images, want 4", shown)
	}
}
