package ops

import (
	"bytes"
	"encoding/binary"
	"strings"
	"unicode/utf16"
)

// dataformat_bEncodeCharset encodes UTF-8 text using an official code page.
// UTF-7, UTF-16 and UTF-32 follow cptable's byte-level behaviour: no BOM is
// emitted and astral characters are written as UTF-16 surrogate pairs.
func dataformat_bEncodeCharset(cp int, text string) ([]byte, error) {
	switch cp {
	case 65001:
		return []byte(text), nil
	case 65000:
		return dataformat_bUTF7Encode(text), nil
	case 1200, 1201:
		units := utf16.Encode([]rune(text))
		out := make([]byte, 0, len(units)*2)
		for _, u := range units {
			if cp == 1200 {
				out = append(out, byte(u), byte(u>>8))
			} else {
				out = append(out, byte(u>>8), byte(u))
			}
		}
		return out, nil
	case 12000, 12001:
		var out bytes.Buffer
		var tmp [4]byte
		for _, r := range text {
			if cp == 12000 {
				binary.LittleEndian.PutUint32(tmp[:], uint32(r))
			} else {
				binary.BigEndian.PutUint32(tmp[:], uint32(r))
			}
			out.Write(tmp[:])
		}
		return out.Bytes(), nil
	}
	return dataformat_bSingleByteEncode(cp, text)
}

// dataformat_bDecodeCharset decodes bytes from an official code page to UTF-8.
func dataformat_bDecodeCharset(cp int, data []byte) (string, error) {
	switch cp {
	case 65001:
		return strings.ToValidUTF8(string(data), "\uFFFD"), nil
	case 65000:
		return dataformat_bUTF7Decode(data), nil
	case 1200, 1201:
		if cp == 1200 && len(data) >= 2 && data[0] == 0xff && data[1] == 0xfe {
			data = data[2:]
		}
		if cp == 1201 && len(data) >= 2 && data[0] == 0xfe && data[1] == 0xff {
			data = data[2:]
		}
		units := make([]uint16, 0, len(data)/2)
		for i := 0; i+1 < len(data); i += 2 {
			if cp == 1200 {
				units = append(units, uint16(data[i])|uint16(data[i+1])<<8)
			} else {
				units = append(units, uint16(data[i])<<8|uint16(data[i+1]))
			}
		}
		return string(utf16.Decode(units)), nil
	case 12000, 12001:
		if cp == 12000 && len(data) >= 4 && data[0] == 0xff && data[1] == 0xfe && data[2] == 0 && data[3] == 0 {
			data = data[4:]
		}
		if cp == 12001 && len(data) >= 4 && data[0] == 0 && data[1] == 0 && data[2] == 0xfe && data[3] == 0xff {
			data = data[4:]
		}
		var b strings.Builder
		for i := 0; i+3 < len(data); i += 4 {
			var r uint32
			if cp == 12000 {
				r = uint32(data[i]) | uint32(data[i+1])<<8 | uint32(data[i+2])<<16 | uint32(data[i+3])<<24
			} else {
				r = uint32(data[i])<<24 | uint32(data[i+1])<<16 | uint32(data[i+2])<<8 | uint32(data[i+3])
			}
			if r > 0x10ffff || (r >= 0xd800 && r <= 0xdfff) {
				r = 0xfffd
			}
			b.WriteRune(rune(r))
		}
		return b.String(), nil
	}
	return dataformat_bSingleByteDecode(cp, data)
}
