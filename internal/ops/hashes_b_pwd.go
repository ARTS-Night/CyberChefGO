package ops

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/bcrypt"

	"cyberchefgo/internal/engine"
)

func registerHashesBPwd(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Bcrypt_compare", Name: "Bcrypt compare", Category: "Hashing",
		Description: "Tests whether the input matches the given bcrypt hash.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Hash", Type: "string", Value: ""},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			hash := engine.ArgString(args, 0, "")
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				password := strings.TrimSuffix(string(data), "\n")
				if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil {
					return []byte("Match: " + password), nil
				}
				return []byte("No match"), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Bcrypt_parse", Name: "Bcrypt parse", Category: "Hashing",
		Description: "Parses a bcrypt hash to determine the number of rounds used, the salt, and the password hash.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "stream",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				hash := strings.TrimSuffix(string(data), "\n")
				rounds, err := bcrypt.Cost([]byte(hash))
				if err != nil {
					return nil, fmt.Errorf("Error: %s", err)
				}
				if len(hash) < 29 {
					return nil, fmt.Errorf("Error: invalid bcrypt hash")
				}
				salt := hash[:29]
				passwordHash := hash[29:]
				out := fmt.Sprintf("Rounds: %d\nSalt: %s\nPassword hash: %s\nFull hash: %s", rounds, salt, passwordHash, hash)
				return []byte(out), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Argon2", Name: "Argon2", Category: "Hashing",
		Description: "Argon2 key derivation function, the winner of the Password Hashing Competition.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Salt", Type: "toggleString", Value: map[string]any{"option": "UTF8", "string": "somesalt"}, Options: []string{"UTF8", "Hex", "Base64", "Latin1"}},
			{Name: "Iterations", Type: "number", Value: float64(3)},
			{Name: "Memory (KiB)", Type: "number", Value: float64(4096)},
			{Name: "Parallelism", Type: "number", Value: float64(1)},
			{Name: "Hash length (bytes)", Type: "number", Value: float64(32)},
			{Name: "Type", Type: "option", Value: "Argon2i", Options: []string{"Argon2i", "Argon2d", "Argon2id"}},
			{Name: "Output format", Type: "option", Value: "Encoded hash", Options: []string{"Encoded hash", "Hex hash", "Raw hash"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			salt, err := decodeToggleBytes(engine.ArgToggle(args, 0, "UTF8", "somesalt"))
			if err != nil {
				return nil, fmt.Errorf("Argon2 salt: %w", err)
			}
			iterations := engine.ArgInt(args, 1, 3)
			memory := engine.ArgInt(args, 2, 4096)
			parallelism := engine.ArgInt(args, 3, 1)
			hashLen := engine.ArgInt(args, 4, 32)
			typeArg := engine.ArgString(args, 5, "Argon2i")
			outFormat := engine.ArgString(args, 6, "Encoded hash")
			if iterations < 1 || memory < 8 || parallelism < 1 || hashLen < 1 {
				return nil, fmt.Errorf("invalid Argon2 parameters")
			}
			var mode int
			switch typeArg {
			case "Argon2d":
				mode = 0
			case "Argon2i":
				mode = 1
			case "Argon2id":
				mode = 2
			default:
				return nil, fmt.Errorf("unknown Argon2 type %q", typeArg)
			}
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				password := strings.TrimSuffix(string(data), "\n")
				key := hashesBArgon2Key([]byte(password), salt, uint32(iterations), uint32(memory), uint8(parallelism), uint32(hashLen), mode)
				switch outFormat {
				case "Hex hash":
					return []byte(hex.EncodeToString(key)), nil
				case "Raw hash":
					return key, nil
				default:
					return []byte(hashesBArgon2Encode(typeArg, salt, key, uint32(iterations), uint32(memory), uint8(parallelism))), nil
				}
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Argon2_compare", Name: "Argon2 compare", Category: "Hashing",
		Description: "Tests whether the input matches the given encoded Argon2 hash.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Encoded hash", Type: "string", Value: ""},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			encoded := engine.ArgString(args, 0, "")
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				password := strings.TrimSuffix(string(data), "\n")
				if hashesBArgon2Verify([]byte(password), encoded) {
					return []byte("Match: " + password), nil
				}
				return []byte("No match"), nil
			})
		},
	})
}

func hashesBArgon2Key(password, salt []byte, time, memory uint32, threads uint8, keyLen uint32, mode int) []byte {
	switch mode {
	case 0:
		return argon2.Key(password, salt, time, memory, threads, keyLen)
	case 1:
		return argon2.IDKey(password, salt, time, memory, threads, keyLen)
	default:
		return argon2.IDKey(password, salt, time, memory, threads, keyLen)
	}
}

func hashesBArgon2Encode(typeName string, salt, key []byte, time, memory uint32, threads uint8) string {
	saltB64 := base64.RawStdEncoding.EncodeToString(salt)
	keyB64 := base64.RawStdEncoding.EncodeToString(key)
	return fmt.Sprintf("$%s$v=19$m=%d,t=%d,p=%d$%s$%s", strings.ToLower(typeName), memory, time, threads, saltB64, keyB64)
}

func hashesBArgon2Verify(password []byte, encoded string) bool {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" {
		return false
	}
	typeName := strings.ToLower(parts[1])
	var mode int
	switch typeName {
	case "argon2d":
		mode = 0
	case "argon2i":
		mode = 1
	case "argon2id":
		mode = 2
	default:
		return false
	}
	if parts[2] != "v=19" {
		return false
	}
	var timeV, memoryV, threadsV uint64
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &memoryV, &timeV, &threadsV); err != nil {
		return false
	}
	if timeV == 0 || timeV > 100 || memoryV < 8 || memoryV > 1<<30 || threadsV == 0 || threadsV > 255 {
		return false
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false
	}
	expected := hashesBArgon2Key(password, salt, uint32(timeV), uint32(memoryV), uint8(threadsV), uint32(len(key)), mode)
	return subtleBytesEqual(expected, key)
}

func subtleBytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var diff byte
	for i := range a {
		diff |= a[i] ^ b[i]
	}
	return diff == 0
}
