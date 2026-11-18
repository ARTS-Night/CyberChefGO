package ops

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math/big"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"cyberchefgo/internal/engine"
)

func otherMoreRegisterOther(reg *engine.Registry) {
	otherMoreAddString(reg, "Analyse UUID", "Other",
		"Extracts the version, timestamp and other metadata from a UUID.",
		[]engine.Ingredient{otherMoreBool("Include Metadata", true)},
		func(b []byte, args []any) (string, error) {
			return otherMoreAnalyseUUID(string(b), engine.ArgBool(args, 0, true))
		})

	// The official operation is a harness for validating ingredient handling;
	// it always returns "Success". Its ingredient schema is reproduced here so
	// official validation recipes can be pasted unchanged.
	validationIngredients := []engine.Ingredient{
		{Name: "Integer Number", Type: "number", Value: 5, Min: otherMoreFloat(5), Max: otherMoreFloat(10)},
		{Name: "Real Number", Type: "number", Value: 1.5, Min: otherMoreFloat(1.5), Max: otherMoreFloat(5.5)},
		{Name: "Non Empty String", Type: "string", Value: "hello"},
		{Name: "Empty Allowed String", Type: "string", Value: ""},
		{Name: "Non Empty Toggle String", Type: "toggleString", Value: map[string]any{"option": "Option A", "string": "test"}, Options: []string{"Option A", "Option B"}},
		otherMoreOption("Option Ingredient", []string{"[Group 1]", "Option 1", "Option 2", "[/Group 1]", "[Group 2]", "Option 3", "[/Group 2]"}, "Option 1"),
		otherMoreOption("Arg Selector Ingredient", []string{"Option 1", "Option 2"}, "Option 1"),
	}
	otherMoreAddString(reg, "Automated Validation Test Op", "Other",
		"Operation used to test automated parameter validation. Always outputs Success.",
		validationIngredients,
		func(_ []byte, _ []any) (string, error) { return "Success", nil })

	otherMoreAddString(reg, "Frequency distribution", "Other",
		"Counts every input byte and returns the distribution and percentages as JSON. The presentation options affect the official HTML view only.",
		[]engine.Ingredient{otherMoreBool("Show 0%s", true), otherMoreBool("Show ASCII", true)},
		func(b []byte, _ []any) (string, error) { return otherMoreFrequency(b) })

	otherMoreAddString(reg, "Generate Lorem Ipsum", "Other",
		"Generates random lorem ipsum placeholder text measured in paragraphs, sentences, words or bytes.",
		[]engine.Ingredient{
			otherMoreNumber("Length", 3),
			otherMoreOption("Length in", []string{"Paragraphs", "Sentences", "Words", "Bytes"}, "Paragraphs"),
		},
		func(_ []byte, args []any) (string, error) {
			return otherMoreLorem(engine.ArgInt(args, 0, 3), engine.ArgString(args, 1, "Paragraphs"))
		})

	otherMoreAddString(reg, "Numberwang", "Other",
		"Based on the popular gameshow by Mitchell and Webb. Remain indoors.",
		nil,
		func(b []byte, _ []any) (string, error) { return otherMoreNumberwang(string(b)), nil })

	otherMoreAddString(reg, "P-list Viewer", "Other",
		"Displays an XML property list in a human readable form. Binary plists are not supported.",
		nil,
		func(b []byte, _ []any) (string, error) { return otherMorePlist(string(b)) })

	otherMoreAddString(reg, "XKCD Random Number", "Other",
		"RFC 1149.5 specifies 4 as the standard IEEE-vetted random number.",
		nil,
		func(_ []byte, _ []any) (string, error) { return "4", nil })
}

func otherMoreFloat(v float64) *float64 { return &v }

// ---------------------------------------------------------------- Analyse UUID

var otherMoreUUIDSeparators = strings.NewReplacer("-", "", " ", "", "{", "", "}", "", "\n", "", "\r", "", "\t", "")

