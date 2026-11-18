package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/hex"
	"io"
	"testing"
)

func TestFinalDStreebog(t *testing.T) {
	m1 := []byte("012345678901234567890123456789012345678901234567890123456789012")
	m2, err := hex.DecodeString("fbe2e5f0eee3c820fbeafaebef20fffbf0e1e0f0f520e0ed20e8ece0ebe5f0f2f120fff0eeec20f120faf2fee5e2202ce8f6f3ede220e8e6eee1e8f0f2d1202ce8f0f2e5e220e5d1")
	if err != nil {
		t.Fatal(err)
	}
	m2Printed := append([]byte(nil), m2...)
	// RFC hexadecimal integers are displayed most-significant byte first.
	for i, j := 0, len(m2)-1; i < j; i, j = i+1, j-1 {
		m2[i], m2[j] = m2[j], m2[i]
	}
	for _, tc := range []struct {
		name  string
		short bool
		input []byte
		want  string
	}{
		{"empty512", false, nil, "8e945da209aa869f0455928529bcae4679e9873ab707b55315f56ceb98bef0a7362f715528356ee83cda5f2aac4c6ad2ba3a715c1bcd81cb8e9f90bf4c1c1a8a"},
		{"empty256", true, nil, "3f539a213e97c802cc229d474c6aa32a825a360b2a933a949fd925208d9ce1bb"},
		{"M1-512", false, m1, "1b54d01a4af5b9d5cc3d86d68d285462b19abc2475222f35c085122be4ba1ffa00ad30f8767b3a82384c6574f024c311e2a481332b08ef7f41797891c1646f48"},
		{"M1-256", true, m1, "9d151eefd8590b89daa6ba6cb74af9275dd051026bb149a452fd84e5e57b5500"},
		{"M2-printed-bytes-512", false, m2Printed, "9663a3abce48e5b8545169e9ede65e0c96b827afdad47ac56c8ba343b3628e64a25418a6ed0685e414a4420960c38e102180f7e1759f8f61262185115fea5703"},
		{"M2-printed-bytes-256", true, m2Printed, "0e7ab4efd0915eaac2dab58dae45d0f28d14f83c57794b3338f7872c10542c19"},
		{"M2-512", false, m2, "1e88e62226bfca6f9994f1f2d51569e0daf8475a3b0fe61a5300eee46d961376035fe83549ada2b8620fcd7c496ce5b33f0cb9dddc2b6460143b03dabac9fb28"},
		{"M2-256", true, m2, "9dd2fe4e90409e5da87f53976d7405b0c0cac628fc669a741d50063c557e8f50"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newFinalDStreebog(tc.short)
			for _, b := range tc.input {
				h.Write([]byte{b})
			}
			got := hex.EncodeToString(h.Sum(nil))
			if got != tc.want {
				t.Fatalf("got %s want %s", got, tc.want)
			}
			if !bytes.Equal(h.Sum(nil), h.Sum(nil)) {
				t.Fatal("Sum mutated state")
			}
			h.Reset()
			h.Write(tc.input)
			if hex.EncodeToString(h.Sum(nil)) != tc.want {
				t.Fatal("Reset or chunking failed")
			}
		})
	}
}
func TestFinalDGOSTStreebog(t *testing.T) {
	op := NewRegistry().GetMust("GOST_Hash")
	out, err := op.Runner(context.Background(), []any{"GOST R 34.11 (Streebog, 2012)", "256"}, engine.FromString(""), nil)
	if err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(out.Reader)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "3f539a213e97c802cc229d474c6aa32a825a360b2a933a949fd925208d9ce1bb" {
		t.Fatalf("got %s", b)
	}
}
