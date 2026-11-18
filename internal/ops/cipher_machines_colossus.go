package ops

import (
	"context"
	"cyberchefgo/internal/engine"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func registerCipherMachinesColossus(reg *engine.Registry) {
	opt := func(n string, v ...string) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "option", Value: v[0], Options: v}
	}
	label := func(n string) engine.Ingredient { return engine.Ingredient{Name: n, Type: "label", Value: ""} }
	sw := func(n string) engine.Ingredient {
		return engine.Ingredient{Name: n, Type: "editableOptionShort", Value: "", Options: []string{".", "", "x"}}
	}
	b := func(n string) engine.Ingredient { return engine.Ingredient{Name: n, Type: "boolean", Value: false} }
	ing := []engine.Ingredient{label("Input"), opt("Pattern", "KH Pattern", "ZMUG Pattern", "BREAM Pattern"), opt("QBusZ", "", "Z", "ΔZ"), opt("QBusΧ", "", "Χ", "ΔΧ"), opt("QBusΨ", "", "Ψ", "ΔΨ"), opt("Limitation", "None", "Χ2", "Χ2 + P5", "X2 + Ψ1", "X2 + Ψ1 + P5"), {Name: "K Rack Option", Type: "argSelector", Value: "Select Program", Options: []string{"Select Program", "Top Section - Conditional", "Bottom Section - Addition", "Advanced"}}, opt("Program to run", "", "Letter Count", "1+2=. (1+2 Break In, Find X1,X2)", "4=5=/1=2 (Given X1,X2 find X4,X5)", "/,5,U (Count chars to find X3)"), label("K Rack: Conditional")}
	for r := 1; r <= 3; r++ {
		for q := 1; q <= 5; q++ {
			ing = append(ing, sw(fmt.Sprintf("R%d-Q%d", r, q)))
		}
		ing = append(ing, b(fmt.Sprintf("R%d-Negate", r)), opt(fmt.Sprintf("R%d-Counter", r), "", "1", "2", "3", "4", "5"))
	}
	ing = append(ing, b("Negate All"), label("K Rack: Addition"))
	for q := 1; q <= 5; q++ {
		ing = append(ing, b(fmt.Sprintf("Add-Q%d", q)))
	}
	ing = append(ing, sw("Add-Equals"), b("Add-Counter1"), b("Add Negate All"), sw("Total Motor"), label("Master Control Panel"), engine.Ingredient{Name: "Set Total", Type: "number", Value: 0})
	step := []string{"", "X1", "X2", "X3", "X4", "X5", "M37", "M61", "S1", "S2", "S3", "S4", "S5"}
	ing = append(ing, opt("Fast Step", step...), opt("Slow Step", step...))
	for _, n := range []string{"Χ1", "Χ2", "Χ3", "Χ4", "Χ5", "M61", "M37", "Ψ1", "Ψ2", "Ψ3", "Ψ4", "Ψ5"} {
		ing = append(ing, engine.Ingredient{Name: "Start " + n, Type: "number", Value: 1})
	}
	register(reg, engine.Operation{ID: "Colossus", Name: "Colossus", Category: "Encryption / Encoding", Description: "Simulate Colossus wheel patterns, Q bus and counting programs.", Supported: true, InputType: "string", OutputType: "JSON", Mode: "materialize", Ingredients: ing, Runner: func(ctx context.Context, args []any, in *engine.Stream, _ *engine.Env) (*engine.Stream, error) {
		data, err := io.ReadAll(io.LimitReader(in.Reader, engine.MaxTextInput+1))
		if err != nil {
			return nil, err
		}
		if len(data) > engine.MaxTextInput {
			return nil, engine.ErrLimitExceeded
		}
		out, err := cipherMachinesColossus(ctx, strings.ToUpper(string(data)), args)
		if err != nil {
			return nil, err
		}
		return engine.FromBytes(out), nil
	}})
}

