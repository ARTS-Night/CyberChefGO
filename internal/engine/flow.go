package engine

import (
	"context"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// RegisterFlow registers operations interpreted by Execute. Regular expressions
// use Go's RE2 syntax and materializing operations are limited to 32 MiB.
func RegisterFlow(reg *Registry) {
	registerMagic(reg)
	type def struct {
		name string
		args []Ingredient
	}
	defs := []def{
		{"Comment", []Ingredient{{Name: "", Type: "text", Value: ""}}},
		{"Label", []Ingredient{{Name: "Name", Type: "shortString", Value: ""}}},
		{"Jump", []Ingredient{{Name: "Label name", Type: "string", Value: ""}, {Name: "Maximum jumps (if jumping backwards)", Type: "number", Value: 10}}},
		{"Conditional Jump", []Ingredient{{Name: "Match (regex)", Type: "string", Value: ""}, {Name: "Invert match", Type: "boolean", Value: false}, {Name: "Label name", Type: "shortString", Value: ""}, {Name: "Maximum jumps (if jumping backwards)", Type: "number", Value: 10}}},
		{"Register", []Ingredient{{Name: "Extractor", Type: "binaryString", Value: `([\s\S]*)`}, {Name: "Case insensitive", Type: "boolean", Value: true}, {Name: "Multiline matching", Type: "boolean", Value: false}, {Name: "Dot matches all", Type: "boolean", Value: false}}},
		{"Fork", []Ingredient{{Name: "Split delimiter", Type: "binaryShortString", Value: `\n`}, {Name: "Merge delimiter", Type: "binaryShortString", Value: `\n`}, {Name: "Ignore errors", Type: "boolean", Value: false}}},
		{"Subsection", []Ingredient{{Name: "Section (regex)", Type: "string", Value: ""}, {Name: "Case sensitive matching", Type: "boolean", Value: true}, {Name: "Global matching", Type: "boolean", Value: true}, {Name: "Ignore errors", Type: "boolean", Value: false}}},
		{"Merge", []Ingredient{{Name: "Merge All", Type: "boolean", Value: true}}},
		{"Return", nil},
	}
	for _, d := range defs {
		reg.Register(Operation{ID: strings.ReplaceAll(d.name, " ", "_"), Name: d.name, Category: "Flow control", Description: "Recipe flow control. Regular expressions use RE2 syntax.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "stream", FlowControl: true, Ingredients: d.args, Runner: func(_ context.Context, _ []any, in *Stream, _ *Env) (*Stream, error) { return in, nil }})
	}
}

const flowBufferLimit = Unlimited

func flowRead(ctx context.Context, s *Stream) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(CtxReader{Ctx: ctx, R: s.Reader}, flowBufferLimit+1))
	if err != nil {
		return nil, err
	}
	if len(b) > flowBufferLimit {
		return nil, fmt.Errorf("%w: flow operation input exceeds %d bytes", ErrLimitExceeded, flowBufferLimit)
	}
	return b, nil
}

var flowRegisterPattern = regexp.MustCompile(`(\\*)\$R([0-9]{1,2})`)

func flowSubstitute(v any, registers []string, first int) any {
	switch x := v.(type) {
	case string:
		return flowRegisterPattern.ReplaceAllStringFunc(x, func(m string) string {
			sub := flowRegisterPattern.FindStringSubmatch(m)
			n, _ := strconv.Atoi(sub[2])
			if n < first || n >= len(registers) {
				return m
			}
			if len(sub[1])%2 == 1 {
				return sub[1][1:] + "$R" + sub[2]
			}
			return sub[1] + registers[n]
		})
	case map[string]any:
		out := make(map[string]any, len(x))
		for k, v := range x {
			out[k] = flowSubstitute(v, registers, first)
		}
		return out
	case []any:
		out := make([]any, len(x))
		for i, v := range x {
			out[i] = flowSubstitute(v, registers, first)
		}
		return out
	default:
		return v
	}
}
