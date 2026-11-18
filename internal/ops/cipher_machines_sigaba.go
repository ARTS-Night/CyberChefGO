package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"fmt"
	"io"
	"strings"
)

var cipherMachinesSigabaCR = []string{"SRGWANHPJZFXVIDQCEUKBYOLMT", "THQEFSAZVKJYULBODCPXNIMWRG", "XDTUYLEVFNQZBPOGIRCSMHWKAJ", "LOHDMCWUPSTNGVXYFJREQIKBZA", "ERXWNZQIJYLVOFUMSGHTCKPBDA", "FQECYHJIOUMDZVPSLKRTGWXBAN", "TBYIUMKZDJSOPEWXVANHLCFQGR", "QZUPDTFNYIAOMLEBWJXCGHKRSV", "CZWNHEMPOVXLKRSIDGJFYBTQAU", "ENPXJVKYQBFZTICAGMOHWRLDUS"}
var cipherMachinesSigabaIndex = []string{"6201348957", "6147253089", "8239647510", "7194835260", "4873205916"}

type cipherMachinesSigabaRotor struct {
	f, inv         []int
	pos, dir, size int
}

func cipherMachinesSigabaMake(wiring, position string, base byte, reverse bool) (cipherMachinesSigabaRotor, error) {
	n := 26
	if base == '0' {
		n = 10
	}
	r := cipherMachinesSigabaRotor{f: make([]int, n), inv: make([]int, n), dir: 1, size: n}
	if len(wiring) != n || len(position) != 1 || position[0] < base || int(position[0]-base) >= n {
		return r, fmt.Errorf("invalid SIGABA rotor or position")
	}
	seen := make([]bool, n)
	for i, c := range []byte(wiring) {
		if c < base || int(c-base) >= n || seen[int(c-base)] {
			return r, fmt.Errorf("SIGABA wiring must be a permutation")
		}
		x := int(c - base)
		seen[x] = true
		r.f[i] = x
		r.inv[x] = i
	}
	if reverse {
		r.f, r.inv = r.inv, r.f
		r.dir = -1
	}
	r.pos = int(position[0] - base)
	return r, nil
}
func (r *cipherMachinesSigabaRotor) crypt(x int, backwards bool) int {
	n := r.size
	a := (r.pos + r.dir*x + n) % n
	if backwards {
		a = r.inv[a]
	} else {
		a = r.f[a]
	}
	return ((a-r.pos)*r.dir%n + n) % n
}
func (r *cipherMachinesSigabaRotor) step() { r.pos = (r.pos - r.dir + r.size) % r.size }
func registerCipherMachinesSigaba(reg *engine.Registry) {
	letters := strings.Split("ABCDEFGHIJKLMNOPQRSTUVWXYZ", "")
	digits := strings.Split("0123456789", "")
	names := []string{"1st (left-hand)", "2nd", "3rd (middle)", "4th", "5th (right-hand)"}
	short := []string{"1st", "2nd", "3rd", "4th", "5th"}
	ing := []engine.Ingredient{}
	for _, bank := range []string{"cipher", "control"} {
		for i := 0; i < 5; i++ {
			ing = append(ing, engine.Ingredient{Name: names[i] + " " + bank + " rotor", Type: "editableOption", Value: cipherMachinesSigabaCR[0], Options: cipherMachinesSigabaCR}, engine.Ingredient{Name: short[i] + " " + bank + " rotor reversed", Type: "boolean", Value: false}, engine.Ingredient{Name: short[i] + " " + bank + " rotor initial value", Type: "option", Value: "A", Options: letters})
		}
	}
	for i := 0; i < 5; i++ {
		ing = append(ing, engine.Ingredient{Name: names[i] + " index rotor", Type: "editableOption", Value: cipherMachinesSigabaIndex[0], Options: cipherMachinesSigabaIndex}, engine.Ingredient{Name: short[i] + " index rotor initial value", Type: "option", Value: "0", Options: digits})
	}
	ing = append(ing, engine.Ingredient{Name: "SIGABA mode", Type: "option", Value: "Encrypt", Options: []string{"Encrypt", "Decrypt"}})
	register(reg, engine.Operation{ID: "SIGABA", Name: "SIGABA", Category: "Encryption / Encoding", Description: "SIGABA cipher with cipher, control and index rotor banks. Encryption maps spaces to Z and Z to X.", Supported: true, InputType: "string", OutputType: "string", Mode: "stream", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		var cr [10]cipherMachinesSigabaRotor
		var ix [5]cipherMachinesSigabaRotor
		for i := range cr {
			r, e := cipherMachinesSigabaMake(engine.ArgString(args, 3*i, cipherMachinesSigabaCR[0]), engine.ArgString(args, 3*i+2, "A"), 'A', engine.ArgBool(args, 3*i+1, false))
			if e != nil {
				return nil, e
			}
			cr[i] = r
		}
		for i := range ix {
			r, e := cipherMachinesSigabaMake(engine.ArgString(args, 30+2*i, cipherMachinesSigabaIndex[0]), engine.ArgString(args, 31+2*i, "0"), '0', false)
			if e != nil {
				return nil, e
			}
			ix[i] = r
		}
		mode := engine.ArgString(args, 40, "Encrypt")
		if mode != "Encrypt" && mode != "Decrypt" {
			return nil, fmt.Errorf("invalid SIGABA mode")
		}
		return engine.PipeTransform(ctx, in, func(rd io.Reader, w io.Writer) error {
			buf := make([]byte, engine.BufSize)
			for {
				if e := ctx.Err(); e != nil {
					return e
				}
				n, e := rd.Read(buf)
				for j, c := range buf[:n] {
					if c >= 'a' && c <= 'z' {
						c -= 32
					}
					if mode == "Encrypt" && c == ' ' {
						c = 'Z'
					} else if mode == "Encrypt" && c == 'Z' {
						c = 'X'
					}
					if c < 'A' || c > 'Z' {
						return fmt.Errorf("SIGABA input must contain only letters and encryption spaces")
					}
					x := int(c - 'A')
					if mode == "Encrypt" {
						for k := 0; k < 5; k++ {
							x = cr[k].crypt(x, false)
						}
					} else {
						for k := 4; k >= 0; k-- {
							x = cr[k].crypt(x, true)
						}
					}
					buf[j] = byte(x) + 'A'
					if mode == "Decrypt" && buf[j] == 'Z' {
						buf[j] = ' '
					}
					// Control outputs F through I activate index inputs through a fixed commutator.
					var active [10]bool
					mapping := [26]int{9, 1, 2, 3, 3, 4, 4, 4, 5, 5, 5, 6, 6, 6, 6, 7, 7, 7, 7, 7, 8, 8, 8, 8, 8, 8}
					for s := 5; s <= 8; s++ {
						x = s
						for k := 9; k >= 5; k-- {
							x = cr[k].crypt(x, true)
						}
						x = mapping[x]
						for k := 0; k < 5; k++ {
							x = ix[k].crypt(x, false)
						}
						active[x] = true
					}
					if cr[7].pos == 14 {
						if cr[8].pos == 14 {
							cr[6].step()
						}
						cr[8].step()
					}
					cr[7].step()
					pairs := [5][2]int{{0, 9}, {7, 8}, {5, 6}, {3, 4}, {1, 2}}
					for k, p := range pairs {
						if active[p[0]] || active[p[1]] {
							cr[k].step()
						}
					}
				}
				if _, err := w.Write(buf[:n]); err != nil {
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
