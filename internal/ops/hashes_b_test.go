package ops

import (
	"context"
	"io"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
)

func hashesBEnv(t *testing.T) *engine.Env {
	t.Helper()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(temp.RemoveAll)
	return &engine.Env{Temp: temp, InputSize: 1 << 20, MaxExpand: 1 << 20, MaxOutput: 1 << 20}
}

func hashesBRun(t *testing.T, id, input string, args ...any) string {
	t.Helper()
	reg := engine.NewRegistry()
	registerHashesB(reg)
	op, ok := reg.Get(id)
	if !ok || !op.Supported {
		t.Fatalf("operation %s not supported", id)
	}
	out, err := op.Runner(context.Background(), args, engine.FromString(input), hashesBEnv(t))
	if err != nil {
		t.Fatalf("%s: %v", id, err)
	}
	b, err := io.ReadAll(out.Reader)
	if err != nil {
		t.Fatal(err)
	}
	out.Close()
	return string(b)
}

func TestHashesBHMAC(t *testing.T) {
	key := map[string]any{"option": "Hex", "string": "6b6579"}
	cases := []struct{ hash, want string }{
		{"MD4", "1d7eb23d4e3c39def574142337ee83d3"},
		{"MD5", "ae92cf51adf91130130aefc2b39a7595"},
		{"SHA1", "34dd234b92683593560528f6193ea68c8005f615"},
		{"SHA256", "0ba06f1f9a6300461e43454535dc3c4223e47b1d357073d7536eae90ec095be1"},
		{"SHA512", "ea0625a5ff1cd1653a327f8a4ae2f478fc51405c73ddac3a8a05a7a810310a6a14d7c8b4d284013493a6016ecadc772cfd98ed6cbe745949c5e6119fafb63b54"},
		{"RIPEMD160", "61d980d4e8e038187a08656cec77017fcb1fc6b1"},
	}
	for _, c := range cases {
		t.Run(c.hash, func(t *testing.T) {
			got := hashesBRun(t, "HMAC", "hello world", key, c.hash)
			if got != c.want {
				t.Fatalf("got %q want %q", got, c.want)
			}
		})
	}
}

func TestHashesBCMAC(t *testing.T) {
	// RFC 4493 AES-128 CMAC of the empty message.
	key := map[string]any{"option": "Hex", "string": "2b7e151628aed2a6abf7158809cf4f3c"}
	got := hashesBRun(t, "CMAC", "", key, "AES")
	if got != "bb1d6929e95937287fa37d129b756746" {
		t.Fatalf("CMAC AES: got %q", got)
	}
}

