package ops

import (
	"encoding/binary"
	"fmt"
)

const compressionMoreXpressMaxOutput = 32 << 20 // Windows XPRESS block maximum

// compressionMoreXpress decompresses the MS-XCA XPRESS plain LZ77 format.
// Groups of 32 flag bits (most significant first) select literals and matches.
// A match is an LE16 word with (offset-1) in its upper 13 bits and (length-3)
// in the low three bits. The length-7 form uses a shared nibble byte: the low
// nibble extends this match and the high nibble is saved for the next one.
func compressionMoreXpress(in []byte, max int64) ([]byte, error) {
	cap := int64(compressionMoreXpressMaxOutput)
	if max > 0 && max < cap {
		cap = max
	}
	if ratio := int64(len(in)) * 100; ratio > 0 && ratio < cap {
		cap = ratio
	}
	out := make([]byte, 0, len(in)*2)
	pending := -1 // offset of a shared-nibble byte whose high half is unused
	flags := uint32(0)
	flagsLeft := 0
	i := 0

	for {
		if flagsLeft == 0 {
			if len(in)-i < 4 {
				return nil, fmt.Errorf("XPRESS: truncated flag group")
			}
			flags = binary.LittleEndian.Uint32(in[i : i+4])
			i += 4
			flagsLeft = 32
		}
		flagsLeft--
		if flags&(1<<flagsLeft) == 0 {
			if i >= len(in) {
				return nil, fmt.Errorf("XPRESS: truncated literal")
			}
			out = append(out, in[i])
			i++
			if int64(len(out)) > cap {
				return nil, compressionMoreXpressTooLarge(cap)
			}
			continue
		}

		// A set flag with no input left is the end-of-data marker.
		if i >= len(in) {
			return out, nil
		}
		if len(in)-i < 2 {
			return nil, fmt.Errorf("XPRESS: truncated match")
		}
		word := binary.LittleEndian.Uint16(in[i : i+2])
		i += 2
		offset := int(word>>3) + 1
		length := int(word&7) + 3

		if word&7 == 7 {
			var nib int
			if pending == -1 {
				if i >= len(in) {
					return nil, fmt.Errorf("XPRESS: truncated shared length nibble")
				}
				nib = int(in[i] & 0x0f)
				pending = i
				i++
			} else {
				nib = int(in[pending] >> 4)
				pending = -1
			}
			if nib == 15 {
				v, longForm, err := compressionMoreXpressReadLength(in, &i)
				if err != nil {
					return nil, err
				}
				if longForm {
					if v < 22 {
						return nil, fmt.Errorf("XPRESS: invalid raw match length")
					}
					length = v + 3
				} else {
					length = v + 25
				}
			} else {
				length = nib + 10
			}
		}

		if offset > 8192 || offset > len(out) {
			return nil, fmt.Errorf("XPRESS: match offset out of range")
		}
		if err := compressionMoreXpressAppendMatch(&out, offset, length, cap); err != nil {
			return nil, err
		}
	}
}

