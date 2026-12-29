package main_test

import (
	"encoding/binary"
	"fmt"
	"testing"

	main "github.com/paskozdilar/riscv-emulator"
)

const MemSize = 4096

// TestLBU tests basic operations of LBU.
// Syntax: LBU rd, imm(rs1)
// Semantics: rd = zero_extend(mem[rs1 + imm])
func TestLBU(t *testing.T) {
	opcode, funct3 := int(main.OpCodeLoad), int(main.Funct3LoadLBU)
	tests := []struct {
		name         string
		val, rd, rs1 int
		base, offset int
	}{
		{name: "offset", val: 42, rd: 3, rs1: 4, base: 0x100, offset: 0x100},
		{name: "zero offset", val: 42, rd: 1, rs1: 2, base: 0x200, offset: 0x0},
		{name: "negative offset", val: 42, rd: 5, rs1: 6, base: 0x300, offset: -0x100},
		{name: "high bits", val: 0xff, rd: 7, rs1: 8, base: 0x400, offset: -0x200},
		{name: "same register", val: 42, rd: 9, rs1: 9, base: 0x500, offset: -0x300},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val, rd, rs1 := tc.val, tc.rd, tc.rs1
			base, offset := tc.base, tc.offset
			inst := encodeI(offset, rs1, funct3, rd, opcode)
			instName := fmt.Sprintf("LBU x%d, %x(x%d)", rd, offset, rs1)

			m := main.NewMachine(main.WithMemSize(MemSize))
			m.X[rs1] = main.RAMBase + uint64(base)
			if rd != rs1 {
				m.X[rd] = uint64(val) ^ 0xffffffffffffffff
			}
			m.Mem[base+offset] = uint8(val)
			binary.LittleEndian.PutUint32(m.Mem, inst)

			pcInst := m.PC
			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.X[rd], uint64(val); got != want {
				t.Fatalf("%s, got: %x, want: %x", instName, got, want)
			}
			if got, want := m.PC, pcInst+4; got != want {
				t.Fatalf("PC check, got: %x, want: %x", got, want)
			}
		})
	}
}

// TestLBUZeroDest tests that LBU doesn't set x0.
func TestLBUZeroDest(t *testing.T) {
	opcode, funct3 := int(main.OpCodeLoad), int(main.Funct3LoadLBU)
	base, offset := 0x100, 0
	val, rd, rs1 := 42, 0, 1
	inst := encodeI(offset, rs1, funct3, rd, opcode)
	instName := fmt.Sprintf("LBU x%d, %x(x%d)", rd, offset, rs1)

	m := main.NewMachine(main.WithMemSize(MemSize))
	m.X[rs1] = main.RAMBase + uint64(base)
	m.Mem[base+offset] = uint8(val)
	binary.LittleEndian.PutUint32(m.Mem, inst)

	if err := m.Step(); err != nil {
		t.Fatalf("%s: %v", instName, err)
	}
	if got, want := m.X[rd], uint64(0); got != want {
		t.Fatalf("%s, got: %x, want: %x", instName, got, want)
	}
}

// TestLBUOutOfBounds tests that out-of-bounds read returns an error.
func TestLBUOutOfBounds(t *testing.T) {
	opcode, funct3 := int(main.OpCodeLoad), int(main.Funct3LoadLBU)
	tests := []struct {
		name         string
		base, offset int
	}{
		{name: "under ram base", base: 0x100, offset: -0x200},
		{name: "above mem size", base: MemSize - 0x100, offset: 0x200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, offset := tc.base, tc.offset
			rd, rs1 := 1, 2
			inst := encodeI(offset, rs1, funct3, rd, opcode)
			instName := fmt.Sprintf("LBU x%d, %x(x%d)", rd, offset, rs1)

			m := main.NewMachine(main.WithMemSize(MemSize))
			m.X[rs1] = main.RAMBase + uint64(base)
			binary.LittleEndian.PutUint32(m.Mem, inst)

			if err := m.Step(); err == nil {
				t.Fatalf("%s: want error, got nil", instName)
			}
		})
	}
}

