package ops

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"strings"
	"testing"
)

func TestNetworkingProtobufWire(t *testing.T) {
	ctx := context.Background()
	raw, _ := hex.DecodeString("0896011108070605040302011a036162632544332211")
	b, e := networkingProtoDecode(ctx, nil, raw)
	if e != nil {
		t.Fatal(e)
	}
	var obj map[string]any
	if e = json.Unmarshal(b, &obj); e != nil {
		t.Fatal(e)
	}
	if obj["1"] != float64(150) || obj["3"] != "abc" || obj["4"] != float64(0x11223344) {
		t.Fatal(string(b))
	}
	in := `{"1":150,"2":{"wire":1,"value":"72623859790382856"},"3":"abc","4":{"wire":5,"value":287454020}}`
	got, e := networkingProtoEncode(ctx, nil, []byte(in))
	if e != nil || hex.EncodeToString(got) != hex.EncodeToString(raw) {
		t.Fatalf("%x %v", got, e)
	}
	if _, e = networkingProtoDecode(ctx, nil, []byte{0x0a, 0x05, 0x01}); e == nil {
		t.Fatal("accepted truncated field")
	}
	if _, e = networkingProtoEncode(ctx, []any{"message X {}"}, []byte(`{}`)); e == nil {
		t.Fatal("accepted unsupported schema")
	}
}
func TestNetworkingProtobufCyberChefVector(t *testing.T) {
	raw, _ := hex.DecodeString("0d1c0000001203596f751a024d65202b2a0a0a066162633132331200")
	b, e := networkingProtoDecode(context.Background(), nil, raw)
	if e != nil {
		t.Fatal(e)
	}
	var v map[string]any
	if e = json.Unmarshal(b, &v); e != nil {
		t.Fatal(e)
	}
	if v["1"] != float64(28) || v["2"] != "You" || v["4"] != float64(43) || v["5"].(map[string]any)["1"] != "abc123" {
		t.Fatalf("%s", b)
	}
}
func TestNetworkingRemaining(t *testing.T) {
	ctx := context.Background()
	b, e := networkingIPRange(ctx, []any{false, true, false}, []byte("192.0.2.0/30"))
	if e != nil || string(b) != "192.0.2.0\n192.0.2.1\n192.0.2.2\n192.0.2.3" {
		t.Fatalf("%s %v", b, e)
	}
	b, e = networkingIPv6(ctx, nil, []byte("2001:db8::1"))
	if e != nil || !strings.Contains(string(b), "2001:0db8:0000:0000:0000:0000:0000:0001") {
		t.Fatalf("%s %v", b, e)
	}
	b, e = networkingTLS(ctx, nil, []byte{23, 3, 3, 0, 3, 1, 2, 3})
	if e != nil || !strings.Contains(string(b), `"value": "0x010203"`) {
		t.Fatalf("%s %v", b, e)
	}
	b, e = networkingUA(ctx, nil, []byte("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0 Safari/537.36"))
	if e != nil || !strings.Contains(string(b), "Name: Chrome\n    Version: 120.0") || !strings.Contains(string(b), "Architecture: amd64") {
		t.Fatalf("%s %v", b, e)
	}
}
func TestNetworkingTCPOptions(t *testing.T) {
	b, e := networkingTCP(context.Background(), nil, []byte("303900500000000100000000900204000000000001030307080a00000001000000020000"))
	if e != nil || !strings.Contains(string(b), `"Multiplier": 128`) || !strings.Contains(string(b), `"Current Timestamp": 1`) || !strings.Contains(string(b), `"Echo Reply": 2`) {
		t.Fatalf("%s %v", b, e)
	}
}
func TestNetworkingDefangPunctuation(t *testing.T) {
	b, e := networkingDefangURL(context.Background(), []any{true, true, true, "Only full URLs"}, []byte("See https://example.com/test, next."))
	if e != nil || string(b) != "See hxxps[://]example[.]com/test, next." {
		t.Fatalf("%s %v", b, e)
	}
	b, e = networkingDefangIP(context.Background(), nil, []byte("IP:192.0.2.1, next"))
	if e != nil || string(b) != "IP:192[.]0[.]2[.]1, next" {
		t.Fatalf("%s %v", b, e)
	}
}
