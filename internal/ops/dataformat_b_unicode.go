package ops

// A compact Unicode normalisation implementation covering the Latin, Greek
// and compatibility characters most often seen in CyberChef recipes. The
// tables are written as source data rather than loaded from a dependency.

import (
	"cmp"
	"slices"
)

type dataformat_bDecomp struct {
	from, to string
}

var dataformat_bCanonicalDecomps = []dataformat_bDecomp{
	{"\u00c0", "A\u0300"}, {"\u00c1", "A\u0301"}, {"\u00c2", "A\u0302"},
	{"\u00c3", "A\u0303"}, {"\u00c4", "A\u0308"}, {"\u00c5", "A\u030a"},
	{"\u00c7", "C\u0327"}, {"\u00c8", "E\u0300"}, {"\u00c9", "E\u0301"},
	{"\u00ca", "E\u0302"}, {"\u00cb", "E\u0308"}, {"\u00cc", "I\u0300"},
	{"\u00cd", "I\u0301"}, {"\u00ce", "I\u0302"}, {"\u00cf", "I\u0308"},
	{"\u00d1", "N\u0303"}, {"\u00d2", "O\u0300"}, {"\u00d3", "O\u0301"},
	{"\u00d4", "O\u0302"}, {"\u00d5", "O\u0303"}, {"\u00d6", "O\u0308"},
	{"\u00d9", "U\u0300"}, {"\u00da", "U\u0301"}, {"\u00db", "U\u0302"},
	{"\u00dc", "U\u0308"}, {"\u00dd", "Y\u0301"},
	{"\u00e0", "a\u0300"}, {"\u00e1", "a\u0301"}, {"\u00e2", "a\u0302"},
	{"\u00e3", "a\u0303"}, {"\u00e4", "a\u0308"}, {"\u00e5", "a\u030a"},
	{"\u00e7", "c\u0327"}, {"\u00e8", "e\u0300"}, {"\u00e9", "e\u0301"},
	{"\u00ea", "e\u0302"}, {"\u00eb", "e\u0308"}, {"\u00ec", "i\u0300"},
	{"\u00ed", "i\u0301"}, {"\u00ee", "i\u0302"}, {"\u00ef", "i\u0308"},
	{"\u00f1", "n\u0303"}, {"\u00f2", "o\u0300"}, {"\u00f3", "o\u0301"},
	{"\u00f4", "o\u0302"}, {"\u00f5", "o\u0303"}, {"\u00f6", "o\u0308"},
	{"\u00f9", "u\u0300"}, {"\u00fa", "u\u0301"}, {"\u00fb", "u\u0302"},
	{"\u00fc", "u\u0308"}, {"\u00fd", "y\u0301"}, {"\u00ff", "y\u0308"},

	{"\u0100", "A\u0304"}, {"\u0101", "a\u0304"}, {"\u0102", "A\u0306"},
	{"\u0103", "a\u0306"}, {"\u0104", "A\u0328"}, {"\u0105", "a\u0328"},
	{"\u0106", "C\u0301"}, {"\u0107", "c\u0301"}, {"\u0108", "C\u0302"},
	{"\u0109", "c\u0302"}, {"\u010a", "C\u0307"}, {"\u010b", "c\u0307"},
	{"\u010c", "C\u030c"}, {"\u010d", "c\u030c"}, {"\u010e", "D\u030c"},
	{"\u010f", "d\u030c"}, {"\u0112", "E\u0304"}, {"\u0113", "e\u0304"},
	{"\u0114", "E\u0306"}, {"\u0115", "e\u0306"}, {"\u0116", "E\u0307"},
	{"\u0117", "e\u0307"}, {"\u0118", "E\u0328"}, {"\u0119", "e\u0328"},
	{"\u011a", "E\u030c"}, {"\u011b", "e\u030c"}, {"\u011c", "G\u0302"},
	{"\u011d", "g\u0302"}, {"\u011e", "G\u0306"}, {"\u011f", "g\u0306"},
	{"\u0120", "G\u0307"}, {"\u0121", "g\u0307"}, {"\u0122", "G\u0327"},
	{"\u0123", "g\u0327"}, {"\u0124", "H\u0302"}, {"\u0125", "h\u0302"},
	{"\u0128", "I\u0303"}, {"\u0129", "i\u0303"}, {"\u012a", "I\u0304"},
	{"\u012b", "i\u0304"}, {"\u012c", "I\u0306"}, {"\u012d", "i\u0306"},
	{"\u012e", "I\u0328"}, {"\u012f", "i\u0328"}, {"\u0130", "I\u0307"},
	{"\u0134", "J\u0302"}, {"\u0135", "j\u0302"}, {"\u0136", "K\u0327"},
	{"\u0137", "k\u0327"}, {"\u0139", "L\u0301"}, {"\u013a", "l\u0301"},
	{"\u013b", "L\u0327"}, {"\u013c", "l\u0327"}, {"\u013d", "L\u030c"},
	{"\u013e", "l\u030c"}, {"\u013f", "L\u00b7"}, {"\u0140", "l\u00b7"},
	{"\u0143", "N\u0301"}, {"\u0144", "n\u0301"}, {"\u0145", "N\u0327"},
	{"\u0146", "n\u0327"}, {"\u0147", "N\u030c"}, {"\u0148", "n\u030c"},
	{"\u014c", "O\u0304"}, {"\u014d", "o\u0304"}, {"\u014e", "O\u0306"},
	{"\u014f", "o\u0306"}, {"\u0150", "O\u030b"}, {"\u0151", "o\u030b"},
	{"\u0154", "R\u0301"}, {"\u0155", "r\u0301"}, {"\u0156", "R\u0327"},
	{"\u0157", "r\u0327"}, {"\u0158", "R\u030c"}, {"\u0159", "r\u030c"},
	{"\u015a", "S\u0301"}, {"\u015b", "s\u0301"}, {"\u015c", "S\u0302"},
	{"\u015d", "s\u0302"}, {"\u015e", "S\u0327"}, {"\u015f", "s\u0327"},
	{"\u0160", "S\u030c"}, {"\u0161", "s\u030c"}, {"\u0162", "T\u0327"},
	{"\u0163", "t\u0327"}, {"\u0164", "T\u030c"}, {"\u0165", "t\u030c"},
	{"\u0168", "U\u0303"}, {"\u0169", "u\u0303"}, {"\u016a", "U\u0304"},
	{"\u016b", "u\u0304"}, {"\u016c", "U\u0306"}, {"\u016d", "u\u0306"},
	{"\u016e", "U\u030a"}, {"\u016f", "u\u030a"}, {"\u0170", "U\u030b"},
	{"\u0171", "u\u030b"}, {"\u0172", "U\u0328"}, {"\u0173", "u\u0328"},
	{"\u0174", "W\u0302"}, {"\u0175", "w\u0302"}, {"\u0176", "Y\u0302"},
	{"\u0177", "y\u0302"}, {"\u0178", "Y\u0308"}, {"\u0179", "Z\u0301"},
	{"\u017a", "z\u0301"}, {"\u017b", "Z\u0307"}, {"\u017c", "z\u0307"},
	{"\u017d", "Z\u030c"}, {"\u017e", "z\u030c"},

	{"\u0384", "\u0301"}, {"\u0385", "\u0308\u0301"},
	{"\u0386", "A\u0301"}, {"\u0388", "E\u0301"}, {"\u0389", "E\u0308\u0301"},
	{"\u038a", "I\u0301"}, {"\u038c", "O\u0301"}, {"\u038e", "Y\u0301"},
	{"\u038f", "\u03a9\u0301"}, {"\u0390", "I\u0308\u0301"},
	{"\u03aa", "I\u0308"}, {"\u03ab", "U\u0308"},
	{"\u03ac", "\u03b1\u0301"}, {"\u03ad", "\u03b5\u0301"},
	{"\u03ae", "\u03b7\u0301"}, {"\u03af", "\u03b9\u0301"},
	{"\u03b0", "\u03c5\u0308\u0301"}, {"\u03ca", "\u03b9\u0308"},
	{"\u03cb", "\u03c5\u0308"}, {"\u03cc", "\u03bf\u0301"},
	{"\u03cd", "\u03c5\u0301"}, {"\u03ce", "\u03c9\u0301"},
}

