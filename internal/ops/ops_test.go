package ops_test

import (
	"context"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

func bake(t *testing.T, input string, steps ...engine.Step) (string, string, *engine.Result, error) {
	t.Helper()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	reg := ops.NewRegistry()
	result, err := engine.Execute(context.Background(), engine.BakeRequest{
		Source: engine.Source{Kind: "text", Text: input},
		Recipe: steps,
	}, reg, temp)
	if err != nil {
		if result != nil {
			result.Cleanup()
		}
		return "", "", result, err
	}
	defer result.Cleanup()
	spooled, err := engine.Spool(context.Background(), result.Stream, temp, engine.DefaultPreview)
	if err != nil {
		return "", "", result, err
	}
	return string(spooled.Preview), "", result, nil
}

func step(id string, args ...any) engine.Step {
	return engine.Step{ID: id, Args: args}
}

func TestEncodingOperations(t *testing.T) {
	cases := []struct {
		name  string
		input string
		steps []engine.Step
		want  string
	}{
		{"To Base64", "hello", []engine.Step{step("To_Base64")}, "aGVsbG8="},
		{"From Base64", "aGVsbG8=", []engine.Step{step("From_Base64")}, "hello"},
		{"Base64 roundtrip", "CyberChefGO", []engine.Step{step("To_Base64"), step("From_Base64")}, "CyberChefGO"},
		{"To Hex", "Hi", []engine.Step{step("To_Hex", "Space", float64(0))}, "48 69"},
		{"From Hex", "48 69", []engine.Step{step("From_Hex", "Auto")}, "Hi"},
		{"To Binary", "Hi", []engine.Step{step("To_Binary", "Space", float64(8))}, "01001000 01101001"},
		{"From Binary", "01001000 01101001", []engine.Step{step("From_Binary", "Space", float64(8))}, "Hi"},
		{"URL Encode", "a b=c&d", []engine.Step{step("URL_Encode", false)}, "a%20b=c&d"},
		{"URL Encode all special chars", "a b=c&d", []engine.Step{step("URL_Encode", true)}, "a%20b%3Dc%26d"},
		{"URL Decode", "a%20b%3Dc%26d", []engine.Step{step("URL_Decode", true)}, "a b=c&d"},
		{"URL Decode plus", "a+b", []engine.Step{step("URL_Decode", true)}, "a b"},
		{"To HTML Entity", `<b>&</b>`, []engine.Step{step("To_HTML_Entity", false, "Named entities")}, "&lt;b&gt;&amp;&lt;/b&gt;"},
		{"From HTML Entity", "&lt;b&gt;&amp;&#65;", []engine.Step{step("From_HTML_Entity")}, "<b>&A"},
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

func TestBase64Alphabets(t *testing.T) {
	alphabets := []string{
		"A-Za-z0-9+/=", "A-Za-z0-9-_", `A-Za-z0-9+\-=`, "./0-9A-Za-z=",
		"A-Za-z0-9_.", "A-Za-z0-9._-", "0-9a-zA-Z+/=", "0-9A-Za-z+/=",
	}
	for _, alphabet := range alphabets {
		t.Run(alphabet, func(t *testing.T) {
			encoded, _, _, err := bake(t, "CyberChefGO", step("To_Base64", alphabet))
			if err != nil {
				t.Fatal(err)
			}
			decoded, _, _, err := bake(t, encoded, step("From_Base64", alphabet, true, false))
			if err != nil {
				t.Fatal(err)
			}
			if decoded != "CyberChefGO" {
				t.Fatalf("roundtrip: got %q (encoded %q)", decoded, encoded)
			}
		})
	}
	// 64-character alphabets have no padding character; official output omits '='.
	got, _, _, err := bake(t, "hello", step("To_Base64", "A-Za-z0-9-_"))
	if err != nil || got != "aGVsbG8" {
		t.Fatalf("URL-safe Base64: got %q err %v", got, err)
	}
}

func TestCryptoOperations(t *testing.T) {
	xorKey := map[string]any{"option": "Hex", "string": "3a"}
	got, _, _, err := bake(t, "Hello", step("XOR", xorKey, "Standard", false), step("XOR", xorKey, "Standard", false))
	if err != nil {
		t.Fatal(err)
	}
	if got != "Hello" {
		t.Fatalf("XOR roundtrip: got %q", got)
	}

	got, _, _, err = bake(t, "The quick brown fox", step("ROT13", true, true, false, float64(13)))
	if err != nil {
		t.Fatal(err)
	}
	if got != "Gur dhvpx oebja sbk" {
		t.Fatalf("ROT13: got %q", got)
	}

	hashes := []struct {
		id   string
		want string
	}{
		{"MD5", "900150983cd24fb0d6963f7d28e17f72"},
		{"SHA1", "a9993e364706816aba3e25717850c26c9cd0d89d"},
		{"SHA256", "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad"},
	}
	for _, h := range hashes {
		got, _, _, err := bake(t, "abc", step(h.id))
		if err != nil {
			t.Fatal(err)
		}
		if got != h.want {
			t.Fatalf("%s: got %q, want %q", h.id, got, h.want)
		}
	}
	got, _, _, err = bake(t, "abc", step("SHA2", "256", float64(64), float64(160)))
	if err != nil || got != hashes[2].want {
		t.Fatalf("SHA2(256): got %q err %v", got, err)
	}
}

func TestCompressionRoundtrip(t *testing.T) {
	input := strings.Repeat("CyberChefGO compression test. ", 1000)
	for _, pair := range [][2]string{{"Gzip", "Gunzip"}, {"Zlib_Deflate", "Zlib_Inflate"}} {
		got, _, _, err := bake(t, input, step(pair[0]), step(pair[1]))
		if err != nil {
			t.Fatalf("%s/%s: %v", pair[0], pair[1], err)
		}
		if got != input {
			t.Fatalf("%s/%s: output mismatch (len %d)", pair[0], pair[1], len(got))
		}
	}
}

func TestTextOperations(t *testing.T) {
	got, _, _, err := bake(t, "cat dog cat", step("Find_/_Replace",
		map[string]any{"option": "Simple string", "string": "cat"}, "bird", true, false, true, false))
	if err != nil || got != "bird dog bird" {
		t.Fatalf("Find/Replace: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "a1 b22 c333", step("Find_/_Replace",
		map[string]any{"option": "Regex", "string": `([a-z])(\d+)`}, "$1X", true, false, true, false))
	if err != nil || got != "aX bX cX" {
		t.Fatalf("Find/Replace regex: got %q err %v", got, err)
	}
	got, _, _, err = bake(t, "IP 192.168.0.1 end", step("Regular_expression", "", `\d+\.\d+\.\d+\.\d+`, true, true, false, false, false, false, "Match list"))
	if err != nil || !strings.Contains(got, "192.168.0.1") {
		t.Fatalf("Regular expression: got %q err %v", got, err)
	}
	pretty, _, _, err := bake(t, `{"b":2,"a":1}`, step("JSON_Beautify", "    ", false, true))
	if err != nil || !strings.Contains(pretty, "\n    \"b\": 2") {
		t.Fatalf("JSON Beautify: got %q err %v", pretty, err)
	}
	min, _, _, err := bake(t, pretty, step("JSON_Minify"))
	if err != nil || min != `{"b":2,"a":1}` {
		t.Fatalf("JSON Minify: got %q err %v", min, err)
	}
}

func TestRecipeControl(t *testing.T) {
	reg := ops.NewRegistry()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()

	_, err = engine.Execute(context.Background(), engine.BakeRequest{
		Source: engine.Source{Kind: "text", Text: "x"},
		Recipe: []engine.Step{{ID: "Fork"}},
	}, reg, temp)
	if err == nil || !strings.Contains(err.Error(), "control flow") {
		t.Fatalf("expected clear control-flow error, got %v", err)
	}

	_, err = engine.Execute(context.Background(), engine.BakeRequest{
		Source: engine.Source{Kind: "text", Text: "x"},
		Recipe: []engine.Step{{ID: "Does_Not_Exist"}},
	}, reg, temp)
	if err == nil || !strings.Contains(err.Error(), "unknown operation") {
		t.Fatalf("expected unknown operation error, got %v", err)
	}

	result, err := engine.Execute(context.Background(), engine.BakeRequest{
		Source: engine.Source{Kind: "text", Text: "hello"},
		Recipe: []engine.Step{
			{ID: "To_Base64", Breakpoint: true},
			step("From_Base64"),
		},
	}, reg, temp)
	if err != nil {
		t.Fatal(err)
	}
	defer result.Cleanup()
	if result.StoppedAt != 0 || result.Executed != 0 {
		t.Fatalf("breakpoint: stoppedAt=%d executed=%d", result.StoppedAt, result.Executed)
	}
}

func TestIngredientChangesTakeEffect(t *testing.T) {
	a, _, _, err := bake(t, "abc", step("ROT13", true, true, false, float64(1)))
	if err != nil {
		t.Fatal(err)
	}
	b, _, _, err := bake(t, "abc", step("ROT13", true, true, false, float64(2)))
	if err != nil {
		t.Fatal(err)
	}
	if a == b || a != "bcd" || b != "cde" {
		t.Fatalf("ingredient change not reflected: %q / %q", a, b)
	}
}
