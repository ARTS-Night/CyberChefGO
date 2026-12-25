package ops

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"strconv"
	"strings"
	"unicode/utf16"

	"cyberchefgo/internal/engine"
)

func hashesBHashByName(name string) (func() hash.Hash, error) {
	switch strings.ToLower(name) {
	case "md4":
		return newHashesAMD4, nil
	case "md5":
		return md5.New, nil
	case "ripemd160":
		return func() hash.Hash { return newHashesARIPEMD(160) }, nil
	case "sha0":
		return func() hash.Hash { return newHashesASHA0(80) }, nil
	case "sha1":
		return sha1.New, nil
	case "sha224":
		return sha256.New224, nil
	case "sha256":
		return sha256.New, nil
	case "sha384":
		return sha512.New384, nil
	case "sha512":
		return sha512.New, nil
	case "sha512/224":
		return sha512.New512_224, nil
	case "sha512/256":
		return sha512.New512_256, nil
	default:
		return nil, fmt.Errorf("unsupported hashing function %q", name)
	}
}

func registerHashesBMACs(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "HMAC", Name: "HMAC", Category: "Hashing",
		Description: "Keyed-Hash Message Authentication Code using a secret key and a cryptographic hash.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "stream",
		Ingredients: []engine.Ingredient{
			{Name: "Key", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": ""}, Options: []string{"Hex", "Decimal", "Base64", "UTF8", "Latin1"}},
			{Name: "Hashing function", Type: "option", Value: "SHA256", Options: []string{
				"MD2", "MD4", "MD5", "SHA0", "SHA1", "SHA224", "SHA256", "SHA384", "SHA512", "SHA512/224", "SHA512/256",
				"RIPEMD128", "RIPEMD160", "RIPEMD256", "RIPEMD320", "HAS160", "Whirlpool", "Whirlpool-0", "Whirlpool-T", "Snefru",
			}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
			key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
			if err != nil {
				return nil, fmt.Errorf("HMAC key: %w", err)
			}
			fn, err := hashesBHashByName(engine.ArgString(args, 1, "SHA256"))
			if err != nil {
				return nil, err
			}
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				mac := hmac.New(fn, key)
				buf := make([]byte, engine.BufSize)
				for {
					if err := ctx.Err(); err != nil {
						return err
					}
					n, err := r.Read(buf)
					if n > 0 {
						if _, werr := mac.Write(buf[:n]); werr != nil {
							return werr
						}
					}
					if err == io.EOF {
						_, werr := fmt.Fprint(w, hex.EncodeToString(mac.Sum(nil)))
						return werr
					}
					if err != nil {
						return err
					}
				}
			}), nil
		},
	})

	register(reg, engine.Operation{
		ID: "CMAC", Name: "CMAC", Category: "Hashing",
		Description: "Cipher-based Message Authentication Code using AES or Triple DES (RFC 4493 / NIST SP 800-38B).",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Key", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": ""}, Options: []string{"Hex", "UTF8", "Latin1", "Base64"}},
			{Name: "Encryption algorithm", Type: "option", Value: "AES", Options: []string{"AES", "Triple DES"}},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			key, err := decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
			if err != nil {
				return nil, fmt.Errorf("CMAC key: %w", err)
			}
			algo := engine.ArgString(args, 1, "AES")
			var block cipher.Block
			var rb byte
			switch algo {
			case "AES":
				if len(key) != 16 && len(key) != 24 && len(key) != 32 {
					return nil, fmt.Errorf("AES key must be 16, 24 or 32 bytes (got %d)", len(key))
				}
				block, err = aes.NewCipher(key)
				rb = 0x87
			case "Triple DES":
				if len(key) != 16 && len(key) != 24 {
					return nil, fmt.Errorf("Triple DES key must be 16 or 24 bytes (got %d)", len(key))
				}
				if len(key) == 16 {
					key = append(append([]byte{}, key...), key[:8]...)
				}
				block, err = des.NewTripleDESCipher(key)
				rb = 0x1b
			default:
				return nil, fmt.Errorf("unknown CMAC algorithm %q", algo)
			}
			if err != nil {
				return nil, err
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
				out, err := hashesBCMAC(block, rb, data)
				if err != nil {
					return err
				}
				_, err = io.WriteString(w, hex.EncodeToString(out))
				return err
			}), nil
		},
	})
}

