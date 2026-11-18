package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"io"
	"strings"
)

var cipherMachinesRotors = []string{"EKMFLGDQVZNTOWYHXUSPAIBRCJ<R", "AJDKSIRUXBLHWTMCQGZNPYFVOE<F", "BDFHJLCPRTXVZNYEIWGAKMUSQO<W", "ESOVPZJAYQUIRHXLNFTGKDCMWB<K", "VZBRGITYUPSDNHLXAWMJQOFECK<A", "JPGVOUMFYQBENHZRDKASXLICTW<AN", "NZJHGRCXMYSWBOUFAIVLPEKQDT<AN", "FKQHTLXOCBJSPDZRAMEWNIUYGV<AN"}
var cipherMachinesFourth = []string{"LEYJVCNIXWPBQMDRTAKZGFUHOS", "FSOKANUERHMBTIYCWLQPZXVGJD"}
var cipherMachinesReflectors = []string{"AY BR CU DH EQ FS GL IP JX KN MO TZ VW", "AF BV CP DJ EI GO HY KR LZ MX NW TQ SU", "AE BN CK DQ FU GY HW IJ LO MP RX SZ TV", "AR BD CO EJ FN GT HK IV LM PW QZ SX UY"}

type cipherMachinesRotor struct {
	forward, reverse [26]int
	pos, ring        int
	steps            string
}