func TestHashesBSmallOps(t *testing.T) {
	cases := []struct {
		id, input, want string
		args            []any
	}{
		{"Luhn_Checksum", "7992739871", "Checksum: 6\n Checkdigit: 3\n Luhn Validated String: 79927398713", []any{float64(10)}},
		{"Parity_Bit", "1010", "01010", []any{"Even Parity", "Start", "Encode", ""}},
		{"Parity_Bit", "1010", "11010", []any{"Odd Parity", "Start", "Encode", ""}},
		{"MurmurHash3", "hello", "613153351", []any{float64(0), false}},
		{"NT_Hash", "password", "8846F7EAEE8FB117AD06BDD830B7586C", nil},
		{"LM_Hash", "password", "E52CAC67419A9A224A3B108F3FA6CB6D", nil},
	}
	for _, tc := range cases {
		t.Run(tc.id+"/"+tc.input, func(t *testing.T) {
			got := hashesBRun(t, tc.id, tc.input, tc.args...)
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestHashesBCRCAndGenerate(t *testing.T) {
	// CRC-32/ISO-HDLC of "123456789" is cbf43926.
	got := hashesBRun(t, "CRC_Checksum", "123456789", "CRC-32/ISO-HDLC",
		map[string]any{"option": "Decimal", "string": "0"},
		map[string]any{"option": "Hex", "string": "0"},
		map[string]any{"option": "Hex", "string": "0"},
		"False", "False",
		map[string]any{"option": "Hex", "string": "0"})
	if got != "cbf43926" {
		t.Fatalf("CRC: got %q", got)
	}

	got = hashesBRun(t, "Generate_all_checksums", "123456789")
	if !strings.Contains(got, "CRC-32/ISO-HDLC") || !strings.Contains(got, "cbf43926") {
		t.Fatalf("Generate_all_checksums: %q", got)
	}
}

func TestHashesBGenerateAllHashes(t *testing.T) {
	got := hashesBRun(t, "Generate_all_hashes", "abc")
	for _, want := range []string{"MD5:          900150983cd24fb0d6963f7d28e17f72", "SHA1:         a9993e364706816aba3e25717850c26c9cd0d89d", "SSDEEP:"} {
		if !strings.Contains(got, want) {
			t.Fatalf("Generate_all_hashes missing %q in:\n%s", want, got)
		}
	}
}

func TestHashesBFuzzy(t *testing.T) {
	if got := hashesBRun(t, "SSDEEP", "hello world"); got != "3:iKFSMPn:rJPn" {
		t.Fatalf("SSDEEP: %q", got)
	}
	if got := hashesBRun(t, "CTPH", "hello world"); got != "A:cLETi8:M38" {
		t.Fatalf("CTPH: %q", got)
	}
	// Compare a hash with itself => 100.
	hash := "3:iKFSMPn:rJPn"
	if got := hashesBRun(t, "Compare_SSDEEP_hashes", hash+"\n"+hash); got != "100" {
		t.Fatalf("Compare SSDEEP: %q", got)
	}
	hash2 := "A:cLETi8:M38"
	if got := hashesBRun(t, "Compare_CTPH_hashes", hash2+"\n"+hash2); got != "100" {
		t.Fatalf("Compare CTPH: %q", got)
	}
}

func TestHashesBAscon(t *testing.T) {
	if got := hashesBRun(t, "Ascon_Hash", "abc"); got != "45aa03431c3c829b3b066f33e844b0cc4d20a45af92d3dcfdf34f40fc20935cf" {
		t.Fatalf("Ascon Hash: %q", got)
	}
	key := map[string]any{"option": "Hex", "string": "000102030405060708090a0b0c0d0e0f"}
	if got := hashesBRun(t, "Ascon_MAC", "abc", key); got != "e933995ce1813cafc9524644322523e8" {
		t.Fatalf("Ascon MAC: %q", got)
	}
}

func TestHashesBBcrypt(t *testing.T) {
	hash := "$2a$10$TFl9T48kpu6ZigD2jRH2m.80HRwsfbdNYi7dUoeLFohscidi9E/iO"
	if got := hashesBRun(t, "Bcrypt_compare", "password", hash); got != "Match: password" {
		t.Fatalf("Bcrypt compare: %q", got)
	}
	if got := hashesBRun(t, "Bcrypt_compare", "wrong", hash); got != "No match" {
		t.Fatalf("Bcrypt compare wrong: %q", got)
	}
	got := hashesBRun(t, "Bcrypt_parse", hash)
	if !strings.HasPrefix(got, "Rounds: 10\nSalt: $2a$10$TFl9T48kpu6ZigD2jRH2m.\nPassword hash: ") || !strings.Contains(got, "Full hash: "+hash) {
		t.Fatalf("Bcrypt parse: %q", got)
	}
}

func TestHashesBArgon2(t *testing.T) {
	salt := map[string]any{"option": "UTF8", "string": "somesalt"}
	encoded := hashesBRun(t, "Argon2", "password", salt, float64(3), float64(4096), float64(1), float64(32), "Argon2i", "Encoded hash")
	if !strings.HasPrefix(encoded, "$argon2i$v=19$m=4096,t=3,p=1$c29tZXNhbHQ$") {
		t.Fatalf("Argon2 encoded: %q", encoded)
	}
	if got := hashesBRun(t, "Argon2_compare", "password", encoded); got != "Match: password" {
		t.Fatalf("Argon2 compare: %q", got)
	}
	if got := hashesBRun(t, "Argon2_compare", "wrong", encoded); got != "No match" {
		t.Fatalf("Argon2 compare wrong: %q", got)
	}
}
