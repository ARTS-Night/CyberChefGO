package ops

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"io"
	"testing"

	"cyberchefgo/internal/engine"
)

func miscRun(t *testing.T, id string, input []byte, args ...any) ([]byte, error) {
	t.Helper()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	reg := engine.NewRegistry()
	registerMiscExtra(reg)
	op, ok := reg.Get(id)
	if !ok || !op.Supported {
		t.Fatalf("%s not supported", id)
	}
	out, err := op.Runner(context.Background(), args, engine.FromBytes(input), &engine.Env{Temp: temp, MaxOutput: engine.MaxOutput, MaxExpand: engine.MaxExpandRatio})
	if err != nil {
		return nil, err
	}
	defer out.Close()
	return io.ReadAll(out.Reader)
}
func TestMiscCompression(t *testing.T) {
	src := []byte("hello archive")
	for _, kind := range []string{"Dynamic Huffman Coding", "Fixed Huffman Coding", "None (Store)"} {
		compressed, err := miscRun(t, "Raw_Deflate", src, kind)
		if err != nil {
			t.Fatal(err)
		}
		got, err := miscRun(t, "Raw_Inflate", append([]byte{1, 2}, compressed...), float64(2))
		if err != nil || !bytes.Equal(got, src) {
			t.Fatalf("inflate %q %v", got, err)
		}
	}
	if _, err := miscRun(t, "Raw_Inflate", []byte{255}); err == nil {
		t.Fatal("invalid deflate accepted")
	}
	bz, _ := base64.StdEncoding.DecodeString("QlpoOTFBWSZTWVVaRPcAAAIZgEAAEAASZMAQIAAiAGnqEAMF07Yhg8XckU4UJBVWkT3A")
	got, err := miscRun(t, "Bzip2_Decompress", bz)
	if err != nil || string(got) != "hello bzip2" {
		t.Fatalf("bzip %q %v", got, err)
	}
	z, err := miscRun(t, "Zip", src, "x.txt", "comment", "", "None (Store)")
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(z), int64(len(z)))
	if err != nil {
		t.Fatal(err)
	}
	if len(zr.File) != 1 || zr.File[0].Name != "x.txt" || zr.File[0].Comment != "comment" || zr.File[0].Method != zip.Store {
		t.Fatalf("bad zip header: %+v", zr.File)
	}
	f, err := zr.File[0].Open()
	if err != nil {
		t.Fatal(err)
	}
	got, err = io.ReadAll(f)
	_ = f.Close()
	if err != nil || !bytes.Equal(got, src) {
		t.Fatalf("zip content %q %v", got, err)
	}
	if _, err = miscRun(t, "Zip", src, "x", "", "password"); err == nil {
		t.Fatal("password accepted")
	}
	a, err := miscRun(t, "Tar", src, "x.txt")
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(bytes.NewReader(a))
	h, err := tr.Next()
	if err != nil || h.Name != "x.txt" {
		t.Fatalf("tar header %v %v", h, err)
	}
	got, err = io.ReadAll(tr)
	if err != nil || !bytes.Equal(got, src) {
		t.Fatalf("tar content %q %v", got, err)
	}
}
func TestMiscStripHTML(t *testing.T) {
	for _, tc := range []struct {
		in, want string
		args     []any
	}{{"<p>Hello</p>\n  <b>world</b>", "Hello\nworld", nil}, {"<b>x</b>\n  y", "x\n  y", []any{false, false}}, {"<<b>x</b>", "x", nil}} {
		got, err := miscRun(t, "Strip_HTML_tags", []byte(tc.in), tc.args...)
		if err != nil || string(got) != tc.want {
			t.Errorf("%q: got %q, %v", tc.in, got, err)
		}
	}
}
