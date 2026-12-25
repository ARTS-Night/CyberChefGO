package ops

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"math/big"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"cyberchefgo/internal/engine"
)

func utilsMoreRegisterText(reg *engine.Registry) {
	// Count occurrences
	reg.Register(utilsMoreStringOp("Count_occurrences", "Count occurrences", "Utils", []engine.Ingredient{
		{Name: "Search string", Type: "toggleString", Value: map[string]any{"option": "Simple string", "string": ""}, Options: []string{"Regex", "Extended (\\n, \\t, \\x...)", "Simple string"}},
	}, func(b []byte, a []any) (string, error) {
		t := engine.ArgToggle(a, 0, "Simple string", "")
		search := t.String
		if search == "" {
			return "0", nil
		}
		input := string(b)
		if t.Option == "Regex" {
			re, err := regexp.Compile("(?i)" + search)
			if err != nil {
				return "0", nil
			}
			return strconv.Itoa(len(re.FindAllString(input, -1))), nil
		}
		if strings.HasPrefix(t.Option, "Extended") {
			search = utilsMoreParseBinaryString(search)
		}
		return strconv.Itoa(strings.Count(input, search)), nil
	}))

	// Escape string
	reg.Register(utilsMoreStringOp("Escape_string", "Escape string", "Utils", []engine.Ingredient{
		utilsMoreOption("Escape level", []string{"Special chars", "Everything", "Minimal"}),
		utilsMoreOption("Escape quote", []string{"Single", "Double", "Backtick"}),
		utilsMoreBool("JSON compatible", false),
		utilsMoreBool("ES6 compatible", true),
		utilsMoreBool("Uppercase hex", false),
	}, func(b []byte, a []any) (string, error) {
		quotes := map[string]rune{"Single": '\'', "Double": '"', "Backtick": '`'}[engine.ArgString(a, 1, "Single")]
		return utilsMoreEscape(string(b), engine.ArgString(a, 0, "Special chars"), quotes,
			engine.ArgBool(a, 2, false), engine.ArgBool(a, 3, true), engine.ArgBool(a, 4, false)), nil
	}))

	// Expand alphabet range
	reg.Register(utilsMoreStringOp("Expand_alphabet_range", "Expand alphabet range", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Delimiter", ""),
	}, func(b []byte, a []any) (string, error) {
		return strings.Join(utilsMoreExpandAlphabetRange(string(b)), utilsMoreParseBinaryString(engine.ArgString(a, 0, ""))), nil
	}))

	// Case insensitive regex conversions
	reg.Register(utilsMoreStringOp("From_Case_Insensitive_Regex", "From Case Insensitive Regex", "Utils", nil,
		func(b []byte, _ []any) (string, error) { return utilsMoreFromCIRegex(string(b)), nil }))
	reg.Register(utilsMoreStringOp("To_Case_Insensitive_Regex", "To Case Insensitive Regex", "Utils", nil,
		func(b []byte, _ []any) (string, error) { return utilsMoreToCIRegex(string(b)), nil }))

	// Get all casings
	reg.Register(utilsMoreStringOp("Get_All_Casings", "Get All Casings", "Utils", nil,
		func(b []byte, _ []any) (string, error) { return utilsMoreAllCasings(string(b)) }))

	// Hamming distance
	reg.Register(utilsMoreStringOp("Hamming_Distance", "Hamming Distance", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Delimiter", "\\n\\n"),
		utilsMoreOption("Unit", []string{"Byte", "Bit"}),
		utilsMoreOption("Input type", []string{"Raw string", "Hex"}),
	}, func(b []byte, a []any) (string, error) {
		samples := strings.Split(string(b), utilsMoreParseBinaryString(engine.ArgString(a, 0, "\\n\\n")))
		if len(samples) != 2 {
			return "", fmt.Errorf("exactly two samples are required")
		}
		var lhs, rhs []byte
		if engine.ArgString(a, 2, "Raw string") == "Hex" {
			var err error
			lhs, err = hex.DecodeString(utilsMoreStripHex(samples[0]))
			if err != nil {
				return "", fmt.Errorf("invalid hex in first sample: %w", err)
			}
			rhs, err = hex.DecodeString(utilsMoreStripHex(samples[1]))
			if err != nil {
				return "", fmt.Errorf("invalid hex in second sample: %w", err)
			}
		} else {
			lhs, rhs = []byte(samples[0]), []byte(samples[1])
		}
		if len(lhs) != len(rhs) {
			return "", fmt.Errorf("both inputs must be of the same length")
		}
		dist := 0
		byByte := engine.ArgString(a, 1, "Byte") == "Byte"
		for i := range lhs {
			if byByte {
				if lhs[i] != rhs[i] {
					dist++
				}
			} else {
				dist += utilsMoreBitsOnes(lhs[i] ^ rhs[i])
			}
		}
		return strconv.Itoa(dist), nil
	}))

	// Levenshtein distance
	reg.Register(utilsMoreStringOp("Levenshtein_Distance", "Levenshtein Distance", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Sample delimiter", "\\n"),
		utilsMoreNumber("Insertion cost", 1),
		utilsMoreNumber("Deletion cost", 1),
		utilsMoreNumber("Substitution cost", 1),
	}, func(b []byte, a []any) (string, error) {
		samples := strings.Split(string(b), utilsMoreParseBinaryString(engine.ArgString(a, 0, "\\n")))
		if len(samples) != 2 {
			return "", fmt.Errorf("exactly two samples are required")
		}
		ins, del, sub := float64(engine.ArgInt(a, 1, 1)), float64(engine.ArgInt(a, 2, 1)), float64(engine.ArgInt(a, 3, 1))
		if ins < 0 || del < 0 || sub < 0 {
			return "", fmt.Errorf("negative costs are not allowed")
		}
		return utilsMoreFormatNumber(utilsMoreLevenshtein([]rune(samples[0]), []rune(samples[1]), ins, del, sub)), nil
	}))

	// Pad lines
	reg.Register(utilsMoreStringOp("Pad_lines", "Pad lines", "Utils", []engine.Ingredient{
		utilsMoreOption("Position", []string{"Start", "End"}),
		utilsMoreNumber("Length", 5),
		utilsMoreBinaryString("Character", " "),
	}, func(b []byte, a []any) (string, error) {
		pad := utilsMoreParseBinaryString(engine.ArgString(a, 2, " "))
		if pad == "" {
			pad = " "
		}
		chr := []rune(pad)[0]
		n := engine.ArgInt(a, 1, 5)
		if n < 0 {
			n = 0
		}
		lines := strings.Split(string(b), "\n")
		if n > maxPadLength || n > maxPadTotal/len(string(chr))/len(lines) {
			return "", fmt.Errorf("padding would add more than %d bytes", maxPadTotal)
		}
		fill := strings.Repeat(string(chr), n)
		for i, line := range lines {
			if engine.ArgString(a, 0, "Start") == "Start" {
				lines[i] = fill + line
			} else {
				lines[i] = line + fill
			}
		}
		return strings.Join(lines, "\n"), nil
	}))

	// Remove ANSI escape codes
	reg.Register(utilsMoreStringOp("Remove_ANSI_Escape_Codes", "Remove ANSI Escape Codes", "Utils", nil,
		func(b []byte, _ []any) (string, error) { return utilsMoreRemoveANSI(string(b)), nil }))

	// Remove diacritics
	reg.Register(utilsMoreStringOp("Remove_Diacritics", "Remove Diacritics", "Language", nil,
		func(b []byte, _ []any) (string, error) { return utilsMoreRemoveDiacritics(string(b)), nil }))

	// Shuffle
	reg.Register(utilsMoreStringOp("Shuffle", "Shuffle", "Utils", []engine.Ingredient{
		utilsMoreOption("Delimiter", utilsMoreInputDelims),
	}, func(b []byte, a []any) (string, error) {
		input := string(b)
		if input == "" {
			return input, nil
		}
		delim := utilsMoreDelim(engine.ArgString(a, 0, "Line feed"))
		parts := strings.Split(input, delim)
		for i := len(parts) - 1; i > 0; i-- {
			j, err := rand.Int(rand.Reader, big.NewInt(int64(i+1)))
			if err != nil {
				return "", err
			}
			parts[i], parts[j.Int64()] = parts[j.Int64()], parts[i]
		}
		return strings.Join(parts, delim), nil
	}))

	// Sleep
	sleep := utilsMoreBytesOp("Sleep", "Sleep", "Utils", []engine.Ingredient{
		utilsMoreNumber("Time (ms)", 1000),
	}, nil)
	sleep.Runner = func(ctx context.Context, a []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
		ms := engine.ArgInt(a, 0, 1000)
		if ms < 0 {
			ms = 0
		}
		if ms > 60000 {
			ms = 60000
		}
		t := time.NewTimer(time.Duration(ms) * time.Millisecond)
		defer t.Stop()
		select {
		case <-t.C:
			return in, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	reg.Register(sleep)

	// Sort
	reg.Register(utilsMoreStringOp("Sort", "Sort", "Utils", []engine.Ingredient{
		utilsMoreOption("Delimiter", utilsMoreInputDelims),
		utilsMoreBool("Reverse", false),
		utilsMoreOption("Order", []string{"Alphabetical (case sensitive)", "Alphabetical (case insensitive)", "IP address", "Numeric", "Numeric (hexadecimal)", "Length"}),
	}, func(b []byte, a []any) (string, error) {
		delim := utilsMoreDelim(engine.ArgString(a, 0, "Line feed"))
		parts := strings.Split(string(b), delim)
		order := engine.ArgString(a, 2, "Alphabetical (case sensitive)")
		sort.SliceStable(parts, func(i, j int) bool { return utilsMoreLess(parts[i], parts[j], order) })
		if engine.ArgBool(a, 1, false) {
			for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
				parts[i], parts[j] = parts[j], parts[i]
			}
		}
		return strings.Join(parts, delim), nil
	}))

	// Split
	reg.Register(utilsMoreStringOp("Split", "Split", "Utils", []engine.Ingredient{
		{Name: "Split delimiter", Type: "editableOptionShort", Value: "Comma", Options: []string{"Comma", "Space", "Line feed", "CRLF", "Semi-colon", "Colon", "Nothing (separate chars)"}},
		{Name: "Join delimiter", Type: "editableOptionShort", Value: "Line feed", Options: []string{"Line feed", "CRLF", "Space", "Comma", "Semi-colon", "Colon", "Nothing (join chars)"}},
	}, func(b []byte, a []any) (string, error) {
		splitDelim := utilsMoreEditableDelim(engine.ArgString(a, 0, "Comma"))
		joinDelim := utilsMoreEditableDelim(engine.ArgString(a, 1, "Line feed"))
		return strings.Join(strings.Split(string(b), splitDelim), joinDelim), nil
	}))

	// Unicode text format
	reg.Register(utilsMoreBytesOp("Unicode_Text_Format", "Unicode Text Format", "Language", []engine.Ingredient{
		utilsMoreBool("Underline", false),
		utilsMoreBool("Strikethrough", false),
	}, func(b []byte, a []any) ([]byte, error) {
		var suffix []byte
		if engine.ArgBool(a, 1, false) {
			suffix = append(suffix, []byte("\u0336")...)
		}
		if engine.ArgBool(a, 0, false) {
			suffix = append(suffix, []byte("\u0332")...)
		}
		if len(suffix) == 0 {
			return b, nil
		}
		out := make([]byte, 0, len(b)+len(b)*len(suffix))
		for _, c := range b {
			out = append(out, c)
			out = append(out, suffix...)
		}
		return out, nil
	}))

	// Wrap
	reg.Register(utilsMoreStringOp("Wrap", "Wrap", "Utils", []engine.Ingredient{
		{Name: "Line Width", Type: "number", Value: 64, Min: func() *float64 { v := float64(1); return &v }(), Max: func() *float64 { v := float64(65536); return &v }()},
	}, func(b []byte, a []any) (string, error) {
		width := engine.ArgInt(a, 0, 64)
		if width < 1 {
			width = 1
		}
		if width > 65536 {
			width = 65536
		}
		runes := []rune(string(b))
		if len(runes) == 0 {
			return "", nil
		}
		var out strings.Builder
		for i := 0; i < len(runes); i += width {
			if i > 0 {
				out.WriteByte('\n')
			}
			end := i + width
			if end > len(runes) {
				end = len(runes)
			}
			out.WriteString(string(runes[i:end]))
		}
		return out.String(), nil
	}))

	// File tree
	reg.Register(utilsMoreStringOp("File_Tree", "File Tree", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("File Path Delimiter", "/"),
		utilsMoreOption("Delimiter", utilsMoreInputDelims),
	}, func(b []byte, a []any) (string, error) {
		pathDelim := utilsMoreParseBinaryString(engine.ArgString(a, 0, "/"))
		entryDelim := utilsMoreDelim(engine.ArgString(a, 1, "Line feed"))
		return utilsMoreFileTree(string(b), pathDelim, entryDelim), nil
	}))
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func utilsMoreBitsOnes(b byte) int {
	n := 0
	for b != 0 {
		n += int(b & 1)
		b >>= 1
	}
	return n
}

