package ops

import (
	"context"
	"crypto/md5"
	"cyberchefgo/internal/engine"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math/big"
	"net"
	"net/netip"
	"regexp"
	"sort"
	"strings"
)

func registerNetworkingMore(reg *engine.Registry) {
	registerNetworkingRemaining(reg)
	registerNetworkingJA4(reg)
	networkingOp(reg, "Parse IPv4 header", []engine.Ingredient{networkingOption("Input format", "Hex", "Raw"), networkingOption("Output format", "Table", "Data (hex)", "Data (raw)")}, networkingIPv4Header)
	networkingOp(reg, "Defang URL", []engine.Ingredient{networkingBool("Escape dots", true), networkingBool("Escape http", true), networkingBool("Escape ://", true), networkingOption("Process", "Valid domains and full URLs", "Only full URLs", "Everything")}, networkingDefangURL)
	networkingOp(reg, "Defang IP Addresses", nil, networkingDefangIP)
	networkingOp(reg, "Parse TCP", []engine.Ingredient{networkingOption("Input format", "Hex", "Raw")}, networkingTCP)
	networkingOp(reg, "IPv6 Transition Addresses", []engine.Ingredient{networkingBool("Ignore ranges", true), networkingBool("Remove headers", false)}, networkingTransition)
	networkingOp(reg, "Parse Ethernet frame", []engine.Ingredient{networkingOption("Input type", "Raw", "Hex"), networkingOption("Return type", "Text output", "Packet data", "Packet data (hex)")}, networkingEthernet)
	networkingOp(reg, "Group IP addresses", []engine.Ingredient{networkingOption("Delimiter", "Line feed", "CRLF", "Space", "Comma", "Semi-colon"), {Name: "Subnet (CIDR)", Type: "number", Value: 24}, networkingBool("Only show the subnets", false)}, networkingGroupIP)
	for _, server := range []bool{false, true} {
		n := "HASSH Client Fingerprint"
		if server {
			n = "HASSH Server Fingerprint"
		}
		s := server
		networkingOp(reg, n, []engine.Ingredient{networkingOption("Input format", "Hex", "Base64", "Raw"), networkingOption("Output format", "Hash digest", "HASSH algorithms string", "Full details")}, func(ctx context.Context, a []any, b []byte) ([]byte, error) { return networkingHASSH(a, b, s) })
	}
	for _, server := range []bool{false, true} {
		n := "JA3 Fingerprint"
		label := "JA3 string"
		if server {
			n = "JA3S Fingerprint"
			label = "JA3S string"
		}
		s := server
		networkingOp(reg, n, []engine.Ingredient{networkingOption("Input format", "Hex", "Base64", "Raw"), networkingOption("Output format", "Hash digest", label, "Full details")}, func(ctx context.Context, a []any, b []byte) ([]byte, error) { return networkingJA3(a, b, s) })
	}
}
func networkingBytes(b []byte, format string) ([]byte, error) {
	switch format {
	case "Raw":
		return b, nil
	case "Hex":
		return hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
	case "Base64":
		return base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	default:
		return nil, fmt.Errorf("invalid input format")
	}
}
func networkingEthernet(_ context.Context, a []any, b []byte) ([]byte, error) {
	b, e := networkingBytes(b, engine.ArgString(a, 0, "Raw"))
	if e != nil {
		return nil, e
	}
	if len(b) < 14 {
		return nil, fmt.Errorf("truncated Ethernet frame")
	}
	p := 12
	var tags []string
	for {
		if p+2 > len(b) {
			return nil, fmt.Errorf("truncated Ethernet type")
		}
		typ := binary.BigEndian.Uint16(b[p:])
		p += 2
		if typ != 0x8100 && typ != 0x88a8 {
			break
		}
		if p+2 > len(b) {
			return nil, fmt.Errorf("truncated VLAN tag")
		}
		tags = append(tags, fmt.Sprint(binary.BigEndian.Uint16(b[p:])&4095))
		p += 2
	}
	switch engine.ArgString(a, 1, "Text output") {
	case "Packet data":
		return b[p:], nil
	case "Packet data (hex)":
		return []byte(hex.EncodeToString(b[p:])), nil
	case "Text output":
		s := fmt.Sprintf("Source MAC: %s\nDestination MAC: %s\n", networkingMACString(b[6:12]), networkingMACString(b[:6]))
		if len(tags) > 0 {
			s += "VLAN: " + strings.Join(tags, ", ") + "\n"
		}
		return []byte(s + "Data:\n" + hex.EncodeToString(b[p:])), nil
	default:
		return nil, fmt.Errorf("invalid return type")
	}
}
func networkingMACString(b []byte) string {
	p := make([]string, len(b))
	for i, v := range b {
		p[i] = fmt.Sprintf("%02x", v)
	}
	return strings.Join(p, ":")
}
func networkingGroupIP(ctx context.Context, a []any, b []byte) ([]byte, error) {
	delims := map[string]string{"Line feed": "\n", "CRLF": "\r\n", "Space": " ", "Comma": ",", "Semi-colon": ";"}
	d, ok := delims[engine.ArgString(a, 0, "Line feed")]
	if !ok {
		return nil, fmt.Errorf("invalid delimiter")
	}
	bits := engine.ArgInt(a, 1, 24)
	if bits < 0 || bits > 127 {
		return nil, fmt.Errorf("invalid subnet length")
	}
	groups := map[netip.Prefix][]netip.Addr{}
	for _, s := range strings.Split(string(b), d) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		ip, e := netip.ParseAddr(strings.TrimSpace(s))
		if e != nil {
			continue
		}
		n := bits
		if ip.Is4() && n > 32 {
			n = 32
		}
		p := netip.PrefixFrom(ip, n).Masked()
		groups[p] = append(groups[p], ip)
	}
	keys := make([]netip.Prefix, 0, len(groups))
	for p := range groups {
		keys = append(keys, p)
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].Addr().Less(keys[j].Addr()) })
	var out strings.Builder
	for _, p := range keys {
		fmt.Fprintf(&out, "%s/%d\n", p.Addr(), bits)
		if !engine.ArgBool(a, 2, false) {
			sort.SliceStable(groups[p], func(i, j int) bool { return groups[p][i].Less(groups[p][j]) })
			for _, ip := range groups[p] {
				fmt.Fprintf(&out, "  %s\n", ip)
			}
			out.WriteByte('\n')
		}
	}
	return []byte(out.String()), nil
}

