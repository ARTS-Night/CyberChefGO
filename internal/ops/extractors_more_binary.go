package ops

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// ---------------------------------------------------------------------------
// Extract EXIF
// ---------------------------------------------------------------------------

type extractorsMoreTIFF struct {
	data  []byte
	le    bool
	tags  []extractorsMoreTag
	seen  map[int]bool
	depth int
}

type extractorsMoreTag struct {
	name  string
	value string
}

var extractorsMoreEXIFTagNames = map[uint16]string{
	0x0100: "ImageWidth", 0x0101: "ImageLength", 0x0102: "BitsPerSample",
	0x0103: "Compression", 0x0106: "PhotometricInterpretation", 0x0107: "Thresholding",
	0x010A: "FillOrder", 0x010D: "DocumentName", 0x010E: "ImageDescription",
	0x010F: "Make", 0x0110: "Model", 0x0111: "StripOffsets",
	0x0112: "Orientation", 0x0115: "SamplesPerPixel", 0x0116: "RowsPerStrip",
	0x0117: "StripByteCounts", 0x0118: "MinSampleValue", 0x0119: "MaxSampleValue",
	0x011A: "XResolution", 0x011B: "YResolution", 0x011C: "PlanarConfiguration",
	0x011D: "PageName", 0x0128: "ResolutionUnit", 0x0129: "PageNumber",
	0x012D: "TransferFunction", 0x0131: "Software", 0x0132: "DateTime",
	0x013B: "Artist", 0x013C: "HostComputer", 0x013D: "Predictor",
	0x0140: "ColorMap", 0x0142: "TileWidth", 0x0143: "TileLength",
	0x0144: "TileOffsets", 0x0145: "TileByteCounts", 0x0153: "SampleFormat",
	0x0160: "ExifOffset", 0x0161: "ExifIFDPointer",

	0x8298: "Copyright", 0x829A: "ExposureTime", 0x829D: "FNumber",
	0x8822: "ExposureProgram", 0x8824: "SpectralSensitivity", 0x8827: "ISOSpeedRatings",
	0x8828: "OECF", 0x8829: "Interlace", 0x8830: "TimeZone",
	0x8831: "SelfTimerMode", 0x9000: "ExifVersion", 0x9003: "DateTimeOriginal",
	0x9004: "DateTimeDigitized", 0x9101: "ComponentsConfiguration",
	0x9102: "CompressedBitsPerPixel", 0x9201: "ShutterSpeedValue",
	0x9202: "ApertureValue", 0x9203: "BrightnessValue", 0x9204: "ExposureBiasValue",
	0x9205: "MaxApertureValue", 0x9206: "SubjectDistance", 0x9207: "MeteringMode",
	0x9208: "LightSource", 0x9209: "Flash", 0x920A: "FocalLength",
	0x9214: "SubjectArea", 0x927C: "MakerNote", 0x9286: "UserComment",
	0x9290: "SubSecTime", 0x9291: "SubSecTimeOriginal", 0x9292: "SubSecTimeDigitized",
	0xA000: "FlashpixVersion", 0xA001: "ColorSpace", 0xA002: "ExifImageWidth",
	0xA003: "ExifImageHeight", 0xA004: "RelatedSoundFile", 0xA005: "InteroperabilityIFDPointer",
	0xA20B: "FlashEnergy", 0xA20C: "SpatialFrequencyResponse", 0xA20E: "FocalPlaneXResolution",
	0xA20F: "FocalPlaneYResolution", 0xA210: "FocalPlaneResolutionUnit",
	0xA214: "SubjectLocation", 0xA215: "ExposureIndex", 0xA217: "SensingMethod",
	0xA300: "FileSource", 0xA301: "SceneType", 0xA302: "CFAPattern",
	0xA401: "CustomRendered", 0xA402: "ExposureMode", 0xA403: "WhiteBalance",
	0xA404: "DigitalZoomRatio", 0xA405: "FocalLengthIn35mmFilm", 0xA406: "SceneCaptureType",
	0xA407: "GainControl", 0xA408: "Contrast", 0xA409: "Saturation",
	0xA40A: "Sharpness", 0xA40B: "DeviceSettingDescription", 0xA40C: "SubjectDistanceRange",
	0xA420: "ImageUniqueID",

	0x8825: "GPSInfoIFDPointer", 0x0000: "GPSVersionID", 0x0001: "GPSLatitudeRef",
	0x0002: "GPSLatitude", 0x0003: "GPSLongitudeRef", 0x0004: "GPSLongitude",
	0x0005: "GPSAltitudeRef", 0x0006: "GPSAltitude", 0x0007: "GPSTimeStamp",
	0x0008: "GPSSatellites", 0x0009: "GPSStatus", 0x000A: "GPSMeasureMode",
	0x000B: "GPSDOP", 0x000C: "GPSSpeedRef", 0x000D: "GPSSpeed",
	0x000E: "GPSTrackRef", 0x000F: "GPSTrack", 0x0010: "GPSImgDirectionRef",
	0x0011: "GPSImgDirection", 0x0012: "GPSMapDatum", 0x0013: "GPSDestLatitudeRef",
	0x0014: "GPSDestLatitude", 0x0015: "GPSDestLongitudeRef", 0x0016: "GPSDestLongitude",
	0x0017: "GPSDestBearingRef", 0x0018: "GPSDestBearing", 0x0019: "GPSDestDistanceRef",
	0x001A: "GPSDestDistance", 0x001B: "GPSProcessingMethod", 0x001C: "GPSAreaInformation",
	0x001D: "GPSDateStamp", 0x001E: "GPSDifferential",
}

