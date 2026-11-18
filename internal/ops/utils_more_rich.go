package ops

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"cyberchefgo/internal/engine"
)

func utilsMoreRegisterRich(reg *engine.Registry) {
	// Diff
	reg.Register(utilsMoreHTMLOp("Diff", "Diff", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Sample delimiter", "\\n\\n"),
		utilsMoreOption("Diff by", []string{"Character", "Word", "Line", "Sentence", "CSS", "JSON"}),
		utilsMoreBool("Show added", true),
		utilsMoreBool("Show removed", true),
		utilsMoreBool("Show subtraction", false),
		utilsMoreBool("Ignore whitespace", false),
	}, func(b []byte, a []any) (string, error) {
		samples := strings.Split(string(b), utilsMoreParseBinaryString(engine.ArgString(a, 0, "\\n\\n")))
		if len(samples) != 2 {
			return "", fmt.Errorf("incorrect number of samples; check the sample delimiter")
		}
		tokens := utilsMoreDiffTokens(samples[0], samples[1], engine.ArgString(a, 1, "Character"), engine.ArgBool(a, 5, false))
		return utilsMoreRenderDiff(tokens, engine.ArgBool(a, 2, true), engine.ArgBool(a, 3, true), engine.ArgBool(a, 4, false)), nil
	}))

	// Offset checker
	reg.Register(utilsMoreHTMLOp("Offset_checker", "Offset checker", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Sample delimiter", "\\n\\n"),
	}, func(b []byte, a []any) (string, error) {
		delim := utilsMoreParseBinaryString(engine.ArgString(a, 0, "\\n\\n"))
		samples := strings.Split(string(b), delim)
		if len(samples) < 2 {
			return "", fmt.Errorf("not enough samples; check the sample delimiter")
		}
		return utilsMoreRenderOffsets(samples, delim), nil
	}))

	// To table
	reg.Register(utilsMoreHTMLOp("To_Table", "To Table", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Cell delimiters", ","),
		utilsMoreBinaryString("Row delimiters", "\\r\\n"),
		utilsMoreBool("Make first row header", false),
		utilsMoreOption("Format", []string{"ASCII", "HTML", "Markdown"}),
	}, func(b []byte, a []any) (string, error) {
		cellDelims := []rune(utilsMoreParseBinaryString(engine.ArgString(a, 0, ",")))
		rowDelims := []rune(utilsMoreParseBinaryString(engine.ArgString(a, 1, "\\r\\n")))
		table := utilsMoreParseCSV(utilsMoreEscapeHTML(string(b)), cellDelims, rowDelims)
		if len(table) == 0 {
			return "", nil
		}
		format := engine.ArgString(a, 3, "ASCII")
		header := engine.ArgBool(a, 2, false)
		switch format {
		case "HTML":
			return utilsMoreHTMLTable(table, header), nil
		case "Markdown":
			return utilsMoreMarkdownTable(table, header), nil
		default:
			return utilsMoreASCIITable(table, header), nil
		}
	}))

	// Fuzzy match
	reg.Register(utilsMoreHTMLOp("Fuzzy_Match", "Fuzzy Match", "Utils", []engine.Ingredient{
		utilsMoreBinaryString("Search", ""),
		{Name: "Sequential bonus", Type: "number", Value: float64(15)},
		{Name: "Separator bonus", Type: "number", Value: float64(30)},
		{Name: "Camel bonus", Type: "number", Value: float64(30)},
		{Name: "First letter bonus", Type: "number", Value: float64(15)},
		{Name: "Leading letter penalty", Type: "number", Value: float64(-5)},
		{Name: "Max leading letter penalty", Type: "number", Value: float64(-15)},
		{Name: "Unmatched letter penalty", Type: "number", Value: float64(-1)},
	}, func(b []byte, a []any) (string, error) {
		search := utilsMoreParseBinaryString(engine.ArgString(a, 0, ""))
		w := utilsMoreFuzzyWeights{
			sequentialBonus:         utilsMoreArgFloat(a, 1, 15),
			separatorBonus:          utilsMoreArgFloat(a, 2, 30),
			camelBonus:              utilsMoreArgFloat(a, 3, 30),
			firstLetterBonus:        utilsMoreArgFloat(a, 4, 15),
			leadingLetterPenalty:    utilsMoreArgFloat(a, 5, -5),
			maxLeadingLetterPenalty: utilsMoreArgFloat(a, 6, -15),
			unmatchedLetterPenalty:  utilsMoreArgFloat(a, 7, -1),
		}
		return utilsMoreFuzzyRender([]rune(search), []rune(string(b)), w), nil
	}))

	// Parse colour code
	reg.Register(utilsMoreHTMLOp("Parse_colour_code", "Parse colour code", "Utils", nil,
		func(b []byte, _ []any) (string, error) { return utilsMoreParseColour(string(b)), nil }))
}