// hashesBCMAC implements the CMAC subkey derivation and CBC-MAC final block.
func hashesBCMAC(block cipher.Block, rb byte, msg []byte) ([]byte, error) {
	n := block.BlockSize()
	encrypt := func(dst, src []byte) {
		block.Encrypt(dst, src)
	}
	leftShift := func(dst, src []byte) {
		carry := byte(0)
		for i := len(src) - 1; i >= 0; i-- {
			dst[i] = (src[i] << 1) | carry
			carry = src[i] >> 7
		}
	}
	L := make([]byte, n)
	encrypt(L, make([]byte, n))
	K1 := make([]byte, n)
	leftShift(K1, L)
	if L[0]&0x80 != 0 {
		K1[n-1] ^= rb
	}
	K2 := make([]byte, n)
	leftShift(K2, K1)
	if K1[0]&0x80 != 0 {
		K2[n-1] ^= rb
	}

	last := make([]byte, n)
	blocks := (len(msg) + n - 1) / n
	if blocks == 0 {
		copy(last, K2)
		last[0] ^= 0x80
	} else {
		tail := msg[(blocks-1)*n:]
		if len(tail) == n {
			copy(last, tail)
			for i := range last {
				last[i] ^= K1[i]
			}
		} else {
			copy(last, tail)
			last[len(tail)] = 0x80
			for i := range last {
				last[i] ^= K2[i]
			}
		}
	}
	x := make([]byte, n)
	y := make([]byte, n)
	for i := 0; i < blocks-1; i++ {
		for j := 0; j < n; j++ {
			y[j] = x[j] ^ msg[i*n+j]
		}
		encrypt(x, y)
	}
	for j := 0; j < n; j++ {
		y[j] = x[j] ^ last[j]
	}
	out := make([]byte, n)
	encrypt(out, y)
	return out, nil
}

func registerHashesBSmall(reg *engine.Registry) {
	register(reg, engine.Operation{
		ID: "Luhn_Checksum", Name: "Luhn Checksum", Category: "Hashing",
		Description: "Compute a Luhn (mod N) checksum and check digit for the input.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{{Name: "Radix", Type: "number", Value: float64(10)}},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			radix := engine.ArgInt(args, 0, 10)
			if radix < 2 || radix > 36 || radix%2 != 0 {
				return nil, fmt.Errorf("radix must be an even number between 2 and 36")
			}
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				input := strings.TrimSuffix(string(data), "\n")
				if input == "" {
					return []byte{}, nil
				}
				checksum := hashesBLuhn(input, radix)
				checkDigit := hashesBLuhn(input+"0", radix)
				if checkDigit != 0 {
					checkDigit = radix - checkDigit
				}
				out := fmt.Sprintf("Checksum: %s\n Checkdigit: %s\n Luhn Validated String: %s%s",
					strconv.FormatInt(int64(checksum), radix),
					strconv.FormatInt(int64(checkDigit), radix),
					input, strconv.FormatInt(int64(checkDigit), radix))
				return []byte(out), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Parity_Bit", Name: "Parity Bit", Category: "Hashing",
		Description: "Add or remove an even/odd parity bit from each block of binary data.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Mode", Type: "option", Value: "Even Parity", Options: []string{"Even Parity", "Odd Parity"}},
			{Name: "Postion", Type: "option", Value: "Start", Options: []string{"Start", "End"}},
			{Name: "Encode or Decode", Type: "option", Value: "Encode", Options: []string{"Encode", "Decode"}},
			{Name: "Delimiter", Type: "shortString", Value: ""},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			mode := engine.ArgString(args, 0, "Even Parity")
			position := engine.ArgString(args, 1, "Start")
			decode := engine.ArgString(args, 2, "Encode") == "Decode"
			delimiter := engine.ArgString(args, 3, "")
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				input := strings.TrimSuffix(string(data), "\n")
				if input == "" {
					return []byte{}, nil
				}
				process := func(s string) (string, error) {
					if decode {
						if position == "End" {
							if len(s) == 0 {
								return "", fmt.Errorf("empty block")
							}
							return s[:len(s)-1], nil
						}
						if len(s) == 0 {
							return "", fmt.Errorf("empty block")
						}
						return s[1:], nil
					}
					ones := 0
					for _, c := range s {
						switch c {
						case '1':
							ones++
						case '0', ' ':
						default:
							return "", fmt.Errorf("unexpected character %q", string(c))
						}
					}
					flipflop := 0
					if mode == "Odd Parity" {
						flipflop = 1
					}
					bit := "1"
					if ones%2 == flipflop {
						bit = "0"
					}
					if position == "End" {
						return s + bit, nil
					}
					return bit + s, nil
				}
				if delimiter == "" {
					out, err := process(input)
					if err != nil {
						return nil, err
					}
					return []byte(out), nil
				}
				parts := strings.Split(input, delimiter)
				for i, part := range parts {
					v, err := process(part)
					if err != nil {
						return nil, err
					}
					parts[i] = v
				}
				return []byte(strings.Join(parts, delimiter)), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "MurmurHash3", Name: "MurmurHash3", Category: "Hashing",
		Description: "MurmurHash3 x86 32-bit hash of the input with an optional seed.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Seed", Type: "number", Value: float64(0)},
			{Name: "Convert to Signed", Type: "boolean", Value: false},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			seed := uint32(engine.ArgInt(args, 0, 0))
			signed := engine.ArgBool(args, 1, false)
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				h := hashesBMurmur3(data, seed)
				if signed {
					return []byte(strconv.FormatInt(int64(int32(h)), 10)), nil
				}
				return []byte(strconv.FormatUint(uint64(h), 10)), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "NT_Hash", Name: "NT Hash", Category: "Hashing",
		Description: "NT/LM password hash: MD4 over the UTF-16LE encoded password.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				units := utf16.Encode([]rune(string(data)))
				buf := make([]byte, len(units)*2)
				for i, u := range units {
					binary.LittleEndian.PutUint16(buf[i*2:], u)
				}
				h := newHashesAMD4()
				_, _ = h.Write(buf)
				return []byte(strings.ToUpper(hex.EncodeToString(h.Sum(nil)))), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "LM_Hash", Name: "LM Hash", Category: "Hashing",
		Description: "Legacy LAN Manager password hash (DES over a magic constant).",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				return []byte(strings.ToUpper(hex.EncodeToString(hashesBLMHash(string(data))))), nil
			})
		},
	})

	register(reg, engine.Operation{
		ID: "Analyse_hash", Name: "Analyse hash", Category: "Hashing",
		Description: "Report the length of a hash and guess which algorithms could have produced it.",
		Supported:   true, InputType: "string", OutputType: "string", Mode: "materialize",
		Ingredients: []engine.Ingredient{},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				out, err := hashesBAnalyseHash(string(data))
				if err != nil {
					return nil, err
				}
				return []byte(out), nil
			})
		},
	})
}