var dataformat_bCompatDecomps = []dataformat_bDecomp{
	{"\u00a0", " "}, {"\u00ad", ""}, {"\u00b2", "2"}, {"\u00b3", "3"},
	{"\u00b9", "1"}, {"\u00bc", "1/4"}, {"\u00bd", "1/2"}, {"\u00be", "3/4"},
	{"\u0132", "IJ"}, {"\u0133", "ij"}, {"\u0149", "\u02bcn"},
	{"\u0152", "OE"}, {"\u0153", "oe"}, {"\u017f", "s"},
	{"\u2070", "0"}, {"\u2074", "4"}, {"\u2075", "5"}, {"\u2076", "6"},
	{"\u2077", "7"}, {"\u2078", "8"}, {"\u2079", "9"},
	{"\u2080", "0"}, {"\u2081", "1"}, {"\u2082", "2"}, {"\u2083", "3"},
	{"\u2084", "4"}, {"\u2085", "5"}, {"\u2086", "6"}, {"\u2087", "7"},
	{"\u2088", "8"}, {"\u2089", "9"},
	{"\u2126", "\u03a9"}, {"\u212a", "K"}, {"\u212b", "\u00c5"},
	{"\u2160", "I"},
	{"\u2460", "1"}, {"\u2461", "2"}, {"\u2462", "3"}, {"\u2463", "4"},
	{"\u2464", "5"}, {"\u2465", "6"}, {"\u2466", "7"}, {"\u2467", "8"},
	{"\u2468", "9"}, {"\u2469", "10"},
	{"\ufb00", "ff"}, {"\ufb01", "fi"}, {"\ufb02", "fl"},
	{"\ufb03", "ffi"}, {"\ufb04", "ffl"}, {"\ufb05", "st"}, {"\ufb06", "st"},
}