func extractorsMoreEXIF(data []byte, args []any) ([]byte, error) {
	_ = args
	tiff, err := extractorsMoreFindTIFF(data)
	if err != nil {
		return nil, fmt.Errorf("Could not extract EXIF data from image: %v", err)
	}
	if err := tiff.parseIFDs(); err != nil {
		return nil, fmt.Errorf("Could not extract EXIF data from image: %v", err)
	}
	lines := make([]string, 0, len(tiff.tags)+1)
	lines = append(lines, fmt.Sprintf("Found %d tags.\n", len(tiff.tags)))
	for _, tag := range tiff.tags {
		lines = append(lines, fmt.Sprintf("%s: %s", tag.name, tag.value))
	}
	return []byte(strings.Join(lines, "\n")), nil
}

// extractorsMoreFindTIFF locates the TIFF header inside a JPEG APP1/Exif
// segment, or returns the input directly if it is a bare TIFF file.
func extractorsMoreFindTIFF(data []byte) (*extractorsMoreTIFF, error) {
	if len(data) >= 4 && (bytes.Equal(data[:4], []byte{'I', 'I', 42, 0}) || bytes.Equal(data[:4], []byte{'M', 'M', 0, 42})) {
		return extractorsMoreNewTIFF(data)
	}
	if len(data) < 4 || data[0] != 0xff || data[1] != 0xd8 {
		return nil, fmt.Errorf("not a JPEG or TIFF image")
	}
	for i := 2; i+4 < len(data); {
		if data[i] != 0xff {
			i++
			continue
		}
		for i < len(data) && data[i] == 0xff {
			i++
		}
		if i >= len(data) {
			break
		}
		marker := data[i]
		i++
		if marker == 0xd9 || marker == 0xda {
			break
		}
		if i+2 > len(data) {
			break
		}
		seglen := int(binary.BigEndian.Uint16(data[i : i+2]))
		i += 2
		if seglen < 2 || i+seglen > len(data) {
			break
		}
		seg := data[i : i+seglen-2]
		if marker == 0xe1 && len(seg) >= 6 && bytes.Equal(seg[:6], []byte("Exif\x00\x00")) {
			return extractorsMoreNewTIFF(seg[6:])
		}
		i += seglen - 2
	}
	return nil, fmt.Errorf("no Exif APP1 segment found")
}

