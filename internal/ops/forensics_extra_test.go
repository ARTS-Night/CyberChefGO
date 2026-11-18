package ops_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
)

func TestForensicsExtra(t *testing.T) {
	im := image.NewNRGBA(image.Rect(0, 0, 8, 1))
	for x := 0; x < 8; x++ {
		im.SetNRGBA(x, 0, color.NRGBA{R: byte((0xA5 >> (7 - x)) & 1), G: 2, B: 3, A: 255})
	}
	var buf bytes.Buffer
	if e := png.Encode(&buf, im); e != nil {
		t.Fatal(e)
	}
	input := buf.String()
	got, _, _, e := bake(t, input, step("Extract_LSB"))
	if e != nil || got != string([]byte{0xA5}) {
		t.Fatalf("LSB %x %v", got, e)
	}
	got, _, _, e = bake(t, input, step("Extract_RGBA", ",", false))
	if e != nil || !strings.HasPrefix(got, "1,2,3,0,2,3") {
		t.Fatalf("RGBA %q %v", got, e)
	}
	got, _, _, e = bake(t, input, step("Detect_File_Type"))
	if e != nil || !strings.Contains(got, "Portable Network Graphics image") {
		t.Fatalf("file type %q %v", got, e)
	}
	got, _, _, e = bake(t, "unrecognised", step("Detect_File_Type"))
	if e != nil || !strings.HasPrefix(got, "Unknown file type.") {
		t.Fatalf("unknown file type %q %v", got, e)
	}
}
