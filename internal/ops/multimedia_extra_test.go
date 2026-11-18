package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"
)

func TestMultimediaExtra(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 20, G: 40, B: 60, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{R: 100, G: 120, B: 140, A: 255})
	var buf bytes.Buffer
	_ = png.Encode(&buf, src)
	reg := engine.NewRegistry()
	registerMultimedia(reg)
	cases := []struct {
		id    string
		args  []any
		w, h  int
		pixel color.NRGBA
	}{
		{"Resize_Image", []any{4, 2, "Pixels", false, "Nearest Neighbour"}, 4, 2, color.NRGBA{20, 40, 60, 255}},
		{"Contain_Image", []any{2, 2, "Center", "Middle", "Nearest Neighbour", false}, 2, 2, color.NRGBA{20, 40, 60, 255}},
		{"Cover_Image", []any{1, 1, "Center", "Middle", "Nearest Neighbour"}, 1, 1, color.NRGBA{20, 40, 60, 255}},
		{"Crop_Image", []any{1, 0, 1, 1}, 1, 1, color.NRGBA{100, 120, 140, 255}},
		{"Rotate_Image", []any{90}, 1, 2, color.NRGBA{100, 120, 140, 255}},
		{"Dither_Image", nil, 2, 1, color.NRGBA{21, 41, 61, 255}},
		{"Normalise_Image", nil, 2, 1, color.NRGBA{0, 0, 0, 255}},
		{"Image_Brightness_/_Contrast", []any{0, 0}, 2, 1, color.NRGBA{20, 40, 60, 255}},
		{"Image_Hue/Saturation/Lightness", nil, 2, 1, color.NRGBA{20, 40, 60, 255}},
		{"Blur_Image", []any{1, "Fast"}, 2, 1, color.NRGBA{60, 80, 100, 255}},
		{"Sharpen_Image", []any{1, 0, 10}, 2, 1, color.NRGBA{20, 40, 60, 255}},
		{"Convert_Image_Format", []any{"PNG"}, 2, 1, color.NRGBA{20, 40, 60, 255}},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			op := reg.GetMust(tc.id)
			s, err := op.Runner(context.Background(), tc.args, engine.FromBytes(buf.Bytes()), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			data, err := io.ReadAll(s.Reader)
			if err != nil {
				t.Fatal(err)
			}
			im, _, err := image.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatal(err)
			}
			if im.Bounds().Dx() != tc.w || im.Bounds().Dy() != tc.h {
				t.Fatalf("dimensions %v", im.Bounds())
			}
			p := color.NRGBAModel.Convert(im.At(0, 0)).(color.NRGBA)
			if p != tc.pixel {
				t.Fatalf("got %v want %v", p, tc.pixel)
			}
		})
	}
}

func TestMultimediaScatter(t *testing.T) {
	reg := engine.NewRegistry()
	registerMultimedia(reg)
	op := reg.GetMust("Scatter_chart")
	s, err := op.Runner(context.Background(), []any{"Line feed", "Comma", true}, engine.FromBytes([]byte("x,y\n0,0\n1,1")), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	data, err := io.ReadAll(s.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(data, []byte(`cx="60.000" cy="420.000"`)) || !bytes.Contains(data, []byte(`cx="620.000" cy="20.000"`)) {
		t.Fatalf("unexpected plot %s", data)
	}
}
