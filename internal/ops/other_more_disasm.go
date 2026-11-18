package ops

import (
	"encoding/hex"
	"fmt"
	"strings"

	"cyberchefgo/internal/engine"
)

// These disassemblers are deliberately small, dependency-free decoders for the
// instruction forms most often seen in shellcode and compiler output. Unknown
// encodings are rendered as "(bad)" (x86) or "undefined" (ARM) instead of
// failing the whole operation; the descriptions below state the limitation.
func otherMoreRegisterDisasm(reg *engine.Registry) {
	otherMoreAddString(reg, "Disassemble x86", "Other",
		"Disassembles common 16, 32 and 64 bit x86 instructions from hexadecimal, with Intel-style syntax. This self-contained decoder covers the usual stack, move, arithmetic, jump and syscall encodings; rare or vector instructions are shown as (bad). The compatibility option is accepted for recipe compatibility.",
		[]engine.Ingredient{
			otherMoreOption("Bit mode", []string{"64", "32", "16"}, "64"),
			otherMoreOption("Compatibility", []string{"Full x86 architecture", "Knights Corner", "Larrabee", "Cyrix", "Geode", "Centaur", "X86/486"}, "Full x86 architecture"),
			otherMoreNumber("Code Segment (CS)", 16),
			otherMoreNumber("Offset (IP)", 0),
			otherMoreBool("Show instruction hex", true),
			otherMoreBool("Show instruction position", true),
		},
		func(b []byte, args []any) (string, error) {
			return otherMoreDisasmX86(string(b),
				engine.ArgInt(args, 2, 16), engine.ArgInt(args, 3, 0),
				engine.ArgBool(args, 4, true), engine.ArgBool(args, 5, true),
				engine.ArgString(args, 0, "64"))
		})

	otherMoreAddString(reg, "Disassemble ARM", "Other",
		"Disassembles common ARM (32-bit) and ARM64 (AArch64) instructions from hexadecimal. A compact built-in decoder handles branches, data processing and loads/stores; other encodings are shown as undefined. Thumb modes are accepted but decoded as ARM instructions.",
		[]engine.Ingredient{
			otherMoreOption("Architecture", []string{"ARM (32-bit)", "ARM64 (AArch64)"}, "ARM (32-bit)"),
			otherMoreOption("Mode", []string{"ARM", "Thumb", "Thumb + Cortex-M", "ARMv8"}, "ARM"),
			otherMoreOption("Endianness", []string{"Little Endian", "Big Endian"}, "Little Endian"),
			otherMoreNumber("Starting address (hex)", 0),
			otherMoreBool("Show instruction hex", true),
			otherMoreBool("Show instruction position", true),
		},
		func(b []byte, args []any) (string, error) {
			return otherMoreDisasmARM(string(b), args)
		})
}

// -------------------------------------------------------------------- x86 ---

var (
	otherMoreReg8  = []string{"al", "cl", "dl", "bl", "spl", "bpl", "sil", "dil", "r8b", "r9b", "r10b", "r11b", "r12b", "r13b", "r14b", "r15b"}
	otherMoreReg16 = []string{"ax", "cx", "dx", "bx", "sp", "bp", "si", "di", "r8w", "r9w", "r10w", "r11w", "r12w", "r13w", "r14w", "r15w"}
	otherMoreReg32 = []string{"eax", "ecx", "edx", "ebx", "esp", "ebp", "esi", "edi", "r8d", "r9d", "r10d", "r11d", "r12d", "r13d", "r14d", "r15d"}
	otherMoreReg64 = []string{"rax", "rcx", "rdx", "rbx", "rsp", "rbp", "rsi", "rdi", "r8", "r9", "r10", "r11", "r12", "r13", "r14", "r15"}
)

func otherMoreX86RegName(index, size int) string {
	if index < 0 || index >= 16 {
		return "?"
	}
	switch size {
	case 1:
		return otherMoreReg8[index]
	case 2:
		return otherMoreReg16[index]
	case 4:
		return otherMoreReg32[index]
	default:
		return otherMoreReg64[index]
	}
}

func otherMoreX86Signed(v uint64, bytes int) int64 {
	switch bytes {
	case 1:
		return int64(int8(byte(v)))
	case 2:
		return int64(int16(uint16(v)))
	default:
		return int64(int32(uint32(v)))
	}
}

