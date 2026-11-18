package ops

// Small, dependency-free implementations of the binary and text
// serialisation formats used by the Data format operations. Only the JSON
// data model is supported (null, booleans, numbers, strings, arrays and
// objects), which is exactly the model exposed by the engine.

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// CBOR (RFC 8949)
// ---------------------------------------------------------------------------

func dataformat_bCBOREncode(v any) ([]byte, error) {
	e := &dataformat_bCBOREncoder{}
	if err := e.value(v); err != nil {
		return nil, err
	}
	return e.out, nil
}

type dataformat_bCBOREncoder struct{ out []byte }

func (e *dataformat_bCBOREncoder) head(major, n uint64) {
	if n < 24 {
		e.out = append(e.out, byte(major<<5|n))
		return
	}
	switch {
	case n <= 0xff:
		e.out = append(e.out, byte(major<<5|24), byte(n))
	case n <= 0xffff:
		e.out = append(e.out, byte(major<<5|25))
		e.out = appendUint16(e.out, uint16(n))
	case n <= 0xffffffff:
		e.out = append(e.out, byte(major<<5|26))
		e.out = appendUint32(e.out, uint32(n))
	default:
		e.out = append(e.out, byte(major<<5|27))
		e.out = appendU64(e.out, n)
	}
}

func appendUint16(b []byte, v uint16) []byte {
	return append(b, byte(v>>8), byte(v))
}

func appendUint32(b []byte, v uint32) []byte {
	return append(b, byte(v>>24), byte(v>>16), byte(v>>8), byte(v))
}

func appendU64(b []byte, v uint64) []byte {
	var tmp [8]byte
	binary.BigEndian.PutUint64(tmp[:], v)
	return append(b, tmp[:]...)
}

func (e *dataformat_bCBOREncoder) value(v any) error {
	switch x := v.(type) {
	case nil:
		e.out = append(e.out, 0xf6)
	case bool:
		if x {
			e.out = append(e.out, 0xf5)
		} else {
			e.out = append(e.out, 0xf4)
		}
	case int:
		if x < 0 {
			e.head(1, uint64(-int64(x)-1))
		} else {
			e.head(0, uint64(x))
		}
	case int64:
		if x < 0 {
			e.head(1, uint64(-x-1))
		} else {
			e.head(0, uint64(x))
		}
	case uint64:
		e.head(0, x)
	case float64:
		if x == math.Trunc(x) && x >= -1<<63 && x < 1<<63 {
			if x < 0 {
				e.head(1, uint64(-x-1))
			} else {
				e.head(0, uint64(x))
			}
			return nil
		}
		e.out = append(e.out, 0xfb)
		e.out = appendU64(e.out, math.Float64bits(x))
	case string:
		e.head(3, uint64(len(x)))
		e.out = append(e.out, x...)
	case []byte:
		e.head(2, uint64(len(x)))
		e.out = append(e.out, x...)
	case []any:
		e.head(4, uint64(len(x)))
		for _, item := range x {
			if err := e.value(item); err != nil {
				return err
			}
		}
	case map[string]any:
		entries := make([]struct {
			key, val []byte
		}, 0, len(x))
		for k, val := range x {
			ke := &dataformat_bCBOREncoder{}
			if err := ke.value(k); err != nil {
				return err
			}
			ve := &dataformat_bCBOREncoder{}
			if err := ve.value(val); err != nil {
				return err
			}
			entries = append(entries, struct{ key, val []byte }{ke.out, ve.out})
		}
		sort.Slice(entries, func(i, j int) bool {
			return bytes.Compare(entries[i].key, entries[j].key) < 0
		})
		e.head(5, uint64(len(entries)))
		for _, entry := range entries {
			e.out = append(e.out, entry.key...)
			e.out = append(e.out, entry.val...)
		}
	default:
		return fmt.Errorf("cannot CBOR-encode %T", v)
	}
	return nil
}

type dataformat_bCBORDecoder struct {
	data []byte
	pos  int
}

func dataformat_bCBORDecode(data []byte) (any, error) {
	d := &dataformat_bCBORDecoder{data: data}
	v, err := d.value(0)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (d *dataformat_bCBORDecoder) take(n int) ([]byte, error) {
	if n < 0 || d.pos+n > len(d.data) {
		return nil, fmt.Errorf("truncated CBOR data")
	}
	b := d.data[d.pos : d.pos+n]
	d.pos += n
	return b, nil
}

func (d *dataformat_bCBORDecoder) uint() (uint64, error) {
	b, err := d.take(1)
	if err != nil {
		return 0, err
	}
	ai := b[0] & 0x1f
	switch {
	case ai < 24:
		return uint64(ai), nil
	case ai == 24:
		b, err := d.take(1)
		if err != nil {
			return 0, err
		}
		return uint64(b[0]), nil
	case ai == 25:
		b, err := d.take(2)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint16(b)), nil
	case ai == 26:
		b, err := d.take(4)
		if err != nil {
			return 0, err
		}
		return uint64(binary.BigEndian.Uint32(b)), nil
	case ai == 27:
		b, err := d.take(8)
		if err != nil {
			return 0, err
		}
		return binary.BigEndian.Uint64(b), nil
	default:
		return 0, fmt.Errorf("invalid CBOR integer encoding")
	}
}

