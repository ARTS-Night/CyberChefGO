package server

import (
	"bytes"
	"context"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

func newTestServer(t *testing.T) (*Server, func()) {
	t.Helper()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	return New(ops.NewRegistry(), temp), func() { temp.RemoveAll() }
}

func localRequest(method, target string, body *bytes.Buffer, contentType string) *http.Request {
	var req *http.Request
	if body == nil {
		req = httptest.NewRequest(method, target, nil)
	} else {
		req = httptest.NewRequest(method, target, body)
	}
	req.Host = "127.0.0.1"
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	return req
}

func TestHealthMetaAndBake(t *testing.T) {
	s, cleanup := newTestServer(t)
	defer cleanup()

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, localRequest(http.MethodGet, "/api/health", nil, ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, localRequest(http.MethodGet, "/api/meta", nil, ""))
	var meta struct {
		Operations []engine.Operation `json:"operations"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &meta); err != nil {
		t.Fatal(err)
	}
	if len(meta.Operations) < 500 {
		t.Fatalf("expected the full catalog, got %d operations", len(meta.Operations))
	}

	body := []byte(`{"jobId":"test-bake","source":{"kind":"text","text":"hello"},"recipe":[{"id":"To_Base64"}],"previewBytes":64}`)
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, localRequest(http.MethodPost, "/api/bake", bytes.NewBuffer(body), "application/json"))
	if rec.Code != http.StatusOK {
		t.Fatalf("bake: %d %s", rec.Code, rec.Body.String())
	}
	var resp bakeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.OK || resp.Preview != "aGVsbG8=" || resp.Size != 8 {
		t.Fatalf("unexpected bake response: %+v", resp)
	}
}

func TestUploadBakeAndDownload(t *testing.T) {
	s, cleanup := newTestServer(t)
	defer cleanup()

	var uploadBody bytes.Buffer
	mw := multipart.NewWriter(&uploadBody)
	part, err := mw.CreateFormFile("file", "input.txt")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write([]byte("upload test")); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, localRequest(http.MethodPost, "/api/upload", &uploadBody, mw.FormDataContentType()))
	if rec.Code != http.StatusOK {
		t.Fatalf("upload: %d %s", rec.Code, rec.Body.String())
	}
	var uploaded struct {
		ID   string `json:"id"`
		Size int64  `json:"size"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if uploaded.Size != int64(len("upload test")) {
		t.Fatalf("upload size: got %d", uploaded.Size)
	}

	bakeBody, _ := json.Marshal(map[string]any{
		"jobId":  "test-upload-bake",
		"source": map[string]any{"kind": "file", "id": uploaded.ID},
		"recipe": []map[string]any{{"id": "To_Base64"}},
	})
	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, localRequest(http.MethodPost, "/api/bake", bytes.NewBuffer(bakeBody), "application/json"))
	var baked bakeResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &baked); err != nil {
		t.Fatal(err)
	}
	if !baked.OK || baked.OutputID == "" {
		t.Fatalf("unexpected bake response: %+v", baked)
	}

	rec = httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, localRequest(http.MethodGet, "/api/output/"+baked.OutputID, nil, ""))
	if rec.Code != http.StatusOK || rec.Body.String() != "dXBsb2FkIHRlc3Q=" {
		t.Fatalf("download: %d %q", rec.Code, rec.Body.String())
	}
}

func TestLocalOnlyRejectsForeignHost(t *testing.T) {
	s, cleanup := newTestServer(t)
	defer cleanup()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	req.Host = "evil.example"
	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}
}

func TestJobManagerCancelAndTimeout(t *testing.T) {
	jm := newJobManager(time.Minute)
	ctx1, done1, err := jm.begin(context.Background(), "same-id")
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		ctx  context.Context
		done func()
		err  error
	}
	started := make(chan struct{})
	second := make(chan result, 1)
	go func() {
		close(started)
		ctx, done, err := jm.begin(context.Background(), "same-id")
		second <- result{ctx, done, err}
	}()
	<-started
	select {
	case <-ctx1.Done():
		if ctx1.Err() != context.Canceled {
			t.Fatalf("first job error: %v", ctx1.Err())
		}
	case <-time.After(time.Second):
		t.Fatal("previous job was not cancelled")
	}
	done1() // release the single-job slot so the second job can start
	select {
	case r := <-second:
		if r.err != nil {
			t.Fatal(r.err)
		}
		r.done()
	case <-time.After(time.Second):
		t.Fatal("second job did not start")
	}

	short := newJobManager(20 * time.Millisecond)
	ctx, done, err := short.begin(context.Background(), "timeout")
	if err != nil {
		t.Fatal(err)
	}
	defer done()
	select {
	case <-ctx.Done():
		if ctx.Err() != context.DeadlineExceeded {
			t.Fatalf("timeout error: %v", ctx.Err())
		}
	case <-time.After(time.Second):
		t.Fatal("job did not time out")
	}
}
