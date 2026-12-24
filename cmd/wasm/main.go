//go:build js && wasm

// Command wasm is the engine compiled for the browser; web/worker/worker.js
// calls the two functions it registers.
package main

import (
	"log"
	"syscall/js"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
	"cyberchefgo/internal/webbake"
)

func main() {
	temp, err := engine.NewTempStore()
	if err != nil {
		log.Fatal(err)
	}
	reg := ops.NewRegistry()
	js.Global().Set("cyberchefMeta", js.FuncOf(func(js.Value, []js.Value) any {
		return string(webbake.Meta(reg))
	}))
	// cyberchefBake(requestJSON, fileBytes|null, done(responseJSON, outputBytes))
	js.Global().Set("cyberchefBake", js.FuncOf(func(_ js.Value, args []js.Value) any {
		request, done := []byte(args[0].String()), args[2]
		var file []byte
		if !args[1].IsNull() {
			file = make([]byte, args[1].Length())
			js.CopyBytesToGo(file, args[1])
		}
		// A goroutine, so operations that wait on the browser can finish.
		go func() {
			response, output := webbake.Bake(reg, temp, request, file)
			array := js.Global().Get("Uint8Array").New(len(output))
			js.CopyBytesToJS(array, output)
			done.Invoke(string(response), array)
		}()
		return nil
	}))
	select {}
}
