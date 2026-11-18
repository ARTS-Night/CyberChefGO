package ops

import (
	"bytes"
	"crypto/md5"
	"debug/elf"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"sort"
	"strings"

	"cyberchefgo/internal/engine"
)

func otherMoreRegisterForensics(reg *engine.Registry) {
	otherMoreAddBytes(reg, "ELF Info", "Forensics",
		"Extracts the ELF header, program headers, section headers and symbol names from an ELF file.",
		nil,
		func(b []byte, _ []any) ([]byte, error) {
			s, err := otherMoreELFInfo(b)
			if err != nil {
				return nil, err
			}
			return []byte(s), nil
		})

	otherMoreAddBytes(reg, "Randomize Colour Palette", "Forensics",
		"Maps each distinct RGB colour in an image to a deterministic pseudo-random colour derived from the seed, revealing hidden palette patterns.",
		[]engine.Ingredient{otherMoreText("Seed", "")},
		func(b []byte, args []any) ([]byte, error) {
			return otherMoreRandomizePalette(b, engine.ArgString(args, 0, ""))
		})

	otherMoreAddBytes(reg, "Remove EXIF", "Forensics",
		"Removes EXIF APP1 segments from a JPEG image. Images without EXIF data are returned unchanged.",
		nil,
		func(b []byte, _ []any) ([]byte, error) { return otherMoreRemoveEXIF(b), nil })

	categories := []string{"Images", "Video", "Audio", "Documents", "Applications", "Archives", "Miscellaneous"}
	var scanIngredients []engine.Ingredient
	for _, c := range categories {
		scanIngredients = append(scanIngredients, otherMoreBool(c, c != "Miscellaneous"))
	}
	otherMoreAddBytes(reg, "Scan for Embedded Files", "Forensics",
		"Scans every byte offset for file magic bytes. Results are prone to false positives.",
		scanIngredients,
		func(b []byte, args []any) ([]byte, error) {
			enabled := make(map[string]bool, len(categories))
			for i, c := range categories {
				enabled[c] = engine.ArgBool(args, i, c != "Miscellaneous")
			}
			return []byte(otherMoreScanEmbedded(b, enabled)), nil
		})

	otherMoreAddBytes(reg, "View Bit Plane", "Forensics",
		"Displays a single bit plane of an image as black and white, useful for steganography analysis.",
		[]engine.Ingredient{
			otherMoreOption("Colour", []string{"Red", "Green", "Blue", "Alpha"}, "Red"),
			otherMoreNumber("Bit", 0),
		},
		func(b []byte, args []any) ([]byte, error) {
			return otherMoreViewBitPlane(b, engine.ArgString(args, 0, "Red"), engine.ArgInt(args, 1, 0))
		})
}

// ------------------------------------------------------------------- ELF info

func otherMorePad(s string, width int) string {
	if len(s) >= width {
		return s
	}
	return s + strings.Repeat(" ", width-len(s))
}

func otherMoreHex64(v uint64) string { return fmt.Sprintf("0x%x", v) }

type otherMoreELFHeaderFieldsData struct {
	entry, phoff, shoff        uint64
	flags                      uint32
	ehsize, phentsize, phnum   uint16
	shentsize, shnum, shstrndx uint16
}

// otherMoreELFHeaderFields reads the raw ELF header fields that debug/elf does
// not expose. Bounds are checked explicitly so malformed files never panic.
func otherMoreELFHeaderFields(data []byte, class elf.Class, order binary.ByteOrder) (otherMoreELFHeaderFieldsData, error) {
	var out otherMoreELFHeaderFieldsData
	width := 8
	if class == elf.ELFCLASS32 {
		width = 4
	}
	need := 64
	if width == 4 {
		need = 52
	}
	if len(data) < need {
		return out, fmt.Errorf("Invalid ELF: truncated header")
	}
	pos := 24
	read := func() uint64 {
		if width == 4 {
			v := uint64(order.Uint32(data[pos : pos+4]))
			pos += 4
			return v
		}
		v := order.Uint64(data[pos : pos+8])
		pos += 8
		return v
	}
	out.entry, out.phoff, out.shoff = read(), read(), read()
	out.flags = order.Uint32(data[pos : pos+4])
	pos += 4
	out.ehsize = order.Uint16(data[pos : pos+2])
	out.phentsize = order.Uint16(data[pos+2 : pos+4])
	out.phnum = order.Uint16(data[pos+4 : pos+6])
	out.shentsize = order.Uint16(data[pos+6 : pos+8])
	out.shnum = order.Uint16(data[pos+8 : pos+10])
	out.shstrndx = order.Uint16(data[pos+10 : pos+12])
	return out, nil
}

