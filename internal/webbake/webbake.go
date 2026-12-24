// Package webbake runs one bake for the browser build: the input arrives as
// bytes and the whole output is returned, so nothing is kept between calls.
package webbake

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"cyberchefgo/internal/engine"
)

const version = "0.2.0"

// Meta is the operation catalogue and limits, as JSON.
func Meta(reg *engine.Registry) []byte {
	out, _ := json.Marshal(map[string]any{
		"version":            version,
		"maxUploadBytes":     engine.MaxUpload,
		"previewBytes":       engine.DefaultPreview,
		"autoBakeInputLimit": engine.MaxAutoBakeInput,
		"operations":         reg.List(),
	})
	return out
}

type response struct {
	OK               bool   `json:"ok"`
	Error            string `json:"error,omitempty"`
	Size             int64  `json:"size"`
	Preview          string `json:"preview"`
	PreviewTruncated bool   `json:"previewTruncated"`
	InputSize        int64  `json:"inputSize"`
	DurationMs       int64  `json:"durationMs"`
	StoppedAt        int    `json:"stoppedAt"`
}

// Bake runs a BakeRequest. file is the input when the source kind is "file".
// Partial output is returned too, for breakpoints and operation errors.
func Bake(reg *engine.Registry, temp *engine.TempStore, request, file []byte) (respJSON, output []byte) {
	var resp response
	finish := func(err error) ([]byte, []byte) {
		if err != nil {
			if resp.Error != "" {
				resp.Error += "; "
			}
			resp.Error += err.Error()
		}
		resp.OK = resp.Error == ""
		out, _ := json.Marshal(resp)
		return out, output
	}

	var req engine.BakeRequest
	if err := json.Unmarshal(request, &req); err != nil {
		return finish(err)
	}
	if req.PreviewBytes <= 0 || req.PreviewBytes > engine.MaxPreview {
		req.PreviewBytes = engine.DefaultPreview
	}
	if req.Source.Kind == "file" {
		f, obj, err := temp.Create("upload", "input")
		if err != nil {
			return finish(err)
		}
		defer temp.Remove(obj.ID)
		_, err = f.Write(file)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			return finish(err)
		}
		temp.UpdateSize(obj.ID, int64(len(file)))
		req.Source.ID = obj.ID
	}

	ctx, cancel := context.WithTimeout(context.Background(), engine.MaxBakeDuration)
	defer cancel()
	started := time.Now()
	result, execErr := engine.Execute(ctx, req, reg, temp)
	defer result.Cleanup()
	if result != nil {
		resp.InputSize, resp.StoppedAt = result.InputSize, result.StoppedAt
	}
	if execErr != nil {
		resp.Error = execErr.Error()
	}
	var spoolErr error
	if result != nil && result.Stream != nil {
		var spooled *engine.SpooledOutput
		if spooled, spoolErr = engine.Spool(ctx, result.Stream, temp, req.PreviewBytes); spoolErr == nil {
			defer temp.Remove(spooled.Object.ID)
			resp.Size, resp.Preview, resp.PreviewTruncated = spooled.Size, string(spooled.Preview), spooled.PreviewTrunc
			output, spoolErr = os.ReadFile(spooled.Object.Path)
		}
	}
	resp.DurationMs = time.Since(started).Milliseconds()
	return finish(spoolErr)
}
