package ops

import (
	"bytes"
	"context"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"cyberchefgo/internal/engine"
)

// This is a practical, self-contained subset of YARA: text, hex and regular
// expression strings with the common modifiers, and conditions built from
// boolean operators, string identifiers, string counts, "N of them" and
// filesize comparisons. YARA modules, external variables, for-loops, ranges,
// base64/xor modifiers and PE/ELF-specific features are not supported.
type otherMoreYaraRule struct {
	name      string
	tags      []string
	meta      []otherMoreYaraMeta
	strings   []*otherMoreYaraString
	condition string
	line      int
}

type otherMoreYaraMeta struct{ key, value string }

type otherMoreYaraString struct {
	id       string
	pattern  []byte
	mask     []byte // nil means exact matching
	regex    *regexp.Regexp
	nocase   bool
	wide     bool
	ascii    bool
	fullword bool
	line     int
}

type otherMoreYaraMatch struct {
	id     string
	offset int
	length int
	data   []byte
}

var (
	otherMoreYaraRuleRe = regexp.MustCompile(`(?m)\brule\s+([A-Za-z_]\w*)\s*(?::\s*([^{]+))?\s*\{`)
	otherMoreYaraSectRe = regexp.MustCompile(`(?m)^\s*(meta|strings|condition)\s*:`)
	otherMoreYaraMetaRe = regexp.MustCompile(`^\s*([A-Za-z_]\w*)\s*=\s*(.+?)\s*$`)
	otherMoreYaraStrRe  = regexp.MustCompile(`(?m)^\s*(\$[A-Za-z0-9_]+)\s*=\s*(.+?)\s*$`)
	otherMoreYaraWordRe = regexp.MustCompile(`[A-Za-z0-9_]`)
	otherMoreYaraCmpRe  = regexp.MustCompile(`^(==|!=|<=|>=|<|>)?\s*(0x[0-9a-fA-F]+|\d+)`)
)

func otherMoreRegisterYARA(reg *engine.Registry) {
	otherMoreAddBytes(reg, "YARA Rules", "Forensics",
		"Matches a practical subset of YARA rules against the input. Supports text/hex/regex strings, common modifiers and boolean conditions; modules, loops and YARA-specific keywords are not supported.",
		[]engine.Ingredient{
			{Name: "Rules", Type: "text", Value: ""},
			otherMoreBool("Show strings", false),
			otherMoreBool("Show string lengths", false),
			otherMoreBool("Show metadata", false),
			otherMoreBool("Show counts", true),
			otherMoreBool("Show rule warnings", true),
			otherMoreBool("Show console module messages", true),
		},
		func(b []byte, args []any) ([]byte, error) {
			s, err := otherMoreRunYARA(context.Background(), b,
				engine.ArgString(args, 0, ""),
				engine.ArgBool(args, 1, false),
				engine.ArgBool(args, 2, false),
				engine.ArgBool(args, 3, false),
				engine.ArgBool(args, 4, true),
				engine.ArgBool(args, 5, true))
			if err != nil {
				return nil, err
			}
			return []byte(s), nil
		})
}

// ------------------------------------------------------------------ parsing

func otherMoreYaraStripComments(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if s[i] == '"' {
			j := i + 1
			for j < len(s) {
				if s[j] == '\\' {
					j += 2
					continue
				}
				if s[j] == '"' {
					j++
					break
				}
				j++
			}
			b.WriteString(s[i:j])
			i = j
			continue
		}
		if i+1 < len(s) && s[i] == '/' && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			continue
		}
		if i+1 < len(s) && s[i] == '/' && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i += 2
			continue
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

