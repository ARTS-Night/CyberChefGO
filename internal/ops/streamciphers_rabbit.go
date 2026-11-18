package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math/bits"
	"strings"
)

type streamciphersRabbit struct {
	x, c  [8]uint32
	carry uint64
}

func (s *streamciphersRabbit) step() {
	a := [8]uint32{0x4d34d34d, 0xd34d34d3, 0x34d34d34, 0x4d34d34d, 0xd34d34d3, 0x34d34d34, 0x4d34d34d, 0xd34d34d3}
	var g [8]uint32
	for i := 0; i < 8; i++ {
		v := uint64(s.c[i]) + uint64(a[i]) + s.carry
		s.c[i] = uint32(v)
		s.carry = v >> 32
		u := uint64(s.x[i] + s.c[i])
		sq := u * u
		g[i] = uint32(sq) ^ uint32(sq>>32)
	}
	for i := 0; i < 8; i++ {
		if i%2 == 0 {
			s.x[i] = g[i] + bits.RotateLeft32(g[(i+7)%8], 16) + bits.RotateLeft32(g[(i+6)%8], 16)
		} else {
			s.x[i] = g[i] + bits.RotateLeft32(g[(i+7)%8], 8) + g[(i+6)%8]
		}
	}
}
func streamciphersRabbitInit(key, iv []byte, little bool) *streamciphersRabbit {
	var k [8]uint32
	for i := 0; i < 8; i++ {
		if little {
			k[i] = uint32(binary.LittleEndian.Uint16(key[2*i:]))
		} else {
			k[i] = uint32(binary.BigEndian.Uint16(key[14-2*i:]))
		}
	}
	s := new(streamciphersRabbit)
	for i := 0; i < 8; i++ {
		if i%2 == 0 {
			s.x[i] = k[(i+1)%8]<<16 | k[i]
			s.c[i] = k[(i+4)%8]<<16 | k[(i+5)%8]
		} else {
			s.x[i] = k[(i+5)%8]<<16 | k[(i+4)%8]
			s.c[i] = k[i]<<16 | k[(i+1)%8]
		}
	}
	for i := 0; i < 4; i++ {
		s.step()
	}
	for i := 0; i < 8; i++ {
		s.c[i] ^= s.x[(i+4)%8]
	}
	if len(iv) > 0 {
		v := append([]byte{}, iv...)
		if !little {
			for i, j := 0, 7; i < j; i, j = i+1, j-1 {
				v[i], v[j] = v[j], v[i]
			}
		}
		i0 := binary.LittleEndian.Uint32(v[:4])
		i2 := binary.LittleEndian.Uint32(v[4:])
		i1 := (i0 >> 16) | (i2 & 0xffff0000)
		i3 := (i2 << 16) | (i0 & 0xffff)
		for i, w := range []uint32{i0, i1, i2, i3, i0, i1, i2, i3} {
			s.c[i] ^= w
		}
		for i := 0; i < 4; i++ {
			s.step()
		}
	}
	return s
}
func (s *streamciphersRabbit) block(little bool) []byte {
	s.step()
	var w [8]uint16
	w[0] = uint16(s.x[0]) ^ uint16(s.x[5]>>16)
	w[1] = uint16(s.x[0]>>16) ^ uint16(s.x[3])
	w[2] = uint16(s.x[2]) ^ uint16(s.x[7]>>16)
	w[3] = uint16(s.x[2]>>16) ^ uint16(s.x[5])
	w[4] = uint16(s.x[4]) ^ uint16(s.x[1]>>16)
	w[5] = uint16(s.x[4]>>16) ^ uint16(s.x[7])
	w[6] = uint16(s.x[6]) ^ uint16(s.x[3]>>16)
	w[7] = uint16(s.x[6]>>16) ^ uint16(s.x[1])
	out := make([]byte, 16)
	for i := range w {
		binary.LittleEndian.PutUint16(out[2*i:], w[i])
	}
	if !little {
		for i, j := 0, 15; i < j; i, j = i+1, j-1 {
			out[i], out[j] = out[j], out[i]
		}
	}
	return out
}
func streamciphersRegisterRabbit(r *engine.Registry) {
	enc := []string{"Hex", "UTF8", "Latin1", "Base64"}
	streamciphersReg(r, "Rabbit", []engine.Ingredient{streamciphersToggle("Key", "Hex", enc), streamciphersToggle("IV", "Hex", enc), streamciphersOpt("Endianness", []string{"Big", "Little"}), streamciphersOpt("Input", []string{"Raw", "Hex"}), streamciphersOpt("Output", []string{"Raw", "Hex"})}, func(ctx context.Context, a []any, b []byte) ([]byte, error) {
		key, e := decodeToggleBytes(engine.ArgToggle(a, 0, "Hex", ""))
		if e != nil {
			return nil, e
		}
		iv, e := decodeToggleBytes(engine.ArgToggle(a, 1, "Hex", ""))
		if e != nil {
			return nil, e
		}
		if len(key) != 16 || len(iv) != 0 && len(iv) != 8 {
			return nil, fmt.Errorf("Rabbit requires a 16-byte key and a 0- or 8-byte IV")
		}
		if engine.ArgString(a, 3, "Raw") == "Hex" {
			b, e = hex.DecodeString(strings.Join(strings.Fields(string(b)), ""))
			if e != nil {
				return nil, e
			}
		}
		little := engine.ArgString(a, 2, "Big") == "Little"
		s := streamciphersRabbitInit(key, iv, little)
		for i := 0; i < len(b); i += 16 {
			if e = ctx.Err(); e != nil {
				return nil, e
			}
			block := s.block(little)
			n := len(b) - i
			if n > 16 {
				n = 16
			}
			offset := 0
			if !little && n < 16 {
				offset = 16 - n
			}
			for j := 0; j < n; j++ {
				b[i+j] ^= block[offset+j]
			}
		}
		if engine.ArgString(a, 4, "Raw") == "Hex" {
			return []byte(hex.EncodeToString(b)), nil
		}
		return b, nil
	})
}