func utilsMoreStripHex(s string) string {
	return strings.NewReplacer(" ", "", "\n", "", "\r", "", "\t", "", "0x", "", "\\x", "").Replace(s)
}

func utilsMoreEscape(input, level string, quote rune, jsonCompat, es6, upperHex bool) string {
	var out strings.Builder
	hexDigits := "0123456789abcdef"
	if upperHex {
		hexDigits = "0123456789ABCDEF"
	}
	writeHexByte := func(c byte) {
		if jsonCompat {
			out.WriteString("\\u00")
			out.WriteByte(hexDigits[c>>4])
			out.WriteByte(hexDigits[c&0xf])
			return
		}
		out.WriteString("\\x")
		out.WriteByte(hexDigits[c>>4])
		out.WriteByte(hexDigits[c&0xf])
	}
	writeUnicode := func(r rune) {
		if r <= 0xffff {
			out.WriteString("\\u")
			for shift := 12; shift >= 0; shift -= 4 {
				out.WriteByte(hexDigits[(r>>shift)&0xf])
			}
			return
		}
		if es6 && !jsonCompat {
			out.WriteString("\\u{")
			out.WriteString(strings.ToLower(strconv.FormatInt(int64(r), 16)))
			out.WriteByte('}')
			return
		}
		v := r - 0x10000
		hi, lo := 0xd800+(v>>10), 0xdc00+(v&0x3ff)
		for _, s := range []rune{hi, lo} {
			out.WriteString("\\u")
			for shift := 12; shift >= 0; shift -= 4 {
				out.WriteByte(hexDigits[(s>>shift)&0xf])
			}
		}
	}
	for _, r := range input {
		switch r {
		case '\\':
			out.WriteString("\\\\")
			continue
		case '\n':
			out.WriteString("\\n")
			continue
		case '\r':
			out.WriteString("\\r")
			continue
		case '\t':
			out.WriteString("\\t")
			continue
		case '\b':
			out.WriteString("\\b")
			continue
		case '\f':
			out.WriteString("\\f")
			continue
		}
		if r == quote {
			out.WriteByte('\\')
			out.WriteRune(r)
			continue
		}
		if r < 0x20 || r == 0x7f {
			writeHexByte(byte(r))
			continue
		}
		if level == "Everything" {
			if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
				out.WriteRune(r)
			} else if r < 0x100 {
				writeHexByte(byte(r))
			} else {
				writeUnicode(r)
			}
			continue
		}
		if level == "Special chars" && r > 0x7e {
			writeUnicode(r)
			continue
		}
		out.WriteRune(r)
	}
	return out.String()
}

