// Package server provides the local HTTP API and embedded static UI.
package server

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"cyberchefgo/internal/engine"
	"cyberchefgo/webassets"
)

const version = "0.1.0"

type Server struct {
	registry *engine.Registry
	temp     *engine.TempStore
	jobs     *jobManager
	static   fs.FS
}

func New(registry *engine.Registry, temp *engine.TempStore) *Server {
	return &Server{
		registry: registry,
		temp:     temp,
		jobs:     newJobManager(engine.MaxBakeDuration),
		static:   webassets.FS(),
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "version": version})
	})
	mux.HandleFunc("GET /api/meta", s.meta)
	mux.HandleFunc("POST /api/bake", s.bake)
	mux.HandleFunc("POST /api/upload", s.upload)
	mux.HandleFunc("GET /api/output/", s.output)
	mux.HandleFunc("DELETE /api/upload/", s.deleteUpload)
	mux.HandleFunc("GET /api/stats", s.stats)
	mux.Handle("/", s.staticHandler())
	return s.securityHeaders(s.localOnly(mux))
}

func (s *Server) meta(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"version":            version,
		"maxUploadBytes":     engine.MaxUpload,
		"previewBytes":       engine.DefaultPreview,
		"autoBakeInputLimit": engine.MaxAutoBakeInput,
		"operations":         s.registry.List(),
	})
}

type bakeResponse struct {
	OK               bool   `json:"ok"`
	Error            string `json:"error,omitempty"`
	OutputID         string `json:"outputId"`
	Size             int64  `json:"size"`
	Preview          string `json:"preview"`
	PreviewB64       string `json:"previewB64"`
	PreviewTruncated bool   `json:"previewTruncated"`
	InputSize        int64  `json:"inputSize"`
	DurationMs       int64  `json:"durationMs"`
	StoppedAt        int    `json:"stoppedAt"`
}

func (s *Server) bake(w http.ResponseWriter, r *http.Request) {
	defer engine.ReleaseMemory() // runs last, when the bake's buffers are unused
	body := http.MaxBytesReader(w, r.Body, engine.MaxJSONBody)
	defer body.Close()
	var req engine.BakeRequest
	dec := json.NewDecoder(body)
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON request")
		return
	}
	if dec.More() {
		writeError(w, http.StatusBadRequest, "extra JSON data is not allowed")
		return
	}
	if req.JobID == "" {
		req.JobID = fmt.Sprintf("anonymous-%d", atomic.AddUint64(&anonCounter, 1))
	}
	if req.PreviewBytes <= 0 || req.PreviewBytes > engine.MaxPreview {
		req.PreviewBytes = engine.DefaultPreview
	}

	ctx, done, err := s.jobs.begin(r.Context(), req.JobID)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return
		}
		writeError(w, http.StatusServiceUnavailable, "another bake is still running")
		return
	}
	defer done()

	started := time.Now()
	result, execErr := engine.Execute(ctx, req, s.registry, s.temp)
	resp := bakeResponse{OK: execErr == nil, StoppedAt: 0}
	if result != nil {
		resp.InputSize = result.InputSize
		resp.StoppedAt = result.StoppedAt
	}
	if execErr != nil {
		resp.Error = execErr.Error()
	}

	// Always spool whatever was produced, so partial output remains available
	// for breakpoints and operation errors.
	if result != nil && result.Stream != nil {
		spooled, spoolErr := engine.Spool(ctx, result.Stream, s.temp, req.PreviewBytes)
		if spoolErr != nil {
			if ctx.Err() != nil {
				return
			}
			resp.OK = false
			resp.Error = joinError(resp.Error, spoolErr.Error())
		} else {
			resp.OutputID = spooled.Object.ID
			resp.Size = spooled.Size
			resp.Preview = string(spooled.Preview)
			resp.PreviewB64 = base64.StdEncoding.EncodeToString(spooled.Preview)
			resp.PreviewTruncated = spooled.PreviewTrunc
		}
	}
	result.Cleanup()
	resp.DurationMs = time.Since(started).Milliseconds()
	writeJSON(w, http.StatusOK, resp)
}