func otherMoreX86Hex(v int64) string {
	if v < 0 {
		return fmt.Sprintf("-0x%x", -v)
	}
	return fmt.Sprintf("0x%x", v)
}

// otherMoreX86ModRM decodes the r/m operand and returns the (REX-extended)
// register field, the operand text and the number of bytes consumed.
func otherMoreX86ModRM(code []byte, pos int, rex byte, mode, size int) (string, int, int, bool) {
	if pos >= len(code) {
		return "", 0, 0, false
	}
	modrm := code[pos]
	used := 1
	mod := int(modrm >> 6)
	reg := int((modrm >> 3) & 7)
	rm := int(modrm & 7)
	if rex&0x04 != 0 {
		reg += 8
	}
	if mod == 3 {
		if rex&0x01 != 0 {
			rm += 8
		}
		return otherMoreX86RegName(rm, size), reg, used, true
	}
	if mode == 16 {
		bases := []string{"bx+si", "bx+di", "bp+si", "bp+di", "si", "di", "bp", "bx"}
		base := bases[rm]
		if mod == 0 && rm == 6 {
			base = ""
		}
		dispBytes := 0
		if mod == 1 {
			dispBytes = 1
		} else if mod == 2 || (mod == 0 && rm == 6) {
			dispBytes = 2
		}
		if pos+used+dispBytes > len(code) {
			return "", reg, used, false
		}
		var disp uint64
		for i := 0; i < dispBytes; i++ {
			disp |= uint64(code[pos+used+i]) << (8 * i)
		}
		used += dispBytes
		parts := []string{}
		if base != "" {
			parts = append(parts, base)
		}
		if dispBytes > 0 {
			parts = append(parts, otherMoreX86Hex(otherMoreX86Signed(disp, dispBytes)))
		}
		return "[" + strings.Join(parts, "+") + "]", reg, used, true
	}

	baseReg := rm
	indexReg := -1
	scale := 1
	hasBase := !(mod == 0 && rm == 5)
	if rex&0x01 != 0 {
		baseReg += 8
	}
	if rm == 4 {
		if pos+used >= len(code) {
			return "", reg, used, false
		}
		sib := code[pos+used]
		used++
		scale = 1 << (sib >> 6)
		idx := int((sib >> 3) & 7)
		if rex&0x02 != 0 {
			idx += 8
		}
		if idx != 4 {
			indexReg = idx
		}
		baseReg = int(sib & 7)
		if rex&0x01 != 0 {
			baseReg += 8
		}
		hasBase = !(mod == 0 && (sib&7) == 5)
	}
	dispBytes := 0
	if mod == 1 {
		dispBytes = 1
	} else if mod == 2 || (mod == 0 && !hasBase) {
		dispBytes = 4
	}
	if pos+used+dispBytes > len(code) {
		return "", reg, used, false
	}
	var disp uint64
	for i := 0; i < dispBytes; i++ {
		disp |= uint64(code[pos+used+i]) << (8 * i)
	}
	used += dispBytes
	parts := []string{}
	if hasBase {
		parts = append(parts, otherMoreX86RegName(baseReg, 4))
	} else if mode == 64 {
		parts = append(parts, "rip")
	}
	if indexReg >= 0 {
		name := otherMoreX86RegName(indexReg, 4)
		if scale > 1 {
			name = fmt.Sprintf("%s*%d", name, scale)
		}
		parts = append(parts, name)
	}
	if dispBytes > 0 {
		parts = append(parts, otherMoreX86Hex(otherMoreX86Signed(disp, dispBytes)))
	}
	if len(parts) == 0 {
		parts = append(parts, "0x0")
	}
	return "[" + strings.Join(parts, "+") + "]", reg, used, true
}

