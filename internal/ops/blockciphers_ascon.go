package ops

import (
	"context"
	"crypto/subtle"
	"cyberchefgo/internal/engine"
	"encoding/binary"
	"fmt"
	"math/bits"
	"strings"
)

// Ascon v1.2, the CAESAR/NIST submission (not the later SP 800-232 variant).
func blockciphersAsconPerm(s *[5]uint64, rounds int) {
	for i := 12 - rounds; i < 12; i++ {
		s[2] ^= uint64(0xf0 - 15*i)
		s[0] ^= s[4]
		s[4] ^= s[3]
		s[2] ^= s[1]
		var t [5]uint64
		for j := 0; j < 5; j++ {
			t[j] = ^s[j] & s[(j+1)%5]
		}
		for j := 0; j < 5; j++ {
			s[j] ^= t[(j+1)%5]
		}
		s[1] ^= s[0]
		s[0] ^= s[4]
		s[3] ^= s[2]
		s[2] = ^s[2]
		rot := [5][2]int{{19, 28}, {61, 39}, {1, 6}, {10, 17}, {7, 41}}
		for j := 0; j < 5; j++ {
			s[j] ^= bits.RotateLeft64(s[j], -rot[j][0]) ^ bits.RotateLeft64(s[j], -rot[j][1])
		}
	}
}
func blockciphersAscon(ctx context.Context, key, nonce, ad, input []byte, variant string, dec bool) ([]byte, error) {
	if len(key) != 16 || len(nonce) != 16 {
		return nil, fmt.Errorf("Ascon key and nonce must each be 16 bytes")
	}
	rate, rounds, iv := 8, 6, uint64(0x80400c0600000000)
	if variant == "Ascon-128a" {
		rate, rounds, iv = 16, 8, 0x80800c0800000000
	} else if variant != "Ascon-128" {
		return nil, fmt.Errorf("unknown Ascon variant %q", variant)
	}
	if dec && len(input) < 16 {
		return nil, fmt.Errorf("ciphertext has no authentication tag")
	}
	var tag []byte
	if dec {
		tag = input[len(input)-16:]
		input = input[:len(input)-16]
	}
	k0, k1 := binary.BigEndian.Uint64(key), binary.BigEndian.Uint64(key[8:])
	s := [5]uint64{iv, k0, k1, binary.BigEndian.Uint64(nonce), binary.BigEndian.Uint64(nonce[8:])}
	blockciphersAsconPerm(&s, 12)
	s[3] ^= k0
	s[4] ^= k1
	get := func(i int) byte { return byte(s[i/8] >> uint(56-8*(i%8))) }
	xor := func(i int, v byte) { s[i/8] ^= uint64(v) << uint(56-8*(i%8)) }
	if len(ad) > 0 {
		for len(ad) >= rate {
			for i := 0; i < rate; i++ {
				xor(i, ad[i])
			}
			blockciphersAsconPerm(&s, rounds)
			ad = ad[rate:]
			if e := ctx.Err(); e != nil {
				return nil, e
			}
		}
		for i, v := range ad {
			xor(i, v)
		}
		xor(len(ad), 0x80)
		blockciphersAsconPerm(&s, rounds)
	}
	s[4] ^= 1
	out := make([]byte, len(input))
	pos := 0
	for len(input)-pos >= rate {
		for i := 0; i < rate; i++ {
			v := input[pos+i]
			out[pos+i] = get(i) ^ v
			if dec {
				xor(i, out[pos+i])
			} else {
				xor(i, v)
			}
		}
		blockciphersAsconPerm(&s, rounds)
		pos += rate
		if e := ctx.Err(); e != nil {
			return nil, e
		}
	}
	for i, v := range input[pos:] {
		out[pos+i] = get(i) ^ v
		if dec {
			xor(i, out[pos+i])
		} else {
			xor(i, v)
		}
	}
	xor(len(input)-pos, 0x80)
	if rate == 8 {
		s[1] ^= k0
		s[2] ^= k1
	} else {
		s[2] ^= k0
		s[3] ^= k1
	}
	blockciphersAsconPerm(&s, 12)
	s[3] ^= k0
	s[4] ^= k1
	var computed [16]byte
	binary.BigEndian.PutUint64(computed[:8], s[3])
	binary.BigEndian.PutUint64(computed[8:], s[4])
	if dec {
		if subtle.ConstantTimeCompare(tag, computed[:]) != 1 {
			return nil, fmt.Errorf("Ascon authentication failed")
		}
		return out, nil
	}
	return append(out, computed[:]...), nil
}
func blockciphersRegisterAscon(reg *engine.Registry, dec bool) {
	action, inFmt, outFmt := "Encrypt", "Raw", "Hex"
	if dec {
		action, inFmt, outFmt = "Decrypt", "Hex", "Raw"
	}
	name := "Ascon " + action
	register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Encryption / Encoding", Description: "Ascon v1.2 authenticated encryption; tag is appended to ciphertext or provided separately for decryption.", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: "materialize", Ingredients: []engine.Ingredient{blockciphersToggle("Key", ""), blockciphersToggle("Nonce", ""), blockciphersToggle("Additional data", ""), blockciphersOption("Variant", "Ascon-128", "Ascon-128a"), blockciphersOption("Tag handling", "Append", "Separate"), blockciphersToggle("Tag", ""), blockciphersOption("Input", inFmt, outFmt), blockciphersOption("Output", outFmt, inFmt)}, Runner: blockciphersRunner(func(ctx context.Context, args []any, b []byte) ([]byte, error) {
		key, e := blockciphersBytes(args, 0, "")
		if e != nil {
			return nil, e
		}
		nonce, e := blockciphersBytes(args, 1, "")
		if e != nil {
			return nil, e
		}
		ad, e := blockciphersBytes(args, 2, "")
		if e != nil {
			return nil, e
		}
		handling := engine.ArgString(args, 4, "Append")
		if handling != "Append" && handling != "Separate" {
			return nil, fmt.Errorf("unknown tag handling")
		}
		if !dec && handling == "Separate" {
			return nil, fmt.Errorf("separate tag output is not available; choose Append")
		}
		b, e = blockciphersInput(b, engine.ArgString(args, 6, inFmt))
		if e != nil {
			return nil, e
		}
		if dec && handling == "Separate" {
			tag, e := blockciphersBytes(args, 5, "")
			if e != nil {
				return nil, e
			}
			if len(tag) != 16 {
				return nil, fmt.Errorf("tag must be 16 bytes")
			}
			b = append(b, tag...)
		}
		b, e = blockciphersAscon(ctx, key, nonce, ad, b, engine.ArgString(args, 3, "Ascon-128"), dec)
		if e != nil {
			return nil, e
		}
		return blockciphersOutput(b, engine.ArgString(args, 7, outFmt))
	})})
}
