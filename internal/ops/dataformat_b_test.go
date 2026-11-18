package ops_test

import (
	"encoding/json"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
)

func TestDataFormatBKnownAnswers(t *testing.T) {
	cases := []struct {
		name  string
		input string
		steps []engine.Step
		want  string
	}{
		// Structured formats
		{"AMF Decode", "0401", []engine.Step{
			step("From_Hex", "Auto"), step("AMF_Decode", "AMF3"),
		}, "1"},
		{"AMF Encode", "1", []engine.Step{
			step("AMF_Encode", "AMF3"), step("To_Hex", "Space", float64(0)),
		}, "04 01"},
		{"CBOR Encode", `{"b":2,"a":1}`, []engine.Step{
			step("CBOR_Encode"), step("To_Hex", "Space", float64(0)),
		}, "a2 61 61 01 61 62 02"},
		{"CBOR Decode", "a2616101616202", []engine.Step{
			step("From_Hex", "Auto"), step("CBOR_Decode"),
		}, "{\n    \"a\": 1,\n    \"b\": 2\n}"},
		{"CSV to JSON", "a,b\r\n1,2\r\n", []engine.Step{
			step("CSV_to_JSON"),
		}, "[\n    {\n        \"a\": \"1\",\n        \"b\": \"2\"\n    }\n]"},
		{"JSON to CSV", `[{"a":1,"b":2},{"a":3,"b":4}]`, []engine.Step{
			step("JSON_to_CSV"),
		}, "a,b\r\n1,2\r\n3,4\r\n"},
		{"YAML to JSON", "a: 1\nb:\n  - x\n  - y\n", []engine.Step{
			step("YAML_to_JSON"),
		}, "{\n    \"a\": 1,\n    \"b\": [\n        \"x\",\n        \"y\"\n    ]\n}"},
		{"JSON to YAML", `{"a":1,"b":[true,null]}`, []engine.Step{
			step("JSON_to_YAML"),
		}, "a: 1\nb:\n  - true\n  - null\n"},
		{"To MessagePack", `{"a":1}`, []engine.Step{
			step("To_MessagePack"), step("To_Hex", "Space", float64(0)),
		}, "81 a1 61 01"},
		{"From MessagePack", "81a16101", []engine.Step{
			step("From_Hex", "Auto"), step("From_MessagePack"),
		}, "{\n    \"a\": 1\n}"},
		{"Rison Encode", `{"b":2,"a":[true,null]}`, []engine.Step{
			step("Rison_Encode"),
		}, "(a:!(!t,!n),b:2)"},
		{"Rison Decode", "(a:!(!t,!n),b:2)", []engine.Step{
			step("Rison_Decode"),
		}, "{\n    \"a\": [\n        true,\n        null\n    ],\n    \"b\": 2\n}"},

		// Binary formats
		{"Parse ASN.1 hex string", "300602010902010a", []engine.Step{
			step("Parse_ASN.1_hex_string", float64(0), float64(32)),
		}, "SEQUENCE\n  INTEGER 09\n  INTEGER 0a\n"},
		{"PEM to Hex", "-----BEGIN CERTIFICATE-----\nMAMCAQE=\n-----END CERTIFICATE-----", []engine.Step{
			step("PEM_to_Hex"),
		}, "3003020101"},
		{"Hex to PEM", "3003020101", []engine.Step{
			step("Hex_to_PEM"),
		}, "-----BEGIN CERTIFICATE-----\r\nMAMCAQE=\r\n-----END CERTIFICATE-----\r\n"},
		{"Parse TLV", "010341424302015a", []engine.Step{
			step("From_Hex", "Auto"), step("Parse_TLV", float64(1), float64(1), false),
		}, "[\n    {\n        \"key\": [\n            1\n        ],\n        \"length\": 3,\n        \"value\": [\n            65,\n            66,\n            67\n        ]\n    },\n    {\n        \"key\": [\n            2\n        ],\n        \"length\": 1,\n        \"value\": [\n            90\n        ]\n    }\n]"},
		{"Change IP format", "172.20.23.54", []engine.Step{
			step("Change_IP_format", "Dotted Decimal", "Hex"),
		}, "ac141736"},
		{"Swap endianness", "01020304", []engine.Step{
			step("Swap_endianness", "Hex", float64(2), true),
		}, "02 01 04 03"},

		// Text encodings
		{"Encode text", "café", []engine.Step{
			step("Encode_text", "Windows-1252 Latin (1252)"), step("To_Hex", "Space", float64(0)),
		}, "63 61 66 e9"},
		{"Decode text", "636166e9", []engine.Step{
			step("From_Hex", "Auto"), step("Decode_text", "Windows-1252 Latin (1252)"),
		}, "café"},
		{"EBCDIC encode", "hello", []engine.Step{step("Encode_text", "IBM EBCDIC International (500)"), step("To_Hex", "Space", float64(0))}, "88 85 93 93 96"},
		{"EBCDIC decode", "8885939396", []engine.Step{step("From_Hex", "Auto"), step("Decode_text", "IBM EBCDIC International (500)")}, "hello"},
		{"Unicode compatibility decomposition", "\u00c7\u0043\u0327\u2160", []engine.Step{step("Normalise_Unicode", "NFKD")}, "C\u0327C\u0327I"},
		{"Unicode compatibility composition", "\u00c7\u0043\u0327\u2160", []engine.Step{step("Normalise_Unicode", "NFKC")}, "\u00c7\u00c7I"},
		{"Normalise Unicode", "é", []engine.Step{
			step("Normalise_Unicode", "NFD"),
		}, "e\u0301"},
		{"MIME Decoding", "=?UTF-8?Q?Hello=20=C3=A9?= world", []engine.Step{
			step("MIME_Decoding"),
		}, "Hello é world"},
		{"Caret/M-decode", "Hi^Mthere M-^]", []engine.Step{
			step("Caret/M-decode"), step("To_Hex", "Space", float64(0)),
		}, "48 69 0d 74 68 65 72 65 20 9d"},
		{"Text-Integer Conversion", "ABC", []engine.Step{
			step("Text-Integer_Conversion", "Decimal"),
		}, "4276803"},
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

func TestDataFormatBAvroToJSON(t *testing.T) {
	input := dataformat_bTestAvroOCF(t)
	got, _, _, err := bake(t, input, step("Avro_to_JSON", true))
	if err != nil {
		t.Fatal(err)
	}
	if want := "{\n    \"a\": 1\n}"; got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestDataFormatBTextEncodingBruteForce(t *testing.T) {
	got, _, _, err := bake(t, "A", step("Text_Encoding_Brute_Force", "Encode"))
	if err != nil {
		t.Fatal(err)
	}
	var values map[string]string
	if err := json.Unmarshal([]byte(got), &values); err != nil {
		t.Fatal(err)
	}
	if values["UTF-8 (65001)"] != "A" {
		t.Fatalf("UTF-8 result = %q", values["UTF-8 (65001)"])
	}
	if values["Windows-1252 Latin (1252)"] != "A" {
		t.Fatalf("Windows-1252 result = %q", values["Windows-1252 Latin (1252)"])
	}
	if len(values) != 152 {
		t.Fatalf("got %d charsets, want 152", len(values))
	}
}

func TestDataFormatBShowBase64Offsets(t *testing.T) {
	got, _, _, err := bake(t, "f", step("Show_Base64_offsets", "A-Za-z0-9+/=", true, "Raw"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "Offset 0:") || !strings.Contains(got, "Offset 1:") || !strings.Contains(got, "Offset 2:") {
		t.Fatalf("unexpected output %q", got)
	}
}

// dataformat_bTestAvroOCF builds a one-record Avro Object Container File
// with a null codec and the schema {"a": int}.
func dataformat_bTestAvroOCF(t *testing.T) string {
	t.Helper()
	schema := `{"type":"record","name":"test","fields":[{"name":"a","type":"int"}]}`
	var buf strings.Builder
	buf.WriteString("Obj\x01")
	buf.WriteByte(0x02) // one metadata entry
	buf.WriteByte(0x16) // key length 11
	buf.WriteString("avro.schema")
	buf.Write(dataformat_bTestZigZag(len(schema)))
	buf.WriteString(schema)
	buf.WriteByte(0x00) // end of metadata map
	buf.Write(make([]byte, 16))
	buf.WriteByte(0x02) // one record in the block
	buf.WriteByte(0x02) // one byte of encoded data
	buf.WriteByte(0x02) // field a = 1
	buf.Write(make([]byte, 16))
	return buf.String()
}

func dataformat_bTestZigZag(n int) []byte {
	u := uint64(n) << 1
	if n < 0 {
		u = uint64(-n)<<1 - 1
	}
	var out []byte
	for u >= 0x80 {
		out = append(out, byte(u)|0x80)
		u >>= 7
	}
	return append(out, byte(u))
}