func extractorsMoreNewTIFF(data []byte) (*extractorsMoreTIFF, error) {
	if len(data) < 8 {
		return nil, fmt.Errorf("truncated TIFF header")
	}
	le := true
	if data[0] == 'M' && data[1] == 'M' {
		le = false
	} else if data[0] != 'I' || data[1] != 'I' {
		return nil, fmt.Errorf("invalid TIFF byte order")
	}
	t := &extractorsMoreTIFF{data: data, le: le, seen: make(map[int]bool)}
	if t.u16(2) != 42 {
		return nil, fmt.Errorf("invalid TIFF magic")
	}
	return t, nil
}

func (t *extractorsMoreTIFF) u16(off int) uint16 {
	if off < 0 || off+2 > len(t.data) {
		return 0
	}
	if t.le {
		return binary.LittleEndian.Uint16(t.data[off : off+2])
	}
	return binary.BigEndian.Uint16(t.data[off : off+2])
}

func (t *extractorsMoreTIFF) u32(off int) uint32 {
	if off < 0 || off+4 > len(t.data) {
		return 0
	}
	if t.le {
		return binary.LittleEndian.Uint32(t.data[off : off+4])
	}
	return binary.BigEndian.Uint32(t.data[off : off+4])
}

func (t *extractorsMoreTIFF) i32(off int) int32 { return int32(t.u32(off)) }

func (t *extractorsMoreTIFF) rational(off int) float64 {
	num, den := t.u32(off), t.u32(off+4)
	if den == 0 {
		return 0
	}
	return float64(num) / float64(den)
}

func (t *extractorsMoreTIFF) parseIFDs() error {
	offset := int(t.u32(4))
	if offset < 8 || offset+2 > len(t.data) {
		return fmt.Errorf("truncated TIFF IFD")
	}
	count := int(t.u16(offset))
	if count > 1024 || offset+2+count*12+4 > len(t.data) {
		return fmt.Errorf("truncated TIFF IFD")
	}
	t.parseIFD(offset, false)
	return nil
}

func (t *extractorsMoreTIFF) parseIFD(offset int, isGPS bool) {
	if offset < 8 || offset+2 > len(t.data) || t.seen[offset] || t.depth > 8 {
		return
	}
	t.seen[offset] = true
	t.depth++
	defer func() { t.depth-- }()

	count := int(t.u16(offset))
	if count > 1024 || offset+2+count*12+4 > len(t.data) {
		return
	}
	for i := 0; i < count; i++ {
		e := offset + 2 + i*12
		tagID := t.u16(e)
		typ := t.u16(e + 2)
		num := int(t.u32(e + 4))
		if num < 0 || num > 1<<20 {
			continue
		}
		name, known := extractorsMoreEXIFTagNames[tagID]
		if isGPS {
			if n, ok := extractorsMoreGPSNames[tagID]; ok {
				name = n
				known = true
			}
		}
		if tagID == 0x8769 || tagID == 0x8825 || tagID == 0xA005 {
			sub := int(t.u32(e + 8))
			t.parseIFD(sub, tagID == 0x8825)
		}
		if !known {
			continue
		}
		value := t.readValue(typ, num, e+8)
		if value == "" {
			continue
		}
		t.tags = append(t.tags, extractorsMoreTag{name, value})
	}
	next := int(t.u32(offset + 2 + count*12))
	if next != 0 {
		t.parseIFD(next, isGPS)
	}
}

