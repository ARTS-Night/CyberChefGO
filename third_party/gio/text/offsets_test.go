package text

import (
	"slices"
	"testing"

	"golang.org/x/image/math/fixed"
)

// Appending paragraph by paragraph must place lines as one pass over all would.
func TestAppendYOffsets(t *testing.T) {
	var doc document
	var all []line
	for i := range 5 {
		var part []line
		for j := range i {
			part = append(part, line{ascent: fixed.I(9 + i), lineHeight: fixed.Int26_6(1000 + 37*(i+j))})
		}
		all = append(all, part...)
		doc.append(document{lines: part})
	}
	calculateYOffsets(all)
	if !slices.EqualFunc(doc.lines, all, func(a, b line) bool { return a.yOffset == b.yOffset }) {
		t.Errorf("offsets differ: %v, %v", doc.lines, all)
	}
}