func cipherMachinesMod(n int) int { return (n%26 + 26) % 26 }
func cipherMachinesMakeRotor(spec, ring, pos string) (cipherMachinesRotor, error) {
	var r cipherMachinesRotor
	parts := strings.Split(spec, "<")
	if len(parts) > 2 || len(parts[0]) != 26 || len(ring) != 1 || ring[0] < 'A' || ring[0] > 'Z' || len(pos) != 1 || pos[0] < 'A' || pos[0] > 'Z' {
		return r, fmt.Errorf("invalid rotor, ring or position")
	}
	seen := [26]bool{}
	for i, c := range []byte(parts[0]) {
		if c < 'A' || c > 'Z' || seen[c-'A'] {
			return r, fmt.Errorf("rotor wiring must be a permutation of A-Z")
		}
		seen[c-'A'] = true
		r.forward[i] = int(c - 'A')
		r.reverse[c-'A'] = i
	}
	if len(parts) == 2 {
		seen = [26]bool{}
		for _, c := range []byte(parts[1]) {
			if c < 'A' || c > 'Z' || seen[c-'A'] {
				return r, fmt.Errorf("invalid rotor stepping points")
			}
			seen[c-'A'] = true
		}
		r.steps = parts[1]
	}
	r.ring = int(ring[0] - 'A')
	r.pos = int(pos[0] - 'A')
	return r, nil
}
func cipherMachinesPairs(s string, full bool) ([26]int, error) {
	var m [26]int
	var used [26]bool
	for i := range m {
		m[i] = i
	}
	count := 0
	for _, p := range strings.Fields(s) {
		if len(p) != 2 || p[0] < 'A' || p[0] > 'Z' || p[1] < 'A' || p[1] > 'Z' {
			return m, fmt.Errorf("invalid letter pair")
		}
		a, b := int(p[0]-'A'), int(p[1]-'A')
		if a == b {
			continue
		}
		if used[a] || used[b] {
			return m, fmt.Errorf("letter used more than once")
		}
		used[a] = true
		used[b] = true
		m[a] = b
		m[b] = a
		count += 2
	}
	if full && count != 26 {
		return m, fmt.Errorf("reflector must cover all letters")
	}
	return m, nil
}
func registerCipherMachines(reg *engine.Registry) {
	registerCipherMachinesColossus(reg)
	registerCipherMachinesSigaba(reg)
	registerCipherMachinesTypex(reg)
	registerCipherMachinesLorenz(reg)
	registerCipherMachinesBombe(reg)
	registerCipherMachinesMultipleBombe(reg)
	letters := strings.Split("ABCDEFGHIJKLMNOPQRSTUVWXYZ", "")
	ing := []engine.Ingredient{{Name: "Model", Type: "argSelector", Value: "3-rotor", Options: []string{"3-rotor", "4-rotor"}}, {Name: "Left-most (4th) rotor", Type: "editableOption", Value: cipherMachinesFourth[0], Options: cipherMachinesFourth}, {Name: "Left-most rotor ring setting", Type: "option", Value: "A", Options: letters}, {Name: "Left-most rotor initial value", Type: "option", Value: "A", Options: letters}}
	names := []string{"Left-hand rotor", "Middle rotor", "Right-hand rotor"}
	for i, n := range names {
		ing = append(ing, engine.Ingredient{Name: n, Type: "editableOption", Value: cipherMachinesRotors[i], Options: cipherMachinesRotors}, engine.Ingredient{Name: n + " ring setting", Type: "option", Value: "A", Options: letters}, engine.Ingredient{Name: n + " initial value", Type: "option", Value: "A", Options: letters})
	}
	ing = append(ing, engine.Ingredient{Name: "Reflector", Type: "editableOption", Value: cipherMachinesReflectors[0], Options: cipherMachinesReflectors}, engine.Ingredient{Name: "Plugboard", Type: "string", Value: ""}, engine.Ingredient{Name: "Strict output", Type: "boolean", Value: true})
	register(reg, engine.Operation{ID: "Enigma", Name: "Enigma", Category: "Encryption / Encoding", Description: "Encipher or decipher with the Enigma machine.", Supported: true, InputType: "string", OutputType: "string", Mode: "stream", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		model := engine.ArgString(args, 0, "3-rotor")
		if model != "3-rotor" && model != "4-rotor" {
			return nil, fmt.Errorf("invalid Enigma model")
		}
		defaults := []string{cipherMachinesFourth[0], cipherMachinesRotors[0], cipherMachinesRotors[1], cipherMachinesRotors[2]}
		var rotors []cipherMachinesRotor
		for i := 0; i < 4; i++ {
			if i == 0 && model == "3-rotor" {
				continue
			}
			r, err := cipherMachinesMakeRotor(engine.ArgString(args, 1+3*i, defaults[i]), engine.ArgString(args, 2+3*i, "A"), engine.ArgString(args, 3+3*i, "A"))
			if err != nil {
				return nil, err
			}
			rotors = append(rotors, r)
		}
		ref, err := cipherMachinesPairs(engine.ArgString(args, 13, cipherMachinesReflectors[0]), true)
		if err != nil {
			return nil, err
		}
		plug, err := cipherMachinesPairs(engine.ArgString(args, 14, ""), false)
		if err != nil {
			return nil, err
		}
		strict := engine.ArgBool(args, 15, true)
		count := 0
		return engine.PipeTransform(ctx, in, func(rd io.Reader, w io.Writer) error {
			buf := make([]byte, engine.BufSize)
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				n, e := rd.Read(buf)
				out := make([]byte, 0, n+n/5+1)
				for _, c := range buf[:n] {
					if c >= 'a' && c <= 'z' {
						c -= 32
					}
					if c < 'A' || c > 'Z' {
						if !strict {
							out = append(out, c)
						}
						continue
					}
					last := len(rotors) - 1
					right, mid := &rotors[last], &rotors[last-1]
					rightTurn := strings.ContainsRune(right.steps, rune('A'+(right.pos+1)%26))
					midTurn := strings.ContainsRune(mid.steps, rune('A'+(mid.pos+1)%26))
					if midTurn {
						rotors[last-2].pos = (rotors[last-2].pos + 1) % 26
					}
					if rightTurn || midTurn {
						mid.pos = (mid.pos + 1) % 26
					}
					right.pos = (right.pos + 1) % 26
					x := plug[c-'A']
					for i := last; i >= 0; i-- {
						r := rotors[i]
						shift := r.pos - r.ring
						x = cipherMachinesMod(r.forward[cipherMachinesMod(x+shift)] - shift)
					}
					x = ref[x]
					for i := 0; i <= last; i++ {
						r := rotors[i]
						shift := r.pos - r.ring
						x = cipherMachinesMod(r.reverse[cipherMachinesMod(x+shift)] - shift)
					}
					x = plug[x]
					if strict && count > 0 && count%5 == 0 {
						out = append(out, ' ')
					}
					out = append(out, byte(x)+'A')
					count++
				}
				if _, err := w.Write(out); err != nil {
					return err
				}
				if e == io.EOF {
					return nil
				}
				if e != nil {
					return e
				}
			}
		}), nil
	}})
}
