package ops

import (
	"fmt"

	"cyberchefgo/internal/engine"
)

var compressionMoreLZStringFormats = []string{"default", "UTF16", "Base64"}

const compressionMoreBase64Alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/="

func compressionMoreLZStringFormat(args []any) string {
	format := engine.ArgString(args, 0, "default")
	for _, candidate := range compressionMoreLZStringFormats {
		if format == candidate {
			return format
		}
	}
	return "default"
}

// compressionMoreLZStringCompress implements the lz-string dictionary coder.
// Input and output are sequences of UTF-16 code units, matching JavaScript
// string semantics.
func compressionMoreLZStringCompress(input []uint16, format string) ([]uint16, error) {
	writer := &compressionMoreBitWriter{bitsPerChar: 16}
	switch format {
	case "default":
		writer.bitsPerChar = 16
	case "UTF16":
		writer.bitsPerChar = 15
	case "Base64":
		writer.bitsPerChar = 6
	default:
		return nil, fmt.Errorf("unknown LZString format %q", format)
	}

	dictionary := make(map[string]int)
	toCreate := make(map[string]bool)
	dictSize := 3
	enlargeIn := 2
	numBits := 2
	w := []uint16{}

	// emitClear writes the one-bit prefix and the literal character which
	// have not yet been assigned a dictionary code.
	emitClear := func(c uint16) {
		if c < 256 {
			writer.write(0, numBits)
			writer.write(int(c), 8)
		} else {
			writer.write(1, 1)
			writer.write(0, numBits-1)
			writer.write(int(c), 16)
		}
		enlargeIn--
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
		delete(toCreate, compressionMoreLZStringKey([]uint16{c}))
	}
	tick := func() {
		enlargeIn--
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}

	for _, c := range input {
		cKey := compressionMoreLZStringKey([]uint16{c})
		if _, exists := dictionary[cKey]; !exists {
			dictionary[cKey] = dictSize
			dictSize++
			toCreate[cKey] = true
		}
		wc := append(append([]uint16(nil), w...), c)
		if _, exists := dictionary[compressionMoreLZStringKey(wc)]; exists {
			w = wc
			continue
		}
		if toCreate[compressionMoreLZStringKey(w)] {
			emitClear(w[0])
		} else {
			writer.write(dictionary[compressionMoreLZStringKey(w)], numBits)
		}
		tick()
		dictionary[compressionMoreLZStringKey(wc)] = dictSize
		dictSize++
		w = []uint16{c}
	}
	if len(w) > 0 {
		if toCreate[compressionMoreLZStringKey(w)] {
			emitClear(w[0])
		} else {
			writer.write(dictionary[compressionMoreLZStringKey(w)], numBits)
		}
		tick()
	}
	writer.write(2, numBits) // end of stream
	writer.flush()

	values := writer.out
	var out []uint16
	switch format {
	case "default":
		out = values
	case "UTF16":
		out = make([]uint16, 0, len(values)+1)
		for _, v := range values {
			out = append(out, v+32)
		}
		out = append(out, 0x20) // terminating space
	case "Base64":
		out = make([]uint16, 0, len(values))
		for _, v := range values {
			out = append(out, uint16(compressionMoreBase64Alphabet[v]))
		}
		for len(out)%4 != 0 {
			out = append(out, '=')
		}
	}
	return out, nil
}

// compressionMoreLZStringDecompress reverses the dictionary coder.
func compressionMoreLZStringDecompress(units []uint16, format string) ([]uint16, error) {
	var reset uint16
	var decode func(uint16) uint16
	switch format {
	case "default":
		reset = 32768
		decode = func(u uint16) uint16 { return u }
	case "UTF16":
		reset = 16384
		decode = func(u uint16) uint16 {
			if u < 32 {
				return 0
			}
			return u - 32
		}
	case "Base64":
		reset = 32
		decode = func(u uint16) uint16 {
			if idx := compressionMoreBase64Index(byte(u)); idx >= 0 {
				return uint16(idx)
			}
			return 0
		}
	default:
		return nil, fmt.Errorf("unknown LZString format %q", format)
	}
	return compressionMoreLZStringCoreDecompress(units, reset, decode, engine.MaxTextInput)
}