func utilsMoreArgFloat(a []any, i int, def float64) float64 {
	if i >= len(a) || a[i] == nil {
		return def
	}
	switch v := a[i].(type) {
	case float64:
		return v
	case int:
		return float64(v)
	case string:
		if f, err := strconv.ParseFloat(v, 64); err == nil {
			return f
		}
	}
	return def
}

// ---------------------------------------------------------------------------
// Diff
// ---------------------------------------------------------------------------

type utilsMoreDiffPart struct {
	text string
	kind byte // '=', '+', '-'
}

func utilsMoreDiffTokens(a, b, mode string, ignoreWS bool) []utilsMoreDiffPart {
	const maxTokens = 2000
	ta := utilsMoreTokenize(a, mode, ignoreWS)
	tb := utilsMoreTokenize(b, mode, ignoreWS)
	if len(ta)*len(tb) > maxTokens*maxTokens || len(ta) > maxTokens || len(tb) > maxTokens {
		ta = []string{a}
		tb = []string{b}
	}
	n, m := len(ta), len(tb)
	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, m+1)
	}
	for i := n - 1; i >= 0; i-- {
		for j := m - 1; j >= 0; j-- {
			if ta[i] == tb[j] {
				dp[i][j] = dp[i+1][j+1] + 1
			} else if dp[i+1][j] >= dp[i][j+1] {
				dp[i][j] = dp[i+1][j]
			} else {
				dp[i][j] = dp[i][j+1]
			}
		}
	}
	var parts []utilsMoreDiffPart
	appendPart := func(text string, kind byte) {
		if text == "" {
			return
		}
		if len(parts) > 0 && parts[len(parts)-1].kind == kind {
			parts[len(parts)-1].text += text
		} else {
			parts = append(parts, utilsMoreDiffPart{text, kind})
		}
	}
	i, j := 0, 0
	for i < n && j < m {
		switch {
		case ta[i] == tb[j]:
			appendPart(ta[i], '=')
			i, j = i+1, j+1
		case dp[i+1][j] >= dp[i][j+1]:
			appendPart(ta[i], '-')
			i++
		default:
			appendPart(tb[j], '+')
			j++
		}
	}
	for ; i < n; i++ {
		appendPart(ta[i], '-')
	}
	for ; j < m; j++ {
		appendPart(tb[j], '+')
	}
	return parts
}

func utilsMoreTokenize(s, mode string, ignoreWS bool) []string {
	switch mode {
	case "Word":
		if ignoreWS {
			return strings.Fields(s)
		}
		var out []string
		for _, tok := range regexp.MustCompile(`\S+|\s+`).FindAllString(s, -1) {
			out = append(out, tok)
		}
		return out
	case "Line":
		return utilsMoreSplitKeep(s, "\n")
	case "Sentence":
		var out []string
		var cur []rune
		rs := []rune(s)
		for i, r := range rs {
			cur = append(cur, r)
			if (r == '.' || r == '!' || r == '?') && i+1 < len(rs) && unicode.IsSpace(rs[i+1]) {
				out = append(out, string(cur))
				cur = nil
			}
		}
		if len(cur) > 0 {
			out = append(out, string(cur))
		}
		return out
	default: // Character, CSS, JSON
		if ignoreWS && (mode == "Character") {
			return strings.Fields(s)
		}
		var out []string
		for _, r := range s {
			out = append(out, string(r))
		}
		return out
	}
}

func utilsMoreRenderDiff(parts []utilsMoreDiffPart, showAdded, showRemoved, showSubtraction bool) string {
	var out strings.Builder
	for _, p := range parts {
		switch p.kind {
		case '+':
			if showAdded {
				out.WriteString("<ins>")
				out.WriteString(utilsMoreEscapeHTML(p.text))
				out.WriteString("</ins>")
			}
		case '-':
			if showRemoved {
				out.WriteString("<del>")
				out.WriteString(utilsMoreEscapeHTML(p.text))
				out.WriteString("</del>")
			}
		default:
			if !showSubtraction {
				out.WriteString(utilsMoreEscapeHTML(p.text))
			}
		}
	}
	return out.String()
}