func otherMoreAnalyseUUID(input string, includeMetadata bool) (string, error) {
	s := strings.TrimSpace(input)
	if len(s) >= 9 && strings.EqualFold(s[:9], "urn:uuid:") {
		s = s[9:]
	}
	s = otherMoreUUIDSeparators.Replace(s)
	if len(s) != 32 {
		return "", fmt.Errorf("Invalid UUID")
	}
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 16 {
		return "", fmt.Errorf("Invalid UUID")
	}
	version := int(b[6] >> 4)
	if version < 1 || version > 8 {
		return "", fmt.Errorf("Invalid UUID")
	}
	sections := []string{fmt.Sprintf("Version:\n%d", version)}
	if includeMetadata {
		sections = append(sections, otherMoreUUIDMetadata(version, b))
	}
	n := new(big.Int).SetBytes(b)
	sections = append(sections, fmt.Sprintf("UUID Integer:\n%s", n.String()))
	return otherMoreFormatLines(sections...), nil
}

func otherMoreUUIDMetadata(version int, b []byte) string {
	var fields []string
	switch version {
	case 1, 6:
		var ticks uint64
		if version == 1 {
			timeLow := uint32(b[0])<<24 | uint32(b[1])<<16 | uint32(b[2])<<8 | uint32(b[3])
			timeMid := uint16(b[4])<<8 | uint16(b[5])
			timeHi := uint16(b[6])<<8 | uint16(b[7])
			ticks = uint64(timeHi&0x0fff)<<48 | uint64(timeMid)<<32 | uint64(timeLow)
		} else {
			ticks = uint64(uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3])) << 28
			ticks |= uint64(uint16(b[4])<<8|uint16(b[5])) << 12
			ticks |= uint64(uint16(b[6])<<8 | uint16(b[7])&0x0fff)
		}
		ms := int64((ticks - 122192928000000000) / 10000)
		iso := time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z")
		fields = append(fields,
			fmt.Sprintf("Timestamp:\n%d", ms),
			fmt.Sprintf("Timestamp (ISO):\n%s", iso),
			fmt.Sprintf("Clock:\n%d", (int(b[8]&0x3f)<<8)|int(b[9])),
			fmt.Sprintf("Node:\n%s", strings.ToUpper(otherMoreColonHex(b[10:16]))),
		)
	case 7:
		ms := int64(uint32(b[0])<<24|uint32(b[1])<<16|uint32(b[2])<<8|uint32(b[3]))<<16 |
			int64(uint16(b[4])<<8|uint16(b[5]))
		fields = append(fields,
			fmt.Sprintf("Timestamp:\n%d", ms),
			fmt.Sprintf("Timestamp (ISO):\n%s", time.UnixMilli(ms).UTC().Format("2006-01-02T15:04:05.000Z")),
			fmt.Sprintf("Rand A:\n%d", (int(b[6]&0x0f)<<8)|int(b[7])),
			fmt.Sprintf("Rand B:\n%s", strings.ToUpper(hex.EncodeToString(b[8:16]))),
		)
	default:
		return "No metadata available. Only versions 1, 6, 7 are supported."
	}
	return strings.Join(fields, "\n\n")
}

func otherMoreColonHex(b []byte) string {
	parts := make([]string, 0, len(b))
	for _, v := range b {
		parts = append(parts, fmt.Sprintf("%02x", v))
	}
	return strings.Join(parts, ":")
}

// -------------------------------------------------------- Frequency distribution

type otherMoreFrequencyJSON struct {
	DataLength       int       `json:"dataLength"`
	Percentages      []float64 `json:"percentages"`
	Distribution     []int     `json:"distribution"`
	BytesRepresented int       `json:"bytesRepresented"`
}

