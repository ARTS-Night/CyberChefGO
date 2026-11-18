package ops

import (
	"bufio"
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"io"
	"strings"
	"unicode"
)

// Example wirings published by CyberChef; real Typex key material is not public.
var cipherMachinesTypexRotors = []string{
	"MCYLPQUVRXGSAOWNBJEZDTFKHI<BFHNQUW", "KHWENRCBISXJQGOFMAPVYZDLTU<BFHNQUW", "BYPDZMGIKQCUSATREHOJNLFWXV<BFHNQUW", "ZANJCGDLVHIXOBRPMSWQUKFYET<BFHNQUW", "QXBGUTOVFCZPJIHSWERYNDAMLK<BFHNQUW", "BDCNWUEIQVFTSXALOGZJYMHKPR<BFHNQUW", "WJUKEIABMSGFTQZVCNPHORDXYL<BFHNQUW", "TNVCZXDIPFWQKHSJMAOYLEURGB<BFHNQUW",
}

const cipherMachinesTypexReflector = "AN BC FG IE KD LU MH OR TS VZ WQ XJ YP"

func cipherMachinesTypexReverse(r *cipherMachinesRotor) {
	var f, inv [26]int
	for i, v := range r.forward {
		f[cipherMachinesMod(-v)] = cipherMachinesMod(-i)
	}
	for i, v := range f {
		inv[v] = i
	}
	r.forward = f
	r.reverse = inv
}
func registerCipherMachinesTypex(reg *engine.Registry) {
	letters := strings.Split("ABCDEFGHIJKLMNOPQRSTUVWXYZ", "")
	names := []string{"1st (left-hand) rotor", "2nd rotor", "3rd (middle) rotor", "4th (static) rotor", "5th (right-hand, static) rotor"}
	prefixes := []string{"1st", "2nd", "3rd", "4th", "5th"}
	var ing []engine.Ingredient
	for i, n := range names {
		p := prefixes[i] + " rotor"
		ing = append(ing, engine.Ingredient{Name: n, Type: "editableOption", Value: cipherMachinesTypexRotors[i], Options: cipherMachinesTypexRotors}, engine.Ingredient{Name: p + " reversed", Type: "boolean", Value: false}, engine.Ingredient{Name: p + " ring setting", Type: "option", Value: "A", Options: letters}, engine.Ingredient{Name: p + " initial value", Type: "option", Value: "A", Options: letters})
	}
	ing = append(ing, engine.Ingredient{Name: "Reflector", Type: "editableOption", Value: cipherMachinesTypexReflector, Options: []string{cipherMachinesTypexReflector}}, engine.Ingredient{Name: "Plugboard", Type: "string", Value: ""}, engine.Ingredient{Name: "Typex keyboard emulation", Type: "option", Value: "None", Options: []string{"None", "Encrypt", "Decrypt"}}, engine.Ingredient{Name: "Strict output", Type: "boolean", Value: true})
	register(reg, engine.Operation{ID: "Typex", Name: "Typex", Category: "Encryption / Encoding", Description: "Encipher or decipher using a five-rotor Typex machine.", Supported: true, InputType: "string", OutputType: "string", Mode: "stream", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		var rotors [5]cipherMachinesRotor
		for i := range rotors {
			r, e := cipherMachinesMakeRotor(engine.ArgString(args, 4*i, cipherMachinesTypexRotors[i]), engine.ArgString(args, 4*i+2, "A"), engine.ArgString(args, 4*i+3, "A"))
			if e != nil {
				return nil, fmt.Errorf("rotor %d: %w", i+1, e)
			}
			if engine.ArgBool(args, 4*i+1, false) {
				cipherMachinesTypexReverse(&r)
			}
			rotors[i] = r
		}
		ref, e := cipherMachinesPairs(engine.ArgString(args, 20, cipherMachinesTypexReflector), true)
		if e != nil {
			return nil, e
		}
		plug := engine.ArgString(args, 21, "")
		if plug == "" {
			plug = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		}
		p, e := cipherMachinesMakeRotor(plug, "A", "A")
		if e != nil {
			return nil, fmt.Errorf("plugboard: %w", e)
		}
		// The input stator reverses the contact numbering relative to Enigma.
		for i := range p.forward {
			p.forward[i] = cipherMachinesMod(-p.forward[i])
		}
		for i, v := range p.forward {
			p.reverse[v] = i
		}
		keyboard := engine.ArgString(args, 22, "None")
		if keyboard != "None" && keyboard != "Encrypt" && keyboard != "Decrypt" {
			return nil, fmt.Errorf("invalid keyboard mode")
		}
		strict := engine.ArgBool(args, 23, true)
		return engine.PipeTransform(ctx, in, func(src io.Reader, dst io.Writer) error {
			reader := bufio.NewReader(src)
			writer := bufio.NewWriter(dst)
			count := 0
			figures := false
			// Character positions on the Typex figures keyboard.
			keyLetters := "QWERTYUIOPASDFGHKLCBNM"
			keySymbols := []rune("1234567890-/Z%X£()V',.")
			emit := func(c rune) error {
				if strict && keyboard != "Decrypt" && count > 0 && count%5 == 0 {
					if err := writer.WriteByte(' '); err != nil {
						return err
					}
				}
				if _, err := writer.WriteRune(c); err != nil {
					return err
				}
				if c >= 'A' && c <= 'Z' {
					count++
				}
				return nil
			}
			crypt := func(c rune) error {
				if c < 'A' || c > 'Z' {
					if !strict {
						return emit(c)
					}
					return nil
				}
				fast, mid := &rotors[2], &rotors[1]
				a := strings.ContainsRune(fast.steps, rune('A'+(fast.pos+1)%26))
				b := strings.ContainsRune(mid.steps, rune('A'+(mid.pos+1)%26))
				if b {
					rotors[0].pos = (rotors[0].pos + 1) % 26
				}
				if a || b {
					mid.pos = (mid.pos + 1) % 26
				}
				fast.pos = (fast.pos + 1) % 26
				x := p.forward[c-'A']
				for i := 4; i >= 0; i-- {
					r := rotors[i]
					s := r.pos - r.ring
					x = cipherMachinesMod(r.forward[cipherMachinesMod(x+s)] - s)
				}
				x = ref[x]
				for i := 0; i < 5; i++ {
					r := rotors[i]
					s := r.pos - r.ring
					x = cipherMachinesMod(r.reverse[cipherMachinesMod(x+s)] - s)
				}
				c = rune('A' + p.reverse[x])
				if keyboard == "Decrypt" {
					switch c {
					case 'X':
						return emit(' ')
					case 'V':
						figures = false
						return nil
					case 'Z':
						figures = true
						return nil
					}
					if figures {
						i := strings.IndexRune(keyLetters, c)
						if i < 0 {
							return fmt.Errorf("invalid figures character %c", c)
						}
						return emit(keySymbols[i])
					}
				}
				return emit(c)
			}
			for {
				if err := ctx.Err(); err != nil {
					return err
				}
				c, _, err := reader.ReadRune()
				if err == io.EOF {
					return writer.Flush()
				}
				if err != nil {
					return err
				}
				if strict && keyboard == "Encrypt" && !(c >= 'A' && c <= 'Z') && !(c >= 'a' && c <= 'z') && c != ' ' && !strings.ContainsRune("1234567890-/%\u00a3()',.", c) {
					continue
				}
				if keyboard == "Encrypt" {
					if c == ' ' {
						if err = crypt('X'); err != nil {
							return err
						}
						continue
					}
					i := -1
					for j, s := range keySymbols {
						if s == c {
							i = j
							break
						}
					}
					if i >= 0 {
						if !figures {
							if err = crypt('Z'); err != nil {
								return err
							}
							figures = true
						}
						if err = crypt(rune(keyLetters[i])); err != nil {
							return err
						}
						continue
					}
					if figures {
						if err = crypt('V'); err != nil {
							return err
						}
						figures = false
					}
				}
				if c < 128 {
					c = unicode.ToUpper(c)
				}
				if err = crypt(c); err != nil {
					return err
				}
			}
		}), nil
	}})
}