func utilsMoreExpandAlphabetRange(s string) []string {
	runes := []rune(s)
	var out []string
	for i := 0; i < len(runes); i++ {
		if i < len(runes)-2 && runes[i+1] == '-' && runes[i] != '\\' {
			start, end := int(runes[i]), int(runes[i+2])
			for j := start; j <= end && j <= unicode.MaxRune; j++ {
				out = append(out, string(rune(j)))
			}
			i += 2
		} else if i < len(runes)-2 && runes[i] == '\\' && runes[i+1] == '-' {
			out = append(out, "-")
			i++
		} else {
			out = append(out, string(runes[i]))
		}
	}
	return out
}

var utilsMoreCIChar = regexp.MustCompile(`[a-zA-Z]`)

func utilsMoreFromCIRegex(s string) string {
	re := regexp.MustCompile(`\[[a-zA-Z]{2}\]`)
	return re.ReplaceAllStringFunc(s, func(m string) string {
		chars := []rune(m)
		if unicode.ToUpper(chars[1]) == unicode.ToUpper(chars[2]) {
			return string(chars[1])
		}
		return m
	})
}

func utilsMoreAfterDash(m string) byte {
	i := strings.IndexByte(m, '-')
	if i < 0 || i+1 >= len(m) {
		return 0
	}
	if m[i+1] == '\\' && i+2 < len(m) {
		return m[i+2]
	}
	return m[i+1]
}

