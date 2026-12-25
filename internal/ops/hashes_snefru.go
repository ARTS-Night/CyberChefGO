package ops

import (
	"context"
	"encoding/binary"
	"fmt"
	"hash"
	"math/bits"
	"sync"

	"cyberchefgo/internal/engine"
)

// Snefru 2.0 (2 and 4 rounds) and 2.5 (8 rounds), after Ralph Merkle's design
// as implemented by crypto-api, which upstream CyberChef uses.

var snefruSBoxes = sync.OnceValue(func() *[16][256]uint32 {
	index, digits := 0, 4
	digit := func() int {
		if digits < 0 {
			digits, index = 4, index+1
		}
		pow := [...]int32{1, 10, 100, 1000, 10000, 100000}
		d := int(snefruRandTable[index] % pow[digits+1] / pow[digits])
		digits--
		return d
	}
	number := func(low, high int) int {
		span := high - low + 1
		for {
			n, max := 0, 1
			for ; max < span; max *= 10 {
				n = n*10 + digit()
			}
			if n < max/span*span {
				return low + n%span
			}
		}
	}
	var box [16][256]uint32
	for i := range box {
		for row := range box[i] {
			box[i][row] = uint32(row) * 0x01010101
		}
		for col := 3; col >= 0; col-- {
			mask := uint32(0xff) << (col * 8)
			for row := 0; row < 255; row++ {
				other := number(row, 255)
				a, b := box[i][row], box[i][other]
				box[i][row] = a&^mask | b&mask
				box[i][other] = box[i][other]&^mask | a&mask
			}
		}
	}
	return &box
})

type snefru struct {
	words, rounds int
	state         [15]uint32
	block         []byte
	length        uint64
}

// newSnefru takes the digest size in bits (32 to 480 in steps of 32).
func newSnefru(size, rounds int) (hash.Hash, error) {
	if size < 32 || size > 480 || size%32 != 0 {
		return nil, fmt.Errorf("Snefru size must be a multiple of 32 between 32 and 480")
	}
	if rounds != 2 && rounds != 4 && rounds != 8 {
		return nil, fmt.Errorf("Snefru rounds must be 2, 4 or 8")
	}
	return &snefru{words: size / 32, rounds: rounds}, nil
}

func (s *snefru) Size() int      { return s.words * 4 }
func (s *snefru) BlockSize() int { return (16 - s.words) * 4 }
func (s *snefru) Reset()         { s.state, s.block, s.length = [15]uint32{}, s.block[:0], 0 }

func (s *snefru) Write(p []byte) (int, error) {
	n, size := len(p), s.BlockSize()
	s.length += uint64(n)
	for len(p) > 0 {
		take := min(size-len(s.block), len(p))
		s.block, p = append(s.block, p[:take]...), p[take:]
		if len(s.block) == size {
			s.compress()
		}
	}
	return n, nil
}

func (s *snefru) compress() {
	box := snefruSBoxes()
	var w [16]uint32
	copy(w[:], s.state[:s.words])
	for i := s.words; i < 16; i++ {
		w[i] = binary.BigEndian.Uint32(s.block[(i-s.words)*4:])
	}
	for i := 0; i < s.rounds*2; i += 2 {
		for _, shift := range [...]int{16, 8, 16, 24} {
			for n := 0; n < 16; n++ {
				e := box[i+n/2%2][w[n]&0xff]
				w[(n+15)&15] ^= e
				w[(n+1)&15] ^= e
			}
			for n := range w {
				w[n] = bits.RotateLeft32(w[n], -shift)
			}
		}
	}
	for i := 0; i < s.words; i++ {
		s.state[i] ^= w[15-i]
	}
	s.block = s.block[:0]
}

func (s *snefru) Sum(out []byte) []byte {
	c := *s
	size := c.BlockSize()
	c.block = append(make([]byte, 0, size), s.block...)
	// A partial block is zero padded; the bit length always gets its own block.
	if len(c.block) > 0 {
		c.block = append(c.block, make([]byte, size-len(c.block))...)
		c.compress()
	}
	c.block = append(c.block, make([]byte, size-8)...)
	c.block = binary.BigEndian.AppendUint64(c.block, s.length*8)
	c.compress()
	for i := 0; i < c.words; i++ {
		out = binary.BigEndian.AppendUint32(out, c.state[i])
	}
	return out
}

func registerSnefru(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Snefru", Name: "Snefru", Category: "Hashing",
		Description: "Snefru is a cryptographic hash function invented by Ralph Merkle in 1990. The original design was shown to be insecure; 8 rounds is the strengthened version.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "number", Value: float64(128), Min: floatPtr(32), Max: floatPtr(480)},
			{Name: "Rounds", Type: "option", Value: "8", Options: []string{"8", "4", "2"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			rounds := map[string]int{"8": 8, "4": 4, "2": 2}[engine.ArgString(args, 1, "8")]
			size := engine.ArgInt(args, 0, 128)
			if _, err := newSnefru(size, rounds); err != nil {
				return nil, err
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { h, _ := newSnefru(size, rounds); return h }, "Hex")
		},
	})
}