var extractorsMoreGPSNames = map[uint16]string{
	0x0000: "GPSVersionID", 0x0001: "GPSLatitudeRef", 0x0002: "GPSLatitude",
	0x0003: "GPSLongitudeRef", 0x0004: "GPSLongitude", 0x0005: "GPSAltitudeRef",
	0x0006: "GPSAltitude", 0x0007: "GPSTimeStamp", 0x0008: "GPSSatellites",
	0x0009: "GPSStatus", 0x000A: "GPSMeasureMode", 0x000B: "GPSDOP",
	0x000C: "GPSSpeedRef", 0x000D: "GPSSpeed", 0x000E: "GPSTrackRef",
	0x000F: "GPSTrack", 0x0010: "GPSImgDirectionRef", 0x0011: "GPSImgDirection",
	0x0012: "GPSMapDatum", 0x0013: "GPSDestLatitudeRef", 0x0014: "GPSDestLatitude",
	0x0015: "GPSDestLongitudeRef", 0x0016: "GPSDestLongitude", 0x0017: "GPSDestBearingRef",
	0x0018: "GPSDestBearing", 0x0019: "GPSDestDistanceRef", 0x001A: "GPSDestDistance",
	0x001B: "GPSProcessingMethod", 0x001C: "GPSAreaInformation", 0x001D: "GPSDateStamp",
	0x001E: "GPSDifferential",
}

func (t *extractorsMoreTIFF) readValue(typ uint16, count, valueOff int) string {
	sizeOf := map[uint16]int{1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 6: 1, 7: 1, 8: 2, 9: 4, 10: 8, 11: 4, 12: 8}
	unit, ok := sizeOf[typ]
	if !ok {
		return ""
	}
	total := unit * count
	off := valueOff
	if total > 4 {
		off = int(t.u32(valueOff))
	}
	if off < 0 || off+total > len(t.data) {
		return ""
	}
	switch typ {
	case 2: // ASCII
		s := string(t.data[off : off+count])
		s = strings.TrimRight(s, "\x00")
		return strings.TrimSpace(s)
	case 7: // UNDEFINED
		return string(t.data[off : off+count])
	case 1, 3, 4, 6, 8, 9, 11:
		parts := make([]string, 0, count)
		for i := 0; i < count; i++ {
			var v string
			switch typ {
			case 1, 6:
				v = strconv.Itoa(int(t.data[off+i]))
			case 3, 8:
				v = strconv.Itoa(int(t.u16(off + i*2)))
			case 4, 11:
				v = strconv.Itoa(int(t.u32(off + i*4)))
			case 9:
				v = strconv.Itoa(int(t.i32(off + i*4)))
			}
			parts = append(parts, v)
		}
		return strings.Join(parts, ",")
	case 5, 10, 12:
		parts := make([]string, 0, count)
		for i := 0; i < count; i++ {
			var v float64
			if typ == 10 {
				v = float64(t.i32(off+i*8)) / float64(t.i32(off+i*8+4))
			} else {
				v = t.rational(off + i*8)
			}
			if math.IsNaN(v) || math.IsInf(v, 0) {
				v = 0
			}
			parts = append(parts, strconv.FormatFloat(v, 'f', -1, 64))
		}
		return strings.Join(parts, ",")
	}
	return ""
}

// ---------------------------------------------------------------------------
// Extract ID3
// ---------------------------------------------------------------------------

