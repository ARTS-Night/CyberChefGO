// Package ops contains the Data format operations implemented for this slice.
package ops

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

func registerDataFormatBAMF(reg *engine.Registry) {
	formatOption := engine.Ingredient{
		Name: "Format", Type: "option", Value: "AMF3",
		Options: []string{"AMF0", "AMF3"},
	}
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("AMF Decode"), Name: "AMF Decode", Category: "Data format",
		InputType: "ArrayBuffer", OutputType: "JSON", Ingredients: []engine.Ingredient{formatOption},
		Runner: dataformat_bAMFDecode,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("AMF Encode"), Name: "AMF Encode", Category: "Data format",
		InputType: "JSON", OutputType: "ArrayBuffer", Ingredients: []engine.Ingredient{formatOption},
		Runner: dataformat_bAMFEncode,
	})
}

func dataformat_bAMFDecode(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	format := engine.ArgString(args, 0, "AMF3")
	data, err := materialize(ctx, in, env, materializeLimit)
	if err != nil {
		return nil, err
	}
	var value any
	if format == "AMF0" {
		d := &dataformat_bAMF0Decoder{data: data}
		value, err = d.value()
	} else {
		d := &dataformat_bAMF3Decoder{data: data, strings: []string{}, traits: []dataformat_bAMFTraits{}, objects: []any{}}
		value, err = d.value()
	}
	if err != nil {
		return nil, err
	}
	out, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return nil, err
	}
	return engine.FromBytes(out), nil
}

func dataformat_bAMFEncode(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	format := engine.ArgString(args, 0, "AMF3")
	data, err := materialize(ctx, in, env, materializeLimit)
	if err != nil {
		return nil, err
	}
	var value any
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("invalid JSON input: %w", err)
	}
	var out []byte
	if format == "AMF0" {
		e := &dataformat_bAMF0Encoder{}
		out, err = e.value(value)
	} else {
		e := &dataformat_bAMF3Encoder{strings: map[string]int{}, traits: map[string]int{}, objects: map[any]int{}}
		out, err = e.value(value)
	}
	if err != nil {
		return nil, err
	}
	return engine.FromBytes(out), nil
}

// ---------- AMF0 ----------

type dataformat_bAMF0Decoder struct {
	data []byte
	pos  int
	refs []any
}

func (d *dataformat_bAMF0Decoder) take(n int) ([]byte, error) {
	if n < 0 || d.pos+n > len(d.data) {
		return nil, fmt.Errorf("truncated AMF0 data")
	}
	b := d.data[d.pos : d.pos+n]
	d.pos += n
	return b, nil
}

func (d *dataformat_bAMF0Decoder) u16() (uint16, error) {
	b, err := d.take(2)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint16(b), nil
}

func (d *dataformat_bAMF0Decoder) u32() (uint32, error) {
	b, err := d.take(4)
	if err != nil {
		return 0, err
	}
	return binary.BigEndian.Uint32(b), nil
}

func (d *dataformat_bAMF0Decoder) f64() (float64, error) {
	b, err := d.take(8)
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
}

