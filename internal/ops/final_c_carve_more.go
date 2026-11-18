package ops

import (
	"bytes"
	"compress/gzip"
	"encoding/binary"
	"io"
)

func finalCCarveMore(p []byte) (string, int, int, bool) {
	if end, ok := finalCCarveRAR(p); ok {
		return "rar", 5, end, true
	}
	if len(p) >= 6 && (string(p[:6]) == "GIF87a" || string(p[:6]) == "GIF89a") {
		if len(p) < 13 {
			return "gif", 0, 0, true
		}
		pos := 13
		if p[10]&128 != 0 {
			pos += 3 * (1 << uint((p[10]&7)+1))
		}
		for pos < len(p) {
			tag := p[pos]
			pos++
			if tag == 0x3b {
				return "gif", 0, pos, true
			}
			switch tag {
			case 0x2c:
				if pos+9 > len(p) {
					return "gif", 0, 0, true
				}
				packed := p[pos+8]
				pos += 9
				if packed&128 != 0 {
					pos += 3 * (1 << uint((packed&7)+1))
				}
				pos++
			case 0x21:
				pos++
			default:
				return "gif", 0, 0, true
			}
			for {
				if pos >= len(p) {
					return "gif", 0, 0, true
				}
				n := int(p[pos])
				pos++
				if n == 0 {
					break
				}
				pos += n
				if pos > len(p) {
					return "gif", 0, 0, true
				}
			}
		}
		return "gif", 0, 0, true
	}
	if bytes.HasPrefix(p, []byte("PK\x03\x04")) {
		for at := 4; at+22 <= len(p); {
			j := bytes.Index(p[at:], []byte("PK\x05\x06"))
			if j < 0 {
				break
			}
			at += j
			n := 22 + int(binary.LittleEndian.Uint16(p[at+20:]))
			if n <= len(p)-at {
				end := at + n
				cd := uint64(binary.LittleEndian.Uint32(p[at+16:]))
				sz := uint64(binary.LittleEndian.Uint32(p[at+12:]))
				if cd+sz <= uint64(at) {
					return "zip", 5, end, true
				}
			}
			at++
		}
		return "zip", 5, 0, true
	}
	if len(p) >= 3 && bytes.Equal(p[:3], []byte{0x1f, 0x8b, 8}) {
		r := bytes.NewReader(p)
		z, e := gzip.NewReader(r)
		if e != nil {
			return "gz", 5, 0, true
		}
		z.Multistream(false)
		_, e = io.Copy(io.Discard, z)
		ce := z.Close()
		if e != nil || ce != nil {
			return "gz", 5, 0, true
		}
		return "gz", 5, len(p) - r.Len(), true
	}
	if bytes.HasPrefix(p, []byte("7z\xbc\xaf\x27\x1c")) {
		if len(p) < 32 {
			return "7z", 5, 0, true
		}
		off := binary.LittleEndian.Uint64(p[12:])
		size := binary.LittleEndian.Uint64(p[20:])
		if off <= uint64(len(p)-32) && size <= uint64(len(p)-32)-off {
			return "7z", 5, 32 + int(off+size), true
		}
		return "7z", 5, 0, true
	}
	if bytes.HasPrefix(p, []byte("OggS")) {
		pos := 0
		for pos+27 <= len(p) && string(p[pos:pos+4]) == "OggS" {
			segs := int(p[pos+26])
			if pos+27+segs > len(p) {
				break
			}
			size := 27 + segs
			for _, n := range p[pos+27 : pos+27+segs] {
				size += int(n)
			}
			if size > len(p)-pos {
				break
			}
			flags := p[pos+5]
			pos += size
			if flags&4 != 0 {
				return "ogg", 2, pos, true
			}
		}
		return "ogg", 2, 0, true
	}
	if bytes.HasPrefix(p, []byte("SQLite format 3\x00")) {
		if len(p) < 100 {
			return "sqlite", 6, 0, true
		}
		size := int(binary.BigEndian.Uint16(p[16:]))
		if size == 1 {
			size = 65536
		}
		pages := uint64(binary.BigEndian.Uint32(p[28:]))
		n := uint64(size) * pages
		if size >= 512 && size <= 65536 && size&(size-1) == 0 && pages > 0 && n <= uint64(len(p)) {
			return "sqlite", 6, int(n), true
		}
		return "sqlite", 6, 0, true
	}
	if len(p) >= 12 && string(p[4:8]) == "ftyp" {
		pos := 0
		hasData := false
		for pos+8 <= len(p) {
			n := uint64(binary.BigEndian.Uint32(p[pos:]))
			head := 8
			if n == 1 {
				if pos+16 > len(p) {
					break
				}
				n = binary.BigEndian.Uint64(p[pos+8:])
				head = 16
			} else if n == 0 {
				n = uint64(len(p) - pos)
			}
			if n < uint64(head) || n > uint64(len(p)-pos) {
				break
			}
			typ := string(p[pos+4 : pos+8])
			if typ == "mdat" {
				hasData = true
			}
			pos += int(n)
		}
		if hasData {
			return "mp4", 1, pos, true
		}
		return "mp4", 1, 0, true
	}
	if len(p) >= 4 && bytes.Equal(p[:4], []byte{0x7f, 'E', 'L', 'F'}) {
		return finalCCarveELF(p)
	}
	if len(p) >= 2 && string(p[:2]) == "MZ" {
		return finalCCarvePE(p)
	}
	if len(p) >= 4 && (string(p[:4]) == "II\x2a\x00" || string(p[:4]) == "MM\x00\x2a") {
		return finalCCarveTIFF(p)
	}
	if len(p) >= 4 && p[0] == 0xff && p[1]&0xe0 == 0xe0 {
		if end := finalCCarveMP3(p); end > 0 {
			return "mp3", 2, end, true
		}
	}
	if len(p) >= 10 && string(p[:3]) == "ID3" {
		end := finalCCarveMP3(p)
		return "mp3", 2, end, true
	}
	return "", 0, 0, false
}
func finalCCarveELF(p []byte) (string, int, int, bool) {
	if len(p) < 52 {
		return "elf", 4, 0, true
	}
	var order binary.ByteOrder
	if p[5] == 1 {
		order = binary.LittleEndian
	} else if p[5] == 2 {
		order = binary.BigEndian
	} else {
		return "elf", 4, 0, true
	}
	var phoff, shoff uint64
	var phnum, phsize, shnum, shsize int
	if p[4] == 1 {
		phoff = uint64(order.Uint32(p[28:]))
		shoff = uint64(order.Uint32(p[32:]))
		phsize = int(order.Uint16(p[42:]))
		phnum = int(order.Uint16(p[44:]))
		shsize = int(order.Uint16(p[46:]))
		shnum = int(order.Uint16(p[48:]))
	} else if p[4] == 2 && len(p) >= 64 {
		phoff = order.Uint64(p[32:])
		shoff = order.Uint64(p[40:])
		phsize = int(order.Uint16(p[54:]))
		phnum = int(order.Uint16(p[56:]))
		shsize = int(order.Uint16(p[58:]))
		shnum = int(order.Uint16(p[60:]))
	} else {
		return "elf", 4, 0, true
	}
	end := uint64(52)
	if p[4] == 2 {
		end = 64
	}
	for _, x := range []struct {
		off       uint64
		size, num int
		section   bool
	}{{phoff, phsize, phnum, false}, {shoff, shsize, shnum, true}} {
		if x.num == 0 {
			continue
		}
		if x.size < 32 || x.off > uint64(len(p)) || uint64(x.size*x.num) > uint64(len(p))-x.off {
			return "elf", 4, 0, true
		}
		if z := x.off + uint64(x.size*x.num); z > end {
			end = z
		}
		for j := 0; j < x.num; j++ {
			q := p[int(x.off)+j*x.size:]
			var off, size uint64
			if x.section {
				if order.Uint32(q[4:]) == 8 {
					continue
				}
				if p[4] == 1 {
					off = uint64(order.Uint32(q[16:]))
					size = uint64(order.Uint32(q[20:]))
				} else {
					if x.size < 40 {
						return "elf", 4, 0, true
					}
					off = order.Uint64(q[24:])
					size = order.Uint64(q[32:])
				}
			} else if p[4] == 1 {
				off = uint64(order.Uint32(q[4:]))
				size = uint64(order.Uint32(q[16:]))
			} else {
				if x.size < 40 {
					return "elf", 4, 0, true
				}
				off = order.Uint64(q[8:])
				size = order.Uint64(q[32:])
			}
			if off > uint64(len(p)) || size > uint64(len(p))-off {
				return "elf", 4, 0, true
			}
			if off+size > end {
				end = off + size
			}
		}
	}
	return "elf", 4, int(end), true
}
func finalCCarvePE(p []byte) (string, int, int, bool) {
	if len(p) < 64 {
		return "exe", 4, 0, true
	}
	off := uint64(binary.LittleEndian.Uint32(p[60:]))
	if off > uint64(len(p)) || uint64(len(p))-off < 24 || string(p[off:off+4]) != "PE\x00\x00" {
		return "exe", 4, 0, true
	}
	n := int(binary.LittleEndian.Uint16(p[off+6:]))
	opt := int(binary.LittleEndian.Uint16(p[off+20:]))
	start := off + 24 + uint64(opt)
	if start > uint64(len(p)) || uint64(n)*40 > uint64(len(p))-start {
		return "exe", 4, 0, true
	}
	end := start + uint64(n)*40
	for j := 0; j < n; j++ {
		q := p[int(start)+j*40:]
		sz := uint64(binary.LittleEndian.Uint32(q[16:]))
		at := uint64(binary.LittleEndian.Uint32(q[20:]))
		if at > uint64(len(p)) || sz > uint64(len(p))-at {
			return "exe", 4, 0, true
		}
		if at+sz > end {
			end = at + sz
		}
	}
	return "exe", 4, int(end), true
}
func finalCCarveTIFF(p []byte) (string, int, int, bool) {
	if len(p) < 8 {
		return "tiff", 0, 0, true
	}
	var o binary.ByteOrder = binary.BigEndian
	if p[0] == 'I' {
		o = binary.LittleEndian
	}
	pos := uint64(o.Uint32(p[4:]))
	if pos == 0 {
		return "tiff", 0, 0, true
	}
	end := uint64(8)
	seen := map[uint64]bool{}
	for pos != 0 {
		if seen[pos] || pos > uint64(len(p)) || uint64(len(p))-pos < 2 {
			return "tiff", 0, 0, true
		}
		seen[pos] = true
		n := uint64(o.Uint16(p[pos:]))
		if n > (uint64(len(p))-pos-2)/12 || pos+2+n*12+4 > uint64(len(p)) {
			return "tiff", 0, 0, true
		}
		if pos+2+n*12+4 > end {
			end = pos + 2 + n*12 + 4
		}
		fields := map[uint16][]uint64{}
		for j := uint64(0); j < n; j++ {
			q := p[pos+2+j*12:]
			tag := o.Uint16(q)
			typ := o.Uint16(q[2:])
			sizes := map[uint16]uint64{1: 1, 2: 1, 3: 2, 4: 4, 5: 8, 6: 1, 7: 1, 8: 2, 9: 4, 10: 8, 11: 4, 12: 8}
			size := sizes[typ] * uint64(o.Uint32(q[4:]))
			if size > 4 {
				at := uint64(o.Uint32(q[8:]))
				if at > uint64(len(p)) || size > uint64(len(p))-at {
					return "tiff", 0, 0, true
				}
				if at+size > end {
					end = at + size
				}
			}
			if tag == 273 || tag == 279 || tag == 324 || tag == 325 {
				if typ != 3 && typ != 4 {
					return "tiff", 0, 0, true
				}
				count := uint64(o.Uint32(q[4:]))
				width := sizes[typ]
				if count > uint64(len(p))/width {
					return "tiff", 0, 0, true
				}
				values := q[8:12]
				if size > 4 {
					at := uint64(o.Uint32(q[8:]))
					values = p[at : at+size]
				}
				for k := uint64(0); k < count; k++ {
					if typ == 3 {
						fields[tag] = append(fields[tag], uint64(o.Uint16(values[k*width:])))
					} else {
						fields[tag] = append(fields[tag], uint64(o.Uint32(values[k*width:])))
					}
				}
			}
		}
		for _, pair := range [][2]uint16{{273, 279}, {324, 325}} {
			offsets, lengths := fields[pair[0]], fields[pair[1]]
			if len(offsets) != len(lengths) {
				return "tiff", 0, 0, true
			}
			for k, at := range offsets {
				size := lengths[k]
				if at > uint64(len(p)) || size > uint64(len(p))-at {
					return "tiff", 0, 0, true
				}
				if at+size > end {
					end = at + size
				}
			}
		}
		pos = uint64(o.Uint32(p[pos+2+n*12:]))
	}
	return "tiff", 0, int(end), true
}
func finalCCarveMP3(p []byte) int {
	pos := 0
	tagged := len(p) >= 10 && string(p[:3]) == "ID3"
	if tagged {
		n := finalCSync(p[6:10])
		if n < 0 || n > len(p)-10 {
			return 0
		}
		pos = 10 + n
	}
	start := pos
	frames := 0
	for pos+4 <= len(p) {
		h := binary.BigEndian.Uint32(p[pos:])
		if h&0xffe00000 != 0xffe00000 {
			break
		}
		ver := (h >> 19) & 3
		layer := (h >> 17) & 3
		br := (h >> 12) & 15
		sr := (h >> 10) & 3
		if ver == 1 || layer != 1 || br == 0 || br == 15 || sr == 3 {
			break
		}
		rates := []int{44100, 48000, 32000}
		rate := rates[sr]
		if ver == 2 {
			rate /= 2
		} else if ver == 0 {
			rate /= 4
		}
		bitrate := []int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320}[br]
		factor := 144000
		if ver != 3 {
			bitrate = []int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160}[br]
			factor = 72000
		}
		size := factor*bitrate/rate + int(h>>9&1)
		if size > len(p)-pos {
			break
		}
		pos += size
		frames++
	}
	if pos == start || (!tagged && frames < 2) {
		return 0
	}
	if len(p)-pos >= 128 && string(p[pos:pos+3]) == "TAG" {
		pos += 128
	}
	return pos
}