func otherMoreYaraParseRules(text string) ([]*otherMoreYaraRule, error) {
	text = otherMoreYaraStripComments(text)
	positions := otherMoreYaraRuleRe.FindAllStringSubmatchIndex(text, -1)
	if len(positions) == 0 {
		return nil, nil
	}
	var rules []*otherMoreYaraRule
	for _, pos := range positions {
		open := pos[1] - 1
		depth, end := 0, -1
		for i := open; i < len(text); i++ {
			if text[i] == '{' {
				depth++
			} else if text[i] == '}' {
				depth--
				if depth == 0 {
					end = i
					break
				}
			}
		}
		if end < 0 {
			return nil, fmt.Errorf("Error on line %d: missing closing brace", 1+strings.Count(text[:open], "\n"))
		}
		body := text[open+1 : end]
		rule := &otherMoreYaraRule{
			name:      text[pos[2]:pos[3]],
			line:      1 + strings.Count(text[:pos[0]], "\n"),
			condition: "false",
		}
		if pos[4] >= 0 {
			rule.tags = strings.Fields(text[pos[4]:pos[5]])
		}
		sections := otherMoreYaraSectRe.FindAllStringSubmatchIndex(body, -1)
		for i, sec := range sections {
			start := sec[1]
			stop := len(body)
			if i+1 < len(sections) {
				stop = sections[i+1][0]
			}
			sectionBody := body[start:stop]
			sectionLine := rule.line + strings.Count(body[:sec[0]], "\n")
			switch body[sec[2]:sec[3]] {
			case "meta":
				for _, line := range strings.Split(sectionBody, "\n") {
					m := otherMoreYaraMetaRe.FindStringSubmatch(line)
					if m == nil {
						continue
					}
					value := strings.TrimSpace(m[2])
					if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
						if unquoted, err := strconv.Unquote(value); err == nil {
							value = unquoted
						} else {
							value = value[1 : len(value)-1]
						}
					}
					rule.meta = append(rule.meta, otherMoreYaraMeta{m[1], value})
				}
			case "strings":
				for _, line := range strings.Split(sectionBody, "\n") {
					m := otherMoreYaraStrRe.FindStringSubmatch(line)
					if m == nil {
						continue
					}
					ys, err := otherMoreYaraParseString(m[1], m[2], sectionLine+strings.Count(sectionBody[:strings.Index(sectionBody, line)], "\n"))
					if err != nil {
						return nil, err
					}
					rule.strings = append(rule.strings, ys)
				}
			case "condition":
				rule.condition = strings.TrimSpace(sectionBody)
			}
		}
		if _, err := otherMoreYaraParseCondition(rule.condition, rule); err != nil {
			return nil, fmt.Errorf("Error on line %d: %s", rule.line, err)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func otherMoreYaraParseString(id, expr string, line int) (*otherMoreYaraString, error) {
	ys := &otherMoreYaraString{id: id, line: line}
	expr = strings.TrimSpace(expr)
	var mods string
	switch {
	case strings.HasPrefix(expr, `"`):
		end := -1
		for i := 1; i < len(expr); i++ {
			if expr[i] == '\\' {
				i++
				continue
			}
			if expr[i] == '"' {
				end = i
				break
			}
		}
		if end < 0 {
			return nil, fmt.Errorf("Error on line %d: unterminated string", line)
		}
		literal, err := strconv.Unquote(expr[:end+1])
		if err != nil {
			literal = expr[1:end]
		}
		ys.pattern = []byte(literal)
		ys.ascii = true
		mods = expr[end+1:]
	case strings.HasPrefix(expr, "{"):
		end := strings.IndexByte(expr, '}')
		if end < 0 {
			return nil, fmt.Errorf("Error on line %d: unterminated hex string", line)
		}
		pattern, mask, err := otherMoreYaraParseHex(expr[1:end])
		if err != nil {
			return nil, fmt.Errorf("Error on line %d: %s", line, err)
		}
		ys.pattern, ys.mask = pattern, mask
		ys.ascii = true
		mods = expr[end+1:]
	case strings.HasPrefix(expr, "/"):
		end := -1
		for i := 1; i < len(expr); i++ {
			if expr[i] == '\\' {
				i++
				continue
			}
			if expr[i] == '/' {
				end = i
				break
			}
		}
		if end < 0 {
			return nil, fmt.Errorf("Error on line %d: unterminated regex", line)
		}
		mods = expr[end+1:]
		pattern := expr[1:end]
		for _, mod := range strings.Fields(mods) {
			if mod == "nocase" {
				pattern = "(?i)" + pattern
			}
		}
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("Error on line %d: invalid regex: %s", line, err)
		}
		ys.regex = re
		ys.ascii = true
	default:
		return nil, fmt.Errorf("Error on line %d: unsupported string definition", line)
	}
	for _, mod := range strings.Fields(mods) {
		switch strings.TrimSpace(mod) {
		case "nocase":
			ys.nocase = true
		case "wide":
			ys.wide = true
		case "ascii":
			ys.ascii = true
		case "fullword":
			ys.fullword = true
		}
	}
	return ys, nil
}

func otherMoreYaraParseHex(s string) ([]byte, []byte, error) {
	tokens := strings.Fields(s)
	var pattern, mask []byte
	for _, tok := range tokens {
		if tok == "??" || tok == "?" {
			pattern = append(pattern, 0)
			mask = append(mask, 0)
			continue
		}
		if len(tok) != 2 {
			return nil, nil, fmt.Errorf("invalid hex byte %q", tok)
		}
		v, err := hex.DecodeString(tok)
		if err != nil {
			return nil, nil, fmt.Errorf("invalid hex byte %q", tok)
		}
		pattern = append(pattern, v[0])
		mask = append(mask, 0xff)
	}
	if len(pattern) == 0 {
		return nil, nil, fmt.Errorf("empty hex string")
	}
	return pattern, mask, nil
}

// --------------------------------------------------------- condition parser

type otherMoreYaraEnv struct {
	data    []byte
	matches map[string][]otherMoreYaraMatch
	rule    *otherMoreYaraRule
}

type otherMoreYaraCond func(*otherMoreYaraEnv) bool

type otherMoreYaraParser struct {
	s    string
	pos  int
	rule *otherMoreYaraRule
}

func (p *otherMoreYaraParser) skip() {
	for p.pos < len(p.s) && unicode.IsSpace(rune(p.s[p.pos])) {
		p.pos++
	}
}

func (p *otherMoreYaraParser) consume(word string) bool {
	p.skip()
	if strings.HasPrefix(strings.ToLower(p.s[p.pos:]), word) {
		end := p.pos + len(word)
		if end == len(p.s) || !otherMoreYaraWordRe.MatchString(p.s[end:end+1]) {
			p.pos = end
			return true
		}
	}
	return false
}

func otherMoreYaraParseCondition(cond string, rule *otherMoreYaraRule) (otherMoreYaraCond, error) {
	p := &otherMoreYaraParser{s: cond, rule: rule}
	fn, err := p.parseOr()
	if err != nil {
		return nil, err
	}
	p.skip()
	if p.pos < len(p.s) {
		return nil, fmt.Errorf("unexpected token %q", p.s[p.pos:])
	}
	return fn, nil
}

func (p *otherMoreYaraParser) parseOr() (otherMoreYaraCond, error) {
	left, err := p.parseAnd()
	if err != nil {
		return nil, err
	}
	for p.consume("or") {
		right, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		prev := left
		left = func(e *otherMoreYaraEnv) bool { return prev(e) || right(e) }
	}
	return left, nil
}

func (p *otherMoreYaraParser) parseAnd() (otherMoreYaraCond, error) {
	left, err := p.parseNot()
	if err != nil {
		return nil, err
	}
	for p.consume("and") {
		right, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		prev := left
		left = func(e *otherMoreYaraEnv) bool { return prev(e) && right(e) }
	}
	return left, nil
}

func (p *otherMoreYaraParser) parseNot() (otherMoreYaraCond, error) {
	if p.consume("not") {
		inner, err := p.parseNot()
		if err != nil {
			return nil, err
		}
		return func(e *otherMoreYaraEnv) bool { return !inner(e) }, nil
	}
	return p.parsePrimary()
}

func (p *otherMoreYaraParser) parsePrimary() (otherMoreYaraCond, error) {
	p.skip()
	if p.pos >= len(p.s) {
		return nil, fmt.Errorf("unexpected end of condition")
	}
	if p.s[p.pos] == '(' {
		p.pos++
		inner, err := p.parseOr()
		if err != nil {
			return nil, err
		}
		p.skip()
		if p.pos >= len(p.s) || p.s[p.pos] != ')' {
			return nil, fmt.Errorf("missing closing parenthesis")
		}
		p.pos++
		return inner, nil
	}
	if p.s[p.pos] == '$' || p.s[p.pos] == '#' {
		id := p.s[p.pos]
		p.pos++
		start := p.pos
		for p.pos < len(p.s) && otherMoreYaraWordRe.MatchString(p.s[p.pos:p.pos+1]) {
			p.pos++
		}
		name := "$" + p.s[start:p.pos]
		if id == '#' {
			return p.parseCountComparison(name[1:])
		}
		return func(e *otherMoreYaraEnv) bool { return len(e.matches[name]) > 0 }, nil
	}
	if p.consume("true") {
		return func(*otherMoreYaraEnv) bool { return true }, nil
	}
	if p.consume("false") {
		return func(*otherMoreYaraEnv) bool { return false }, nil
	}
	if p.consume("filesize") {
		return p.parseNumericComparison(func(e *otherMoreYaraEnv) int64 { return int64(len(e.data)) })
	}
	if p.consume("any") || p.consume("all") || p.consume("none") {
		// The keyword was consumed; re-read it from the preceding token text.
		word := strings.ToLower(p.s[:p.pos])
		var mode string
		switch {
		case strings.HasSuffix(word, "any"):
			mode = "any"
		case strings.HasSuffix(word, "all"):
			mode = "all"
		default:
			mode = "none"
		}
		if !p.consume("of") {
			return nil, fmt.Errorf("expected 'of'")
		}
		ids, err := p.parseOfTargets()
		if err != nil {
			return nil, err
		}
		return func(e *otherMoreYaraEnv) bool {
			found := 0
			for _, id := range ids {
				if len(e.matches[id]) > 0 {
					found++
				}
			}
			switch mode {
			case "any":
				return found > 0
			case "all":
				return found == len(ids)
			default:
				return found == 0
			}
		}, nil
	}
	if p.s[p.pos] >= '0' && p.s[p.pos] <= '9' {
		start := p.pos
		for p.pos < len(p.s) && otherMoreYaraWordRe.MatchString(p.s[p.pos:p.pos+1]) {
			p.pos++
		}
		n, _ := strconv.ParseInt(p.s[start:p.pos], 0, 64)
		if p.consume("of") {
			ids, err := p.parseOfTargets()
			if err != nil {
				return nil, err
			}
			return func(e *otherMoreYaraEnv) bool {
				found := 0
				for _, id := range ids {
					if len(e.matches[id]) > 0 {
						found++
					}
				}
				return int64(found) >= n
			}, nil
		}
		return func(*otherMoreYaraEnv) bool { return n != 0 }, nil
	}
	return nil, fmt.Errorf("unexpected token %q", p.s[p.pos:])
}

func (p *otherMoreYaraParser) parseOfTargets() ([]string, error) {
	p.skip()
	if p.consume("them") {
		ids := make([]string, 0, len(p.rule.strings))
		for _, ys := range p.rule.strings {
			ids = append(ids, ys.id)
		}
		return ids, nil
	}
	p.skip()
	if p.pos >= len(p.s) || p.s[p.pos] != '(' {
		return nil, fmt.Errorf("expected 'them' or a string set")
	}
	p.pos++
	var ids []string
	for {
		p.skip()
		if p.pos >= len(p.s) {
			return nil, fmt.Errorf("missing closing parenthesis")
		}
		if p.s[p.pos] == ')' {
			p.pos++
			break
		}
		if p.s[p.pos] != '$' {
			return nil, fmt.Errorf("expected string identifier")
		}
		start := p.pos
		p.pos++
		for p.pos < len(p.s) && otherMoreYaraWordRe.MatchString(p.s[p.pos:p.pos+1]) {
			p.pos++
		}
		ids = append(ids, p.s[start:p.pos])
		if p.pos < len(p.s) && p.s[p.pos] == ',' {
			p.pos++
		}
	}
	return ids, nil
}

func (p *otherMoreYaraParser) parseCountComparison(id string) (otherMoreYaraCond, error) {
	return p.parseNumericComparison(func(e *otherMoreYaraEnv) int64 { return int64(len(e.matches["$"+id])) })
}

func (p *otherMoreYaraParser) parseNumericComparison(value func(*otherMoreYaraEnv) int64) (otherMoreYaraCond, error) {
	p.skip()
	m := otherMoreYaraCmpRe.FindStringSubmatch(p.s[p.pos:])
	if m == nil {
		return func(e *otherMoreYaraEnv) bool { return value(e) > 0 }, nil
	}
	p.pos += len(m[0])
	want, _ := strconv.ParseInt(m[2], 0, 64)
	op := m[1]
	if op == "" {
		op = ">"
	}
	return func(e *otherMoreYaraEnv) bool {
		v := value(e)
		switch op {
		case "==":
			return v == want
		case "!=":
			return v != want
		case "<=":
			return v <= want
		case ">=":
			return v >= want
		case "<":
			return v < want
		default:
			return v > want
		}
	}, nil
}

// --------------------------------------------------------------- matching

func otherMoreYaraMatchString(ctx context.Context, data []byte, ys *otherMoreYaraString) []otherMoreYaraMatch {
	var out []otherMoreYaraMatch
	if ys.regex != nil {
		locs := ys.regex.FindAllIndex(data, -1)
		for _, loc := range locs {
			out = append(out, otherMoreYaraMatch{ys.id, loc[0], loc[1] - loc[0], append([]byte(nil), data[loc[0]:loc[1]]...)})
		}
		return out
	}
	patterns := [][]byte{}
	if ys.ascii {
		if ys.nocase {
			patterns = append(patterns, bytes.ToLower(ys.pattern))
		} else {
			patterns = append(patterns, ys.pattern)
		}
	}
	if ys.wide {
		var wide bytes.Buffer
		for _, c := range ys.pattern {
			wide.WriteByte(c)
			wide.WriteByte(0)
		}
		patterns = append(patterns, wide.Bytes())
	}
	for _, pattern := range patterns {
		hay := data
		if ys.nocase && !ys.wide {
			hay = bytes.ToLower(data)
		}
		for i := 0; i+len(pattern) <= len(hay); i++ {
			if i%65536 == 0 && ctx.Err() != nil {
				return out
			}
			if ys.mask == nil {
				if !bytes.Equal(hay[i:i+len(pattern)], pattern) {
					continue
				}
			} else {
				ok := true
				for j := range pattern {
					if ys.mask[j] != 0 && hay[i+j]&ys.mask[j] != pattern[j]&ys.mask[j] {
						ok = false
						break
					}
				}
				if !ok {
					continue
				}
			}
			if ys.fullword && !otherMoreYaraFullword(data, i, i+len(pattern)) {
				continue
			}
			out = append(out, otherMoreYaraMatch{ys.id, i, len(pattern), append([]byte(nil), data[i:i+len(pattern)]...)})
		}
	}
	sortMatches(out)
	return out
}

func sortMatches(m []otherMoreYaraMatch) {
	for i := 1; i < len(m); i++ {
		for j := i; j > 0 && m[j].offset < m[j-1].offset; j-- {
			m[j], m[j-1] = m[j-1], m[j]
		}
	}
}

func otherMoreYaraFullword(data []byte, start, end int) bool {
	word := func(c byte) bool {
		return c == '_' || c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z'
	}
	if start > 0 && word(data[start-1]) {
		return false
	}
	if end < len(data) && word(data[end]) {
		return false
	}
	return true
}

func otherMoreRunYARA(ctx context.Context, data []byte, rulesText string, showStrings, showLengths, showMeta, showCounts, showWarnings bool) (string, error) {
	rules, err := otherMoreYaraParseRules(rulesText)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	for _, rule := range rules {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		cond, err := otherMoreYaraParseCondition(rule.condition, rule)
		if err != nil {
			return "", fmt.Errorf("Error on line %d: %s", rule.line, err)
		}
		env := &otherMoreYaraEnv{data: data, rule: rule, matches: map[string][]otherMoreYaraMatch{}}
		for _, ys := range rule.strings {
			env.matches[ys.id] = otherMoreYaraMatchString(ctx, data, ys)
		}
		if !cond(env) {
			continue
		}
		meta := ""
		if showMeta && len(rule.meta) > 0 {
			parts := make([]string, 0, len(rule.meta))
			for _, m := range rule.meta {
				parts = append(parts, m.key+": "+m.value)
			}
			meta = " [" + strings.Join(parts, ", ") + "]"
		}
		var all []otherMoreYaraMatch
		for _, ys := range rule.strings {
			all = append(all, env.matches[ys.id]...)
		}
		sortMatches(all)
		count := ""
		if showCounts && len(all) > 0 {
			suffix := "s"
			if len(all) == 1 {
				suffix = ""
			}
			count = fmt.Sprintf(" (%d time%s)", len(all), suffix)
		}
		if len(all) == 0 || !(showStrings || showLengths) {
			fmt.Fprintf(&b, "Input matches rule %q%s%s.\n", rule.name, meta, count)
		} else {
			fmt.Fprintf(&b, "Rule %q%s matches%s:\n", rule.name, meta, count)
			for _, m := range all {
				length := ""
				if showLengths {
					length = fmt.Sprintf("length %d, ", m.length)
				}
				strdata := ""
				if showStrings {
					strdata = fmt.Sprintf(", data: %q", string(m.data))
				}
				fmt.Fprintf(&b, "Pos %d, %sidentifier %s%s\n", m.offset, length, m.id, strdata)
			}
		}
		if showWarnings {
			for _, ys := range rule.strings {
				if !strings.Contains(rule.condition, ys.id) {
					fmt.Fprintf(&b, "Warning on line %d: string %q is unused\n", ys.line, ys.id)
				}
			}
		}
	}
	return b.String(), nil
}