func utilsMoreToCIRegex(s string) string {
	// Expand every literal letter to a two-case character class, unless it is
	// part of a range (adjacent to "-").
	runes := []rune(s)
	var pre strings.Builder
	for i, r := range runes {
		prev, next := byte(0), byte(0)
		if i > 0 {
			prev = byte(runes[i-1])
		}
		if i+1 < len(runes) {
			next = byte(runes[i+1])
		}
		if r < 128 && utilsMoreCIChar.MatchString(string(r)) && prev != '-' && next != '-' {
			pre.WriteRune('[')
			pre.WriteRune(unicode.ToLower(r))
			pre.WriteRune(unicode.ToUpper(r))
			pre.WriteRune(']')
		} else {
			pre.WriteRune(r)
		}
	}
	result := pre.String()
	replacements := []struct {
		pattern string
		fn      func(string) string
	}{
		{`[A-Z]-[A-Z]|[a-z]-[a-z]`, func(m string) string {
			return fmt.Sprintf("%c-%c%c-%c", unicode.ToUpper(rune(m[0])), unicode.ToUpper(rune(m[2])),
				unicode.ToLower(rune(m[0])), unicode.ToLower(rune(m[2])))
		}},
		{`[A-Z]-[a-z]`, func(m string) string {
			return fmt.Sprintf("A-%c%s%c-z", unicode.ToUpper(rune(utilsMoreAfterDash(m))), m, unicode.ToLower(rune(m[0])))
		}},
		{`\\?[ -@]-[A-Z]`, func(m string) string {
			return fmt.Sprintf("%sa-%c", m, unicode.ToLower(rune(utilsMoreAfterDash(m))))
		}},
		{`\\?[ -@]-\\?[[-` + "`" + `]`, func(m string) string { return m + "a-z" }},
		{`[A-Z]-\\?[[-` + "`" + `]`, func(m string) string {
			return fmt.Sprintf("%s%c-z", m, unicode.ToLower(rune(m[0])))
		}},
		{`\\?[[-` + "`" + `]-\\?[{-~]`, func(m string) string { return m + "A-Z" }},
		{`[a-z]-\\?[{-~]`, func(m string) string {
			return fmt.Sprintf("%s%c-Z", m, unicode.ToUpper(rune(m[0])))
		}},
		{`\\?[ -@]-[a-z]`, func(m string) string { return string(m[0]) + "-z" }},
		{`\\?[[-` + "`" + `]-[a-z]`, func(m string) string {
			return fmt.Sprintf("A-%c%s", unicode.ToUpper(rune(utilsMoreAfterDash(m))), m)
		}},
	}
	for _, rep := range replacements {
		re, err := regexp.Compile(rep.pattern)
		if err != nil {
			continue
		}
		result = re.ReplaceAllStringFunc(result, rep.fn)
	}
	return result
}

