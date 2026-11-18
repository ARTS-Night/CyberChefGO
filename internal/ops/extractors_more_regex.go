package ops

import (
	"fmt"
	"net"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"cyberchefgo/internal/engine"
)

// extractorsMoreSortMode selects the comparator used by CyberChef's search()
// helper for a particular operation.
type extractorsMoreSortMode int

const (
	extractorsMoreSortNone extractorsMoreSortMode = iota
	extractorsMoreSortCaseInsensitive
	extractorsMoreSortIP
	extractorsMoreSortHex
)

// extractorsMoreFinalize mirrors CyberChef's search(): sort first, then
// unique (keeping the first occurrence), then render with an optional total.
func extractorsMoreFinalize(matches []string, mode extractorsMoreSortMode, unique, displayTotal bool, totalLabel string) []byte {
	if mode != extractorsMoreSortNone {
		sort.SliceStable(matches, func(i, j int) bool {
			switch mode {
			case extractorsMoreSortIP:
				return extractorsMoreIPLess(matches[i], matches[j])
			case extractorsMoreSortHex:
				return extractorsMoreHexLess(matches[i], matches[j])
			default:
				ai, aj := strings.ToLower(matches[i]), strings.ToLower(matches[j])
				return ai < aj
			}
		})
	}
	if unique {
		seen := make(map[string]bool, len(matches))
		out := matches[:0]
		for _, m := range matches {
			if !seen[m] {
				seen[m] = true
				out = append(out, m)
			}
		}
		matches = out
	}
	var b strings.Builder
	if displayTotal {
		fmt.Fprintf(&b, "%s%d\n\n", totalLabel, len(matches))
	}
	b.WriteString(strings.Join(matches, "\n"))
	return []byte(b.String())
}

func extractorsMoreIPLess(a, b string) bool {
	ao, aok := extractorsMoreIPv4Parts(a)
	bo, bok := extractorsMoreIPv4Parts(b)
	if !aok || !bok {
		return strings.ToLower(a) < strings.ToLower(b)
	}
	for i := 0; i < 4; i++ {
		if ao[i] != bo[i] {
			return ao[i] < bo[i]
		}
	}
	return false
}

func extractorsMoreIPv4Parts(s string) ([4]int, bool) {
	var out [4]int
	parts := strings.Split(s, ".")
	if len(parts) != 4 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || n > 255 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// extractorsMoreHexLess implements CyberChef's hexadecimalSort for strings
// such as MAC addresses: split on non-hex runs, compare each part as a
// number, falling back to a case-insensitive string comparison.
func extractorsMoreHexLess(a, b string) bool {
	split := func(s string) []string {
		var out []string
		var cur strings.Builder
		for _, r := range s {
			if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
				cur.WriteRune(r)
			} else if cur.Len() > 0 {
				out = append(out, cur.String())
				cur.Reset()
			}
		}
		if cur.Len() > 0 {
			out = append(out, cur.String())
		}
		return out
	}
	ap, bp := split(a), split(b)
	for i := 0; i < len(ap) && i < len(bp); i++ {
		an, aerr := strconv.ParseUint(ap[i], 16, 64)
		bn, berr := strconv.ParseUint(bp[i], 16, 64)
		if aerr != nil && berr == nil {
			return false
		}
		if aerr == nil && berr != nil {
			return true
		}
		if aerr != nil && berr != nil {
			cmp := strings.ToLower(ap[i]) < strings.ToLower(bp[i])
			if ap[i] != bp[i] {
				return cmp
			}
			continue
		}
		if an != bn {
			return an < bn
		}
	}
	if len(ap) != len(bp) {
		return len(ap) < len(bp)
	}
	return strings.ToLower(a) < strings.ToLower(b)
}

func extractorsMoreCommonArgs(args []any) (displayTotal, sort, unique bool) {
	return engine.ArgBool(args, 0, false), engine.ArgBool(args, 1, false), engine.ArgBool(args, 2, false)
}