func hashesBLuhn(input string, radix int) int {
	sum := 0
	even := false
	for i := len(input) - 1; i >= 0; i-- {
		d, ok := hashesBDigitForRadix(input[i], radix)
		if !ok {
			return 0
		}
		if even {
			d *= 2
			d = d/radix + d%radix
		}
		sum += d
		even = !even
	}
	return sum % radix
}

func hashesBDigitForRadix(c byte, radix int) (int, bool) {
	var v int
	switch {
	case c >= '0' && c <= '9':
		v = int(c - '0')
	case c >= 'a' && c <= 'z':
		v = int(c-'a') + 10
	case c >= 'A' && c <= 'Z':
		v = int(c-'A') + 10
	default:
		return 0, false
	}
	return v, v < radix
}

func hashesBMurmur3(data []byte, seed uint32) uint32 {
	const c1 = 0xcc9e2d51
	const c2 = 0x1b873593
	h1 := seed
	nblocks := len(data) / 4
	for i := 0; i < nblocks; i++ {
		k1 := binary.LittleEndian.Uint32(data[i*4:])
		k1 *= c1
		k1 = (k1 << 15) | (k1 >> 17)
		k1 *= c2
		h1 ^= k1
		h1 = (h1 << 13) | (h1 >> 19)
		h1 = h1*5 + 0xe6546b64
	}
	tail := data[nblocks*4:]
	var k1 uint32
	switch len(tail) {
	case 3:
		k1 ^= uint32(tail[2]) << 16
		fallthrough
	case 2:
		k1 ^= uint32(tail[1]) << 8
		fallthrough
	case 1:
		k1 ^= uint32(tail[0])
		k1 *= c1
		k1 = (k1 << 15) | (k1 >> 17)
		k1 *= c2
		h1 ^= k1
	}
	h1 ^= uint32(len(data))
	h1 ^= h1 >> 16
	h1 *= 0x85ebca6b
	h1 ^= h1 >> 13
	h1 *= 0xc2b2ae35
	h1 ^= h1 >> 16
	return h1
}

