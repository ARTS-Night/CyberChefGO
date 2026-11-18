package ops_test

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"reflect"
	"strings"
	"testing"
	"unicode/utf16"

	"cyberchefgo/internal/engine"
	"cyberchefgo/internal/ops"
)

func cmHexDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("invalid hex %q: %v", s, err)
	}
	return b
}

// cmUnitsString turns a hex string of UTF-16 code units into the UTF-8/WTF-8
// byte string that the LZString operations consume and produce.
func cmUnitsString(t *testing.T, s string) string {
	t.Helper()
	b := cmHexDecode(t, s)
	if len(b)%2 != 0 {
		t.Fatalf("odd number of bytes in code-unit hex %q", s)
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = binary.BigEndian.Uint16(b[i*2:])
	}
	var out strings.Builder
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
			out.WriteRune(utf16.DecodeRune(rune(u), rune(units[i+1])))
			i++
			continue
		}
		switch {
		case u < 0x80:
			out.WriteByte(byte(u))
		case u < 0x800:
			out.WriteByte(byte(0xC0 | u>>6))
			out.WriteByte(byte(0x80 | u&0x3F))
		default:
			out.WriteByte(byte(0xE0 | u>>12))
			out.WriteByte(byte(0x80 | (u>>6)&0x3F))
			out.WriteByte(byte(0x80 | u&0x3F))
		}
	}
	return out.String()
}