func cipherMachinesColossus(ctx context.Context, input string, args []any) ([]byte, error) {
	a := make([]any, 57)
	copy(a, args)
	s := func(i int) string { return engine.ArgString(a, i, "") }
	b := func(i int) bool { return engine.ArgBool(a, i, false) }
	pattern := engine.ArgString(a, 1, "KH Pattern")
	wheels, ok := cipherMachinesLorenzPatterns[pattern]
	if !ok {
		return nil, fmt.Errorf("invalid wheel pattern")
	}
	tape := make([]int, 0, len(input))
	for _, c := range input {
		k := strings.IndexRune(cipherMachinesLorenzAlphabet, c)
		if c == '+' {
			k = 27
		}
		if c == '-' {
			k = 31
		}
		if c == '.' {
			k = 4
		}
		if k < 0 {
			return nil, fmt.Errorf("Invalid ITA2 character : %c", c)
		}
		tape = append(tape, k)
	}
	if engine.ArgString(a, 6, "Select Program") == "Select Program" {
		switch s(7) {
		case "Letter Count":
			for i := 9; i <= 13; i++ {
				a[i] = ""
			}
			a[14] = false
			a[15] = "1"
			a[22] = ""
			a[29] = ""
			a[30] = false
			a[38] = false
		case "1+2=. (1+2 Break In, Find X1,X2)":
			a[15] = ""
			a[22] = ""
			a[29] = ""
			for i := 32; i <= 36; i++ {
				a[i] = i < 34
			}
			a[37] = "."
			a[38] = true
		case "4=5=/1=2 (Given X1,X2 find X4,X5)":
			for i, v := range []any{".", ".", "", ".", ".", true, "1", "x", "x", "", "x", "x", true, "1"} {
				a[9+i] = v
			}
			a[29] = ""
			a[30] = true
			a[38] = false
		case "/,5,U (Count chars to find X3)":
			for i, v := range []any{".", ".", ".", ".", ".", false, "1", "x", "x", ".", "x", "x", false, "2", "x", "x", "x", ".", ".", false, "3"} {
				a[9+i] = v
			}
			a[30] = false
			a[38] = false
		}
	}
	for r := 0; r < 3; r++ {
		for q := 0; q < 5; q++ {
			v := s(9 + r*7 + q)
			if v != "" && v != "." && v != "x" {
				return nil, fmt.Errorf("invalid R%d-Q%d switch", r+1, q+1)
			}
		}
	}
	for _, i := range []int{37, 40} {
		if v := s(i); v != "" && v != "." && v != "x" {
			return nil, fmt.Errorf("invalid switch")
		}
	}
	total := engine.ArgInt(a, 42, 0)
	if total < 0 || total > 9999 {
		return nil, fmt.Errorf("Set Total must be between 0000 and 9999")
	}
	names := []string{"X1", "X2", "X3", "X4", "X5", "M61", "M37", "S1", "S2", "S3", "S4", "S5"}
	indices := []int{7, 8, 9, 10, 11, 6, 5, 0, 1, 2, 3, 4}
	var start [12]int
	for i, j := range indices {
		start[j] = engine.ArgInt(a, 45+i, 1) - 1
		if start[j] < 0 || start[j] >= cipherMachinesLorenzSizes[j] {
			return nil, fmt.Errorf("invalid %s start", names[i])
		}
	}
	find := func(v string) int {
		if v == "" {
			return -1
		}
		for i, n := range names {
			if n == v {
				return indices[i]
			}
		}
		return -2
	}
	fast, slow := find(s(43)), find(s(44))
	if fast == -2 || slow == -2 {
		return nil, fmt.Errorf("invalid step wheel")
	}
	if fast >= 0 && fast == slow {
		return nil, fmt.Errorf("fast and slow step must differ")
	}
	bit := func(w, p int) int {
		n := len(wheels[w])
		p = (p%n + n) % n
		if wheels[w][n-1-p] == 'x' {
			return 1
		}
		return 0
	}
	pos := start
	var counters [5]int
	var q, prevS [5]int
	motor := 0
	var p5 [2]int
	runs := 1
	var report strings.Builder
	fmt.Fprintf(&report, "%s %s\n", s(43), s(44))
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		counters = [5]int{}
		var prevZ, prevX [5]int
		ptr := pos
		for t, z := range tape {
			if t&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			var xb, sb [5]int
			for i := 0; i < 5; i++ {
				zb := (z >> uint(4-i)) & 1
				xb[i] = bit(7+i, ptr[7+i])
				sb[i] = bit(i, ptr[i])
				switch s(2) {
				case "Z":
					q[i] = zb
				case "ΔZ":
					q[i] = zb ^ prevZ[i]
				}
				prevZ[i] = zb
				switch s(3) {
				case "Χ":
					q[i] ^= xb[i]
				case "ΔΧ":
					q[i] ^= xb[i] ^ prevX[i]
				}
				switch s(4) {
				case "Ψ":
					q[i] ^= sb[i]
				case "ΔΨ":
					q[i] ^= sb[i] ^ prevS[i]
				}
			}
			prevX = xb
			prevS = sb
			var cnt [5]int
			for i := range cnt {
				cnt[i] = -1
			}
			for r := 0; r < 3; r++ {
				c := s(15 + r*7)
				if c == "" {
					continue
				}
				idx := int(c[0] - '1')
				if idx < 0 || idx >= 5 || len(c) != 1 {
					return nil, fmt.Errorf("invalid counter")
				}
				match := true
				for i := 0; i < 5; i++ {
					v := s(9 + r*7 + i)
					if v == "." && q[i] != 0 || v == "x" && q[i] != 1 {
						match = false
					}
				}
				if b(14 + r*7) {
					match = !match
				}
				if cnt[idx] < 0 {
					cnt[idx] = 1
				}
				if !match {
					cnt[idx] = 0
				}
			}
			if b(30) {
				for i := range cnt {
					if cnt[i] >= 0 {
						cnt[i] ^= 1
					}
				}
			}
			if b(38) {
				sum := 0
				for i := 0; i < 5; i++ {
					if b(32 + i) {
						sum ^= q[i]
					}
				}
				eq := -1
				if s(37) == "." {
					eq = 0
				} else if s(37) == "x" {
					eq = 1
				}
				if sum == eq {
					if cnt[0] < 0 {
						cnt[0] = 1
					}
				} else {
					cnt[0] = 0
				}
			}
			for i := range cnt {
				if b(39) && cnt[i] >= 0 {
					cnt[i] ^= 1
				}
				if cnt[i] == 1 && (s(40) == "" || s(40) == "x" && motor == 0 || s(40) == "." && motor == 1) {
					counters[i]++
				}
			}
			p5[1] = p5[0]
			p5[0] = z & 1
			lim := 1
			limitation := s(5)
			x2 := strings.Contains(limitation, "Χ2")
			s1 := strings.Contains(limitation, "Ψ1")
			if x2 {
				lim = bit(8, ptr[8]-1)
			}
			if s1 {
				lim ^= bit(0, ptr[0]-1)
			}
			if strings.Contains(limitation, "P5") {
				lim ^= p5[1] ^ bit(11, ptr[11]-2) ^ bit(4, ptr[4]-2)
			}
			motor = bit(5, ptr[5])
			if x2 || s1 {
				if motor == 0 && lim == 1 {
					motor = 0
				} else {
					motor = 1
				}
			}
			for i := 7; i < 12; i++ {
				ptr[i] = (ptr[i] + 1) % cipherMachinesLorenzSizes[i]
			}
			if motor == 1 {
				for i := 0; i < 5; i++ {
					ptr[i] = (ptr[i] + 1) % cipherMachinesLorenzSizes[i]
				}
			}
			if bit(6, ptr[6]) == 1 {
				ptr[5] = (ptr[5] + 1) % 37
			}
			ptr[6] = (ptr[6] + 1) % 61
		}
		fr, sr := 0, 0
		if fast >= 0 {
			fr = pos[fast] + 1
		}
		if slow >= 0 {
			sr = pos[slow] + 1
		}
		line := ""
		for i, n := range counters {
			if n > total {
				line += fmt.Sprintf("%c%d ", 'a'+i, n)
			}
		}
		if line != "" {
			fmt.Fprintf(&report, "%02d %02d : %s\n", fr, sr, line)
		}
		if report.Len() > engine.MaxOutput {
			return nil, engine.ErrLimitExceeded
		}
		if fast >= 0 {
			pos[fast] = (pos[fast] + 1) % cipherMachinesLorenzSizes[fast]
			if slow >= 0 && pos[fast] == start[fast] {
				pos[slow] = (pos[slow] + 1) % cipherMachinesLorenzSizes[slow]
			}
		}
		runs++
		if pos == start {
			break
		}
	}
	return json.Marshal(struct {
		Printout string `json:"printout"`
		Counters [5]int `json:"counters"`
		Runcount int    `json:"runcount"`
	}{report.String(), counters, runs})
}
