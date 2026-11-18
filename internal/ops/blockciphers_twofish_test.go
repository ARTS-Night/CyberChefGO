package ops

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestBlockciphersTwofishVectors(t *testing.T) {
	for _, v := range []struct {
		n    int
		want string
	}{{16, "9f589f5cf6122c32b6bfec2f2ae8c35a"}, {24, "efa71f788965bd4453f860178fc19101"}, {32, "57ff739d4dc92c1bd7fc01700cc8216f"}} {
		c, e := blockciphersNewTwofish(make([]byte, v.n))
		if e != nil {
			t.Fatal(e)
		}
		out := make([]byte, 16)
		c.Encrypt(out, out)
		if hex.EncodeToString(out) != v.want {
			t.Fatalf("key %d: %x", v.n, out)
		}
		c.Decrypt(out, out)
		if !bytes.Equal(out, make([]byte, 16)) {
			t.Fatalf("decrypt: %x", out)
		}
	}
}