// TestADDI tests basic operations of ADDI.
// Syntax: ADDI rd, rs1, imm
// Semantics: rd = rs1 + imm
func TestADDI(t *testing.T) {
	opcode, funct3 := int(main.OpCodeImm), int(main.Funct3ImmADDI)
	tests := []struct {
		name         string
		val, rd, rs1 int
		imm          int
	}{
		{name: "identity", val: 67, rd: 1, rs1: 2, imm: 0},
		{name: "positive", val: 67, rd: 1, rs1: 2, imm: 42},
		{name: "negative", val: 42, rd: 3, rs1: 4, imm: -25},
		{name: "same register", val: 42, rd: 9, rs1: 9, imm: 25},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val, rd, rs1 := tc.val, tc.rd, tc.rs1
			imm := tc.imm
			inst := encodeI(imm, rs1, funct3, rd, opcode)
			instName := fmt.Sprintf("ADDI x%d, x%d, %x", rd, rs1, imm)

			m := main.NewMachine(main.WithMemSize(MemSize))
			m.X[rs1] = uint64(val - imm)
			if rd != rs1 {
				m.X[rd] = uint64(val) ^ 0xffffffffffffffff
			}
			binary.LittleEndian.PutUint32(m.Mem, inst)

			pcInst := m.PC
			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.X[rd], uint64(val); got != want {
				t.Fatalf("%s, got: %x, want: %x", instName, got, want)
			}
			if got, want := m.PC, pcInst+4; got != want {
				t.Fatalf("PC check, got: %x, want: %x", got, want)
			}
		})
	}
}

// TestADDIZeroDest tests that ADDI doesn't set x0.
func TestADDIZeroDest(t *testing.T) {
	opcode, funct3 := int(main.OpCodeImm), int(main.Funct3ImmADDI)
	val, rd, rs1 := 42, 0, 1
	imm := 25
	inst := encodeI(imm, rs1, funct3, rd, opcode)
	instName := fmt.Sprintf("ADDI x%d, x%d, %x", rd, rs1, imm)

	m := main.NewMachine(main.WithMemSize(MemSize))
	m.X[rs1] = uint64(val - imm)
	binary.LittleEndian.PutUint32(m.Mem, inst)

	if err := m.Step(); err != nil {
		t.Fatalf("%s: %v", instName, err)
	}
	if got, want := m.X[rd], uint64(0); got != want {
		t.Fatalf("%s, got: %x, want: %x", instName, got, want)
	}
}

// TestAUIPC tests basic operations of AUIPC.
// Syntax: AUIPC rd, imm
// Semantics: rd = pcInst + (imm << 12)
func TestAUIPC(t *testing.T) {
	opcode := int(main.OpCodeAUIPC)
	tests := []struct {
		name        string
		pc, rd, imm int
	}{
		{name: "zero value", pc: 0x0, rd: 1, imm: 0x0},
		{name: "with immediate", pc: 0x0, rd: 2, imm: 0x100},
		{name: "with pc", pc: 0x200, rd: 3, imm: 0x0},
		{name: "with both", pc: 0x300, rd: 4, imm: 0x400},
		{name: "negative immediate", pc: 0x300, rd: 4, imm: -0x1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pc, rd, imm := tc.pc, tc.rd, tc.imm
			val := main.RAMBase + uint64(pc) + uint64(imm)<<12
			inst := encodeU(imm, rd, opcode)
			instName := fmt.Sprintf("AUIPC x%d, %x", rd, imm)

			m := main.NewMachine(main.WithMemSize(4096))
			m.PC = main.RAMBase + uint64(pc)
			binary.LittleEndian.PutUint32(m.Mem[pc:], inst)

			pcInst := m.PC
			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.X[rd], val; got != want {
				t.Fatalf("%s, got: %x, want: %x", instName, got, want)
			}
			if got, want := m.PC, pcInst+4; got != want {
				t.Fatalf("PC check, got: %x, want: %x", got, want)
			}
		})
	}
}

// TestAUIPCZeroDest tests that AUIPC doesn't set x0.
func TestAUIPCZeroDest(t *testing.T) {
	opcode := int(main.OpCodeAUIPC)
	pc, rd, imm := 0x500, 0, 0x600
	inst := encodeU(imm, rd, opcode)
	instName := fmt.Sprintf("AUIPC x%d, %x", rd, imm)

	m := main.NewMachine(main.WithMemSize(4096))
	m.PC = main.RAMBase + uint64(pc)
	binary.LittleEndian.PutUint32(m.Mem[pc:], inst)

	if err := m.Step(); err != nil {
		t.Fatalf("%s: %v", instName, err)
	}
	if got, want := m.X[rd], uint64(0); got != want {
		t.Fatalf("%s, got: %x, want: %x", instName, got, want)
	}
}

