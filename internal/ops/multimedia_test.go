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

func TestMultimediaOperations(t *testing.T) {
	reg := engine.NewRegistry()
	registerMultimedia(reg)
	src := image.NewNRGBA(image.Rect(0, 0, 2, 1))
	src.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
	src.SetNRGBA(1, 0, color.NRGBA{R: 100, G: 150, B: 200, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		id    string
		args  []any
		input []byte
		want  color.NRGBA
	}{
		{"Flip_Image", nil, buf.Bytes(), color.NRGBA{R: 100, G: 150, B: 200, A: 255}},
		{"Invert_Image", nil, buf.Bytes(), color.NRGBA{R: 245, G: 235, B: 225, A: 255}},
		{"Image_Opacity", []any{50}, buf.Bytes(), color.NRGBA{R: 10, G: 20, B: 30, A: 127}},
		{"Image_Filter", nil, buf.Bytes(), color.NRGBA{R: 18, G: 18, B: 18, A: 255}},
		{"Generate_Image", []any{"RGB", 1, 1}, []byte{1, 2, 3}, color.NRGBA{R: 1, G: 2, B: 3, A: 255}},
		{"Render_Image", nil, buf.Bytes(), color.NRGBA{R: 10, G: 20, B: 30, A: 255}},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			op := reg.GetMust(tc.id)
			out, err := op.Runner(context.Background(), tc.args, engine.FromBytes(tc.input), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			b, err := io.ReadAll(out.Reader)
			if err != nil {
				t.Fatal(err)
			}
			img, _, err := image.Decode(bytes.NewReader(b))
			if err != nil {
				t.Fatal(err)
			}
			got := color.NRGBAModel.Convert(img.At(0, 0)).(color.NRGBA)
			if got != tc.want {
				t.Fatalf("got %v want %v", got, tc.want)
			}
		})
	}
}
