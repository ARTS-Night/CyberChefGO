package ops

import (
	"context"
	"crypto/sha256"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"sort"
	"strings"
)

type networkingExt struct {
	id   int
	data []byte
}

func registerNetworkingJA4(reg *engine.Registry) {
	for _, sv := range []bool{false, true} {
		server := sv
		name := "JA4 Fingerprint"
		opts := []string{"JA4", "JA4 Original Rendering", "JA4 Raw", "JA4 Raw Original Rendering", "All"}
		if server {
			name = "JA4Server Fingerprint"
			opts = []string{"JA4S", "JA4S Raw", "Both"}
		}
		networkingOp(reg, name, []engine.Ingredient{networkingOption("Input format", "Hex", "Base64", "Raw"), networkingOption("Output format", opts...)}, func(_ context.Context, a []any, b []byte) ([]byte, error) { return networkingJA4(a, b, server) })
	}
}
func networkingJA4(a []any, b []byte, server bool) ([]byte, error) {
	b, e := networkingBytes(b, engine.ArgString(a, 0, "Hex"))
	if e != nil {
		return nil, e
	}
	r := networkingReader{b: b}
	t, e := r.num(1)
	if e != nil || t != 22 {
		return nil, fmt.Errorf("not TLS handshake")
	}
	if _, e = r.take(2); e != nil {
		return nil, e
	}
	record, e := r.vector(2)
	if e != nil || r.pos != len(b) {
		return nil, fmt.Errorf("invalid TLS record length")
	}
	r = networkingReader{b: record}
	kind, e := r.num(1)
	want := 1
	if server {
		want = 2
	}
	if e != nil || kind != want {
		return nil, fmt.Errorf("unexpected TLS hello")
	}
	hello, e := r.vector(3)
	if e != nil || r.pos != len(record) {
		return nil, fmt.Errorf("invalid handshake length")
	}
	r = networkingReader{b: hello}
	version, e := r.num(2)
	if e != nil {
		return nil, e
	}
	if _, e = r.take(32); e != nil {
		return nil, e
	}
	if _, e = r.vector(1); e != nil {
		return nil, e
	}
	var c []byte
	if server {
		c, e = r.take(2)
	} else {
		c, e = r.vector(2)
	}
	if e != nil || len(c)%2 != 0 {
		return nil, fmt.Errorf("invalid cipher list")
	}
	if server {
		_, e = r.take(1)
	} else {
		_, e = r.vector(1)
	}
	if e != nil {
		return nil, e
	}
	var ext []networkingExt
	if r.pos < len(hello) {
		raw, e := r.vector(2)
		if e != nil || r.pos != len(hello) {
			return nil, fmt.Errorf("invalid extensions")
		}
		er := networkingReader{b: raw}
		for er.pos < len(raw) {
			id, e := er.num(2)
			if e != nil {
				return nil, e
			}
			v, e := er.vector(2)
			if e != nil {
				return nil, e
			}
			ext = append(ext, networkingExt{id, v})
		}
	}
	var ciphers, origExt, filteredExt, signatures []string
	for i := 0; i < len(c); i += 2 {
		v := int(binary.BigEndian.Uint16(c[i:]))
		if server || !networkingGrease(v) {
			ciphers = append(ciphers, fmt.Sprintf("%04x", v))
		}
	}
	sni := "i"
	alpn := "00"
	for _, x := range ext {
		if !server && networkingGrease(x.id) {
			continue
		}
		origExt = append(origExt, fmt.Sprintf("%04x", x.id))
		if x.id != 0 && x.id != 16 {
			filteredExt = append(filteredExt, fmt.Sprintf("%04x", x.id))
		}
		switch x.id {
		case 0:
			sni = "d"
		case 43:
			if server {
				if len(x.data) != 2 {
					return nil, fmt.Errorf("invalid TLS version")
				}
				version = int(binary.BigEndian.Uint16(x.data))
			} else {
				q := networkingReader{b: x.data}
				vs, err := q.vector(1)
				if err != nil || len(vs)%2 != 0 || q.pos != len(x.data) {
					return nil, fmt.Errorf("invalid supported versions")
				}
				version = 0
				for i := 0; i < len(vs); i += 2 {
					v := int(binary.BigEndian.Uint16(vs[i:]))
					if !networkingGrease(v) && v > version {
						version = v
					}
				}
			}
		case 16:
			q := networkingReader{b: x.data}
			list, err := q.vector(2)
			if err != nil {
				return nil, err
			}
			qr := networkingReader{b: list}
			val, err := qr.vector(1)
			if err != nil {
				return nil, err
			}
			if len(val) > 0 {
				f, l := val[0], val[len(val)-1]
				if networkingAlnum(f) && networkingAlnum(l) {
					alpn = string([]byte{f, l})
				} else {
					alpn = fmt.Sprintf("%x%x", f>>4, l&15)
				}
			}
		case 13:
			q := networkingReader{b: x.data}
			sig, err := q.vector(2)
			if err != nil || len(sig)%2 != 0 {
				return nil, fmt.Errorf("invalid signature algorithms")
			}
			for i := 0; i < len(sig); i += 2 {
				signatures = append(signatures, fmt.Sprintf("%04x", binary.BigEndian.Uint16(sig[i:])))
			}
		}
	}
	vers := map[int]string{0x304: "13", 0x303: "12", 0x302: "11", 0x301: "10", 0x300: "s3", 0x200: "s2", 0x100: "s1"}[version]
	if vers == "" {
		vers = "00"
	}
	count := func(n int) int {
		if n > 99 {
			return 99
		}
		return n
	}
	hash := func(s string) string { x := sha256.Sum256([]byte(s)); return fmt.Sprintf("%x", x[:6]) }
	if server {
		if len(ciphers) != 1 {
			return nil, fmt.Errorf("missing server cipher")
		}
		prefix := fmt.Sprintf("t%s%02d%s_%s_", vers, count(len(origExt)), alpn, ciphers[0])
		raw := strings.Join(origExt, ",")
		switch engine.ArgString(a, 1, "JA4S") {
		case "JA4S":
			return []byte(prefix + hash(raw)), nil
		case "JA4S Raw":
			return []byte(prefix + raw), nil
		case "Both":
			return []byte("JA4S:   " + prefix + hash(raw) + "\nJA4S_r: " + prefix + raw), nil
		default:
			return nil, fmt.Errorf("invalid output format")
		}
	}
	prefix := fmt.Sprintf("t%s%s%02d%02d%s_", vers, sni, count(len(ciphers)), count(len(origExt)), alpn)
	sortedCipher := append([]string(nil), ciphers...)
	sort.Strings(sortedCipher)
	sort.Strings(filteredExt)
	sc := strings.Join(sortedCipher, ",")
	oc := strings.Join(ciphers, ",")
	se := strings.Join(filteredExt, ",") + "_" + strings.Join(signatures, ",")
	oe := strings.Join(origExt, ",") + "_" + strings.Join(signatures, ",")
	normal := prefix + hash(sc) + "_" + hash(se)
	original := prefix + hash(oc) + "_" + hash(oe)
	raw := prefix + sc + "_" + se
	rawOriginal := prefix + oc + "_" + oe
	switch engine.ArgString(a, 1, "JA4") {
	case "JA4":
		return []byte(normal), nil
	case "JA4 Original Rendering":
		return []byte(original), nil
	case "JA4 Raw":
		return []byte(raw), nil
	case "JA4 Raw Original Rendering":
		return []byte(rawOriginal), nil
	case "All":
		return []byte(fmt.Sprintf("JA4:    %s\nJA4_o:  %s\nJA4_r:  %s\nJA4_ro: %s", normal, original, raw, rawOriginal)), nil
	default:
		return nil, fmt.Errorf("invalid output format")
	}
}
func networkingAlnum(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'A' && b <= 'Z' || b >= 'a' && b <= 'z'
}
