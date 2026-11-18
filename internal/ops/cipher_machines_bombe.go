package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

type cipherMachinesMenuEdge struct {
	a, b   int
	offset int
}
type cipherMachinesBombeOutput struct {
	NLoops int         `json:"nLoops"`
	Result [][3]string `json:"result"`
}
type cipherMachinesBombeRun struct {
	Rotors    []string    `json:"rotors"`
	Reflector string      `json:"reflector"`
	Result    [][3]string `json:"result"`
}

func cipherMachinesLetters(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' {
			r -= 32
		}
		if r >= 'A' && r <= 'Z' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
func cipherMachinesMenu(text, crib string, offset int) ([]cipherMachinesMenuEdge, int, error) {
	if offset < 0 || offset > len(text) || len(crib) == 0 || len(crib) > len(text)-offset {
		return nil, 0, fmt.Errorf("crib must fit within ciphertext")
	}
	parent := [26]int{}
	for i := range parent {
		parent[i] = i
	}
	var root func(int) int
	root = func(x int) int {
		if parent[x] != x {
			parent[x] = root(parent[x])
		}
		return parent[x]
	}
	var edges []cipherMachinesMenuEdge
	loops := 0
	for i := range crib {
		a, b := int(crib[i]-'A'), int(text[i+offset]-'A')
		if a == b {
			return nil, 0, fmt.Errorf("crib cannot encode a letter as itself")
		}
		if root(a) == root(b) {
			loops++
		} else {
			parent[root(a)] = root(b)
		}
		edges = append(edges, cipherMachinesMenuEdge{a, b, i})
	}
	return edges, loops, nil
}
func cipherMachinesBombe(ctx context.Context, text, crib string, offset int, rs []cipherMachinesRotor, ref [26]int, check bool) (cipherMachinesBombeOutput, error) {
	edges, loops, err := cipherMachinesMenu(text, crib, offset)
	if err != nil {
		return cipherMachinesBombeOutput{}, err
	}
	out := cipherMachinesBombeOutput{NLoops: loops, Result: make([][3]string, 0)}
	n := len(rs)
	var connections [26][]int
	for i, e := range edges {
		connections[e.a] = append(connections[e.a], i)
		connections[e.b] = append(connections[e.b], i)
	}
	root := edges[0].a
	for i := range connections {
		if len(connections[i]) > len(connections[root]) {
			root = i
		}
	}
	var table [][26]byte
	table = make([][26]byte, len(edges))
	max := 1
	for i := 0; i < n; i++ {
		max *= 26
	}
	start := make([]int, n)
	for state := 0; state < max; state++ {
		if state%128 == 0 {
			if err := ctx.Err(); err != nil {
				return out, err
			}
		}
		v := state
		for i := n - 1; i >= 0; i-- {
			start[i] = v % 26
			v /= 26
		}
		for j := range edges {
			for x := 0; x < 26; x++ {
				y := x
				for i := n - 1; i >= 0; i-- {
					p := start[i]
					if i == n-1 {
						p = (p + j) % 26
					}
					y = cipherMachinesMod(rs[i].forward[(y+p)%26] - p)
				}
				y = ref[y]
				for i := 0; i < n; i++ {
					p := start[i]
					if i == n-1 {
						p = (p + j) % 26
					}
					y = cipherMachinesMod(rs[i].reverse[(y+p)%26] - p)
				}
				table[j][x] = byte(y)
			}
		}
		// A live wire propagates through the scrambler and the diagonal board.
		propagate := func(seed int) ([26][26]bool, [26]int) {
			var live [26][26]bool
			var counts [26]int
			type pair struct{ a, b int }
			q := make([]pair, 0, 676)
			push := func(a, b int) {
				if !live[a][b] {
					live[a][b] = true
					counts[a]++
					q = append(q, pair{a, b})
				}
			}
			push(root, seed)
			for k := 0; k < len(q); k++ {
				p := q[k]
				push(p.b, p.a)
				for _, id := range connections[p.a] {
					e := edges[id]
					next := e.a
					if next == p.a {
						next = e.b
					}
					push(next, int(table[id][p.b]))
				}
			}
			return live, counts
		}
		var chosen [26]int
		for i := range chosen {
			chosen[i] = -1
		}
		valid := 0
		if check {
			for seed := 0; seed < 26; seed++ {
				live, counts := propagate(seed)
				bad := false
				for _, c := range counts {
					if c > 1 {
						bad = true
						break
					}
				}
				if bad {
					continue
				}
				valid++
				if valid == 1 {
					for i := 0; i < 26; i++ {
						for j := 0; j < 26; j++ {
							if live[i][j] {
								chosen[i] = j
								break
							}
						}
					}
				}
			}
		} else {
			_, counts := propagate(0)
			if counts[root] < 26 {
				valid = 2
			}
		}
		if valid == 0 {
			continue
		}
		pairText := "??"
		var plug [26]int
		for i := range plug {
			plug[i] = i
		}
		if valid == 1 {
			var pairs []string
			for i, j := range chosen {
				if j >= 0 {
					plug[i] = j
					if i <= j {
						pairs = append(pairs, string([]byte{byte('A' + i), byte('A' + j)}))
					}
				}
			}
			pairText = strings.Join(pairs, " ")
		}
		var settings, preview strings.Builder
		for i, p := range start {
			if i == n-1 {
				p = (p + 25) % 26
			}
			settings.WriteByte(byte('A' + p))
		}
		for j, c := range []byte(text[offset:]) {
			x := plug[c-'A']
			for i := n - 1; i >= 0; i-- {
				p := start[i]
				if i == n-1 {
					p = (p + j) % 26
				}
				x = cipherMachinesMod(rs[i].forward[(x+p)%26] - p)
			}
			x = ref[x]
			for i := 0; i < n; i++ {
				p := start[i]
				if i == n-1 {
					p = (p + j) % 26
				}
				x = cipherMachinesMod(rs[i].reverse[(x+p)%26] - p)
			}
			preview.WriteByte(byte(plug[x]) + 'A')
		}
		out.Result = append(out.Result, [3]string{settings.String(), pairText, preview.String()})
		if len(out.Result) > 100000 {
			return out, fmt.Errorf("too many Bombe stops; use a stronger crib")
		}
	}
	return out, nil
}
func registerCipherMachinesBombe(reg *engine.Registry) {
	rotor := func(name string, i int) engine.Ingredient {
		return engine.Ingredient{Name: name, Type: "editableOption", Value: cipherMachinesRotors[i], Options: cipherMachinesRotors}
	}
	ing := []engine.Ingredient{{Name: "Model", Type: "argSelector", Value: "3-rotor", Options: []string{"3-rotor", "4-rotor"}}, {Name: "Left-most (4th) rotor", Type: "editableOption", Value: cipherMachinesFourth[0], Options: cipherMachinesFourth}, rotor("Left-hand rotor", 0), rotor("Middle rotor", 1), rotor("Right-hand rotor", 2), {Name: "Reflector", Type: "editableOption", Value: cipherMachinesReflectors[0], Options: cipherMachinesReflectors}, {Name: "Crib", Type: "string", Value: ""}, {Name: "Crib offset", Type: "number", Value: 0}, {Name: "Use checking machine", Type: "boolean", Value: true}}
	register(reg, engine.Operation{ID: "Bombe", Name: "Bombe", Category: "Encryption / Encoding", Description: "Search Enigma rotor settings using a crib and diagonal-board menu.", Supported: true, InputType: "string", OutputType: "JSON", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		model := engine.ArgString(args, 0, "3-rotor")
		if model != "3-rotor" && model != "4-rotor" {
			return nil, fmt.Errorf("invalid model")
		}
		var rs []cipherMachinesRotor
		for i := 1; i <= 4; i++ {
			if i == 1 && model == "3-rotor" {
				continue
			}
			def := cipherMachinesFourth[0]
			if i > 1 {
				def = cipherMachinesRotors[i-2]
			}
			r, e := cipherMachinesMakeRotor(engine.ArgString(args, i, def), "A", "A")
			if e != nil {
				return nil, e
			}
			rs = append(rs, r)
		}
		ref, e := cipherMachinesPairs(engine.ArgString(args, 5, cipherMachinesReflectors[0]), true)
		if e != nil {
			return nil, e
		}
		raw, e := io.ReadAll(io.LimitReader(in.Reader, engine.MaxTextInput+1))
		if e != nil {
			return nil, e
		}
		if len(raw) > engine.MaxTextInput {
			return nil, engine.ErrLimitExceeded
		}
		out, e := cipherMachinesBombe(ctx, cipherMachinesLetters(string(raw)), cipherMachinesLetters(engine.ArgString(args, 6, "")), engine.ArgInt(args, 7, 0), rs, ref, engine.ArgBool(args, 8, true))
		if e != nil {
			return nil, e
		}
		data, e := json.Marshal(out)
		if e != nil {
			return nil, e
		}
		return engine.FromBytes(data), nil
	}})
}