func utilsMoreRenderOffsets(samples []string, delim string) string {
	first := []rune(samples[0])
	sampleRunes := make([][]rune, len(samples))
	for i, s := range samples {
		sampleRunes[i] = []rune(s)
	}
	escapedDelim := utilsMoreEscapeHTML(delim)
	var out []string
	for _, runes := range sampleRunes {
		var b strings.Builder
		inMatch := false
		for i := 0; i < len(first); i++ {
			match := i < len(runes)
			if match {
				for k := 1; k < len(sampleRunes); k++ {
					if i >= len(sampleRunes[k]) || sampleRunes[k][i] != first[i] {
						match = false
						break
					}
				}
			}
			if match && !inMatch {
				b.WriteString("<span class='hl5'>")
				inMatch = true
			} else if !match && inMatch {
				b.WriteString("</span>")
				inMatch = false
			}
			if i < len(runes) {
				b.WriteString(utilsMoreEscapeHTML(string(runes[i])))
			}
		}
		if inMatch {
			b.WriteString("</span>")
		}
		if len(runes) > len(first) {
			b.WriteString(utilsMoreEscapeHTML(string(runes[len(first):])))
		}
		out = append(out, b.String())
	}
	return strings.Join(out, escapedDelim)
}

// ---------------------------------------------------------------------------
// To table
// ---------------------------------------------------------------------------

func utilsMoreParseCSV(data string, cellDelims, rowDelims []rune) [][]string {
	if strings.HasPrefix(data, "\ufeff") {
		data = strings.TrimPrefix(data, "\ufeff")
	}
	runes := []rune(data)
	isCell := func(r rune) bool {
		for _, d := range cellDelims {
			if r == d {
				return true
			}
		}
		return false
	}
	isRow := func(r rune) bool {
		for _, d := range rowDelims {
			if r == d {
				return true
			}
		}
		return false
	}
	var lines [][]string
	var line []string
	var cell strings.Builder
	inString, renderNext := false, false
	for i := 0; i < len(runes); i++ {
		r := runes[i]
		next := rune(0)
		if i+1 < len(runes) {
			next = runes[i+1]
		}
		switch {
		case renderNext:
			cell.WriteRune(r)
			renderNext = false
		case r == '"' && !inString:
			inString = true
		case r == '"' && inString:
			if next == '"' {
				renderNext = true
			} else {
				inString = false
			}
		case !inString && isCell(r):
			line = append(line, cell.String())
			cell.Reset()
		case !inString && isRow(r):
			line = append(line, cell.String())
			cell.Reset()
			lines = append(lines, line)
			line = nil
			if i+1 < len(runes) && isRow(next) && next != r {
				i++
			}
		default:
			cell.WriteRune(r)
		}
	}
	if len(line) > 0 {
		line = append(line, cell.String())
		lines = append(lines, line)
	}
	return lines
}

func utilsMoreLongestCells(table [][]string) []int {
	var longest []int
	for _, row := range table {
		for i, cell := range row {
			if i >= len(longest) {
				longest = append(longest, 0)
			}
			n := len([]rune(cell))
			if n > longest[i] {
				longest[i] = n
			}
		}
	}
	return longest
}

func utilsMorePadCell(cell string, width int) string {
	return cell + strings.Repeat(" ", width-len([]rune(cell)))
}

func utilsMoreASCIITable(table [][]string, header bool) string {
	longest := utilsMoreLongestCells(table)
	border := func() string {
		var b strings.Builder
		b.WriteByte('+')
		for _, w := range longest {
			b.WriteString(strings.Repeat("-", w+2))
			b.WriteByte('+')
		}
		b.WriteByte('\n')
		return b.String()
	}
	rowOut := func(row []string) string {
		var b strings.Builder
		b.WriteByte('|')
		for i, cell := range row {
			b.WriteByte(' ')
			b.WriteString(utilsMorePadCell(cell, longest[i]))
			b.WriteString(" |")
		}
		b.WriteByte('\n')
		return b.String()
	}
	var out strings.Builder
	out.WriteString(border())
	data := table
	if header && len(data) > 0 {
		out.WriteString(rowOut(data[0]))
		out.WriteString(border())
		data = data[1:]
	}
	for _, row := range data {
		out.WriteString(rowOut(row))
	}
	out.WriteString(border())
	return out.String()
}

