package ops

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

func registerDataFormatBStructured(reg *engine.Registry) {
	registerDataFormatBCSV(reg)
	registerDataFormatBYAML(reg)
	registerDataFormatBCBOR(reg)
	registerDataFormatBMessagePack(reg)
	registerDataFormatBAvro(reg)
	registerDataFormatBRison(reg)
}

// dataformat_bParseCSV implements the delimiter-driven CSV reader used by
// CyberChef: quoted cells, doubled quotes and multi-character row delimiters.
func dataformat_bParseCSV(data string, cellDelims, rowDelims string) [][]string {
	data = strings.TrimPrefix(data, "\ufeff")
	var lines [][]string
	var line []string
	var cell strings.Builder
	inString := false
	renderNext := false
	runes := []rune(data)
	cells := map[rune]bool{}
	rows := map[rune]bool{}
	for _, r := range cellDelims {
		cells[r] = true
	}
	for _, r := range rowDelims {
		rows[r] = true
	}
	for i := 0; i < len(runes); i++ {
		b := runes[i]
		var next rune
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		switch {
		case renderNext:
			cell.WriteRune(b)
			renderNext = false
		case b == '"' && !inString:
			inString = true
		case b == '"' && inString:
			if next == '"' {
				renderNext = true
			} else {
				inString = false
			}
		case !inString && cells[b]:
			line = append(line, cell.String())
			cell.Reset()
		case !inString && rows[b]:
			line = append(line, cell.String())
			cell.Reset()
			lines = append(lines, line)
			line = nil
			if next != 0 && rows[next] && next != b {
				i++
			}
		default:
			cell.WriteRune(b)
		}
	}
	if len(line) > 0 {
		line = append(line, cell.String())
		lines = append(lines, line)
	}
	return lines
}

func registerDataFormatBCSV(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: catalog.ID("CSV to JSON"), Name: "CSV to JSON", Category: "Data format",
		Description: "Converts a CSV file to JSON format, as an array of dictionaries or an array of arrays.",
		Supported:   true, InputType: "string", OutputType: "JSON", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Cell delimiters", Type: "binaryShortString", Value: `,`},
			{Name: "Row delimiters", Type: "binaryShortString", Value: `\r\n`},
			{Name: "Format", Type: "option", Value: "Array of dictionaries", Options: []string{"Array of dictionaries", "Array of arrays"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			cellDelims, err := parseEscapedChars(engine.ArgString(args, 0, ","))
			if err != nil {
				return nil, err
			}
			rowDelims, err := parseEscapedChars(engine.ArgString(args, 1, `\r\n`))
			if err != nil {
				return nil, err
			}
			format := engine.ArgString(args, 2, "Array of dictionaries")
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				rows := dataformat_bParseCSV(string(data), cellDelims, rowDelims)
				var value any
				if format == "Array of dictionaries" && len(rows) > 0 {
					header := rows[0]
					out := make([]any, 0, len(rows)-1)
					for _, row := range rows[1:] {
						obj := map[string]any{}
						for i, h := range header {
							if i < len(row) {
								obj[h] = row[i]
							} else {
								obj[h] = ""
							}
						}
						out = append(out, obj)
					}
					if out == nil {
						out = []any{}
					}
					value = out
				} else {
					out := make([]any, 0, len(rows))
					for _, row := range rows {
						cells := make([]any, 0, len(row))
						for _, c := range row {
							cells = append(cells, c)
						}
						out = append(out, cells)
					}
					value = out
				}
				return dataformat_bJSONOutput(value)
			})
		},
	})

	register(reg, engine.Operation{
		ID: catalog.ID("JSON to CSV"), Name: "JSON to CSV", Category: "Data format",
		Description: "Converts JSON data to CSV following RFC 4180.",
		Supported:   true, InputType: "JSON", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Cell delimiter", Type: "binaryShortString", Value: `,`},
			{Name: "Row delimiter", Type: "binaryShortString", Value: `\r\n`},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			cellDelim, err := parseEscapedChars(engine.ArgString(args, 0, ","))
			if err != nil {
				return nil, err
			}
			rowDelim, err := parseEscapedChars(engine.ArgString(args, 1, `\r\n`))
			if err != nil {
				return nil, err
			}
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bParseJSON(data)
				if err != nil {
					return nil, err
				}
				rows, ok := v.([]any)
				if !ok || len(rows) == 0 {
					v = dataformat_bFlattenJSON(v)
					rows = []any{v}
				}
				return []byte(dataformat_bToCSV(rows, cellDelim, rowDelim)), nil
			})
		},
	})
}

func dataformat_bFlattenJSON(v any) any {
	switch x := v.(type) {
	case map[string]any:
		out := map[string]any{}
		var walk func(string, any)
		walk = func(prefix string, val any) {
			switch y := val.(type) {
			case map[string]any:
				for k, child := range y {
					key := k
					if prefix != "" {
						key = prefix + "." + k
					}
					walk(key, child)
				}
			default:
				out[prefix] = val
			}
		}
		walk("", x)
		return out
	default:
		return v
	}
}

