package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"
)

func networkingRun(fn func(context.Context, []any, []byte) ([]byte, error)) engine.Runner {
	return func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		b, e := io.ReadAll(io.LimitReader(in.Reader, materializeLimit+1))
		if e != nil {
			return nil, e
		}
		if int64(len(b)) > materializeLimit {
			return nil, engine.ErrLimitExceeded
		}
		out, e := fn(ctx, args, b)
		if e != nil {
			return nil, e
		}
		return engine.NewStream(bytes.NewReader(out), int64(len(out))), nil
	}
}
func networkingOp(reg *engine.Registry, name string, ing []engine.Ingredient, fn func(context.Context, []any, []byte) ([]byte, error)) {
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Networking", Description: name, Supported: true, InputType: "string", OutputType: "string", Mode: "materialize", Ingredients: ing, Runner: networkingRun(fn)})
}
func networkingOption(name string, values ...string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: values[0], Options: values}
}
func networkingBool(name string, v bool) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "boolean", Value: v}
}
func registerNetworking(reg *engine.Registry) {
	// Like upstream, these send the input away, so they never run by themselves.
	defer func() {
		for _, id := range []string{"HTTP_request", "DNS_over_HTTPS"} {
			reg.GetMust(id).ManualBake = true
		}
	}()
	registerNetworkingMore(reg)
	networkingOp(reg, "Parse UDP", []engine.Ingredient{networkingOption("Input format", "Hex", "Raw")}, networkingUDP)
	networkingOp(reg, "Parse URI", nil, networkingURI)
	networkingOp(reg, "Format MAC addresses", []engine.Ingredient{networkingOption("Output case", "Both", "Upper only", "Lower only"), networkingBool("No delimiter", true), networkingBool("Dash delimiter", true), networkingBool("Colon delimiter", true), networkingBool("Cisco style", false), networkingBool("IPv6 interface ID", false)}, networkingMAC)
	networkingOp(reg, "HTTP request", []engine.Ingredient{networkingOption("Method", "GET", "POST", "HEAD", "PUT", "PATCH", "DELETE", "CONNECT", "TRACE", "OPTIONS"), {Name: "URL", Type: "string", Value: ""}, {Name: "Headers", Type: "text", Value: ""}, networkingOption("Mode", "Cross-Origin Resource Sharing", "No CORS (limited to HEAD, GET or POST)"), networkingBool("Show response metadata", false)}, networkingHTTP)
	networkingOp(reg, "DNS over HTTPS", []engine.Ingredient{{Name: "Resolver", Type: "editableOption", Value: "https://dns.google.com/resolve", Options: []string{"https://dns.google.com/resolve", "https://cloudflare-dns.com/dns-query"}}, networkingOption("Request Type", "A", "AAAA", "ANAME", "CERT", "CNAME", "DNSKEY", "HTTPS", "IPSECKEY", "LOC", "MX", "NS", "OPENPGPKEY", "PTR", "RRSIG", "SIG", "SOA", "SPF", "SRV", "SSHFP", "TA", "TXT", "URI", "ANY"), networkingBool("Answer Data Only", false), networkingBool("Disable DNSSEC validation", false)}, networkingDNS)
}
func networkingUDP(_ context.Context, a []any, b []byte) ([]byte, error) {
	if engine.ArgString(a, 0, "Hex") == "Hex" {
		var err error
		b, err = hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
		if err != nil {
			return nil, err
		}
	} else if engine.ArgString(a, 0, "Hex") != "Raw" {
		return nil, fmt.Errorf("invalid input format")
	}
	if len(b) < 8 {
		return nil, fmt.Errorf("need 8 bytes for UDP header")
	}
	n := int(binary.BigEndian.Uint16(b[4:6]))
	if n < 8 || n > len(b) {
		return nil, fmt.Errorf("invalid UDP length")
	}
	v := map[string]any{"Source port": binary.BigEndian.Uint16(b), "Destination port": binary.BigEndian.Uint16(b[2:]), "Length": n, "Checksum": fmt.Sprintf("0x%x", b[6:8])}
	if n > 8 {
		v["Data"] = fmt.Sprintf("0x%x", b[8:n])
	}
	return json.MarshalIndent(v, "", "  ")
}
func networkingURI(_ context.Context, _ []any, b []byte) ([]byte, error) {
	u, e := url.Parse(strings.TrimSpace(string(b)))
	if e != nil {
		return nil, e
	}
	var s strings.Builder
	if u.Scheme != "" {
		fmt.Fprintf(&s, "Protocol:\t%s:\n", u.Scheme)
	}
	if u.User != nil {
		v, _ := url.QueryUnescape(u.User.String())
		fmt.Fprintf(&s, "Auth:\t\t%s\n", v)
	}
	if u.Hostname() != "" {
		fmt.Fprintf(&s, "Hostname:\t%s\n", strings.ToLower(u.Hostname()))
	}
	if u.Port() != "" {
		fmt.Fprintf(&s, "Port:\t\t%s\n", u.Port())
	}
	path := u.EscapedPath()
	if path == "" && u.Host != "" {
		path = "/"
	}
	if path != "" {
		fmt.Fprintf(&s, "Path name:\t%s\n", path)
	}
	q, e := url.ParseQuery(u.RawQuery)
	if e != nil {
		return nil, e
	}
	s.WriteString("Arguments:\n")
	keys := make([]string, 0, len(q))
	width := 0
	for k := range q {
		keys = append(keys, k)
		if len(k) > width {
			width = len(k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(&s, "\t%-*s", width, k)
		if v := strings.Join(q[k], ","); v != "" {
			fmt.Fprintf(&s, " = %s", v)
		}
		s.WriteByte('\n')
	}
	if u.Fragment != "" {
		fmt.Fprintf(&s, "Hash:\t\t#%s\n", u.EscapedFragment())
	}
	return []byte(s.String()), nil
}
func networkingMAC(_ context.Context, a []any, b []byte) ([]byte, error) {
	if len(b) == 0 {
		return []byte{}, nil
	}
	var out []string
	for _, m := range strings.FieldsFunc(strings.ToLower(string(b)), func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\r' || r == '\t' }) {
		clean := strings.NewReplacer(":", "", "-", "", ".", "").Replace(m)
		group := func(s, sep string, n int) string {
			var p []string
			for len(s) > n {
				p = append(p, s[:n])
				s = s[n:]
			}
			return strings.Join(append(p, s), sep)
		}
		vals := []string{clean, group(clean, "-", 2), group(clean, ":", 2), group(clean, ".", 4), ""}
		if engine.ArgBool(a, 5, false) {
			raw, e := hex.DecodeString(clean)
			if e != nil || len(raw) != 6 {
				return nil, fmt.Errorf("invalid MAC address %q", m)
			}
			raw[0] ^= 2
			vals[4] = group(hex.EncodeToString(append(append(raw[:3:3], 0xff, 0xfe), raw[3:]...)), ":", 4)
		}
		for i, v := range vals {
			if !engine.ArgBool(a, i+1, i < 3) {
				continue
			}
			switch engine.ArgString(a, 0, "Both") {
			case "Lower only":
				out = append(out, v)
			case "Upper only":
				out = append(out, strings.ToUpper(v))
			default:
				out = append(out, v, strings.ToUpper(v))
			}
		}
		out = append(out, "")
	}
	return []byte(strings.Join(out, "\n")), nil
}

const networkingResponseLimit = engine.Unlimited

func networkingFetch(ctx context.Context, method, addr string, body []byte, headers http.Header) ([]byte, *http.Response, error) {
	u, e := url.Parse(addr)
	if e != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, nil, fmt.Errorf("URL must use http or https")
	}
	req, e := http.NewRequestWithContext(ctx, method, addr, bytes.NewReader(body))
	if e != nil {
		return nil, nil, e
	}
	req.Header = headers
	client := http.Client{Timeout: 10 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) >= 10 {
			return fmt.Errorf("too many redirects")
		}
		if r.URL.Scheme != "http" && r.URL.Scheme != "https" {
			return fmt.Errorf("invalid redirect scheme")
		}
		return nil
	}}
	resp, e := client.Do(req)
	if e != nil {
		return nil, nil, e
	}
	defer resp.Body.Close()
	data, e := io.ReadAll(io.LimitReader(resp.Body, networkingResponseLimit+1))
	if e != nil {
		return nil, nil, e
	}
	if len(data) > networkingResponseLimit {
		return nil, nil, engine.ErrLimitExceeded
	}
	return data, resp, nil
}
func networkingHTTP(ctx context.Context, a []any, b []byte) ([]byte, error) {
	method := engine.ArgString(a, 0, "GET")
	addr := engine.ArgString(a, 1, "")
	if addr == "" {
		return []byte{}, nil
	}
	h := make(http.Header)
	for _, line := range strings.Split(engine.ArgString(a, 2, ""), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok || strings.TrimSpace(k) == "" {
			return nil, fmt.Errorf("invalid header %q", line)
		}
		h.Set(strings.TrimSpace(k), strings.TrimSpace(v))
	}
	if method == "GET" || method == "HEAD" {
		b = nil
	}
	data, r, e := networkingFetch(ctx, method, addr, b, h)
	if e != nil {
		return nil, e
	}
	if engine.ArgBool(a, 4, false) {
		var s strings.Builder
		fmt.Fprintf(&s, "####\n  Status: %s\n  Exposed headers:\n", r.Status)
		keys := make([]string, 0, len(r.Header))
		for k := range r.Header {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&s, "    %s: %s\n", strings.ToLower(k), strings.Join(r.Header.Values(k), ", "))
		}
		s.WriteString("####\n\n")
		data = append([]byte(s.String()), data...)
	}
	return data, nil
}
func networkingDNS(ctx context.Context, a []any, b []byte) ([]byte, error) {
	u, e := url.Parse(engine.ArgString(a, 0, "https://dns.google.com/resolve"))
	if e != nil {
		return nil, e
	}
	q := url.Values{}
	q.Set("name", string(b))
	q.Set("type", engine.ArgString(a, 1, "A"))
	q.Set("cd", fmt.Sprint(engine.ArgBool(a, 3, false)))
	u.RawQuery = q.Encode()
	h := make(http.Header)
	h.Set("Accept", "application/dns-json")
	data, _, e := networkingFetch(ctx, "GET", u.String(), nil, h)
	if e != nil {
		return nil, e
	}
	var obj map[string]json.RawMessage
	if e = json.Unmarshal(data, &obj); e != nil {
		return nil, e
	}
	if engine.ArgBool(a, 2, false) {
		var answers []struct {
			Data json.RawMessage `json:"data"`
		}
		if raw := obj["Answer"]; len(raw) > 0 {
			if e = json.Unmarshal(raw, &answers); e != nil {
				return nil, e
			}
		}
		v := make([]json.RawMessage, 0, len(answers))
		for _, x := range answers {
			if len(x.Data) == 0 {
				x.Data = json.RawMessage("null")
			}
			v = append(v, x.Data)
		}
		return json.MarshalIndent(v, "", "  ")
	}
	return json.MarshalIndent(obj, "", "  ")
}