func utilsMoreHTMLTable(table [][]string, header bool) string {
	var out strings.Builder
	out.WriteString("<table class='table table-hover table-sm table-bordered table-nonfluid'>")
	rowOut := func(row []string, typ string) string {
		var b strings.Builder
		b.WriteString("<tr>")
		for _, cell := range row {
			b.WriteByte('<')
			b.WriteString(typ)
			b.WriteByte('>')
			b.WriteString(cell)
			b.WriteString("</")
			b.WriteString(typ)
			b.WriteByte('>')
		}
		b.WriteString("</tr>")
		return b.String()
	}
	if header && len(table) > 0 {
		out.WriteString("<thead class='thead-light'>")
		out.WriteString(rowOut(table[0], "th"))
		out.WriteString("</thead>")
		table = table[1:]
	}
	out.WriteString("<tbody>")
	for _, row := range table {
		out.WriteString(rowOut(row, "td"))
	}
	out.WriteString("</tbody></table>")
	return out.String()
}

func utilsMoreMarkdownTable(table [][]string, _ bool) string {
	longest := utilsMoreLongestCells(table)
	var out strings.Builder
	rowOut := func(row []string) string {
		var b strings.Builder
		b.WriteByte('|')
		for i, cell := range row {
			b.WriteByte(' ')
			b.WriteString(utilsMorePadCell(cell, longest[i]))
			b.WriteString(" |")
		}
		b.WriteByte('\n')
		return b.String()
	}
	if len(table) > 0 {
		out.WriteString(rowOut(table[0]))
		out.WriteByte('|')
		for _, w := range longest {
			out.WriteByte(' ')
			out.WriteString(strings.Repeat("-", w))
			out.WriteString(" |")
		}
		out.WriteByte('\n')
		table = table[1:]
	}
	for _, row := range table {
		out.WriteString(rowOut(row))
	}
	return out.String()
}

// ---------------------------------------------------------------------------
// Fuzzy match
// ---------------------------------------------------------------------------

type utilsMoreFuzzyWeights struct {
	sequentialBonus         float64
	separatorBonus          float64
	camelBonus              float64
	firstLetterBonus        float64
	leadingLetterPenalty    float64
	maxLeadingLetterPenalty float64
	unmatchedLetterPenalty  float64
}

func utilsMoreFuzzyMatch(pattern, str []rune, pi, si int, srcMatches []int, matches []int, nextMatch, recursion int, w utilsMoreFuzzyWeights) (bool, float64, []int) {
	recursion++
	if recursion >= 10 || pi == len(pattern) || si == len(str) {
		return false, 0, matches
	}
	recursiveMatch := false
	bestRecursive := 0.0
	var bestMatches []int
	firstMatch := true
	const maxMatches = 256
	for pi < len(pattern) && si < len(str) {
		if unicode.ToLower(pattern[pi]) == unicode.ToLower(str[si]) {
			if nextMatch >= maxMatches {
				return false, 0, matches
			}
			if firstMatch && srcMatches != nil {
				matches = append([]int(nil), srcMatches...)
				firstMatch = false
			}
			matched, score, recMatches := utilsMoreFuzzyMatch(pattern, str, pi, si+1, matches, nil, nextMatch, recursion, w)
			if matched {
				if !recursiveMatch || score > bestRecursive {
					bestMatches = append([]int(nil), recMatches...)
					bestRecursive = score
				}
				recursiveMatch = true
			}
			if nextMatch < len(matches) {
				matches[nextMatch] = si
			} else {
				matches = append(matches, si)
			}
			nextMatch++
			pi++
		}
		si++
	}
	matched := pi == len(pattern)
	score := 0.0
	if matched && len(matches) > 0 {
		score = 100
		penalty := w.leadingLetterPenalty * float64(matches[0])
		if penalty < w.maxLeadingLetterPenalty {
			penalty = w.maxLeadingLetterPenalty
		}
		score += penalty
		score += w.unmatchedLetterPenalty * float64(len(str)-nextMatch)
		for i := 0; i < nextMatch && i < len(matches); i++ {
			curr := matches[i]
			if i > 0 && curr == matches[i-1]+1 {
				score += w.sequentialBonus
			}
			if curr > 0 && curr < len(str) {
				neighbor, c := str[curr-1], str[curr]
				if neighbor != unicode.ToUpper(neighbor) && c != unicode.ToLower(c) {
					score += w.camelBonus
				}
				if neighbor == '_' || neighbor == ' ' {
					score += w.separatorBonus
				}
			} else if curr == 0 {
				score += w.firstLetterBonus
			}
		}
	}
	if recursiveMatch && (!matched || bestRecursive > score) {
		return true, bestRecursive, bestMatches
	}
	if matched {
		return true, score, matches[:nextMatch]
	}
	return false, score, matches[:nextMatch]
}

