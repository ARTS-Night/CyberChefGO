// Package ops contains the Data format operations implemented for this slice.
package ops

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf16"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

func registerDataFormatBBinary(reg *engine.Registry) {
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("PEM to Hex"), Name: "PEM to Hex", Category: "Data format",
		InputType: "string", OutputType: "string", Runner: dataformat_bPEMToHex,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Hex to PEM"), Name: "Hex to PEM", Category: "Data format",
		InputType: "string", OutputType: "string",
		Ingredients: []engine.Ingredient{{Name: "Header string", Type: "string", Value: "CERTIFICATE"}},
		Runner:      dataformat_bHexToPEM,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Parse TLV"), Name: "Parse TLV", Category: "Data format",
		InputType: "ArrayBuffer", OutputType: "JSON",
		Ingredients: []engine.Ingredient{
			{Name: "Type/Key size", Type: "number", Value: 1},
			{Name: "Length size", Type: "number", Value: 1},
			{Name: "Use BER", Type: "boolean", Value: false},
		},
		Runner: dataformat_bParseTLV,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Parse ASN.1 hex string"), Name: "Parse ASN.1 hex string", Category: "Data format",
		InputType: "string", OutputType: "string",
		Ingredients: []engine.Ingredient{
			{Name: "Starting index", Type: "number", Value: 0},
			{Name: "Truncate octet strings longer than", Type: "number", Value: 32},
		},
		Runner: dataformat_bParseASN1,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Change IP format"), Name: "Change IP format", Category: "Data format",
		InputType: "string", OutputType: "string",
		Ingredients: []engine.Ingredient{
			{Name: "Input format", Type: "option", Value: "Dotted Decimal", Options: []string{"Dotted Decimal", "Decimal", "Octal", "Hex"}},
			{Name: "Output format", Type: "option", Value: "Dotted Decimal", Options: []string{"Dotted Decimal", "Decimal", "Octal", "Hex"}},
		},
		Runner: dataformat_bChangeIPFormat,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Show Base64 offsets"), Name: "Show Base64 offsets", Category: "Data format",
		InputType: "byteArray", OutputType: "html",
		Ingredients: []engine.Ingredient{
			{Name: "Alphabet", Type: "binaryString", Value: "A-Za-z0-9+/="},
			{Name: "Show variable chars and padding", Type: "boolean", Value: true},
			{Name: "Input format", Type: "option", Value: "Raw", Options: []string{"Raw", "Base64"}},
		},
		Runner: dataformat_bShowBase64Offsets,
	})
	register(reg, engine.Operation{
		Supported: true, ID: catalog.ID("Swap endianness"), Name: "Swap endianness", Category: "Data format",
		InputType: "string", OutputType: "string",
		Ingredients: []engine.Ingredient{
			{Name: "Data format", Type: "option", Value: "Hex", Options: []string{"Hex", "Raw"}},
			{Name: "Word length (bytes)", Type: "number", Value: 4},
			{Name: "Pad incomplete words", Type: "boolean", Value: true},
		},
		Runner: dataformat_bSwapEndianness,
	})
}

var dataformat_bPEMHeader = regexp.MustCompile(`-----BEGIN ([A-Z][A-Z ]+[A-Z])-----`)

func dataformat_bPEMToHex(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		input := string(data)
		var out []string
		for _, loc := range dataformat_bPEMHeader.FindAllStringSubmatchIndex(input, -1) {
			label := input[loc[2]:loc[3]]
			start := loc[1]
			footer := "-----END " + label + "-----"
			end := strings.Index(input[start:], footer)
			if end < 0 {
				return nil, fmt.Errorf("PEM footer '%s' not found", footer)
			}
			end += start
			b64 := dataformat_bStripWhitespace(input[start:end])
			decoded, err := base64.StdEncoding.DecodeString(b64)
			if err != nil {
				return nil, err
			}
			out = append(out, strings.ToLower(hex.EncodeToString(decoded)))
		}
		return []byte(strings.Join(out, "\n")), nil
	})
}

