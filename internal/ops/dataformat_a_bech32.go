package ops

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"cyberchefgo/internal/engine"
)

const dataformatABech32Charset = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"

var dataformatABech32Generators = [5]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}

func dataformatABech32Polymod(values []byte) uint32 {
	chk := uint32(1)
	for _, v := range values {
		top := chk >> 25
		chk = ((chk & 0x1ffffff) << 5) ^ uint32(v)
		for i := 0; i < 5; i++ {
			if (top>>uint(i))&1 == 1 {
				chk ^= dataformatABech32Generators[i]
			}
		}
	}
	return chk
}

func dataformatABech32HRPExpand(hrp string) []byte {
	out := make([]byte, 0, len(hrp)*2+1)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]>>5)
	}
	out = append(out, 0)
	for i := 0; i < len(hrp); i++ {
		out = append(out, hrp[i]&31)
	}
	return out
}

func dataformatABech32Checksum(hrp string, data []byte, bech32m bool) []byte {
	values := append(dataformatABech32HRPExpand(hrp), data...)
	values = append(values, 0, 0, 0, 0, 0, 0)
	constant := uint32(1)
	if bech32m {
		constant = 0x2bc830a3
	}
	mod := dataformatABech32Polymod(values) ^ constant
	out := make([]byte, 6)
	for i := 0; i < 6; i++ {
		out[i] = byte(mod >> uint(5*(5-i)) & 31)
	}
	return out
}

func dataformatABech32Verify(hrp string, data []byte, bech32m bool) bool {
	values := append(dataformatABech32HRPExpand(hrp), data...)
	constant := uint32(1)
	if bech32m {
		constant = 0x2bc830a3
	}
	return dataformatABech32Polymod(values) == constant
}

func dataformatABech32ToWords(data []byte) []byte {
	var acc uint32
	var bits uint
	out := make([]byte, 0, len(data)*8/5+1)
	for _, b := range data {
		acc = acc<<8 | uint32(b)
		bits += 8
		for bits >= 5 {
			bits -= 5
			out = append(out, byte(acc>>bits&31))
		}
	}
	if bits > 0 {
		out = append(out, byte(acc<<(5-bits)&31))
	}
	return out
}

func dataformatABech32FromWords(words []byte) ([]byte, error) {
	var acc uint32
	var bits uint
	out := make([]byte, 0, len(words)*5/8)
	for _, w := range words {
		if w > 31 {
			return nil, fmt.Errorf("invalid 5-bit value in Bech32 data")
		}
		acc = acc<<5 | uint32(w)
		bits += 5
		for bits >= 8 {
			bits -= 8
			out = append(out, byte(acc>>bits&0xff))
		}
	}
	if bits >= 5 {
		return nil, fmt.Errorf("Invalid padding: too many bits remaining")
	}
	if bits > 0 {
		if byte(acc<<(8-bits)&0xff) != 0 {
			return nil, fmt.Errorf("Invalid padding: non-zero bits in padding")
		}
	}
	return out, nil
}

func dataformatABech32Encode(hrp string, data []byte, bech32m, segwit bool) (string, error) {
	if hrp == "" {
		return "", fmt.Errorf("Human-Readable Part (HRP) cannot be empty")
	}
	for i := 0; i < len(hrp); i++ {
		if hrp[i] < 33 || hrp[i] > 126 {
			return "", fmt.Errorf("HRP contains invalid character at position %d", i)
		}
	}
	hrp = strings.ToLower(hrp)
	var words []byte
	if segwit && len(data) >= 2 {
		version := data[0]
		if version > 16 {
			return "", fmt.Errorf("Invalid witness version: %d. Must be 0-16", version)
		}
		program := data[1:]
		if len(program) < 2 || len(program) > 40 {
			return "", fmt.Errorf("Invalid witness program length: %d. Must be 2-40 bytes", len(program))
		}
		if version == 0 && len(program) != 20 && len(program) != 32 {
			return "", fmt.Errorf("Invalid witness program length for v0: %d. Must be 20 or 32 bytes", len(program))
		}
		words = append([]byte{version}, dataformatABech32ToWords(program)...)
	} else {
		words = dataformatABech32ToWords(data)
	}
	checksum := dataformatABech32Checksum(hrp, words, bech32m)
	all := append(append([]byte(nil), words...), checksum...)
	var sb strings.Builder
	sb.WriteString(hrp)
	sb.WriteByte('1')
	for _, v := range all {
		sb.WriteByte(dataformatABech32Charset[v])
	}
	result := sb.String()
	if len(result) > 90 {
		return "", fmt.Errorf("Encoded string exceeds maximum length of 90 characters (got %d)", len(result))
	}
	return result, nil
}

