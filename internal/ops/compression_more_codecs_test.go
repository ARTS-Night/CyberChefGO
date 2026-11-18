package ops

import (
	"bytes"
	"encoding/hex"
	"io"
	"testing"
)

func TestCompressionMoreLZ4Vectors(t *testing.T) {
	// An independent-block frame containing one uncompressed "Hello" block.
	frame, _ := hex.DecodeString("04224d186040820500008048656c6c6f00000000")
	got, err := io.ReadAll(compressionMoreLZ4Reader(bytes.NewReader(frame)))
	if err != nil || string(got) != "Hello" {
		t.Fatalf("frame: %q, %v", got, err)
	}
	// One literal followed by an overlapping offset-one match.
	got, err = cmLZ4Decode([]byte{0x10, 'A', 1, 0}, nil, 64)
	if err != nil || string(got) != "AAAAA" {
		t.Fatalf("block: %q, %v", got, err)
	}
	if _, err = cmLZ4Decode([]byte{0, 0, 0}, nil, 64); err == nil {
		t.Fatal("accepted zero offset")
	}
	for _, input := range [][]byte{nil, []byte("Hello"), bytes.Repeat([]byte("abcd"), 20000)} {
		var dst bytes.Buffer
		w, err := compressionMoreNewLZ4Writer(&dst)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(input); err != nil {
			t.Fatal(err)
		}
		if err = w.Close(); err != nil {
			t.Fatal(err)
		}
		decoded, err := io.ReadAll(compressionMoreLZ4Reader(&dst))
		if err != nil || !bytes.Equal(decoded, input) {
			t.Fatalf("round trip: %v", err)
		}
	}
}
