package ops

import (
	"bytes"
	"compress/bzip2"
	"io"
	"testing"
)

func TestCompressionMoreBzip2Independent(t *testing.T) {
	for _, p := range [][]byte{nil, []byte("Hello, world!"), bytes.Repeat([]byte("abcd"), 30000), bytes.Repeat([]byte("aaaaabbbbaaaacccc"), 8000), bytes.Repeat([]byte{0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 255}, 16000)} {
		var b bytes.Buffer
		w, e := compressionMoreNewBzip2Writer(&b, 1)
		if e != nil {
			t.Fatal(e)
		}
		if _, e = w.Write(p); e != nil {
			t.Fatal(e)
		}
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		got, e := io.ReadAll(bzip2.NewReader(&b))
		if e != nil || !bytes.Equal(got, p) {
			t.Fatalf("len %d: %v data %x got %q", len(p), e, b.Bytes(), got)
		}
	}
}
