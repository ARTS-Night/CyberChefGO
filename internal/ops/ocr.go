package ops

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"slices"
	"strings"

	"cyberchefgo/internal/engine"
)

// ocrModes are upstream's "OCR Engine Mode" choices, in Tesseract's --oem order.
var ocrModes = []string{"Tesseract only", "LSTM only", "Tesseract/LSTM Combined"}

const ocrInputLimit = 32 << 20

func ocrImageType(b []byte) bool {
	for _, magic := range []string{"\x89PNG\r\n\x1a\n", "\xff\xd8\xff", "BM", "P1", "P4"} {
		if bytes.HasPrefix(b, []byte(magic)) {
			return true
		}
	}
	return false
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
