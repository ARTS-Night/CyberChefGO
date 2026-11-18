package ops

import (
	"bytes"
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

func registerCodeTidyBSON(r *engine.Registry) {
	codetidyAdd(r, "BSON serialise", nil, func(_ context.Context, _ []any, b []byte) ([]byte, error) {
		if len(b) == 0 {
			return b, nil
		}
		var v any
		if e := json.Unmarshal(b, &v); e != nil {
			return nil, e
		}
		return codetidyBSONEncode(v, 0)
	})
	codetidyAdd(r, "BSON deserialise", nil, func(_ context.Context, _ []any, b []byte) ([]byte, error) {
		if len(b) == 0 {
			return b, nil
		}
		v, n, e := codetidyBSONDecode(b, 0, false)
		if e != nil {
			return nil, e
		}
		if n != len(b) {
			return nil, fmt.Errorf("trailing BSON data")
		}
		return json.MarshalIndent(v, "", "  ")
	})
}
func codetidyBSONEncode(v any, depth int) ([]byte, error) {
	if depth > 100 {
		return nil, fmt.Errorf("BSON nesting too deep")
	}
	var keys []string
	var m map[string]any
	switch x := v.(type) {
	case map[string]any:
		m = x
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
	case []any:
		m = map[string]any{}
		for i, y := range x {
			k := strconv.Itoa(i)
			keys = append(keys, k)
			m[k] = y
		}
	default:
		return nil, fmt.Errorf("BSON document must be an object or array")
	}
	var out bytes.Buffer
	out.Write(make([]byte, 4))
	for _, k := range keys {
		if strings.ContainsRune(k, 0) {
			return nil, fmt.Errorf("BSON key contains NUL")
		}
		val := m[k]
		var t byte
		var data bytes.Buffer
		switch x := val.(type) {
		case nil:
			t = 10
		case bool:
			t = 8
			if x {
				data.WriteByte(1)
			} else {
				data.WriteByte(0)
			}
		case string:
			t = 2
			binary.Write(&data, binary.LittleEndian, int32(len(x)+1))
			data.WriteString(x)
			data.WriteByte(0)
		case float64:
			if x == math.Trunc(x) && x >= math.MinInt32 && x <= math.MaxInt32 {
				t = 16
				binary.Write(&data, binary.LittleEndian, int32(x))
			} else {
				t = 1
				binary.Write(&data, binary.LittleEndian, x)
			}
		case map[string]any, []any:
			if _, ok := x.([]any); ok {
				t = 4
			} else {
				t = 3
			}
			d, e := codetidyBSONEncode(x, depth+1)
			if e != nil {
				return nil, e
			}
			data.Write(d)
		default:
			return nil, fmt.Errorf("unsupported BSON value")
		}
		out.WriteByte(t)
		out.WriteString(k)
		out.WriteByte(0)
		out.Write(data.Bytes())
	}
	out.WriteByte(0)
	b := out.Bytes()
	if len(b) > math.MaxInt32 {
		return nil, fmt.Errorf("BSON document too large")
	}
	binary.LittleEndian.PutUint32(b, uint32(len(b)))
	return b, nil
}
func codetidyBSONDecode(b []byte, depth int, array bool) (any, int, error) {
	bad := func() (any, int, error) { return nil, 0, fmt.Errorf("invalid or truncated BSON document") }
	if depth > 100 || len(b) < 5 {
		return bad()
	}
	n := int(int32(binary.LittleEndian.Uint32(b)))
	if n < 5 || n > len(b) || b[n-1] != 0 {
		return bad()
	}
	b = b[:n]
	p := 4
	m := map[string]any{}
	var arr []any
	for p < n-1 {
		t := b[p]
		p++
		end := bytes.IndexByte(b[p:n], 0)
		if end < 0 {
			return bad()
		}
		k := string(b[p : p+end])
		p += end + 1
		var v any
		switch t {
		case 1:
			if p+8 > n-1 {
				return bad()
			}
			v = math.Float64frombits(binary.LittleEndian.Uint64(b[p:]))
			p += 8
		case 2:
			if p+4 > n-1 {
				return bad()
			}
			l := int(int32(binary.LittleEndian.Uint32(b[p:])))
			p += 4
			if l < 1 || l > n-1-p || b[p+l-1] != 0 {
				return bad()
			}
			v = string(b[p : p+l-1])
			p += l
		case 3, 4:
			var used int
			var e error
			v, used, e = codetidyBSONDecode(b[p:n-1], depth+1, t == 4)
			if e != nil {
				return nil, 0, e
			}
			p += used
		case 8:
			if p >= n-1 || b[p] > 1 {
				return bad()
			}
			v = b[p] == 1
			p++
		case 10:
			v = nil
		case 16:
			if p+4 > n-1 {
				return bad()
			}
			v = int32(binary.LittleEndian.Uint32(b[p:]))
			p += 4
		case 18:
			if p+8 > n-1 {
				return bad()
			}
			v = int64(binary.LittleEndian.Uint64(b[p:]))
			p += 8
		default:
			return nil, 0, fmt.Errorf("unsupported BSON type 0x%02x", t)
		}
		if array {
			if k != strconv.Itoa(len(arr)) {
				return bad()
			}
			arr = append(arr, v)
		} else {
			m[k] = v
		}
	}
	if p != n-1 {
		return bad()
	}
	if array {
		if arr == nil {
			arr = []any{}
		}
		return arr, n, nil
	}
	return m, n, nil
}