func (d *dataformat_bAMF0Decoder) str() (string, error) {
	n, err := d.u16()
	if err != nil {
		return "", err
	}
	b, err := d.take(int(n))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func (d *dataformat_bAMF0Decoder) value() (any, error) {
	marker, err := d.take(1)
	if err != nil {
		return nil, err
	}
	switch marker[0] {
	case 0x00: // Number
		return d.f64()
	case 0x01: // Boolean
		b, err := d.take(1)
		if err != nil {
			return nil, err
		}
		return b[0] != 0, nil
	case 0x02: // String
		return d.str()
	case 0x03: // Object
		obj := map[string]any{}
		d.refs = append(d.refs, obj)
		if err := d.properties(obj, false); err != nil {
			return nil, err
		}
		return obj, nil
	case 0x04: // MovieClip
		return nil, fmt.Errorf("AMF0 MovieClip is not supported")
	case 0x05:
		return nil, nil
	case 0x06:
		return dataformat_bUndefined{}, nil
	case 0x07: // Reference
		n, err := d.u16()
		if err != nil {
			return nil, err
		}
		if int(n) >= len(d.refs) {
			return nil, fmt.Errorf("invalid AMF0 reference %d", n)
		}
		return d.refs[n], nil
	case 0x08: // ECMA array
		if _, err := d.u32(); err != nil {
			return nil, err
		}
		obj := map[string]any{}
		d.refs = append(d.refs, obj)
		if err := d.properties(obj, false); err != nil {
			return nil, err
		}
		return obj, nil
	case 0x0a: // Strict array
		n, err := d.u32()
		if err != nil {
			return nil, err
		}
		arr := make([]any, 0, n)
		d.refs = append(d.refs, arr)
		for i := uint32(0); i < n; i++ {
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		return arr, nil
	case 0x0b: // Date
		ms, err := d.f64()
		if err != nil {
			return nil, err
		}
		if _, err := d.take(2); err != nil {
			return nil, err
		}
		return time.UnixMilli(int64(ms)).UTC().Format(time.RFC3339Nano), nil
	case 0x0c: // Long string
		n, err := d.u32()
		if err != nil {
			return "", err
		}
		b, err := d.take(int(n))
		if err != nil {
			return "", err
		}
		return string(b), nil
	case 0x0d, 0x0e: // Unsupported, RecordSet
		return nil, nil
	case 0x0f: // XML document
		s, err := d.str()
		if err != nil {
			return nil, err
		}
		if n, err := d.u32(); err != nil {
			return nil, err
		} else if int(n) > len(d.data)-d.pos {
			return nil, fmt.Errorf("truncated AMF0 XML document")
		} else {
			d.pos += int(n)
		}
		return s, nil
	case 0x10: // Typed object
		if _, err := d.str(); err != nil {
			return nil, err
		}
		obj := map[string]any{}
		d.refs = append(d.refs, obj)
		if err := d.properties(obj, false); err != nil {
			return nil, err
		}
		return obj, nil
	case 0x11: // AVM+ (AMF3)
		d3 := &dataformat_bAMF3Decoder{
			data: d.data[d.pos:], strings: []string{}, traits: []dataformat_bAMFTraits{}, objects: []any{},
		}
		v, err := d3.value()
		if err != nil {
			return nil, err
		}
		d.pos += d3.pos
		return v, nil
	default:
		return nil, fmt.Errorf("unsupported AMF0 marker 0x%02x", marker[0])
	}
}

func (d *dataformat_bAMF0Decoder) properties(obj map[string]any, _ bool) error {
	for {
		if d.pos >= len(d.data) {
			return fmt.Errorf("unterminated AMF0 object")
		}
		if d.data[d.pos] == 0x09 {
			d.pos++
			return nil
		}
		key, err := d.str()
		if err != nil {
			return err
		}
		v, err := d.value()
		if err != nil {
			return err
		}
		obj[key] = v
	}
}

type dataformat_bAMF0Encoder struct{}

func (e *dataformat_bAMF0Encoder) value(v any) ([]byte, error) {
	switch v := v.(type) {
	case nil:
		return []byte{0x05}, nil
	case dataformat_bUndefined:
		return []byte{0x06}, nil
	case bool:
		if v {
			return []byte{0x01, 0x01}, nil
		}
		return []byte{0x01, 0x00}, nil
	case json.Number:
		f, err := v.Float64()
		if err != nil {
			return nil, err
		}
		return dataformat_bAMF0Number(f)
	case float64:
		return dataformat_bAMF0Number(v)
	case int:
		return dataformat_bAMF0Number(float64(v))
	case string:
		if len(v) > 0xffff {
			b := make([]byte, 5)
			b[0] = 0x0c
			binary.BigEndian.PutUint32(b[1:], uint32(len(v)))
			return append(b, v...), nil
		}
		b := make([]byte, 3)
		b[0] = 0x02
		binary.BigEndian.PutUint16(b[1:], uint16(len(v)))
		return append(b, v...), nil
	case []any:
		b := make([]byte, 5)
		b[0] = 0x0a
		binary.BigEndian.PutUint32(b[1:], uint32(len(v)))
		for _, item := range v {
			part, err := e.value(item)
			if err != nil {
				return nil, err
			}
			b = append(b, part...)
		}
		return b, nil
	case map[string]any:
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		b := []byte{0x03}
		for _, k := range keys {
			part, err := e.value(v[k])
			if err != nil {
				return nil, err
			}
			b = append(b, 0x00, byte(len(k)>>8), byte(len(k)))
			b = append(b, k...)
			b = append(b, part...)
		}
		return append(b, 0x00, 0x00, 0x09), nil
	default:
		return nil, fmt.Errorf("cannot AMF0-encode %T", v)
	}
}

func dataformat_bAMF0Number(f float64) ([]byte, error) {
	b := make([]byte, 9)
	b[0] = 0x00
	binary.BigEndian.PutUint64(b[1:], math.Float64bits(f))
	return b, nil
}

// ---------- AMF3 ----------

type dataformat_bUndefined struct{}

func (dataformat_bUndefined) MarshalJSON() ([]byte, error) { return []byte("null"), nil }

type dataformat_bAMFTraits struct {
	ClassName string
	Dynamic   bool
	External  bool
	Props     []string
}

type dataformat_bAMF3Decoder struct {
	data    []byte
	pos     int
	strings []string
	traits  []dataformat_bAMFTraits
	objects []any
}

func (d *dataformat_bAMF3Decoder) take(n int) ([]byte, error) {
	if n < 0 || d.pos+n > len(d.data) {
		return nil, fmt.Errorf("truncated AMF3 data")
	}
	b := d.data[d.pos : d.pos+n]
	d.pos += n
	return b, nil
}

func (d *dataformat_bAMF3Decoder) u29() (int, error) {
	var v int
	for i := 0; i < 4; i++ {
		b, err := d.take(1)
		if err != nil {
			return 0, err
		}
		if i == 3 {
			return v<<8 | int(b[0]), nil
		}
		v = v<<7 | int(b[0]&0x7f)
		if b[0]&0x80 == 0 {
			return v, nil
		}
	}
	return v, nil
}

func (d *dataformat_bAMF3Decoder) f64() (float64, error) {
	b, err := d.take(8)
	if err != nil {
		return 0, err
	}
	return math.Float64frombits(binary.BigEndian.Uint64(b)), nil
}

func (d *dataformat_bAMF3Decoder) stringValue() (string, error) {
	n, err := d.u29()
	if err != nil {
		return "", err
	}
	if n&1 == 0 {
		idx := n >> 1
		if idx >= len(d.strings) {
			return "", fmt.Errorf("invalid AMF3 string reference %d", idx)
		}
		return d.strings[idx], nil
	}
	length := n >> 1
	b, err := d.take(length)
	if err != nil {
		return "", err
	}
	s := string(b)
	d.strings = append(d.strings, s)
	return s, nil
}

func (d *dataformat_bAMF3Decoder) ref(v any) any {
	d.objects = append(d.objects, v)
	return v
}

func (d *dataformat_bAMF3Decoder) value() (any, error) {
	marker, err := d.take(1)
	if err != nil {
		return nil, err
	}
	switch marker[0] {
	case 0x00:
		return dataformat_bUndefined{}, nil
	case 0x01:
		return nil, nil
	case 0x02:
		return false, nil
	case 0x03:
		return true, nil
	case 0x04:
		n, err := d.u29()
		if err != nil {
			return 0, err
		}
		if n&0x10000000 != 0 {
			n -= 0x20000000
		}
		return n, nil
	case 0x05:
		return d.f64()
	case 0x06:
		return d.stringValue()
	case 0x07, 0x0b: // XML document, XML
		s, err := d.stringValue()
		if err != nil {
			return nil, err
		}
		return d.ref(s), nil
	case 0x08: // Date
		indicator, err := d.u29()
		if err != nil {
			return nil, err
		}
		if indicator&1 == 0 {
			idx := indicator >> 1
			if idx >= len(d.objects) {
				return nil, fmt.Errorf("invalid AMF3 date reference %d", idx)
			}
			return d.objects[idx], nil
		}
		ms, err := d.f64()
		if err != nil {
			return nil, err
		}
		v := time.UnixMilli(int64(ms)).UTC().Format(time.RFC3339Nano)
		return d.ref(v), nil
	case 0x09: // Array
		header, err := d.u29()
		if err != nil {
			return nil, err
		}
		if header&1 == 0 {
			idx := header >> 1
			if idx >= len(d.objects) {
				return nil, fmt.Errorf("invalid AMF3 array reference %d", idx)
			}
			return d.objects[idx], nil
		}
		denseCount := header >> 1
		assoc := map[string]any{}
		arr := make([]any, 0, denseCount)
		container := &dataformat_bAMFArray{Assoc: assoc, Dense: arr}
		d.objects = append(d.objects, container)
		for {
			key, err := d.stringValue()
			if err != nil {
				return nil, err
			}
			if key == "" {
				break
			}
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			assoc[key] = v
		}
		for i := 0; i < denseCount; i++ {
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			arr = append(arr, v)
		}
		if len(assoc) == 0 {
			return d.replaceObject(container, arr), nil
		}
		return container, nil
	case 0x0a: // Object
		header, err := d.u29()
		if err != nil {
			return nil, err
		}
		if header&1 == 0 {
			idx := header >> 1
			if idx >= len(d.objects) {
				return nil, fmt.Errorf("invalid AMF3 object reference %d", idx)
			}
			return d.objects[idx], nil
		}
		inline := header&0x2 != 0
		classRef := header >> 2
		obj := map[string]any{}
		d.objects = append(d.objects, obj)
		var traits dataformat_bAMFTraits
		if inline {
			external := classRef&0x1 != 0
			dynamic := classRef&0x2 != 0
			propCount := classRef >> 2
			className, err := d.stringValue()
			if err != nil {
				return nil, err
			}
			traits = dataformat_bAMFTraits{
				ClassName: className, Dynamic: dynamic, External: external,
			}
			for i := 0; i < propCount; i++ {
				p, err := d.stringValue()
				if err != nil {
					return nil, err
				}
				traits.Props = append(traits.Props, p)
			}
			d.traits = append(d.traits, traits)
		} else {
			if classRef >= len(d.traits) {
				return nil, fmt.Errorf("invalid AMF3 traits reference %d", classRef)
			}
			traits = d.traits[classRef]
		}
		for _, p := range traits.Props {
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			obj[p] = v
		}
		if traits.External {
			// Externalizable data is opaque without a registration. Consume a
			// best-effort balanced value if possible; most inputs use literals.
			if _, err := d.value(); err != nil {
				return nil, err
			}
		}
		if traits.Dynamic {
			for {
				key, err := d.stringValue()
				if err != nil {
					return nil, err
				}
				if key == "" {
					break
				}
				v, err := d.value()
				if err != nil {
					return nil, err
				}
				obj[key] = v
			}
		}
		return obj, nil
	case 0x0c: // ByteArray
		header, err := d.u29()
		if err != nil {
			return nil, err
		}
		if header&1 == 0 {
			idx := header >> 1
			if idx >= len(d.objects) {
				return nil, fmt.Errorf("invalid AMF3 bytearray reference %d", idx)
			}
			return d.objects[idx], nil
		}
		n := header >> 1
		b, err := d.take(n)
		if err != nil {
			return nil, err
		}
		v := map[string]any{"type": "Buffer", "data": dataformat_bByteSlice(b)}
		return d.ref(v), nil
	case 0x0d, 0x0e, 0x0f, 0x10: // Vectors
		header, err := d.u29()
		if err != nil {
			return nil, err
		}
		if header&1 == 0 {
			idx := header >> 1
			if idx >= len(d.objects) {
				return nil, fmt.Errorf("invalid AMF3 vector reference %d", idx)
			}
			return d.objects[idx], nil
		}
		n := header >> 1
		fixed, err := d.take(1)
		if err != nil {
			return nil, err
		}
		arr := make([]any, 0, n)
		container := &dataformat_bAMFArray{Dense: arr}
		d.objects = append(d.objects, container)
		for i := 0; i < n; i++ {
			var v any
			switch marker[0] {
			case 0x0d:
				x, err := d.take(4)
				if err != nil {
					return nil, err
				}
				iv := int32(binary.BigEndian.Uint32(x))
				v = int(iv)
			case 0x0e:
				x, err := d.take(4)
				if err != nil {
					return nil, err
				}
				v = binary.BigEndian.Uint32(x)
			case 0x0f:
				v, err = d.f64()
				if err != nil {
					return nil, err
				}
			default:
				v, err = d.value()
				if err != nil {
					return nil, err
				}
			}
			arr = append(arr, v)
		}
		_ = fixed
		return d.replaceObject(container, arr), nil
	case 0x11: // Dictionary
		header, err := d.u29()
		if err != nil {
			return nil, err
		}
		if header&1 == 0 {
			idx := header >> 1
			if idx >= len(d.objects) {
				return nil, fmt.Errorf("invalid AMF3 dictionary reference %d", idx)
			}
			return d.objects[idx], nil
		}
		weak, err := d.take(1)
		if err != nil {
			return nil, err
		}
		n := header >> 1
		obj := map[string]any{}
		d.objects = append(d.objects, obj)
		for i := 0; i < n; i++ {
			k, err := d.value()
			if err != nil {
				return nil, err
			}
			v, err := d.value()
			if err != nil {
				return nil, err
			}
			obj[dataformat_bJSKey(k)] = v
		}
		_ = weak
		return obj, nil
	default:
		return nil, fmt.Errorf("unsupported AMF3 marker 0x%02x", marker[0])
	}
}

func (d *dataformat_bAMF3Decoder) replaceObject(old any, replacement any) any {
	for i, v := range d.objects {
		if v == old {
			d.objects[i] = replacement
			break
		}
	}
	return replacement
}

type dataformat_bAMFArray struct {
	Assoc map[string]any
	Dense []any
}

func (a *dataformat_bAMFArray) MarshalJSON() ([]byte, error) {
	// CyberChef's JS output serialises AMF arrays as JSON objects with numeric
	// string keys when associative entries are present, and as JSON arrays when
	// they are not. The decoder collapses pure arrays already.
	m := map[string]any{}
	for k, v := range a.Assoc {
		m[k] = v
	}
	for i, v := range a.Dense {
		m[strconv.Itoa(i)] = v
	}
	return json.Marshal(m)
}

type dataformat_bByteSlice []byte

func (b dataformat_bByteSlice) MarshalJSON() ([]byte, error) {
	parts := make([]string, len(b))
	for i, v := range b {
		parts[i] = strconv.Itoa(int(v))
	}
	return []byte("[" + strings.Join(parts, ",") + "]"), nil
}

func dataformat_bJSKey(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case json.Number:
		return string(v)
	case float64:
		if v == math.Trunc(v) {
			return strconv.FormatInt(int64(v), 10)
		}
		return strconv.FormatFloat(v, 'g', -1, 64)
	case int:
		return strconv.Itoa(v)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return "null"
	default:
		b, _ := json.Marshal(v)
		return string(b)
	}
}

type dataformat_bAMF3Encoder struct {
	strings map[string]int
	traits  map[string]int
	objects map[any]int
}

func (e *dataformat_bAMF3Encoder) u29(v int) []byte {
	if v < 0 {
		v += 1 << 29
	}
	var out []byte
	if v >= 1<<21 {
		out = append(out, byte(0x80|((v>>21)&0x7f)))
	}
	if v >= 1<<14 {
		out = append(out, byte(0x80|((v>>14)&0x7f)))
	}
	if v >= 1<<7 {
		out = append(out, byte(0x80|((v>>7)&0x7f)))
	}
	out = append(out, byte(v&0x7f))
	return out
}

func (e *dataformat_bAMF3Encoder) writeString(s string) ([]byte, error) {
	if idx, ok := e.strings[s]; ok {
		return append([]byte{0x06}, e.u29(idx<<1)...), nil
	}
	idx := len(e.strings)
	e.strings[s] = idx
	out := []byte{0x06}
	out = append(out, e.u29(len(s)<<1|1)...)
	return append(out, s...), nil
}

func (e *dataformat_bAMF3Encoder) value(v any) ([]byte, error) {
	switch v := v.(type) {
	case nil:
		return []byte{0x01}, nil
	case dataformat_bUndefined:
		return []byte{0x00}, nil
	case bool:
		if v {
			return []byte{0x03}, nil
		}
		return []byte{0x02}, nil
	case int:
		if v >= -(1<<28) && v < 1<<28 {
			return append([]byte{0x04}, e.u29(v)...), nil
		}
		return e.double(float64(v))
	case json.Number:
		if i, err := v.Int64(); err == nil && i >= -(1<<28) && i < 1<<28 {
			return append([]byte{0x04}, e.u29(int(i))...), nil
		}
		f, err := v.Float64()
		if err != nil {
			return nil, err
		}
		return e.double(f)
	case float64:
		if v == math.Trunc(v) && v >= -(1<<28) && v < 1<<28 {
			return append([]byte{0x04}, e.u29(int(v))...), nil
		}
		return e.double(v)
	case string:
		return e.writeString(v)
	case []any:
		if idx, ok := e.objects[fmtaSliceKey(v)]; ok {
			return append([]byte{0x09}, e.u29(idx<<1)...), nil
		}
		header := e.u29(len(v)<<1 | 1)
		out := []byte{0x09}
		out = append(out, header...)
		e.objects[fmtaSliceKey(v)] = len(e.objects)
		out = append(out, 0x01) // empty associative section
		for _, item := range v {
			part, err := e.value(item)
			if err != nil {
				return nil, err
			}
			out = append(out, part...)
		}
		return out, nil
	case map[string]any:
		if idx, ok := e.objects[fmtMapKey(v)]; ok {
			return append([]byte{0x0a}, e.u29(idx<<1)...), nil
		}
		if buf, ok := dataformat_bAsByteArray(v); ok {
			out := []byte{0x0c}
			out = append(out, e.u29(len(buf)<<1|1)...)
			return append(out, buf...), nil
		}
		keys := make([]string, 0, len(v))
		for k := range v {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		e.objects[fmtMapKey(v)] = len(e.objects)
		traitsKey := "object:" + strings.Join(keys, "\x00")
		traitIdx, known := e.traits[traitsKey]
		header := (len(keys) << 4) | 0x03
		if known {
			header = (traitIdx << 2) | 0x01
		} else {
			e.traits[traitsKey] = len(e.traits)
		}
		out := []byte{0x0a}
		out = append(out, e.u29(header)...)
		if !known {
			out = append(out, e.u29(1)...) // empty class name
			for _, k := range keys {
				s, err := e.writeString(k)
				if err != nil {
					return nil, err
				}
				// writeString adds a String marker; object property names use
				// a bare string value instead.
				out = append(out, s[1:]...)
			}
		}
		for _, k := range keys {
			part, err := e.value(v[k])
			if err != nil {
				return nil, err
			}
			out = append(out, part...)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("cannot AMF3-encode %T", v)
	}
}

func (e *dataformat_bAMF3Encoder) double(f float64) ([]byte, error) {
	b := make([]byte, 9)
	b[0] = 0x05
	binary.BigEndian.PutUint64(b[1:], math.Float64bits(f))
	return b, nil
}

func dataformat_bAsByteArray(v map[string]any) ([]byte, bool) {
	t, ok := v["type"].(string)
	if !ok || t != "Buffer" {
		return nil, false
	}
	data, ok := v["data"]
	if !ok {
		return nil, false
	}
	arr, ok := data.([]any)
	if !ok {
		return nil, false
	}
	out := make([]byte, 0, len(arr))
	for _, item := range arr {
		n, ok := item.(json.Number)
		if !ok {
			return nil, false
		}
		u, err := strconv.ParseUint(string(n), 10, 8)
		if err != nil {
			return nil, false
		}
		out = append(out, byte(u))
	}
	return out, true
}

// The following helpers give maps and slices stable identities for AMF3
// reference tracking. They are only used as map keys inside a single encode.
func fmtMapKey(v map[string]any) string {
	keys := make([]string, 0, len(v))
	for k := range v {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	for _, k := range keys {
		b.WriteString(strconv.Itoa(len(k)))
		b.WriteByte(':')
		b.WriteString(k)
		b.WriteByte('=')
		raw, _ := json.Marshal(v[k])
		b.Write(raw)
		b.WriteByte(';')
	}
	return "map:" + b.String()
}

func fmtaSliceKey(v []any) string {
	var b strings.Builder
	for _, item := range v {
		raw, _ := json.Marshal(item)
		b.Write(raw)
		b.WriteByte(';')
	}
	return "arr:" + b.String()
}