func dataformat_bStripWhitespace(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r != ' ' && r != '\t' && r != '\r' && r != '\n' && r != '\f' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func dataformat_bHexToPEM(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	header := engine.ArgString(args, 0, "CERTIFICATE")
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		h := dataformat_bStripWhitespace(string(data))
		raw, err := hex.DecodeString(h)
		if err != nil {
			return nil, err
		}
		b64 := base64.StdEncoding.EncodeToString(raw)
		var body strings.Builder
		for len(b64) > 64 {
			body.WriteString(b64[:64])
			body.WriteString("\r\n")
			b64 = b64[64:]
		}
		body.WriteString(b64)
		out := "-----BEGIN " + header + "-----\r\n" + body.String() + "\r\n-----END " + header + "-----\r\n"
		return []byte(out), nil
	})
}

func dataformat_bParseTLV(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	keySize := engine.ArgInt(args, 0, 1)
	lenSize := engine.ArgInt(args, 1, 1)
	ber := engine.ArgBool(args, 2, false)
	if keySize < 0 || lenSize < 0 || lenSize > 8 {
		return nil, fmt.Errorf("Type size must not be negative and Length size must be between 0 and 8")
	}
	if keySize <= 0 && lenSize <= 0 {
		return nil, fmt.Errorf("Type or Length size must be greater than 0")
	}
	data, err := materialize(ctx, in, env, materializeLimit)
	if err != nil {
		return nil, err
	}
	pos := 0
	out := []any{}
	for pos < len(data) {
		item := map[string]any{}
		if keySize > 0 {
			if pos+keySize > len(data) {
				return nil, fmt.Errorf("truncated TLV key")
			}
			item["key"] = dataformat_bByteSlice(data[pos : pos+keySize])
			pos += keySize
		}
		length := 0
		if ber && pos < len(data) {
			first := data[pos]
			if first&0x80 != 0 {
				n := int(first & 0x7f)
				if n == 0 || n > 4 || pos+1+n > len(data) {
					return nil, fmt.Errorf("invalid BER length")
				}
				pos++
				for i := 0; i < n; i++ {
					length = length<<8 | int(data[pos+i])
				}
				pos += n
			} else {
				length = int(first & 0x7f)
				pos++
			}
		} else {
			if pos+lenSize > len(data) {
				return nil, fmt.Errorf("truncated TLV length")
			}
			for i := 0; i < lenSize; i++ {
				length += int(data[pos+i]) << (8 * i)
			}
			pos += lenSize
		}
		item["length"] = length
		end := pos + length
		if end > len(data) {
			end = len(data)
		}
		item["value"] = dataformat_bByteSlice(data[pos:end])
		pos += length
		out = append(out, item)
	}
	b, err := json.MarshalIndent(out, "", "    ")
	if err != nil {
		return nil, err
	}
	return engine.FromBytes(b), nil
}

func dataformat_bParseASN1(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	index := engine.ArgInt(args, 0, 0)
	truncate := engine.ArgInt(args, 1, 32)
	if index < 0 {
		return nil, fmt.Errorf("Starting index must not be negative")
	}
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		h := strings.ToLower(dataformat_bStripWhitespace(string(data)))
		if len(h)%2 != 0 {
			return nil, fmt.Errorf("invalid ASN.1 hex string")
		}
		if _, err := hex.DecodeString(h); err != nil {
			return nil, fmt.Errorf("invalid ASN.1 hex string")
		}
		return []byte(dataformat_bASN1Dump(h, index, truncate, "")), nil
	})
}

type dataformat_bASN1Opts struct {
	truncate int
	extName  string
}

func dataformat_bASN1Dump(h string, index, truncate int, indent string) string {
	return dataformat_bASN1DumpOpts(h, index, dataformat_bASN1Opts{truncate: truncate}, indent)
}

