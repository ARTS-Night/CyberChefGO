package ops

import (
	"testing"
)

func TestHashesBCRCVectors(t *testing.T) {
	cases := []struct {
		algo, want string
	}{
		{"CRC-3/GSM", "4"},
		{"CRC-8", "f4"},
		{"CRC-16/ISO-HDLC", "906e"},
		{"CRC-32", "cbf43926"},
		{"CRC-64/ECMA-182", "6c40df5f0b497347"},
	}
	for _, tc := range cases {
		t.Run(tc.algo, func(t *testing.T) {
			got := hashesBRun(t, "CRC_Checksum", "123456789", tc.algo,
				map[string]any{"option": "Decimal", "string": "0"},
				map[string]any{"option": "Hex", "string": "0"},
				map[string]any{"option": "Hex", "string": "0"},
				"False", "False",
				map[string]any{"option": "Hex", "string": "0"})
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
