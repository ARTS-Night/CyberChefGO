package ops

import (
	"context"
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"sort"
	"strconv"
	"strings"

	"cyberchefgo/internal/engine"
)

var arithmeticDelims = []string{"Line feed", "Space", "Comma", "Semi-colon", "Colon", "CRLF"}

func arithDelim() engine.Ingredient {
	return engine.Ingredient{Name: "Delimiter", Type: "option", Value: "Line feed", Options: arithmeticDelims}
}
func registerArithExtra(reg *engine.Registry) {
	for _, name := range []string{"AND", "OR", "NOT", "ADD", "SUB", "Bit shift left", "Bit shift right", "Rotate left", "Rotate right"} {
		name := name
		ingredients := []engine.Ingredient{}
		if name == "AND" || name == "OR" || name == "ADD" || name == "SUB" {
			ingredients = append(ingredients, engine.Ingredient{Name: "Key", Type: "toggleString", Value: map[string]any{"option": "Hex", "string": ""}, Options: []string{"Hex", "Decimal", "Binary", "Base64", "UTF8", "Latin1"}})
		}
		if strings.HasPrefix(name, "Bit shift") || strings.HasPrefix(name, "Rotate") {
			ingredients = append(ingredients, engine.Ingredient{Name: "Amount", Type: "number", Value: float64(1)})
		}
		if name == "Bit shift right" {
			ingredients = append(ingredients, engine.Ingredient{Name: "Type", Type: "option", Value: "Logical shift", Options: []string{"Logical shift", "Arithmetic shift"}})
		}
		if strings.HasPrefix(name, "Rotate") {
			ingredients = append(ingredients, engine.Ingredient{Name: "Carry through", Type: "boolean", Value: false})
		}
		mode := "stream"
		if strings.HasPrefix(name, "Rotate") {
			mode = "materialize"
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Arithmetic / Logic", Supported: true, InputType: "bytes", OutputType: "bytes", Mode: mode, Ingredients: ingredients, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			if strings.HasPrefix(name, "Rotate") {
				return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
					n := engine.ArgInt(args, 0, 1)
					if n < 0 {
						n = 0
					}
					n %= 8
					carry := engine.ArgBool(args, 1, false)
					out := make([]byte, len(data))
					for i, b := range data {
						if !carry {
							if name == "Rotate left" {
								out[i] = bits.RotateLeft8(b, n)
							} else {
								out[i] = bits.RotateLeft8(b, -n)
							}
						} else if n == 0 {
							out[i] = b
						} else if name == "Rotate left" {
							out[i] = b<<n | data[(i+1)%len(data)]>>(8-n)
						} else {
							out[i] = b>>n | data[(i+len(data)-1)%len(data)]<<(8-n)
						}
					}
					return out, nil
				})
			}
			key := []byte{0}
			if len(ingredients) > 0 && ingredients[0].Name == "Key" {
				var err error
				key, err = decodeToggleBytes(engine.ArgToggle(args, 0, "Hex", ""))
				if err != nil {
					return nil, err
				}
				if len(key) == 0 {
					key = []byte{0}
				}
			}
			index := 0
			return transform(ctx, in, func(data []byte) ([]byte, error) {
				out := make([]byte, len(data))
				amount := uint(engine.ArgInt(args, 0, 1) & 31)
				for i, b := range data {
					k := key[index%len(key)]
					index++
					switch name {
					case "AND":
						out[i] = b & k
					case "OR":
						out[i] = b | k
					case "NOT":
						out[i] = ^b
					case "ADD":
						out[i] = b + k
					case "SUB":
						out[i] = b - k
					case "Bit shift left":
						out[i] = b << amount
					case "Bit shift right":
						out[i] = b >> amount
						if engine.ArgString(args, 1, "Logical shift") == "Arithmetic shift" {
							out[i] ^= b & 128
						}
					}
				}
				return out, nil
			}), nil
		}})
	}
	for _, name := range []string{"Sum", "Subtract", "Multiply", "Divide", "MOD", "Mean", "Median", "Standard Deviation"} {
		name := name
		ing := []engine.Ingredient{arithDelim()}
		if name == "MOD" {
			ing = append([]engine.Ingredient{{Name: "Modulus", Type: "number", Value: float64(2)}}, ing...)
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Arithmetic / Logic", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				idx := 0
				if name == "MOD" {
					idx = 1
				}
				delim := map[string]string{"Line feed": "\n", "Space": " ", "Comma": ",", "Semi-colon": ";", "Colon": ":", "CRLF": "\r\n"}[engine.ArgString(args, idx, "Line feed")]
				if delim == "" {
					return nil, fmt.Errorf("invalid delimiter")
				}
				nums := []*big.Rat{}
				for _, s := range strings.Split(string(data), delim) {
					s = strings.TrimSpace(s)
					if s == "" {
						continue
					}
					v, ok := new(big.Rat).SetString(s)
					if ok {
						nums = append(nums, v)
					}
				}
				if name == "MOD" {
					modulus := "2"
					if len(args) > 0 && args[0] != nil {
						modulus = fmt.Sprint(args[0])
					}
					m, ok := new(big.Rat).SetString(modulus)
					if !ok {
						return nil, fmt.Errorf("invalid modulus")
					}
					if m.Sign() == 0 {
						return nil, fmt.Errorf("modulus cannot be zero")
					}
					out := []string{}
					for _, v := range nums {
						q := new(big.Rat).Quo(v, m)
						i := new(big.Int).Quo(q.Num(), q.Denom())
						r := new(big.Rat).Sub(v, new(big.Rat).Mul(new(big.Rat).SetInt(i), m))
						out = append(out, arithFormat(r))
					}
					return []byte(strings.Join(out, " ")), nil
				}
				if len(nums) == 0 {
					return []byte("NaN"), nil
				}
				v := new(big.Rat).Set(nums[0])
				if name == "Median" {
					sort.Slice(nums, func(i, j int) bool { return nums[i].Cmp(nums[j]) < 0 })
					v.Set(nums[len(nums)/2])
					if len(nums)%2 == 0 {
						v.Add(v, nums[len(nums)/2-1])
						v.Quo(v, big.NewRat(2, 1))
					}
				} else if name == "Standard Deviation" {
					sum := 0.0
					for _, x := range nums {
						f, _ := x.Float64()
						sum += f
					}
					mean := sum / float64(len(nums))
					sum = 0
					for _, x := range nums {
						f, _ := x.Float64()
						sum += (f - mean) * (f - mean)
					}
					return []byte(strconv.FormatFloat(math.Sqrt(sum/float64(len(nums))), 'f', -1, 64)), nil
				} else {
					for _, x := range nums[1:] {
						switch name {
						case "Sum", "Mean":
							v.Add(v, x)
						case "Subtract":
							v.Sub(v, x)
						case "Multiply":
							v.Mul(v, x)
						case "Divide":
							if x.Sign() == 0 {
								if v.Sign() == 0 {
									return []byte("NaN"), nil
								}
								if v.Sign() < 0 {
									return []byte("-Infinity"), nil
								}
								return []byte("Infinity"), nil
							}
							v.Quo(v, x)
						}
					}
					if name == "Mean" {
						v.Quo(v, big.NewRat(int64(len(nums)), 1))
					}
				}
				return []byte(arithFormat(v)), nil
			})
		}})
	}
	registerArithSets(reg)
	registerArithModular(reg)
}
func arithFormat(v *big.Rat) string {
	if v.IsInt() {
		return v.Num().String()
	}
	return strings.TrimRight(strings.TrimRight(v.FloatString(20), "0"), ".")
}
func registerArithSets(reg *engine.Registry) {
	for _, name := range []string{"Set Union", "Set Intersection", "Set Difference", "Symmetric Difference", "Cartesian Product", "Power Set"} {
		name := name
		ing := []engine.Ingredient{{Name: "Sample delimiter", Type: "binaryString", Value: `\n\n`}, {Name: "Item delimiter", Type: "binaryString", Value: ","}}
		if name == "Power Set" {
			ing = ing[1:]
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Arithmetic / Logic", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				idx := 1
				if name == "Power Set" {
					idx = 0
				}
				item, err := parseEscapedChars(engine.ArgString(args, idx, ","))
				if err != nil {
					return nil, err
				}
				if item == "" {
					return nil, fmt.Errorf("item delimiter must not be empty")
				}
				if name == "Power Set" {
					arr := []string{}
					for _, s := range strings.Split(string(data), item) {
						if s != "" {
							arr = append(arr, s)
						}
					}
					if len(arr) == 0 {
						return []byte(""), nil
					}
					// Each element is in half of the subsets.
					if len(arr) > 18 || len(data)<<(len(arr)-1) > maxBuiltOutput {
						return nil, engine.ErrLimitExceeded
					}
					out := make([]string, 0, 1<<uint(len(arr)))
					for m := 0; m < 1<<uint(len(arr)); m++ {
						parts := []string{}
						for i, s := range arr {
							if m&(1<<uint(len(arr)-1-i)) != 0 {
								parts = append(parts, s)
							}
						}
						out = append(out, strings.Join(parts, item))
					}
					sort.SliceStable(out, func(i, j int) bool { return len(out[i]) < len(out[j]) })
					return []byte(strings.Join(out, "\n") + "\n"), nil
				}
				sample, err := parseEscapedChars(engine.ArgString(args, 0, `\n\n`))
				if err != nil {
					return nil, err
				}
				if sample == "" {
					return nil, fmt.Errorf("sample delimiter must not be empty")
				}
				sets := strings.Split(string(data), sample)
				if len(sets) < 2 || (name != "Cartesian Product" && len(sets) != 2) {
					return nil, fmt.Errorf("incorrect number of sets")
				}
				a := strings.Split(sets[0], item)
				b := strings.Split(sets[1], item)
				out := []string{}
				set := func(list []string) map[string]bool {
					m := make(map[string]bool, len(list))
					for _, x := range list {
						m[x] = true
					}
					return m
				}
				// keep appends the items of list whose presence in other is want.
				keep := func(list, other []string, want bool) {
					in := set(other)
					for _, x := range list {
						if in[x] == want {
							out = append(out, x)
						}
					}
				}
				switch name {
				case "Set Union":
					seen := map[string]bool{}
					for _, x := range append(a, b...) {
						if !seen[x] {
							seen[x] = true
							out = append(out, x)
						}
					}
				case "Set Intersection":
					keep(a, b, true)
				case "Set Difference":
					keep(a, b, false)
				case "Symmetric Difference":
					keep(a, b, false)
					keep(b, a, false)
				case "Cartesian Product":
					lists := make([][]string, len(sets))
					for i, s := range sets {
						lists[i] = strings.Split(s, item)
					}
					return cartesianProduct(ctx, lists, item)
				}
				return []byte(strings.Join(out, item)), nil
			})
		}})
	}
}