func otherMoreDisasmX86(input string, cs, ip int, showHex, showPos bool, bitMode string) (string, error) {
	code, err := otherMoreHexInput(input)
	if err != nil {
		return "", err
	}
	if len(code) == 0 {
		return "", nil
	}
	mode := 64
	switch bitMode {
	case "32":
		mode = 32
	case "16":
		mode = 16
	case "64":
	default:
		return "", fmt.Errorf("Invalid mode value")
	}
	if cs < 0 || ip < 0 {
		return "", fmt.Errorf("invalid code segment or offset")
	}
	var lines []string
	for off := 0; off < len(code); {
		text, used := otherMoreX86Instruction(code[off:], mode, uint64(ip)+uint64(off))
		if used < 1 {
			used = 1
		}
		if used > len(code)-off {
			used = len(code) - off
		}
		var line strings.Builder
		if showPos {
			if mode == 16 {
				fmt.Fprintf(&line, "%04X:%04X ", uint64(cs)&0xffff, (uint64(ip)+uint64(off))&0xffff)
			} else if mode == 32 {
				fmt.Fprintf(&line, "%08X ", (uint64(ip)+uint64(off))&0xffffffff)
			} else {
				fmt.Fprintf(&line, "%016X ", uint64(ip)+uint64(off))
			}
		}
		if showHex {
			raw := strings.ToUpper(hex.EncodeToString(code[off : off+used]))
			line.WriteString(raw + strings.Repeat(" ", 32-len(raw)) + " ")
		}
		line.WriteString(text)
		lines = append(lines, line.String())
		off += used
	}
	return strings.Join(lines, "\n"), nil
}

