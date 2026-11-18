package ops

import (
	"bytes"
	"testing"
)

func TestHashesBCRCIncremental(t *testing.T) {
	data := bytes.Repeat([]byte("123456789abc"), 13)
	for name, model := range hashesBCRCModels {
		t.Run(name, func(t *testing.T) {
			want, err := hashesBCRC(model, data)
			if err != nil {
				t.Fatal(err)
			}
			s, err := newHashesBCRCState(model)
			if err != nil {
				t.Fatal(err)
			}
			for i := 0; i < len(data); i += 3 {
				end := i + 3
				if end > len(data) {
					end = len(data)
				}
				s.Write(data[i:end])
			}
			if got := s.String(); got != want {
				t.Fatalf("got %s want %s", got, want)
			}
		})
	}
	for _, kind := range []string{"adler32", "fletcher8", "fletcher16", "fletcher32", "fletcher64"} {
		t.Run(kind, func(t *testing.T) {
			for n := 0; n < 12; n++ {
				want, _ := hashesBSpecialChecksum(kind, data[:n])
				s, _ := newHashesBSpecialState(kind)
				for _, b := range data[:n] {
					s.Write([]byte{b})
				}
				if got := s.String(); got != want {
					t.Fatalf("length %d got %s want %s", n, got, want)
				}
			}
		})
	}
}