type networkingReader struct {
	b   []byte
	pos int
}

func (r *networkingReader) take(n int) ([]byte, error) {
	if n < 0 || n > len(r.b)-r.pos {
		return nil, fmt.Errorf("truncated packet")
	}
	v := r.b[r.pos : r.pos+n]
	r.pos += n
	return v, nil
}
func (r *networkingReader) num(n int) (int, error) {
	b, e := r.take(n)
	if e != nil {
		return 0, e
	}
	v := 0
	for _, x := range b {
		v = v<<8 | int(x)
	}
	return v, nil
}
func (r *networkingReader) vector(n int) ([]byte, error) {
	length, e := r.num(n)
	if e != nil {
		return nil, e
	}
	return r.take(length)
}
func networkingHASSH(a []any, b []byte, server bool) ([]byte, error) {
	b, e := networkingBytes(b, engine.ArgString(a, 0, "Hex"))
	if e != nil {
		return nil, e
	}
	r := networkingReader{b: b}
	n, e := r.num(4)
	if e != nil || n != len(b)-4 {
		return nil, fmt.Errorf("invalid SSH packet length")
	}
	pad, e := r.num(1)
	if e != nil || pad < 4 || pad > n-1 {
		return nil, fmt.Errorf("invalid SSH padding")
	}
	code, e := r.num(1)
	if e != nil || code != 20 {
		return nil, fmt.Errorf("not SSH KEXINIT")
	}
	if _, e = r.take(16); e != nil {
		return nil, e
	}
	lists := make([]string, 10)
	for i := range lists {
		v, err := r.vector(4)
		if err != nil {
			return nil, err
		}
		lists[i] = string(v)
	}
	if _, e = r.take(5 + pad); e != nil || r.pos != len(b) {
		return nil, fmt.Errorf("invalid KEXINIT length")
	}
	idx := 2
	direction := "Client to Server"
	if server {
		idx = 3
		direction = "Server to Client"
	}
	parts := []string{lists[0], lists[idx], lists[idx+2], lists[idx+4]}
	v := strings.Join(parts, ";")
	hash := fmt.Sprintf("%x", md5.Sum([]byte(v)))
	switch engine.ArgString(a, 1, "Hash digest") {
	case "HASSH algorithms string":
		return []byte(v), nil
	case "Full details":
		return []byte(fmt.Sprintf("Hash digest:\n%s\n\nFull HASSH algorithms string:\n%s\n\nKey Exchange Algorithms:\n%s\nEncryption Algorithms %s:\n%s\nMAC Algorithms %s:\n%s\nCompression Algorithms %s:\n%s", hash, v, parts[0], direction, parts[1], direction, parts[2], direction, parts[3])), nil
	case "Hash digest":
		return []byte(hash), nil
	default:
		return nil, fmt.Errorf("invalid output format")
	}
}
func networkingJA3(a []any, b []byte, server bool) ([]byte, error) {
	b, e := networkingBytes(b, engine.ArgString(a, 0, "Hex"))
	if e != nil {
		return nil, e
	}
	r := networkingReader{b: b}
	typ, e := r.num(1)
	if e != nil || typ != 22 {
		return nil, fmt.Errorf("not a TLS handshake record")
	}
	if _, e = r.take(2); e != nil {
		return nil, e
	}
	rec, e := r.vector(2)
	if e != nil || r.pos != len(b) {
		return nil, fmt.Errorf("invalid TLS record length")
	}
	h := networkingReader{b: rec}
	kind, e := h.num(1)
	expected := 1
	if server {
		expected = 2
	}
	if e != nil || kind != expected {
		return nil, fmt.Errorf("unexpected TLS hello")
	}
	payload, e := h.vector(3)
	if e != nil || h.pos != len(rec) {
		return nil, fmt.Errorf("invalid TLS handshake length")
	}
	p := networkingReader{b: payload}
	version, e := p.num(2)
	if e != nil {
		return nil, e
	}
	if _, e = p.take(32); e != nil {
		return nil, e
	}
	if _, e = p.vector(1); e != nil {
		return nil, e
	}
	var cs []byte
	if server {
		cs, e = p.take(2)
	} else {
		cs, e = p.vector(2)
	}
	if e != nil || len(cs)%2 != 0 {
		return nil, fmt.Errorf("invalid cipher suites")
	}
	var ciphers []string
	for i := 0; i < len(cs); i += 2 {
		v := int(binary.BigEndian.Uint16(cs[i:]))
		if server || !networkingGrease(v) {
			ciphers = append(ciphers, fmt.Sprint(v))
		}
	}
	if server {
		_, e = p.take(1)
	} else {
		_, e = p.vector(1)
	}
	if e != nil {
		return nil, e
	}
	var exts, curves, points []string
	if p.pos < len(p.b) {
		ext, e := p.vector(2)
		if e != nil || p.pos != len(p.b) {
			return nil, fmt.Errorf("invalid TLS extensions")
		}
		er := networkingReader{b: ext}
		for er.pos < len(ext) {
			id, e := er.num(2)
			if e != nil {
				return nil, e
			}
			data, e := er.vector(2)
			if e != nil {
				return nil, e
			}
			if server || !networkingGrease(id) {
				exts = append(exts, fmt.Sprint(id))
			}
			if !server && (id == 10 || id == 11) {
				dr := networkingReader{b: data}
				w := 2
				if id == 11 {
					w = 1
				}
				v, e := dr.vector(w)
				if e != nil || dr.pos != len(data) || len(v)%w != 0 {
					return nil, fmt.Errorf("invalid TLS group extension")
				}
				for j := 0; j < len(v); j += w {
					value := int(v[j])
					if w == 2 {
						value = int(binary.BigEndian.Uint16(v[j:]))
					}
					if !networkingGrease(value) {
						if id == 10 {
							curves = append(curves, fmt.Sprint(value))
						} else {
							points = append(points, fmt.Sprint(value))
						}
					}
				}
			}
		}
	}
	parts := []string{fmt.Sprint(version), strings.Join(ciphers, "-"), strings.Join(exts, "-")}
	label := "JA3"
	if server {
		label = "JA3S"
	} else {
		parts = append(parts, strings.Join(curves, "-"), strings.Join(points, "-"))
	}
	v := strings.Join(parts, ",")
	hash := fmt.Sprintf("%x", md5.Sum([]byte(v)))
	switch engine.ArgString(a, 1, "Hash digest") {
	case label + " string":
		return []byte(v), nil
	case "Full details":
		if server {
			return []byte(fmt.Sprintf("Hash digest:\n%s\n\nFull JA3S string:\n%s\n\nTLS Version:\n%s\nCipher Suite:\n%s\nExtensions:\n%s", hash, v, parts[0], parts[1], parts[2])), nil
		}
		return []byte(fmt.Sprintf("Hash digest:\n%s\n\nFull JA3 string:\n%s\n\nTLS Version:\n%s\nCipher Suites:\n%s\nExtensions:\n%s\nElliptic Curves:\n%s\nElliptic Curve Point Formats:\n%s", hash, v, parts[0], parts[1], parts[2], parts[3], parts[4])), nil
	case "Hash digest":
		return []byte(hash), nil
	default:
		return nil, fmt.Errorf("invalid output format")
	}
}
func networkingGrease(n int) bool { return n&0x0f0f == 0x0a0a && n>>8 == n&255 }

