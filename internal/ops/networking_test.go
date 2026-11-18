package ops

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNetworkingUDP(t *testing.T) {
	b, e := networkingUDP(context.Background(), nil, []byte("00350050000b1234616263"))
	if e != nil {
		t.Fatal(e)
	}
	var v map[string]any
	if e = json.Unmarshal(b, &v); e != nil {
		t.Fatal(e)
	}
	if v["Source port"] != float64(53) || v["Destination port"] != float64(80) || v["Data"] != "0x616263" {
		t.Fatal(string(b))
	}
	if _, e = networkingUDP(context.Background(), nil, []byte("0001")); e == nil {
		t.Fatal("expected error")
	}
}
func TestNetworkingURI(t *testing.T) {
	b, e := networkingURI(context.Background(), nil, []byte("https://example.com:8443/a?x=1#f"))
	if e != nil {
		t.Fatal(e)
	}
	want := "Protocol:\thttps:\nHostname:\texample.com\nPort:\t\t8443\nPath name:\t/a\nArguments:\n\tx = 1\nHash:\t\t#f\n"
	if string(b) != want {
		t.Fatalf("%q", b)
	}
}
func TestNetworkingMAC(t *testing.T) {
	b, e := networkingMAC(context.Background(), []any{"Lower only", true, true, true, false, true}, []byte("00:11:22:33:44:55"))
	if e != nil {
		t.Fatal(e)
	}
	if string(b) != "001122334455\n00-11-22-33-44-55\n00:11:22:33:44:55\n0211:22ff:fe33:4455\n" {
		t.Fatalf("%q", b)
	}
}
func TestNetworkingHTTPDNS(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/dns" {
			if r.URL.Query().Get("name") != "example.com" || r.Header.Get("Accept") != "application/dns-json" {
				t.Error("bad query")
			}
			w.Write([]byte(`{"Answer":[{"data":"192.0.2.1"}]}`))
			return
		}
		w.Write([]byte("ok"))
	}))
	defer s.Close()
	b, e := networkingHTTP(context.Background(), []any{"GET", s.URL}, nil)
	if e != nil || string(b) != "ok" {
		t.Fatalf("%s %v", b, e)
	}
	b, e = networkingDNS(context.Background(), []any{s.URL + "/dns", "A", true}, []byte("example.com"))
	if e != nil || !strings.Contains(string(b), "192.0.2.1") {
		t.Fatalf("%s %v", b, e)
	}
	if _, _, e = networkingFetch(context.Background(), "GET", "file:///tmp/a", nil, nil); e == nil {
		t.Fatal("accepted file URL")
	}
}
func TestNetworkingResponseLimit(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(make([]byte, networkingResponseLimit+1)) }))
	defer s.Close()
	if _, _, err := networkingFetch(context.Background(), "GET", s.URL, nil, nil); err == nil {
		t.Fatal("expected response size error")
	}
}
