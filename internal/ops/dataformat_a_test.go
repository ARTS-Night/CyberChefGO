package ops_test

import (
	"strings"
	"testing"

	"cyberchefgo/internal/ops"
)

func TestDataFormatARegistered(t *testing.T) {
	ids := []string{
		"To_Base85", "From_Base85", "To_Base92", "From_Base92",
		"To_Bech32", "From_Bech32", "To_Base", "From_Base",
		"To_BCD", "From_BCD", "To_Braille", "From_Braille",
		"To_COBS", "From_COBS", "To_Charcode", "From_Charcode",
		"To_Decimal", "From_Decimal", "To_Float", "From_Float",
		"To_Octal", "From_Octal", "To_Hexdump", "From_Hexdump",
		"To_Hex_Content", "From_Hex_Content", "To_Modhex", "From_Modhex",
		"To_Punycode", "From_Punycode", "To_Quoted_Printable", "From_Quoted_Printable",
		"Escape_Unicode_Characters", "Unescape_Unicode_Characters", "Escape_Smart_Characters",
	}
	reg := ops.NewRegistry()
	for _, id := range ids {
		op, ok := reg.Get(id)
		if !ok || !op.Supported {
			t.Errorf("operation %s is not implemented", id)
		}
	}
	if len(ids) != 35 {
		t.Fatalf("test lists %d operations, want 35", len(ids))
	}
}