// TestSB tests basic operations of SB.
// Syntax: <op> rs2, imm(rs1)
// Semantics: mem[rs1 + imm] = rs2 (8-bit)
func TestSB(t *testing.T) {
	opcode, funct3 := int(main.OpCodeStore), int(main.Funct3StoreSB)
	tests := []struct {
		name          string
		val, rs1, rs2 int
		base, offset  int
	}{
		{name: "offset", val: 42, rs1: 1, rs2: 2, base: 0x100, offset: 0x100},
		{name: "zero offset", val: 42, rs1: 3, rs2: 4, base: 0x200, offset: 0x0},
		{name: "negative offset", val: 42, rs1: 5, rs2: 6, base: 0x300, offset: -0x100},
		{name: "truncate", val: 0xaabbccff, rs1: 7, rs2: 8, base: 0x400, offset: -0x200},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val, rs1, rs2 := tc.val, tc.rs1, tc.rs2
			base, offset := tc.base, tc.offset
			inst := encodeS(offset, rs2, rs1, funct3, opcode)
			instName := fmt.Sprintf("SB x%d, %x(x%d)", rs2, offset, rs1)

			m := main.NewMachine(main.WithMemSize(MemSize))
			m.X[rs1] = main.RAMBase + uint64(base)
			m.X[rs2] = uint64(val)
			binary.LittleEndian.PutUint32(m.Mem, inst)

			pcInst := m.PC
			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.Mem[base+offset], uint8(val); got != want {
				t.Fatalf("%s, got: %x, want: %x", instName, got, want)
			}
			if got, want := m.Mem[base+offset+1], uint8(0); got != want {
				t.Fatalf("%s spilled, got: %x, want: %x", instName, got, want)
			}
			if got, want := m.PC, pcInst+4; got != want {
				t.Fatalf("PC check, got: %x, want: %x", got, want)
			}
		})
	}
}

// TestSBOutOfBounds tests that out-of-bounds store returns an error.
func TestSBOutOfBounds(t *testing.T) {
	opcode, funct3 := int(main.OpCodeStore), int(main.Funct3StoreSB)
	val, rs1, rs2 := 42, 1, 2
	tests := []struct {
		name         string
		base, offset int
	}{
		{name: "under ram base", base: 0x100, offset: -0x200},
		{name: "above mem size", base: MemSize - 0x100, offset: 0x200},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			base, offset := tc.base, tc.offset
			inst := encodeS(offset, rs2, rs1, funct3, opcode)
			instName := fmt.Sprintf("SB x%d, %x(x%d)", rs2, offset, rs1)

			m := main.NewMachine(main.WithMemSize(MemSize))
			m.X[rs1] = main.RAMBase + uint64(base)
			m.X[rs2] = uint64(val)
			binary.LittleEndian.PutUint32(m.Mem, inst)

			if err := m.Step(); err == nil {
				t.Fatalf("%s: expected error, got nil", instName)
			}
		})
	}
}

// TestLUI tests basic operations of LUI.
// Syntax: LUI rd, imm
// Semantics: rd = imm << 12
func TestLUI(t *testing.T) {
	opcode := int(main.OpCodeLUI)
	tests := []struct {
		name    string
		rd, imm int
	}{
		{name: "positive", rd: 1, imm: 0x1},
		{name: "negative", rd: 2, imm: -0x2},
		{name: "zero", rd: 3, imm: 0x0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			imm, rd := tc.imm, tc.rd
			val := uint64(imm) << 12
			inst := encodeU(imm, rd, opcode)
			instName := fmt.Sprintf("LUI x%d, %x", rd, imm)

			m := main.NewMachine(main.WithMemSize(MemSize))
			if rd != 0 {
				m.X[rd] = val ^ 0xffffffffffffffff
			}
			binary.LittleEndian.PutUint32(m.Mem, inst)

			pcInst := m.PC
			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.X[rd], val; got != want {
				t.Fatalf("%s, got: %x, want: %x", instName, got, want)
			}
			if got, want := m.PC, pcInst+4; got != want {
				t.Fatalf("PC check, got: %x, want: %x", got, want)
			}
		})
	}
}

// TestLUIZeroDest tests that LUI doesn't set x0.
func TestLUIZeroDest(t *testing.T) {
	opcode := int(main.OpCodeLUI)
	imm, rd := 0x400, 0
	inst := encodeU(imm, rd, opcode)
	instName := fmt.Sprintf("LUI x%d, %x", rd, imm)

	m := main.NewMachine(main.WithMemSize(MemSize))
	binary.LittleEndian.PutUint32(m.Mem, inst)

	if err := m.Step(); err != nil {
		t.Fatalf("%s: %v", instName, err)
	}
	if got, want := m.X[rd], uint64(0); got != want {
		t.Fatalf("%s, got: %x, want: %x", instName, got, want)
	}
}