func utilsMoreAllCasings(s string) (string, error) {
	runes := []rune(strings.ToLower(s))
	if len(runes) > 16 {
		return "", fmt.Errorf("input too long for Get All Casings (max 16 characters)")
	}
	total := 1 << len(runes)
	var out strings.Builder
	for i := 0; i < total; i++ {
		if i > 0 {
			out.WriteByte('\n')
		}
		for j, r := range runes {
			if (i>>j)&1 == 1 {
				r = unicode.ToUpper(r)
			}
			out.WriteRune(r)
		}
	}
	return out.String(), nil
}

func utilsMoreLevenshtein(src, dest []rune, insCost, delCost, subCost float64) float64 {
	cur := make([]float64, len(src)+1)
	next := make([]float64, len(src)+1)
	for i := range cur {
		cur[i] = delCost * float64(i)
	}
	for _, dc := range dest {
		next[0] = cur[0] + insCost
		for j, sc := range src {
			best := cur[j+1] + insCost
			if v := next[j] + delCost; v < best {
				best = v
			}
			v := cur[j]
			if sc != dc {
				v += subCost
			}
			if v < best {
				best = v
			}
			next[j+1] = best
		}
		cur, next = next, cur
	}
	return cur[len(src)]
}

func utilsMoreRemoveANSI(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		if s[i] != 0x1b || i+1 >= len(s) || s[i+1] != '[' {
			out.WriteByte(s[i])
			i++
			continue
		}
		j := i + 2
		for j < len(s) && s[j] >= 0x30 && s[j] <= 0x3f {
			j++
		}
		for j < len(s) && s[j] >= 0x20 && s[j] <= 0x2f {
			j++
		}
		if j < len(s) && s[j] >= 0x40 && s[j] <= 0x7e {
			i = j + 1 // skip the whole escape sequence
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func utilsMoreLess(a, b, order string) bool {
	switch order {
	case "Alphabetical (case insensitive)":
		return strings.ToLower(a) < strings.ToLower(b)
	case "IP address":
		ia, ib := net.ParseIP(strings.TrimSpace(a)), net.ParseIP(strings.TrimSpace(b))
		if ia != nil && ib != nil {
			if v4a, v4b := ia.To4(), ib.To4(); v4a != nil && v4b != nil {
				return string(v4a) < string(v4b)
			}
			return string(ia) < string(ib)
		}
		return a < b
	case "Numeric":
		fa, ea := strconv.ParseFloat(strings.TrimSpace(a), 64)
		fb, eb := strconv.ParseFloat(strings.TrimSpace(b), 64)
		if ea == nil && eb == nil {
			return fa < fb
		}
		return a < b
	case "Numeric (hexadecimal)":
		va, ea := strconv.ParseUint(strings.TrimPrefix(strings.TrimSpace(a), "0x"), 16, 64)
		vb, eb := strconv.ParseUint(strings.TrimPrefix(strings.TrimSpace(b), "0x"), 16, 64)
		if ea == nil && eb == nil {
			return va < vb
		}
		return a < b
	case "Length":
		return utilsMoreRuneCount(a) < utilsMoreRuneCount(b)
	default:
		return a < b
	}
}

func utilsMoreRuneCount(s string) int { return len([]rune(s)) }

func utilsMoreEditableDelim(s string) string {
	switch s {
	case "Comma":
		return ","
	case "Space":
		return " "
	case "Line feed":
		return "\n"
	case "CRLF":
		return "\r\n"
	case "Semi-colon":
		return ";"
	case "Colon":
		return ":"
	case "Nothing (separate chars)", "Nothing (join chars)":
		return ""
	default:
		return utilsMoreParseBinaryString(s)
	}
}

func utilsMoreFileTree(input, pathDelim, entryDelim string) string {
	seen := map[string]bool{}
	var lines []string
	paths := strings.Split(input, entryDelim)
	sort.Strings(paths)
	last := ""
	for _, p := range paths {
		if p == last {
			continue
		}
		last = p
		parts := strings.Split(p, pathDelim)
		if len(parts) > 0 && parts[0] == "" {
			parts = parts[1:]
		}
		for j, part := range parts {
			key := strings.Join(parts[:j+1], "/")
			if seen[key] {
				continue
			}
			seen[key] = true
			if j == 0 {
				lines = append(lines, part)
			} else {
				lines = append(lines, strings.Repeat("|   ", j-1)+"|---"+part)
			}
		}
	}
	return strings.Join(lines, "\n")
}
