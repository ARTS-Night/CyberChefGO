package ops_test

import (
	"regexp"
	"strings"
	"testing"
)

func TestOtherExtra(t *testing.T) {
	cases := []struct {
		id, input, want string
		args            []any
	}{
		{"Entropy", "aabb", "1", nil},
		{"Index_of_Coincidence", "aabb", "0.3333333333333333", nil},
		{"Chi_Square", "a", "254.00390625", nil},
		{"Haversine_distance", "0, 0, 0, 0", "0", nil},
		{"HTML_To_Text", "<b>A &amp; B</b>", "A & B", nil},
		{"Extract_dates", "a 2024-01-31 b 01/02/2025", "Total found: 2\n\n2024-01-31\n01/02/2025", []any{true}},
		{"Generate_De_Bruijn_Sequence", "", "00010111", nil},
		{"Pseudo-Random_Integer_Generator", "", "7,7,7", []any{3, 7, 7, "Comma", "Decimal"}},
		{"From_UNIX_Timestamp", "0", "Thu 1 January 1970 00:00:00 UTC", nil},
		{"To_UNIX_Timestamp", "1970-01-01T00:00:00Z", "0 (Thu 1 January 1970 00:00:00 UTC)", nil},
		{"Windows_Filetime_to_UNIX_Timestamp", "116444736000000000", "0", nil},
		{"UNIX_Timestamp_to_Windows_Filetime", "0", "116444736000000000", nil},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, step(tc.id, tc.args...))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}
func TestOtherExtraGenerators(t *testing.T) {
	got, _, _, err := bake(t, "", step("Generate_UUID"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(got) {
		t.Fatalf("invalid UUID %q", got)
	}
	got, _, _, err = bake(t, "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", step("Generate_HOTP", "test", 6, 0))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(got, "Password: 755224") {
		t.Fatalf("invalid HOTP %q", got)
	}
	got, _, _, err = bake(t, "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ", step("Generate_TOTP"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`Password: \d{6}$`).MatchString(got) {
		t.Fatalf("invalid TOTP %q", got)
	}
}
