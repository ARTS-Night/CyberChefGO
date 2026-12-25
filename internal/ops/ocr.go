package ops

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"slices"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

// ocrModes are upstream's "OCR Engine Mode" choices, in Tesseract's --oem order.
var ocrModes = []string{"Tesseract only", "LSTM only", "Tesseract/LSTM Combined"}

const (
	ocrInputLimit = 32 << 20
	ocrMaxPixels  = 40_000_000 // an A4 page scanned at 600 dpi is about 35 million
)

func ocrImageType(b []byte) bool {
	for _, magic := range []string{"\x89PNG\r\n\x1a\n", "\xff\xd8\xff", "BM", "P1", "P4"} {
		if bytes.HasPrefix(b, []byte(magic)) {
			return true
		}
	}
	return false
}

// ocrDimensions reads the size an image declares. Tesseract allocates it from
// the header, so a tiny file could otherwise ask for gigabytes.
func ocrDimensions(b []byte) (w, h int, ok bool) {
	switch {
	case bytes.HasPrefix(b, []byte("BM")):
		if len(b) < 26 {
			return 0, 0, false
		}
		if binary.LittleEndian.Uint32(b[14:]) == 12 { // the old OS/2 header
			return int(binary.LittleEndian.Uint16(b[18:])), int(binary.LittleEndian.Uint16(b[20:])), true
		}
		w, h = int(int32(binary.LittleEndian.Uint32(b[18:]))), int(int32(binary.LittleEndian.Uint32(b[22:])))
		return w, max(h, -h), true // a negative height means top-down
	case bytes.HasPrefix(b, []byte("P1")), bytes.HasPrefix(b, []byte("P4")):
		var fields []string
		for _, line := range strings.SplitN(string(b[2:min(len(b), 4096)]), "\n", 64) {
			line, _, _ = strings.Cut(line, "#")
			if fields = append(fields, strings.Fields(line)...); len(fields) >= 2 {
				w, errW := strconv.Atoi(fields[0])
				h, errH := strconv.Atoi(fields[1])
				return w, h, errW == nil && errH == nil
			}
		}
		return 0, 0, false
	default:
		cfg, _, err := image.DecodeConfig(bytes.NewReader(b))
		return cfg.Width, cfg.Height, err == nil
	}
}

// registerOCR mirrors upstream, which runs Tesseract with English data. Here the
// desktop and server builds call an installed tesseract, and the web page runs
// tesseract.js (see ocr_exec.go and ocr_js.go).
func registerOCR(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Optical_Character_Recognition", Name: "Optical Character Recognition", Category: "Multimedia",
		Description: "Reads English text from a png, jpg, bmp or pbm image with Tesseract. " + ocrNeeds,
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Show confidence", Type: "boolean", Value: true},
			{Name: "OCR Engine Mode", Type: "option", Value: "LSTM only", Options: ocrModes},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			data, err := io.ReadAll(io.LimitReader(engine.CtxReader{Ctx: ctx, R: in.Reader}, ocrInputLimit+1))
			if err != nil {
				return nil, err
			}
			if len(data) > ocrInputLimit {
				return nil, fmt.Errorf("%w: OCR input exceeds %d bytes", engine.ErrLimitExceeded, ocrInputLimit)
			}
			if !ocrImageType(data) {
				return nil, fmt.Errorf("Unsupported file type (supported: jpg,png,pbm,bmp) or no file provided")
			}
			if w, h, ok := ocrDimensions(data); !ok || w <= 0 || h <= 0 || w > ocrMaxPixels/h {
				return nil, fmt.Errorf("invalid image, or larger than %d pixels", ocrMaxPixels)
			}
			mode := slices.Index(ocrModes, engine.ArgString(args, 1, "LSTM only"))
			if mode < 0 {
				return nil, fmt.Errorf("unknown OCR Engine Mode")
			}
			text, confidence, err := ocrRecognize(ctx, data, mode)
			if err != nil {
				return nil, fmt.Errorf("Error performing OCR on image. (%w)", err)
			}
			if engine.ArgBool(args, 0, true) {
				text = fmt.Sprintf("Confidence: %.0f%%\n\n%s", confidence, strings.TrimLeft(text, "\n"))
			}
			return engine.FromString(text), nil
		},
	})
}
