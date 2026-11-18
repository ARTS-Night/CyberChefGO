package ops

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"cyberchefgo/internal/engine"
)

// registerOtherMore registers the "Other" and "Forensics" operations handled
// by this group. All helper and type names in this group are prefixed with
// otherMore so they cannot clash with other operation groups.
func registerOtherMore(reg *engine.Registry) {
	otherMoreRegisterOther(reg)
	otherMoreRegisterDisasm(reg)
	otherMoreRegisterForensics(reg)
	otherMoreRegisterYARA(reg)
}

// otherMoreID mirrors catalog.ID without importing the catalogue here.
func otherMoreID(name string) string {
	return strings.ReplaceAll(name, " ", "_")
}

func otherMoreOption(name string, options []string, def string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "option", Value: def, Options: options}
}

func otherMoreBool(name string, def bool) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "boolean", Value: def}
}

func otherMoreNumber(name string, def int) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "number", Value: def}
}

func otherMoreText(name, def string) engine.Ingredient {
	return engine.Ingredient{Name: name, Type: "string", Value: def}
}

// otherMoreAddString registers a materializing string -> string operation.
func otherMoreAddString(reg *engine.Registry, name, category, description string, ingredients []engine.Ingredient, fn func([]byte, []any) (string, error)) {
	register(reg, engine.Operation{
		ID:          otherMoreID(name),
		Name:        name,
		Category:    category,
		Description: description,
		Supported:   true,
		InputType:   "string",
		OutputType:  "string",
		Mode:        "materialize",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(b []byte) ([]byte, error) {
				s, err := fn(b, args)
				return []byte(s), err
			})
		},
	})
}

// otherMoreAddBytes registers a materializing bytes -> bytes operation.
func otherMoreAddBytes(reg *engine.Registry, name, category, description string, ingredients []engine.Ingredient, fn func([]byte, []any) ([]byte, error)) {
	register(reg, engine.Operation{
		ID:          otherMoreID(name),
		Name:        name,
		Category:    category,
		Description: description,
		Supported:   true,
		InputType:   "bytes",
		OutputType:  "bytes",
		Mode:        "materialize",
		Ingredients: ingredients,
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxUpload, func(b []byte) ([]byte, error) {
				return fn(b, args)
			})
		},
	})
}

// otherMoreHexInput accepts hexadecimal with arbitrary whitespace, as used by
// the official disassembly operations.
func otherMoreHexInput(s string) ([]byte, error) {
	s = strings.Join(strings.Fields(s), "")
	if s == "" {
		return nil, nil
	}
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("invalid hexadecimal input: length must be even")
	}
	out := make([]byte, len(s)/2)
	for i := range out {
		var v byte
		if _, err := fmt.Sscanf(s[2*i:2*i+2], "%02x", &v); err != nil {
			return nil, fmt.Errorf("invalid hexadecimal input at offset %d", 2*i)
		}
		out[i] = v
	}
	return out, nil
}

// otherMoreRandomUint64 is a small crypto/rand helper used by the random
// placeholder-text operations. It never panics on a failed read.
func otherMoreRandomUint64(n uint64) uint64 {
	if n == 0 {
		return 0
	}
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		// Fall back to a deterministic value; random text is never security
		// critical and this keeps the operation usable on restricted hosts.
		return uint64(0x9e3779b97f4a7c15) % n
	}
	return binary.LittleEndian.Uint64(b[:]) % n
}

// otherMoreFormatLines joins non-empty sections with a blank line.
func otherMoreFormatLines(sections ...string) string {
	kept := make([]string, 0, len(sections))
	for _, s := range sections {
		if s != "" {
			kept = append(kept, s)
		}
	}
	return strings.Join(kept, "\n\n")
}

// otherMoreReadAll drains a stream, closing it afterwards.
func otherMoreReadAll(s *engine.Stream) ([]byte, error) {
	if s == nil {
		return nil, fmt.Errorf("nil output stream")
	}
	defer s.Close()
	return io.ReadAll(s.Reader)
}
