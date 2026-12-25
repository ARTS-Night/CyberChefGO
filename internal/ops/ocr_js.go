package ops

import (
	"context"
	"errors"
	"syscall/js"
)

const ocrNeeds = "Runs in this browser; the first use downloads about 16 MB from this site."

// ocrRecognize hands the image to cyberchefOCR in web/worker/worker.js, which
// runs Tesseract.js. mode is Tesseract's engine mode number.
func ocrRecognize(ctx context.Context, data []byte, mode int) (string, float64, error) {
	recognize := js.Global().Get("cyberchefOCR")
	if recognize.Type() != js.TypeFunction {
		return "", 0, errors.New("OCR is not available here")
	}
	image := js.Global().Get("Uint8Array").New(len(data))
	js.CopyBytesToJS(image, data)

	type result struct {
		text       string
		confidence float64
		err        error
	}
	done := make(chan result, 1)
	resolve := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{text: args[0].Get("text").String(), confidence: args[0].Get("confidence").Float()}
		return nil
	})
	reject := js.FuncOf(func(_ js.Value, args []js.Value) any {
		done <- result{err: errors.New(js.Global().Call("String", args[0]).String())}
		return nil
	})
	recognize.Invoke(image, mode).Call("then", resolve, reject)
	select {
	case r := <-done:
		resolve.Release()
		reject.Release()
		return r.text, r.confidence, r.err
	case <-ctx.Done():
		// The promise still settles later, so the callbacks must stay alive.
		return "", 0, ctx.Err()
	}
}