func hashesBLMHash(password string) []byte {
	p := []byte(strings.ToUpper(password[:min(len(password), 14)]))
	key := make([]byte, 14)
	copy(key, p)
	magic := []byte("KGS!@#$%")
	out := make([]byte, 16)
	for i := 0; i < 2; i++ {
		half := key[i*7 : i*7+7]
		desKey := make([]byte, 8)
		desKey[0] = half[0] & 0xfe
		desKey[1] = ((half[0] << 7) & 0xff) | (half[1] >> 1)
		desKey[2] = ((half[1] << 6) & 0xff) | (half[2] >> 2)
		desKey[3] = ((half[2] << 5) & 0xff) | (half[3] >> 3)
		desKey[4] = ((half[3] << 4) & 0xff) | (half[4] >> 4)
		desKey[5] = ((half[4] << 3) & 0xff) | (half[5] >> 5)
		desKey[6] = ((half[5] << 2) & 0xff) | (half[6] >> 6)
		desKey[7] = (half[6] << 1) & 0xff
		block, err := des.NewCipher(desKey)
		if err != nil {
			return make([]byte, 16)
		}
		var enc [8]byte
		block.Encrypt(enc[:], magic)
		copy(out[i*8:], enc[:])
	}
	return out
}

func hashesBAnalyseHash(input string) (string, error) {
	input = strings.Join(strings.Fields(input), "")
	if input == "" {
		return "", fmt.Errorf("Invalid hash")
	}
	for _, c := range input {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return "", fmt.Errorf("Invalid hash")
		}
	}
	byteLength := float64(len(input)) / 2
	bitLength := byteLength * 8
	fmtLength := func(f float64) string {
		return strconv.FormatFloat(f, 'f', -1, 64)
	}
	output := fmt.Sprintf("Hash length: %d\nByte length: %s\nBit length:  %s\n\nBased on the length, this hash could have been generated by one of the following hashing functions:\n",
		len(input), fmtLength(byteLength), fmtLength(bitLength))
	var candidates []string
	switch int(bitLength) {
	case 4:
		candidates = []string{"Fletcher-4", "Luhn algorithm", "Verhoeff algorithm"}
	case 8:
		candidates = []string{"Fletcher-8"}
	case 16:
		candidates = []string{"BSD checksum", "CRC-16", "SYSV checksum", "Fletcher-16"}
	case 32:
		candidates = []string{"CRC-32", "Fletcher-32", "Adler-32"}
	case 64:
		candidates = []string{"CRC-64", "RIPEMD-64", "SipHash"}
	case 128:
		candidates = []string{"MD5", "MD4", "MD2", "HAVAL-128", "RIPEMD-128", "Snefru", "Tiger-128"}
	case 160:
		candidates = []string{"SHA-1", "SHA-0", "FSB-160", "HAS-160", "HAVAL-160", "RIPEMD-160", "Tiger-160"}
	case 192:
		candidates = []string{"Tiger", "HAVAL-192"}
	case 224:
		candidates = []string{"SHA-224", "SHA3-224", "ECOH-224", "FSB-224", "HAVAL-224"}
	case 256:
		candidates = []string{"SHA-256", "SHA3-256", "BLAKE-256", "ECOH-256", "FSB-256", "GOST", "Grøstl-256", "HAVAL-256", "PANAMA", "RIPEMD-256", "Snefru"}
	case 320:
		candidates = []string{"RIPEMD-320"}
	case 384:
		candidates = []string{"SHA-384", "SHA3-384", "ECOH-384", "FSB-384"}
	case 512:
		candidates = []string{"SHA-512", "SHA3-512", "BLAKE-512", "ECOH-512", "FSB-512", "Grøstl-512", "JH", "MD6", "Spectral Hash", "SWIFFT", "Whirlpool"}
	case 1024:
		candidates = []string{"Fowler-Noll-Vo"}
	default:
		candidates = []string{"Unknown"}
	}
	return output + strings.Join(candidates, "\n"), nil
}

type hashesBAllHash struct {
	name string
	fn   func() hash.Hash
	kind string // str operations
}