type compressionMoreBitWriter struct {
	bitsPerChar int
	val         uint16
	pos         int
	out         []uint16
}

func (w *compressionMoreBitWriter) write(v int, n int) {
	for i := 0; i < n; i++ {
		w.val = (w.val << 1) | uint16(v&1)
		v >>= 1
		if w.pos == w.bitsPerChar-1 {
			w.out = append(w.out, w.val)
			w.val = 0
			w.pos = 0
		} else {
			w.pos++
		}
	}
}

func (w *compressionMoreBitWriter) flush() {
	for {
		w.val <<= 1
		if w.pos == w.bitsPerChar-1 {
			w.out = append(w.out, w.val)
			return
		}
		w.pos++
	}
}

func compressionMoreLZStringKey(units []uint16) string {
	b := make([]byte, len(units)*2)
	for i, u := range units {
		b[i*2] = byte(u)
		b[i*2+1] = byte(u >> 8)
	}
	return string(b)
}

type compressionMoreBitReader struct {
	units    []uint16
	length   int
	reset    uint16
	decode   func(uint16) uint16
	val      uint16
	position uint16
	index    int
}

func (r *compressionMoreBitReader) nextValue(i int) uint16 {
	if i >= r.length {
		return 0
	}
	return r.decode(r.units[i])
}

func (r *compressionMoreBitReader) readBits(n int) int {
	bits := 0
	power := 1
	for power != 1<<n {
		resb := r.val & r.position
		r.position >>= 1
		if r.position == 0 {
			r.position = r.reset
			r.val = r.nextValue(r.index)
			r.index++
		}
		if resb > 0 {
			bits |= power
		}
		power <<= 1
	}
	return bits
}

func compressionMoreLZStringCoreDecompress(units []uint16, reset uint16, decode func(uint16) uint16, max int64) ([]uint16, error) {
	r := &compressionMoreBitReader{units: units, length: len(units), reset: reset, decode: decode}
	r.val = r.nextValue(0)
	r.position = reset
	r.index = 1

	dictionary := make([][]uint16, 4)
	dictionary[0] = []uint16{0}
	dictionary[1] = []uint16{1}
	dictionary[2] = []uint16{2}
	dictSize := 4
	enlargeIn := 4
	numBits := 3

	set := func(idx int, value []uint16) {
		for len(dictionary) <= idx {
			dictionary = append(dictionary, nil)
		}
		dictionary[idx] = value
	}
	tick := func() {
		enlargeIn--
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}

	first := r.readBits(2)
	var w []uint16
	switch first {
	case 0:
		w = []uint16{uint16(r.readBits(8))}
	case 1:
		w = []uint16{uint16(r.readBits(16))}
	case 2:
		return nil, nil
	default:
		return nil, fmt.Errorf("LZString: invalid stream header")
	}
	set(3, w)
	result := append([]uint16(nil), w...)

	for {
		if r.index > r.length {
			return nil, fmt.Errorf("LZString: truncated compressed data")
		}
		code := r.readBits(numBits)
		var c int
		switch code {
		case 0:
			c = dictSize
			set(dictSize, []uint16{uint16(r.readBits(8))})
			dictSize++
			tick()
		case 1:
			c = dictSize
			set(dictSize, []uint16{uint16(r.readBits(16))})
			dictSize++
			tick()
		case 2:
			return result, nil
		default:
			c = code
		}
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}

		var entry []uint16
		if c < len(dictionary) && dictionary[c] != nil {
			entry = dictionary[c]
		} else if c == dictSize {
			entry = append(append([]uint16(nil), w...), w[0])
		} else {
			return nil, fmt.Errorf("LZString: invalid dictionary code %d", c)
		}
		result = append(result, entry...)
		if int64(len(result)) > max {
			return nil, fmt.Errorf("LZString: decompressed output exceeds %d code units", max)
		}
		if dictSize > 1<<20 {
			return nil, fmt.Errorf("LZString: dictionary grew too large")
		}
		next := append(append([]uint16(nil), w...), entry[0])
		set(dictSize, next)
		dictSize++
		tick()
		w = entry
		if enlargeIn == 0 {
			enlargeIn = 1 << numBits
			numBits++
		}
	}
}

