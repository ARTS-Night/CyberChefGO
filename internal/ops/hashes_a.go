package ops

import (
	"context"
	"encoding/hex"
	"fmt"
	"hash"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

// registerHashesA registers the official CyberChef hashing operations that
// were previously unsupported in this project. All implementations are local:
// this group adds no third-party modules.
func registerHashesA(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "MD2", Name: "MD2", Category: "Hashing",
		Description: "MD2 message digest with a configurable number of rounds (18 by default). This algorithm is obsolete.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Rounds", Type: "number", Value: float64(18), Min: floatPtr(0)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			rounds := engine.ArgInt(args, 0, 18)
			if rounds < 0 {
				return nil, fmt.Errorf("MD2 rounds must not be negative")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAMD2(rounds) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "MD4", Name: "MD4", Category: "Hashing",
		Description: "MD4 message digest. This algorithm is obsolete and collision prone.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, _ []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			return hashesAHashRunner(ctx, in, newHashesAMD4, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "MD6", Name: "MD6", Category: "Hashing",
		Description: "MD6 message digest. Size is in bits (0-512), Levels controls the Merkle-tree depth and Key is a plain UTF-8 string.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "number", Value: float64(256), Min: floatPtr(0), Max: floatPtr(512)},
			{Name: "Levels", Type: "number", Value: float64(64), Min: floatPtr(0)},
			{Name: "Key", Type: "string", Value: ""},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			size := engine.ArgInt(args, 0, 256)
			levels := engine.ArgInt(args, 1, 64)
			key := engine.ArgString(args, 2, "")
			data, err := materialize(ctx, in, env, env.MaxOutput)
			if err != nil {
				return nil, err
			}
			sum, err := hashesAMD6Sum(data, size, levels, key)
			if err != nil {
				return nil, fmt.Errorf("MD6: %w", err)
			}
			return engine.FromBytes([]byte(hex.EncodeToString(sum))), nil
		},
	})

	register(reg, engine.Operation{
		ID: "SHA0", Name: "SHA0", Category: "Hashing",
		Description: "The original 1993 SHA-0 digest, with a configurable round count (80 by default). Obsolete.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Rounds", Type: "number", Value: float64(80), Min: floatPtr(16)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			rounds := engine.ArgInt(args, 0, 80)
			if rounds < 16 {
				return nil, fmt.Errorf("SHA0 rounds must be at least 16")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesASHA0(rounds) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "SHA3", Name: "SHA3", Category: "Hashing",
		Description: "NIST SHA-3 (Keccak with the 0x06 domain suffix).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "option", Value: "512", Options: []string{"512", "384", "256", "224"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			size, err := strconv.Atoi(engine.ArgString(args, 0, "512"))
			if err != nil || size != 224 && size != 256 && size != 384 && size != 512 {
				return nil, fmt.Errorf("invalid SHA3 size")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesASHA3(size, false) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "SM3", Name: "SM3", Category: "Hashing",
		Description: "Chinese national standard SM3 hash with configurable output length and round count.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Length", Type: "number", Value: float64(256)},
			{Name: "Rounds", Type: "number", Value: float64(64), Min: floatPtr(16)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			length := engine.ArgInt(args, 0, 256)
			rounds := engine.ArgInt(args, 1, 64)
			if rounds < 16 {
				return nil, fmt.Errorf("SM3 rounds must be at least 16")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesASM3(length, rounds) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "Keccak", Name: "Keccak", Category: "Hashing",
		Description: "Original Keccak digest (pre-SHA-3 domain suffix 0x01).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "option", Value: "512", Options: []string{"512", "384", "256", "224"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			size, err := strconv.Atoi(engine.ArgString(args, 0, "512"))
			if err != nil || size != 224 && size != 256 && size != 384 && size != 512 {
				return nil, fmt.Errorf("invalid Keccak size")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesASHA3(size, true) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "Shake", Name: "Shake", Category: "Hashing",
		Description: "SHAKE extendable-output function. Capacity is 128 or 256 bits and Size is the output length in bits.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Capacity", Type: "option", Value: "256", Options: []string{"256", "128"}},
			{Name: "Size", Type: "number", Value: float64(512), Min: floatPtr(0)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			capacity, err := strconv.Atoi(engine.ArgString(args, 0, "256"))
			if err != nil || capacity != 128 && capacity != 256 {
				return nil, fmt.Errorf("invalid SHAKE capacity")
			}
			bits := engine.ArgInt(args, 1, 512)
			if bits < 0 {
				return nil, fmt.Errorf("SHAKE size must not be negative")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAShake(capacity, bits) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "RIPEMD", Name: "RIPEMD", Category: "Hashing",
		Description: "RIPEMD family digest: 128, 160, 256 or 320 bits.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "option", Value: "320", Options: []string{"320", "256", "160", "128"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			size, err := strconv.Atoi(engine.ArgString(args, 0, "320"))
			if err != nil {
				return nil, fmt.Errorf("invalid RIPEMD size")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesARIPEMD(size) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "HAS-160", Name: "HAS-160", Category: "Hashing",
		Description: "Korean HAS-160 digest with a configurable round count (80 by default).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Rounds", Type: "number", Value: float64(80), Min: floatPtr(1), Max: floatPtr(80)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			rounds := engine.ArgInt(args, 0, 80)
			if rounds < 1 || rounds > 80 {
				return nil, fmt.Errorf("HAS-160 rounds must be between 1 and 80")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAHAS160(rounds) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "Whirlpool", Name: "Whirlpool", Category: "Hashing",
		Description: "Whirlpool digest with selectable 2000/2001/2003 variant and 1-10 rounds.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Variant", Type: "option", Value: "Whirlpool", Options: []string{"Whirlpool", "Whirlpool-T", "Whirlpool-0"}},
			{Name: "Rounds", Type: "number", Value: float64(10), Min: floatPtr(1), Max: floatPtr(10)},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			variant := engine.ArgString(args, 0, "Whirlpool")
			rounds := engine.ArgInt(args, 1, 10)
			if rounds < 1 || rounds > 10 {
				return nil, fmt.Errorf("Whirlpool rounds must be between 1 and 10")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAWhirlpool(variant, rounds) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "Snefru", Name: "Snefru", Category: "Hashing",
		Description: "Snefru digest with 32-480 bit output (in 32-bit steps) and 2, 4 or 8 rounds.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size", Type: "number", Value: float64(128), Min: floatPtr(32), Max: floatPtr(480), Hint: "Multiple of 32"},
			{Name: "Rounds", Type: "option", Value: "8", Options: []string{"8", "4", "2"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			size := engine.ArgInt(args, 0, 128)
			rounds, err := strconv.Atoi(engine.ArgString(args, 1, "8"))
			if err != nil {
				return nil, fmt.Errorf("invalid Snefru rounds")
			}
			if size < 32 || size > 480 || size%32 != 0 {
				return nil, fmt.Errorf("Snefru size must be a multiple of 32 between 32 and 480")
			}
			if rounds != 2 && rounds != 4 && rounds != 8 {
				return nil, fmt.Errorf("Snefru rounds must be 2, 4 or 8")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesASnefru(size, rounds) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "GOST_Hash", Name: "GOST Hash", Category: "Hashing",
		Description: "GOST R 34.11-94 hash with selectable S-box, or GOST R 34.11-2012 (Streebog) with 256/512-bit output.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Algorithm", Type: "argSelector", Value: "GOST 28147 (1994)", Options: []string{"GOST 28147 (1994)", "GOST R 34.11 (Streebog, 2012)"}},
			{Name: "Digest length", Type: "option", Value: "256", Options: []string{"256", "512"}},
			{Name: "sBox", Type: "option", Value: "E-TEST", Options: []string{"E-TEST", "E-A", "E-B", "E-C", "E-D", "E-SC", "E-Z", "D-TEST", "D-A", "D-SC"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			algorithm := engine.ArgString(args, 0, "GOST 28147 (1994)")
			length := engine.ArgString(args, 1, "256")
			sBox := strings.ToUpper(engine.ArgString(args, 2, "E-TEST"))
			if algorithm == "GOST R 34.11 (Streebog, 2012)" || algorithm == "2012" {
				bits, err := strconv.Atoi(length)
				if err != nil || bits != 256 && bits != 512 {
					return nil, fmt.Errorf("invalid GOST digest length")
				}
				return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAStreebog(bits) }, "Hex")
			}
			if algorithm != "GOST 28147 (1994)" && algorithm != "1994" {
				return nil, fmt.Errorf("unsupported GOST algorithm %q", algorithm)
			}
			box, ok := hashesAGOSTSBoxes[sBox]
			if !ok {
				return nil, fmt.Errorf("unknown GOST S-box %q", sBox)
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAGOST94(&box) }, "Hex")
		},
	})

	register(reg, engine.Operation{
		ID: "Streebog", Name: "Streebog", Category: "Hashing",
		Description: "GOST R 34.11-2012 (Streebog) digest with 256 or 512-bit output.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Digest length", Type: "option", Value: "256", Options: []string{"256", "512"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			bits, err := strconv.Atoi(engine.ArgString(args, 0, "256"))
			if err != nil || bits != 256 && bits != 512 {
				return nil, fmt.Errorf("invalid Streebog digest length")
			}
			return hashesAHashRunner(ctx, in, func() hash.Hash { return newHashesAStreebog(bits) }, "Hex")
		},
	})

	registerBlake2(reg)
	registerBlake3(reg)
}

func registerBlake2(reg *engine.Registry) {
	for _, op := range []struct {
		id, name string
		maxKey   int
		sizes    []string
		newHash  func(int, []byte) hash.Hash
	}{
		{id: "BLAKE2b", name: "BLAKE2b", maxKey: 64, sizes: []string{"512", "384", "256", "160", "128"}, newHash: newHashesABLAKE2b},
		{id: "BLAKE2s", name: "BLAKE2s", maxKey: 32, sizes: []string{"256", "160", "128"}, newHash: newHashesABLAKE2s},
	} {
		id, name, maxKey := op.id, op.name, op.maxKey
		sizes := append([]string(nil), op.sizes...)
		newHash := op.newHash
		register(reg, engine.Operation{
			ID: id, Name: name, Category: "Hashing",
			Description: fmt.Sprintf("%s digest with optional key (up to %d bytes) and Hex, Base64 or raw output.", name, maxKey),
			Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
			Ingredients: []engine.Ingredient{
				{Name: "Size", Type: "option", Value: sizes[0], Options: sizes},
				{Name: "Output Encoding", Type: "option", Value: "Hex", Options: []string{"Hex", "Base64", "Raw"}},
				{Name: "Key", Type: "toggleString", Value: map[string]any{"option": "UTF8", "string": ""}, Options: []string{"UTF8", "Decimal", "Base64", "Hex", "Latin1"}},
			},
			Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
				sizeBits, err := strconv.Atoi(engine.ArgString(args, 0, sizes[0]))
				if err != nil || sizeBits <= 0 || sizeBits%8 != 0 {
					return nil, fmt.Errorf("invalid %s size", name)
				}
				encoding := engine.ArgString(args, 1, "Hex")
				if encoding != "Hex" && encoding != "Base64" && encoding != "Raw" {
					return nil, fmt.Errorf("unsupported %s output encoding %q", name, encoding)
				}
				key, err := decodeToggleBytes(engine.ArgToggle(args, 2, "UTF8", ""))
				if err != nil {
					return nil, fmt.Errorf("%s key: %w", name, err)
				}
				if len(key) > maxKey {
					return nil, fmt.Errorf("%s key cannot be greater than %d bytes (got %d)", name, maxKey, len(key))
				}
				sizeBytes := sizeBits / 8
				return hashesAHashRunner(ctx, in, func() hash.Hash { return newHash(sizeBytes, key) }, encoding)
			},
		})
	}
}

func registerBlake3(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "BLAKE3", Name: "BLAKE3", Category: "Hashing",
		Description: "BLAKE3 of UTF-8 input, hex encoded. Size (bytes) is required by the official operation; 32 bytes is used when omitted. An optional 32-byte UTF-8 key is supported.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Size (bytes)", Type: "number", Value: float64(32), Min: floatPtr(0)},
			{Name: "Key", Type: "string", Value: ""},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			sizeBytes := engine.ArgInt(args, 0, 32)
			if sizeBytes < 0 {
				return nil, fmt.Errorf("BLAKE3 size must not be negative")
			}
			key := []byte(engine.ArgString(args, 1, ""))
			if len(key) != 0 && len(key) != 32 {
				return nil, fmt.Errorf("BLAKE3 key must be exactly 32 bytes long")
			}
			data, err := materialize(ctx, in, env, env.MaxOutput)
			if err != nil {
				return nil, err
			}
			sum := hashesABLAKE3Sum(data, key, sizeBytes)
			return engine.FromBytes([]byte(hex.EncodeToString(sum))), nil
		},
	})
}