// cartesianProduct writes every tuple as "(a,b,c)", joined by sep, the last
// list changing fastest.
func cartesianProduct(ctx context.Context, lists [][]string, sep string) ([]byte, error) {
	const maxTuples = 1_000_000
	count := 1
	for _, l := range lists {
		if count *= len(l); count > maxTuples {
			return nil, engine.ErrLimitExceeded
		}
	}
	size := count * (len(lists) + 1 + len(sep))
	for _, l := range lists {
		n := 0
		for _, x := range l {
			n += len(x)
		}
		if size += n * (count / len(l)); size > maxBuiltOutput {
			return nil, engine.ErrLimitExceeded
		}
	}
	// Lists of one item never change; skipping them keeps each tuple cheap.
	var varying []int
	at := make([]int, len(lists))
	for i, l := range lists {
		if len(l) > 1 {
			varying = append(varying, i)
		}
	}
	var fixed strings.Builder
	var b strings.Builder
	if len(varying) == 0 {
		for _, l := range lists {
			fixed.WriteString(l[0])
			fixed.WriteByte(',')
		}
		return []byte("(" + strings.TrimSuffix(fixed.String(), ",") + ")"), nil
	}
	b.Grow(size)
	for t := range count {
		if t%1000 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if t > 0 {
			b.WriteString(sep)
		}
		b.WriteByte('(')
		for i, l := range lists {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(l[at[i]])
		}
		b.WriteByte(')')
		for k := len(varying) - 1; k >= 0; k-- {
			i := varying[k]
			if at[i]++; at[i] < len(lists[i]) {
				break
			}
			at[i] = 0
		}
	}
	return []byte(b.String()), nil
}

