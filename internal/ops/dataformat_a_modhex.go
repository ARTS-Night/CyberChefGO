package ops

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"

	"cyberchefgo/internal/engine"
)

const (
	dataformatAModhexAlphabet = "cbdefghijklnrtuv"
	dataformatAHexAlphabet    = "0123456789abcdef"
)

var dataformatAToModhexDelims = []string{"Space", "Percent", "Comma", "Semi-colon", "Colon", "Line feed", "CRLF", "None"}
var dataformatAFromModhexDelims = append([]string{"Auto"}, dataformatAToModhexDelims...)

func registerDataFormatAModhex(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "To_Modhex", Name: "To Modhex", Category: "Data format",
		Description: "Converts bytes to the YubiKey modhex representation.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Delimiter", Type: "option", Value: "Space", Options: dataformatAToModhexDelims},
			{Name: "Bytes per line", Type: "number", Value: float64(0)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delimName := engine.ArgString(args, 0, "Space")
			delim, err := dataformatADelim(delimName)
			if err != nil {
				return nil, err
			}
			lineSize := engine.ArgInt(args, 1, 0)
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				if len(data) == 0 {
					return []byte{}, nil
				}
				var sb strings.Builder
				for i, b := range data {
					if i > 0 {
						sb.WriteString(delim)
					}
					sb.WriteByte(dataformatAModhexAlphabet[b>>4])
					sb.WriteByte(dataformatAModhexAlphabet[b&0x0f])
					if lineSize > 0 && (i+1)%lineSize == 0 && i != len(data)-1 {
						sb.WriteByte('\n')
					}
				}
				return []byte(sb.String()), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "From_Modhex", Name: "From Modhex", Category: "Data format",
		Description: "Converts a modhex string back into raw bytes.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Delimiter", Type: "option", Value: "Auto", Options: dataformatAFromModhexDelims},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			delim := engine.ArgString(args, 0, "Auto")
			return dataformatAWhole(ctx, in, func(data []byte) ([]byte, error) {
				s := strings.ToLower(string(data))
				s = strings.Map(func(r rune) rune {
					switch r {
					case ' ', '\t', '\n', '\r':
						return -1
					default:
						return r
					}
				}, s)
				var tokens []string
				if delim == "None" {
					tokens = []string{s}
				} else {
					sep := func(r rune) bool {
						if delim == "Auto" {
							return !strings.ContainsRune(dataformatAModhexAlphabet, r)
						}
						d, err := dataformatADelim(delim)
						if err != nil || d == "" {
							return false
						}
						return strings.ContainsRune(d, r)
					}
					tokens = strings.FieldsFunc(s, sep)
				}
				var hexStr strings.Builder
				for _, token := range tokens {
					for i := 0; i < len(token); i++ {
						idx := strings.IndexByte(dataformatAModhexAlphabet, token[i])
						if idx < 0 {
							return nil, fmt.Errorf("invalid modhex character %q", token[i])
						}
						hexStr.WriteByte(dataformatAHexAlphabet[idx])
					}
				}
				h := hexStr.String()
				if len(h)%2 != 0 {
					return nil, fmt.Errorf("modhex input has an odd number of digits")
				}
				out, err := hex.DecodeString(h)
				if err != nil {
					return nil, err
				}
				return out, nil
			})
		},
	})
}
