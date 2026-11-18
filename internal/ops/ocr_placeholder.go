package ops

import (
	"context"
	"fmt"

	"cyberchefgo/internal/engine"
)

// registerOCRPlaceholder reserves the slot for Optical Character Recognition.
// It keeps the official name, category and ingredients so recipes load, but it
// is deliberately unsupported: real OCR needs a trained model (Tesseract-sized
// data) that does not fit CyberChefGO's small, dependency-free design.
// shortcut: placeholder only, replace the Runner if a compact OCR engine is added.
func registerOCRPlaceholder(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Optical_Character_Recognition", Name: "Optical Character Recognition", Category: "Multimedia",
		Description: "Not available in CyberChefGO. OCR needs a trained recognition model, which is too large for this dependency-free, low-memory build. The slot is kept so official recipes still load.",
		Supported:   false, InputType: "bytes", OutputType: "bytes", Mode: "none",
		Ingredients: []engine.Ingredient{
			{Name: "Show confidence", Type: "boolean", Value: true},
			{Name: "OCR Engine Mode", Type: "option", Value: "LSTM only", Options: []string{"Tesseract only", "LSTM only", "Tesseract/LSTM Combined"}},
		},
		Runner: func(_ context.Context, _ []any, _ *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return nil, fmt.Errorf("%w: Optical Character Recognition needs a trained OCR model and is not available in this build", engine.ErrUnsupported)
		},
	})
}