func otherMoreX86Instruction(code []byte, mode int, addr uint64) (string, int) {
	pos := 0
	var rex byte
	for pos < len(code) {
		switch code[pos] {
		case 0xf0, 0xf2, 0xf3, 0x66, 0x67:
			pos++
			continue
		}
		if mode == 64 && code[pos] >= 0x40 && code[pos] <= 0x4f {
			rex = code[pos]
			pos++
			continue
		}
		break
	}
	if pos >= len(code) {
		return "(bad)", 1
	}
	size := 4
	if mode == 16 {
		size = 2
	}
	if mode == 64 && rex&0x08 != 0 {
		size = 8
	}
	op := code[pos]
	pos++

	readAt := func(at, n int) (uint64, bool) {
		if at < 0 || at+n > len(code) {
			return 0, false
		}
		var v uint64
		for i := 0; i < n; i++ {
			v |= uint64(code[at+i]) << (8 * i)
		}
		return v, true
	}
	read := func(n int) (uint64, bool) {
		v, ok := readAt(pos, n)
		if ok {
			pos += n
		}
		return v, ok
	}
	modrm := func(sz int) (string, int, int, bool) {
		return otherMoreX86ModRM(code, pos, rex, mode, sz)
	}

	// Single-byte ALU forms: ADD/OR/ADC/SBB/AND/SUB/XOR/CMP.
	if op < 0x40 && op&7 <= 5 {
		mnemonics := []string{"add", "or", "adc", "sbb", "and", "sub", "xor", "cmp"}[op>>3]
		switch op & 7 {
		case 0, 1:
			sz := 1
			if op&7 == 1 {
				sz = size
			}
			rm, reg, used, ok := modrm(sz)
			if !ok {
				return "(bad)", pos + used
			}
			return fmt.Sprintf("%s %s, %s", mnemonics, rm, otherMoreX86RegName(reg, sz)), pos + used
		case 2, 3:
			sz := 1
			if op&7 == 3 {
				sz = size
			}
			rm, reg, used, ok := modrm(sz)
			if !ok {
				return "(bad)", pos + used
			}
			return fmt.Sprintf("%s %s, %s", mnemonics, otherMoreX86RegName(reg, sz), rm), pos + used
		case 4:
			v, ok := read(1)
			if !ok {
				return "(bad)", pos
			}
			return fmt.Sprintf("%s al, 0x%x", mnemonics, v), pos
		default:
			n := 4
			if mode == 16 {
				n = 2
			}
			v, ok := read(n)
			if !ok {
				return "(bad)", pos
			}
			acc := otherMoreX86RegName(0, size)
			return fmt.Sprintf("%s %s, 0x%x", mnemonics, acc, v), pos
		}
	}

	switch op {
	case 0xb8, 0xb9, 0xba, 0xbb, 0xbc, 0xbd, 0xbe, 0xbf: // mov reg, imm
		n := 4
		if mode == 16 {
			n = 2
		} else if size == 8 {
			n = 8
		}
		v, ok := read(n)
		if !ok {
			return "(bad)", pos
		}
		reg := int(op-0xb8) + int(rex&1)*8
		return fmt.Sprintf("mov %s, 0x%x", otherMoreX86RegName(reg, size), v), pos
	case 0x68: // push imm32
		v, ok := read(4)
		if !ok {
			return "(bad)", pos
		}
		return fmt.Sprintf("push 0x%x", v), pos
	case 0x6a: // push imm8
		v, ok := read(1)
		if !ok {
			return "(bad)", pos
		}
		return fmt.Sprintf("push %s", otherMoreX86Hex(otherMoreX86Signed(v, 1))), pos
	case 0x84, 0x85: // test
		sz := 1
		if op == 0x85 {
			sz = size
		}
		rm, reg, used, ok := modrm(sz)
		if !ok {
			return "(bad)", pos + used
		}
		return fmt.Sprintf("test %s, %s", rm, otherMoreX86RegName(reg, sz)), pos + used
	case 0x88, 0x89: // mov r/m, r
		sz := 1
		if op == 0x89 {
			sz = size
		}
		rm, reg, used, ok := modrm(sz)
		if !ok {
			return "(bad)", pos + used
		}
		return fmt.Sprintf("mov %s, %s", rm, otherMoreX86RegName(reg, sz)), pos + used
	case 0x8a, 0x8b: // mov r, r/m
		sz := 1
		if op == 0x8b {
			sz = size
		}
		rm, reg, used, ok := modrm(sz)
		if !ok {
			return "(bad)", pos + used
		}
		return fmt.Sprintf("mov %s, %s", otherMoreX86RegName(reg, sz), rm), pos + used
	case 0x8d: // lea
		rm, reg, used, ok := modrm(size)
		if !ok || !strings.HasPrefix(rm, "[") {
			return "(bad)", pos + used
		}
		return fmt.Sprintf("lea %s, %s", otherMoreX86RegName(reg, size), rm), pos + used
	case 0x90:
		return "nop", pos
	case 0xc3:
		return "ret", pos
	case 0xc9:
		return "leave", pos
	case 0xc7: // mov r/m, imm32
		rm, reg, used, ok := modrm(size)
		if !ok {
			return "(bad)", pos + used
		}
		n := 4
		if mode == 16 {
			n = 2
		}
		v, ok2 := readAt(pos+used, n)
		if !ok2 {
			return "(bad)", pos + used
		}
		if reg&7 != 0 {
			return "(bad)", pos + used + n
		}
		return fmt.Sprintf("mov %s, 0x%x", rm, v), pos + used + n
	case 0xe8, 0xe9: // call/jmp rel32
		v, ok := read(4)
		if !ok {
			return "(bad)", pos
		}
		mn := "call"
		if op == 0xe9 {
			mn = "jmp"
		}
		target := addr + uint64(pos) + uint64(otherMoreX86Signed(v, 4))
		return fmt.Sprintf("%s 0x%x", mn, target), pos
	case 0xeb: // jmp rel8
		v, ok := read(1)
		if !ok {
			return "(bad)", pos
		}
		target := addr + uint64(pos) + uint64(otherMoreX86Signed(v, 1))
		return fmt.Sprintf("jmp 0x%x", target), pos
	case 0xf4:
		return "hlt", pos
	case 0x0f:
		if pos >= len(code) {
			return "(bad)", pos
		}
		op2 := code[pos]
		pos++
		switch op2 {
		case 0x05:
			return "syscall", pos
		case 0x1f:
			rm, _, used, ok := modrm(size)
			if !ok {
				return "(bad)", pos + used
			}
			return "nop dword ptr " + rm, pos + used
		case 0x31:
			return "rdtsc", pos
		case 0xa2:
			return "cpuid", pos
		case 0xaf:
			rm, reg, used, ok := modrm(size)
			if !ok {
				return "(bad)", pos + used
			}
			return fmt.Sprintf("imul %s, %s", otherMoreX86RegName(reg, size), rm), pos + used
		case 0xb6, 0xb7, 0xbe, 0xbf:
			srcSize := 1
			mn := "movzx"
			if op2 == 0xb7 || op2 == 0xbf {
				srcSize = 2
			}
			if op2 == 0xbe || op2 == 0xbf {
				mn = "movsx"
			}
			rm, reg, used, ok := modrm(srcSize)
			if !ok {
				return "(bad)", pos + used
			}
			return fmt.Sprintf("%s %s, %s", mn, otherMoreX86RegName(reg, size), rm), pos + used
		default:
			if op2 >= 0x80 && op2 <= 0x8f {
				v, ok := read(4)
				if !ok {
					return "(bad)", pos
				}
				mn := []string{"jo", "jno", "jb", "jae", "je", "jne", "jbe", "ja", "js", "jns", "jp", "jnp", "jl", "jge", "jle", "jg"}[op2-0x80]
				target := addr + uint64(pos) + uint64(otherMoreX86Signed(v, 4))
				return fmt.Sprintf("%s 0x%x", mn, target), pos
			}
			return "(bad)", pos
		}
	}

	if op >= 0x50 && op <= 0x5f {
		reg := int(op&7) + int(rex&1)*8
		mn := "push"
		if op >= 0x58 {
			mn = "pop"
			reg = int(op&7) + int(rex&1)*8
		}
		return fmt.Sprintf("%s %s", mn, otherMoreX86RegName(reg, size)), pos
	}
	if op >= 0x70 && op <= 0x7f {
		v, ok := read(1)
		if !ok {
			return "(bad)", pos
		}
		mn := []string{"jo", "jno", "jb", "jae", "je", "jne", "jbe", "ja", "js", "jns", "jp", "jnp", "jl", "jge", "jle", "jg"}[op-0x70]
		target := addr + uint64(pos) + uint64(otherMoreX86Signed(v, 1))
		return fmt.Sprintf("%s 0x%x", mn, target), pos
	}

	// Group 1 immediate ALU operations: 80, 81 and 83.
	if op == 0x80 || op == 0x81 || op == 0x83 {
		sz := 1
		if op != 0x80 {
			sz = size
		}
		rm, reg, used, ok := modrm(sz)
		if !ok {
			return "(bad)", pos + used
		}
		n := 1
		if op == 0x81 {
			n = 4
			if mode == 16 {
				n = 2
			}
		}
		v, ok2 := readAt(pos+used, n)
		if !ok2 {
			return "(bad)", pos + used
		}
		mn := []string{"add", "or", "adc", "sbb", "and", "sub", "xor", "cmp"}[reg&7]
		return fmt.Sprintf("%s %s, %s", mn, rm, otherMoreX86Hex(otherMoreX86Signed(v, n))), pos + used + n
	}

	return "(bad)", pos
}

