package ops

import (
	"archive/zip"
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/xml"
	"image"
	"image/color"
	"image/png"
	"io"
	"strings"
	"testing"
)

func multimediaRunTest(t *testing.T, id string, args []any, input []byte) []byte {
	t.Helper()
	reg := engine.NewRegistry()
	registerMultimedia(reg)
	s, err := reg.GetMust(id).Runner(context.Background(), args, engine.FromBytes(input), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	out, err := io.ReadAll(s.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return out
}
func TestMultimediaNewImageOperations(t *testing.T) {
	img := image.NewNRGBA(image.Rect(0, 0, 3, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			img.SetNRGBA(x, y, color.NRGBA{255, 255, 255, 255})
		}
	}
	img.SetNRGBA(1, 1, color.NRGBA{10, 20, 30, 255})
	var in bytes.Buffer
	_ = png.Encode(&in, img)
	cropped := multimediaRunTest(t, "Crop_Image", []any{0, 0, 1, 1, true, 0.02, true, false, 0}, in.Bytes())
	c, _, err := image.Decode(bytes.NewReader(cropped))
	if err != nil || c.Bounds().Dx() != 1 || c.Bounds().Dy() != 1 {
		t.Fatalf("crop %v %v", c, err)
	}
	if p := color.NRGBAModel.Convert(c.At(0, 0)).(color.NRGBA); p != (color.NRGBA{10, 20, 30, 255}) {
		t.Fatal(p)
	}
	bmp := multimediaRunTest(t, "Convert_Image_Format", []any{"BMP"}, in.Bytes())
	if string(bmp[:2]) != "BM" || binary.LittleEndian.Uint32(bmp[18:22]) != 3 || binary.LittleEndian.Uint32(bmp[22:26]) != 3 {
		t.Fatalf("invalid BMP header %x", bmp[:54])
	}
	if !bytes.Equal(bmp[54+12+3:54+12+6], []byte{30, 20, 10}) {
		t.Fatalf("invalid BMP pixel %x", bmp)
	}
	split := multimediaRunTest(t, "Split_Colour_Channels", nil, in.Bytes())
	z, err := zip.NewReader(bytes.NewReader(split), int64(len(split)))
	if err != nil || len(z.File) != 3 {
		t.Fatalf("zip %v", err)
	}
	r, err := z.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	red, _, err := image.Decode(r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}
	if p := color.NRGBAModel.Convert(red.At(1, 1)).(color.NRGBA); p != (color.NRGBA{10, 0, 0, 255}) {
		t.Fatal(p)
	}
	for _, tc := range []struct {
		id   string
		args []any
	}{{"Blur_Image", []any{1, "Gaussian"}}, {"Resize_Image", []any{6, 6, "Pixels", false, "Bicubic"}}, {"Add_Text_To_Image", []any{"A", "None", "None", 0, 0, 8, "Roboto", 255, 0, 0, 255}}} {
		data := multimediaRunTest(t, tc.id, tc.args, in.Bytes())
		im, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if tc.id == "Resize_Image" && im.Bounds().Dx() != 6 {
			t.Fatal(im.Bounds())
		}
		if tc.id == "Add_Text_To_Image" {
			if p := color.NRGBAModel.Convert(im.At(1, 0)).(color.NRGBA); p.R != 255 || p.G != 0 {
				t.Fatal(p)
			}
		}
	}
}
func TestMultimediaMoreCharts(t *testing.T) {
	for _, id := range []string{"Heatmap_chart", "Hex_Density_chart", "Series_chart"} {
		input := "x,y\n0,0\n1,1"
		args := []any{"Line feed", "Comma"}
		if id == "Series_chart" {
			input = "a,one,1\na,two,2"
		}
		data := multimediaRunTest(t, id, args, []byte(input))
		dec := xml.NewDecoder(bytes.NewReader(data))
		for {
			_, err := dec.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				t.Fatalf("%s: %v", id, err)
			}
		}
		shape := "<rect "
		if id == "Hex_Density_chart" {
			shape = "<polygon "
		}
		if id == "Series_chart" {
			shape = "<polyline "
		}
		if !strings.Contains(string(data), shape) {
			t.Fatalf("%s: %s", id, data)
		}
	}
}
