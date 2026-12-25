package engine

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"math/big"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"
)

// Magic is intentionally a bounded heuristic, not CyberChef's full language
// model or exhaustive intensive-mode search.
const magicInputLimit = Unlimited
const magicNodeLimit = 96
const magicDepthLimit = 5

type magicOp struct {
	Op   string `json:"op"`
	Args []any  `json:"args"`
}
type magicResult struct {
	Recipe         []magicOp `json:"recipe"`
	Data           string    `json:"data"`
	LanguageScores []any     `json:"languageScores"`
	FileType       any       `json:"fileType"`
	IsUTF8         bool      `json:"isUTF8"`
	Entropy        float64   `json:"entropy"`
	Printable      float64   `json:"printableRatio"`
	Score          float64   `json:"score"`
	MatchingOps    []any     `json:"matchingOps"`
	Useful         bool      `json:"useful"`
	MatchesCrib    bool      `json:"matchesCrib"`
}
type magicNode struct {
	data   []byte
	recipe []magicOp
	score  float64
}

func registerMagic(reg *Registry) {
	reg.Register(Operation{ID: "Magic", Name: "Magic", Category: "Flow control", Description: "Suggests common decoding recipes using bounded heuristics. Supports Base64, hex, URL, gzip, zlib, ROT13, Base32 and Base58; intensive mode also tries ASCII rotations and single-byte XOR. Language detection is not implemented.", Supported: true, InputType: "bytes", OutputType: "JSON", Mode: "materialize", FlowControl: true, Ingredients: []Ingredient{
		{Name: "Depth", Type: "number", Value: 3}, {Name: "Intensive mode", Type: "boolean", Value: false}, {Name: "Extensive language support", Type: "boolean", Value: false}, {Name: "Crib (known plaintext string or regex)", Type: "string", Value: ""},
	}, Runner: func(ctx context.Context, args []any, in *Stream, _ *Env) (*Stream, error) {
		depth := ArgInt(args, 0, 3)
		if depth < 0 || depth > magicDepthLimit {
			return nil, fmt.Errorf("%w: Magic depth must be between 0 and %d", ErrInvalidArgument, magicDepthLimit)
		}
		if ArgBool(args, 2, false) {
			return nil, fmt.Errorf("%w: Magic extensive language support is unavailable", ErrInvalidArgument)
		}
		var crib *regexp.Regexp
		if s := ArgString(args, 3, ""); s != "" {
			var e error
			crib, e = regexp.Compile("(?i)" + s)
			if e != nil {
				return nil, fmt.Errorf("invalid RE2 crib regex: %w", e)
			}
		}
		data, err := io.ReadAll(io.LimitReader(CtxReader{Ctx: ctx, R: in.Reader}, magicInputLimit+1))
		if err != nil {
			return nil, err
		}
		if len(data) > magicInputLimit {
			return nil, fmt.Errorf("%w: Magic input exceeds %d bytes", ErrLimitExceeded, magicInputLimit)
		}
		report, err := magicDetect(ctx, data, depth, ArgBool(args, 1, false), crib)
		if err != nil {
			return nil, err
		}
		encoded, err := json.Marshal(report)
		if err != nil {
			return nil, err
		}
		return FromBytes(encoded), nil
	}})
}

func magicMetrics(b []byte) (entropy, printable, score float64) {
	if len(b) == 0 {
		return
	}
	var freq [256]int
	good := 0
	for _, c := range b {
		freq[c]++
		if c == 9 || c == 10 || c == 13 || c >= 32 && c <= 126 {
			good++
		}
	}
	for _, n := range freq {
		if n > 0 {
			p := float64(n) / float64(len(b))
			entropy -= p * math.Log2(p)
		}
	}
	printable = float64(good) / float64(len(b))
	score = printable*8 - math.Abs(entropy-4)*0.2
	lower := strings.ToLower(string(b))
	for _, word := range []string{" the ", " and ", " to ", " of ", "hello", "http", "flag", " is ", "ing "} {
		if strings.Contains(lower, word) {
			score += 1
		}
	}
	if utf8.Valid(b) {
		score += 0.3
	}
	return
}

func magicDetect(ctx context.Context, data []byte, depth int, intensive bool, crib *regexp.Regexp) ([]magicResult, error) {
	nodes := []magicNode{{data: data, recipe: []magicOp{}}}
	seen := map[[32]byte]bool{sha256.Sum256(data): true}
	results := make([]magicResult, 0)
	for level := 0; level <= depth && len(nodes) > 0; level++ {
		next := make([]magicNode, 0)
		for _, node := range nodes {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			ent, print, score := magicMetrics(node.data)
			match := crib != nil && crib.Match(node.data)
			snippet := node.data
			if len(snippet) > 100 {
				snippet = snippet[:100]
			}
			if crib == nil || match {
				results = append(results, magicResult{Recipe: node.recipe, Data: string(bytes.ToValidUTF8(snippet, []byte("�"))), LanguageScores: []any{}, IsUTF8: utf8.Valid(node.data), Entropy: ent, Printable: print, Score: score, MatchingOps: []any{}, MatchesCrib: match})
			}
			if level == depth {
				continue
			}
			candidates, err := magicCandidates(ctx, node.data, intensive && level == 0)
			if err != nil {
				return nil, err
			}
			sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].score > candidates[j].score })
			if len(candidates) > 12 {
				candidates = candidates[:12]
			}
			for _, candidate := range candidates {
				hash := sha256.Sum256(candidate.data)
				if seen[hash] {
					continue
				}
				if len(seen) >= magicNodeLimit {
					break
				}
				seen[hash] = true
				candidate.recipe = append(append([]magicOp{}, node.recipe...), candidate.recipe...)
				next = append(next, candidate)
			}
		}
		nodes = next
	}
	sort.SliceStable(results, func(i, j int) bool { return results[i].Score > results[j].Score })
	return results, nil
}

