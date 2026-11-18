package ops_test

import (
	"bytes"
	"encoding/binary"
	"strings"
	"testing"

	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

func TestExtractorsMorePatternOperations(t *testing.T) {
	cases := []struct {
		name  string
		input string
		steps []engine.Step
		want  string
	}{
		{"Strings default", "abc\x00hello world\x00xy", []engine.Step{step("Strings")}, "hello world"},
		{"Strings total", "abc\x00def", []engine.Step{step("Strings", "Single byte", float64(3), "[ASCII]", true, false, false)}, "Total found: 2\n\nabc\ndef"},
		{"Strings sort unique", "z\x00a\x00b\x00a", []engine.Step{step("Strings", "Single byte", float64(1), "[ASCII]", false, true, true)}, "a\nb\nz"},
		{"Extract IPv4", "IP 192.168.0.1 and 8.8.8.8 end", []engine.Step{step("Extract_IP_addresses")}, "192.168.0.1\n8.8.8.8"},
		{"Extract IPv4 local removed", "IP 192.168.0.1 and 8.8.8.8 end", []engine.Step{step("Extract_IP_addresses", true, false, true, false, false, false)}, "8.8.8.8"},
		{"Extract IPv6", "addr 2001:db8::1 and 8.8.8.8", []engine.Step{step("Extract_IP_addresses", true, true, false, false, false, false)}, "2001:db8::1\n8.8.8.8"},
		{"Extract emails", "mail bob@example.com and alice@test.org", []engine.Step{step("Extract_email_addresses")}, "bob@example.com\nalice@test.org"},
		{"Extract emails unique", "bob@example.com bob@example.com", []engine.Step{step("Extract_email_addresses", false, false, true)}, "bob@example.com"},
		{"Extract MACs", "mac 00:1A:2B:3C:4D:5E and AA-BB-CC-DD-EE-FF", []engine.Step{step("Extract_MAC_addresses")}, "00:1A:2B:3C:4D:5E\nAA-BB-CC-DD-EE-FF"},
		{"Extract MACs sorted", "AA:BB:CC:DD:EE:FF 00:11:22:33:44:55", []engine.Step{step("Extract_MAC_addresses", false, true, false)}, "00:11:22:33:44:55\nAA:BB:CC:DD:EE:FF"},
		{"Extract URLs", "go https://example.com/path or ftp://files.test.org/a", []engine.Step{step("Extract_URLs")}, "https://example.com/path\nftp://files.test.org/a"},
		{"Extract domains", "www.example.com and test.co.uk", []engine.Step{step("Extract_domains")}, "www.example.com\ntest.co.uk"},
		{"Extract DMARC domains", "_dmarc.example.com", []engine.Step{step("Extract_domains", false, false, false, true)}, "_dmarc.example.com"},
		{"Extract Windows path", `C:\Windows\System32\drivers\etc\hosts`, []engine.Step{step("Extract_file_paths")}, `C:\Windows\System32\drivers\etc\hosts`},
		{"Extract UNIX path", "see /etc/passwd now", []engine.Step{step("Extract_file_paths")}, "/etc/passwd"},
		{"Extract SHA1", "value a9993e364706816aba3e25717850c26c9cd0d89d end", []engine.Step{step("Extract_hashes")}, "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{"Extract hashes total", "de", []engine.Step{step("Extract_hashes", float64(2), false, true)}, "Total Results: 1\n\nde"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, tc.steps...)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractorsMoreQueryOperations(t *testing.T) {
	cases := []struct {
		name  string
		input string
		steps []engine.Step
		want  string
	}{
		{"XPath expression", `<root><a>1</a><a>2</a></root>`, []engine.Step{step("XPath_expression", "//a", `\n`)}, "<a>1</a>\n<a>2</a>"},
		{"XPath delimiter", `<root><a>1</a><a>2</a></root>`, []engine.Step{step("XPath_expression", "//a", "|")}, "<a>1</a>|<a>2</a>"},
		{"JPath expression", `{"store":{"book":[{"title":"A"},{"title":"B"}]}}`, []engine.Step{step("JPath_expression", "$.store.book[*].title", `\n`)}, "\"A\"\n\"B\""},
		{"JPath scalar", `{"a":42}`, []engine.Step{step("JPath_expression", "$.a", `\n`)}, "42"},
		{"Jsonata Query", `{"store":{"book":[{"title":"A"},{"title":"B"}]}}`, []engine.Step{step("Jsonata_Query", "$.store.book[0].title")}, `"A"`},
		{"Jsonata transform", `{"a":1,"b":2}`, []engine.Step{step("Jsonata_Query", "$keys($)")}, `["a","b"]`},
		{"CSS selector", `<html><body><p class="x">Hi</p><p>Bye</p></body></html>`, []engine.Step{step("CSS_selector", "p.x", `\n`)}, `<p class="x">Hi</p>`},
		{"Template", `{"name":"World"}`, []engine.Step{step("Template", "Hello {{name}}!")}, "Hello World!"},
		{"Template each", `{"items":[{"n":"a"},{"n":"b"}]}`, []engine.Step{step("Template", "{{#each items}}{{n}},{{/each}}")}, "a,b,"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _, err := bake(t, tc.input, tc.steps...)
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestExtractorsMoreErrors(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		step  engine.Step
	}{
		{"bad XML", `<root>`, step("XPath_expression", "//a", `\n`)},
		{"bad JSON", `not json`, step("JPath_expression", "$.a", `\n`)},
		{"bad JPath", `{"a":1}`, step("JPath_expression", "$$$", `\n`)},
		{"bad Jsonata", `{"a":1}`, step("Jsonata_Query", "$foo(")},
		{"bad template", `{}`, step("Template", "{{#if}}")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, _, _, err := bake(t, tc.input, tc.step); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}

func TestExtractorsMoreEXIF(t *testing.T) {
	// A minimal little-endian TIFF with a single ASCII Make tag.
	buf := new(bytes.Buffer)
	buf.Write([]byte{'I', 'I', 42, 0})
	_ = binary.Write(buf, binary.LittleEndian, uint32(8)) // IFD0 offset
	_ = binary.Write(buf, binary.LittleEndian, uint16(1)) // one entry
	_ = binary.Write(buf, binary.LittleEndian, uint16(0x010F))
	_ = binary.Write(buf, binary.LittleEndian, uint16(2)) // ASCII
	_ = binary.Write(buf, binary.LittleEndian, uint32(9))
	_ = binary.Write(buf, binary.LittleEndian, uint32(26)) // value offset
	_ = binary.Write(buf, binary.LittleEndian, uint32(0))  // next IFD
	buf.WriteString("TestMake\x00")

	got, _, _, err := bake(t, buf.String(), step("Extract_EXIF"))
	if err != nil {
		t.Fatal(err)
	}
	if want := "Found 1 tags.\n\nMake: TestMake"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	if _, _, _, err := bake(t, "not an image", step("Extract_EXIF")); err == nil {
		t.Fatal("expected an error for non-image input")
	}
	for _, bad := range []string{"II\x2a\x00", "MM\x00\x2a\x00\x00\x00\x08"} {
		if _, _, _, err := bake(t, bad, step("Extract_EXIF")); err == nil {
			t.Fatalf("expected an error for truncated TIFF input %q", bad)
		}
	}
}

func TestExtractorsMoreID3(t *testing.T) {
	// Minimal ID3v2.3 tag with a single TIT2 text frame.
	tagSize := 10 + 4 + 6 + 8
	id3 := []byte("ID3\x03\x00\x00")
	id3 = append(id3, byte(tagSize>>21), byte((tagSize>>14)&0x7f), byte((tagSize>>7)&0x7f), byte(tagSize&0x7f))
	id3 = append(id3, []byte("TIT2")...)
	id3 = append(id3, 0, 0, 0, 8, 0, 0) // syncsafe size 8, flags
	id3 = append(id3, 0)                // UTF-8 encoding byte
	id3 = append(id3, []byte("MyTitle")...)

	got, _, _, err := bake(t, string(id3), step("Extract_ID3"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"Version": "3.0"`, `"Size": "28"`, `"TIT2"`, "Title/songname/content description", `"Data": "MyTitle"`} {
		if !strings.Contains(got, want) {
			t.Fatalf("output %q missing %q", got, want)
		}
	}
	if _, _, _, err := bake(t, "no id3 header here", step("Extract_ID3")); err == nil {
		t.Fatal("expected an error for input without an ID3 header")
	}
	// Truncated input must produce a clear error, never a panic.
	for _, bad := range []string{"ID3", "ID3\x03\x00\x00\x7f\x7f\x7f\x7fTIT", "II\x2a\x00"} {
		if _, _, _, err := bake(t, bad, step("Extract_ID3")); err == nil {
			t.Fatalf("expected an error for truncated ID3 input %q", bad)
		}
	}
}

func TestExtractorsMoreRAKE(t *testing.T) {
	got, _, _, err := bake(t, "Apple banana apple cherry banana", step("RAKE"))
	if err != nil {
		t.Fatal(err)
	}
	want := "Scores: , Keywords: \n25, apple banana apple cherry banana"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	got, _, _, err = bake(t, "The quick brown fox jumps over the lazy dog", step("RAKE"))
	if err != nil || !strings.HasPrefix(got, "Scores: , Keywords: \n") {
		t.Fatalf("RAKE: got %q err %v", got, err)
	}
}

func TestExtractorsMoreRegistration(t *testing.T) {
	names := map[string]bool{
		"Strings": true, "Extract IP addresses": true, "Extract email addresses": true,
		"Extract MAC addresses": true, "Extract URLs": true, "Extract domains": true,
		"Extract file paths": true, "Extract hashes": true, "XPath expression": true,
		"JPath expression": true, "Jsonata Query": true, "CSS selector": true,
		"Extract EXIF": true, "Extract ID3": true, "RAKE": true, "Template": true,
	}
	reg := ops.NewRegistry()
	for _, op := range reg.List() {
		if !names[op.Name] {
			continue
		}
		if !op.Supported || op.Category != "Extractors" || op.ID != catalog.ID(op.Name) {
			t.Errorf("operation %q: supported=%v category=%q id=%q", op.Name, op.Supported, op.Category, op.ID)
		}
		delete(names, op.Name)
	}
	for name := range names {
		t.Errorf("operation %q is not registered", name)
	}
}
