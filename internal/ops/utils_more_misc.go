package ops

import (
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"cyberchefgo/internal/engine"
)

func utilsMoreRegisterMisc(reg *engine.Registry) {
	sliceIngredients := []engine.Ingredient{
		utilsMoreNumber("Start", 0),
		utilsMoreNumber("Length", 5),
		utilsMoreBool("Apply to each line", false),
	}
	reg.Register(utilsMoreBytesOp("Drop_bytes", "Drop bytes", "Utils", sliceIngredients,
		func(b []byte, a []any) ([]byte, error) { return utilsMoreSliceBytes(b, a, false), nil }))
	reg.Register(utilsMoreBytesOp("Take_bytes", "Take bytes", "Utils", sliceIngredients,
		func(b []byte, a []any) ([]byte, error) { return utilsMoreSliceBytes(b, a, true), nil }))

	// Parse ObjectID timestamp
	reg.Register(utilsMoreStringOp("Parse_ObjectID_timestamp", "Parse ObjectID timestamp", "Utils", nil,
		func(b []byte, _ []any) (string, error) {
			s := utilsMoreStripHex(strings.TrimSpace(string(b)))
			if len(s) != 24 {
				return "", fmt.Errorf("ObjectID must be a 24-character hex string")
			}
			raw, err := hex.DecodeString(s)
			if err != nil {
				return "", fmt.Errorf("invalid ObjectID hex: %w", err)
			}
			secs := int64(raw[0])<<24 | int64(raw[1])<<16 | int64(raw[2])<<8 | int64(raw[3])
			return time.Unix(secs, 0).UTC().Format("2006-01-02T15:04:05.000Z"), nil
		}))

	// Parse UNIX file permissions
	reg.Register(utilsMoreStringOp("Parse_UNIX_file_permissions", "Parse UNIX file permissions", "Utils", nil,
		func(b []byte, _ []any) (string, error) {
			return utilsMoreParsePermissions(strings.TrimSpace(string(b)))
		}))
}

func utilsMoreSliceBytes(data []byte, a []any, take bool) []byte {
	start, length := engine.ArgInt(a, 0, 0), engine.ArgInt(a, 1, 5)
	if !engine.ArgBool(a, 2, false) {
		return utilsMoreSliceOne(data, start, length, take)
	}
	lines := strings.Split(string(data), "\n")
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		sliced := utilsMoreSliceOne([]byte(line), start, length, take)
		out = append(out, string(sliced))
	}
	return []byte(strings.Join(out, "\n"))
}

func utilsMoreSliceOne(data []byte, start, length int, take bool) []byte {
	n := len(data)
	if start < 0 {
		start = n + start
	}
	if length < 0 {
		start += length
		if start < 0 {
			start = n + start
			length = start - length
		} else {
			length = -length
		}
	}
	if start < 0 {
		start = 0
	}
	if start > n {
		start = n
	}
	if length < 0 {
		length = 0
	}
	end := start + length
	if end > n {
		end = n
	}
	if end < start {
		end = start
	}
	if take {
		out := make([]byte, end-start)
		copy(out, data[start:end])
		return out
	}
	out := make([]byte, 0, n-(end-start))
	out = append(out, data[:start]...)
	out = append(out, data[end:]...)
	return out
}

// ---------------------------------------------------------------------------
// Parse UNIX file permissions
// ---------------------------------------------------------------------------

type utilsMorePerms struct {
	d, sl, np, s, cd, bd, dr bool
	sb, su, sg               bool
	ru, wu, eu               bool
	rg, wg, eg               bool
	ro, wo, eo               bool
}

var (
	utilsMoreReOctalPerms   = regexp.MustCompile(`^([0-7]{1,4})`)
	utilsMoreReTextualPerms = regexp.MustCompile(`^([dlpcbDrwxsStT-]{1,10})`)
)