func networkingTransition(ctx context.Context, a []any, b []byte) ([]byte, error) {
	var out strings.Builder
	header := !engine.ArgBool(a, 1, false)
	for _, line := range strings.Split(string(b), "\n") {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		s := strings.TrimSpace(line)
		if s == "" {
			continue
		}
		if strings.Contains(s, "/") && engine.ArgBool(a, 0, true) {
			continue
		}
		ranged := false
		if p, e := netip.ParsePrefix(s); e == nil {
			if !p.Addr().Is4() || p.Bits() != 24 {
				return nil, fmt.Errorf("only IPv4 /24 ranges are supported")
			}
			s = p.Masked().Addr().String()
			ranged = true
		}
		ip, e := netip.ParseAddr(s)
		if e == nil && ip.Is4() {
			v := ip.As4()
			suffix := fmt.Sprintf("%02x%02x", v[2], v[3])
			r := ""
			r6 := "/48"
			if ranged {
				suffix = fmt.Sprintf("%02x00", v[2])
				r = "/120"
				r6 = "/40"
			}
			pair := fmt.Sprintf("%02x%02x", v[0], v[1])
			for _, item := range [][2]string{{"6to4: ", "2002:" + pair + ":" + suffix + "::" + r6}, {"IPv4 Mapped: ", "::ffff:" + pair + ":" + suffix + r}, {"IPv4 Translated: ", "::ffff:0:" + pair + ":" + suffix + r}, {"Nat 64: ", "64:ff9b::" + pair + ":" + suffix + r}} {
				if header {
					out.WriteString(item[0])
				}
				out.WriteString(item[1] + "\n")
			}
			continue
		}
		if mac, e := net.ParseMAC(s); e == nil && len(mac) == 6 {
			mac[0] ^= 2
			if header {
				out.WriteString("EUI-64 Interface ID: ")
			}
			fmt.Fprintf(&out, "%02x%02x:%02xff:fe%02x:%02x%02x", mac[0], mac[1], mac[2], mac[3], mac[4], mac[5])
			continue
		}
		if e != nil || !ip.Is6() {
			return nil, fmt.Errorf("invalid IPv4, IPv6 or MAC address %q", s)
		}
		v := ip.As16()
		var v4 [4]byte
		found := false
		if v[0] == 0x20 && v[1] == 2 {
			copy(v4[:], v[2:6])
			found = true
		} else if ip.Is4In6() || netip.MustParsePrefix("::ffff:0:0:0/96").Contains(ip) || netip.MustParsePrefix("64:ff9b::/96").Contains(ip) {
			copy(v4[:], v[12:])
			found = true
		}
		if found {
			if header {
				out.WriteString("IPv4: ")
			}
			out.WriteString(netip.AddrFrom4(v4).String() + "\n")
		} else if v[11] == 0xff && v[12] == 0xfe {
			if header {
				out.WriteString("Mac Address: ")
			}
			fmt.Fprintf(&out, "%02X:%02X:%02X:%02X:%02X:%02X\n", v[8]^2, v[9], v[10], v[13], v[14], v[15])
		}
	}
	return []byte(out.String()), nil
}