// compressionMoreXpressHuffman decompresses the MS-XCA XPRESS LZ77+Huffman
// format into exactly decompressedSize bytes. The first 256 input bytes hold
// 512 four-bit code lengths; canonical codes are then read MSB-first from a
// bit stream of little-endian 16-bit words starting at byte 256.
func compressionMoreXpressHuffman(in []byte, decompressedSize int, max int64) ([]byte, error) {
	cap := int64(compressionMoreXpressMaxOutput)
	if max > 0 && max < cap {
		cap = max
	}
	if decompressedSize <= 0 || int64(decompressedSize) > cap {
		return nil, fmt.Errorf("XPRESS: invalid decompressed size")
	}
	if len(in) < 256 {
		return nil, fmt.Errorf("XPRESS: truncated Huffman table")
	}

	lengths := make([]uint16, 512)
	for l := 0; l < 256; l++ {
		lengths[l*2] = uint16(in[l] & 0x0f)
		lengths[l*2+1] = uint16(in[l] >> 4)
	}

	const tableBits = 15
	table := make([]uint16, 1<<tableBits)
	entry := 0
	for l := 1; l <= tableBits; l++ {
		for s := 0; s < len(lengths); s++ {
			if lengths[s] != uint16(l) {
				continue
			}
			for k := 1 << (tableBits - l); k > 0; k-- {
				if entry >= len(table) {
					return nil, fmt.Errorf("XPRESS: oversubscribed Huffman codes")
				}
				table[entry] = uint16(s)
				entry++
			}
		}
	}
	if entry != len(table) {
		return nil, fmt.Errorf("XPRESS: Huffman codes do not form a complete prefix code")
	}

	i := 256
	var bits uint32
	nbits := 0
	refill := func() error {
		if len(in)-i < 2 {
			return fmt.Errorf("XPRESS: truncated bit stream")
		}
		bits |= uint32(binary.LittleEndian.Uint16(in[i:i+2])) << (16 - nbits)
		i += 2
		nbits += 16
		return nil
	}
	for nbits < 32 {
		if err := refill(); err != nil {
			return nil, err
		}
	}

	out := make([]byte, 0, decompressedSize)
	for {
		for nbits < tableBits {
			if err := refill(); err != nil {
				return nil, err
			}
		}
		sym := int(table[(bits>>17)&0x7fff])
		clen := int(lengths[sym])
		bits <<= clen
		nbits -= clen

		if sym < 256 {
			out = append(out, byte(sym))
			if len(out) > decompressedSize {
				return nil, fmt.Errorf("XPRESS: output exceeds declared size")
			}
			continue
		}

		if sym == 256 {
			// End of data; Microsoft decodes it as match(3, 1) mid-stream.
			if len(out) == decompressedSize {
				return out, nil
			}
			if len(out) == 0 || decompressedSize-len(out) < 3 {
				return nil, fmt.Errorf("XPRESS: corrupt end-of-data marker")
			}
			if err := compressionMoreXpressAppendMatch(&out, 1, 3, cap); err != nil {
				return nil, err
			}
			continue
		}

		width := (sym - 256) / 16
		length := (sym - 256) % 16
		if length == 15 {
			v, longForm, err := compressionMoreXpressReadLength(in, &i)
			if err != nil {
				return nil, err
			}
			if longForm {
				length = v + 3
			} else {
				length = v + 18
			}
		} else {
			length += 3
		}

		for nbits < width {
			if err := refill(); err != nil {
				return nil, err
			}
		}
		offset := 1 << width
		if width > 0 {
			offset += int((bits >> (32 - width)) & ((uint32(1) << width) - 1))
			bits <<= width
			nbits -= width
		}
		if offset > len(out) || len(out)+length > decompressedSize {
			return nil, fmt.Errorf("XPRESS: match out of range for declared size")
		}
		if err := compressionMoreXpressAppendMatch(&out, offset, length, cap); err != nil {
			return nil, err
		}
	}
}

// compressionMoreXpressReadLength reads the raw length extension used by the
// nibble-15 match forms. The returned boolean reports whether the long
// (255-prefixed) form was used; the two XPRESS variants add different biases
// depending on that form.
func compressionMoreXpressReadLength(in []byte, i *int) (int, bool, error) {
	if *i >= len(in) {
		return 0, false, fmt.Errorf("XPRESS: truncated raw length")
	}
	v := int(in[*i])
	*i++
	if v != 255 {
		return v, false, nil
	}
	if len(in)-*i < 2 {
		return 0, false, fmt.Errorf("XPRESS: truncated raw length")
	}
	v = int(binary.LittleEndian.Uint16(in[*i : *i+2]))
	*i += 2
	if v == 0 {
		if len(in)-*i < 4 {
			return 0, false, fmt.Errorf("XPRESS: truncated raw length")
		}
		lv := binary.LittleEndian.Uint32(in[*i : *i+4])
		*i += 4
		if lv > 1<<31 {
			return 0, false, fmt.Errorf("XPRESS: raw length too large")
		}
		v = int(lv)
	}
	return v, true, nil
}

func compressionMoreXpressAppendMatch(out *[]byte, offset, length int, cap int64) error {
	if offset <= 0 || offset > len(*out) || length <= 0 {
		return fmt.Errorf("XPRESS: invalid match")
	}
	if int64(len(*out)+length) > cap {
		return compressionMoreXpressTooLarge(cap)
	}
	start := len(*out) - offset
	for j := 0; j < length; j++ {
		*out = append(*out, (*out)[start+j])
	}
	return nil
}

func compressionMoreXpressTooLarge(cap int64) error {
	return fmt.Errorf("XPRESS: decompressed output exceeds %d bytes", cap)
}