func otherMoreELFInfo(data []byte) (out string, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("invalid ELF file: %v", r)
		}
	}()
	f, err := elf.NewFile(bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("Invalid ELF: %w", err)
	}
	defer f.Close()
	const align = 30
	format := "64-bit"
	if f.Class == elf.ELFCLASS32 {
		format = "32-bit"
	}
	endian := "Little"
	if f.Data == elf.ELFDATA2MSB {
		endian = "Big"
	}
	abi := f.OSABI.String()
	if abi == "GNU" || abi == "ELFOSABI_NONE" || abi == "" {
		abi = "System V"
	}
	var order binary.ByteOrder = binary.LittleEndian
	if f.Data == elf.ELFDATA2MSB {
		order = binary.BigEndian
	}
	hdr, hdrErr := otherMoreELFHeaderFields(data, f.Class, order)
	if hdrErr != nil {
		return "", hdrErr
	}
	rows := [][2]string{
		{"Magic:", `\x7fELF`},
		{"Format:", format},
		{"Endianness:", endian},
		{"Version:", fmt.Sprintf("%d", f.Version)},
		{"ABI:", abi},
		{"Type:", f.Type.String()},
		{"Instruction Set Architecture:", f.Machine.String()},
		{"ELF Version:", fmt.Sprintf("%d", f.Version)},
		{"Entry Point:", otherMoreHex64(hdr.entry)},
		{"Entry PHOFF:", otherMoreHex64(hdr.phoff)},
		{"Entry SHOFF:", otherMoreHex64(hdr.shoff)},
		{"Flags:", fmt.Sprintf("%d", hdr.flags)},
		{"ELF Header Size:", fmt.Sprintf("%d bytes", hdr.ehsize)},
		{"Program Header Size:", fmt.Sprintf("%d bytes", hdr.phentsize)},
		{"Program Header Entries:", fmt.Sprintf("%d", hdr.phnum)},
		{"Section Header Size:", fmt.Sprintf("%d bytes", hdr.shentsize)},
		{"Section Header Entries:", fmt.Sprintf("%d", hdr.shnum)},
		{"Section Header Names:", fmt.Sprintf("%d", hdr.shstrndx)},
	}
	var b strings.Builder
	writeHeader := func(title string) {
		left := (align - 1 - len(title)/2)
		if left < 0 {
			left = 0
		}
		right := align*2 + 2 - align - 1 - len(title) - left
		if right < 0 {
			right = 0
		}
		fmt.Fprintf(&b, "%s %s %s\n", strings.Repeat("=", left), title, strings.Repeat("=", right))
	}
	writeRow := func(label, value string) { b.WriteString(otherMorePad(label, align) + value + "\n") }
	writeHeader("ELF Header")
	for _, r := range rows {
		writeRow(r[0], r[1])
	}
	writeHeader("Program Header")
	for _, p := range f.Progs {
		writeRow("Program Header Type:", p.Type.String())
		writeRow("Flags:", otherMoreProgFlags(uint32(p.Flags)))
		writeRow("Offset Of Segment:", fmt.Sprintf("%d", p.Off))
		writeRow("Virtual Address of Segment:", fmt.Sprintf("%d", p.Vaddr))
		writeRow("Physical Address of Segment:", fmt.Sprintf("%d", p.Paddr))
		writeRow("Size of Segment:", fmt.Sprintf("%d bytes", p.Filesz))
		writeRow("Size of Segment in Memory:", fmt.Sprintf("%d bytes", p.Memsz))
	}
	writeHeader("Section Header")
	for _, s := range f.Sections {
		writeRow("Type:", s.Type.String())
		writeRow("Section Name:", s.Name)
		writeRow("Flags:", fmt.Sprintf("%d", s.Flags))
		writeRow("Section Vaddr in memory:", fmt.Sprintf("%d", s.Addr))
		writeRow("Offset of the section:", fmt.Sprintf("%d", s.Offset))
		writeRow("Section Size:", fmt.Sprintf("%d", s.Size))
		writeRow("Associated Section:", fmt.Sprintf("%d", s.Link))
		writeRow("Section Extra Information:", fmt.Sprintf("%d", s.Info))
	}
	writeHeader("Symbol Table")
	if syms, symErr := f.Symbols(); symErr == nil {
		for _, s := range syms {
			if s.Name != "" {
				writeRow("Symbol Name:", s.Name)
			}
		}
	}
	return b.String(), nil
}

