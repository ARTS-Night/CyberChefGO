package ops

import (
	"encoding/hex"
	"hash"
	"testing"
)

// TestHashesAKeccak checks the generic sponge against published vectors.
//
// Sources:
//   - SHA3-224/256/384/512("abc"): FIPS 202 / NIST SHA-3 examples (also
//     cross-checked with Python hashlib's sha3_* implementations).
//   - Keccak-256("") and Keccak-256("abc"): original Keccak (pre-FIPS) test
//     vectors, also published as Ethereum's keccak256 examples.
//   - SHAKE128("abc", 256 bits) and SHAKE256("abc", 512 bits): NIST CSOR
//     SHA-3/SHAKE test vectors (cross-checked with Python hashlib shake_*).
func TestHashesAKeccak(t *testing.T) {
	tests := []struct {
		name  string
		h     hash.Hash
		input string
		want  string
	}{
		{
			name:  "SHA3-224(abc)",
			h:     newHashesASHA3(224, false),
			input: "abc",
			want:  "e642824c3f8cf24ad09234ee7d3c766fc9a3a5168d0c94ad73b46fdf",
		},
		{
			name:  "SHA3-256(abc)",
			h:     newHashesASHA3(256, false),
			input: "abc",
			want:  "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532",
		},
		{
			name:  "SHA3-384(abc)",
			h:     newHashesASHA3(384, false),
			input: "abc",
			want:  "ec01498288516fc926459f58e2c6ad8df9b473cb0fc08c2596da7cf0e49be4b298d88cea927ac7f539f1edf228376d25",
		},
		{
			name:  "SHA3-512(abc)",
			h:     newHashesASHA3(512, false),
			input: "abc",
			want:  "b751850b1a57168a5693cd924b6b096e08f621827444f70d884f5d0240d2712e10e116e9192af3c91a7ec57647e3934057340b4cf408d5a56592f8274eec53f0",
		},
		{
			name:  "Keccak-256(empty)",
			h:     newHashesASHA3(256, true),
			input: "",
			want:  "c5d2460186f7233c927e7db2dcc703c0e500b653ca82273b7bfad8045d85a470",
		},
		{
			name:  "Keccak-256(abc)",
			h:     newHashesASHA3(256, true),
			input: "abc",
			want:  "4e03657aea45a94fc7d47ba826c8d667c0d1e6e33a64a036ec44f58fa12d6c45",
		},
		{
			name:  "SHAKE128(abc, 256 bits)",
			h:     newHashesAShake(128, 256),
			input: "abc",
			want:  "5881092dd818bf5cf8a3ddb793fbcba74097d5c526a6d35f97b83351940f2cc8",
		},
		{
			name:  "SHAKE256(abc, 512 bits)",
			h:     newHashesAShake(256, 512),
			input: "abc",
			want:  "483366601360a8771c6863080cc4114d8db44530f8f1e1ee4f94ea37e78b5739d5a15bef186a5386c75744c0527e1faa9f8726e462a12a4feb06bd8801e751e4",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := tt.h.Write([]byte(tt.input)); err != nil {
				t.Fatalf("Write: %v", err)
			}
			if got := hex.EncodeToString(tt.h.Sum(nil)); got != tt.want {
				t.Errorf("Sum(nil) = %s, want %s", got, tt.want)
			}
		})
	}

	t.Run("SHAKE128 squeeze beyond one rate", func(t *testing.T) {
		// Python hashlib.shake_128(b"abc").hexdigest(200); output is longer
		// than the 168-byte rate, so squeezing needs extra permutations.
		const want = "5881092dd818bf5cf8a3ddb793fbcba74097d5c526a6d35f97b83351940f2cc844c50af32acd3f2cdd066568706f509bc1bdde58295dae3f891a9a0fca5783789a41f8611214ce612394df286a62d1a2252aa94db9c538956c717dc2bed4f232a0294c857c730aa16067ac1062f1201fb0d377cfb9cde4c63599b27f3462bba4a0ed296c801f9ff7f57302bb3076ee145f97a32ae68e76ab66c48d51675bd49acc29082f5647584e6aa01b3f5af057805f973ff8ecb8b226ac32ada6f01c1fcd4818cb006aa5b4cd"
		h := newHashesAShake(128, 1600)
		if _, err := h.Write([]byte("abc")); err != nil {
			t.Fatalf("Write: %v", err)
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			t.Errorf("Sum(nil) = %s, want %s", got, want)
		}
	})

	t.Run("incremental writes and Reset", func(t *testing.T) {
		const want = "3a985da74fe225b2045c172d6bd390bd855f086e3e9d525b46bfe24511431532"
		h := newHashesASHA3(256, false)
		for _, part := range []string{"a", "bc"} {
			if _, err := h.Write([]byte(part)); err != nil {
				t.Fatalf("Write: %v", err)
			}
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			t.Errorf("Sum(nil) = %s, want %s", got, want)
		}
		h.Reset()
		if _, err := h.Write([]byte("abc")); err != nil {
			t.Fatalf("Write after Reset: %v", err)
		}
		if got := hex.EncodeToString(h.Sum(nil)); got != want {
			t.Errorf("Sum(nil) after Reset = %s, want %s", got, want)
		}
	})
}