func registerArithModular(reg *engine.Registry) {
	for _, name := range []string{"Extended GCD", "Modular Inverse", "Modular Exponentiation"} {
		name := name
		labels := []string{"Value a", "Value b"}
		defaults := []string{"", ""}
		if name == "Modular Inverse" {
			labels = []string{"Value (a)", "Modulus (m)"}
		}
		if name == "Modular Exponentiation" {
			labels = []string{"Base", "Modulus", "Exponent"}
			defaults = []string{"", "1", ""}
		}
		ing := []engine.Ingredient{}
		for i, label := range labels {
			ing = append(ing, engine.Ingredient{Name: label, Type: "string", Value: defaults[i]})
		}
		register(reg, engine.Operation{ID: strings.ReplaceAll(name, " ", "_"), Name: name, Category: "Arithmetic / Logic", Supported: true, InputType: "text", OutputType: "text", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, env *engine.Env) (*engine.Stream, error) {
			return materializeOut(ctx, in, env, engine.MaxTextInput, func(data []byte) ([]byte, error) {
				a := strings.TrimSpace(engine.ArgString(args, 0, defaults[0]))
				b := strings.TrimSpace(engine.ArgString(args, 1, defaults[1]))
				c := ""
				if name == "Modular Exponentiation" {
					c = strings.TrimSpace(engine.ArgString(args, 2, ""))
					if a == "" && c == "" {
						return nil, fmt.Errorf("ambiguous input")
					}
					if a == "" {
						a = strings.TrimSpace(string(data))
					}
					if c == "" {
						c = strings.TrimSpace(string(data))
					}
				} else {
					if a == "" && b == "" {
						return nil, fmt.Errorf("both values are required")
					}
					if a == "" {
						a = strings.TrimSpace(string(data))
					}
					if b == "" {
						b = strings.TrimSpace(string(data))
					}
				}
				parse := func(s string) (*big.Int, error) {
					x, ok := new(big.Int).SetString(s, 0)
					if !ok {
						x, ok = new(big.Int).SetString(s, 10)
					}
					if !ok {
						return nil, fmt.Errorf("invalid integer %q", s)
					}
					return x, nil
				}
				x, err := parse(a)
				if err != nil {
					return nil, err
				}
				y, err := parse(b)
				if err != nil {
					return nil, err
				}
				if name == "Extended GCD" {
					u, v := new(big.Int), new(big.Int)
					g := new(big.Int).GCD(u, v, x, y)
					return []byte(fmt.Sprintf("gcd: %s\nx: %s\ny: %s", g, u, v)), nil
				}
				if y.Sign() <= 0 {
					return nil, fmt.Errorf("modulus must be greater than zero")
				}
				if name == "Modular Inverse" {
					z := new(big.Int).ModInverse(x, y)
					if z == nil {
						return nil, fmt.Errorf("inverse does not exist")
					}
					return []byte(z.String()), nil
				}
				z, err := parse(c)
				if err != nil {
					return nil, err
				}
				if z.Sign() <= 0 {
					return []byte("1"), nil
				}
				result := new(big.Int).Exp(new(big.Int).Abs(x), z, y)
				if x.Sign() < 0 && z.Bit(0) == 1 {
					result.Neg(result)
				}
				return []byte(result.String()), nil
			})
		}})
	}
}
