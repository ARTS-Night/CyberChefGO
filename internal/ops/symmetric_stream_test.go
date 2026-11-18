package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"io"
	"testing"
)

func TestSymmetricStreamingBoundaries(t *testing.T) {
	reg := engine.NewRegistry()
	registerSymmetricExtra(reg)
	toggle := func(s string) any { return map[string]any{"option": "Hex", "string": s} }
	key, iv := toggle("000102030405060708090a0b0c0d0e0f"), toggle("101112131415161718191a1b1c1d1e1f")
	for _, mode := range []string{"ECB", "CBC", "CTR", "CFB", "OFB"} {
		for _, n := range []int{0, 1, 15, 16, 17, 31, 32, 33, 65537} {
			t.Run(mode+"/"+fmt.Sprint(n), func(t *testing.T) {
				plain := bytes.Repeat([]byte{0x91}, n)
				args := []any{key, iv, mode, "Raw", "Raw"}
				enc := reg.GetMust("AES_Encrypt")
				s, err := enc.Runner(context.Background(), args, engine.NewStream(&singleByteReader{r: bytes.NewReader(plain)}, int64(n)), nil)
				if err != nil {
					t.Fatal(err)
				}
				ciphertext, err := io.ReadAll(s.Reader)
				if err != nil {
					t.Fatal(err)
				}
				dec := reg.GetMust("AES_Decrypt")
				s, err = dec.Runner(context.Background(), args, engine.NewStream(&singleByteReader{r: bytes.NewReader(ciphertext)}, int64(len(ciphertext))), nil)
				if err != nil {
					t.Fatal(err)
				}
				got, err := io.ReadAll(s.Reader)
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(got, plain) {
					t.Fatalf("roundtrip differs")
				}
			})
		}
	}
}

type singleByteReader struct{ r io.Reader }

func (r *singleByteReader) Read(p []byte) (int, error) {
	if len(p) > 1 {
		p = p[:1]
	}
	return r.r.Read(p)
}