func finalCCarveRAR(p []byte) (int, bool) {
	if bytes.HasPrefix(p, []byte("Rar!\x1a\x07\x01\x00")) {
		return finalCCarveRAR5(p), true
	}
	if !bytes.HasPrefix(p, []byte("Rar!\x1a\x07\x00")) {
		return 0, false
	}
	pos := 7
	for pos+7 <= len(p) {
		typ := p[pos+2]
		flags := binary.LittleEndian.Uint16(p[pos+3:])
		size := int(binary.LittleEndian.Uint16(p[pos+5:]))
		if size < 7 || size > len(p)-pos {
			return 0, true
		}
		extra := uint64(0)
		if flags&0x8000 != 0 {
			if size < 11 {
				return 0, true
			}
			extra = uint64(binary.LittleEndian.Uint32(p[pos+7:]))
		}
		if extra > uint64(len(p)-pos-size) {
			return 0, true
		}
		pos += size + int(extra)
		if typ == 0x7b {
			return pos, true
		}
	}
	return 0, true
}

// RAR5 header lengths and data sizes use little-endian base-128 integers.
func finalCCarveRAR5(p []byte) int {
	pos := 8
	read := func(at *int) (uint64, bool) {
		var n uint64
		for i := 0; i < 10; i++ {
			if *at >= len(p) {
				return 0, false
			}
			v := p[*at]
			*at++
			if i == 9 && v > 1 {
				return 0, false
			}
			n |= uint64(v&127) << uint(7*i)
			if v&128 == 0 {
				return n, true
			}
		}
		return 0, false
	}
	for pos+5 <= len(p) {
		at := pos + 4
		size, ok := read(&at)
		if !ok || size > uint64(len(p)-at) {
			return 0
		}
		end := at + int(size)
		typ, ok := read(&at)
		if !ok || at > end {
			return 0
		}
		flags, ok := read(&at)
		if !ok || at > end {
			return 0
		}
		if flags&1 != 0 {
			if _, ok = read(&at); !ok || at > end {
				return 0
			}
		}
		var data uint64
		if flags&2 != 0 {
			data, ok = read(&at)
			if !ok || at > end {
				return 0
			}
		}
		if data > uint64(len(p)-end) {
			return 0
		}
		pos = end + int(data)
		if typ == 5 {
			return pos
		}
	}
	return 0
}
