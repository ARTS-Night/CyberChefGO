package ops_test

import (
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestUtilsMoreKnownAnswers(t *testing.T) {
	cases := []struct {
		id    string
		input string
		args  []any
		want  string
	}{
		// Unit conversions
		{"Convert_area", "1", []any{"Square kilometre (sq km)", "Hectare (ha)"}, "100"},
		{"Convert_data_units", "1", []any{"Bytes (B)", "Bits (b)"}, "8"},
		{"Convert_distance", "1", []any{"Miles (mi)", "Kilometers (km)"}, "1.609344"},
		{"Convert_mass", "1", []any{"Kilogram (kg)", "Gram (g)"}, "1000"},
		{"Convert_speed", "1", []any{"Miles per hour (mph)", "Metres per second (m/s)"}, "0.44704"},

		// Text and language helpers
		{"Count_occurrences", "hello hello", []any{"hello"}, "2"},
		{"Escape_string", "it's", nil, `it\'s`},
		{"Expand_alphabet_range", "a-c", nil, "abc"},
		{"From_Case_Insensitive_Regex", "[Aa]", nil, "A"},
		{"To_Case_Insensitive_Regex", "a", nil, "[aA]"},
		{"Get_All_Casings", "ab", nil, "ab\nAb\naB\nAB"},
		{"Hamming_Distance", "abc\n\nabd", nil, "1"},
		{"Levenshtein_Distance", "kitten\nsitting", nil, "3"},
		{"Pad_lines", "a\nbb", []any{"Start", float64(3), "."}, "...a\n...bb"},
		{"Remove_ANSI_Escape_Codes", "a\x1b[31mb\x1b[0m", nil, "ab"},
		{"Remove_Diacritics", "café", nil, "cafe"},
		{"Sort", "b\na\nc", nil, "a\nb\nc"},
		{"Split", "a,b,c", nil, "a\nb\nc"},
		{"Unicode_Text_Format", "ab", []any{true, false}, "a\u0332b\u0332"},
		{"Wrap", "abcdef", []any{float64(2)}, "ab\ncd\nef"},
		{"File_Tree", "a/b\na/c\nd/e", nil, "a\n|---b\n|---c\nd\n|---e"},

		// Rich output helpers
		{"Diff", "abc\n\naxc", nil, "a<del>b</del><ins>x</ins>c"},
		{"Offset_checker", "abc\n\nabx\n\naby", nil, "<span class='hl5'>ab</span>c\n\n<span class='hl5'>ab</span>x\n\n<span class='hl5'>ab</span>y"},
		{"To_Table", "a,b\n1,2", []any{",", "\\n", false, "Markdown"}, "| a | b |\n| - | - |\n| 1 | 2 |\n"},

		// Byte and parsing helpers
		{"Drop_bytes", "abcdef", []any{float64(2), float64(2), false}, "abef"},
		{"Take_bytes", "abcdef", []any{float64(2), float64(2), false}, "cd"},
		{"Parse_ObjectID_timestamp", "000000000000000000000000", nil, "1970-01-01T00:00:00.000Z"},
		{"Parse_ObjectID_timestamp", "507f1f77bcf86cd799439011", nil, "2012-10-17T21:13:27.000Z"},

		// Date / Time operations with a fixed input
		{"DateTime_Delta", "25/12/2022 14:30:00", []any{"Standard date and time", "DD/MM/YYYY HH:mm:ss", "Add", float64(1), float64(2), float64(30), float64(0)}, "26/12/2022 17:00:00"},
		{"Translate_DateTime_Format", "25/12/2022 14:30:00", []any{"Standard date and time", "DD/MM/YYYY HH:mm:ss", "UTC", "YYYY-MM-DD HH:mm:ss", "UTC"}, "2022-12-25 14:30:00"},
	}
	for _, tc := range cases {
		t.Run(tc.id+"/"+tc.input, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUtilsMoreRemoveDiacritics(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"café", "cafe"},
		{"Crème brûlée", "Creme brulee"},
		{"Český", "Cesky"},
		{"Ǻ", "A"},
		{"Ủ", "U"},
		{"Ἀθῆναι", "Αθηναι"},
		{"Ø", "Ø"},
		{"e\u0301", "e"},
	}
	for _, tc := range cases {
		t.Run(tc.input, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step("Remove_Diacritics"))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestUtilsMoreShuffle(t *testing.T) {
	got, _, _, err := bake(t, "a\nb\nc", step("Shuffle", "Line feed"))
	if err != nil {
		t.Fatal(err)
	}
	parts := strings.Split(got, "\n")
	sort.Strings(parts)
	if strings.Join(parts, "\n") != "a\nb\nc" {
		t.Fatalf("shuffle changed the input set: %q", got)
	}
}

func TestUtilsMoreSleep(t *testing.T) {
	got, _, _, err := bake(t, "unchanged", step("Sleep", float64(0)))
	if err != nil {
		t.Fatal(err)
	}
	if got != "unchanged" {
		t.Fatalf("got %q, want %q", got, "unchanged")
	}
}

func TestUtilsMoreFuzzyMatch(t *testing.T) {
	got, _, _, err := bake(t, "aXb", step("Fuzzy_Match", "ab"))
	if err != nil {
		t.Fatal(err)
	}
	want := `<span class="hl1"><b>a</b>X<b>b</b></span>`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestUtilsMoreParseColourCode(t *testing.T) {
	got, _, _, err := bake(t, "#ff0000", step("Parse_colour_code"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Hex:  #ff0000",
		"RGB:  rgb(255, 0, 0)",
		"HSL:  hsl(0, 100%, 50%)",
		"CMYK: cmyk(0.00, 1.00, 1.00, 0.00)",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestUtilsMoreParseUNIXPermissions(t *testing.T) {
	got, _, _, err := bake(t, "755", step("Parse_UNIX_file_permissions"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Textual representation: -rwxr-xr-x", "Octal representation:   0755"} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestUtilsMoreParseDateTime(t *testing.T) {
	got, _, _, err := bake(t, "25/12/2022 14:30:00", step("Parse_DateTime"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"Date: Sunday 25th December 2022",
		"Time: 14:30:00",
		"Period: PM",
		"Timezone: UTC",
		"UTC offset: +0000",
		"Leap year: false",
		"Days in this month: 31",
		"Day of year: 359",
		"Quarter: 4",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("output missing %q:\n%s", want, got)
		}
	}
}

func TestUtilsMoreGetTime(t *testing.T) {
	got, _, _, err := bake(t, "", step("Get_Time", "Seconds (s)"))
	if err != nil {
		t.Fatal(err)
	}
	secs, err := strconv.ParseInt(got, 10, 64)
	if err != nil {
		t.Fatalf("Get Time returned %q: %v", got, err)
	}
	now := time.Now().Unix()
	if secs < now-2 || secs > now+2 {
		t.Fatalf("Get Time returned %d, want around %d", secs, now)
	}
}