func TestDataFormatABases(t *testing.T) {
	got, _, _, err := bake(t, "hello world", step("To_Base85"))
	if err != nil || got != "BOu!rD]j7BEbo7" {
		t.Fatalf("To Base85: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "BOu!rD]j7BEbo7", step("From_Base85"))
	if err != nil || got != "hello world" {
		t.Fatalf("From Base85: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "CyberChefGO", step("To_Base92"), step("From_Base92"))
	if err != nil || got != "CyberChefGO" {
		t.Fatalf("Base92 roundtrip: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "255", step("To_Base", float64(16)))
	if err != nil || got != "ff" {
		t.Fatalf("To Base(16): got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "ff", step("From_Base", float64(16)))
	if err != nil || got != "255" {
		t.Fatalf("From Base(16): got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "123", step("To_BCD"))
	if err != nil || got != "0001 0010 0011" {
		t.Fatalf("To BCD: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "0001 0010 0011", step("From_BCD"))
	if err != nil || got != "123" {
		t.Fatalf("From BCD: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "A", step("To_Modhex", "None", float64(0)))
	if err != nil || got != "fb" {
		t.Fatalf("To Modhex: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, got, step("From_Modhex", "None"))
	if err != nil || got != "A" {
		t.Fatalf("From Modhex: got %q err %v", got, err)
	}
}

func TestDataFormatABech32(t *testing.T) {
	program := "751e76e8199196d454941c45d1b3a323f1433bd6"
	got, _, _, err := bake(t, program, step("To_Bech32", "bc", "Bech32", "Hex", "Bitcoin SegWit", float64(0)))
	want := "bc1qw508d6qejxtdg4y5r3zarvary0c5xw7kv8f3t4"
	if err != nil || got != want {
		t.Fatalf("To Bech32 BIP173 vector: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, want, step("From_Bech32", "Auto-detect", "Hex"))
	if err != nil || got != "00"+program {
		t.Fatalf("From Bech32 BIP173 vector: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "deadbeef", step("To_Bech32", "test", "Bech32m", "Hex", "Generic", float64(0)), step("From_Bech32", "Bech32m", "HRP: Hex"))
	if err != nil || got != "test: deadbeef" {
		t.Fatalf("Bech32m generic roundtrip: got %q err %v", got, err)
	}
}

func TestDataFormatABytes(t *testing.T) {
	got, _, _, err := bake(t, "AB", step("To_Decimal"))
	if err != nil || got != "65 66" {
		t.Fatalf("To Decimal: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "65 66", step("From_Decimal"))
	if err != nil || got != "AB" {
		t.Fatalf("From Decimal: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "AB", step("To_Octal"))
	if err != nil || got != "101 102" {
		t.Fatalf("To Octal: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "101 102", step("From_Octal"))
	if err != nil || got != "AB" {
		t.Fatalf("From Octal: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "abcd", step("To_Float", "Big Endian", "Float (4 bytes)"), step("From_Float", "Big Endian", "Float (4 bytes)"))
	if err != nil || got != "abcd" {
		t.Fatalf("Float roundtrip: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "Hello", step("To_Hexdump"))
	if err != nil || !strings.HasPrefix(got, "00000000  48 65 6c 6c 6f") || !strings.HasSuffix(got, "|Hello|") {
		t.Fatalf("To Hexdump: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, got, step("From_Hexdump"))
	if err != nil || got != "Hello" {
		t.Fatalf("From Hexdump: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "a!b", step("To_Hex_Content"))
	if err != nil || got != "a|21|b" {
		t.Fatalf("To Hex Content: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "a|21|b", step("From_Hex_Content"))
	if err != nil || got != "a!b" {
		t.Fatalf("From Hex Content: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "abc", step("To_COBS"), step("To_Hex", "Space", float64(0)))
	if err != nil || got != "04 61 62 63" {
		t.Fatalf("To COBS: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "CyberChefGO", step("To_COBS"), step("From_COBS"))
	if err != nil || got != "CyberChefGO" {
		t.Fatalf("COBS roundtrip: got %q err %v", got, err)
	}
}

func TestDataFormatACharcodeAndBraille(t *testing.T) {
	got, _, _, err := bake(t, "Aé😀", step("To_Charcode"))
	if err != nil || got != "41 e9 01f600" {
		t.Fatalf("To Charcode: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "41 e9 01f600", step("From_Charcode"))
	// Latin-1-range charcodes stay single bytes, as in CyberChef.
	if err != nil || got != "A\xe9😀" {
		t.Fatalf("From Charcode: got %q err %v", got, err)
	}

	got, _, _, err = bake(t, "A", step("To_Braille"))
	if err != nil || got != "⠁" {
		t.Fatalf("To Braille: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "⠁", step("From_Braille"))
	if err != nil || got != "A" {
		t.Fatalf("From Braille: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "Cat", step("To_Braille"), step("From_Braille"))
	if err != nil || got != "CAT" {
		t.Fatalf("Braille roundtrip: got %q err %v", got, err)
	}
}

func TestDataFormatAPunycode(t *testing.T) {
	got, _, _, err := bake(t, "münchen", step("To_Punycode", false))
	if err != nil || got != "mnchen-3ya" {
		t.Fatalf("To Punycode: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "mnchen-3ya", step("From_Punycode", false))
	if err != nil || got != "münchen" {
		t.Fatalf("From Punycode: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "münchen.de", step("To_Punycode", true))
	if err != nil || got != "xn--mnchen-3ya.de" {
		t.Fatalf("To Punycode IDN: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "xn--mnchen-3ya.de", step("From_Punycode", true))
	if err != nil || got != "münchen.de" {
		t.Fatalf("From Punycode IDN: got %q err %v", got, err)
	}
}

func TestDataFormatAQuotedPrintable(t *testing.T) {
	got, _, _, err := bake(t, "a=b", step("To_Quoted_Printable"))
	if err != nil || got != "a=3Db" {
		t.Fatalf("To Quoted Printable: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "héllo", step("To_Quoted_Printable"))
	if err != nil || got != "h=C3=A9llo" {
		t.Fatalf("To Quoted Printable UTF-8: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "h=C3=A9llo", step("From_Quoted_Printable"))
	if err != nil || got != "héllo" {
		t.Fatalf("From Quoted Printable: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "hello=20world", step("From_Quoted_Printable"))
	if err != nil || got != "hello world" {
		t.Fatalf("From Quoted Printable space: got %q err %v", got, err)
	}
}

func TestDataFormatAUnicodeEscapes(t *testing.T) {
	got, _, _, err := bake(t, "σου", step("Escape_Unicode_Characters"))
	if err != nil || got != `\u03C3\u03BF\u03C5` {
		t.Fatalf("Escape Unicode: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, got, step("Unescape_Unicode_Characters"))
	if err != nil || got != "σου" {
		t.Fatalf("Unescape Unicode: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "A", step("Escape_Unicode_Characters", "%u", true, float64(6), true))
	if err != nil || got != "%u000041" {
		t.Fatalf("Escape Unicode all chars: got %q err %v", got, err)
	}
}

func TestDataFormatASmartChars(t *testing.T) {
	got, _, _, err := bake(t, "“Hello” — world…", step("Escape_Smart_Characters"))
	if err != nil || got != `"Hello" -- world...` {
		t.Fatalf("Escape Smart Characters: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "x☣y", step("Escape_Smart_Characters", "Remove"))
	if err != nil || got != "xy" {
		t.Fatalf("Escape Smart Characters remove: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "x☣y", step("Escape_Smart_Characters", "Replace with '.'"))
	if err != nil || got != "x.y" {
		t.Fatalf("Escape Smart Characters replace: got %q err %v", got, err)
	}
}

func TestDataFormatAReferenceCompatibility(t *testing.T) {
	// To Hexdump pads the hex column to width*3 and never uppercases the
	// optional final length line.
	got, _, _, err := bake(t, "Hello, World!", step("To_Hexdump", float64(16), true, true, false))
	want := "00000000  48 65 6C 6C 6F 2C 20 57 6F 72 6C 64 21" + strings.Repeat(" ", 10) + " |Hello, World!|\n0000000d"
	if err != nil || got != want {
		t.Fatalf("To Hexdump formatting: got %q want %q err %v", got, want, err)
	}

	// From Hexdump must stop at the ASCII preview for non-CyberChef formats.
	for _, tc := range []struct{ in, want string }{
		{"00000000: 6162 6364 65  abcde", "abcde"},
		{"0000  48 65 6c 6c 6f  |Hello|", "Hello"},
		{"0000h: 41 42 43  |ABC|", "ABC"},
	} {
		got, _, _, err = bake(t, tc.in, step("From_Hexdump"))
		if err != nil || got != tc.want {
			t.Errorf("From Hexdump %q: got %q want %q err %v", tc.in, got, tc.want, err)
		}
	}

	// Number#toString uses fixed notation from 1e-6 up to (but not including)
	// 1e21, and a 4-byte float is widened to a JS Number before formatting.
	for _, tc := range []struct{ in, want string }{
		{"100000000000000000000", "100000000000000000000"},
		{"0.000001", "0.000001"},
		{"1e-7", "1e-7"},
		{"1e+21", "1e+21"},
	} {
		got, _, _, err = bake(t, tc.in,
			step("From_Float", "Big Endian", "Double (8 bytes)"),
			step("To_Float", "Big Endian", "Double (8 bytes)"))
		if err != nil || got != tc.want {
			t.Errorf("To Float %q: got %q want %q err %v", tc.in, got, tc.want, err)
		}
	}
	got, _, _, err = bake(t, "3d cc cc cd", step("From_Hex", "Space"), step("To_Float", "Big Endian", "Float (4 bytes)"))
	if err != nil || got != "0.10000000149011612" {
		t.Fatalf("To Float (4-byte widening): got %q err %v", got, err)
	}

	// JSON.stringify does not escape HTML-sensitive characters.
	got, _, _, err = bake(t, "00",
		step("To_Bech32", "a&b", "Bech32", "Hex", "Generic", float64(0)),
		step("From_Bech32", "Auto-detect", "JSON"))
	if err != nil || !strings.Contains(got, `"hrp": "a&b"`) || strings.Contains(got, `\u0026`) {
		t.Fatalf("From Bech32 JSON escaping: got %q err %v", got, err)
	}
}