func utilsMoreMatchRanges(matches []int) [][2]int {
	if len(matches) == 0 {
		return nil
	}
	var ranges [][2]int
	start, curr := matches[0], matches[0]
	for _, m := range matches[1:] {
		if m == curr || m == curr+1 {
			curr = m
		} else {
			ranges = append(ranges, [2]int{start, curr - start + 1})
			start, curr = m, m
		}
	}
	ranges = append(ranges, [2]int{start, curr - start + 1})
	return ranges
}

func utilsMoreFuzzyRender(pattern, str []rune, w utilsMoreFuzzyWeights) string {
	if len(pattern) == 0 {
		return "No matches."
	}
	type result struct{ idxs []int }
	var results []result
	start := 0
	for start < len(str) {
		ok, _, idxs := utilsMoreFuzzyMatch(pattern, str, 0, start, nil, nil, 0, 0, w)
		if !ok || len(idxs) == 0 {
			break
		}
		results = append(results, result{append([]int(nil), idxs...)})
		start = idxs[len(idxs)-1] + 1
	}
	if len(results) == 0 {
		return "No matches."
	}
	var out strings.Builder
	pos := 0
	hlClass := "hl1"
	for _, res := range results {
		for i, rg := range utilsMoreMatchRanges(res.idxs) {
			out.WriteString(utilsMoreEscapeHTML(string(str[pos:rg[0]])))
			if i == 0 {
				out.WriteString(`<span class="` + hlClass + `">`)
			}
			pos = rg[0] + rg[1]
			out.WriteString("<b>")
			if pos <= len(str) {
				out.WriteString(utilsMoreEscapeHTML(string(str[rg[0]:pos])))
			}
			out.WriteString("</b>")
		}
		out.WriteString("</span>")
		if hlClass == "hl1" {
			hlClass = "hl2"
		} else {
			hlClass = "hl1"
		}
	}
	if pos < len(str) {
		out.WriteString(utilsMoreEscapeHTML(string(str[pos:])))
	}
	return out.String()
}

// ---------------------------------------------------------------------------
// Parse colour code
// ---------------------------------------------------------------------------

var (
	utilsMoreReHex  = regexp.MustCompile(`#([a-fA-F0-9]{2})([a-fA-F0-9]{2})([a-fA-F0-9]{2})`)
	utilsMoreReRGB  = regexp.MustCompile(`(?i)rgba?\((\d{1,3}(?:\.\d+)?),\s?(\d{1,3}(?:\.\d+)?),\s?(\d{1,3}(?:\.\d+)?)(?:,\s?(\d(?:\.\d+)?))?\)`)
	utilsMoreReHSL  = regexp.MustCompile(`(?i)hsla?\((\d{1,3}(?:\.\d+)?),\s?(\d{1,3}(?:\.\d+)?)%,\s?(\d{1,3}(?:\.\d+)?)%(?:,\s?(\d(?:\.\d+)?))?\)`)
	utilsMoreReCMYK = regexp.MustCompile(`(?i)cmyk\((\d(?:\.\d+)?),\s?(\d(?:\.\d+)?),\s?(\d(?:\.\d+)?),\s?(\d(?:\.\d+)?)\)`)
)