func otherMoreELFHeaderSize(c elf.Class) int {
	if c == elf.ELFCLASS32 {
		return 52
	}
	return 64
}
func otherMoreProgHeaderSize(c elf.Class) int {
	if c == elf.ELFCLASS32 {
		return 32
	}
	return 56
}
func otherMoreSectionHeaderSize(c elf.Class) int {
	if c == elf.ELFCLASS32 {
		return 40
	}
	return 64
}

func otherMoreProgFlags(v uint32) string {
	var out []string
	if v&1 != 0 {
		out = append(out, "Execute")
	}
	if v&2 != 0 {
		out = append(out, "Write")
	}
	if v&4 != 0 {
		out = append(out, "Read")
	}
	if v&0xf0000000 != 0 {
		out = append(out, "Unspecified")
	}
	return strings.Join(out, ",")
}

// ----------------------------------------------------- Randomize palette

func otherMoreRandomizePalette(data []byte, seed string) ([]byte, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Please enter a valid image file.")
	}
	if seed == "" {
		seed = fmt.Sprintf("%x", otherMoreRandomUint64(1<<62))
	}
	bounds := img.Bounds()
	rgba := image.NewNRGBA(bounds)
	colors := map[[3]byte][3]byte{}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			key := [3]byte{c.R, c.G, c.B}
			replacement, ok := colors[key]
			if !ok {
				sum := md5.Sum([]byte(fmt.Sprintf("%s%d.%d.%d", seed, c.R, c.G, c.B)))
				n, _ := hex.DecodeString(hex.EncodeToString(sum[:])[:6])
				replacement = [3]byte{n[0], n[1], n[2]}
				colors[key] = replacement
			}
			rgba.SetNRGBA(x, y, color.NRGBA{R: replacement[0], G: replacement[1], B: replacement[2], A: c.A})
		}
	}
	return otherMoreEncodeImage(rgba, format)
}

func otherMoreEncodeImage(img *image.NRGBA, format string) ([]byte, error) {
	var buf bytes.Buffer
	switch format {
	case "jpeg":
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: 95}); err != nil {
			return nil, err
		}
	case "gif":
		paletted := image.NewPaletted(img.Bounds(), color.Palette{})
		seen := map[color.NRGBA]uint8{}
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				c := img.NRGBAAt(x, y)
				idx, ok := seen[c]
				if !ok {
					if len(paletted.Palette) >= 256 {
						return nil, fmt.Errorf("too many colours for GIF output")
					}
					idx = uint8(len(paletted.Palette))
					paletted.Palette = append(paletted.Palette, c)
					seen[c] = idx
				}
				paletted.SetColorIndex(x, y, idx)
			}
		}
		if err := gif.Encode(&buf, paletted, nil); err != nil {
			return nil, err
		}
	default:
		if err := png.Encode(&buf, img); err != nil {
			return nil, err
		}
	}
	return buf.Bytes(), nil
}