type dataformatABech32Decoded struct {
	HRP        string
	Data       []byte
	Encoding   string
	Witness    int
	HasWitness bool
}

func dataformatABech32Decode(str, mode string) (dataformatABech32Decoded, error) {
	var out dataformatABech32Decoded
	if str == "" {
		return out, fmt.Errorf("Input cannot be empty")
	}
	if len(str) > 90 {
		return out, fmt.Errorf("Invalid Bech32 string: exceeds maximum length of 90 characters")
	}
	hasUpper, hasLower := false, false
	for i := 0; i < len(str); i++ {
		if str[i] >= 'A' && str[i] <= 'Z' {
			hasUpper = true
		}
		if str[i] >= 'a' && str[i] <= 'z' {
			hasLower = true
		}
	}
	if hasUpper && hasLower {
		return out, fmt.Errorf("Invalid Bech32 string: mixed case is not allowed")
	}
	str = strings.ToLower(str)
	sep := strings.LastIndexByte(str, '1')
	if sep < 0 {
		return out, fmt.Errorf("Invalid Bech32 string: no separator '1' found")
	}
	if sep == 0 {
		return out, fmt.Errorf("Invalid Bech32 string: Human-Readable Part (HRP) cannot be empty")
	}
	if sep+7 > len(str) {
		return out, fmt.Errorf("Invalid Bech32 string: data part is too short")
	}
	hrp := str[:sep]
	dataPart := str[sep+1:]
	for i := 0; i < len(hrp); i++ {
		if hrp[i] < 33 || hrp[i] > 126 {
			return out, fmt.Errorf("HRP contains invalid character at position %d", i)
		}
	}
	data := make([]byte, 0, len(dataPart))
	for i := 0; i < len(dataPart); i++ {
		idx := strings.IndexByte(dataformatABech32Charset, dataPart[i])
		if idx < 0 {
			return out, fmt.Errorf("Invalid character %q at position %d", string(dataPart[i]), sep+1+i)
		}
		data = append(data, byte(idx))
	}
	bech32OK := dataformatABech32Verify(hrp, data, false)
	bech32mOK := dataformatABech32Verify(hrp, data, true)
	switch mode {
	case "Bech32":
		if !bech32OK {
			return out, fmt.Errorf("Invalid Bech32 checksum")
		}
		out.Encoding = "Bech32"
	case "Bech32m":
		if !bech32mOK {
			return out, fmt.Errorf("Invalid Bech32m checksum")
		}
		out.Encoding = "Bech32m"
	default:
		if bech32OK {
			out.Encoding = "Bech32"
		} else if bech32mOK {
			out.Encoding = "Bech32m"
		} else {
			return out, fmt.Errorf("Invalid Bech32/Bech32m string: checksum verification failed")
		}
	}
	out.HRP = hrp
	words := data[:len(data)-6]
	segwitHrps := map[string]bool{"bc": true, "tb": true, "ltc": true, "tltc": true, "bcrt": true}
	if segwitHrps[hrp] && len(words) > 0 && words[0] <= 16 {
		version := int(words[0])
		program, err := dataformatABech32FromWords(words[1:])
		if err == nil {
			validV0 := version == 0 && (len(program) == 20 || len(program) == 32)
			validOther := version != 0 && len(program) >= 2 && len(program) <= 40
			if validV0 || validOther {
				out.Data = append([]byte{byte(version)}, program...)
				out.Witness = version
				out.HasWitness = true
				return out, nil
			}
		}
	}
	bytesOut, err := dataformatABech32FromWords(words)
	if err != nil {
		return out, fmt.Errorf("Failed to decode data: %v", err)
	}
	out.Data = bytesOut
	return out, nil
}