func (d *dataformat_bCBORDecoder) value(depth int) (any, error) {
	if depth > 64 {
		return nil, fmt.Errorf("CBOR nesting too deep")
	}
	b, err := d.take(1)
	if err != nil {
		return nil, err
	}
	major := b[0] >> 5
	ai := b[0] & 0x1f
	readLen := func() (int, error) {
		if ai < 24 {
			return int(ai), nil
		}
		n, err := d.uint()
		if err != nil {
			return 0, err
		}
		if n > uint64(1<<30) {
			return 0, fmt.Errorf("CBOR length too large")
		}
		return int(n), nil
	}
	switch major {
	case 0:
		n, err := readLen()
		return int64(n), err
	case 1:
		n, err := readLen()
		return int64(-1 - n), err
	case 2, 3:
		n, err := readLen()
		if err != nil {
			return nil, err
		}
		if ai == 31 {
			return nil, fmt.Errorf("indefinite CBOR strings are not supported")
		}
		raw, err := d.take(n)
		if err != nil {
			return nil, err
		}
		if major == 2 {
			return dataformat_bByteSlice(append([]byte(nil), raw...)), nil
		}
		return string(raw), nil
	case 4:
		count, err := readLen()
		if err != nil {
			return nil, err
		}
		out := []any{}
		if ai == 31 {
			for {
				if d.pos < len(d.data) && d.data[d.pos] == 0xff {
					d.pos++
					break
				}
				v, err := d.value(depth + 1)
				if err != nil {
					return nil, err
				}
				out = append(out, v)
			}
			return out, nil
		}
		for i := 0; i < count; i++ {
			v, err := d.value(depth + 1)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	case 5:
		count, err := readLen()
		if err != nil {
			return nil, err
		}
		out := map[string]any{}
		readPair := func() error {
			k, err := d.value(depth + 1)
			if err != nil {
				return err
			}
			v, err := d.value(depth + 1)
			if err != nil {
				return err
			}
			out[dataformat_bJSKey(k)] = v
			return nil
		}
		if ai == 31 {
			for {
				if d.pos < len(d.data) && d.data[d.pos] == 0xff {
					d.pos++
					break
				}
				if err := readPair(); err != nil {
					return nil, err
				}
			}
			return out, nil
		}
		for i := 0; i < count; i++ {
			if err := readPair(); err != nil {
				return nil, err
			}
		}
		return out, nil
	case 6:
		if _, err := d.uint(); err != nil {
			return nil, fmt.Errorf("invalid CBOR tag")
		}
		return d.value(depth + 1)
	case 7:
		switch ai {
		case 20:
			return false, nil
		case 21:
			return true, nil
		case 22, 23:
			return nil, nil
		case 25:
			b, err := d.take(2)
			if err != nil {
				return nil, err
			}
			bits := uint32(binary.BigEndian.Uint16(b)) << 16
			return math.Float64frombits(uint64(bits)), nil
		case 26:
			b, err := d.take(4)
			if err != nil {
				return nil, err
			}
			return float64(math.Float32frombits(binary.BigEndian.Uint32(b))), nil
		case 27:
			b, err := d.take(8)
			if err != nil {
				return nil, err
			}
			return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
		case 31:
			return nil, nil
		default:
			return nil, fmt.Errorf("unsupported CBOR simple value %d", ai)
		}
	}
	return nil, fmt.Errorf("invalid CBOR major type %d", major)
}

// ---------------------------------------------------------------------------
// MessagePack
// ---------------------------------------------------------------------------

func dataformat_bMsgpackEncode(v any) ([]byte, error) {
	e := &dataformat_bMsgpackEncoder{}
	if err := e.value(v); err != nil {
		return nil, err
	}
	return e.out, nil
}

type dataformat_bMsgpackEncoder struct{ out []byte }

func (e *dataformat_bMsgpackEncoder) value(v any) error {
	switch x := v.(type) {
	case nil:
		e.out = append(e.out, 0xc0)
	case bool:
		if x {
			e.out = append(e.out, 0xc3)
		} else {
			e.out = append(e.out, 0xc2)
		}
	case int:
		return e.integer(int64(x))
	case int64:
		return e.integer(x)
	case uint64:
		e.uint(x)
	case float64:
		e.out = append(e.out, 0xcb)
		e.out = appendU64(e.out, math.Float64bits(x))
	case string:
		e.str(x)
	case []byte:
		e.bin(x)
	case []any:
		switch {
		case len(x) < 16:
			e.out = append(e.out, byte(0x90|len(x)))
		case len(x) < 1<<16:
			e.out = append(e.out, 0xdc)
			e.out = appendUint16(e.out, uint16(len(x)))
		default:
			e.out = append(e.out, 0xdd)
			e.out = appendUint32(e.out, uint32(len(x)))
		}
		for _, item := range x {
			if err := e.value(item); err != nil {
				return err
			}
		}
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		switch {
		case len(keys) < 16:
			e.out = append(e.out, byte(0x80|len(keys)))
		case len(keys) < 1<<16:
			e.out = append(e.out, 0xde)
			e.out = appendUint16(e.out, uint16(len(keys)))
		default:
			e.out = append(e.out, 0xdf)
			e.out = appendUint32(e.out, uint32(len(keys)))
		}
		for _, k := range keys {
			e.str(k)
			if err := e.value(x[k]); err != nil {
				return err
			}
		}
	default:
		return fmt.Errorf("cannot MessagePack-encode %T", v)
	}
	return nil
}

func (e *dataformat_bMsgpackEncoder) integer(v int64) error {
	if v >= 0 {
		e.uint(uint64(v))
		return nil
	}
	switch {
	case v >= -32:
		e.out = append(e.out, byte(v))
	case v >= -128:
		e.out = append(e.out, 0xd0, byte(v))
	case v >= -32768:
		e.out = append(e.out, 0xd1)
		e.out = appendUint16(e.out, uint16(v))
	case v >= -1<<31:
		e.out = append(e.out, 0xd2)
		e.out = appendUint32(e.out, uint32(v))
	default:
		e.out = append(e.out, 0xd3)
		e.out = appendU64(e.out, uint64(v))
	}
	return nil
}

func (e *dataformat_bMsgpackEncoder) uint(v uint64) {
	switch {
	case v < 128:
		e.out = append(e.out, byte(v))
	case v <= 0xff:
		e.out = append(e.out, 0xcc, byte(v))
	case v <= 0xffff:
		e.out = append(e.out, 0xcd)
		e.out = appendUint16(e.out, uint16(v))
	case v <= 0xffffffff:
		e.out = append(e.out, 0xce)
		e.out = appendUint32(e.out, uint32(v))
	default:
		e.out = append(e.out, 0xcf)
		e.out = appendU64(e.out, v)
	}
}

func (e *dataformat_bMsgpackEncoder) str(s string) {
	n := len(s)
	switch {
	case n < 32:
		e.out = append(e.out, byte(0xa0|n))
	case n < 256:
		e.out = append(e.out, 0xd9, byte(n))
	case n < 1<<16:
		e.out = append(e.out, 0xda)
		e.out = appendUint16(e.out, uint16(n))
	default:
		e.out = append(e.out, 0xdb)
		e.out = appendUint32(e.out, uint32(n))
	}
	e.out = append(e.out, s...)
}

func (e *dataformat_bMsgpackEncoder) bin(b []byte) {
	n := len(b)
	switch {
	case n < 256:
		e.out = append(e.out, 0xc4, byte(n))
	case n < 1<<16:
		e.out = append(e.out, 0xc5)
		e.out = appendUint16(e.out, uint16(n))
	default:
		e.out = append(e.out, 0xc6)
		e.out = appendUint32(e.out, uint32(n))
	}
	e.out = append(e.out, b...)
}

type dataformat_bMsgpackDecoder struct {
	data []byte
	pos  int
}

func dataformat_bMsgpackDecode(data []byte) (any, error) {
	d := &dataformat_bMsgpackDecoder{data: data}
	return d.value(0)
}

func (d *dataformat_bMsgpackDecoder) take(n int) ([]byte, error) {
	if n < 0 || d.pos+n > len(d.data) {
		return nil, fmt.Errorf("truncated MessagePack data")
	}
	b := d.data[d.pos : d.pos+n]
	d.pos += n
	return b, nil
}

func (d *dataformat_bMsgpackDecoder) be(n int) (uint64, error) {
	b, err := d.take(n)
	if err != nil {
		return 0, err
	}
	var v uint64
	for _, x := range b {
		v = v<<8 | uint64(x)
	}
	return v, nil
}

func (d *dataformat_bMsgpackDecoder) value(depth int) (any, error) {
	if depth > 64 {
		return nil, fmt.Errorf("MessagePack nesting too deep")
	}
	b, err := d.take(1)
	if err != nil {
		return nil, err
	}
	c := b[0]
	switch {
	case c <= 0x7f:
		return int64(c), nil
	case c >= 0xe0:
		return int64(int8(c)), nil
	case c >= 0xa0 && c <= 0xbf:
		return d.str(int(c & 0x1f))
	case c >= 0x90 && c <= 0x9f:
		return d.array(int(c&0x0f), depth)
	case c >= 0x80 && c <= 0x8f:
		return d.object(int(c&0x0f), depth)
	}
	switch c {
	case 0xc0:
		return nil, nil
	case 0xc2:
		return false, nil
	case 0xc3:
		return true, nil
	case 0xc4, 0xc5, 0xc6:
		n, err := d.lenFor(c, 0xc4)
		if err != nil {
			return nil, err
		}
		raw, err := d.take(n)
		return dataformat_bByteSlice(append([]byte(nil), raw...)), err
	case 0xc7, 0xc8, 0xc9:
		n, err := d.lenFor(c, 0xc7)
		if err != nil {
			return nil, err
		}
		_, err = d.take(n + 1)
		return nil, err
	case 0xca:
		v, err := d.be(4)
		return float64(math.Float32frombits(uint32(v))), err
	case 0xcb:
		v, err := d.be(8)
		return math.Float64frombits(v), err
	case 0xcc, 0xcd, 0xce, 0xcf:
		n := 1 << (c - 0xcc)
		return d.be(n)
	case 0xd0, 0xd1, 0xd2, 0xd3:
		n := 1 << (c - 0xd0)
		v, err := d.be(n)
		if err != nil {
			return nil, err
		}
		switch n {
		case 1:
			return int64(int8(v)), nil
		case 2:
			return int64(int16(v)), nil
		case 4:
			return int64(int32(v)), nil
		default:
			return int64(v), nil
		}
	case 0xd4, 0xd5, 0xd6, 0xd7, 0xd8:
		n := 1 << (c - 0xd4)
		_, err := d.take(n + 1)
		return nil, err
	case 0xd9, 0xda, 0xdb:
		n, err := d.lenFor(c, 0xd9)
		if err != nil {
			return nil, err
		}
		return d.str(n)
	case 0xdc, 0xdd:
		n, err := d.lenFor(c, 0xdc)
		if err != nil {
			return nil, err
		}
		return d.array(n, depth)
	case 0xde, 0xdf:
		n, err := d.lenFor(c, 0xde)
		if err != nil {
			return nil, err
		}
		return d.object(n, depth)
	}
	return nil, fmt.Errorf("unsupported MessagePack byte 0x%02x", c)
}

func (d *dataformat_bMsgpackDecoder) lenFor(c, base byte) (int, error) {
	size := 1 << (c - base)
	if c == 0xc9 || c == 0xdb || c == 0xdd || c == 0xdf || c == 0xc6 {
		size = 4
	}
	v, err := d.be(size)
	if err != nil {
		return 0, err
	}
	if v > 1<<30 {
		return 0, fmt.Errorf("MessagePack length too large")
	}
	return int(v), nil
}

func (d *dataformat_bMsgpackDecoder) str(n int) (string, error) {
	b, err := d.take(n)
	return string(b), err
}

func (d *dataformat_bMsgpackDecoder) array(n, depth int) (any, error) {
	out := make([]any, 0, n)
	for i := 0; i < n; i++ {
		v, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

func (d *dataformat_bMsgpackDecoder) object(n, depth int) (any, error) {
	out := map[string]any{}
	for i := 0; i < n; i++ {
		k, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		v, err := d.value(depth + 1)
		if err != nil {
			return nil, err
		}
		out[dataformat_bJSKey(k)] = v
	}
	return out, nil
}

// ---------------------------------------------------------------------------
// YAML (the JSON-compatible subset)
// ---------------------------------------------------------------------------

type dataformat_bYAMLLine struct {
	indent int
	text   string
}

func dataformat_bYAMLParse(data string) (any, error) {
	var lines []dataformat_bYAMLLine
	for _, raw := range strings.Split(strings.ReplaceAll(data, "\r\n", "\n"), "\n") {
		if strings.TrimSpace(raw) == "" || strings.HasPrefix(strings.TrimSpace(raw), "#") {
			continue
		}
		indent := 0
		for indent < len(raw) && raw[indent] == ' ' {
			indent++
		}
		text := strings.TrimRight(raw[indent:], " \t")
		if i := dataformat_bYAMLCommentIndex(text); i >= 0 {
			text = strings.TrimRight(text[:i], " \t")
		}
		if text != "" {
			lines = append(lines, dataformat_bYAMLLine{indent: indent, text: text})
		}
	}
	if len(lines) == 0 {
		return nil, nil
	}
	idx := 0
	return dataformat_bYAMLBlock(lines, &idx, lines[0].indent)
}

func dataformat_bYAMLCommentIndex(s string) int {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		if quote != 0 {
			if s[i] == quote {
				quote = 0
			}
			continue
		}
		if s[i] == '\'' || s[i] == '"' {
			quote = s[i]
		} else if s[i] == '#' && (i == 0 || s[i-1] == ' ' || s[i-1] == '\t') {
			return i
		}
	}
	return -1
}

func dataformat_bYAMLBlock(lines []dataformat_bYAMLLine, idx *int, indent int) (any, error) {
	if *idx >= len(lines) {
		return nil, nil
	}
	if strings.HasPrefix(lines[*idx].text, "- ") || lines[*idx].text == "-" {
		out := []any{}
		for *idx < len(lines) && lines[*idx].indent == indent &&
			(strings.HasPrefix(lines[*idx].text, "- ") || lines[*idx].text == "-") {
			text := strings.TrimSpace(strings.TrimPrefix(lines[*idx].text, "-"))
			*idx++
			if text == "" {
				if *idx < len(lines) && lines[*idx].indent > indent {
					v, err := dataformat_bYAMLBlock(lines, idx, lines[*idx].indent)
					if err != nil {
						return nil, err
					}
					out = append(out, v)
				} else {
					out = append(out, nil)
				}
				continue
			}
			if k, rest, ok := dataformat_bYAMLKeyValue(text); ok && rest == "" {
				obj := map[string]any{}
				v, err := dataformat_bYAMLLineValue(lines, idx, indent, k)
				if err != nil {
					return nil, err
				}
				obj[k] = v
				for *idx < len(lines) && lines[*idx].indent > indent {
					childIndent := lines[*idx].indent
					more, err := dataformat_bYAMLBlock(lines, idx, childIndent)
					if err != nil {
						return nil, err
					}
					if m, ok := more.(map[string]any); ok {
						for mk, mv := range m {
							obj[mk] = mv
						}
					}
				}
				out = append(out, obj)
				continue
			}
			v, err := dataformat_bYAMLScalar(text)
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	out := map[string]any{}
	for *idx < len(lines) && lines[*idx].indent >= indent {
		if lines[*idx].indent > indent {
			*idx++
			continue
		}
		text := lines[*idx].text
		key, rest, ok := dataformat_bYAMLKeyValue(text)
		if !ok {
			return nil, fmt.Errorf("invalid YAML line %q", text)
		}
		*idx++
		value, err := dataformat_bYAMLLineValue(lines, idx, indent, rest)
		if err != nil {
			return nil, err
		}
		out[key] = value
	}
	return out, nil
}

func dataformat_bYAMLLineValue(lines []dataformat_bYAMLLine, idx *int, indent int, rest string) (any, error) {
	if rest != "" {
		return dataformat_bYAMLScalar(rest)
	}
	if *idx < len(lines) && lines[*idx].indent > indent {
		return dataformat_bYAMLBlock(lines, idx, lines[*idx].indent)
	}
	return nil, nil
}

func dataformat_bYAMLKeyValue(s string) (string, string, bool) {
	quote := byte(0)
	for i := 0; i < len(s); i++ {
		if quote != 0 {
			if s[i] == quote {
				quote = 0
			}
			continue
		}
		if s[i] == '\'' || s[i] == '"' {
			quote = s[i]
			continue
		}
		if s[i] == ':' && (i+1 == len(s) || s[i+1] == ' ') {
			key := strings.TrimSpace(s[:i])
			if key == "" {
				return "", "", false
			}
			key = strings.Trim(key, "'\"")
			return key, strings.TrimSpace(s[i+1:]), true
		}
	}
	return "", "", false
}

func dataformat_bYAMLScalar(s string) (any, error) {
	s = strings.TrimSpace(s)
	if s == "" || s == "~" || strings.EqualFold(s, "null") {
		return nil, nil
	}
	if len(s) >= 2 && s[0] == '"' && s[len(s)-1] == '"' {
		var out string
		if err := jsonUnquoteInto(s, &out); err != nil {
			return nil, err
		}
		return out, nil
	}
	if len(s) >= 2 && s[0] == '\'' && s[len(s)-1] == '\'' {
		return strings.ReplaceAll(s[1:len(s)-1], "''", "'"), nil
	}
	if strings.HasPrefix(s, "[") && strings.HasSuffix(s, "]") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		out := []any{}
		if inner == "" {
			return out, nil
		}
		for _, item := range dataformat_bYAMLFlowSplit(inner) {
			v, err := dataformat_bYAMLScalar(strings.TrimSpace(item))
			if err != nil {
				return nil, err
			}
			out = append(out, v)
		}
		return out, nil
	}
	if strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") {
		inner := strings.TrimSpace(s[1 : len(s)-1])
		out := map[string]any{}
		if inner == "" {
			return out, nil
		}
		for _, item := range dataformat_bYAMLFlowSplit(inner) {
			k, v, ok := dataformat_bYAMLKeyValue(strings.TrimSpace(item))
			if !ok {
				return nil, fmt.Errorf("invalid YAML flow mapping %q", item)
			}
			value, err := dataformat_bYAMLScalar(v)
			if err != nil {
				return nil, err
			}
			out[k] = value
		}
		return out, nil
	}
	switch strings.ToLower(s) {
	case "true", "yes", "on":
		return true, nil
	case "false", "no", "off":
		return false, nil
	}
	if i, err := strconv.ParseInt(s, 0, 64); err == nil {
		return i, nil
	}
	if f, err := strconv.ParseFloat(s, 64); err == nil {
		return f, nil
	}
	return s, nil
}

func dataformat_bYAMLFlowSplit(s string) []string {
	var out []string
	depth := 0
	quote := byte(0)
	start := 0
	for i := 0; i < len(s); i++ {
		if quote != 0 {
			if s[i] == quote {
				quote = 0
			}
			continue
		}
		switch s[i] {
		case '\'', '"':
			quote = s[i]
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		case ',':
			if depth == 0 {
				out = append(out, s[start:i])
				start = i + 1
			}
		}
	}
	return append(out, s[start:])
}

func jsonUnquoteInto(s string, dst *string) error {
	var v any
	if err := json.Unmarshal([]byte(s), &v); err != nil {
		return err
	}
	str, ok := v.(string)
	if !ok {
		return fmt.Errorf("invalid quoted string")
	}
	*dst = str
	return nil
}

func dataformat_bYAMLStringify(v any) string {
	var b strings.Builder
	dataformat_bYAMLEmit(&b, v, 0)
	return b.String()
}

func dataformat_bYAMLEmit(b *strings.Builder, v any, indent int) {
	pad := strings.Repeat(" ", indent)
	switch x := v.(type) {
	case map[string]any:
		keys := make([]string, 0, len(x))
		for k := range x {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if len(keys) == 0 {
			b.WriteString(pad + "{}\n")
			return
		}
		for _, k := range keys {
			val := x[k]
			key := dataformat_bYAMLQuoteKey(k)
			switch cv := val.(type) {
			case map[string]any:
				if len(cv) == 0 {
					b.WriteString(pad + key + ": {}\n")
				} else {
					b.WriteString(pad + key + ":\n")
					dataformat_bYAMLEmit(b, cv, indent+2)
				}
			case []any:
				if len(cv) == 0 {
					b.WriteString(pad + key + ": []\n")
				} else {
					b.WriteString(pad + key + ":\n")
					dataformat_bYAMLEmit(b, cv, indent+2)
				}
			default:
				b.WriteString(pad + key + ": " + dataformat_bYAMLScalarString(val) + "\n")
			}
		}
	case []any:
		for _, item := range x {
			switch cv := item.(type) {
			case map[string]any:
				if len(cv) == 0 {
					b.WriteString(pad + "- {}\n")
					continue
				}
				keys := make([]string, 0, len(cv))
				for k := range cv {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				first := true
				for _, k := range keys {
					prefix := pad + "- "
					if !first {
						prefix = pad + "  "
					}
					switch child := cv[k].(type) {
					case map[string]any, []any:
						if first {
							b.WriteString(prefix + dataformat_bYAMLQuoteKey(k) + ":\n")
						} else {
							b.WriteString(prefix + dataformat_bYAMLQuoteKey(k) + ":\n")
						}
						dataformat_bYAMLEmit(b, child, indent+4)
					default:
						b.WriteString(prefix + dataformat_bYAMLQuoteKey(k) + ": " + dataformat_bYAMLScalarString(child) + "\n")
					}
					first = false
				}
			case []any:
				b.WriteString(pad + "-\n")
				dataformat_bYAMLEmit(b, cv, indent+2)
			default:
				b.WriteString(pad + "- " + dataformat_bYAMLScalarString(item) + "\n")
			}
		}
	default:
		b.WriteString(dataformat_bYAMLScalarString(v) + "\n")
	}
}

func dataformat_bYAMLQuoteKey(s string) string {
	if s == "" || strings.ContainsAny(s, ":#{}[],'\"\n\r\t") || strings.HasPrefix(s, "-") {
		return strconv.Quote(s)
	}
	return s
}

func dataformat_bYAMLScalarString(v any) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case bool:
		return strconv.FormatBool(x)
	case string:
		if x == "" || strings.ContainsAny(x, "\n\r\t:#{}[],'\"") ||
			strings.HasPrefix(x, "-") || strings.EqualFold(x, "null") ||
			strings.EqualFold(x, "true") || strings.EqualFold(x, "false") {
			return strconv.Quote(x)
		}
		if _, err := strconv.ParseFloat(x, 64); err == nil {
			return strconv.Quote(x)
		}
		return x
	case int64:
		return strconv.FormatInt(x, 10)
	case uint64:
		return strconv.FormatUint(x, 10)
	case float64:
		return strconv.FormatFloat(x, 'g', -1, 64)
	default:
		return fmt.Sprint(v)
	}
}

// ---------------------------------------------------------------------------
// Avro Object Container File
// ---------------------------------------------------------------------------

func dataformat_bAvroDecode(data []byte) ([]any, error) {
	if len(data) < 4 || string(data[:4]) != "Obj\x01" {
		return nil, fmt.Errorf("error parsing Avro file: bad magic bytes")
	}
	p := 4
	readLong := func() (int64, error) {
		var u uint64
		shift := uint(0)
		for {
			if p >= len(data) {
				return 0, fmt.Errorf("error parsing Avro file: truncated long")
			}
			b := data[p]
			p++
			u |= uint64(b&0x7f) << shift
			if b&0x80 == 0 {
				return int64(u>>1) ^ -int64(u&1), nil
			}
			shift += 7
			if shift > 63 {
				return 0, fmt.Errorf("error parsing Avro file: invalid long")
			}
		}
	}
	readString := func() (string, error) {
		n, err := readLong()
		if err != nil || n < 0 || n > int64(len(data)) {
			return "", fmt.Errorf("error parsing Avro file: invalid string length")
		}
		b, err := dataformat_bTake(data, &p, int(n))
		return string(b), err
	}
	metadata := map[string][]byte{}
	for {
		count, err := readLong()
		if err != nil {
			return nil, err
		}
		if count == 0 {
			break
		}
		for i := int64(0); i < count; i++ {
			key, err := readString()
			if err != nil {
				return nil, err
			}
			n, err := readLong()
			if err != nil || n < 0 || n > int64(len(data)) {
				return nil, fmt.Errorf("error parsing Avro file: invalid metadata length")
			}
			val, err := dataformat_bTake(data, &p, int(n))
			if err != nil {
				return nil, err
			}
			metadata[key] = append([]byte(nil), val...)
		}
	}
	if _, err := dataformat_bTake(data, &p, 16); err != nil {
		return nil, fmt.Errorf("error parsing Avro file: missing sync marker")
	}
	schemaData, ok := metadata["avro.schema"]
	if !ok {
		return nil, fmt.Errorf("error parsing Avro file: missing schema")
	}
	schema, err := dataformat_bParseJSON(schemaData)
	if err != nil {
		return nil, fmt.Errorf("error parsing Avro file: %w", err)
	}
	codec := "null"
	if c, ok := metadata["avro.codec"]; ok && len(c) > 0 {
		codec = string(c)
	}
	ctx := &dataformat_bAvroCtx{named: map[string]any{}}
	dataformat_bAvroRegisterNames(schema, ctx)
	records := []any{}
	for p < len(data) {
		count, err := readLong()
		if err != nil {
			return nil, err
		}
		if count < 0 || count > 1000000 || int64(len(records))+count > 1000000 {
			return nil, fmt.Errorf("error parsing Avro file: record count exceeds limit")
		}
		size, err := readLong()
		if err != nil || size < 0 || size > int64(len(data)) {
			return nil, fmt.Errorf("error parsing Avro file: invalid block size")
		}
		block, err := dataformat_bTake(data, &p, int(size))
		if err != nil {
			return nil, err
		}
		if _, err := dataformat_bTake(data, &p, 16); err != nil {
			return nil, fmt.Errorf("error parsing Avro file: missing sync marker")
		}
		switch codec {
		case "null":
		case "deflate":
			r := flate.NewReader(bytes.NewReader(block))
			block, err = io.ReadAll(io.LimitReader(r, materializeLimit+1))
			_ = r.Close()
			if err != nil {
				return nil, fmt.Errorf("error parsing Avro file: %w", err)
			}
			if int64(len(block)) > materializeLimit {
				return nil, fmt.Errorf("error parsing Avro file: decompressed block exceeds 32 MiB")
			}
		default:
			return nil, fmt.Errorf("error parsing Avro file: unsupported codec %q", codec)
		}
		bp := 0
		for i := int64(0); i < count; i++ {
			v, err := dataformat_bAvroValue(schema, block, &bp, ctx, 0)
			if err != nil {
				return nil, err
			}
			records = append(records, v)
		}
	}
	return records, nil
}

type dataformat_bAvroCtx struct{ named map[string]any }

func dataformat_bAvroRegisterNames(schema any, ctx *dataformat_bAvroCtx) {
	switch s := schema.(type) {
	case map[string]any:
		name, _ := s["name"].(string)
		namespace, _ := s["namespace"].(string)
		if name != "" {
			full := name
			if namespace != "" && !strings.Contains(name, ".") {
				full = namespace + "." + name
			}
			ctx.named[full] = s
			ctx.named[name] = s
		}
		if fields, ok := s["fields"].([]any); ok {
			for _, f := range fields {
				if fm, ok := f.(map[string]any); ok {
					dataformat_bAvroRegisterNames(fm["type"], ctx)
				}
			}
		}
		if items, ok := s["items"]; ok {
			dataformat_bAvroRegisterNames(items, ctx)
		}
		if values, ok := s["values"]; ok {
			dataformat_bAvroRegisterNames(values, ctx)
		}
	case []any:
		for _, item := range s {
			dataformat_bAvroRegisterNames(item, ctx)
		}
	}
}

func dataformat_bTake(data []byte, pos *int, n int) ([]byte, error) {
	if n < 0 || *pos+n > len(data) {
		return nil, fmt.Errorf("truncated Avro data")
	}
	b := data[*pos : *pos+n]
	*pos += n
	return b, nil
}

func dataformat_bAvroLong(data []byte, pos *int) (int64, error) {
	var u uint64
	shift := uint(0)
	for {
		if *pos >= len(data) {
			return 0, fmt.Errorf("truncated Avro long")
		}
		b := data[*pos]
		*pos++
		u |= uint64(b&0x7f) << shift
		if b&0x80 == 0 {
			return int64(u>>1) ^ -int64(u&1), nil
		}
		shift += 7
		if shift > 63 {
			return 0, fmt.Errorf("invalid Avro long")
		}
	}
}

func dataformat_bAvroValue(schema any, data []byte, pos *int, ctx *dataformat_bAvroCtx, depth int) (any, error) {
	if depth > 64 {
		return nil, fmt.Errorf("Avro schema nesting too deep")
	}
	switch s := schema.(type) {
	case string:
		switch s {
		case "null":
			return nil, nil
		case "boolean":
			b, err := dataformat_bTake(data, pos, 1)
			return b[0] != 0, err
		case "int", "long":
			return dataformat_bAvroLong(data, pos)
		case "float":
			b, err := dataformat_bTake(data, pos, 4)
			if err != nil {
				return nil, err
			}
			return float64(math.Float32frombits(binary.LittleEndian.Uint32(b))), nil
		case "double":
			b, err := dataformat_bTake(data, pos, 8)
			if err != nil {
				return nil, err
			}
			return math.Float64frombits(binary.LittleEndian.Uint64(b)), nil
		case "bytes":
			n, err := dataformat_bAvroLong(data, pos)
			if err != nil || n < 0 {
				return nil, fmt.Errorf("invalid Avro bytes length")
			}
			b, err := dataformat_bTake(data, pos, int(n))
			return dataformat_bByteSlice(append([]byte(nil), b...)), err
		case "string":
			n, err := dataformat_bAvroLong(data, pos)
			if err != nil || n < 0 {
				return nil, fmt.Errorf("invalid Avro string length")
			}
			b, err := dataformat_bTake(data, pos, int(n))
			return string(b), err
		}
		if named, ok := ctx.named[s]; ok {
			return dataformat_bAvroValue(named, data, pos, ctx, depth+1)
		}
		return nil, fmt.Errorf("unsupported Avro type %q", s)
	case []any:
		idx, err := dataformat_bAvroLong(data, pos)
		if err != nil || idx < 0 || idx >= int64(len(s)) {
			return nil, fmt.Errorf("invalid Avro union index")
		}
		return dataformat_bAvroValue(s[idx], data, pos, ctx, depth+1)
	case map[string]any:
		t, _ := s["type"].(string)
		switch t {
		case "record", "error":
			fields, _ := s["fields"].([]any)
			out := map[string]any{}
			for _, f := range fields {
				fm, ok := f.(map[string]any)
				if !ok {
					return nil, fmt.Errorf("invalid Avro field")
				}
				name, _ := fm["name"].(string)
				v, err := dataformat_bAvroValue(fm["type"], data, pos, ctx, depth+1)
				if err != nil {
					return nil, err
				}
				out[name] = v
			}
			return out, nil
		case "enum":
			symbols, _ := s["symbols"].([]any)
			idx, err := dataformat_bAvroLong(data, pos)
			if err != nil || idx < 0 || idx >= int64(len(symbols)) {
				return nil, fmt.Errorf("invalid Avro enum index")
			}
			return fmt.Sprint(symbols[idx]), nil
		case "array":
			out := []any{}
			for {
				count, err := dataformat_bAvroLong(data, pos)
				if err != nil {
					return nil, err
				}
				if count == 0 {
					break
				}
				if count < 0 {
					count = -count
					if _, err := dataformat_bAvroLong(data, pos); err != nil {
						return nil, err
					}
				}
				for i := int64(0); i < count; i++ {
					v, err := dataformat_bAvroValue(s["items"], data, pos, ctx, depth+1)
					if err != nil {
						return nil, err
					}
					out = append(out, v)
				}
			}
			return out, nil
		case "map":
			out := map[string]any{}
			for {
				count, err := dataformat_bAvroLong(data, pos)
				if err != nil {
					return nil, err
				}
				if count == 0 {
					break
				}
				if count < 0 {
					count = -count
					if _, err := dataformat_bAvroLong(data, pos); err != nil {
						return nil, err
					}
				}
				for i := int64(0); i < count; i++ {
					n, err := dataformat_bAvroLong(data, pos)
					if err != nil || n < 0 {
						return nil, fmt.Errorf("invalid Avro map key length")
					}
					kb, err := dataformat_bTake(data, pos, int(n))
					if err != nil {
						return nil, err
					}
					v, err := dataformat_bAvroValue(s["values"], data, pos, ctx, depth+1)
					if err != nil {
						return nil, err
					}
					out[string(kb)] = v
				}
			}
			return out, nil
		case "fixed":
			size, _ := s["size"].(int64)
			b, err := dataformat_bTake(data, pos, int(size))
			return dataformat_bByteSlice(append([]byte(nil), b...)), err
		}
		return dataformat_bAvroValue(t, data, pos, ctx, depth+1)
	}
	return nil, fmt.Errorf("invalid Avro schema")
}