// TestBNE tests basic operations of LUI.
// Syntax: BNE rs1, rs2, imm
// Semantics: pc = pcInst + imm if rs1 != rs2
func TestBNE(t *testing.T) {
	opcode, funct3 := int(main.OpCodeBranch), int(main.Funct3BranchBNE)
	tests := []struct {
		name           string
		pc, rs1, rs2   int
		rs1Val, rs2Val uint64
		offset         int
	}{
		{name: "positive offset", pc: 0x100, rs1: 1, rs2: 2, rs1Val: 1, rs2Val: 2, offset: 0x10},
		{name: "negative offset", pc: 0x100, rs1: 3, rs2: 4, rs1Val: 1, rs2Val: 2, offset: -0x10},
		{name: "zero rs2", pc: 0x100, rs1: 5, rs2: 0, rs1Val: 1, rs2Val: 0, offset: 0x14},
		{name: "imm bit 11", pc: 0x0, rs1: 1, rs2: 2, rs1Val: 10, rs2Val: 20, offset: 0x800},
		{name: "imm bit 12", pc: 0x900, rs1: 1, rs2: 2, rs1Val: 10, rs2Val: 20, offset: -0x804},
		{name: "equal values", pc: 0x100, rs1: 1, rs2: 2, rs1Val: 42, rs2Val: 42, offset: 0x10},
		{name: "same register", pc: 0x100, rs1: 3, rs2: 3, rs1Val: 42, rs2Val: 42, offset: 0x10},
		{name: "both zero", pc: 0x100, rs1: 0, rs2: 0, rs1Val: 0, rs2Val: 0, offset: -0x10},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			pc, rs1, rs2, offset := tc.pc, tc.rs1, tc.rs2, tc.offset
			inst := encodeB(offset, rs2, rs1, funct3, opcode)
			instName := fmt.Sprintf("BNE x%d, x%d, %x", rs1, rs2, offset)

			m := main.NewMachine(main.WithMemSize(MemSize))
			m.PC = main.RAMBase + uint64(pc)
			m.X[rs1] = tc.rs1Val
			m.X[rs2] = tc.rs2Val
			binary.LittleEndian.PutUint32(m.Mem[pc:], inst)

			pcInst := m.PC
			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			want := pcInst + 4
			if tc.rs1Val != tc.rs2Val {
				want = pcInst + uint64(int64(offset))
			}
			if got := m.PC; got != want {
				t.Fatalf("PC check for %s, got: %x, want: %x", instName, got, want)
			}
		})
	}
}

// encodeI encodes an I-type instruction.
//
// Layout:
//
//	imm     [31:20] (12 bits)
//	rs1     [19:15] (5 bits)
//	funct3  [14:12] (3 bits)
//	rd      [11:7]  (5 bits)
//	opcode  [6:0]   (7 bits)
func encodeI(imm, rs1, funct3, rd, opcode int) uint32 {
	val := uint32(imm&0b1111_1111_1111)<<20 |
		uint32(rs1&0b0001_1111)<<15 |
		uint32(funct3&0b0000_0111)<<12 |
		uint32(rd&0b0001_1111)<<7 |
		uint32(opcode&0b0111_1111)
	return val
}

// encodeU encodes a U-type instruction.
//
// Layout:
//
//	imm[31:12]  [31:12] (20 bits)
//	rd          [11:7]  (5 bits)
//	opcode      [6:0]   (7 bits)
func encodeU(imm, rd, opcode int) uint32 {
	val := (uint32(imm)&0x000f_ffff)<<12 |
		(uint32(rd)&0b0001_1111)<<7 |
		(uint32(opcode) & 0b0111_1111)
	return val
}

// encodeS encodes an S-type instruction.
//
// Layout:
//
//	imm[11:5]  [31:25] (7 bits)
//	rs2        [24:20] (5 bits)
//	rs1        [19:15] (5 bits)
//	funct3     [14:12] (3 bits)
//	imm[4:0]   [11:7]  (5 bits)
//	opcode     [6:0]   (7 bits)
func encodeS(imm, rs2, rs1, funct3, opcode int) uint32 {
	val := ((uint32(imm)>>5)&0b0111_1111)<<25 |
		(uint32(rs2)&0b0001_1111)<<20 |
		(uint32(rs1)&0b0001_1111)<<15 |
		(uint32(funct3)&0b0111)<<12 |
		(uint32(imm)&0b0001_1111)<<7 |
		(uint32(opcode) & 0b0111_1111)
	return val
}

// encodeB encodes a B-type instruction.
//
// Layout:
//
//	imm[12]    [31]        (1 bit)
//	imm[10:5]  [30:25]     (6 bits)
//	rs2        [24:20] (5 bits)
//	rs1        [19:15] (5 bits)
//	funct3     [14:12] (3 bits)
//	imm[4:1]   [11:8]      (4 bits)
//	imm[11]    [7]         (1 bit)
//	opcode     [6:0]   (7 bits)
//	imm[0]     implicit 0  (1 bit)
func encodeB(imm, rs2, rs1, funct3, opcode int) uint32 {
	val := ((uint32(imm)>>12)&0b0001)<<31 |
		((uint32(imm)>>5)&0b0011_1111)<<25 |
		(uint32(rs2)&0b0001_1111)<<20 |
		(uint32(rs1)&0b0001_1111)<<15 |
		(uint32(funct3)&0b0111)<<12 |
		((uint32(imm)>>1)&0b1111)<<8 |
		((uint32(imm)>>11)&0b0001)<<7 |
		(uint32(opcode) & 0b0111_1111)
	return val
}