func networkingTCP(_ context.Context, a []any, b []byte) ([]byte, error) {
	b, e := networkingBytes(b, engine.ArgString(a, 0, "Hex"))
	if e != nil {
		return nil, e
	}
	if len(b) < 20 {
		return nil, fmt.Errorf("need at least 20 bytes for TCP header")
	}
	n := int(b[12]>>4) * 4
	if n < 20 || n > len(b) {
		return nil, fmt.Errorf("invalid TCP header length")
	}
	flags := map[string]any{"Reserved": fmt.Sprintf("%03b", (b[12]>>1)&7), "NS": b[12] & 1}
	for i, name := range []string{"FIN", "SYN", "RST", "PSH", "ACK", "URG", "ECE", "CWR"} {
		flags[name] = (b[13] >> i) & 1
	}
	window := int(binary.BigEndian.Uint16(b[14:16]))
	v := map[string]any{"Source port": binary.BigEndian.Uint16(b), "Destination port": binary.BigEndian.Uint16(b[2:]), "Sequence number": binary.BigEndian.Uint32(b[4:]), "Acknowledgement number": binary.BigEndian.Uint32(b[8:]), "Data offset": fmt.Sprintf("%d (%d bytes)", n/4, n), "Flags": flags, "Checksum": fmt.Sprintf("0x%x", b[16:18]), "Urgent pointer": fmt.Sprintf("0x%x", b[18:20])}
	shift := uint(0)
	if n > 20 {
		opts := map[string]any{}
		names := map[byte]string{0: "End of Option List", 1: "No-Operation", 2: "Maximum Segment Size", 3: "Window Scale", 4: "SACK Permitted", 5: "SACK", 6: "Echo (obsoleted by option 8)", 7: "Echo Reply (obsoleted by option 8)", 8: "Timestamps", 9: "Partial Order Connection Permitted (obsolete)", 10: "Partial Order Service Profile (obsolete)", 11: "CC (obsolete)", 12: "CC.NEW (obsolete)", 13: "CC.ECHO (obsolete)", 14: "TCP Alternate Checksum Request (obsolete)", 15: "TCP Alternate Checksum Data (obsolete)", 16: "Skeeter", 17: "Bubba", 18: "Trailer Checksum Option", 19: "MD5 Signature Option (obsoleted by option 29)", 20: "SCPS Capabilities", 21: "Selective Negative Acknowledgements", 22: "Record Boundaries", 23: "Corruption experienced", 24: "SNAP", 25: "Unassigned (released 2000-12-18)", 26: "TCP Compression Filter", 27: "Quick-Start Response", 28: "User Timeout Option (also, other known unauthorized use)", 29: "TCP Authentication Option (TCP-AO)", 30: "Multipath TCP (MPTCP)", 69: "Encryption Negotiation (TCP-ENO)", 70: "Reserved (known unauthorized use without proper IANA assignment)", 76: "Reserved (known unauthorized use without proper IANA assignment)", 77: "Reserved (known unauthorized use without proper IANA assignment)", 78: "Reserved (known unauthorized use without proper IANA assignment)", 253: "RFC3692-style Experiment 1 (also improperly used for shipping products) ", 254: "RFC3692-style Experiment 2 (also improperly used for shipping products) "}
		for p := 20; p < n; {
			kind := b[p]
			p++
			name, ok := names[kind]
			if !ok {
				name = "Reserved"
			}
			o := map[string]any{"Kind": kind}
			if kind > 1 {
				if p >= n {
					return nil, fmt.Errorf("truncated TCP option")
				}
				l := int(b[p])
				p++
				if l < 2 || p+l-2 > n {
					return nil, fmt.Errorf("invalid TCP option length")
				}
				o["Length"] = l
				data := b[p : p+l-2]
				p += l - 2
				if len(data) > 0 {
					if kind == 3 {
						if len(data) == 1 {
							shift = uint(data[0])
							o["Value"] = map[string]any{"Shift count": data[0], "Multiplier": int32(1 << (shift & 31))}
						} else {
							o["Value"] = fmt.Sprintf("Error: Window Scale should be one byte long (received 0x%x)", data)
						}
					} else if kind == 8 {
						if len(data) == 8 {
							o["Value"] = map[string]any{"Current Timestamp": binary.BigEndian.Uint32(data), "Echo Reply": binary.BigEndian.Uint32(data[4:])}
						} else {
							o["Value"] = fmt.Sprintf("Error: Timestamp field should be 8 bytes long (received 0x%x)", data)
						}
					} else if kind == 14 {
						label := map[byte]string{0: "TCP Checksum", 1: "8-bit Fletchers's algorithm", 2: "16-bit Fletchers's algorithm", 3: "Redundant Checksum Avoidance"}[data[0]]
						if label == "" {
							label = "undefined"
						}
						o["Value"] = fmt.Sprintf("%s (0x%x)", label, data)
					} else if len(data) <= 4 {
						var x uint32
						for _, c := range data {
							x = x<<8 | uint32(c)
						}
						o["Value"] = x
					} else {
						o["Value"] = fmt.Sprintf("0x%x", data)
					}
				}
			}
			opts[name] = o
		}
		v["Options"] = opts
	}
	v["Window size"] = fmt.Sprintf("%d (Scaled: %s)", window, new(big.Int).Lsh(big.NewInt(int64(window)), shift).String())
	if n < len(b) {
		v["Data"] = fmt.Sprintf("0x%x", b[n:])
	}
	return json.MarshalIndent(v, "", "  ")
}