// -------------------------------------------------------------------- ARM ---

var otherMoreARMConds = []string{"eq", "ne", "cs", "cc", "mi", "pl", "vs", "vc", "hi", "ls", "ge", "lt", "gt", "le", "", "al"}
var otherMoreARMRegs = []string{"r0", "r1", "r2", "r3", "r4", "r5", "r6", "r7", "r8", "r9", "r10", "r11", "r12", "sp", "lr", "pc"}
var otherMoreARM64Regs = []string{"w0", "w1", "w2", "w3", "w4", "w5", "w6", "w7", "w8", "w9", "w10", "w11", "w12", "w13", "w14", "w15"}

func otherMoreARMReg(n int, arm64 bool, sixtyFour bool) string {
	if n < 0 || n > 15 {
		return "?"
	}
	if !arm64 {
		return otherMoreARMRegs[n]
	}
	if sixtyFour {
		return []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7", "x8", "x9", "x10", "x11", "x12", "x13", "x14", "x15"}[n]
	}
	return otherMoreARM64Regs[n]
}

func otherMoreARMSignExtend(v uint32, bits uint) int64 {
	shift := 32 - bits
	return int64(int32(v<<shift) >> shift)
}

func otherMoreARM32Decode(word uint32, addr uint64) string {
	cond := int(word >> 28)
	suffix := otherMoreARMConds[cond]
	if cond == 0xf {
		suffix = ""
	}
	addCond := func(mn string) string {
		if suffix != "" && suffix != "al" {
			return mn + suffix
		}
		return mn
	}

	// Branch and branch with link.
	if word&0x0e000000 == 0x0a000000 {
		link := word&(1<<24) != 0
		mn := addCond("b")
		if link {
			mn = addCond("bl")
		}
		if cond == 0xf {
			mn = "blx"
		}
		off := otherMoreARMSignExtend(word&0x00ffffff, 24) << 2
		return fmt.Sprintf("%s 0x%x", mn, uint64(int64(addr)+8+off))
	}
	// BX / BLX register.
	if word&0x0ffffff0 == 0x012fff10 {
		return addCond("bx") + " " + otherMoreARMReg(int(word&0xf), false, false)
	}
	// Data processing (immediate or register).
	if word&0x0c000000 == 0 {
		opcode := int((word >> 21) & 0xf)
		setFlags := word&(1<<20) != 0
		rn := int((word >> 16) & 0xf)
		rd := int((word >> 12) & 0xf)
		operand := word & 0xfff
		mnemonics := []string{"and", "eor", "sub", "rsb", "add", "adc", "sbc", "rsc", "tst", "teq", "cmp", "cmn", "orr", "mov", "msr", "undefined"}
		mn := mnemonics[opcode]
		if mn == "undefined" {
			return "undefined"
		}
		noDest := opcode >= 8 && opcode <= 11
		if setFlags && !noDest && mn != "mov" && mn != "movs" {
			mn += "s"
		}
		mn = addCond(mn)
		if noDest {
			mn = addCond(mnemonics[opcode])
		}
		opText := ""
		if word&(1<<25) != 0 {
			rot := int((operand>>8)&0xf) * 2
			imm := uint32(operand & 0xff)
			rotated := imm
			if rot != 0 {
				rotated = (imm >> rot) | (imm << (32 - rot))
			}
			opText = fmt.Sprintf("#0x%x", rotated)
		} else {
			// Register operand, optionally with a shift.
			rm := int(operand & 0xf)
			shiftType := int((operand >> 5) & 3)
			amount := int((operand >> 7) & 0x1f)
			byRegister := operand&(1<<4) != 0
			if amount == 0 && !byRegister {
				opText = otherMoreARMReg(rm, false, false)
			} else {
				shift := []string{"lsl", "lsr", "asr", "ror"}[shiftType]
				if byRegister {
					opText = fmt.Sprintf("%s, %s %s", otherMoreARMReg(rm, false, false), shift, otherMoreARMReg(int((operand>>8)&0xf), false, false))
				} else {
					opText = fmt.Sprintf("%s, %s #%d", otherMoreARMReg(rm, false, false), shift, amount)
				}
			}
		}
		if noDest {
			return fmt.Sprintf("%s %s, %s", mn, otherMoreARMReg(rn, false, false), opText)
		}
		if mnemonics[opcode] == "mov" && rn == 0 && operand == 0 && !setFlags && cond == 0xe {
			return "nop"
		}
		if mnemonics[opcode] == "mov" {
			return fmt.Sprintf("%s %s, %s", mn, otherMoreARMReg(rd, false, false), opText)
		}
		return fmt.Sprintf("%s %s, %s, %s", mn, otherMoreARMReg(rd, false, false), otherMoreARMReg(rn, false, false), opText)
	}
	// Load/store with immediate offset.
	if word&0x0e000000 == 0x04000000 {
		preIndex := word&(1<<24) != 0
		up := word&(1<<23) != 0
		byteOp := word&(1<<22) != 0
		load := word&(1<<20) != 0
		rn := int((word >> 16) & 0xf)
		rd := int((word >> 12) & 0xf)
		imm := int64(word & 0xfff)
		if !up {
			imm = -imm
		}
		mn := "str"
		if load {
			mn = "ldr"
		}
		if byteOp {
			mn += "b"
		}
		mn = addCond(mn)
		base := otherMoreARMReg(rn, false, false)
		if preIndex {
			return fmt.Sprintf("%s %s, [%s, %s]", mn, otherMoreARMReg(rd, false, false), base, otherMoreX86Hex(imm))
		}
		return fmt.Sprintf("%s %s, [%s], %s", mn, otherMoreARMReg(rd, false, false), base, otherMoreX86Hex(imm))
	}
	return "undefined"
}