func registerDataFormatABech32(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Bech32", Name: "To Bech32", Category: "Data format",
		Description: "Encodes data as a Bech32 or Bech32m string.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Human-Readable Part (HRP)", Type: "string", Value: "bc"},
			{Name: "Encoding", Type: "option", Value: "Bech32", Options: []string{"Bech32", "Bech32m"}},
			{Name: "Input Format", Type: "option", Value: "Raw bytes", Options: []string{"Raw bytes", "Hex"}},
			{Name: "Mode", Type: "option", Value: "Generic", Options: []string{"Generic", "Bitcoin SegWit"}},
			{Name: "Witness Version", Type: "number", Value: float64(0), Min: floatPtr(0), Max: floatPtr(16)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			hrp := engine.ArgString(args, 0, "bc")
			enc := engine.ArgString(args, 1, "Bech32")
			format := engine.ArgString(args, 2, "Raw bytes")
			mode := engine.ArgString(args, 3, "Generic")
			witness := engine.ArgInt(args, 4, 0)
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				payload := data
				if format == "Hex" {
					s := strings.Join(strings.Fields(string(data)), "")
					decoded, err := hex.DecodeString(s)
					if err != nil {
						return nil, fmt.Errorf("invalid hex input: %v", err)
					}
					payload = decoded
				}
				if mode == "Bitcoin SegWit" {
					payload = append([]byte{byte(witness)}, payload...)
				}
				result, err := dataformatABech32Encode(hrp, payload, enc == "Bech32m", mode == "Bitcoin SegWit")
				if err != nil {
					return nil, err
				}
				return []byte(result), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "From_Bech32", Name: "From Bech32", Category: "Data format",
		Description: "Decodes a Bech32 or Bech32m string.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Encoding", Type: "option", Value: "Auto-detect", Options: []string{"Auto-detect", "Bech32", "Bech32m"}},
			{Name: "Output Format", Type: "option", Value: "Raw", Options: []string{"Raw", "Hex", "Bitcoin scriptPubKey", "HRP: Hex", "JSON"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			mode := engine.ArgString(args, 0, "Auto-detect")
			format := engine.ArgString(args, 1, "Raw")
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := strings.TrimSpace(string(data))
				if s == "" {
					return []byte{}, nil
				}
				decoded, err := dataformatABech32Decode(s, mode)
				if err != nil {
					return nil, err
				}
				switch format {
				case "Raw":
					runes := make([]rune, len(decoded.Data))
					for i, b := range decoded.Data {
						runes[i] = rune(b)
					}
					return []byte(string(runes)), nil
				case "HRP: Hex":
					return []byte(decoded.HRP + ": " + hex.EncodeToString(decoded.Data)), nil
				case "JSON":
					type jsonOut struct {
						HRP      string `json:"hrp"`
						Encoding string `json:"encoding"`
						Data     string `json:"data"`
					}
					var buf bytes.Buffer
					enc := json.NewEncoder(&buf)
					enc.SetEscapeHTML(false) // JSON.stringify does not escape <, > or &
					enc.SetIndent("", "  ")
					if err := enc.Encode(jsonOut{decoded.HRP, decoded.Encoding, hex.EncodeToString(decoded.Data)}); err != nil {
						return nil, err
					}
					return bytes.TrimRight(buf.Bytes(), "\n"), nil
				case "Bitcoin scriptPubKey":
					if !decoded.HasWitness || len(decoded.Data) < 2 {
						return []byte(hex.EncodeToString(decoded.Data)), nil
					}
					version := int(decoded.Data[0])
					program := decoded.Data[1:]
					var op byte
					switch {
					case version == 0:
						op = 0x00
					case version >= 1 && version <= 16:
						op = byte(0x50 + version)
					default:
						return []byte(hex.EncodeToString(decoded.Data)), nil
					}
					script := append([]byte{op, byte(len(program))}, program...)
					return []byte(hex.EncodeToString(script)), nil
				default:
					return []byte(hex.EncodeToString(decoded.Data)), nil
				}
			})
		},
	})
}
