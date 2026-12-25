package main

import (
	"strings"
	"testing"
)

// One huge run of text must not reach the layout in one piece.
func TestParseHTMLBoundsBlocks(t *testing.T) {
	long := strings.Repeat("あ<", 20000)
	blocks := parseHTML("<p>" + strings.ReplaceAll(long, "<", "&lt;") + "</p>")
	var all strings.Builder
	for _, b := range blocks {
		if len(b.text) > blockText {
			t.Fatalf("block of %d bytes", len(b.text))
		}
		all.WriteString(b.text)
	}
	if all.String() != long {
		t.Error("text was lost or changed")
	}
	row := parseHTML("<table><tr>" + strings.Repeat("<td>"+long+"</td>", 100) + "</tr></table>")[0]
	if len(row.cells) != rowCells || len(row.cells[0]) > cellText+len("…") {
		t.Errorf("row has %d cells, first of %d bytes", len(row.cells), len(row.cells[0]))
	}
}

// Bytes with no rune start must still be cut, not looped over for ever.
func TestParseHTMLInvalidUTF8(t *testing.T) {
	long := strings.Repeat("\x80", 3*blockText)
	if part := cutText(long, blockText); len(part) == 0 {
		t.Fatal("cutText made no progress")
	}
	parseHTML("<p>" + long + "</p>")
}