func otherMoreARM64Decode(word uint32, addr uint64) string {
	switch word {
	case 0xd503201f:
		return "nop"
	case 0xd65f03c0:
		return "ret"
	}
	if word&0xfc000000 == 0x94000000 {
		off := otherMoreARMSignExtend(word&0x03ffffff, 26) << 2
		return fmt.Sprintf("bl 0x%x", uint64(int64(addr)+off))
	}
	// MOVZ / MOVK.
	if word&0x7f800000 == 0x52800000 || word&0x7f800000 == 0x72800000 {
		mn := "mov"
		if word&0x7f800000 == 0x72800000 {
			mn = "movk"
		}
		sixtyFour := word&(1<<31) != 0
		hw := (word >> 21) & 3
		imm := uint64((word>>5)&0xffff) << (16 * hw)
		return fmt.Sprintf("%s %s, #0x%x", mn, otherMoreARMReg(int(word&0x1f), true, sixtyFour), imm)
	}
	// ADD/SUB immediate.
	for _, spec := range []struct {
		mask, value uint32
		mn          string
	}{
		{0xffc00000, 0x91000000, "add"},
		{0xffc00000, 0xd1000000, "sub"},
		{0xffc00000, 0x11000000, "add"},
		{0xffc00000, 0x51000000, "sub"},
	} {
		if word&spec.mask == spec.value {
			sixtyFour := word&(1<<31) != 0
			imm := uint64((word >> 10) & 0xfff)
			if word&(1<<22) != 0 {
				imm <<= 12
			}
			return fmt.Sprintf("%s %s, %s, #0x%x", spec.mn,
				otherMoreARMReg(int(word&0x1f), true, sixtyFour),
				otherMoreARMReg(int((word>>5)&0x1f), true, sixtyFour), imm)
		}
	}
	// ADD/SUB shifted register.
	for _, spec := range []struct {
		mask, value uint32
		mn          string
	}{
		{0xffe0fc00, 0x8b000000, "add"},
		{0xffe0fc00, 0xcb000000, "sub"},
		{0xffe0fc00, 0x0b000000, "add"},
		{0xffe0fc00, 0x4b000000, "sub"},
	} {
		if word&spec.mask == spec.value {
			sixtyFour := word&(1<<31) != 0
			return fmt.Sprintf("%s %s, %s, %s", spec.mn,
				otherMoreARMReg(int(word&0x1f), true, sixtyFour),
				otherMoreARMReg(int((word>>5)&0x1f), true, sixtyFour),
				otherMoreARMReg(int((word>>16)&0x1f), true, sixtyFour))
		}
	}
	// LDR/STR unsigned offset.
	for _, spec := range []struct {
		value uint32
		mn    string
		scale uint64
	}{
		{0xf9400000, "ldr", 8},
		{0xf9000000, "str", 8},
		{0xb9400000, "ldr", 4},
		{0xb9000000, "str", 4},
	} {
		if word&0xffc00000 == spec.value {
			sixtyFour := spec.scale == 8
			imm := uint64((word>>10)&0xfff) * spec.scale
			return fmt.Sprintf("%s %s, [%s, #0x%x]", spec.mn,
				otherMoreARMReg(int(word&0x1f), true, sixtyFour),
				otherMoreARMReg(int((word>>5)&0x1f), true, sixtyFour), imm)
		}
	}
	return "undefined"
}