// ---------------------------------------------------------------------------
// Strings
// ---------------------------------------------------------------------------

var extractorsMoreASCIIPunctuation = func() map[rune]bool {
	m := make(map[rune]bool)
	for _, r := range `/\:.,_$%' "()<>=![]{}@-` {
		m[r] = true
	}
	return m
}()

func extractorsMoreCharAllowed(r rune, matchType string) bool {
	unicodeMode := strings.HasSuffix(matchType, "(U)")
	switch matchType {
	case "Alphanumeric + punctuation (A)":
		return (r >= 'A' && r <= 'Z') || (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') ||
			r == ' ' || extractorsMoreASCIIPunctuation[r]
	case "Alphanumeric + punctuation (U)":
		return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsPunct(r) ||
			unicode.IsSpace(r) || r == '_' || r == '$' || r == '@' || r == '%' || r == '&'
	case "All printable chars (A)", "Null-terminated strings (A)", "[ASCII]":
		return r >= 0x20 && r <= 0x7e
	default: // "[Unicode]", "All printable chars (U)", "Null-terminated strings (U)"
		_ = unicodeMode
		return unicode.IsLetter(r) || unicode.IsMark(r) || unicode.IsNumber(r) ||
			unicode.IsPunct(r) || unicode.IsSymbol(r) || unicode.IsSpace(r)
	}
}

// extractorsMoreStrings scans the input for runs of characters from the
// requested character set. The "[ASCII]" and "[Unicode]" labels are treated
// as the corresponding "All printable chars" sets; this is the behaviour the
// upstream operation intends for its default option.
func extractorsMoreStrings(data []byte, args []any) ([]byte, error) {
	encoding := engine.ArgString(args, 0, "Single byte")
	minLen := engine.ArgInt(args, 1, 4)
	if minLen < 1 {
		minLen = 1
	}
	matchType := engine.ArgString(args, 2, "[ASCII]")
	displayTotal, sortResults, unique := engine.ArgBool(args, 3, false), engine.ArgBool(args, 4, false), engine.ArgBool(args, 5, false)
	nullTerminated := strings.Contains(matchType, "Null-terminated")

	var matches []string
	switch encoding {
	case "16-bit littleendian", "16-bit bigendian", "All":
		matches = extractorsMoreStringsWide(data, encoding, matchType, minLen, nullTerminated)
	default:
		matches = extractorsMoreStringsSingle(string(data), matchType, minLen, nullTerminated)
	}
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortCaseInsensitive
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreStringsSingle(s string, matchType string, minLen int, nullTerminated bool) []string {
	var matches []string
	var cur []rune
	for pos, r := range s {
		if extractorsMoreCharAllowed(r, matchType) {
			cur = append(cur, r)
			continue
		}
		if len(cur) >= minLen {
			if !nullTerminated || (pos < len(s) && s[pos] == 0) {
				matches = append(matches, string(cur))
			}
		}
		cur = cur[:0]
	}
	if len(cur) >= minLen {
		if !nullTerminated {
			matches = append(matches, string(cur))
		}
	}
	return matches
}

// extractorsMoreStringsWide handles the UTF-16 flavours by matching units of
// one character plus the null byte on either side of it.
func extractorsMoreStringsWide(data []byte, encoding, matchType string, minLen int, nullTerminated bool) []string {
	allowed := func(b byte) bool { return extractorsMoreCharAllowed(rune(b), matchType) }
	unit := func(i int) (int, bool) {
		if i >= len(data) {
			return i, false
		}
		switch encoding {
		case "16-bit littleendian":
			if i+1 < len(data) && allowed(data[i]) && data[i+1] == 0 {
				return i + 2, true
			}
		case "16-bit bigendian":
			if i+1 < len(data) && data[i] == 0 && allowed(data[i+1]) {
				return i + 2, true
			}
		default: // All
			if i+1 < len(data) && data[i] == 0 && allowed(data[i+1]) {
				return i + 2, true
			}
			if i+1 < len(data) && allowed(data[i]) && data[i+1] == 0 {
				return i + 2, true
			}
			if allowed(data[i]) {
				return i + 1, true
			}
		}
		return i, false
	}

	var matches []string
	for i := 0; i < len(data); {
		start, count, end := i, 0, i
		for {
			next, ok := unit(end)
			if !ok {
				break
			}
			count++
			end = next
		}
		if count >= minLen && end > start {
			if !nullTerminated || (end < len(data) && data[end] == 0) {
				matches = append(matches, string(data[start:end]))
			}
		}
		if end <= i {
			i++
		} else {
			i = end
		}
	}
	return matches
}

// ---------------------------------------------------------------------------
// Extract IP addresses
// ---------------------------------------------------------------------------

type extractorsMoreMatch struct {
	pos  int
	text string
}

func extractorsMoreIPAddresses(data []byte, args []any) ([]byte, error) {
	include4 := engine.ArgBool(args, 0, true)
	include6 := engine.ArgBool(args, 1, false)
	removeLocal := engine.ArgBool(args, 2, false)
	displayTotal, sortResults, unique := extractorsMoreCommonArgs(args[3:])

	s := string(data)
	var found []extractorsMoreMatch
	if include4 {
		for _, m := range extractorsMoreScanIPv4(s) {
			if removeLocal && extractorsMoreIsLocalIPv4(m.text) {
				continue
			}
			found = append(found, m)
		}
	}
	if include6 {
		found = append(found, extractorsMoreScanIPv6(s)...)
	}
	sort.SliceStable(found, func(i, j int) bool { return found[i].pos < found[j].pos })
	matches := make([]string, 0, len(found))
	for _, m := range found {
		matches = append(matches, m.text)
	}
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortIP
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreIsLocalIPv4(s string) bool {
	return strings.HasPrefix(s, "10.") || strings.HasPrefix(s, "192.168.") ||
		strings.HasPrefix(s, "127.") || strings.HasPrefix(s, "172.16.") ||
		strings.HasPrefix(s, "172.17.") || strings.HasPrefix(s, "172.18.") ||
		strings.HasPrefix(s, "172.19.") || strings.HasPrefix(s, "172.20.") ||
		strings.HasPrefix(s, "172.21.") || strings.HasPrefix(s, "172.22.") ||
		strings.HasPrefix(s, "172.23.") || strings.HasPrefix(s, "172.24.") ||
		strings.HasPrefix(s, "172.25.") || strings.HasPrefix(s, "172.26.") ||
		strings.HasPrefix(s, "172.27.") || strings.HasPrefix(s, "172.28.") ||
		strings.HasPrefix(s, "172.29.") || strings.HasPrefix(s, "172.30.") ||
		strings.HasPrefix(s, "172.31.")
}

func extractorsMoreScanIPv4(s string) []extractorsMoreMatch {
	var out []extractorsMoreMatch
	isDigit := func(b byte) bool { return b >= '0' && b <= '9' }
	for i := 0; i < len(s); {
		if !isDigit(s[i]) {
			i++
			continue
		}
		start := i
		ok := true
		for k := 0; k < 4; k++ {
			ds := i
			for i < len(s) && isDigit(s[i]) && i-ds < 3 {
				i++
			}
			if i == ds {
				ok = false
				break
			}
			n, err := strconv.Atoi(s[ds:i])
			if err != nil || n > 255 {
				ok = false
				break
			}
			if k < 3 {
				if i >= len(s) || s[i] != '.' {
					ok = false
					break
				}
				i++
			}
		}
		if ok && start > 0 && isDigit(s[start-1]) {
			ok = false
		}
		if ok && i < len(s) && isDigit(s[i]) {
			ok = false
		}
		if ok {
			out = append(out, extractorsMoreMatch{start, s[start:i]})
		}
		// Restart from the character after the first digit so that a longer
		// run of dotted numbers still yields non-overlapping matches.
		next := start + 1
		if ok && i > next {
			next = i
		}
		i = next
	}
	return out
}

func extractorsMoreIsHexOrColon(b byte) bool {
	return (b >= '0' && b <= '9') || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F') || b == ':'
}

func extractorsMoreScanIPv6(s string) []extractorsMoreMatch {
	var out []extractorsMoreMatch
	for i := 0; i < len(s); {
		if !extractorsMoreIsHexOrColon(s[i]) {
			i++
			continue
		}
		start := i
		for i < len(s) && extractorsMoreIsHexOrColon(s[i]) {
			i++
		}
		run := s[start:i]
		best := ""
		for a := 0; a < len(run); a++ {
			for b := a + 2; b <= len(run); b++ {
				cand := run[a:b]
				if !strings.Contains(cand, "::") {
					continue
				}
				ip := net.ParseIP(cand)
				if ip != nil && ip.To4() == nil && len(cand) > len(best) {
					best = cand
				}
			}
		}
		if best != "" {
			// The match starts at the first hex/colon of the chosen candidate.
			idx := strings.Index(run, best)
			out = append(out, extractorsMoreMatch{start + idx, best})
		}
	}
	return out
}

// ---------------------------------------------------------------------------
// Email addresses, MAC addresses, URLs, domains, file paths, hashes
// ---------------------------------------------------------------------------

const (
	extractorsMoreEmailLocal = `[\x{00A0}-\x{D7FF}\x{E000}-\x{FFFF}a-z0-9!#$%&'*+/=?^_` + "`" + `{|}~-]`
	extractorsMoreEmailLabel = `[\x{00A0}-\x{D7FF}\x{E000}-\x{FFFF}a-z0-9](?:[\x{00A0}-\x{D7FF}\x{E000}-\x{FFFF}a-z0-9-]*[\x{00A0}-\x{D7FF}\x{E000}-\x{FFFF}a-z0-9])?`
)

var (
	extractorsMoreEmailRE  = regexp.MustCompile(`(?i)(?:` + extractorsMoreEmailLocal + `+(?:\.` + extractorsMoreEmailLocal + `+)*|"(?:[\x01-\x08\x0b\x0c\x0e-\x1f\x21\x23-\x5b\x5d-\x7f]|\\[\x01-\x09\x0b\x0c\x0e-\x7f])*")@(?:(?:` + extractorsMoreEmailLabel + `\.)+` + extractorsMoreEmailLabel + `|\[(?:(?:25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])\.){3}(?:25[0-5]|2[0-4][0-9]|1[0-9][0-9]|[1-9]?[0-9])\])`)
	extractorsMoreMACRE    = regexp.MustCompile(`(?i)[a-f0-9]{2}(?:[:-][a-f0-9]{2}){5}`)
	extractorsMoreURLRE    = regexp.MustCompile(`(?i)[a-z]+://[-\w]+(?:\.\w[-\w]*)+(?::\d+)?(?:/[^.!,?"<>\[\]{}\s\x7F-\x{FF}]*(?:[.!,?]+[^.!,?"<>\[\]{}\s\x7F-\x{FF}]+)*)?`)
	extractorsMoreDomainRE = regexp.MustCompile(`(?i)\b((?:xn--)?[a-z0-9]+(?:-[a-z0-9]+)*\.)+[a-z]{2,63}\b`)
	extractorsMoreDMARCRE  = regexp.MustCompile(`(?i)\b((?:xn--)?[a-z0-9_]+(?:-[a-z0-9_]+)*\.)+[a-z]{2,63}\b`)
	extractorsMoreWinPath  = regexp.MustCompile(`(?i)[A-Z]:\\(?:[A-Z\d][A-Z\d\- '_()~]{0,61}\\?)*[A-Z\d][A-Z\d\- '_()~]{0,61}(?:\.[A-Z\d]{1,6})?`)
	extractorsMoreUnixPath = regexp.MustCompile(`(?i)(?:/[A-Z\d.][A-Z\d\-.]{0,61})+`)
)

func extractorsMoreRegexMatches(re *regexp.Regexp, s string, filter func(string) bool) []string {
	raw := re.FindAllString(s, -1)
	if filter == nil {
		return raw
	}
	out := raw[:0]
	for _, m := range raw {
		if filter(m) {
			out = append(out, m)
		}
	}
	return out
}

func extractorsMoreEmails(data []byte, args []any) ([]byte, error) {
	displayTotal, sortResults, unique := extractorsMoreCommonArgs(args)
	matches := extractorsMoreRegexMatches(extractorsMoreEmailRE, string(data), nil)
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortCaseInsensitive
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreMACs(data []byte, args []any) ([]byte, error) {
	displayTotal, sortResults, unique := extractorsMoreCommonArgs(args)
	matches := extractorsMoreRegexMatches(extractorsMoreMACRE, string(data), nil)
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortHex
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreURLs(data []byte, args []any) ([]byte, error) {
	displayTotal, sortResults, unique := extractorsMoreCommonArgs(args)
	matches := extractorsMoreRegexMatches(extractorsMoreURLRE, string(data), nil)
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortCaseInsensitive
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreDomains(data []byte, args []any) ([]byte, error) {
	displayTotal, sortResults, unique := extractorsMoreCommonArgs(args)
	dmarc := engine.ArgBool(args, 3, false)
	re := extractorsMoreDomainRE
	if dmarc {
		re = extractorsMoreDMARCRE
	}
	// Enforce the label length cap expressed by CyberChef's lookahead.
	filter := func(m string) bool {
		for _, label := range strings.Split(m, ".") {
			if len(label) > 63 {
				return false
			}
		}
		return true
	}
	matches := extractorsMoreRegexMatches(re, string(data), filter)
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortCaseInsensitive
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreFilePaths(data []byte, args []any) ([]byte, error) {
	includeWin := engine.ArgBool(args, 0, true)
	includeUnix := engine.ArgBool(args, 1, true)
	displayTotal, sortResults, unique := extractorsMoreCommonArgs(args[2:])
	s := string(data)
	var matches []string
	if includeWin {
		matches = append(matches, extractorsMoreRegexMatches(extractorsMoreWinPath, s, nil)...)
	}
	if includeUnix {
		matches = append(matches, extractorsMoreRegexMatches(extractorsMoreUnixPath, s, nil)...)
	}
	// CyberChef runs a single alternation regex, so results follow input order.
	sort.SliceStable(matches, func(i, j int) bool {
		wi, wj := strings.Index(s, matches[i]), strings.Index(s, matches[j])
		return wi < wj
	})
	mode := extractorsMoreSortNone
	if sortResults {
		mode = extractorsMoreSortCaseInsensitive
	}
	return extractorsMoreFinalize(matches, mode, unique, displayTotal, "Total found: "), nil
}

func extractorsMoreHashes(data []byte, args []any) ([]byte, error) {
	length := engine.ArgInt(args, 0, 40)
	all := engine.ArgBool(args, 1, false)
	displayTotal := engine.ArgBool(args, 2, false)
	if length < 1 {
		length = 1
	}
	lengths := []int{length}
	if all {
		lengths = []int{1, 2, 4, 8, 16, 32, 40, 48, 56, 64, 80, 96, 128, 256}
	}
	s := string(data)
	var results []string
	total := 0
	for _, n := range lengths {
		re, err := regexp.Compile(fmt.Sprintf(`(\b|^)[a-f0-9]{%d}(\b|$)`, n))
		if err != nil {
			return nil, err
		}
		found := re.FindAllString(s, -1)
		total += len(found)
		results = append(results, found...)
	}
	var b strings.Builder
	if displayTotal {
		fmt.Fprintf(&b, "Total Results: %d\n\n", total)
	}
	b.WriteString(strings.Join(results, "\n"))
	return []byte(b.String()), nil
}