var extractorsMoreID3FrameDescriptions = map[string]string{
	// ID3v2.2
	"BUF": "Recommended buffer size", "CNT": "Play counter", "COM": "Comments",
	"CRA": "Audio encryption", "CRM": "Encrypted meta frame", "ETC": "Event timing codes",
	"EQU": "Equalization", "GEO": "General encapsulated object", "IPL": "Involved people list",
	"LNK": "Linked information", "MCI": "Music CD Identifier", "MLL": "MPEG location lookup table",
	"PIC": "Attached picture", "POP": "Popularimeter", "REV": "Reverb",
	"RVA": "Relative volume adjustment", "SLT": "Synchronized lyric/text", "STC": "Synced tempo codes",
	"TAL": "Album/Movie/Show title", "TBP": "BPM (Beats Per Minute)", "TCM": "Composer",
	"TCO": "Content type", "TCR": "Copyright message", "TDA": "Date", "TDY": "Playlist delay",
	"TEN": "Encoded by", "TFT": "File type", "TIM": "Time", "TKE": "Initial key",
	"TLA": "Language(s)", "TLE": "Length", "TMT": "Media type", "TOA": "Original artist(s)/performer(s)",
	"TOF": "Original filename", "TOL": "Original Lyricist(s)/text writer(s)", "TOR": "Original release year",
	"TOT": "Original album/Movie/Show title", "TP1": "Lead artist(s)/Lead performer(s)/Soloist(s)/Performing group",
	"TP2": "Band/Orchestra/Accompaniment", "TP3": "Conductor/Performer refinement",
	"TP4": "Interpreted, remixed, or otherwise modified by", "TPA": "Part of a set",
	"TPB": "Publisher", "TRC": "ISRC (International Standard Recording Code)", "TRD": "Recording dates",
	"TRK": "Track number/Position in set", "TSI": "Size", "TSS": "Software/hardware and settings used for encoding",
	"TT1": "Content group description", "TT2": "Title/Songname/Content description",
	"TT3": "Subtitle/Description refinement", "TXT": "Lyricist/text writer", "TXX": "User defined text information frame",
	"TYE": "Year", "UFI": "Unique file identifier", "ULT": "Unsychronized lyric/text transcription",
	"WAF": "Official audio file webpage", "WAR": "Official artist/performer webpage",
	"WAS": "Official audio source webpage", "WCM": "Commercial information",
	"WCP": "Copyright/Legal information", "WPB": "Publishers official webpage",
	"WXX": "User defined URL link frame",
	// ID3v2.3 / v2.4
	"AENC": "Audio encryption", "APIC": "Attached picture", "ASPI": "Audio seek point index",
	"CHAP": "Chapter", "CTOC": "Table of contents", "COMM": "Comments", "COMR": "Commercial frame",
	"ENCR": "Encryption method registration", "EQU2": "Equalisation (2)", "EQUA": "Equalization",
	"ETCO": "Event timing codes", "GEOB": "General encapsulated object", "GRID": "Group identification registration",
	"IPLS": "Involved people list", "LINK": "Linked information", "MCDI": "Music CD identifier",
	"MLLT": "MPEG location lookup table", "OWNE": "Ownership frame", "PRIV": "Private frame",
	"PCNT": "Play counter", "POPM": "Popularimeter", "POSS": "Position synchronisation frame",
	"RBUF": "Recommended buffer size", "RVA2": "Relative volume adjustment (2)", "RVAD": "Relative volume adjustment",
	"RVRB": "Reverb", "SEEK": "Seek frame", "SYLT": "Synchronized lyric/text", "SYTC": "Synchronized tempo codes",
	"TALB": "Album/Movie/Show title", "TBPM": "BPM (beats per minute)", "TCOM": "Composer",
	"TCON": "Content type", "TCOP": "Copyright message", "TDAT": "Date", "TDLY": "Playlist delay",
	"TDRC": "Recording time", "TDRL": "Release time", "TDTG": "Tagging time", "TENC": "Encoded by",
	"TEXT": "Lyricist/Text writer", "TFLT": "File type", "TIME": "Time", "TIPL": "Involved people list",
	"TIT1": "Content group description", "TIT2": "Title/songname/content description",
	"TIT3": "Subtitle/Description refinement", "TKEY": "Initial key", "TLAN": "Language(s)",
	"TLEN": "Length", "TMCL": "Musician credits list", "TMED": "Media type", "TMOO": "Mood",
	"TOAL": "Original album/movie/show title", "TOFN": "Original filename", "TOLY": "Original lyricist(s)/text writer(s)",
	"TOPE": "Original artist(s)/performer(s)", "TORY": "Original release year", "TOWN": "File owner/licensee",
	"TPE1": "Lead performer(s)/Soloist(s)", "TPE2": "Band/orchestra/accompaniment", "TPE3": "Conductor/performer refinement",
	"TPE4": "Interpreted, remixed, or otherwise modified by", "TPOS": "Part of a set", "TPRO": "Produced notice",
	"TPUB": "Publisher", "TRCK": "Track number/Position in set", "TRDA": "Recording dates",
	"TRSN": "Internet radio station name", "TRSO": "Internet radio station owner", "TSOA": "Album sort order",
	"TSOP": "Performer sort order", "TSOT": "Title sort order", "TSIZ": "Size",
	"TSRC": "ISRC (international standard recording code)", "TSSE": "Software/Hardware and settings used for encoding",
	"TSST": "Set subtitle", "TYER": "Year", "TXXX": "User defined text information frame",
	"UFID": "Unique file identifier", "USER": "Terms of use", "USLT": "Unsychronized lyric/text transcription",
	"WCOM": "Commercial information", "WCOP": "Copyright/Legal information", "WOAF": "Official audio file webpage",
	"WOAR": "Official artist/performer webpage", "WOAS": "Official audio source webpage",
	"WORS": "Official internet radio station homepage", "WPAY": "Payment", "WPUB": "Publishers official webpage",
	"WXXX": "User defined URL link frame",
}

