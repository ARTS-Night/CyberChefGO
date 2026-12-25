package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"net/netip"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

func networkingSubset(reg *engine.Registry, name, desc string, ing []engine.Ingredient, fn func(context.Context, []any, []byte) ([]byte, error)) {
	networkingOp(reg, name, ing, fn)
	op, _ := reg.Get(strings.ReplaceAll(name, " ", "_"))
	op.Description = desc
}
func registerNetworkingRemaining(reg *engine.Registry) {
	networkingSubset(reg, "Parse IP range", "Parses CIDR, address lists and ranges. IPv4 enumeration is capped; IPv6 is summarized.", []engine.Ingredient{networkingBool("Include network info", true), networkingBool("Enumerate IP addresses", true), networkingBool("Allow large queries", false)}, networkingIPRange)
	networkingSubset(reg, "Parse IPv6 address", "Displays normalized IPv6 addresses and identifies common address classes and transition mechanisms.", nil, networkingIPv6)
	networkingSubset(reg, "Parse TLS record", "Parses TLS record headers and handshake framing; handshake payloads are shown as hex.", nil, networkingTLS)
	networkingSubset(reg, "Parse User Agent", "Identifies common browser, engine, OS and CPU families; uncommon agents may be reported as unknown.", nil, networkingUA)
	schema := engine.Ingredient{Name: "Schema (.proto text)", Type: "text", Value: ""}
	networkingSubset(reg, "Protobuf Decode", "Schema-less wire-format decoding; schema-based decoding is not supported. Length-delimited fields are interpreted as nested messages or UTF-8 strings when possible.", []engine.Ingredient{schema, networkingBool("Show Unknown Fields", false), networkingBool("Show Types", false)}, networkingProtoDecode)
	networkingSubset(reg, "Protobuf Encode", "Encodes schema-less JSON keyed by field number. Values may be numbers, strings, nested objects, arrays, or objects with wire and value keys for fixed-width or hex bytes. Schema text is not supported.", []engine.Ingredient{schema}, networkingProtoEncode)
}
func networkingProtoObject(ctx context.Context, b []byte, depth int, show bool) (map[string]any, error) {
	if depth > 32 {
		return nil, fmt.Errorf("protobuf nesting limit")
	}
	out := map[string]any{}
	for len(b) > 0 {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		tag, n := binary.Uvarint(b)
		if n <= 0 {
			return nil, fmt.Errorf("invalid protobuf tag")
		}
		b = b[n:]
		field := tag >> 3
		wire := tag & 7
		if field == 0 || field > 536870911 {
			return nil, fmt.Errorf("invalid protobuf field number")
		}
		var value any
		switch wire {
		case 0:
			v, n := binary.Uvarint(b)
			if n <= 0 {
				return nil, fmt.Errorf("invalid protobuf varint")
			}
			b = b[n:]
			value = v
		case 1:
			if len(b) < 8 {
				return nil, fmt.Errorf("truncated fixed64")
			}
			value = binary.LittleEndian.Uint64(b)
			b = b[8:]
		case 5:
			if len(b) < 4 {
				return nil, fmt.Errorf("truncated fixed32")
			}
			value = binary.LittleEndian.Uint32(b)
			b = b[4:]
		case 2:
			l, n := binary.Uvarint(b)
			if n <= 0 {
				return nil, fmt.Errorf("invalid protobuf length")
			}
			b = b[n:]
			if l > uint64(len(b)) {
				return nil, fmt.Errorf("truncated protobuf field")
			}
			data := b[:int(l)]
			b = b[int(l):]
			if len(data) == 0 {
				value = map[string]any{}
			} else if nested, e := networkingProtoObject(ctx, data, depth+1, false); e == nil {
				value = nested
			} else if utf8.Valid(data) {
				value = string(data)
			} else {
				value = "0x" + hex.EncodeToString(data)
			}
		default:
			return nil, fmt.Errorf("unsupported protobuf wire type %d", wire)
		}
		key := strconv.FormatUint(field, 10)
		if show {
			labels := map[uint64]string{0: "VarInt (e.g. int32, bool)", 1: "64-Bit (e.g. fixed64, double)", 2: "L-delim (e.g. string, message)", 5: "32-Bit (e.g. fixed32, float)"}
			key += " (" + labels[wire] + ")"
		}
		if old, ok := out[key]; ok {
			if arr, ok := old.([]any); ok {
				out[key] = append(arr, value)
			} else {
				out[key] = []any{old, value}
			}
		} else {
			out[key] = value
		}
	}
	return out, nil
}
func networkingProtoDecode(ctx context.Context, a []any, b []byte) ([]byte, error) {
	if engine.ArgString(a, 0, "") != "" {
		return nil, fmt.Errorf("schema-based decoding is not supported")
	}
	o, e := networkingProtoObject(ctx, b, 0, engine.ArgBool(a, 2, false))
	if e != nil {
		return nil, e
	}
	return json.MarshalIndent(o, "", "    ")
}
func networkingProtoEncode(ctx context.Context, a []any, b []byte) ([]byte, error) {
	if engine.ArgString(a, 0, "") != "" {
		return nil, fmt.Errorf("schema-based encoding is not supported")
	}
	var obj map[string]any
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	if e := d.Decode(&obj); e != nil {
		return nil, e
	}
	if obj == nil {
		return nil, fmt.Errorf("expected JSON object")
	}
	return networkingProtoEncodeObj(ctx, obj, 0)
}
func networkingProtoEncodeObj(ctx context.Context, obj map[string]any, depth int) ([]byte, error) {
	if depth > 32 {
		return nil, fmt.Errorf("protobuf nesting limit")
	}
	keys := make([]int, 0, len(obj))
	for k := range obj {
		n, e := strconv.Atoi(k)
		if e != nil || n <= 0 || n > 536870911 {
			return nil, fmt.Errorf("invalid field number %q", k)
		}
		keys = append(keys, n)
	}
	sort.Ints(keys)
	var out []byte
	var put func(int, any) error
	put = func(field int, v any) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if list, ok := v.([]any); ok {
			for _, item := range list {
				if e := put(field, item); e != nil {
					return e
				}
			}
			return nil
		}
		wire := uint64(0)
		var raw []byte
		switch x := v.(type) {
		case json.Number:
			u, e := strconv.ParseUint(string(x), 10, 64)
			if e != nil {
				return e
			}
			raw = binary.AppendUvarint(raw, u)
		case bool:
			if x {
				raw = []byte{1}
			} else {
				raw = []byte{0}
			}
		case string:
			wire = 2
			raw = []byte(x)
		case map[string]any:
			if w, ok := x["wire"]; ok {
				num, e := strconv.ParseUint(fmt.Sprint(w), 10, 8)
				if e != nil {
					return e
				}
				wire = num
				v := x["value"]
				switch wire {
				case 0:
					u, e := strconv.ParseUint(fmt.Sprint(v), 10, 64)
					if e != nil {
						return e
					}
					raw = binary.AppendUvarint(raw, u)
				case 1, 5:
					u, e := strconv.ParseUint(fmt.Sprint(v), 10, 64)
					if e != nil {
						return e
					}
					if wire == 1 {
						raw = binary.LittleEndian.AppendUint64(raw, u)
					} else if u <= 0xffffffff {
						raw = binary.LittleEndian.AppendUint32(raw, uint32(u))
					} else {
						return fmt.Errorf("fixed32 overflow")
					}
				case 2:
					s, ok := v.(string)
					if !ok {
						return fmt.Errorf("wire 2 value must be hex")
					}
					var e error
					raw, e = hex.DecodeString(strings.TrimPrefix(s, "0x"))
					if e != nil {
						return e
					}
				default:
					return fmt.Errorf("unsupported wire type")
				}
			} else {
				wire = 2
				var e error
				raw, e = networkingProtoEncodeObj(ctx, x, depth+1)
				if e != nil {
					return e
				}
			}
		default:
			return fmt.Errorf("unsupported protobuf value")
		}
		out = binary.AppendUvarint(out, uint64(field)<<3|wire)
		if wire == 2 {
			out = binary.AppendUvarint(out, uint64(len(raw)))
		}
		out = append(out, raw...)
		return nil
	}
	for _, k := range keys {
		if e := put(k, obj[strconv.Itoa(k)]); e != nil {
			return nil, e
		}
	}
	return out, nil
}
func networkingLongIP(ip netip.Addr) string {
	v := ip.As16()
	parts := make([]string, 8)
	for i := range parts {
		parts[i] = fmt.Sprintf("%04x", binary.BigEndian.Uint16(v[i*2:]))
	}
	return strings.Join(parts, ":")
}
func networkingIPRange(ctx context.Context, a []any, b []byte) ([]byte, error) {
	lines := strings.Fields(strings.ReplaceAll(string(b), "-", " - "))
	if len(lines) == 0 {
		return nil, fmt.Errorf("empty IP range")
	}
	var first, last netip.Addr
	var prefix *netip.Prefix
	if len(lines) == 1 {
		if p, e := netip.ParsePrefix(lines[0]); e == nil {
			prefix = &p
			first = p.Masked().Addr()
			v := first.As16()
			bits := p.Bits()
			if first.Is4() {
				bits += 96
			}
			for i := bits; i < 128; i++ {
				v[i/8] |= 1 << uint(7-i%8)
			}
			last = netip.AddrFrom16(v)
			if first.Is4() {
				last = last.Unmap()
			}
		} else {
			ip, e := netip.ParseAddr(lines[0])
			if e != nil {
				return nil, e
			}
			first = ip
			last = ip
		}
	} else if len(lines) == 3 && lines[1] == "-" {
		var e error
		first, e = netip.ParseAddr(lines[0])
		if e != nil {
			return nil, e
		}
		last, e = netip.ParseAddr(lines[2])
		if e != nil {
			return nil, e
		}
	} else {
		for _, s := range lines {
			ip, e := netip.ParseAddr(s)
			if e != nil {
				return nil, fmt.Errorf("invalid list address %q", s)
			}
			if !first.IsValid() || ip.Less(first) {
				first = ip
			}
			if !last.IsValid() || last.Less(ip) {
				last = ip
			}
		}
	}
	if first.BitLen() != last.BitLen() || last.Less(first) {
		return nil, fmt.Errorf("invalid address range")
	}
	f := first.As16()
	l := last.As16()
	total := new(big.Int).Sub(new(big.Int).SetBytes(l[:]), new(big.Int).SetBytes(f[:]))
	total.Add(total, big.NewInt(1))
	var out strings.Builder
	if engine.ArgBool(a, 0, true) {
		if prefix != nil {
			fmt.Fprintf(&out, "Network: %s\nCIDR: %d\n", prefix.Addr(), prefix.Bits())
		}
		fmt.Fprintf(&out, "Range: %s - %s\nTotal addresses in range: %s\n\n", first, last, total.String())
	}
	if first.Is4() && engine.ArgBool(a, 1, true) {
		limit := int64(65536)
		if engine.ArgBool(a, 2, false) {
			limit = math.MaxInt64 // as upstream's "Allow large queries"
		}
		if !total.IsInt64() || total.Int64() > limit {
			return nil, fmt.Errorf("address range exceeds enumeration limit %d", limit)
		}
		for ip := first; ; ip = ip.Next() {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
			out.WriteString(ip.String())
			if ip == last {
				break
			}
			out.WriteByte('\n')
		}
	}
	return []byte(out.String()), nil
}
func networkingIPv6(_ context.Context, _ []any, b []byte) ([]byte, error) {
	s := strings.TrimSpace(string(b))
	ip, e := netip.ParseAddr(s)
	if e != nil || !ip.Is6() {
		return nil, fmt.Errorf("invalid IPv6 address")
	}
	var out strings.Builder
	fmt.Fprintf(&out, "Longhand:  %s\nShorthand: %s\n", networkingLongIP(ip), ip.String())
	switch {
	case ip.IsUnspecified():
		out.WriteString("\nUnspecified address corresponding to 0.0.0.0/32 in IPv4.\nUnspecified address range: ::/128")
	case ip.IsLoopback():
		out.WriteString("\nLoopback address to the local host corresponding to 127.0.0.1/8 in IPv4.\nLoopback addresses range: ::1/128")
	case ip.Is4In6():
		fmt.Fprintf(&out, "\nIPv4-mapped IPv6 address detected.\nMapped IPv4 address: %s\nIPv4-mapped IPv6 addresses range: ::ffff:0:0/96", ip.Unmap())
	case netip.MustParsePrefix("2002::/16").Contains(ip):
		v := ip.As16()
		fmt.Fprintf(&out, "\n6to4 tunneling IPv6 address detected.\nEmbedded IPv4 address: %s", netip.AddrFrom4([4]byte{v[2], v[3], v[4], v[5]}))
	case netip.MustParsePrefix("64:ff9b::/96").Contains(ip):
		v := ip.As16()
		fmt.Fprintf(&out, "\n'Well-Known' prefix for IPv4/IPv6 translation detected.\nTranslated IPv4 address: %s", netip.AddrFrom4([4]byte{v[12], v[13], v[14], v[15]}))
	case ip.IsLinkLocalUnicast():
		out.WriteString("\nLink-local unicast address.")
	case ip.IsMulticast():
		out.WriteString("\nMulticast address.")
	case ip.IsPrivate():
		out.WriteString("\nUnique local address.")
	}
	return []byte(out.String()), nil
}
func networkingTLS(ctx context.Context, _ []any, b []byte) ([]byte, error) {
	out := make([]map[string]any, 0)
	names := map[byte]string{20: "change_cipher_spec", 21: "alert", 22: "handshake", 23: "application_data"}
	handshakes := map[byte]string{0: "hello_request", 1: "client_hello", 2: "server_hello", 4: "new_session_ticket", 8: "encrypted_extensions", 11: "certificate", 12: "server_key_exchange", 13: "certificate_request", 14: "server_hello_done", 15: "certificate_verify", 16: "client_key_exchange", 20: "finished"}
	for len(b) > 0 {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		if len(b) < 5 {
			return nil, fmt.Errorf("truncated TLS record header")
		}
		typ := b[0]
		name := names[typ]
		if name == "" {
			name = strconv.Itoa(int(typ))
		}
		n := int(binary.BigEndian.Uint16(b[3:5]))
		v := map[string]any{"type": name, "version": fmt.Sprintf("0x%x", b[1:3]), "length": n}
		b = b[5:]
		if n > len(b) {
			v["truncated"] = true
			n = len(b)
		}
		payload := b[:n]
		b = b[n:]
		if len(payload) > 0 {
			if typ == 22 && len(payload) >= 4 {
				kind := handshakes[payload[0]]
				if kind == "" {
					kind = strconv.Itoa(int(payload[0]))
				}
				v["handshakeType"] = kind
				size := int(payload[1])<<16 | int(payload[2])<<8 | int(payload[3])
				if size != len(payload)-4 {
					v["truncated"] = true
				}
				v["handshakeValue"] = fmt.Sprintf("0x%x", payload[4:])
			} else {
				v["value"] = fmt.Sprintf("0x%x", payload)
			}
		}
		out = append(out, v)
	}
	return json.MarshalIndent(out, "", "  ")
}