func cmBakeHex(t *testing.T, hexInput string, steps ...engine.Step) string {
	t.Helper()
	all := append([]engine.Step{step("From_Hex", "None")}, steps...)
	got, _, _, err := bake(t, hexInput, all...)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func cmCompressHex(t *testing.T, input, id string, args ...any) string {
	t.Helper()
	got, _, _, err := bake(t, input, step(id, args...), step("To_Hex", "None", float64(0)))
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func TestCompressionMoreRegisteredSchemas(t *testing.T) {
	reg := ops.NewRegistry()
	formats := []string{"default", "UTF16", "Base64"}
	want := map[string]struct {
		name        string
		ingredients []engine.Ingredient
	}{
		"Bzip2_Compress": {"Bzip2 Compress", []engine.Ingredient{
			{Name: "Block size (100s of kb)", Type: "number", Value: float64(9)},
			{Name: "Work factor", Type: "number", Value: float64(30)},
		}},
		"LZ4_Compress":   {"LZ4 Compress", []engine.Ingredient{}},
		"LZ4_Decompress": {"LZ4 Decompress", []engine.Ingredient{}},
		"LZMA_Compress": {"LZMA Compress", []engine.Ingredient{
			{Name: "Compression Mode", Type: "option", Value: "7", Options: []string{"1", "2", "3", "4", "5", "6", "7", "8", "9"}},
		}},
		"LZMA_Decompress":  {"LZMA Decompress", []engine.Ingredient{}},
		"LZNT1_Decompress": {"LZNT1 Decompress", []engine.Ingredient{}},
		"LZString_Compress": {"LZString Compress", []engine.Ingredient{
			{Name: "Compression Format", Type: "option", Value: "default", Options: formats},
		}},
		"LZString_Decompress": {"LZString Decompress", []engine.Ingredient{
			{Name: "Compression Format", Type: "option", Value: "default", Options: formats},
		}},
		"Untar":             {"Untar", []engine.Ingredient{}},
		"Unzip":             {"Unzip", []engine.Ingredient{{Name: "Password", Type: "binaryString", Value: ""}, {Name: "Verify result", Type: "boolean", Value: false}}},
		"XPRESS_Decompress": {"XPRESS Decompress", []engine.Ingredient{}},
		"XPRESS_LZ77+Huffman_Decompress": {"XPRESS LZ77+Huffman Decompress", []engine.Ingredient{
			{Name: "Decompressed size", Type: "number", Value: float64(4096)},
		}},
	}
	for id, expected := range want {
		t.Run(id, func(t *testing.T) {
			op, ok := reg.Get(id)
			if !ok {
				t.Fatalf("operation %s is not registered", id)
			}
			if !op.Supported || op.Name != expected.name || op.Category != "Compression" {
				t.Fatalf("unexpected operation: supported=%v name=%q category=%q", op.Supported, op.Name, op.Category)
			}
			if len(op.Ingredients) != len(expected.ingredients) {
				t.Fatalf("got %d ingredients, want %d", len(op.Ingredients), len(expected.ingredients))
			}
			for i, got := range op.Ingredients {
				wantIngredient := expected.ingredients[i]
				if got.Name != wantIngredient.Name || got.Type != wantIngredient.Type ||
					!reflect.DeepEqual(got.Value, wantIngredient.Value) ||
					!reflect.DeepEqual(got.Options, wantIngredient.Options) {
					t.Fatalf("ingredient %d: got %+v, want %+v", i, got, wantIngredient)
				}
			}
		})
	}
}

func TestCompressionMoreKnownAnswers(t *testing.T) {
	t.Run("Bzip2 Compress", func(t *testing.T) {
		want := "425a68393141592653598e9a77060000019580600400400604908020002228f353c0400c34208b7d90ca2ee48a70a1211d34ee0c"
		if got := cmCompressHex(t, "Hello, world!", "Bzip2_Compress"); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	})
	t.Run("Bzip2 Decompress official vector", func(t *testing.T) {
		official := "425a68393141592653598e9a7706000001958060040040060490802000220346210030b041e4b21f3f1772453850908e9a7706"
		got := cmBakeHex(t, official, step("Bzip2_Decompress"))
		if got != "Hello, world!" {
			t.Fatalf("got %q, want %q", got, "Hello, world!")
		}
	})
	t.Run("LZMA Compress", func(t *testing.T) {
		want := "5d00008000ffffffffffffffff00241949986f16028ce8e65bb147c6ceb763ffff3cac0000"
		if got := cmCompressHex(t, "Hello, world!", "LZMA_Compress"); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
		want = "5d00008000ffffffffffffffff002a1a08a2032566f14b78c5a205ff2ee6d9d2201aad34f8e21de84136fadc0669baa7fbdac4ef87e950a2a0eb4415ffffc5e70000"
		if got := cmCompressHex(t, "The quick brown fox jumps over the lazy dog", "LZMA_Compress"); got != want {
			t.Fatalf("got  %s\nwant %s", got, want)
		}
	})

	ldr := []struct {
		name string
		id   string
		hex  string
		want string
	}{
		{"LZNT1 stored", "LZNT1_Decompress", "040048656c6c6f0000", "Hello"},
		{"LZNT1 compressed", "LZNT1_Decompress", "0380024100000000", "AAAA"},
		{"XPRESS literals", "XPRESS_Decompress", "ffffff0748656c6c6f", "Hello"},
		{"XPRESS match", "XPRESS_Decompress", "ffffff7f410000", "AAAA"},
	}
	for _, tc := range ldr {
		t.Run(tc.name, func(t *testing.T) {
			if got := cmBakeHex(t, tc.hex, step(tc.id)); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}

	t.Run("XPRESS LZ77+Huffman", func(t *testing.T) {
		hexInput := strings.Repeat("99", 256) + "1924864d7cc30000"
		got := cmBakeHex(t, hexInput, step("XPRESS_LZ77+Huffman_Decompress", float64(5)))
		if got != "Hello" {
			t.Fatalf("got %q, want %q", got, "Hello")
		}
	})

	lzStrings := []struct {
		name     string
		format   string
		input    string
		units    string
		rawBytes bool
	}{
		{"default Hello", "default", "Hello world!", "0485303660f60040ee90273004c08440", false},
		{"default a", "default", "a", "2190", false},
		{"default CyberChefGO", "default", "CyberChefGO", "3084f0460a604ec016103303881e4800", false},
		{"UTF16 Hello", "UTF16", "Hello world!", "02624c2d4c3e6024079440bc602940a420200020", false},
		{"UTF16 a", "UTF16", "a", "10e80020", false},
		{"Base64 Hello", "Base64", "Hello world!", "424955774e6d4432414544756b436377424d4345513d3d3d", true},
		{"Base64 a", "Base64", "a", "495a413d", true},
	}
	for _, tc := range lzStrings {
		t.Run("LZString "+tc.name, func(t *testing.T) {
			compressed := cmUnitsString(t, tc.units)
			if tc.rawBytes {
				compressed = string(cmHexDecode(t, tc.units))
			}
			got, _, _, err := bake(t, tc.input, step("LZString_Compress", tc.format))
			if err != nil {
				t.Fatal(err)
			}
			if got != compressed {
				t.Fatalf("compress: got %q, want %q", got, compressed)
			}
			got, _, _, err = bake(t, compressed, step("LZString_Decompress", tc.format))
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.input {
				t.Fatalf("decompress: got %q, want %q", got, tc.input)
			}
		})
	}
}

func TestCompressionMoreRoundTrips(t *testing.T) {
	input := strings.Repeat("CyberChefGO compression round trip. ", 100)
	codecs := []struct {
		name  string
		steps []engine.Step
	}{
		{"Bzip2", []engine.Step{step("Bzip2_Compress"), step("Bzip2_Decompress")}},
		{"LZ4", []engine.Step{step("LZ4_Compress"), step("LZ4_Decompress")}},
		{"LZMA", []engine.Step{step("LZMA_Compress"), step("LZMA_Decompress")}},
	}
	for _, tc := range codecs {
		t.Run(tc.name, func(t *testing.T) {
			got, _, _, err := bake(t, input, tc.steps...)
			if err != nil {
				t.Fatal(err)
			}
			if got != input {
				t.Fatalf("roundtrip mismatch (got %d bytes, want %d)", len(got), len(input))
			}
		})
	}

	texts := []string{
		"Hello, world!",
		strings.Repeat("Unicode 😀 café ", 20),
		string([]byte{0xED, 0xA0, 0x80}), // lone UTF-16 surrogate encoded as WTF-8
	}
	for _, format := range []string{"default", "UTF16", "Base64"} {
		for i, text := range texts {
			t.Run("LZString "+format+" case "+string(rune('0'+i)), func(t *testing.T) {
				got, _, _, err := bake(t, text, step("LZString_Compress", format), step("LZString_Decompress", format))
				if err != nil {
					t.Fatal(err)
				}
				if got != text {
					t.Fatalf("roundtrip mismatch: got %q, want %q", got, text)
				}
			})
		}
	}
}

type cmTarEntry struct {
	name     string
	body     string
	typeflag byte
	linkname string
}

func cmMakeTar(t *testing.T, entries []cmTarEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	for _, e := range entries {
		hdr := &tar.Header{
			Name:     e.name,
			Mode:     0644,
			Size:     int64(len(e.body)),
			Typeflag: e.typeflag,
			Linkname: e.linkname,
		}
		if err := tw.WriteHeader(hdr); err != nil {
			t.Fatal(err)
		}
		if e.typeflag == tar.TypeReg && len(e.body) > 0 {
			if _, err := tw.Write([]byte(e.body)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func cmMakeZip(t *testing.T, entries map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	names := []string{"hello.txt", "empty.txt"}
	for _, name := range names {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(entries[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

type cmZipCrypto struct {
	key0, key1, key2 uint32
	table            [256]uint32
}

func cmNewZipCrypto(password []byte) *cmZipCrypto {
	c := &cmZipCrypto{key0: 0x12345678, key1: 0x23456789, key2: 0x34567890}
	for i := 0; i < 256; i++ {
		crc := uint32(i)
		for k := 0; k < 8; k++ {
			if crc&1 != 0 {
				crc = 0xEDB88320 ^ (crc >> 1)
			} else {
				crc >>= 1
			}
		}
		c.table[i] = crc
	}
	for _, b := range password {
		c.update(b)
	}
	return c
}

func (c *cmZipCrypto) update(b byte) {
	c.key0 = (c.key0 >> 8) ^ c.table[(byte(c.key0)^b)&0xff]
	c.key1 = (c.key1+(c.key0&0xff))*134775813 + 1
	c.key2 = (c.key2 >> 8) ^ c.table[byte(c.key1>>24)&0xff]
}

func (c *cmZipCrypto) encrypt(plain byte) byte {
	temp := c.key2 | 2
	cipher := plain ^ byte((temp*(temp^1))>>8)
	c.update(plain)
	return cipher
}

func cmLE16(v uint16) []byte {
	b := make([]byte, 2)
	binary.LittleEndian.PutUint16(b, v)
	return b
}

func cmLE32(v uint32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, v)
	return b
}

// cmMakeEncryptedZip writes a minimal traditional ZipCrypto archive with the
// STORE method. The 12-byte encryption header's check byte is the high byte of
// the CRC-32, exactly as produced by Info-ZIP.
func cmMakeEncryptedZip(t *testing.T, name string, plain []byte, password string) []byte {
	t.Helper()
	crc := crc32.ChecksumIEEE(plain)
	keys := cmNewZipCrypto([]byte(password))
	body := make([]byte, 0, 12+len(plain))
	for i := 0; i < 11; i++ {
		body = append(body, keys.encrypt(0))
	}
	body = append(body, keys.encrypt(byte(crc>>24)))
	for _, b := range plain {
		body = append(body, keys.encrypt(b))
	}

	const (
		modTime uint16 = 0
		modDate uint16 = 0x21 // 1980-01-01
	)
	var out bytes.Buffer
	out.Write(cmLE32(0x04034b50))
	out.Write(cmLE16(20))  // version needed
	out.Write(cmLE16(0x1)) // encrypted
	out.Write(cmLE16(0))   // store
	out.Write(cmLE16(modTime))
	out.Write(cmLE16(modDate))
	out.Write(cmLE32(crc))
	out.Write(cmLE32(uint32(len(body))))
	out.Write(cmLE32(uint32(len(plain))))
	out.Write(cmLE16(uint16(len(name))))
	out.Write(cmLE16(0))
	out.WriteString(name)
	out.Write(body)

	cdOffset := uint32(out.Len())
	out.Write(cmLE32(0x02014b50))
	out.Write(cmLE16(20)) // made by
	out.Write(cmLE16(20)) // needed
	out.Write(cmLE16(0x1))
	out.Write(cmLE16(0))
	out.Write(cmLE16(modTime))
	out.Write(cmLE16(modDate))
	out.Write(cmLE32(crc))
	out.Write(cmLE32(uint32(len(body))))
	out.Write(cmLE32(uint32(len(plain))))
	out.Write(cmLE16(uint16(len(name))))
	out.Write(cmLE16(0)) // extra
	out.Write(cmLE16(0)) // comment
	out.Write(cmLE16(0)) // disk start
	out.Write(cmLE16(0)) // internal attrs
	out.Write(cmLE32(0)) // external attrs
	out.Write(cmLE32(0)) // local header offset
	out.WriteString(name)
	cdSize := uint32(out.Len()) - cdOffset

	out.Write(cmLE32(0x06054b50))
	out.Write(cmLE16(0))
	out.Write(cmLE16(0))
	out.Write(cmLE16(1))
	out.Write(cmLE16(1))
	out.Write(cmLE32(cdSize))
	out.Write(cmLE32(cdOffset))
	out.Write(cmLE16(0))
	return out.Bytes()
}

func TestCompressionMoreArchives(t *testing.T) {
	t.Run("Untar", func(t *testing.T) {
		archive := cmMakeTar(t, []cmTarEntry{
			{name: "hello.txt", body: "Hello archive\n", typeflag: tar.TypeReg},
			{name: "dir/", typeflag: tar.TypeDir},
			{name: "link", typeflag: tar.TypeSymlink, linkname: "hello.txt"},
		})
		want := "hello.txt\t14\tfile\nHello archive\ndir/\t0\tdir\nlink\t0\tsymlink:hello.txt\n"
		if got := cmBakeHex(t, hex.EncodeToString(archive), step("Untar")); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("Unzip", func(t *testing.T) {
		archive := cmMakeZip(t, map[string]string{"hello.txt": "Hello zip", "empty.txt": ""})
		want := "hello.txt\t9\tfile\nHello zipempty.txt\t0\tfile\n"
		if got := cmBakeHex(t, hex.EncodeToString(archive), step("Unzip")); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
	t.Run("Unzip encrypted", func(t *testing.T) {
		archive := cmMakeEncryptedZip(t, "secret.txt", []byte("hidden"), "pa55")
		want := "secret.txt\t6\tfile\nhidden"
		if got := cmBakeHex(t, hex.EncodeToString(archive), step("Unzip", "pa55", false)); got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
		_, _, _, err := bake(t, hex.EncodeToString(archive), step("From_Hex", "None"), step("Unzip", "wrong", false))
		if err == nil || !strings.Contains(err.Error(), "incorrect password") {
			t.Fatalf("expected incorrect-password error, got %v", err)
		}
	})
}
