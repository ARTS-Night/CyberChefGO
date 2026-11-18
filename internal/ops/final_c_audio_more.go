package ops

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"strings"
)

func finalCAudioExtra(b []byte, t map[string]string) (string, bool, error) {
	if len(b) >= 4 && string(b[:4]) == "OggS" {
		pos := 0
		packet := make([]byte, 0, 1024)
		var serial uint32
		haveSerial := false
		for pos+27 <= len(b) {
			p := b[pos:]
			if string(p[:4]) != "OggS" || p[4] != 0 {
				return "ogg", true, fmt.Errorf("invalid Ogg page")
			}
			n := int(p[26])
			if len(p) < 27+n {
				return "ogg", true, fmt.Errorf("truncated Ogg page")
			}
			size := 0
			for _, x := range p[27 : 27+n] {
				size += int(x)
			}
			if size > len(p)-27-n {
				return "ogg", true, fmt.Errorf("truncated Ogg data")
			}
			s := binary.LittleEndian.Uint32(p[14:])
			if !haveSerial {
				serial = s
				haveSerial = true
			}
			if s == serial {
				off := 27 + n
				for _, x := range p[27 : 27+n] {
					if len(packet)+int(x) > 4<<20 {
						return "ogg", true, fmt.Errorf("Ogg metadata packet too large")
					}
					packet = append(packet, p[off:off+int(x)]...)
					off += int(x)
					if x < 255 {
						if bytes.HasPrefix(packet, []byte("\x03vorbis")) {
							if e := finalCVorbis(packet[7:], t); e != nil {
								return "ogg", true, e
							}
							return "ogg", true, nil
						}
						if bytes.HasPrefix(packet, []byte("OpusTags")) {
							if e := finalCVorbis(packet[8:], t); e != nil {
								return "ogg", true, e
							}
							return "opus", true, nil
						}
						packet = packet[:0]
					}
				}
			}
			pos += 27 + n + size
		}
		return "ogg", true, nil
	}
	if len(b) >= 12 && string(b[4:8]) == "ftyp" {
		if e := finalCMP4Atoms(b, t, 0, false); e != nil {
			return "mp4", true, e
		}
		return "mp4", true, nil
	}
	return "", false, nil
}
func finalCMP4Atoms(p []byte, t map[string]string, depth int, inItem bool) error {
	if depth > 12 {
		return fmt.Errorf("MP4 nesting too deep")
	}
	for len(p) >= 8 {
		size := uint64(binary.BigEndian.Uint32(p))
		head := 8
		if size == 1 {
			if len(p) < 16 {
				return fmt.Errorf("truncated MP4 atom")
			}
			size = binary.BigEndian.Uint64(p[8:])
			head = 16
		} else if size == 0 {
			size = uint64(len(p))
		}
		if size < uint64(head) || size > uint64(len(p)) {
			return fmt.Errorf("invalid MP4 atom size")
		}
		name := string(p[4:8])
		body := p[head:int(size)]
		if inItem && name == "data" && len(body) >= 8 {
			kind := binary.BigEndian.Uint32(body[:4]) & 0xffffff
			if kind == 1 || kind == 0 {
				t["value"] = strings.TrimRight(string(body[8:]), "\x00")
			}
		} else if name == "moov" || name == "udta" || name == "ilst" {
			if name == "ilst" {
				q := body
				for len(q) >= 8 {
					n := int(binary.BigEndian.Uint32(q))
					if n < 8 || n > len(q) {
						return fmt.Errorf("invalid MP4 tag")
					}
					item := map[string]string{}
					if e := finalCMP4Atoms(q[8:n], item, depth+1, true); e != nil {
						return e
					}
					if v, ok := item["value"]; ok {
						key := string(q[4:8])
						switch key {
						case "\xa9nam":
							key = "title"
						case "\xa9ART", "aART":
							key = "artist"
						case "\xa9alb":
							key = "album"
						case "\xa9day":
							key = "year"
						}
						t[key] = v
					}
					q = q[n:]
				}
			} else if e := finalCMP4Atoms(body, t, depth+1, false); e != nil {
				return e
			}
		} else if name == "meta" {
			if len(body) < 4 {
				return fmt.Errorf("invalid MP4 meta")
			}
			if e := finalCMP4Atoms(body[4:], t, depth+1, false); e != nil {
				return e
			}
		}
		p = p[int(size):]
	}
	return nil
}