func dataformat_bASN1DumpOpts(h string, index int, opts dataformat_bASN1Opts, indent string) string {
	if index+2 > len(h) {
		return indent + "UNKNOWN(0) \n"
	}
	tag := h[index : index+2]
	value, vstart, vlen, ok := dataformat_bASN1Value(h, index)
	if !ok {
		return indent + "UNKNOWN(" + fmt.Sprint(dataformat_bHexByte(tag)) + ") \n"
	}
	trunc := func(s string) string {
		n := opts.truncate
		if n < 0 {
			n = 32
		}
		if len(s) <= n*2 {
			return s
		}
		return s[:n] + "..(total " + strconv.Itoa(len(s)/2) + "bytes).." + s[len(s)-n:]
	}
	_ = vstart
	_ = vlen
	switch tag {
	case "01":
		if value == "00" {
			return indent + "BOOLEAN FALSE\n"
		}
		return indent + "BOOLEAN TRUE\n"
	case "02":
		return indent + "INTEGER " + trunc(value) + "\n"
	case "03":
		if len(value) >= 2 && dataformat_bIsASN1Hex(value[2:]) {
			return indent + "BITSTRING, encapsulates\n" + dataformat_bASN1DumpOpts(value[2:], 0, opts, indent+"  ")
		}
		return indent + "BITSTRING " + trunc(value) + "\n"
	case "04":
		if dataformat_bIsASN1Hex(value) {
			return indent + "OCTETSTRING, encapsulates\n" + dataformat_bASN1DumpOpts(value, 0, opts, indent+"  ")
		}
		return indent + "OCTETSTRING " + trunc(value) + "\n"
	case "05":
		return indent + "NULL\n"
	case "06":
		oid := dataformat_bHexToOID(value)
		name := dataformat_bOIDName(oid)
		spaced := strings.ReplaceAll(oid, ".", " ")
		if name != "" {
			return indent + "ObjectIdentifier " + name + " (" + spaced + ")\n"
		}
		return indent + "ObjectIdentifier (" + spaced + ")\n"
	case "0a":
		n, _ := strconv.ParseInt(value, 16, 64)
		return indent + "ENUMERATED " + strconv.FormatInt(n, 10) + "\n"
	case "0c":
		return indent + "UTF8String '" + dataformat_bHexToUTF8(value) + "'\n"
	case "12":
		return indent + "NumericString '" + dataformat_bHexToUTF8(value) + "'\n"
	case "13":
		return indent + "PrintableString '" + dataformat_bHexToUTF8(value) + "'\n"
	case "14":
		return indent + "TeletexString '" + dataformat_bHexToUTF8(value) + "'\n"
	case "16":
		return indent + "IA5String '" + dataformat_bHexToUTF8(value) + "'\n"
	case "17":
		return indent + "UTCTime " + dataformat_bHexToUTF8(value) + "\n"
	case "18":
		return indent + "GeneralizedTime " + dataformat_bHexToUTF8(value) + "\n"
	case "1a":
		return indent + "VisualString '" + dataformat_bHexToUTF8(value) + "'\n"
	case "1e":
		return indent + "BMPString '" + dataformat_bHexToBMP(value) + "'\n"
	case "30":
		if h[index:index+4] == "3000" {
			return indent + "SEQUENCE {}\n"
		}
		out := indent + "SEQUENCE\n"
		children := dataformat_bASN1Children(h, index)
		childOpts := opts
		if len(children) == 2 || len(children) == 3 {
			if h[children[0]:children[0]+2] == "06" && h[children[len(children)-1]:children[len(children)-1]+2] == "04" {
				ov, _, _, ok := dataformat_bASN1Value(h, children[0])
				if ok {
					childOpts.extName = dataformat_bOIDName(dataformat_bHexToOID(ov))
				}
			}
		}
		for _, child := range children {
			out += dataformat_bASN1DumpOpts(h, child, childOpts, indent+"  ")
		}
		return out
	case "31":
		out := indent + "SET\n"
		for _, child := range dataformat_bASN1Children(h, index) {
			out += dataformat_bASN1DumpOpts(h, child, opts, indent+"  ")
		}
		return out
	}
	b := dataformat_bHexByte(tag)
	if b&0x80 != 0 {
		n := b & 0x1f
		if b&0x20 != 0 {
			out := indent + "[" + strconv.Itoa(n) + "]\n"
			for _, child := range dataformat_bASN1Children(h, index) {
				out += dataformat_bASN1DumpOpts(h, child, opts, indent+"  ")
			}
			return out
		}
		if dataformat_bIsASN1Hex(value) {
			return indent + "[" + strconv.Itoa(n) + "]\n" + dataformat_bASN1DumpOpts(value, 0, opts, indent+"  ")
		}
		v := value
		if strings.HasPrefix(v, "68747470") {
			v = dataformat_bHexToUTF8(v)
		} else if opts.extName == "subjectAltName" && n == 2 {
			v = dataformat_bHexToUTF8(v)
		}
		return indent + "[" + strconv.Itoa(n) + "] " + v + "\n"
	}
	return indent + "UNKNOWN(" + strconv.Itoa(b) + ") " + value + "\n"
}

