package ops

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"image"
	"image/color"
	"image/gif"
	"image/png"
	"os"
	"testing"
)

func TestFinalCCarveMore(t *testing.T) {
	var gz bytes.Buffer
	z := gzip.NewWriter(&gz)
	z.Write([]byte("hello"))
	z.Close()
	var gifbuf bytes.Buffer
	gif.Encode(&gifbuf, image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.White, color.Black}), nil)
	sqlite := make([]byte, 512)
	copy(sqlite, "SQLite format 3\x00")
	binary.BigEndian.PutUint16(sqlite[16:], 512)
	binary.BigEndian.PutUint32(sqlite[28:], 1)
	for _, tc := range []struct {
		ext string
		b   []byte
	}{{"gz", gz.Bytes()}, {"gif", gifbuf.Bytes()}, {"sqlite", sqlite}, {"rar", []byte("Rar!\x1a\x07\x00\x00\x00\x7b\x00\x00\x07\x00")}} {
		p := append(append([]byte{}, tc.b...), []byte("trailing")...)
		ext, _, end, ok := finalCCarveMore(p)
		if !ok || ext != tc.ext || end != len(tc.b) {
			t.Errorf("%s got %s %d %v", tc.ext, ext, end, ok)
		}
	}
}
func finalCTestAtom(name string, data []byte) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint32(b, uint32(8+len(data)))
	copy(b[4:], name)
	return append(b, data...)
}
func TestFinalCAudioContainers(t *testing.T) {
	var c bytes.Buffer
	binary.Write(&c, binary.LittleEndian, uint32(0))
	binary.Write(&c, binary.LittleEndian, uint32(1))
	binary.Write(&c, binary.LittleEndian, uint32(11))
	c.WriteString("TITLE=Music")
	packet := append([]byte("\x03vorbis"), c.Bytes()...)
	page := make([]byte, 28)
	copy(page, "OggS")
	page[26] = 1
	page[27] = byte(len(packet))
	ogg := append(page, packet...)
	tags, kind, e := finalCAudio(ogg)
	if e != nil || kind != "ogg" || tags["TITLE"] != "Music" {
		t.Fatalf("ogg %v %s %v", tags, kind, e)
	}
	tag := finalCTestAtom("data", append(make([]byte, 8), []byte("Song")...))
	tag = finalCTestAtom("\xa9nam", tag)
	tag = finalCTestAtom("ilst", tag)
	tag = finalCTestAtom("meta", append(make([]byte, 4), tag...))
	tag = finalCTestAtom("udta", tag)
	tag = finalCTestAtom("moov", tag)
	mp4 := append(finalCTestAtom("ftyp", []byte("M4A ")), tag...)
	tags, kind, e = finalCAudio(mp4)
	if e != nil || kind != "mp4" || tags["title"] != "Song" {
		t.Fatalf("mp4 %v %s %v", tags, kind, e)
	}
}
func TestFinalCQRImageRotationAndDamage(t *testing.T) {
	q, e := finalCQRMake([]byte("round trip with damaged modules"), 2)
	if e != nil {
		t.Fatal(e)
	}
	q.val[q.size-1][q.size-1] = !q.val[q.size-1][q.size-1]
	q.val[q.size-2][q.size-1] = !q.val[q.size-2][q.size-1]
	for rot := 0; rot < 4; rot++ {
		im := image.NewGray(image.Rect(0, 0, q.size+8, q.size+8))
		for y := 0; y < q.size+8; y++ {
			for x := 0; x < q.size+8; x++ {
				v := uint8(255)
				if x >= 4 && y >= 4 && x < q.size+4 && y < q.size+4 && q.val[y-4][x-4] {
					v = 0
				}
				im.SetGray(x, y, color.Gray{Y: v})
			}
		}
		var b bytes.Buffer
		png.Encode(&b, im)
		out, e := finalCQRDecode(b.Bytes())
		if e != nil || string(out) != "round trip with damaged modules" {
			t.Fatalf("rotation %d: %q %v", rot, out, e)
		}
		q.val = finalCQRRotate(q.val)
	}
}

func TestFinalCOfficialQRImage(t *testing.T) {
	b, e := os.ReadFile("final_c_qr_official_testdata.png")
	if e != nil {
		t.Fatal(e)
	}
	out, e := finalCQRDecode(b)
	if e != nil || string(out) != "http://en.m.wikipedia.org" {
		t.Fatalf("%q %v", out, e)
	}
}
func TestFinalCOfficialQRJPEG(t *testing.T) {
	b, e := os.ReadFile("final_c_qr_official_testdata.jpg")
	if e != nil {
		t.Fatal(e)
	}
	out, e := finalCQRDecode(b)
	if e != nil || string(out) != "http://en.m.wikipedia.org" {
		t.Fatalf("%q %v", out, e)
	}
}
func TestFinalCAdditionalCarvers(t *testing.T) {
	var zipbuf bytes.Buffer
	zw := zip.NewWriter(&zipbuf)
	f, _ := zw.Create("a")
	f.Write([]byte("hello"))
	zw.Close()
	seven := make([]byte, 35)
	copy(seven, []byte("7z\xbc\xaf\x27\x1c"))
	binary.LittleEndian.PutUint64(seven[20:], 3)
	elf := make([]byte, 52)
	copy(elf, "\x7fELF\x01\x01")
	pe := make([]byte, 128)
	copy(pe, "MZ")
	binary.LittleEndian.PutUint32(pe[60:], 64)
	copy(pe[64:], "PE\x00\x00")
	tif := make([]byte, 43)
	copy(tif, "II\x2a\x00")
	binary.LittleEndian.PutUint32(tif[4:], 8)
	binary.LittleEndian.PutUint16(tif[8:], 2)
	binary.LittleEndian.PutUint16(tif[10:], 273)
	binary.LittleEndian.PutUint16(tif[12:], 4)
	binary.LittleEndian.PutUint32(tif[14:], 1)
	binary.LittleEndian.PutUint32(tif[18:], 38)
	binary.LittleEndian.PutUint16(tif[22:], 279)
	binary.LittleEndian.PutUint16(tif[24:], 4)
	binary.LittleEndian.PutUint32(tif[26:], 1)
	binary.LittleEndian.PutUint32(tif[30:], 5)
	ogg := make([]byte, 29)
	copy(ogg, "OggS")
	ogg[5] = 4
	ogg[26] = 1
	ogg[27] = 1
	mp4 := append(finalCTestAtom("ftyp", []byte("isom")), finalCTestAtom("mdat", []byte("abc"))...)
	mp3 := make([]byte, 834)
	copy(mp3, []byte{0xff, 0xfb, 0x90, 0x00})
	copy(mp3[417:], []byte{0xff, 0xfb, 0x90, 0x00})
	for _, tc := range []struct {
		ext string
		b   []byte
	}{{"zip", zipbuf.Bytes()}, {"7z", seven}, {"elf", elf}, {"exe", pe[:88]}, {"tiff", tif}, {"ogg", ogg}, {"mp4", mp4}, {"mp3", mp3}} {
		ext, _, end, ok := finalCCarveMore(tc.b)
		if !ok || ext != tc.ext || end != len(tc.b) {
			t.Errorf("%s: %s %d/%d %v", tc.ext, ext, end, len(tc.b), ok)
		}
	}
}
