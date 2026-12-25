package ops

import (
	"context"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"

	"cyberchefgo/internal/engine"
)

// Ascon is a lightweight AEAD/hash family. CyberChef exposes the unkeyed
// Ascon-Hash256 and keyed Ascon-Mac variants from the Ascon v1.2
// specification. This implementation follows that specification directly.

// asconPermutation applies the Ascon permutation with the given number of
// rounds (12 or a smaller reduced-round variant) to the five state words.
func asconPermutation(x [5]uint64, rounds int) [5]uint64 {
	for round := 12 - rounds; round < 12; round++ {
		// Round constant addition.
		x[2] ^= uint64(0xf0 - round*0x10 + round)

		// Substitution layer (5-bit S-box applied bitwise).
		x[0] ^= x[4]
		x[4] ^= x[3]
		x[2] ^= x[1]
		var t [5]uint64
		for i := 0; i < 5; i++ {
			t[i] = (^x[i]) & x[(i+1)%5]
		}
		for i := 0; i < 5; i++ {
			x[i] ^= t[(i+1)%5]
		}
		x[1] ^= x[0]
		x[0] ^= x[4]
		x[3] ^= x[2]
		x[2] = ^x[2]

		// Linear diffusion layer (right rotations on a little-endian state).
		x[0] ^= bitsRotateRight64(x[0], 19) ^ bitsRotateRight64(x[0], 28)
		x[1] ^= bitsRotateRight64(x[1], 61) ^ bitsRotateRight64(x[1], 39)
		x[2] ^= bitsRotateRight64(x[2], 1) ^ bitsRotateRight64(x[2], 6)
		x[3] ^= bitsRotateRight64(x[3], 10) ^ bitsRotateRight64(x[3], 17)
		x[4] ^= bitsRotateRight64(x[4], 7) ^ bitsRotateRight64(x[4], 41)
	}
	return x
}

func bitsRotateRight64(x uint64, n uint) uint64 {
	return (x >> n) | (x << (64 - n))
}

// asconWord decodes eight bytes of an Ascon state as a little-endian uint64.
func asconWord(b []byte, offset int) uint64 {
	if offset >= len(b) {
		return 0
	}
	end := offset + 8
	if end > len(b) {
		end = len(b)
	}
	var v uint64
	for i, c := range b[offset:end] {
		v |= uint64(c) << (8 * uint(i))
	}
	return v
}

// asconXorLE xors a byte slice into the low bytes of a little-endian word.
func asconXorLE(word uint64, b []byte) uint64 {
	return word ^ asconWord(b, 0)
}

// hashesBAsconHash256 returns the Ascon-Hash256 digest of msg as lowercase hex.
func hashesBAsconHash256(msg []byte) string {
	// IV for Ascon-Hash256: version=2, pa=12, pb=12, taglen=256, rate=8.
	// Constructed little-endian in the five 64-bit state words.
	x := [5]uint64{
		asconWord([]byte{0x02, 0x00, 0xcc, 0x00, 0x01, 0x08, 0x00, 0x00}, 0),
		0, 0, 0, 0,
	}
	x = asconPermutation(x, 12)

	rate := 8
	padded := make([]byte, 0, len(msg)+rate)
	padded = append(padded, msg...)
	padded = append(padded, 0x01)
	for len(padded)%rate != 0 {
		padded = append(padded, 0)
	}
	for off := 0; off < len(padded); off += rate {
		x[0] ^= asconWord(padded, off)
		x = asconPermutation(x, 12)
	}

	var out [32]byte
	for i := 0; i < 4; i++ {
		binary.LittleEndian.PutUint64(out[i*8:], x[0])
		x = asconPermutation(x, 12)
	}
	return hex.EncodeToString(out[:])
}

// hashesBAsconMAC returns the 16-byte Ascon-Mac tag of msg under key as hex.
// CyberChef uses the NIST SP 800-232 Ascon-Mac construction.
func hashesBAsconMAC(key, msg []byte) string {
	const asconMacIV = uint64(0x0010200080cc0005)

	// Initial state: x0 = IV, x1 = K0, x2 = K1, x3 = x4 = 0 (little-endian).
	x := [5]uint64{
		asconMacIV,
		asconWord(key, 0),
		asconWord(key, 8),
		0,
		0,
	}
	x = asconPermutation(x, 12)

	// Absorb message in 8-byte words, cycling through x0..x3.
	pos, wordIdx := 0, 0
	for pos+8 <= len(msg) {
		x[wordIdx] ^= asconWord(msg, pos)
		wordIdx++
		if wordIdx == 4 {
			wordIdx = 0
			x = asconPermutation(x, 12)
		}
		pos += 8
	}

	// Final partial block and PAD(remaining) = 0x01 << (8 * remaining).
	remaining := len(msg) - pos
	var tail [8]byte
	if remaining > 0 {
		copy(tail[:], msg[pos:])
		x[wordIdx] ^= asconWord(tail[:], 0)
	}
	var pad [8]byte
	pad[remaining] = 0x01
	x[wordIdx] ^= asconWord(pad[:], 0)

	// Domain separation for Ascon-Mac.
	x[4] ^= 0x8000000000000000
	x = asconPermutation(x, 12)

	var out [16]byte
	binary.LittleEndian.PutUint64(out[0:], x[0])
	binary.LittleEndian.PutUint64(out[8:], x[1])
	return hex.EncodeToString(out[:])
}

func registerAscon(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Ascon_Hash", Name: "Ascon Hash", Category: "Hashing",
		Description: "Hashes data using the Ascon-Hash256 algorithm, as specified in the Ascon v1.2 hash and XOF specification.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				data, err := io.ReadAll(io.LimitReader(r, engine.Unlimited))
				if err != nil {
					return err
				}
				if len(data) > (64 << 20) {
					return fmt.Errorf("input exceeds materialization limit (%d bytes)", (64 << 20))
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				_, err = io.WriteString(w, hashesBAsconHash256(data))
				return err
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "Ascon_MAC", Name: "Ascon MAC", Category: "Hashing",
		Description: "Computes a message authentication code using the keyed Ascon-Mac function from the Ascon v1.2 specification.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Key", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": ""}, Options: []string{"Hex", "UTF8", "Latin1", "Base64"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
			if err != nil {
				return nil, fmt.Errorf("Ascon MAC key: %w", err)
			}
			if len(key) != 16 {
				return nil, fmt.Errorf("Ascon MAC key must be exactly 16 bytes, got %d", len(key))
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				data, err := io.ReadAll(io.LimitReader(r, engine.Unlimited))
				if err != nil {
					return err
				}
				if len(data) > (64 << 20) {
					return fmt.Errorf("input exceeds materialization limit (%d bytes)", (64 << 20))
				}
				if err := ctx.Err(); err != nil {
					return err
				}
				_, err = io.WriteString(w, hashesBAsconMAC(key, data))
				return err
			}), nil
		},
	})
}
