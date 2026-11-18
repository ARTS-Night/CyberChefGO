package ops

import (
	"encoding/hex"
	"testing"
)

func TestHashesAMD6(t *testing.T) {
	tests := []struct {
		name    string
		data    string
		size    int
		levels  int
		key     string
		wantHex string
	}{
		{
			name:    "empty default",
			data:    "",
			size:    256,
			levels:  64,
			key:     "",
			wantHex: "bca38b24a804aa37d821d31af00f5598230122c5bbfc4c4ad5ed40e4258f04ca",
		},
		{
			name:    "abc default",
			data:    "abc",
			size:    256,
			levels:  64,
			key:     "",
			wantHex: "230637d4e6845cf0d092b558e87625f03881dd53a7439da34cf3b94ed0d8b2c5",
		},
		{
			name:    "abc 224 bits",
			data:    "abc",
			size:    224,
			levels:  64,
			key:     "",
			wantHex: "510c30e4202a5cdd8a4f2ae9beebb6f5988128897937615d52e6d228",
		},
		{
			name:    "abc 512 bits",
			data:    "abc",
			size:    512,
			levels:  64,
			key:     "",
			wantHex: "00918245271e377a7ffb202b90f3bda5477d8feab12d8a3a8994ebc55fe6e74ca8341520032eeea3fdef892f2882378f636212af4b2683ccf80bf025b7d9b457",
		},
		{
			// Official CyberChef Hash.mjs test vector.
			name:    "Hello World default",
			data:    "Hello, World!",
			size:    256,
			levels:  64,
			key:     "",
			wantHex: "ce5effce32637e6b8edaacc9284b873c3fd4e66f9779a79df67eb4a82dda8230",
		},
		{
			// Official CyberChef GenerateAllHashes.mjs test vector ("test").
			name:    "test default",
			data:    "test",
			size:    256,
			levels:  64,
			key:     "",
			wantHex: "93c8a7d0ff132f325138a82b2baa98c12a7c9ac982feb6c5b310a1ca713615bd",
		},
		{
			// Official CyberChef node operations.mjs test vector.
			name:    "Head Over Heels key arty",
			data:    "Head Over Heels",
			size:    256,
			levels:  64,
			key:     "arty",
			wantHex: "d8f7fe4931fbaa37316f76283d5f615f50ddd54afdc794b61da522556aee99ad",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := hashesAMD6Sum([]byte(tt.data), tt.size, tt.levels, tt.key)
			if err != nil {
				t.Fatalf("hashesAMD6Sum() error: %v", err)
			}
			gotHex := hex.EncodeToString(got)
			if gotHex != tt.wantHex {
				t.Errorf("hashesAMD6Sum(%q, %d, %d, %q) = %s, want %s",
					tt.data, tt.size, tt.levels, tt.key, gotHex, tt.wantHex)
			}
		})
	}
}

func TestHashesAMD6Validation(t *testing.T) {
	for _, tt := range []struct {
		name   string
		size   int
		levels int
	}{
		{"negative size", -1, 64},
		{"size above 512", 513, 64},
		{"negative levels", 256, -1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := hashesAMD6Sum(nil, tt.size, tt.levels, ""); err == nil {
				t.Fatalf("hashesAMD6Sum(%d, %d) expected an error", tt.size, tt.levels)
			}
		})
	}

	// Size zero is accepted by the official operation's validation and then
	// clamped to a single bit by node-md6.
	got, err := hashesAMD6Sum([]byte("abc"), 0, 64, "")
	if err != nil {
		t.Fatalf("size 0: unexpected error: %v", err)
	}
	if len(got) != 1 {
		t.Fatalf("size 0: got %d bytes, want 1", len(got))
	}
}
