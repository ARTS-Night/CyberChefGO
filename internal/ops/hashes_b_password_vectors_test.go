package ops

import (
	"bytes"
	"context"
	"encoding/hex"
	"testing"
)

func TestHashesBArgon2RFC9106(t *testing.T) {
	wants := []string{"512b391b6f1162975371d30919734294f868e3be3984f3c1a13a4db9fabe4acb", "c814d9d1dc7f37aa13f0d77f2494bda1c8de6b016dd388d29952a4c4672b6ce8", "0d640df58d78766c08c037a34a8b53c9d01ef0452d75b65eb52520e96b01e659"}
	for mode, want := range wants {
		got := hashesBArgon2WithSecret(bytes.Repeat([]byte{1}, 32), bytes.Repeat([]byte{2}, 16), bytes.Repeat([]byte{3}, 8), bytes.Repeat([]byte{4}, 12), 3, 32, 4, 32, mode)
		if hex.EncodeToString(got) != want {
			t.Errorf("mode %d: %x", mode, got)
		}
	}
}
func TestHashesBArgon2WithoutSecret(t *testing.T) {
	wants := []string{"ec886dd488507e8dc02073e188623174118797d4d7164c920f900e1a04086240", "4cd492b86d45580dbd3470cbaec29d3daa4f008ded92f9d73a3c4948af504e2e", "a39304746fad031df4e911a7f51b33081120391f342506f70f0ce824112fa561"}
	for mode, want := range wants {
		key := hashesBArgon2Key([]byte("password"), []byte("somesalt"), 2, 32, 2, 32, mode)
		if hex.EncodeToString(key) != want {
			t.Errorf("mode %d: %x", mode, key)
		}
		enc := hashesBArgon2Encode([]string{"Argon2d", "Argon2i", "Argon2id"}[mode], []byte("somesalt"), key, 2, 32, 2)
		if !hashesBArgon2Verify([]byte("password"), enc) || hashesBArgon2Verify([]byte("wrong"), enc) {
			t.Error("verify", mode)
		}
	}
}
func TestHashesBBcryptVector(t *testing.T) {
	for _, prefix := range []string{"2a", "2b"} {
		s := "$" + prefix + "$05$abcdefghijklmnopqrstuu0oImNDIy4flhldV9YqunRgBAePKmw7m"
		if !hashesBBcryptCompare(context.Background(), s, nil) || hashesBBcryptCompare(context.Background(), s, []byte("wrong")) {
			t.Error(s)
		}
		if c, e := hashesBBcryptCost(s); e != nil || c != 5 {
			t.Error(c, e)
		}
	}
	if _, e := hashesBBcryptCost("bad"); e == nil {
		t.Error("accepted malformed hash")
	}
}