func utilsMoreParsePermissions(input string) (string, error) {
	var p utilsMorePerms
	var textual string
	if m := utilsMoreReOctalPerms.FindStringSubmatch(input); m != nil {
		octal := m[1]
		d, u, g, o := 0, 0, 0, 0
		if len(octal) == 4 {
			d, _ = strconv.Atoi(string(octal[0]))
			u, _ = strconv.Atoi(string(octal[1]))
			g, _ = strconv.Atoi(string(octal[2]))
			o, _ = strconv.Atoi(string(octal[3]))
		} else {
			if len(octal) > 0 {
				u, _ = strconv.Atoi(string(octal[0]))
			}
			if len(octal) > 1 {
				g, _ = strconv.Atoi(string(octal[1]))
			}
			if len(octal) > 2 {
				o, _ = strconv.Atoi(string(octal[2]))
			}
		}
		p.su, p.sg, p.sb = d>>2&1 == 1, d>>1&1 == 1, d&1 == 1
		p.ru, p.wu, p.eu = u>>2&1 == 1, u>>1&1 == 1, u&1 == 1
		p.rg, p.wg, p.eg = g>>2&1 == 1, g>>1&1 == 1, g&1 == 1
		p.ro, p.wo, p.eo = o>>2&1 == 1, o>>1&1 == 1, o&1 == 1
	} else if m := utilsMoreReTextualPerms.FindStringSubmatch(input); m != nil {
		textual = m[1]
		switch textual[0] {
		case 'd':
			p.d = true
		case 'l':
			p.sl = true
		case 'p':
			p.np = true
		case 's':
			p.s = true
		case 'c':
			p.cd = true
		case 'b':
			p.bd = true
		case 'D':
			p.dr = true
		}
		if len(textual) > 1 {
			p.ru = textual[1] == 'r'
		}
		if len(textual) > 2 {
			p.wu = textual[2] == 'w'
		}
		if len(textual) > 3 {
			switch textual[3] {
			case 'x':
				p.eu = true
			case 's':
				p.eu, p.su = true, true
			case 'S':
				p.su = true
			}
		}
		if len(textual) > 4 {
			p.rg = textual[4] == 'r'
		}
		if len(textual) > 5 {
			p.wg = textual[5] == 'w'
		}
		if len(textual) > 6 {
			switch textual[6] {
			case 'x':
				p.eg = true
			case 's':
				p.eg, p.sg = true, true
			case 'S':
				p.sg = true
			}
		}
		if len(textual) > 7 {
			p.ro = textual[7] == 'r'
		}
		if len(textual) > 8 {
			p.wo = textual[8] == 'w'
		}
		if len(textual) > 9 {
			switch textual[9] {
			case 'x':
				p.eo = true
			case 't':
				p.eo, p.sb = true, true
			case 'T':
				p.sb = true
			}
		}
	} else {
		return "", fmt.Errorf("invalid input format; expected octal (e.g. 755) or textual (e.g. drwxr-xr-x) permissions")
	}

	var out strings.Builder
	out.WriteString("Textual representation: ")
	out.WriteString(utilsMorePermsToString(p))
	out.WriteString("\nOctal representation:   ")
	out.WriteString(utilsMorePermsToOctal(p))
	if textual != "" {
		out.WriteString("\nFile type: ")
		out.WriteString(utilsMoreFileType(p))
	}
	if p.su {
		out.WriteString("\nThe setuid flag is set")
	}
	if p.sg {
		out.WriteString("\nThe setgid flag is set")
	}
	if p.sb {
		out.WriteString("\nThe sticky bit is set")
	}
	out.WriteString(`

 +---------+-------+-------+-------+
 |         | User  | Group | Other |
 +---------+-------+-------+-------+
 |    Read |   ` + utilsMoreMark(p.ru) + `   |   ` + utilsMoreMark(p.rg) + `   |   ` + utilsMoreMark(p.ro) + `   |
 +---------+-------+-------+-------+
 |   Write |   ` + utilsMoreMark(p.wu) + `   |   ` + utilsMoreMark(p.wg) + `   |   ` + utilsMoreMark(p.wo) + `   |
 +---------+-------+-------+-------+
 | Execute |   ` + utilsMoreMark(p.eu) + `   |   ` + utilsMoreMark(p.eg) + `   |   ` + utilsMoreMark(p.eo) + `   |
 +---------+-------+-------+-------+`)
	return out.String(), nil
}

func utilsMoreMark(b bool) string {
	if b {
		return "X"
	}
	return " "
}

func utilsMorePermsToString(p utilsMorePerms) string {
	typ := "-"
	switch {
	case p.d:
		typ = "d"
	case p.sl:
		typ = "l"
	case p.np:
		typ = "p"
	case p.s:
		typ = "s"
	case p.cd:
		typ = "c"
	case p.bd:
		typ = "b"
	case p.dr:
		typ = "D"
	}
	var s strings.Builder
	s.WriteString(typ)
	s.WriteByte(utilsMoreBoolByte(p.ru, 'r'))
	s.WriteByte(utilsMoreBoolByte(p.wu, 'w'))
	switch {
	case p.eu && p.su:
		s.WriteByte('s')
	case p.su:
		s.WriteByte('S')
	case p.eu:
		s.WriteByte('x')
	default:
		s.WriteByte('-')
	}
	s.WriteByte(utilsMoreBoolByte(p.rg, 'r'))
	s.WriteByte(utilsMoreBoolByte(p.wg, 'w'))
	switch {
	case p.eg && p.sg:
		s.WriteByte('s')
	case p.sg:
		s.WriteByte('S')
	case p.eg:
		s.WriteByte('x')
	default:
		s.WriteByte('-')
	}
	s.WriteByte(utilsMoreBoolByte(p.ro, 'r'))
	s.WriteByte(utilsMoreBoolByte(p.wo, 'w'))
	switch {
	case p.eo && p.sb:
		s.WriteByte('t')
	case p.sb:
		s.WriteByte('T')
	case p.eo:
		s.WriteByte('x')
	default:
		s.WriteByte('-')
	}
	return s.String()
}

func utilsMoreBoolByte(b bool, c byte) byte {
	if b {
		return c
	}
	return '-'
}

func utilsMorePermsToOctal(p utilsMorePerms) string {
	d, u, g, o := 0, 0, 0, 0
	if p.su {
		d += 4
	}
	if p.sg {
		d += 2
	}
	if p.sb {
		d += 1
	}
	if p.ru {
		u += 4
	}
	if p.wu {
		u += 2
	}
	if p.eu {
		u += 1
	}
	if p.rg {
		g += 4
	}
	if p.wg {
		g += 2
	}
	if p.eg {
		g += 1
	}
	if p.ro {
		o += 4
	}
	if p.wo {
		o += 2
	}
	if p.eo {
		o += 1
	}
	return strconv.Itoa(d) + strconv.Itoa(u) + strconv.Itoa(g) + strconv.Itoa(o)
}

func utilsMoreFileType(p utilsMorePerms) string {
	switch {
	case p.d:
		return "Directory"
	case p.sl:
		return "Symbolic link"
	case p.np:
		return "Named pipe"
	case p.s:
		return "Socket"
	case p.cd:
		return "Character device"
	case p.bd:
		return "Block device"
	case p.dr:
		return "Door"
	default:
		return "Regular file"
	}
}
