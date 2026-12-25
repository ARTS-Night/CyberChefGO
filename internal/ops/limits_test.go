package ops

import (
	"bytes"
	"context"
	"encoding/binary"
	"hash/crc32"
	"io"
	"os"
	"strings"
	"testing"
	"time"

	"cyberchefgo/internal/engine"
)

// hugePNG is a few dozen bytes declaring a 50000x50000 image.
func hugePNG() []byte {
	var ihdr [13]byte
	binary.BigEndian.PutUint32(ihdr[0:], 50000)
	binary.BigEndian.PutUint32(ihdr[4:], 50000)
	ihdr[8], ihdr[9] = 8, 6
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	binary.Write(&b, binary.BigEndian, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr[:]...)
	b.Write(chunk)
	binary.Write(&b, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	return b.Bytes()
}

// Inputs that used to exhaust memory, ignore cancellation or panic must now fail
// quickly with an ordinary error.
func TestHostileArgumentsAreRefused(t *testing.T) {
	reg := NewRegistry()
	store, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.RemoveAll()
	huge := float64(1<<31 - 1)
	png := string(hugePNG())
	photo, err := os.ReadFile("testdata/ocr.png")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		id, input string
		args      []any
	}{
		{"Escape_Unicode_Characters", "abc", []any{nil, true, huge}},
		{"Parse_TLV", "a", []any{float64(1), float64(-1)}},
		{"Parse_TLV", "a", []any{float64(-1), float64(1)}},
		{"Swap_endianness", "0102", []any{nil, huge}},
		{"To_Hexdump", "abc", []any{huge}},
		{"Shake", "abc", []any{nil, huge}},
		{"Pad_lines", "abc", []any{nil, huge}},
		{"Derive_PBKDF2_key", "", []any{nil, nil, huge}},
		{"Parse_ASN.1_hex_string", "3000", []any{float64(-1)}},
		{"Bcrypt", "x", []any{float64(31)}},
		{"Bcrypt_compare", "x", []any{"$2a$31$" + strings.Repeat(".", 53)}},
		{"Escape_Unicode_Characters", strings.Repeat("a", 1<<20), []any{nil, true, float64(maxEscapePadding)}},
		{"Derive_PBKDF2_key", "", []any{nil, float64(8 << 20), nil, nil, map[string]any{"option": "UTF8", "string": strings.Repeat("s", 1<<20)}}},
		{"Extract_RGBA", string(photo), []any{strings.Repeat(",", 4096)}},
		{"Extract_LSB", png, nil},
		{"Optical_Character_Recognition", png, nil},
		{"Optical_Character_Recognition", "P4\n# c\n50000 50000\n", nil},
		{"Optical_Character_Recognition", "BM" + strings.Repeat("\x00", 12) + "\x28\x00\x00\x00\x50\xc3\x00\x00\x50\xc3\x00\x00", nil},
		{"Extract_RGBA", png, nil},
		{"View_Bit_Plane", png, nil},
		{"Randomize_Colour_Palette", png, nil},
	}
	for _, c := range cases {
		began := time.Now()
		res, err := engine.Execute(context.Background(), engine.BakeRequest{Source: engine.Source{Kind: "text", Text: c.input}, InputEncoding: "latin1", Recipe: []engine.Step{{ID: c.id, Args: c.args}}}, reg, store)
		if err == nil {
			_, err = io.Copy(io.Discard, res.Stream.Reader)
		}
		res.Cleanup()
		if err == nil {
			t.Errorf("%s %v: accepted", c.id, c.args)
		} else if strings.Contains(err.Error(), "internal error") {
			t.Errorf("%s: panicked: %v", c.id, err)
		}
		if d := time.Since(began); d > 5*time.Second {
			t.Errorf("%s: took %s", c.id, d)
		}
	}
}

func TestSleepStopsWhenCancelled(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	began := time.Now()
	res, err := engine.Execute(ctx, engine.BakeRequest{Source: engine.Source{Kind: "text"}, Recipe: []engine.Step{{ID: "Sleep", Args: []any{float64(60000)}}}}, NewRegistry(), nil)
	if err == nil {
		_, err = io.Copy(io.Discard, res.Stream.Reader)
	}
	res.Cleanup()
	if err == nil || time.Since(began) > 5*time.Second {
		t.Fatalf("sleep ignored cancellation: %v after %s", err, time.Since(began))
	}
}

func TestNetworkOperationsNeedManualBake(t *testing.T) {
	reg := NewRegistry()
	for _, id := range []string{"HTTP_request", "DNS_over_HTTPS"} {
		if op, ok := reg.Get(id); !ok || !op.ManualBake {
			t.Errorf("%s would run by itself", id)
		}
	}
}
