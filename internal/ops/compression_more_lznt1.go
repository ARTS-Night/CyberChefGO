package ops

import (
	"encoding/binary"
	"fmt"
)

// compressionMoreLZNT1 decompresses the MS-XCA LZNT1 stream format. The input
// consists of independently decodable chunks of at most 4096 output bytes. A
// chunk header's top bit selects compressed vs. stored data; the low 12 bits
// store (payload length - 1). In a compressed chunk, each tag byte describes
// eight symbols: a clear bit is a literal byte and a set bit is a two-byte
// back-reference whose offset/length widths grow with the current position
// inside the chunk.
func compressionMoreLZNT1(in []byte, max int64) ([]byte, error) {
	const (
		compressedFlag = 1 << 15
		sizeMask       = (1 << 12) - 1
	)
	cap := max
	if ratio := int64(len(in)) * int64(100); ratio > 0 && ratio < cap {
		cap = ratio
	}
	out := make([]byte, 0, len(in)*2)
	i := 0
	for i+2 <= len(in) {
		chunkStart := i
		header := binary.LittleEndian.Uint16(in[i : i+2])
		i += 2
		size := int(header & sizeMask)
		if size == 0 {
			break // terminator chunk
		}
		blockEnd := chunkStart + size + 3
		if blockEnd > len(in) {
			return nil, fmt.Errorf("LZNT1: truncated chunk at offset %d", chunkStart)
		}

		if header&compressedFlag != 0 {
			chunkOutStart := len(out)
			for i < blockEnd {
				if i >= len(in) {
					return nil, fmt.Errorf("LZNT1: truncated tag byte")
				}
				tag := in[i]
				i++
				for bit := 0; bit < 8 && i < blockEnd; bit++ {
					if tag&1 == 0 {
						if i >= len(in) || i >= blockEnd {
							return nil, fmt.Errorf("LZNT1: truncated literal")
						}
						out = append(out, in[i])
						i++
					} else {
						if i+2 > len(in) || i+2 > blockEnd {
							return nil, fmt.Errorf("LZNT1: truncated back-reference")
						}
						pointer := binary.LittleEndian.Uint16(in[i : i+2])
						i += 2
						if len(out) < chunkOutStart+1 {
							return nil, fmt.Errorf("LZNT1: back-reference before any output")
						}
						displacement := compressionMoreDisplacement(uint16(len(out) - chunkOutStart - 1))
						symbolOffset := int(pointer>>(12-displacement)) + 1
						symbolLength := int(pointer&(0xFFF>>displacement)) + 3
						start := len(out) - symbolOffset
						for j := 0; j < symbolLength; j++ {
							idx := start + j
							if idx < 0 || idx >= len(out) {
								return nil, fmt.Errorf("LZNT1: back-reference out of range")
							}
							out = append(out, out[idx])
						}
					}
					tag >>= 1
					if int64(len(out)) > cap {
						return nil, fmt.Errorf("LZNT1: decompressed output exceeds %d bytes", cap)
					}
				}
			}
		} else {
			if i+size+1 > len(in) {
				return nil, fmt.Errorf("LZNT1: truncated stored chunk")
			}
			out = append(out, in[i:i+size+1]...)
			i += size + 1
			if int64(len(out)) > cap {
				return nil, fmt.Errorf("LZNT1: decompressed output exceeds %d bytes", cap)
			}
		}
	}
	return out, nil
}

// compressionMoreDisplacement counts how many right shifts are needed before
// offset drops below 16. It determines how the 12-bit match word is split
// between offset and length bits.
func compressionMoreDisplacement(offset uint16) uint16 {
	var result uint16
	for offset >= 0x10 {
		offset >>= 1
		result++
	}
	return result
}
