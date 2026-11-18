package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"io"
	"strings"
	"testing"
)

func TestExtractorsExtra(t *testing.T) {
	cases := []struct {
		name, input, want string
		args              []any
	}{
		{"Strip IPv4 header", string(append([]byte{0x45}, append(make([]byte, 19), []byte("body")...)...)), "body", nil},
		{"Strip TCP header", string(append(append(make([]byte, 12), append([]byte{0x50}, make([]byte, 7)...)...), []byte("body")...)), "body", nil},
		{"Strip UDP header", string(append(make([]byte, 8), []byte("body")...)), "body", nil},
		{"Strip HTTP headers", "HTTP/1.1 200 OK\r\nA: b\r\n\r\nbody", "body", nil},
		{"Dechunk HTTP response", "4\r\nWiki\r\n5;ext=x\r\npedia\r\n0\r\n\r\n", "Wikipedia", nil},
		{"Encode NetBIOS Name", "A", "EB" + strings.Repeat("CA", 15), nil},
		{"Decode NetBIOS Name", "EB" + strings.Repeat("CA", 15), "A", nil},
		{"VarInt Encode", "300", string([]byte{0xac, 2}), nil},
		{"VarInt Decode", string([]byte{0xac, 2}), "300", nil},
		{"Fang URL", "hxxps[://]example[.]com", "https://example.com", nil},
	}
	reg := engine.NewRegistry()
	registerExtractorsExtra(reg)
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			op, ok := reg.Get(strings.ReplaceAll(tc.name, " ", "_"))
			if !ok || !op.Supported {
				t.Fatal("operation missing")
			}
			args, err := engine.FillArgs(op, tc.args)
			if err != nil {
				t.Fatal(err)
			}
			result, err := op.Runner(context.Background(), args, engine.FromString(tc.input), &engine.Env{Temp: temp})
			if err != nil {
				t.Fatal(err)
			}
			defer result.Close()
			got, err := io.ReadAll(result.Reader)
			if err != nil || string(got) != tc.want {
				t.Fatalf("got %q, error %v, want %q", got, err, tc.want)
			}
		})
	}
}