func otherMoreFrequency(b []byte) (string, error) {
	if len(b) == 0 {
		return "", fmt.Errorf("No data")
	}
	f := otherMoreFrequencyJSON{
		DataLength:   len(b),
		Percentages:  make([]float64, 256),
		Distribution: make([]int, 256),
	}
	for _, v := range b {
		f.Distribution[v]++
	}
	for i := 0; i < 256; i++ {
		if f.Distribution[i] > 0 {
			f.BytesRepresented++
		}
		f.Percentages[i] = float64(f.Distribution[i]) / float64(len(b)) * 100
	}
	out, err := json.Marshal(f)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// --------------------------------------------------------------- Lorem ipsum

var otherMoreLoremWordsList = strings.Fields(`lorem ipsum dolor sit amet consectetur adipiscing elit sed do eiusmod tempor incididunt ut labore et dolore magna aliqua enim ad minim veniam quis nostrud exercitation ullamco laboris nisi aliquip ex ea commodo consequat duis aute irure in reprehenderit voluptate velit esse cillum eu fugiat nulla pariatur excepteur sint occaecat cupidatat non proident sunt culpa qui officia deserunt mollit anim id est laborum`)

func otherMoreLoremPickWords(n int) []string {
	out := make([]string, 0, n)
	prev := ""
	for len(out) < n {
		w := otherMoreLoremWordsList[otherMoreRandomUint64(uint64(len(otherMoreLoremWordsList)))]
		if w == prev {
			continue
		}
		out = append(out, w)
		prev = w
	}
	out[0] = "Lorem"
	return out
}

func otherMoreLoremSentence(words []string) string {
	if len(words) == 0 {
		return ""
	}
	if len(words) > 2 && otherMoreRandomUint64(100) < 35 {
		p := int(otherMoreRandomUint64(uint64(len(words) - 1)))
		words[p] += ","
	}
	s := strings.Join(words, " ")
	r, size := utf8.DecodeRuneInString(s)
	return strings.ToUpper(string(r)) + s[size:] + "."
}

func otherMoreLoremSentences(n int) []string {
	out := make([]string, 0, n)
	for len(out) < n {
		length := 6 + int(otherMoreRandomUint64(8))
		if length > n-len(out) {
			length = n - len(out)
		}
		out = append(out, otherMoreLoremSentence(otherMoreLoremPickWords(length)))
	}
	return out
}

func otherMoreLoremParagraphs(sentences []string, count int) string {
	var paragraphs []string
	per := 3 + int(otherMoreRandomUint64(4))
	for len(sentences) > 0 {
		n := per
		if n > len(sentences) {
			n = len(sentences)
		}
		paragraphs = append(paragraphs, strings.Join(sentences[:n], " "))
		sentences = sentences[n:]
		if count > 0 && len(paragraphs) == count {
			break
		}
	}
	return strings.Join(paragraphs, "\n\n")
}

func otherMoreLorem(n int, kind string) (string, error) {
	if n < 1 {
		return "", fmt.Errorf("Length must be greater than 0")
	}
	if n > 200000 {
		return "", fmt.Errorf("Length is too large")
	}
	switch kind {
	case "Paragraphs":
		var sentences []string
		for i := 0; i < n; i++ {
			sentences = append(sentences, otherMoreLoremSentences(3+int(otherMoreRandomUint64(5)))...)
		}
		return otherMoreLoremParagraphs(sentences, n), nil
	case "Sentences":
		return otherMoreLoremParagraphs(otherMoreLoremSentences(n), 0), nil
	case "Words":
		words := otherMoreLoremPickWords(n)
		var sentences []string
		for len(words) > 0 {
			length := 6 + int(otherMoreRandomUint64(8))
			if length > len(words) {
				length = len(words)
			}
			sentences = append(sentences, otherMoreLoremSentence(words[:length]))
			words = words[length:]
		}
		return otherMoreLoremParagraphs(sentences, 0), nil
	case "Bytes":
		s := otherMoreLoremParagraphs(otherMoreLoremSentences(n/3+2), 0)
		if len(s) < n {
			s += strings.Repeat(" ", n-len(s))
		}
		return s[:n], nil
	default:
		return "", fmt.Errorf("Invalid length type")
	}
}

// ------------------------------------------------------------------ Numberwang

var otherMoreNumberwangPattern = regexp.MustCompile(`(?i)(f0rty-s1x|shinty-six|filth-hundred and neeb|-?√?\d+(\.\d+)?i?([a-z]?)%?)`)

var otherMoreNumberwangFacts = []string{
	"Numberwang is, contrary to popular belief, a fruit and not a vegetable.",
	"The 6705th digit of pi is Numberwang.",
	"Numberwang was invented on a Sevenday.",
	"680 asteroids have been named after Numberwang.",
	"Biologists recently discovered Numberwang within a strand of human DNA.",
	"In India it is traditional to shout Numberwang instead of checkmate during games of chess.",
	"Numberwang is the official beverage of Canada.",
	"Schrodinger's Numberwang has been confusing dentists for centuries.",
}

func otherMoreNumberwang(input string) string {
	var output string
	if input == "" {
		output = "Let's play Wangernumb!"
	} else if m := otherMoreNumberwangPattern.FindStringSubmatch(input); m != nil {
		if m[3] != "" {
			output = m[0] + "! That's AlphaNumericWang!"
		} else {
			output = m[0] + "! That's Numberwang!"
		}
	} else {
		output = "Sorry, that's not Numberwang. Let's rotate the board!"
	}
	fact := otherMoreNumberwangFacts[otherMoreRandomUint64(uint64(len(otherMoreNumberwangFacts)))]
	return output + "\n\nDid you know: " + fact
}

// ----------------------------------------------------------------- P-list view

type otherMorePlistNode struct {
	kind     string
	text     string
	children []*otherMorePlistNode
}

func otherMorePlistParse(d *xml.Decoder, start xml.StartElement) (*otherMorePlistNode, error) {
	n := &otherMorePlistNode{kind: start.Name.Local}
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.CharData:
			n.text += string(t)
		case xml.StartElement:
			child, err := otherMorePlistParse(d, t)
			if err != nil {
				return nil, err
			}
			n.children = append(n.children, child)
		case xml.EndElement:
			return n, nil
		}
	}
}