var anonCounter uint64

func joinError(a, b string) string {
	if a == "" {
		return b
	}
	if b == "" {
		return a
	}
	return a + "; " + b
}

func (s *Server) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, engine.MaxUpload+1<<20)
	mr, err := r.MultipartReader()
	if err != nil {
		writeError(w, http.StatusBadRequest, "expected multipart upload")
		return
	}
	for {
		part, err := mr.NextPart()
		if err == io.EOF {
			break
		}
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid multipart upload")
			return
		}
		if part.FormName() != "file" {
			_ = part.Close()
			continue
		}
		f, obj, err := s.temp.Create("upload", part.FileName())
		if err != nil {
			_ = part.Close()
			writeError(w, http.StatusInternalServerError, "could not create temporary file")
			return
		}
		n, copyErr := io.Copy(f, io.LimitReader(part, engine.MaxUpload+1))
		_ = part.Close()
		_ = f.Close()
		if copyErr != nil || n > engine.MaxUpload {
			_ = s.temp.Remove(obj.ID)
			writeError(w, http.StatusRequestEntityTooLarge, "upload exceeds the size limit")
			return
		}
		s.temp.UpdateSize(obj.ID, n)
		writeJSON(w, http.StatusOK, map[string]any{"id": obj.ID, "size": n, "name": obj.Name})
		return
	}
	writeError(w, http.StatusBadRequest, "missing file field")
}

func (s *Server) output(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/output/")
	obj, ok := s.temp.Get(id)
	if !ok {
		writeError(w, http.StatusNotFound, "output not found or expired")
		return
	}
	f, err := os.Open(obj.Path)
	if err != nil {
		writeError(w, http.StatusNotFound, "output not found")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", `attachment; filename="output.bin"`)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Length", fmt.Sprint(obj.Size))
	_, _ = io.Copy(w, f)
}

func (s *Server) deleteUpload(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/api/upload/")
	if !engine.ValidID(id) {
		writeError(w, http.StatusBadRequest, "invalid upload id")
		return
	}
	_ = s.temp.Remove(id)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	writeJSON(w, http.StatusOK, map[string]any{
		"alloc": m.Alloc, "totalAlloc": m.TotalAlloc, "sys": m.Sys,
		"heapAlloc": m.HeapAlloc, "heapSys": m.HeapSys,
		"numGC": m.NumGC, "goroutines": runtime.NumGoroutine(),
		"uptimeSeconds": time.Since(processStart).Seconds(),
	})
}

var processStart = time.Now()

func (s *Server) staticHandler() http.Handler {
	files := http.FileServer(http.FS(s.static))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" && !strings.HasPrefix(r.URL.Path, "/api/") {
			if _, err := fs.Stat(s.static, strings.TrimPrefix(r.URL.Path, "/")); err != nil {
				r2 := r.Clone(r.Context())
				r2.URL.Path = "/"
				files.ServeHTTP(w, r2)
				return
			}
		}
		w.Header().Set("Cache-Control", "no-store")
		files.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; img-src 'self' data:; connect-src 'self'; media-src data:; object-src data:; base-uri 'none'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) localOnly(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !isLoopbackHost(r.Host) {
			writeError(w, http.StatusForbidden, "host not allowed")
			return
		}
		if origin := r.Header.Get("Origin"); origin != "" {
			u, err := url.Parse(origin)
			if err != nil || (u.Scheme != "http" && u.Scheme != "https") || !isLoopbackHost(u.Host) {
				writeError(w, http.StatusForbidden, "origin not allowed")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func isLoopbackHost(hostport string) bool {
	host := hostport
	if h, _, err := net.SplitHostPort(hostport); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]any{"ok": false, "error": msg})
}