func dataformat_bHexByte(s string) int {
	if len(s) < 2 {
		return 0
	}
	n, _ := strconv.ParseUint(s, 16, 8)
	return int(n)
}

func dataformat_bASN1Value(h string, index int) (string, int, int, bool) {
	if index+2 > len(h) {
		return "", 0, 0, false
	}
	j := index + 2
	if j >= len(h) {
		return "", 0, 0, false
	}
	lb := dataformat_bHexByte(h[j : j+2])
	lengthBytes := 1
	var length int
	if lb&0x80 != 0 {
		n := lb & 0x7f
		if n == 0 || n > 4 || j+2+n*2 > len(h) {
			return "", 0, 0, false
		}
		lengthBytes = 1 + n
		for i := 0; i < n; i++ {
			length = length<<8 | dataformat_bHexByte(h[j+2+i*2:j+4+i*2])
		}
	} else {
		length = lb
	}
	start := index + 2 + lengthBytes*2
	end := start + length*2
	if end > len(h) {
		return "", start, length, false
	}
	return h[start:end], start, length, true
}

func dataformat_bASN1Children(h string, index int) []int {
	vstart, vlen := 0, 0
	_, vstart, vlen, ok := dataformat_bASN1Value(h, index)
	if !ok {
		return nil
	}
	if h[index:index+2] == "03" && vlen > 0 {
		vstart += 2
		vlen--
	}
	end := vstart + vlen*2
	out := []int{}
	for pos := vstart; pos+4 <= end && pos+2 <= len(h); {
		_, _, tlen, ok := dataformat_bASN1Value(h, pos)
		if !ok || tlen < 0 {
			break
		}
		total := dataformat_bASN1TLVLength(h, pos)
		if total <= 0 {
			break
		}
		if pos+total <= end {
			out = append(out, pos)
		}
		pos += total
	}
	return out
}

func dataformat_bASN1TLVLength(h string, index int) int {
	_, start, length, ok := dataformat_bASN1Value(h, index)
	if !ok {
		return -1
	}
	return start + length*2 - index
}

func dataformat_bIsASN1Hex(s string) bool {
	if len(s)%2 != 0 || len(s) < 4 {
		return false
	}
	if _, err := hex.DecodeString(s); err != nil {
		return false
	}
	_, _, vlen, ok := dataformat_bASN1Value(s, 0)
	return ok && vlen*2+4 <= len(s)
}