func otherMorePlistFormat(n *otherMorePlistNode, depth int) string {
	indent := strings.Repeat("\t", depth)
	text := strings.TrimSpace(n.text)
	switch n.kind {
	case "plist":
		if len(n.children) == 0 {
			return "plist => {}"
		}
		return "plist => {\n" + otherMorePlistChildren(n.children, depth+1) + "\n" + indent + "}"
	case "dict":
		if len(n.children) == 0 {
			return "{}"
		}
		return "{\n" + otherMorePlistDict(n.children, depth+1) + "\n" + indent + "}"
	case "array":
		if len(n.children) == 0 {
			return "[]"
		}
		return "[\n" + otherMorePlistArray(n.children, depth+1) + "\n" + indent + "]"
	case "string":
		return `"` + text + `"`
	default:
		return text
	}
}

func otherMorePlistDict(children []*otherMorePlistNode, depth int) string {
	indent := strings.Repeat("\t", depth)
	var lines []string
	for i := 0; i < len(children); {
		key := strings.TrimSpace(children[i].text)
		if children[i].kind == "key" {
			i++
		}
		if i >= len(children) {
			lines = append(lines, indent+key+" => ")
			break
		}
		lines = append(lines, indent+key+" => "+otherMorePlistFormat(children[i], depth))
		i++
	}
	return strings.Join(lines, "\n")
}

func otherMorePlistArray(children []*otherMorePlistNode, depth int) string {
	indent := strings.Repeat("\t", depth)
	lines := make([]string, 0, len(children))
	for i, child := range children {
		lines = append(lines, fmt.Sprintf("%s%d => %s", indent, i, otherMorePlistFormat(child, depth)))
	}
	return strings.Join(lines, "\n")
}

func otherMorePlistChildren(children []*otherMorePlistNode, depth int) string {
	lines := make([]string, 0, len(children))
	for _, child := range children {
		lines = append(lines, strings.Repeat("\t", depth)+otherMorePlistFormat(child, depth))
	}
	return strings.Join(lines, "\n")
}

func otherMorePlist(input string) (string, error) {
	idx := strings.Index(input, "<plist")
	if idx < 0 {
		return "", fmt.Errorf("invalid plist: no <plist> element found")
	}
	d := xml.NewDecoder(bytes.NewBufferString(input[idx:]))
	var root *otherMorePlistNode
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", fmt.Errorf("invalid plist: %w", err)
		}
		if start, ok := tok.(xml.StartElement); ok && start.Name.Local == "plist" {
			root, err = otherMorePlistParse(d, start)
			if err != nil {
				return "", fmt.Errorf("invalid plist: %w", err)
			}
			break
		}
	}
	if root == nil {
		return "", fmt.Errorf("invalid plist: could not parse <plist> element")
	}
	return otherMorePlistFormat(root, 0), nil
}
