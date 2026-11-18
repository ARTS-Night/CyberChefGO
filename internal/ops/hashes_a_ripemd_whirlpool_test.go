package ops

import (
	"encoding/hex"
	"hash"
	"strings"
	"testing"
)

func TestHashesARIPEMDWhirlpool(t *testing.T) {
	ripemdVectors := []struct {
		name string
		bits int
		msg  string
		want string
	}{
		{"RIPEMD-160 empty", 160, "", "9c1185a5c5e9fc54612808977ee8f548b2258d31"},
		{"RIPEMD-160 abc", 160, "abc", "8eb208f7e05d987a9b044a8e98c6b087f15a0bfc"},
		{"RIPEMD-128 empty", 128, "", "cdf26213a150dc3ecb610f18f6b38b46"},
		{"RIPEMD-128 abc", 128, "abc", "c14a12199c66e4ba84636b0f69144c77"},
		{"RIPEMD-256 empty", 256, "", "02ba4c4e5f8ecd1877fc52d64d30e37a2d9774fb1e5d026380ae0168e3c5522d"},
		{"RIPEMD-256 abc", 256, "abc", "afbd6e228b9d8cbbcef5ca2d03e6dba10ac0bc7dcbe4680e1e42d2e975459b65"},
		{"RIPEMD-320 empty", 320, "", "22d65d5661536cdc75c1fdf5c6de7b41b9f27325ebc61e8557177d705a0ec880151c3a32a00899b8"},
		{"RIPEMD-320 abc", 320, "abc", "de4c01b3054f8930a79d09ae738e92301e5a17085beffdc1b8d116713e74f82fa942d64cdbc4682d"},
	}
	for _, tc := range ripemdVectors {
		t.Run(tc.name, func(t *testing.T) {
			h := newHashesARIPEMD(tc.bits)
			if _, err := h.Write([]byte(tc.msg)); err != nil {
				t.Fatal(err)
			}
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
		})
	}

	whirlpoolVectors := []struct {
		name    string
		variant string
		msg     string
		want    string
	}{
		{
			"Whirlpool empty",
			"Whirlpool",
			"",
			"19fa61d75522a4669b44e39c1d2e1726c530232130d407f89afee0964997f7a73e83be698b288febcf88e3e03c4f0757ea8964e59b63d93708b138cc42a66eb3",
		},
		{
			"Whirlpool a",
			"Whirlpool",
			"a",
			"8aca2602792aec6f11a67206531fb7d7f0dff59413145e6973c45001d0087b42d11bc645413aeff63a42391a39145a591a92200d560195e53b478584fdae231a",
		},
		{
			"Whirlpool abc",
			"Whirlpool",
			"abc",
			"4e2448a4c6f486bb16b6562c73b4020bf3043e3a731bce721ae1b303d97e6d4c7181eebdb6c57e277d0e34957114cbd6c797fc9d95d8b582d225292076d4eef5",
		},
		{
			"Whirlpool-T empty",
			"Whirlpool-T",
			"",
			"470f0409abaa446e49667d4ebe12a14387cedbd10dd17b8243cad550a089dc0feea7aa40f6c2aaab71c6ebd076e43c7cfca0ad32567897dcb5969861049a0f5a",
		},
		{
			"Whirlpool-T abc",
			"Whirlpool-T",
			"abc",
			"8afc0527dcc0a19623860ef2369d0e25de8ebe2abaa40f598afaf6b07c002ed73e4fc0fc220fd4f54f74b5d6b07aa57764c3dbdcc2cdd919d89fa8155a34b841",
		},
		{
			"Whirlpool-0 empty",
			"Whirlpool-0",
			"",
			"b3e1ab6eaf640a34f784593f2074416accd3b8e62c620175fca0997b1ba2347339aa0d79e754c308209ea36811dfa40c1c32f1a2b9004725d987d3635165d3c8",
		},
		{
			"Whirlpool-0 abc",
			"Whirlpool-0",
			"abc",
			"54ee18b0bbd4dd38a211699f2829793156e5842df502a2a25995c6c541f28cc050ff57d4af772dee7cedcc4c34c3b8ec06446c6657f2f36c2c06464399879b86",
		},
	}
	// These OpenSSL cross-checks exercise the 256-bit length padding boundary.
	whirlpoolVectors = append(whirlpoolVectors,
		struct{ name, variant, msg, want string }{"Whirlpool 31 bytes", "Whirlpool", strings.Repeat("a", 31), "698d25826e50bfd1f4e67a1ddbe0d40fac00c4b8f49bd17f706e2f4c5c813249a8a2b771acec2a7425c20406acbc672a2bc83a62150af78f0d804d382658af05"},
		struct{ name, variant, msg, want string }{"Whirlpool 32 bytes", "Whirlpool", strings.Repeat("a", 32), "661fe85e302a100bc85048438a734d219e0c006c8464f10eb2281194db21d3b236fabb497818f63511a63be7e1c5ea4009a0f937040f4bc080a68a2fff589dab"},
		struct{ name, variant, msg, want string }{"Whirlpool 64 bytes", "Whirlpool", strings.Repeat("a", 64), "3ab1400670b9c37bc24274578aac331eb7150167c598c6c247bcdd8ae54be548470fcdc3718f276cebc324d2c9b35b6b4748d9a26985d9b79563f7e2890da38a"},
	)
	for _, tc := range whirlpoolVectors {
		t.Run(tc.name, func(t *testing.T) {
			h := newHashesAWhirlpool(tc.variant, 10)
			if _, err := h.Write([]byte(tc.msg)); err != nil {
				t.Fatal(err)
			}
			if got := hex.EncodeToString(h.Sum(nil)); got != tc.want {
				t.Fatalf("got  %s\nwant %s", got, tc.want)
			}
		})
	}

	// Split writes must produce the same digest as a single write.
	t.Run("chunked writes", func(t *testing.T) {
		msg := []byte("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
		for _, makeHash := range []func() hash.Hash{
			func() hash.Hash { return newHashesARIPEMD(160) },
			func() hash.Hash { return newHashesAWhirlpool("Whirlpool", 10) },
		} {
			a, b := makeHash(), makeHash()
			if _, err := a.Write(msg); err != nil {
				t.Fatal(err)
			}
			for i := 0; i < len(msg); {
				j := i + 7
				if j > len(msg) {
					j = len(msg)
				}
				if _, err := b.Write(msg[i:j]); err != nil {
					t.Fatal(err)
				}
				i = j
			}
			if hex.EncodeToString(a.Sum(nil)) != hex.EncodeToString(b.Sum(nil)) {
				t.Fatal("chunked and single writes differ")
			}
		}
	})
}