func dataformat_bHexToOID(h string) string {
	if len(h) < 2 {
		return ""
	}
	first := dataformat_bHexByte(h[:2])
	parts := []string{strconv.Itoa(first / 40), strconv.Itoa(first % 40)}
	var acc uint64
	bits := 0
	for i := 2; i < len(h); i += 2 {
		b := dataformat_bHexByte(h[i : i+2])
		acc = acc<<7 | uint64(b&0x7f)
		bits += 7
		if b&0x80 == 0 {
			parts = append(parts, strconv.FormatUint(acc, 10))
			acc = 0
			bits = 0
		}
	}
	_ = bits
	return strings.Join(parts, ".")
}

func dataformat_bOIDName(oid string) string {
	names := map[string]string{
		"2.5.4.3":                "commonName",
		"2.5.4.5":                "serialNumber",
		"2.5.4.6":                "countryName",
		"2.5.4.7":                "localityName",
		"2.5.4.8":                "stateOrProvinceName",
		"2.5.4.10":               "organizationName",
		"2.5.4.11":               "organizationalUnitName",
		"1.2.840.113549.1.1.11":  "sha256WithRSAEncryption",
		"1.2.840.113549.1.1.5":   "sha1WithRSAEncryption",
		"1.2.840.113549.1.1.1":   "rsaEncryption",
		"1.2.840.10045.4.3.2":    "ecdsa-with-SHA256",
		"2.16.840.1.101.3.4.2.1": "sha256",
	}
	return names[oid]
}

func dataformat_bHexToUTF8(h string) string {
	b, err := hex.DecodeString(h)
	if err != nil {
		return ""
	}
	return string(b)
}

func dataformat_bHexToBMP(h string) string {
	b, err := hex.DecodeString(h)
	if err != nil {
		return ""
	}
	units := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		units = append(units, uint16(b[i])<<8|uint16(b[i+1]))
	}
	return string(utf16.Decode(units))
}

var dataformat_bIPFormats = []string{"Dotted Decimal", "Decimal", "Octal", "Hex"}

func dataformat_bChangeIPFormat(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	inFmt := engine.ArgString(args, 0, "Dotted Decimal")
	outFmt := engine.ArgString(args, 1, "Dotted Decimal")
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		var out []string
		for _, line := range strings.Split(string(data), "\n") {
			if line == "" {
				continue
			}
			if inFmt == outFmt {
				out = append(out, line)
				continue
			}
			var ip []byte
			switch inFmt {
			case "Dotted Decimal":
				for _, part := range strings.Split(line, ".") {
					n, _ := strconv.ParseUint(part, 10, 16)
					ip = append(ip, byte(n))
				}
			case "Decimal", "Octal":
				base := 10
				if inFmt == "Octal" {
					base = 8
				}
				n, err := strconv.ParseUint(strings.TrimPrefix(line, "0"), base, 64)
				if err != nil {
					n, _ = strconv.ParseUint(line, base, 64)
				}
				v := uint32(n)
				ip = []byte{byte(v >> 24), byte(v >> 16), byte(v >> 8), byte(v)}
			case "Hex":
				b, err := hex.DecodeString(dataformat_bStripWhitespace(line))
				if err != nil {
					return nil, err
				}
				ip = b
			default:
				return nil, fmt.Errorf("unsupported input IP format")
			}
			switch outFmt {
			case "Dotted Decimal":
				parts := make([]string, len(ip))
				for i, b := range ip {
					parts[i] = strconv.Itoa(int(b))
				}
				out = append(out, strings.Join(parts, "."))
			case "Decimal", "Octal":
				var v uint32
				if len(ip) >= 4 {
					v = uint32(ip[0])<<24 | uint32(ip[1])<<16 | uint32(ip[2])<<8 | uint32(ip[3])
				}
				if outFmt == "Decimal" {
					out = append(out, strconv.FormatUint(uint64(v), 10))
				} else {
					out = append(out, "0"+strconv.FormatUint(uint64(v), 8))
				}
			case "Hex":
				var b strings.Builder
				for _, x := range ip {
					b.WriteString(fmt.Sprintf("%02x", x))
				}
				out = append(out, b.String())
			default:
				return nil, fmt.Errorf("unsupported output IP format")
			}
		}
		return []byte(strings.Join(out, "\n")), nil
	})
}