var networkingURLPattern = regexp.MustCompile(`(?i)[a-z]+://[-\w]+(?:\.\w[-\w]*)+(?::\d+)?(?:/[^.!,?"<>\[\]{}\s\x7f-\xff]*(?:[.!,?]+[^.!,?"<>\[\]{}\s\x7f-\xff]+)*)?`)
var networkingDomainPattern = regexp.MustCompile(`(?i)\b(?:[a-z0-9]+(?:-[a-z0-9]+)*\.)+[a-z]{2,63}\b`)
var networkingIPv4Pattern = regexp.MustCompile(`(?:[0-9]{1,3}\.){3}[0-9]{1,3}(?:/\d{1,2})?`)
var networkingIPv6Pattern = regexp.MustCompile(`(?:[0-9A-Fa-f]{0,4}:){2,7}[0-9A-Fa-f]{0,4}`)
var networkingHTTPPattern = regexp.MustCompile(`(?i)http`)

func networkingDefangURL(_ context.Context, a []any, b []byte) ([]byte, error) {
	f := func(s string) string {
		if engine.ArgBool(a, 0, true) {
			s = strings.ReplaceAll(s, ".", "[.]")
		}
		if engine.ArgBool(a, 1, true) {
			s = networkingHTTPPattern.ReplaceAllString(s, "hxxp")
		}
		if engine.ArgBool(a, 2, true) {
			s = strings.ReplaceAll(s, "://", "[://]")
		}
		return s
	}
	s := string(b)
	switch engine.ArgString(a, 3, "Valid domains and full URLs") {
	case "Everything":
		s = f(s)
	case "Only full URLs":
		s = networkingURLPattern.ReplaceAllStringFunc(s, f)
	case "Valid domains and full URLs":
		s = networkingURLPattern.ReplaceAllStringFunc(s, f)
		s = networkingDomainPattern.ReplaceAllStringFunc(s, f)
	default:
		return nil, fmt.Errorf("invalid process option")
	}
	return []byte(s), nil
}
func networkingDefangIP(_ context.Context, _ []any, b []byte) ([]byte, error) {
	s := networkingIPv4Pattern.ReplaceAllStringFunc(string(b), func(s string) string {
		addr := strings.SplitN(s, "/", 2)[0]
		ip, e := netip.ParseAddr(addr)
		if e != nil || !ip.Is4() {
			return s
		}
		return strings.ReplaceAll(s, ".", "[.]")
	})
	s = networkingIPv6Pattern.ReplaceAllStringFunc(s, func(s string) string {
		ip, e := netip.ParseAddr(s)
		if e != nil || !ip.Is6() {
			return s
		}
		return strings.ReplaceAll(s, ":", "[:]")
	})
	return []byte(s), nil
}