func registerHashesBAllHashes(reg *engine.Registry) {
	hashes := []hashesBAllHash{
		{name: "MD4", fn: newHashesAMD4},
		{name: "MD5", fn: md5.New},
		{name: "SHA1", fn: sha1.New},
		{name: "SHA2 224", fn: sha256.New224},
		{name: "SHA2 256", fn: sha256.New},
		{name: "SHA2 384", fn: sha512.New384},
		{name: "SHA2 512", fn: sha512.New},
		{name: "SHA3 224", fn: func() hash.Hash { return newHashesASHA3(224, false) }},
		{name: "SHA3 256", fn: func() hash.Hash { return newHashesASHA3(256, false) }},
		{name: "SHA3 384", fn: func() hash.Hash { return newHashesASHA3(384, false) }},
		{name: "SHA3 512", fn: func() hash.Hash { return newHashesASHA3(512, false) }},
		{name: "Keccak 256", fn: func() hash.Hash { return newHashesASHA3(256, true) }},
		{name: "Keccak 512", fn: func() hash.Hash { return newHashesASHA3(512, true) }},
		{name: "RIPEMD-160", fn: func() hash.Hash { return newHashesARIPEMD(160) }},
	}
	for _, bits := range []int{128, 160, 256, 384, 512} {
		bits := bits
		hashes = append(hashes, hashesBAllHash{name: fmt.Sprintf("BLAKE2b-%d", bits), fn: func() hash.Hash {
			h := newHashesABLAKE2b(bits/8, nil)
			return h
		}})
	}
	hashes = append(hashes, hashesBAllHash{name: "BLAKE2s-256", fn: func() hash.Hash {
		h := newHashesABLAKE2s(32, nil)
		return h
	}})
	hashes = append(hashes,
		hashesBAllHash{name: "LM Hash", kind: "lm"},
		hashesBAllHash{name: "NT Hash", kind: "nt"},
		hashesBAllHash{name: "SSDEEP", kind: "ssdeep"},
		hashesBAllHash{name: "CTPH", kind: "ctph"},
	)

	register(reg, engine.Operation{
		ID: "Generate_all_hashes", Name: "Generate all hashes", Category: "Hashing",
		Description: "Generate the supported cryptographic hashes and fuzzy hashes for the input.",
		Supported:   true, InputType: "bytes", OutputType: "bytes", Mode: "materialize",
		Ingredients: []engine.Ingredient{
			{Name: "Length (bits)", Type: "option", Value: "All", Options: []string{"All", "128", "160", "224", "256", "320", "384", "512"}},
			{Name: "Include names", Type: "boolean", Value: true},
		},
		Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			length := engine.ArgString(args, 0, "All")
			includeNames := engine.ArgBool(args, 1, true)
			return engine.PipeTransform(ctx, in, func(r io.Reader, w io.Writer) error {
				data, err := io.ReadAll(io.LimitReader(r, engine.MaxTextInput+1))
				if err != nil {
					return err
				}
				if len(data) > engine.MaxTextInput {
					return fmt.Errorf("input exceeds materialization limit (%d bytes)", engine.MaxTextInput)
				}
				for _, item := range hashes {
					if err := ctx.Err(); err != nil {
						return err
					}
					var digest string
					switch item.kind {
					case "lm":
						digest = strings.ToUpper(hex.EncodeToString(hashesBLMHash(string(data))))
					case "nt":
						digest = hashesBNTHashBytes(data)
					case "ssdeep":
						digest = hashesBSSDeep(data)
					case "ctph":
						digest = hashesBCTPH(data)
					default:
						h := item.fn()
						if h == nil {
							continue
						}
						_, _ = h.Write(data)
						digest = hex.EncodeToString(h.Sum(nil))
					}
					if length != "All" && strconv.Itoa(len(digest)*4) != length {
						continue
					}
					if includeNames {
						if len(item.name) <= 13 {
							_, err = fmt.Fprintf(w, "%s:%s%s\n", item.name, strings.Repeat(" ", 13-len(item.name)), digest)
						} else {
							_, err = fmt.Fprintf(w, "%s:%s\n", item.name, digest)
						}
					} else {
						_, err = fmt.Fprintln(w, digest)
					}
					if err != nil {
						return err
					}
				}
				return nil
			}), nil
		},
	})
}

func hashesBNTHashBytes(data []byte) string {
	units := utf16.Encode([]rune(string(data)))
	buf := make([]byte, len(units)*2)
	for i, u := range units {
		binary.LittleEndian.PutUint16(buf[i*2:], u)
	}
	h := newHashesAMD4()
	_, _ = h.Write(buf)
	return strings.ToUpper(hex.EncodeToString(h.Sum(nil)))
}

var _ = bytes.Equal