func dataformat_bShowBase64Offsets(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	spec := engine.ArgString(args, 0, "A-Za-z0-9+/=")
	showVariable := engine.ArgBool(args, 1, true)
	format := engine.ArgString(args, 2, "Raw")
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		enc, pad, err := dataformat_bBase64Alphabet(spec)
		if err != nil {
			return nil, err
		}
		rawEnc := enc.WithPadding(base64.NoPadding)
		input := data
		if format == "Base64" {
			input, err = base64.StdEncoding.DecodeString(dataformat_bStripWhitespace(string(data)))
			if err != nil {
				return nil, err
			}
		}
		if len(input) < 1 {
			return nil, fmt.Errorf("Please enter a string.")
		}
		offsets := []string{
			dataformat_bB64Encode(enc, pad, input),
			dataformat_bB64Encode(enc, pad, append([]byte{0}, input...)),
			dataformat_bB64Encode(enc, pad, append([]byte{0, 0}, input...)),
		}
		lens := make([]int, 3)
		for i, s := range offsets {
			lens[i] = strings.IndexByte(s, pad)
			if pad == 0 {
				lens[i] = -1
			}
		}
		if !showVariable {
			out := dataformat_bB64Static(offsets[0], lens[0]) + "\n" +
				dataformat_bB64StaticWithPad(offsets[1], lens[1], 2) + "\n" +
				dataformat_bB64StaticWithPad(offsets[2], lens[2], 3)
			return []byte(out), nil
		}
		script := "<script type='application/javascript'>$('[data-toggle=\"tooltip\"]').tooltip()</script>"
		o0 := dataformat_bB64Highlight(offsets[0], lens[0], enc, rawEnc, "", 0)
		o1 := dataformat_bB64Highlight(offsets[1], lens[1], enc, rawEnc, "", 2)
		o2 := dataformat_bB64Highlight(offsets[2], lens[2], enc, rawEnc, "", 3)
		out := "Characters highlighted in <span class='hl5'>green</span> could change if the input is surrounded by more data." +
			"\nCharacters highlighted in <span class='hl3'>red</span> are for padding purposes only." +
			"\nUnhighlighted characters are <span data-toggle='tooltip' data-placement='top' title='Tooltip on left'>static</span>." +
			"\nHover over the static sections to see what they decode to on their own.\n" +
			"\nOffset 0: " + o0 +
			"\nOffset 1: " + o1 +
			"\nOffset 2: " + o2 +
			script
		return []byte(out), nil
	})
}

func dataformat_bB64Encode(enc *base64.Encoding, pad byte, data []byte) string {
	s := enc.EncodeToString(data)
	if pad != 0 {
		return s
	}
	return s
}

func dataformat_bB64DecodeString(s string, enc *base64.Encoding) string {
	s = dataformat_bStripWhitespace(s)
	for len(s)%4 != 0 {
		s += "="
	}
	b, err := enc.DecodeString(s)
	if err != nil {
		return ""
	}
	var out strings.Builder
	for _, x := range b {
		out.WriteByte(x)
	}
	return out.String()
}

func dataformat_bB64Static(s string, l int) string {
	switch ((l % 4) + 4) % 4 {
	case 2:
		return dataformat_bJSSlice(s, 0, len(s)-3)
	case 3:
		return dataformat_bJSSlice(s, 0, len(s)-2)
	default:
		return s
	}
}

func dataformat_bB64StaticWithPad(s string, l, prefix int) string {
	// The prefix (2 or 3 leading characters) is dropped before computing the
	// static section, and reintroduced by the caller's highlight renderer.
	body := dataformat_bJSSlice(s, prefix, len(s))
	switch ((l % 4) + 4) % 4 {
	case 2:
		return dataformat_bJSSlice(body, 0, len(body)-3)
	case 3:
		return dataformat_bJSSlice(body, 0, len(body)-2)
	default:
		return body
	}
}

