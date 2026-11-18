package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestFinalBCoordinates(t *testing.T) {
	cases := []struct {
		input, infmt, outfmt string
		precision            int
		want                 string
	}{
		{"51.504°,-0.126°,", "Decimal Degrees", "Degrees Minutes Seconds", 1, `51° 30' 14.4",-0° 7' 33.6",`},
		{`51° 30' 14.4",-0° 7' 33.6",`, "Degrees Minutes Seconds", "Decimal Degrees", 3, "51.504°,-0.126°,"},
		{"51.504°,-0.126°,", "Decimal Degrees", "Degrees Decimal Minutes", 2, "51° 30.24',-0° 7.56',"},
		{"51.504°,-0.126°,", "Decimal Degrees", "Geohash", 9, "gcpvj0h0x,"},
		{"gcpvj0h0x,", "Geohash", "Decimal Degrees", 3, "51.504°,-0.126°,"},
	}
	for _, tc := range cases {
		lat, lon, err := finalBParse(tc.input, tc.infmt)
		if err != nil {
			t.Fatal(err)
		}
		got, err := finalBFormat(lat, lon, tc.outfmt, "Comma", "None", tc.precision)
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v; want %q", tc.input, got, err, tc.want)
		}
	}
	if _, _, err := finalBParse("91, 0", "Decimal Degrees"); err == nil {
		t.Fatal("accepted out-of-range latitude")
	}
}
func TestFinalBMap(t *testing.T) {
	op, ok := NewRegistry().Get("Show_on_map")
	if !ok || !op.Supported {
		t.Fatal("missing operation")
	}
	store, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer store.RemoveAll()
	out, err := op.Runner(context.Background(), []any{13, "Decimal Degrees", "Comma"}, engine.FromString("51.504,-0.126"), &engine.Env{Temp: store})
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(out.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(b), "https://www.openstreetmap.org/?mlat=51.50400&mlon=-0.12600#map=13/") {
		t.Fatalf("unexpected map: %s", b)
	}
}
