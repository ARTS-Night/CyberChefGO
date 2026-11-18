package engine

import (
	"bytes"
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

// The budget bounds both nested scopes and the number of branch executions.
const flowMaxBranches = 10000
const flowMaxNesting = 64

type flowBudget struct {
	branches, depth int
	buffered        int64
}

func flowScopeEnd(plan []flowPlan, start int) int {
	depth := 1
	for i := start + 1; i < len(plan); i++ {
		p := plan[i]
		if p.step.Disabled {
			continue
		}
		switch p.step.ID {
		case "Fork", "Subsection":
			depth++
		case "Merge":
			depth--
			if depth == 0 || ArgBool(p.args, 0, true) {
				return i
			}
		}
	}
	return len(plan)
}

func flowDelimiter(s string) (string, error) {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] != '\\' || i+1 == len(s) {
			b.WriteByte(s[i])
			continue
		}
		i++
		switch s[i] {
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case '\\':
			b.WriteByte('\\')
		case 'x':
			if i+2 >= len(s) {
				return "", fmt.Errorf("incomplete delimiter hex escape")
			}
			v, e := hex.DecodeString(s[i+1 : i+3])
			if e != nil {
				return "", fmt.Errorf("invalid delimiter hex escape: %w", e)
			}
			b.WriteByte(v[0])
			i += 2
		default:
			b.WriteByte('\\')
			b.WriteByte(s[i])
		}
	}
	return b.String(), nil
}

func flowScope(ctx context.Context, kind string, args []any, data []byte, recipe []Step, reg *Registry, store *TempStore, budget *flowBudget) ([]byte, error) {
	budget.depth++
	budget.buffered += int64(len(data))
	defer func() { budget.depth--; budget.buffered -= int64(len(data)) }()
	if budget.buffered > 64<<20 {
		return nil, fmt.Errorf("%w: nested flow inputs exceed %d bytes", ErrLimitExceeded, 64<<20)
	}
	if budget.depth > flowMaxNesting {
		return nil, fmt.Errorf("%w: flow nesting exceeds %d", ErrLimitExceeded, flowMaxNesting)
	}
	ignore := ArgBool(args, 2, false)
	if kind == "Subsection" {
		ignore = ArgBool(args, 3, false)
	}
	var out bytes.Buffer
	appendOutput := func(b []byte) error {
		if len(b) > flowBufferLimit-out.Len() {
			return fmt.Errorf("%w: flow output exceeds %d bytes", ErrLimitExceeded, flowBufferLimit)
		}
		_, e := out.Write(b)
		return e
	}
	run := func(piece []byte) ([]byte, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		budget.branches++
		if budget.branches > flowMaxBranches {
			return nil, fmt.Errorf("%w: flow branch count exceeds %d", ErrLimitExceeded, flowMaxBranches)
		}
		res, err := executeFlow(ctx, BakeRequest{Recipe: recipe}, reg, store, FromBytes(piece), budget)
		if res != nil {
			defer res.Cleanup()
		}
		if err == nil {
			if res == nil || res.Stream == nil {
				return nil, fmt.Errorf("branch produced no output")
			}
			var b []byte
			b, err = flowRead(ctx, res.Stream)
			if err == nil {
				return b, nil
			}
		}
		if ignore && ctx.Err() == nil && !isFlowLimit(err) {
			return piece, nil
		}
		return nil, err
	}
	if kind == "Fork" {
		split, err := flowDelimiter(ArgString(args, 0, `\n`))
		if err != nil {
			return nil, err
		}
		merge, err := flowDelimiter(ArgString(args, 1, `\n`))
		if err != nil {
			return nil, err
		}
		if len(data) == 0 {
			return data, nil
		}
		offset := 0
		first := true
		for {
			if !first {
				if err = appendOutput([]byte(merge)); err != nil {
					return nil, err
				}
			}
			first = false
			end := len(data)
			next := len(data)
			hasNext := false
			if split == "" {
				_, n := utf8.DecodeRune(data[offset:])
				end = offset + n
				next = end
				hasNext = next < len(data)
			} else if idx := bytes.Index(data[offset:], []byte(split)); idx >= 0 {
				end = offset + idx
				next = end + len(split)
				hasNext = true
			}
			b, e := run(data[offset:end])
			if e != nil {
				return nil, e
			}
			if e = appendOutput(b); e != nil {
				return nil, e
			}
			if !hasNext {
				break
			}
			offset = next
		}
		return out.Bytes(), nil
	}
	pattern := ArgString(args, 0, "")
	if pattern == "" || len(data) == 0 {
		return data, nil
	}
	if !ArgBool(args, 1, true) {
		pattern = "(?i)" + pattern
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("invalid RE2 section regex: %w", err)
	}
	count := 1
	if ArgBool(args, 2, true) {
		count = flowMaxBranches + 1
	}
	matches := re.FindAllSubmatchIndex(data, count)
	if len(matches) > flowMaxBranches {
		return nil, fmt.Errorf("%w: too many section matches", ErrLimitExceeded)
	}
	pos := 0
	for _, m := range matches {
		start, end := m[0], m[1]
		if len(m) >= 4 {
			start, end = m[2], m[3]
			if start < 0 {
				continue
			}
		}
		if start < pos {
			continue
		}
		if err = appendOutput(data[pos:start]); err != nil {
			return nil, err
		}
		b, e := run(data[start:end])
		if e != nil {
			return nil, e
		}
		if e = appendOutput(b); e != nil {
			return nil, e
		}
		pos = end
	}
	if err = appendOutput(data[pos:]); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func isFlowLimit(err error) bool {
	return errors.Is(err, ErrLimitExceeded) || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}
