package ops

import (
	"archive/zip"
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/json"
	"io"
	"testing"
)

func finalCTestRun(t *testing.T, id string, args []any, b []byte) ([]byte, error) {
	t.Helper()
	r := engine.NewRegistry()
	registerFinalC(r)
	s, e := r.GetMust(id).Runner(context.Background(), args, engine.FromBytes(b), nil)
	if e != nil {
		return nil, e
	}
	return io.ReadAll(s.Reader)
}
func TestFinalCExtractFiles(t *testing.T) {
	pdf := []byte("%PDF-1.0\nhello\n%%EOF")
	input := append([]byte("junk"), pdf...)
	args := []any{true, true, true, true, true, true, false, true, 0}
	out, e := finalCTestRun(t, "Extract_Files", args, input)
	if e != nil {
		t.Fatal(e)
	}
	z, e := zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if e != nil || len(z.File) != 1 {
		t.Fatalf("zip: %v %#v", e, z)
	}
	r, e := z.File[0].Open()
	if e != nil {
		t.Fatal(e)
	}
	got, _ := io.ReadAll(r)
	r.Close()
	if !bytes.Equal(got, pdf) {
		t.Fatalf("got %q", got)
	}
	args[3] = false
	out, e = finalCTestRun(t, "Extract_Files", args, input)
	if e != nil {
		t.Fatal(e)
	}
	z, e = zip.NewReader(bytes.NewReader(out), int64(len(out)))
	if e != nil || len(z.File) != 0 {
		t.Fatal("category filter failed")
	}
	args[3] = true
	args[7] = false
	if _, e = finalCTestRun(t, "Extract_Files", args, []byte("%PDF-broken")); e == nil {
		t.Fatal("expected error")
	}
}
func TestFinalCAudio(t *testing.T) {
	b := make([]byte, 128)
	copy(b, "TAG")
	copy(b[3:], "Song")
	copy(b[33:], "Artist")
	out, e := finalCTestRun(t, "Extract_Audio_Metadata", nil, b)
	if e != nil {
		t.Fatal(e)
	}
	var report struct {
		Container string            `json:"container"`
		Tags      map[string]string `json:"tags"`
	}
	if e = json.Unmarshal(out, &report); e != nil || report.Container != "mp3" || report.Tags["title"] != "Song" || report.Tags["artist"] != "Artist" {
		t.Fatalf("%s %v", out, e)
	}
	// FLAC Vorbis comment block with one known tag.
	var c bytes.Buffer
	binary.Write(&c, binary.LittleEndian, uint32(0))
	binary.Write(&c, binary.LittleEndian, uint32(1))
	binary.Write(&c, binary.LittleEndian, uint32(12))
	c.WriteString("TITLE=Hello!")
	p := append([]byte("fLaC"), 0x84, 0, 0, byte(c.Len()))
	p = append(p, c.Bytes()...)
	out, e = finalCTestRun(t, "Extract_Audio_Metadata", nil, p)
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(out, &report); e != nil || report.Tags["TITLE"] != "Hello!" {
		t.Fatalf("%s %v", out, e)
	}
}