func registerCipherMachinesMultipleBombe(reg *engine.Registry) {
	ing := []engine.Ingredient{{Name: "Standard Enigmas", Type: "populateMultiOption", Value: "German Service Enigma (First - 3 rotor)", Options: []string{"German Service Enigma (First - 3 rotor)", "German Service Enigma (Second - 3 rotor)", "German Service Enigma (Third - 4 rotor)", "German Service Enigma (Fourth - 4 rotor)", "User defined"}}, {Name: "Main rotors", Type: "text", Value: ""}, {Name: "4th rotor", Type: "text", Value: ""}, {Name: "Reflectors", Type: "text", Value: ""}, {Name: "Crib", Type: "string", Value: ""}, {Name: "Crib offset", Type: "number", Value: 0}, {Name: "Use checking machine", Type: "boolean", Value: true}}
	register(reg, engine.Operation{ID: "Multiple_Bombe", Name: "Multiple Bombe", Category: "Encryption / Encoding", Description: "Search multiple Enigma rotor orders using a crib.", Supported: true, InputType: "string", OutputType: "JSON", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		parse := func(s string) []string {
			if s == "" {
				return nil
			}
			lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
			return lines
		}
		main := parse(engine.ArgString(args, 1, ""))
		fourth := parse(engine.ArgString(args, 2, ""))
		reflectors := parse(engine.ArgString(args, 3, ""))
		if len(main) < 3 || len(reflectors) == 0 {
			return nil, fmt.Errorf("at least three main rotors and one reflector are required")
		}
		if len(fourth) == 0 {
			fourth = []string{""}
		}
		for _, spec := range append(append([]string{}, main...), fourth...) {
			if spec != "" {
				if _, err := cipherMachinesMakeRotor(spec, "A", "A"); err != nil {
					return nil, err
				}
			}
		}
		for _, spec := range reflectors {
			if _, err := cipherMachinesPairs(spec, true); err != nil {
				return nil, err
			}
		}
		raw, err := io.ReadAll(io.LimitReader(in.Reader, engine.MaxTextInput+1))
		if err != nil {
			return nil, err
		}
		if len(raw) > engine.MaxTextInput {
			return nil, engine.ErrLimitExceeded
		}
		text := cipherMachinesLetters(string(raw))
		crib := cipherMachinesLetters(engine.ArgString(args, 4, ""))
		offset := engine.ArgInt(args, 5, 0)
		_, loops, err := cipherMachinesMenu(text, crib, offset)
		if err != nil {
			return nil, err
		}
		out := struct {
			NLoops    int                      `json:"nLoops"`
			BombeRuns []cipherMachinesBombeRun `json:"bombeRuns"`
		}{NLoops: loops, BombeRuns: make([]cipherMachinesBombeRun, 0)}
		for i, a := range main {
			for j, b := range main {
				if i == j || a == b {
					continue
				}
				for k, c := range main {
					if i == k || j == k || a == c || b == c {
						continue
					}
					for _, d := range fourth {
						for _, refl := range reflectors {
							if err := ctx.Err(); err != nil {
								return nil, err
							}
							specs := []string{a, b, c}
							if d != "" {
								specs = append([]string{d}, specs...)
							}
							rs := make([]cipherMachinesRotor, len(specs))
							for n, spec := range specs {
								rs[n], _ = cipherMachinesMakeRotor(spec, "A", "A")
							}
							ref, _ := cipherMachinesPairs(refl, true)
							result, err := cipherMachinesBombe(ctx, text, crib, offset, rs, ref, engine.ArgBool(args, 6, true))
							if err != nil {
								return nil, err
							}
							if len(result.Result) > 0 {
								reverse := make([]string, len(specs))
								for n, s := range specs {
									reverse[len(specs)-1-n] = strings.Split(s, "<")[0]
								}
								out.BombeRuns = append(out.BombeRuns, cipherMachinesBombeRun{Rotors: reverse, Reflector: refl, Result: result.Result})
							}
						}
					}
				}
			}
		}
		data, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		return engine.FromBytes(data), nil
	}})
}