func extractorsMoreID3(data []byte, args []any) ([]byte, error) {
	_ = args
	if len(data) < 10 || !bytes.Equal(data[:3], []byte("ID3")) {
		return nil, fmt.Errorf("No valid ID3 header.")
	}
	version := fmt.Sprintf("%d.%d", data[3], data[4])
	flags := strconv.Itoa(int(data[5]))
	size := extractorsMoreSyncsafe(data[6:10])
	if size > len(data) {
		return nil, fmt.Errorf("Truncated ID3 tag.")
	}
	pos := 10
	var b strings.Builder
	b.WriteString("{\n")
	b.WriteString(fmt.Sprintf("  \"Type\": %s,\n", extractorsMoreJSONString("ID3")))
	b.WriteString(fmt.Sprintf("  \"Version\": %s,\n", extractorsMoreJSONString(version)))
	b.WriteString(fmt.Sprintf("  \"Flags\": %s,\n", extractorsMoreJSONString(flags)))
	b.WriteString(fmt.Sprintf("  \"Size\": %s,\n", extractorsMoreJSONString(strconv.Itoa(size))))
	b.WriteString("  \"Tags\": {")

	first := true
	for pos+10 <= len(data) && pos < 10+size {
		id := strings.TrimRight(string(data[pos:pos+4]), "\x00")
		pos += 4
		if id == "\x00\x00\x00" || strings.Trim(id, "\x00") == "" {
			break
		}
		desc, known := extractorsMoreID3FrameDescriptions[id]
		if !known {
			return nil, fmt.Errorf("Unknown Frame Identifier: %s", id)
		}
		frameSize := extractorsMoreSyncsafe(data[pos : pos+4])
		pos += 6 // 4-byte size + 2 flag bytes
		if frameSize < 1 || pos+frameSize > len(data) {
			return nil, fmt.Errorf("Truncated ID3 frame.")
		}
		frameData := string(data[pos+1 : pos+frameSize])
		pos += frameSize
		if !first {
			b.WriteString(",")
		}
		first = false
		b.WriteString(fmt.Sprintf("\n    %s: {\n", extractorsMoreJSONString(id)))
		b.WriteString(fmt.Sprintf("      \"Size\": %s,\n", extractorsMoreJSONString(strconv.Itoa(frameSize))))
		b.WriteString(fmt.Sprintf("      \"Description\": %s,\n", extractorsMoreJSONString(desc)))
		b.WriteString(fmt.Sprintf("      \"Data\": %s\n", extractorsMoreJSONString(frameData)))
		b.WriteString("    }")
	}
	if !first {
		b.WriteString("\n  ")
	}
	b.WriteString("}\n}")
	return []byte(b.String()), nil
}

func extractorsMoreSyncsafe(b []byte) int {
	if len(b) < 4 {
		return 0
	}
	return int(b[0])<<21 | int(b[1])<<14 | int(b[2])<<7 | int(b[3])
}

func extractorsMoreJSONString(s string) string {
	out, _ := json.Marshal(s)
	return string(out)
}