func dataformat_bB64Highlight(s string, l int, enc, raw *base64.Encoding, prefix string, drop int) string {
	body := s
	padding := ""
	if drop > 0 {
		padding = "<span class='hl3'>" + dataformat_bJSSlice(s, 0, drop-1) + "</span>" +
			"<span class='hl5'>" + dataformat_bJSSlice(s, drop-1, drop) + "</span>"
		body = dataformat_bJSSlice(s, drop, len(s))
	}
	mod := ((l % 4) + 4) % 4
	static := body
	switch mod {
	case 2:
		static = dataformat_bJSSlice(body, 0, len(body)-3)
	case 3:
		static = dataformat_bJSSlice(body, 0, len(body)-2)
	}
	var decoded string
	switch drop {
	case 0:
		decoded = dataformat_bB64DecodeString(static, raw)
	default:
		pre := strings.Repeat("A", drop-1) + static
		d := dataformat_bB64DecodeString(pre, raw)
		if len(d) >= drop-1 {
			decoded = d[drop-1:]
		}
	}
	tooltip := "<span data-toggle='tooltip' data-placement='top' title='" + dataformat_bEscapeHTML(decoded) + "'>" + static + "</span>"
	switch mod {
	case 2:
		return padding + tooltip +
			"<span class='hl5'>" + dataformat_bJSSlice(body, len(body)-3, len(body)-2) + "</span>" +
			"<span class='hl3'>" + dataformat_bJSSlice(body, len(body)-2, len(body)) + "</span>"
	case 3:
		return padding + tooltip +
			"<span class='hl5'>" + dataformat_bJSSlice(body, len(body)-2, len(body)-1) + "</span>" +
			"<span class='hl3'>" + dataformat_bJSSlice(body, len(body)-1, len(body)) + "</span>"
	default:
		return padding + tooltip
	}
}

func dataformat_bJSSlice(s string, start, end int) string {
	if start < 0 {
		start = 0
	}
	if end < 0 {
		end = len(s) + end
	}
	if start > len(s) {
		start = len(s)
	}
	if end > len(s) {
		end = len(s)
	}
	if end < start {
		end = start
	}
	return s[start:end]
}

func dataformat_bEscapeHTML(s string) string {
	r := strings.NewReplacer(
		"&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;", "`", "&#x60;", "\x00", "\ue000",
	)
	return r.Replace(s)
}

func dataformat_bSwapEndianness(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
	format := engine.ArgString(args, 0, "Hex")
	wordLen := engine.ArgInt(args, 1, 4)
	pad := engine.ArgBool(args, 2, true)
	return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
		if wordLen <= 0 {
			return nil, fmt.Errorf("Word length must be greater than 0")
		}
		if wordLen > maxWordLength {
			return nil, fmt.Errorf("Word length must be at most %d", maxWordLength)
		}
		var input []byte
		if format == "Hex" {
			b, err := hex.DecodeString(dataformat_bStripWhitespace(string(data)))
			if err != nil {
				return nil, err
			}
			input = b
		} else {
			for _, r := range string(data) {
				input = append(input, byte(r))
			}
		}
		var out []byte
		for i := 0; i < len(input); i += wordLen {
			word := append([]byte(nil), input[i:min(i+wordLen, len(input))]...)
			if pad {
				for len(word) < wordLen {
					word = append(word, 0)
				}
			}
			for j := len(word) - 1; j >= 0; j-- {
				out = append(out, word[j])
			}
		}
		if format == "Hex" {
			h := hex.EncodeToString(out)
			parts := make([]string, 0, len(out))
			for i := 0; i < len(h); i += 2 {
				parts = append(parts, h[i:i+2])
			}
			return []byte(strings.Join(parts, " ")), nil
		}
		var b bytes.Buffer
		for _, x := range out {
			b.WriteRune(rune(x))
		}
		return b.Bytes(), nil
	})
}