func dataformat_bNormalise(s string, form string) string {
	compat := form == "NFKD" || form == "NFKC"
	compose := form == "NFC" || form == "NFKC"
	var b []rune
	for _, r := range s {
		b = dataformat_bAppendDecomp(b, r, compat)
	}
	// Canonical ordering: sort each run of combining marks by class, keeping the
	// order within a class.
	for start := 0; start < len(b); {
		end := start
		for end < len(b) && dataformat_bCombiningClass(b[end]) != 0 {
			end++
		}
		slices.SortStableFunc(b[start:end], func(x, y rune) int {
			return cmp.Compare(dataformat_bCombiningClass(x), dataformat_bCombiningClass(y))
		})
		start = end + 1
	}
	if !compose {
		return string(b)
	}
	out := make([]rune, 0, len(b))
	for _, r := range b {
		if len(out) > 0 {
			if composed, ok := dataformat_bCompose(out[len(out)-1], r); ok {
				out[len(out)-1] = composed
				continue
			}
		}
		out = append(out, r)
	}
	return string(out)
}

// Looked up per input character, so the tables are indexed once.
var dataformat_bCanonicalByRune = dataformat_bIndex(dataformat_bCanonicalDecomps)
var dataformat_bCompatByRune = dataformat_bIndex(dataformat_bCompatDecomps)

func dataformat_bIndex(list []dataformat_bDecomp) map[rune]string {
	m := make(map[rune]string, len(list))
	for _, d := range list {
		r := []rune(d.from)[0]
		if _, ok := m[r]; !ok {
			m[r] = d.to
		}
	}
	return m
}

func dataformat_bAppendDecomp(out []rune, r rune, compat bool) []rune {
	if compat {
		if to, ok := dataformat_bCompatByRune[r]; ok {
			for _, nr := range to {
				out = dataformat_bAppendDecomp(out, nr, true)
			}
			return out
		}
		if r >= 0xff01 && r <= 0xff5e {
			return append(out, r-0xfee0)
		}
	}
	if to, ok := dataformat_bCanonicalByRune[r]; ok {
		for _, nr := range to {
			out = dataformat_bAppendDecomp(out, nr, false)
		}
		return out
	}
	return append(out, r)
}

func dataformat_bCombiningClass(r rune) int {
	switch {
	case r == 0x0327 || r == 0x0328:
		return 202
	case r >= 0x0316 && r <= 0x0319:
		return 220
	case r >= 0x0300 && r <= 0x036f:
		return 230
	}
	return 0
}

var dataformat_bComposition = func() map[[2]rune]rune {
	m := map[[2]rune]rune{}
	for _, d := range dataformat_bCanonicalDecomps {
		rs := []rune(d.to)
		if len(rs) == 2 {
			m[[2]rune{rs[0], rs[1]}] = []rune(d.from)[0]
		}
	}
	return m
}()

func dataformat_bCompose(a, b rune) (rune, bool) {
	v, ok := dataformat_bComposition[[2]rune{a, b}]
	return v, ok
}