func dataformat_bCSVValue(v any, force bool) string {
	switch x := v.(type) {
	case nil:
		return "null"
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case []any, map[string]any:
		if !force {
			return ""
		}
		b, _ := json.Marshal(x)
		return string(b)
	default:
		return fmt.Sprint(x)
	}
}

func dataformat_bCSVCell(v any, cellDelim, rowDelim string) string {
	s := dataformat_bCSVValue(v, true)
	s = strings.ReplaceAll(s, `"`, `""`)
	if strings.Contains(s, cellDelim) || strings.Contains(s, rowDelim) ||
		strings.Contains(s, "\n") || strings.Contains(s, "\r") || strings.Contains(s, `"`) {
		s = `"` + s + `"`
	}
	return s
}

func dataformat_bToCSV(rows []any, cellDelim, rowDelim string) string {
	var b strings.Builder
	if len(rows) > 0 {
		if _, ok := rows[0].([]any); ok {
			for _, row := range rows {
				cells, _ := row.([]any)
				parts := make([]string, 0, len(cells))
				for _, c := range cells {
					parts = append(parts, dataformat_bCSVCell(c, cellDelim, rowDelim))
				}
				b.WriteString(strings.Join(parts, cellDelim))
				b.WriteString(rowDelim)
			}
			return b.String()
		}
		first, ok := rows[0].(map[string]any)
		if ok {
			keys := make([]string, 0, len(first))
			for k := range first {
				keys = append(keys, k)
			}
			sortStringsAsc(keys)
			parts := make([]string, 0, len(keys))
			for _, k := range keys {
				parts = append(parts, dataformat_bCSVCell(k, cellDelim, rowDelim))
			}
			b.WriteString(strings.Join(parts, cellDelim))
			b.WriteString(rowDelim)
			for _, row := range rows {
				obj, _ := row.(map[string]any)
				parts = parts[:0]
				for _, k := range keys {
					parts = append(parts, dataformat_bCSVCell(obj[k], cellDelim, rowDelim))
				}
				b.WriteString(strings.Join(parts, cellDelim))
				b.WriteString(rowDelim)
			}
			return b.String()
		}
	}
	return dataformat_bCSVCell(rows[0], cellDelim, rowDelim) + rowDelim
}

func sortStringsAsc(s []string) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && s[j] < s[j-1]; j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}

func registerDataFormatBYAML(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: catalog.ID("YAML to JSON"), Name: "YAML to JSON", Category: "Data format",
		Description: "Converts YAML to JSON.",
		Supported:   true, InputType: "string", OutputType: "JSON", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bYAMLParse(string(data))
				if err != nil {
					return nil, fmt.Errorf("unable to parse YAML: %w", err)
				}
				return dataformat_bJSONOutput(dataformat_bYAMLNormalize(v))
			})
		},
	})
	register(reg, engine.Operation{
		ID: catalog.ID("JSON to YAML"), Name: "JSON to YAML", Category: "Data format",
		Description: "Formats a JSON object as YAML.",
		Supported:   true, InputType: "JSON", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bParseJSON(data)
				if err != nil {
					return nil, err
				}
				return []byte(dataformat_bYAMLStringify(v)), nil
			})
		},
	})
}

func dataformat_bYAMLNormalize(v any) any {
	switch x := v.(type) {
	case map[any]any:
		out := map[string]any{}
		for k, val := range x {
			out[fmt.Sprint(k)] = dataformat_bYAMLNormalize(val)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			out[k] = dataformat_bYAMLNormalize(val)
		}
		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, val := range x {
			out = append(out, dataformat_bYAMLNormalize(val))
		}
		return out
	default:
		return v
	}
}

func registerDataFormatBCBOR(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: catalog.ID("CBOR Encode"), Name: "CBOR Encode", Category: "Data format",
		Description: "Encodes JSON as canonical CBOR (RFC 8949).",
		Supported:   true, InputType: "JSON", OutputType: "ArrayBuffer", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bParseJSON(data)
				if err != nil {
					return nil, err
				}
				return dataformat_bCBOREncode(v)
			})
		},
	})
	register(reg, engine.Operation{
		ID: catalog.ID("CBOR Decode"), Name: "CBOR Decode", Category: "Data format",
		Description: "Decodes the first CBOR data item in the input and renders it as JSON.",
		Supported:   true, InputType: "ArrayBuffer", OutputType: "JSON", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bCBORDecode(data)
				if err != nil {
					return nil, fmt.Errorf("unable to decode CBOR: %w", err)
				}
				return dataformat_bJSONOutput(dataformat_bBinaryNormalize(v))
			})
		},
	})
}

