package ops

import (
	"encoding/binary"
	"hash"
	"math/bits"
)

// hashesAKeccakRotationOffsets holds the rho-step rotation offsets r[x,y]
// indexed as x+5*y for the 5x5 lane array of Keccak-f[1600].
var hashesAKeccakRotationOffsets = [25]int{
	0, 1, 62, 28, 27, // y = 0
	36, 44, 6, 55, 20, // y = 1
	3, 10, 43, 25, 39, // y = 2
	41, 45, 15, 21, 8, // y = 3
	18, 2, 61, 56, 14, // y = 4
}

// hashesAKeccakRoundConstants holds the 24 iota-step round constants of
// Keccak-f[1600] as specified in the Keccak reference and FIPS 202.
var hashesAKeccakRoundConstants = [24]uint64{
	0x0000000000000001,
	0x0000000000008082,
	0x800000000000808A,
	0x8000000080008000,
	0x000000000000808B,
	0x0000000080000001,
	0x8000000080008081,
	0x8000000000008009,
	0x000000000000008A,
	0x0000000000000088,
	0x0000000080008009,
	0x000000008000000A,
	0x000000008000808B,
	0x800000000000008B,
	0x8000000000008089,
	0x8000000000008003,
	0x8000000000008002,
	0x8000000000000080,
	0x000000000000800A,
	0x800000008000000A,
	0x8000000080008081,
	0x8000000000008080,
	0x0000000080000001,
	0x8000000080008008,
}

// hashesAKeccakSponge is a generic Keccak sponge. It implements hash.Hash for
// fixed-length SHA-3/legacy Keccak digests as well as extendable SHAKE output.
type hashesAKeccakSponge struct {
	state  [25]uint64
	block  [200]byte
	used   int
	rate   int
	size   int
	suffix byte
}

// hashesAKeccakPermute applies Keccak-f[1600] to a state of 25 little-endian
// 64-bit lanes (theta, rho, pi, chi, iota for 24 rounds).
func hashesAKeccakPermute(a *[25]uint64) {
	for round := 0; round < 24; round++ {
		// theta: parity of each column, mixed with a rotated neighbour column.
		var c [5]uint64
		for x := 0; x < 5; x++ {
			c[x] = a[x] ^ a[x+5] ^ a[x+10] ^ a[x+15] ^ a[x+20]
		}
		for x := 0; x < 5; x++ {
			d := c[(x+4)%5] ^ bits.RotateLeft64(c[(x+1)%5], 1)
			for y := 0; y < 5; y++ {
				a[x+5*y] ^= d
			}
		}

		// rho and pi: rotate each lane and move it to its new position.
		var b [25]uint64
		for y := 0; y < 5; y++ {
			for x := 0; x < 5; x++ {
				b[y+5*((2*x+3*y)%5)] = bits.RotateLeft64(a[x+5*y], hashesAKeccakRotationOffsets[x+5*y])
			}
		}

		// chi: non-linear layer over each row.
		for y := 0; y < 5; y++ {
			for x := 0; x < 5; x++ {
				a[x+5*y] = b[x+5*y] ^ ((^b[(x+1)%5+5*y]) & b[(x+2)%5+5*y])
			}
		}

		// iota: break the symmetry with the round constant.
		a[0] ^= hashesAKeccakRoundConstants[round]
	}
}

// newHashesASHA3 returns a SHA-3 or original Keccak hash for the requested
// digest size. legacyKeccak selects the original Keccak domain suffix 0x01
// instead of the FIPS 202 SHA-3 suffix 0x06; the capacity is always twice the
// digest length.
func newHashesASHA3(sizeBits int, legacyKeccak bool) hash.Hash {
	digestBits := sizeBits
	switch digestBits {
	case 224, 256, 384, 512:
	default:
		digestBits = 256
	}

	suffix := byte(0x06)
	if legacyKeccak {
		suffix = 0x01
	}

	return &hashesAKeccakSponge{
		rate:   (1600 - 2*digestBits) / 8,
		size:   digestBits / 8,
		suffix: suffix,
	}
}

// newHashesAShake returns a SHAKE128 or SHAKE256 extendable-output hash.
// capacityBits is CyberChef's Capacity argument: 128 selects SHAKE128 and 256
// selects SHAKE256. The value is a security strength, so the sponge capacity
// is twice that value (256 or 512 bits) and the rate is 1600 minus that
// capacity: 168 bytes for SHAKE128 and 136 bytes for SHAKE256. Suffix 0x1f
// marks a SHAKE sponge. outputBits is CyberChef's Size argument in bits,
// converted to whole bytes (rounded up), defaulting to 512 bits when
// non-positive.
func newHashesAShake(capacityBits int, outputBits int) hash.Hash {
	switch capacityBits {
	case 128, 256:
	default:
		capacityBits = 256
	}
	if outputBits <= 0 {
		outputBits = 512
	}

	return &hashesAKeccakSponge{
		rate:   (1600 - 2*capacityBits) / 8,
		size:   (outputBits + 7) / 8,
		suffix: 0x1f,
	}
}

func (d *hashesAKeccakSponge) Reset() {
	d.state = [25]uint64{}
	d.block = [200]byte{}
	d.used = 0
}

func (d *hashesAKeccakSponge) Size() int      { return d.size }
func (d *hashesAKeccakSponge) BlockSize() int { return d.rate }

func (d *hashesAKeccakSponge) absorbBlock(block []byte) {
	for i := 0; i < d.rate/8; i++ {
		d.state[i] ^= binary.LittleEndian.Uint64(block[i*8:])
	}
	hashesAKeccakPermute(&d.state)
}

func (d *hashesAKeccakSponge) Write(p []byte) (int, error) {
	n := len(p)
	for len(p) > 0 {
		take := d.rate - d.used
		if take > len(p) {
			take = len(p)
		}
		copy(d.block[d.used:], p[:take])
		d.used += take
		p = p[take:]
		if d.used == d.rate {
			d.absorbBlock(d.block[:d.rate])
			d.used = 0
		}
	}
	return n, nil
}

func (d *hashesAKeccakSponge) Sum(in []byte) []byte {
	c := *d

	// pad10*1 with the domain suffix in the first padding byte and the final
	// 1-bit in the last byte of the block.
	var padded [200]byte
	copy(padded[:], c.block[:c.used])
	padded[c.used] ^= c.suffix
	padded[c.rate-1] ^= 0x80
	c.absorbBlock(padded[:c.rate])

	out := make([]byte, c.size)
	for produced := 0; produced < len(out); {
		chunk := c.rate
		if chunk > len(out)-produced {
			chunk = len(out) - produced
		}
		for i := 0; i < chunk; i++ {
			out[produced+i] = byte(c.state[i/8] >> (8 * (i % 8)))
		}
		produced += chunk
		if produced < len(out) {
			hashesAKeccakPermute(&c.state)
		}
	}
	return append(in, out...)
}
