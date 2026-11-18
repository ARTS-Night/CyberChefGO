package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"io"
	"strings"
	"testing"
)

func TestFinalERender(t *testing.T) {
	cases := []struct {
		kind      string
		data      []byte
		mime, tag string
	}{
		{"Render Image", []byte("\x89PNG\r\n\x1a\nhello"), "image/png", "img"},
		{"Play Media", []byte("ID3hello"), "audio/mpeg", "audio"},
		{"Play Media", []byte("\x00\x00\x00\x18ftypisom"), "video/mp4", "video"},
		{"Render PDF", []byte("%PDF-1.7\n"), "application/pdf", "embed"},
	}
	for _, c := range cases {
		t.Run(c.kind+c.mime, func(t *testing.T) {
			out, err := finalERunner(c.kind)(context.Background(), nil, engine.FromBytes(c.data), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer out.Close()
			b, err := io.ReadAll(out.Reader)
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(b), "<"+c.tag) || !strings.Contains(string(b), "data:"+c.mime+";base64,"+base64.StdEncoding.EncodeToString(c.data)) {
				t.Fatalf("unexpected HTML %s", b)
			}
		})
	}
	for _, c := range []struct {
		kind string
		data []byte
	}{{"Play Media", []byte("unknown")}, {"Render Image", []byte("unknown")}, {"Render PDF", []byte("unknown")}, {"Play Media", make([]byte, finalEMax+1)}} {
		out, _ := finalERunner(c.kind)(context.Background(), nil, engine.FromBytes(c.data), nil)
		_, err := io.ReadAll(out.Reader)
		out.Close()
		if err == nil {
			t.Fatalf("expected error for %s", c.kind)
		}
	}
}
