package ops

import (
	"bytes"
	"encoding/hex"
	"io"
	"testing"
)

func TestCompressionMoreLZMA(t *testing.T) {
	v, _ := hex.DecodeString("5d00008000ffffffffffffffff00241949986f16028ce8e65bb147c6ceb763ffff3cac0000")
	r, e := compressionMoreLZMAReader(bytes.NewReader(v))
	if e != nil {
		t.Fatal(e)
	}
	got, e := io.ReadAll(r)
	if e != nil || string(got) != "Hello, world!" {
		t.Fatalf("vector %q %v", got, e)
	}
	vectors := []struct {
		hex  string
		want []byte
	}{
		{"5d00008000ffffffffffffffff00309888983ec8f4cfa5654535b0269bcb4ef01dd006836ea88b230f4a19576c2b29f0cd9349b4bc143a40518be944411219283491632fca0fb6c521df8b2b251ffcb75d4266a56bffffeecf8000", bytes.Repeat([]byte("abcde abcd abcdefgh"), 1000)},
		{"5d00008000ffffffffffffffff0030effbbffea3b15ee5f83fb2aa2655f868704170150f8dfd1e4c1b8a42b719f4691871ae662386be014b9fffffb6220000", bytes.Repeat([]byte("a"), 10000)},
	}
	for _, tc := range vectors {
		data, _ := hex.DecodeString(tc.hex)
		rd, err := compressionMoreLZMAReader(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		out, err := io.ReadAll(rd)
		if err != nil || !bytes.Equal(out, tc.want) {
			t.Fatalf("independent vector: %d %v", len(out), err)
		}
	}

	for _, p := range [][]byte{nil, []byte("Hello, world!"), bytes.Repeat([]byte("abcde abcd abcdefgh"), 1000)} {
		var b bytes.Buffer
		w, _ := compressionMoreNewLZMAWriter(&b, 7)
		w.Write(p)
		if e = w.Close(); e != nil {
			t.Fatal(e)
		}
		r, e := compressionMoreLZMAReader(&b)
		if e != nil {
			t.Fatal(e)
		}
		got, e := io.ReadAll(r)
		if e != nil || !bytes.Equal(got, p) {
			t.Fatalf("roundtrip %d got %q: %v", len(p), got, e)
			t.Logf("decoded %x", got)
		}
	}
}
