package ops

import (
	"context"
	"fmt"
	"math/big"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

// registerExtractorsExtra installs additional extractor and networking operations.
func registerExtractorsExtra(reg *engine.Registry) {
	type operation struct {
		name        string
		ingredients []engine.Ingredient
		run         func([]byte, []any) ([]byte, error)
	}
	offset := []engine.Ingredient{{Name: "Offset", Type: "number", Value: float64(65)}}
	fangArgs := []engine.Ingredient{{Name: "Restore [.]", Type: "boolean", Value: true}, {Name: "Restore hxxp", Type: "boolean", Value: true}, {Name: "Restore ://", Type: "boolean", Value: true}}
	entries := []operation{
		{"Strip IPv4 header", nil, func(b []byte, _ []any) ([]byte, error) {
			if len(b) < 20 {
				return nil, fmt.Errorf("IPv4 header requires at least 20 bytes")
			}
			n := int(b[0]&15) * 4
			if n < 20 || n > len(b) {
				return nil, fmt.Errorf("invalid IPv4 header length")
			}
			return b[n:], nil
		}},
		{"Strip TCP header", nil, func(b []byte, _ []any) ([]byte, error) {
			if len(b) < 20 {
				return nil, fmt.Errorf("TCP header requires at least 20 bytes")
			}
			n := int(b[12]>>4) * 4
			if n < 20 || n > len(b) {
				return nil, fmt.Errorf("invalid TCP header length")
			}
			return b[n:], nil
		}},
		{"Strip UDP header", nil, func(b []byte, _ []any) ([]byte, error) {
			if len(b) < 8 {
				return nil, fmt.Errorf("UDP header requires at least 8 bytes")
			}
			return b[8:], nil
		}},
		{"Strip HTTP headers", nil, func(b []byte, _ []any) ([]byte, error) {
			s := string(b)
			i := strings.Index(s, "\r\n\r\n")
			if i >= 0 {
				return b[i+4:], nil
			}
			i = strings.Index(s, "\n\n")
			if i >= 0 {
				return b[i+2:], nil
			}
			return b, nil
		}},
		{"Dechunk HTTP response", nil, dechunkExtra},
		{"Encode NetBIOS Name", offset, func(b []byte, a []any) ([]byte, error) {
			if len(b) > 16 {
				return []byte{}, nil
			}
			v := engine.ArgInt(a, 0, 65)
			out := make([]byte, 32)
			for i := 0; i < 16; i++ {
				c := byte(' ')
				if i < len(b) {
					c = b[i]
				}
				out[2*i] = byte(int(c>>4) + v)
				out[2*i+1] = byte(int(c&15) + v)
			}
			return out, nil
		}},
		{"Decode NetBIOS Name", offset, func(b []byte, a []any) ([]byte, error) {
			if len(b) > 32 || len(b)%2 != 0 {
				return []byte{}, nil
			}
			v := engine.ArgInt(a, 0, 65)
			out := make([]byte, len(b)/2)
			for i := range out {
				out[i] = byte((int(b[2*i])-v)<<4 | (int(b[2*i+1])-v)&15)
			}
			for len(out) > 1 && out[len(out)-1] == ' ' {
				out = out[:len(out)-1]
			}
			return out, nil
		}},
		{"VarInt Encode", nil, func(b []byte, _ []any) ([]byte, error) {
			n, ok := new(big.Int).SetString(strings.TrimSpace(string(b)), 0)
			if !ok || n.Sign() < 0 {
				return nil, fmt.Errorf("invalid non-negative integer")
			}
			var out []byte
			mask := big.NewInt(127)
			for n.BitLen() > 7 {
				x := new(big.Int).And(n, mask)
				out = append(out, byte(x.Uint64())|128)
				n.Rsh(n, 7)
			}
			return append(out, byte(n.Uint64())), nil
		}},
		{"VarInt Decode", nil, func(b []byte, _ []any) ([]byte, error) {
			n := new(big.Int)
			for i, c := range b {
				x := new(big.Int).SetUint64(uint64(c & 127))
				x.Lsh(x, uint(i)*7)
				n.Or(n, x)
				if c&128 == 0 {
					break
				}
			}
			return []byte(n.String()), nil
		}},
		{"Fang URL", fangArgs, func(b []byte, a []any) ([]byte, error) {
			s := string(b)
			if engine.ArgBool(a, 0, true) {
				s = strings.ReplaceAll(s, "[.]", ".")
			}
			if engine.ArgBool(a, 1, true) {
				s = strings.ReplaceAll(s, "hxxp", "http")
			}
			if engine.ArgBool(a, 2, true) {
				s = strings.ReplaceAll(s, "[://]", "://")
			}
			return []byte(s), nil
		}},
	}
	for _, entry := range entries {
		e := entry
		id := strings.ReplaceAll(e.name, " ", "_")
		if _, exists := reg.Get(id); exists {
			continue
		}
		register(reg, engine.Operation{ID: id, Name: e.name, Category: "Networking", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: e.ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			b, err := materialize(ctx, in, env, materializeLimit)
			if err != nil {
				return nil, err
			}
			out, err := e.run(b, args)
			if err != nil {
				return nil, err
			}
			return engine.FromBytes(out), nil
		}})
	}
}

func dechunkExtra(b []byte, _ []any) ([]byte, error) {
	var out []byte
	for len(b) > 0 {
		i := strings.IndexByte(string(b), '\n')
		if i < 0 {
			return nil, fmt.Errorf("missing chunk size line")
		}
		line := strings.TrimSpace(string(b[:i]))
		if p := strings.IndexByte(line, ';'); p >= 0 {
			line = line[:p]
		}
		n, err := strconv.ParseUint(strings.TrimSpace(line), 16, 63)
		if err != nil {
			return nil, fmt.Errorf("invalid chunk size: %w", err)
		}
		b = b[i+1:]
		if n == 0 {
			return out, nil
		}
		if n > uint64(len(b)) {
			return nil, fmt.Errorf("truncated chunk")
		}
		out = append(out, b[:int(n)]...)
		b = b[int(n):]
		if len(b) >= 2 && b[0] == '\r' && b[1] == '\n' {
			b = b[2:]
		} else if len(b) > 0 && b[0] == '\n' {
			b = b[1:]
		} else {
			return nil, fmt.Errorf("missing chunk terminator")
		}
	}
	return nil, fmt.Errorf("missing final chunk")
}