// ------------------------------------------------------------- Remove EXIF

func otherMoreRemoveEXIF(data []byte) []byte {
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return data
	}
	out := append([]byte(nil), data[:2]...)
	p := 2
	for p+3 < len(data) {
		if data[p] != 0xff {
			out = append(out, data[p:]...)
			return out
		}
		marker := data[p+1]
		if marker == 0xd9 || marker == 0xda || marker == 0x01 || (marker >= 0xd0 && marker <= 0xd7) {
			out = append(out, data[p:]...)
			return out
		}
		length := int(data[p+2])<<8 | int(data[p+3])
		end := p + 2 + length
		if length < 2 || end > len(data) {
			out = append(out, data[p:]...)
			return out
		}
		isExif := marker == 0xe1 && length >= 8 && string(data[p+4:p+10]) == "Exif\x00\x00"
		if !isExif {
			out = append(out, data[p:end]...)
		}
		p = end
	}
	if p < len(data) {
		out = append(out, data[p:]...)
	}
	return out
}

// ---------------------------------------------------- Scan embedded files

type otherMoreSignature struct {
	prefix []byte
	name   string
	ext    string
	mime   string
	desc   string
	offset int // optional non-zero expected offset
}

var otherMoreFileSignatures = map[string][]otherMoreSignature{
	"Images": {
		{[]byte{0xff, 0xd8, 0xff}, "Joint Photographic Experts Group image", "jpg,jpeg,jpe", "image/jpeg", "", 0},
		{[]byte("GIF87a"), "Graphics Interchange Format image", "gif", "image/gif", "", 0},
		{[]byte("GIF89a"), "Graphics Interchange Format image", "gif", "image/gif", "", 0},
		{[]byte("\x89PNG\r\n\x1a\n"), "Portable Network Graphics image", "png", "image/png", "", 0},
		{[]byte("BM"), "Windows Bitmap image", "bmp", "image/bmp", "", 0},
		{[]byte("II*\x00"), "Tagged Image File Format image", "tif,tiff", "image/tiff", "", 0},
		{[]byte("MM\x00*"), "Tagged Image File Format image", "tif,tiff", "image/tiff", "", 0},
		{[]byte("RIFF"), "WebP image", "webp", "image/webp", "", 8},
	},
	"Video": {
		{[]byte("ftyp"), "MP4 video", "mp4,m4a,mov", "video/mp4", "", 4},
		{[]byte("RIFF"), "Audio Video Interleave", "avi", "video/x-msvideo", "", 8},
		{[]byte("FLV\x01"), "Flash Video", "flv", "video/x-flv", "", 0},
		{[]byte("\x1a\x45\xdf\xa3"), "Matroska video", "mkv,webm", "video/x-matroska", "", 0},
	},
	"Audio": {
		{[]byte("ID3"), "MP3 audio with ID3 tag", "mp3", "audio/mpeg", "", 0},
		{[]byte("\xff\xfb"), "MP3 audio", "mp3", "audio/mpeg", "", 0},
		{[]byte("RIFF"), "Waveform Audio", "wav", "audio/wav", "", 8},
		{[]byte("OggS"), "Ogg Vorbis audio", "ogg", "audio/ogg", "", 0},
		{[]byte("fLaC"), "Free Lossless Audio Codec", "flac", "audio/flac", "", 0},
	},
	"Documents": {
		{[]byte("%PDF-"), "Portable Document Format", "pdf", "application/pdf", "", 0},
		{[]byte("{\\rtf"), "Rich Text Format", "rtf", "application/rtf", "", 0},
		{[]byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1"), "Microsoft OLE2 Compound Document", "doc,xls,ppt", "application/x-ole-storage", "", 0},
	},
	"Applications": {
		{[]byte("MZ"), "DOS MZ executable", "exe,dll", "application/x-dosexec", "", 0},
		{[]byte("\x7fELF"), "Executable and Linkable Format", "elf", "application/x-executable", "", 0},
		{[]byte("\xfe\xed\xfa\xce"), "Mach-O 32-bit executable", "", "application/x-mach-binary", "", 0},
		{[]byte("\xcf\xfa\xed\xfe"), "Mach-O 64-bit executable", "", "application/x-mach-binary", "", 0},
		{[]byte("\xca\xfe\xba\xbe"), "Java class file", "class", "application/java-vm", "", 0},
	},
	"Archives": {
		{[]byte("PK\x03\x04"), "PKZIP archive", "zip", "application/zip", "", 0},
		{[]byte("PK\x05\x06"), "Empty PKZIP archive", "zip", "application/zip", "", 0},
		{[]byte("\x1f\x8b\x08"), "Gzip compressed data", "gz", "application/gzip", "", 0},
		{[]byte("BZh"), "Bzip2 compressed data", "bz2", "application/x-bzip2", "", 0},
		{[]byte("\xfd7zXZ\x00"), "XZ compressed data", "xz", "application/x-xz", "", 0},
		{[]byte("7z\xbc\xaf'\x1c"), "7-Zip archive", "7z", "application/x-7z-compressed", "", 0},
		{[]byte("Rar!\x1a\x07"), "RAR archive", "rar", "application/vnd.rar", "", 0},
	},
	"Miscellaneous": {
		{[]byte("SQLite format 3\x00"), "SQLite database", "db,sqlite", "application/vnd.sqlite3", "", 0},
		{[]byte("%!PS-Adobe-"), "PostScript document", "ps,eps", "application/postscript", "", 0},
	},
}

func otherMoreScanEmbedded(data []byte, enabled map[string]bool) string {
	var b strings.Builder
	b.WriteString("Scanning data for 'magic bytes' which may indicate embedded files. The following results may be false positives and should not be treated as reliable. Any sufficiently long file is likely to contain these magic bytes coincidentally.\n")
	type found struct {
		offset int
		sig    otherMoreSignature
	}
	var results []found
	for category, sigs := range otherMoreFileSignatures {
		if !enabled[category] {
			continue
		}
		for _, sig := range sigs {
			needle := append([]byte(nil), sig.prefix...)
			if sig.offset > 0 {
				needle = append(make([]byte, sig.offset), needle...)
			}
			for i := 0; i+len(needle) <= len(data); i++ {
				if bytes.Equal(data[i:i+len(needle)], needle) {
					results = append(results, found{i, sig})
				}
			}
		}
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].offset < results[j].offset })
	for _, r := range results {
		fmt.Fprintf(&b, "\nOffset %d (0x%x):\n  File type:   %s\n  Extension:   %s\n  MIME type:   %s\n", r.offset, r.offset, r.sig.name, r.sig.ext, r.sig.mime)
		if r.sig.desc != "" {
			fmt.Fprintf(&b, "  Description: %s\n", r.sig.desc)
		}
	}
	if len(results) == 0 {
		b.WriteString("\nNo embedded files were found.")
	}
	return b.String()
}

// ------------------------------------------------------------ View bit plane

func otherMoreViewBitPlane(data []byte, colourName string, bit int) ([]byte, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("Please enter a valid image file.")
	}
	if bit < 0 || bit > 7 {
		return nil, fmt.Errorf("Error: Bit argument must be between 0 and 7")
	}
	index := map[string]int{"Red": 0, "Green": 1, "Blue": 2, "Alpha": 3}[colourName]
	bounds := img.Bounds()
	out := image.NewNRGBA(bounds)
	shift := uint(7 - bit)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA)
			values := [4]uint8{c.R, c.G, c.B, c.A}
			v := uint8(255)
			if values[index]&(1<<shift) != 0 {
				v = 0
			}
			out.SetNRGBA(x, y, color.NRGBA{R: v, G: v, B: v, A: 255})
		}
	}
	return otherMoreEncodeImage(out, format)
}