func networkingIPv4Header(_ context.Context, a []any, b []byte) ([]byte, error) {
	b, e := networkingBytes(b, engine.ArgString(a, 0, "Hex"))
	if e != nil {
		return nil, e
	}
	if len(b) < 20 {
		return nil, fmt.Errorf("truncated IPv4 header")
	}
	n := int(b[0]&15) * 4
	if b[0]>>4 != 4 || n < 20 || n > len(b) {
		return nil, fmt.Errorf("invalid IPv4 header")
	}
	data := b[n:]
	switch engine.ArgString(a, 1, "Table") {
	case "Data (hex)":
		return []byte(hex.EncodeToString(data)), nil
	case "Data (raw)":
		return data, nil
	case "Table":
	default:
		return nil, fmt.Errorf("invalid output format")
	}
	var sum uint32
	for i := 0; i < n; i += 2 {
		sum += uint32(binary.BigEndian.Uint16(b[i:]))
	}
	for sum>>16 != 0 {
		sum = (sum & 65535) + (sum >> 16)
	}
	checksum := binary.BigEndian.Uint16(b[10:12])
	check := fmt.Sprintf("%04x (correct)", checksum)
	if sum != 65535 {
		correct := uint32(checksum) + (^sum & 65535)
		for correct>>16 != 0 {
			correct = (correct & 65535) + (correct >> 16)
		}
		check = fmt.Sprintf("%04x (incorrect, should be %04x)", checksum, correct)
	}
	length := int(binary.BigEndian.Uint16(b[2:4]))
	id := binary.BigEndian.Uint16(b[4:6])
	frag := binary.BigEndian.Uint16(b[6:8])
	flags := frag >> 13
	proto := map[byte][2]string{1: {"Internet Control Message", "ICMP"}, 6: {"Transmission Control", "TCP"}, 17: {"User Datagram", "UDP"}}[b[9]]
	src := netip.AddrFrom4([4]byte{b[12], b[13], b[14], b[15]})
	dst := netip.AddrFrom4([4]byte{b[16], b[17], b[18], b[19]})
	s := fmt.Sprintf(`<table class='table table-hover table-sm table-bordered table-nonfluid'><tr><th>Field</th><th>Value</th></tr>
<tr><td>Version</td><td>4</td></tr>
<tr><td>Internet Header Length (IHL)</td><td>%d (%d bytes)</td></tr>
<tr><td>Differentiated Services Code Point (DSCP)</td><td>%d</td></tr>
<tr><td>Explicit Congestion Notification (ECN)</td><td>%d</td></tr>
<tr><td>Total length</td><td>%d bytes
  IP header: %d bytes
  Data: %d bytes</td></tr>
<tr><td>Identification</td><td>0x%x (%d)</td></tr>
<tr><td>Flags</td><td>0x%02x
  Reserved bit:%d (must be 0)
  Don't fragment:%d
  More fragments:%d</td></tr>
<tr><td>Fragment offset</td><td>%d</td></tr>
<tr><td>Time-To-Live</td><td>%d</td></tr>
<tr><td>Protocol</td><td>%d, %s (%s)</td></tr>
<tr><td>Header checksum</td><td>%s</td></tr>
<tr><td>Source IP address</td><td>%s</td></tr>
<tr><td>Destination IP address</td><td>%s</td></tr>
<tr><td>Data (hex)</td><td>%x</td></tr>`, n/4, n, b[1]>>2, b[1]&3, length, n, length-n, id, id, flags, flags>>2, (flags>>1)&1, flags&1, frag&8191, b[8], b[9], proto[0], proto[1], check, src, dst, data)
	if n > 20 {
		s += fmt.Sprintf("<tr><td>Options</td><td>%x</td></tr>", b[20:n])
	}
	return []byte(s + "</table>"), nil
}