func magicCandidates(ctx context.Context, data []byte, intensive bool) ([]magicNode, error) {
	var out []magicNode
	add := func(name string, args []any, b []byte, err error) {
		if err != nil || len(b) == 0 || len(b) > magicInputLimit || bytes.Equal(b, data) {
			return
		}
		_, _, score := magicMetrics(b)
		out = append(out, magicNode{data: b, recipe: []magicOp{{Op: name, Args: args}}, score: score})
	}
	s := strings.TrimSpace(string(data))
	if len(s) >= 4 && len(s)%2 == 0 {
		b, e := hex.DecodeString(s)
		add("From Hex", []any{"Auto"}, b, e)
	}
	if len(s) >= 4 {
		b, e := base64.StdEncoding.DecodeString(s)
		if e != nil {
			b, e = base64.RawStdEncoding.DecodeString(s)
		}
		add("From Base64", []any{}, b, e)
		b, e = base32.StdEncoding.DecodeString(s)
		if e != nil {
			b, e = base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(s)
		}
		add("From Base32", []any{}, b, e)
		if len(s) <= 2048 {
			b, e = magicBase58(s)
			add("From Base58", []any{}, b, e)
		}
	}
	if strings.Contains(s, "%") {
		v, e := url.QueryUnescape(s)
		add("URL Decode", []any{true}, []byte(v), e)
	}
	if len(data) >= 2 && data[0] == 0x1f && data[1] == 0x8b {
		r, e := gzip.NewReader(bytes.NewReader(data))
		if e == nil {
			b, e := io.ReadAll(io.LimitReader(CtxReader{Ctx: ctx, R: r}, magicInputLimit+1))
			_ = r.Close()
			add("Gunzip", []any{}, b, e)
		}
	}
	if len(data) >= 2 && data[0]&15 == 8 && (int(data[0])*256+int(data[1]))%31 == 0 {
		r, e := zlib.NewReader(bytes.NewReader(data))
		if e == nil {
			b, e := io.ReadAll(io.LimitReader(CtxReader{Ctx: ctx, R: r}, magicInputLimit+1))
			_ = r.Close()
			add("Zlib Inflate", []any{}, b, e)
		}
	}
	rotate := func(n byte) []byte {
		b := append([]byte(nil), data...)
		for i, c := range b {
			if c >= 'a' && c <= 'z' {
				b[i] = 'a' + (c-'a'+n)%26
			} else if c >= 'A' && c <= 'Z' {
				b[i] = 'A' + (c-'A'+n)%26
			}
		}
		return b
	}
	add("ROT13", []any{}, rotate(13), nil)
	if intensive {
		for i := byte(1); i < 26; i++ {
			if i != 13 {
				add("ROT13", []any{true, true, false, int(i)}, rotate(i), nil)
			}
		}
		// Rank XOR keys on a short sample and only retain the best eight.
		sample := data
		if len(sample) > 1024 {
			sample = sample[:1024]
		}
		type xorKey struct {
			key   byte
			score float64
		}
		keys := make([]xorKey, 0, 255)
		for i := 1; i < 256; i++ {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			b := make([]byte, len(sample))
			for j, c := range sample {
				b[j] = c ^ byte(i)
			}
			_, _, score := magicMetrics(b)
			keys = append(keys, xorKey{byte(i), score})
		}
		sort.SliceStable(keys, func(i, j int) bool { return keys[i].score > keys[j].score })
		for _, k := range keys[:8] {
			b := make([]byte, len(data))
			for j, c := range data {
				b[j] = c ^ k.key
			}
			add("XOR", []any{map[string]any{"option": "Hex", "string": fmt.Sprintf("%02x", k.key)}}, b, nil)
		}
	}

	return out, nil
}
func magicBase58(s string) ([]byte, error) {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	n := new(big.Int)
	radix := big.NewInt(58)
	for _, c := range s {
		v := strings.IndexRune(alphabet, c)
		if v < 0 {
			return nil, fmt.Errorf("invalid base58")
		}
		n.Mul(n, radix)
		n.Add(n, big.NewInt(int64(v)))
	}
	zero := 0
	for zero < len(s) && s[zero] == '1' {
		zero++
	}
	return append(make([]byte, zero), n.Bytes()...), nil
}