func compressionMoreBase64Index(c byte) int {
	for i := 0; i < len(compressionMoreBase64Alphabet); i++ {
		if compressionMoreBase64Alphabet[i] == c {
			return i
		}
	}
	return 0
}

// compressionMoreUTF8ToUnits decodes UTF-8, including WTF-8 encodings of lone
// surrogates, into UTF-16 code units. Astral code points become surrogate
// pairs, matching JavaScript string indexing.
func compressionMoreUTF8ToUnits(data []byte) ([]uint16, error) {
	units := make([]uint16, 0, len(data))
	for i := 0; i < len(data); {
		b := data[i]
		switch {
		case b < 0x80:
			units = append(units, uint16(b))
			i++
		case b&0xE0 == 0xC0 && i+1 < len(data) && data[i+1]&0xC0 == 0x80:
			units = append(units, uint16(b&0x1F)<<6|uint16(data[i+1]&0x3F))
			i += 2
		case b&0xF0 == 0xE0 && i+2 < len(data) && data[i+1]&0xC0 == 0x80 && data[i+2]&0xC0 == 0x80:
			units = append(units, uint16(b&0x0F)<<12|uint16(data[i+1]&0x3F)<<6|uint16(data[i+2]&0x3F))
			i += 3
		case b&0xF8 == 0xF0 && i+3 < len(data) && data[i+1]&0xC0 == 0x80 && data[i+2]&0xC0 == 0x80 && data[i+3]&0xC0 == 0x80:
			cp := uint32(b&0x07)<<18 | uint32(data[i+1]&0x3F)<<12 | uint32(data[i+2]&0x3F)<<6 | uint32(data[i+3]&0x3F)
			cp -= 0x10000
			units = append(units, uint16(0xD800+(cp>>10)), uint16(0xDC00+(cp&0x3FF)))
			i += 4
		default:
			units = append(units, uint16(b))
			i++
		}
	}
	return units, nil
}

// compressionMoreUnitsToUTF8 encodes code units as UTF-8. Valid surrogate
// pairs become a single four-byte code point; lone surrogates keep their
// three-byte WTF-8 form so roundtrips remain byte-for-byte lossless.
func compressionMoreUnitsToUTF8(units []uint16) []byte {
	out := make([]byte, 0, len(units))
	for i := 0; i < len(units); i++ {
		u := units[i]
		if u >= 0xD800 && u <= 0xDBFF && i+1 < len(units) && units[i+1] >= 0xDC00 && units[i+1] <= 0xDFFF {
			cp := 0x10000 + (uint32(u)-0xD800)<<10 + (uint32(units[i+1]) - 0xDC00)
			out = append(out, byte(0xF0|cp>>18), byte(0x80|(cp>>12)&0x3F), byte(0x80|(cp>>6)&0x3F), byte(0x80|cp&0x3F))
			i++
			continue
		}
		switch {
		case u < 0x80:
			out = append(out, byte(u))
		case u < 0x800:
			out = append(out, byte(0xC0|u>>6), byte(0x80|u&0x3F))
		default:
			out = append(out, byte(0xE0|u>>12), byte(0x80|(u>>6)&0x3F), byte(0x80|u&0x3F))
		}
	}
	return out
}