func utilsMoreParseColour(input string) string {
	var r, g, b, a float64 = 0, 0, 0, 1
	if m := utilsMoreReHex.FindStringSubmatch(input); m != nil {
		rv, _ := strconv.ParseInt(m[1], 16, 64)
		gv, _ := strconv.ParseInt(m[2], 16, 64)
		bv, _ := strconv.ParseInt(m[3], 16, 64)
		r, g, b = float64(rv), float64(gv), float64(bv)
	} else if m := utilsMoreReRGB.FindStringSubmatch(input); m != nil {
		r, _ = strconv.ParseFloat(m[1], 64)
		g, _ = strconv.ParseFloat(m[2], 64)
		b, _ = strconv.ParseFloat(m[3], 64)
		if m[4] != "" {
			a, _ = strconv.ParseFloat(m[4], 64)
		}
	} else if m := utilsMoreReHSL.FindStringSubmatch(input); m != nil {
		h, _ := strconv.ParseFloat(m[1], 64)
		s, _ := strconv.ParseFloat(m[2], 64)
		l, _ := strconv.ParseFloat(m[3], 64)
		r, g, b = utilsMoreHSLToRGB(h/360, s/100, l/100)
		if m[4] != "" {
			a, _ = strconv.ParseFloat(m[4], 64)
		}
	} else if m := utilsMoreReCMYK.FindStringSubmatch(input); m != nil {
		c, _ := strconv.ParseFloat(m[1], 64)
		ma, _ := strconv.ParseFloat(m[2], 64)
		y, _ := strconv.ParseFloat(m[3], 64)
		k, _ := strconv.ParseFloat(m[4], 64)
		r = math.Round(255 * (1 - c) * (1 - k))
		g = math.Round(255 * (1 - ma) * (1 - k))
		b = math.Round(255 * (1 - y) * (1 - k))
	}
	hsl := utilsMoreRGBToHSL(r, g, b)
	h := int(math.Round(hsl[0] * 360))
	s := int(math.Round(hsl[1] * 100))
	l := int(math.Round(hsl[2] * 100))
	k := 1 - math.Max(r/255, math.Max(g/255, b/255))
	fixCMYK := func(v float64) string {
		if math.IsNaN(v) {
			return "0.00"
		}
		return strconv.FormatFloat(v, 'f', 2, 64)
	}
	c := fixCMYK((1 - r/255 - k) / (1 - k))
	ma := fixCMYK((1 - g/255 - k) / (1 - k))
	y := fixCMYK((1 - b/255 - k) / (1 - k))
	kk := fixCMYK(k)
	hex := fmt.Sprintf("#%02x%02x%02x", int(math.Round(r)), int(math.Round(g)), int(math.Round(b)))
	rgbStr := "rgb(" + utilsMoreFormatNumber(r) + ", " + utilsMoreFormatNumber(g) + ", " + utilsMoreFormatNumber(b) + ")"
	rgbaStr := "rgba(" + utilsMoreFormatNumber(r) + ", " + utilsMoreFormatNumber(g) + ", " + utilsMoreFormatNumber(b) + ", " + utilsMoreFormatNumber(a) + ")"
	hslStr := fmt.Sprintf("hsl(%d, %d%%, %d%%)", h, s, l)
	hslaStr := fmt.Sprintf("hsla(%d, %d%%, %d%%, %s)", h, s, l, utilsMoreFormatNumber(a))
	cmykStr := "cmyk(" + c + ", " + ma + ", " + y + ", " + kk + ")"
	return `<div id="colorpicker" style="white-space: normal;"></div>
Hex:  ` + hex + `
RGB:  ` + rgbStr + `
RGBA: ` + rgbaStr + `
HSL:  ` + hslStr + `
HSLA: ` + hslaStr + `
CMYK: ` + cmykStr + `
<script>
    $('#colorpicker').colorpicker({
        format: 'rgba',
        color: '` + rgbaStr + `',
        container: true,
        inline: true,
        useAlpha: true
    }).on('colorpickerChange', function(e) {
        var color = e.color.string('rgba');
        window.app.manager.input.setInput(color);
        window.app.manager.input.inputChange(new Event("keyup"));
    });
</script>`
}

func utilsMoreHSLToRGB(h, s, l float64) (float64, float64, float64) {
	if s == 0 {
		return math.Round(l * 255), math.Round(l * 255), math.Round(l * 255)
	}
	hue2rgb := func(p, q, t float64) float64 {
		for t < 0 {
			t++
		}
		for t > 1 {
			t--
		}
		if t < 1.0/6 {
			return p + (q-p)*6*t
		}
		if t < 0.5 {
			return q
		}
		if t < 2.0/3 {
			return p + (q-p)*(2.0/3-t)*6
		}
		return p
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	return math.Round(hue2rgb(p, q, h+1.0/3) * 255), math.Round(hue2rgb(p, q, h) * 255), math.Round(hue2rgb(p, q, h-1.0/3) * 255)
}

func utilsMoreRGBToHSL(r, g, b float64) [3]float64 {
	r, g, b = r/255, g/255, b/255
	max := math.Max(r, math.Max(g, b))
	min := math.Min(r, math.Min(g, b))
	l := (max + min) / 2
	if max == min {
		return [3]float64{0, 0, l}
	}
	d := max - min
	var h, s float64
	if l > 0.5 {
		s = d / (2 - max - min)
	} else {
		s = d / (max + min)
	}
	switch max {
	case r:
		h = (g - b) / d
		if g < b {
			h += 6
		}
	case g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h /= 6
	return [3]float64{h, s, l}
}