var networkingUARegex = regexp.MustCompile(`([A-Za-z][A-Za-z0-9._-]*)/([0-9][A-Za-z0-9._-]*)`)

func networkingUA(_ context.Context, _ []any, b []byte) ([]byte, error) {
	s := string(b)
	tokens := map[string]string{}
	for _, m := range networkingUARegex.FindAllStringSubmatch(s, -1) {
		tokens[m[1]] = m[2]
	}
	browser, bv, engine, ev, os, ov, model, device, vendor, cpu := "unknown", "unknown", "unknown", "unknown", "unknown", "unknown", "unknown", "unknown", "unknown", "unknown"
	for _, p := range []struct{ token, name string }{{"Edg", "Edge"}, {"OPR", "Opera"}, {"Firefox", "Firefox"}, {"CriOS", "Chrome"}, {"Chrome", "Chrome"}, {"Version", "Safari"}} {
		if v, ok := tokens[p.token]; ok {
			browser, bv = p.name, v
			break
		}
	}
	if v := tokens["AppleWebKit"]; v != "" {
		engine, ev = "WebKit", v
	}
	if v := tokens["Gecko"]; v != "" && tokens["Firefox"] != "" {
		engine, ev = "Gecko", tokens["Firefox"]
	}
	if tokens["Chrome"] != "" || tokens["Edg"] != "" || tokens["OPR"] != "" {
		engine, ev = "Blink", tokens["Chrome"]
	}
	switch {
	case strings.Contains(s, "Windows NT 10.0"):
		os, ov = "Windows", "10"
	case strings.Contains(s, "Windows NT 6.1"):
		os, ov = "Windows", "7"
	case strings.Contains(s, "Android "):
		os = "Android"
		re := regexp.MustCompile(`Android ([0-9.]+)`)
		if m := re.FindStringSubmatch(s); m != nil {
			ov = m[1]
		}
		device = "mobile"
	case strings.Contains(s, "iPhone"):
		os, device, vendor, model = "iOS", "mobile", "Apple", "iPhone"
	case strings.Contains(s, "iPad"):
		os, device, vendor, model = "iOS", "tablet", "Apple", "iPad"
	case strings.Contains(s, "Mac OS X"):
		os = "Mac OS"
		re := regexp.MustCompile(`Mac OS X ([0-9_\.]+)`)
		if m := re.FindStringSubmatch(s); m != nil {
			ov = strings.ReplaceAll(m[1], "_", ".")
		}
	case strings.Contains(s, "Linux"):
		os = "Linux"
	}
	if os == "iOS" {
		re := regexp.MustCompile(`(?:CPU (?:iPhone )?OS) ([0-9_]+)`)
		if m := re.FindStringSubmatch(s); m != nil {
			ov = strings.ReplaceAll(m[1], "_", ".")
		}
	}
	if strings.Contains(s, "x86_64") || strings.Contains(s, "Win64") || strings.Contains(s, "x64") {
		cpu = "amd64"
	} else if strings.Contains(s, "aarch64") || strings.Contains(s, "arm64") {
		cpu = "arm64"
	} else if strings.Contains(s, "i686") || strings.Contains(s, "i386") {
		cpu = "ia32"
	}
	return []byte(fmt.Sprintf("Browser\n    Name: %s\n    Version: %s\nDevice\n    Model: %s\n    Type: %s\n    Vendor: %s\nEngine\n    Name: %s\n    Version: %s\nOS\n    Name: %s\n    Version: %s\nCPU\n    Architecture: %s", browser, bv, model, device, vendor, engine, ev, os, ov, cpu)), nil
}
