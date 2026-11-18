package ops

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"cyberchefgo/internal/engine"
)

func otherMoreBake(t *testing.T, input, id string, args ...any) string {
	t.Helper()
	temp, err := engine.NewTempStore()
	if err != nil {
		t.Fatal(err)
	}
	defer temp.RemoveAll()
	result, err := engine.Execute(context.Background(), engine.BakeRequest{
		Source: engine.Source{Kind: "text", Text: input},
		Recipe: []engine.Step{{ID: id, Args: args}},
	}, NewRegistry(), temp)
	if err != nil {
		if result != nil {
			result.Cleanup()
		}
		t.Fatal(err)
	}
	defer result.Cleanup()
	spooled, err := engine.Spool(context.Background(), result.Stream, temp, engine.DefaultPreview)
	if err != nil {
		t.Fatal(err)
	}
	return string(spooled.Preview)
}

func otherMoreMakePNG(t *testing.T, pixels [4]color.NRGBA) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	for i, p := range pixels {
		img.SetNRGBA(i%2, i/2, p)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func otherMoreDecodePNG(t *testing.T, data []byte) [4]color.NRGBA {
	t.Helper()
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	var out [4]color.NRGBA
	for i := range out {
		out[i] = color.NRGBAModel.Convert(img.At(i%2, i/2)).(color.NRGBA)
	}
	return out
}

func TestOtherMoreStringOperations(t *testing.T) {
	uuid, err := otherMoreAnalyseUUID("00000000-0000-1000-8000-000000000000", true)
	if err != nil || !strings.Contains(uuid, "Version:\n1") {
		t.Fatalf("Analyse UUID: %q %v", uuid, err)
	}
	if got := otherMoreBake(t, "", "Automated_Validation_Test_Op"); got != "Success" {
		t.Fatalf("Automated Validation Test Op: %q", got)
	}
	freq, err := otherMoreFrequency([]byte("AAB"))
	if err != nil {
		t.Fatal(err)
	}
	var parsed struct {
		DataLength       int   `json:"dataLength"`
		BytesRepresented int   `json:"bytesRepresented"`
		Distribution     []int `json:"distribution"`
	}
	if err := json.Unmarshal([]byte(freq), &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed.DataLength != 3 || parsed.BytesRepresented != 2 || parsed.Distribution['A'] != 2 || parsed.Distribution['B'] != 1 {
		t.Fatalf("Frequency distribution: %s", freq)
	}
	lorem, err := otherMoreLorem(5, "Words")
	if err != nil || !strings.HasPrefix(lorem, "Lorem ") || !strings.HasSuffix(lorem, ".") {
		t.Fatalf("Generate Lorem Ipsum: %q %v", lorem, err)
	}
	nwang := otherMoreNumberwang("46")
	if !strings.Contains(nwang, "46! That's Numberwang!") {
		t.Fatalf("Numberwang: %q", nwang)
	}
	plist, err := otherMorePlist(`<?xml version="1.0"?><plist><dict><key>Name</key><string>Bob</string></dict></plist>`)
	if err != nil || plist != "plist => {\n\t{\n\t\tName => \"Bob\"\n\t}\n}" {
		t.Fatalf("P-list Viewer: %q %v", plist, err)
	}
	if got := otherMoreBake(t, "", "XKCD_Random_Number"); got != "4" {
		t.Fatalf("XKCD Random Number: %q", got)
	}
}

func TestOtherMoreDisassembly(t *testing.T) {
	cases := []struct {
		id, input string
		args      []any
		want      string
	}{
		{"Disassemble_x86", "90 c3 48 89 e5 31 c0 b8 01 00 00 00 83 ec 08 c3",
			[]any{"64", "Full x86 architecture", float64(16), float64(0), false, false},
			"nop\nret\nmov rbp, rsp\nxor eax, eax\nmov eax, 0x1\nsub esp, 0x8\nret"},
		{"Disassemble_ARM", "01 00 a0 e3 02 00 a0 e1 fe ff ff eb",
			[]any{"ARM (32-bit)", "ARM", "Little Endian", float64(0), false, false},
			"mov r0, #0x1\nmov r0, r2\nbl 0x8"},
		{"Disassemble_ARM", "1f 20 03 d5 c0 03 5f d6",
			[]any{"ARM64 (AArch64)", "ARM", "Little Endian", float64(0), false, false},
			"nop\nret"},
	}
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			got := otherMoreBake(t, tc.input, tc.id, tc.args...)
			if got != tc.want {
				t.Fatalf("got %q want %q", got, tc.want)
			}
		})
	}
}

func TestOtherMoreForensicsOperations(t *testing.T) {
	elf := make([]byte, 64)
	copy(elf, []byte{0x7f, 'E', 'L', 'F', 2, 1, 1, 0})
	elf[16], elf[18], elf[20] = 2, 0x3e, 1
	binary.LittleEndian.PutUint64(elf[24:], 0x1000)
	binary.LittleEndian.PutUint16(elf[52:], 64)
	info, err := otherMoreELFInfo(elf)
	if err != nil || !strings.Contains(info, "64-bit") || !strings.Contains(info, "Entry Point:") || !strings.Contains(info, "0x1000") {
		t.Fatalf("ELF Info: %q %v", info, err)
	}

	pixels := [4]color.NRGBA{
		{R: 255, A: 255}, {R: 0, G: 255, A: 255},
		{B: 255, A: 255}, {R: 0x80, G: 0x40, B: 0x20, A: 255},
	}
	src := otherMoreMakePNG(t, pixels)
	randomized, err := otherMoreRandomizePalette(src, "seed")
	if err != nil {
		t.Fatal(err)
	}
	rp := otherMoreDecodePNG(t, randomized)
	if rp[0] == rp[1] || rp[0] == pixels[0] {
		t.Fatalf("Randomize Colour Palette: %v", rp)
	}
	plane, err := otherMoreViewBitPlane(src, "Red", 7)
	if err != nil {
		t.Fatal(err)
	}
	bp := otherMoreDecodePNG(t, plane)
	if bp[0].R != 0 || bp[1].R != 255 || bp[3].R != 255 {
		t.Fatalf("View Bit Plane: %v", bp)
	}

	jpegData := []byte{0xff, 0xd8, 0xff, 0xe1, 0x00, 0x08, 'E', 'x', 'i', 'f', 0, 0, 0xff, 0xd9}
	if got := otherMoreRemoveEXIF(jpegData); !bytes.Equal(got, []byte{0xff, 0xd8, 0xff, 0xd9}) {
		t.Fatalf("Remove EXIF: %x", got)
	}

	scan := otherMoreScanEmbedded([]byte("xxPK\x03\x04yy"), map[string]bool{"Archives": true})
	if !strings.Contains(scan, "Offset 2 (0x2)") {
		t.Fatalf("Scan for Embedded Files: %s", scan)
	}

	yara, err := otherMoreRunYARA(context.Background(), []byte("say hello now"),
		"rule Test {\n  strings:\n    $a = \"hello\"\n  condition:\n    $a\n}\n", false, false, false, true, false)
	if err != nil || !strings.Contains(yara, `Input matches rule "Test" (1 time)`) {
		t.Fatalf("YARA Rules: %q %v", yara, err)
	}
}