func registerDataFormatBMessagePack(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: catalog.ID("To MessagePack"), Name: "To MessagePack", Category: "Data format",
		Description: "Converts JSON to MessagePack encoded bytes.",
		Supported:   true, InputType: "JSON", OutputType: "ArrayBuffer", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bParseJSON(data)
				if err != nil {
					return nil, err
				}
				return dataformat_bMsgpackEncode(v)
			})
		},
	})
	register(reg, engine.Operation{
		ID: catalog.ID("From MessagePack"), Name: "From MessagePack", Category: "Data format",
		Description: "Converts MessagePack encoded bytes to JSON.",
		Supported:   true, InputType: "ArrayBuffer", OutputType: "JSON", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bMsgpackDecode(data)
				if err != nil {
					return nil, fmt.Errorf("unable to decode MessagePack: %w", err)
				}
				return dataformat_bJSONOutput(dataformat_bBinaryNormalize(v))
			})
		},
	})
}

// dataformat_bBinaryNormalize converts byte strings to the Buffer-shaped
// objects produced by JavaScript JSON.stringify, and stringifies map keys.
func dataformat_bBinaryNormalize(v any) any {
	switch x := v.(type) {
	case []byte:
		items := make([]any, 0, len(x))
		for _, b := range x {
			items = append(items, int(b))
		}
		return map[string]any{"type": "Buffer", "data": items}
	case map[any]any:
		out := map[string]any{}
		for k, val := range x {
			out[fmt.Sprint(k)] = dataformat_bBinaryNormalize(val)
		}
		return out
	case map[string]any:
		out := map[string]any{}
		for k, val := range x {
			out[k] = dataformat_bBinaryNormalize(val)
		}
		return out
	case []any:
		out := make([]any, 0, len(x))
		for _, val := range x {
			out = append(out, dataformat_bBinaryNormalize(val))
		}
		return out
	default:
		return v
	}
}

func registerDataFormatBAvro(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: catalog.ID("Avro to JSON"), Name: "Avro to JSON", Category: "Data format",
		Description: "Converts Avro Object Container File data into JSON.",
		Supported:   true, InputType: "ArrayBuffer", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Force Valid JSON", Type: "boolean", Value: true},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			force := engine.ArgBool(args, 0, true)
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				if len(data) == 0 {
					return nil, fmt.Errorf("please provide an input")
				}
				if err := ctx.Err(); err != nil {
					return nil, err
				}
				records, err := dataformat_bAvroDecode(data)
				if err != nil {
					return nil, err
				}
				for i, record := range records {
					records[i] = dataformat_bBinaryNormalize(record)
				}
				if force {
					if len(records) == 1 {
						return dataformat_bJSONOutput(records[0])
					}
					return dataformat_bJSONOutput(records)
				}
				var b strings.Builder
				for _, r := range records {
					encoded, err := json.Marshal(r)
					if err != nil {
						return nil, err
					}
					b.Write(encoded)
					b.WriteByte('\n')
				}
				return []byte(b.String()), nil
			})
		},
	})
}

func registerDataFormatBRison(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: catalog.ID("Rison Encode"), Name: "Rison Encode", Category: "Data format",
		Description: "Encodes JSON as Rison, a data serialization format optimized for compactness in URIs.",
		Supported:   true, InputType: "Object", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Encode Option", Type: "option", Value: "Encode", Options: []string{"Encode", "Encode Object", "Encode Array", "Encode URI"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			option := engine.ArgString(args, 0, "Encode")
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				v, err := dataformat_bParseJSON(data)
				if err != nil {
					return nil, err
				}
				switch option {
				case "Encode Object":
					if _, ok := v.(map[string]any); !ok {
						return nil, fmt.Errorf("Rison Encode Object expects a JSON object")
					}
					s := dataformat_bRisonEncode(v)
					return []byte(strings.TrimSuffix(strings.TrimPrefix(s, "("), ")")), nil
				case "Encode Array":
					if _, ok := v.([]any); !ok {
						return nil, fmt.Errorf("Rison Encode Array expects a JSON array")
					}
					s := dataformat_bRisonEncode(v)
					s = strings.TrimSuffix(strings.TrimPrefix(s, "!("), ")")
					return []byte(s), nil
				case "Encode URI":
					return []byte(dataformat_bRisonEncodeURI(dataformat_bRisonEncode(v))), nil
				default:
					return []byte(dataformat_bRisonEncode(v)), nil
				}
			})
		},
	})
	register(reg, engine.Operation{
		ID: catalog.ID("Rison Decode"), Name: "Rison Decode", Category: "Data format",
		Description: "Decodes Rison encoded data into JSON.",
		Supported:   true, InputType: "string", OutputType: "Object", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Decode Option", Type: "editableOption", Value: "Decode", Options: []string{"Decode", "Decode Object", "Decode Array"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			option := engine.ArgString(args, 0, "Decode")
			return materializeOut(ctx, in, env, materializeLimit, func(data []byte) ([]byte, error) {
				s := strings.TrimSpace(string(data))
				switch option {
				case "Decode Object":
					s = "(" + s + ")"
				case "Decode Array":
					s = "!(" + s + ")"
				}
				v, _, err := dataformat_bRisonDecode(s, 0)
				if err != nil {
					return nil, err
				}
				return dataformat_bJSONOutput(v)
			})
		},
	})
}