func otherMoreDisasmARM(input string, args []any) (string, error) {
	code, err := otherMoreHexInput(input)
	if err != nil {
		return "", err
	}
	if len(code) == 0 {
		return "", nil
	}
	arch := engine.ArgString(args, 0, "ARM (32-bit)")
	modeName := engine.ArgString(args, 1, "ARM")
	bigEndian := engine.ArgString(args, 2, "Little Endian") == "Big Endian"
	start := engine.ArgInt(args, 3, 0)
	showHex := engine.ArgBool(args, 4, true)
	showPos := engine.ArgBool(args, 5, true)
	if start < 0 {
		return "", fmt.Errorf("invalid starting address")
	}
	isARM64 := arch == "ARM64 (AArch64)"
	if !isARM64 && arch != "ARM (32-bit)" {
		return "", fmt.Errorf("invalid architecture")
	}
	_ = modeName // Thumb modes use the ARM decoder for their 32-bit encodings.
	if len(code)%4 != 0 {
		return "", fmt.Errorf("ARM instructions must be a multiple of 4 bytes")
	}
	var lines []string
	for off := 0; off+4 <= len(code); off += 4 {
		raw := code[off : off+4]
		var word uint32
		if bigEndian {
			for _, b := range raw {
				word = word<<8 | uint32(b)
			}
		} else {
			for i, b := range raw {
				word |= uint32(b) << (8 * i)
			}
		}
		text := otherMoreARM32Decode(word, uint64(start)+uint64(off))
		if isARM64 {
			text = otherMoreARM64Decode(word, uint64(start)+uint64(off))
		}
		var line strings.Builder
		if showPos {
			fmt.Fprintf(&line, "0x%08x  ", uint64(start)+uint64(off))
		}
		if showHex {
			h := hex.EncodeToString(raw)
			line.WriteString(h + strings.Repeat(" ", 16-len(h)) + "  ")
		}
		line.WriteString(text)
		lines = append(lines, line.String())
	}
	return strings.Join(lines, "\n"), nil
}
