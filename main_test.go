package main_test

import (
	"encoding/binary"
	"fmt"
	"testing"

	main "github.com/paskozdilar/riscv-emulator"
)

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
		{name: "high bits", val: 0xff, rd: 7, rs1: 8, base: 0x500, offset: -0x200},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val, rd, rs1 := tc.val, tc.rd, tc.rs1
			base, offset := tc.base, tc.offset
			inst := encodeI(offset, rs1, funct3, rd, opcode)
			instName := fmt.Sprintf("LBU x%d, %x(x%d)", rd, offset, rs1)

			m := main.NewMachine(main.WithMemSize(4096))
			m.X[rs1] = main.RAMBase + uint64(base)
			m.X[rd] = uint64(val) ^ 0xffffffffffffffff
			m.Mem[base+offset] = uint8(val)
			binary.LittleEndian.PutUint32(m.Mem, inst)

			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.X[rd], uint64(val); got != want {
				t.Fatalf("%s, got: %d, want: %d", instName, got, want)
			}
		})
	}
}

func TestLBUZeroDest(t *testing.T) {
	opcode, funct3 := int(main.OpCodeLoad), int(main.Funct3LoadLBU)
	base, offset := 0x100, 0
	val, rd, rs1 := 42, 0, 1
	inst := encodeI(offset, rs1, funct3, rd, opcode)
	instName := fmt.Sprintf("LBU x%d, %x(x%d)", rd, offset, rs1)

	m := main.NewMachine(main.WithMemSize(4096))
	m.X[rs1] = main.RAMBase + uint64(base)
	m.Mem[base+offset] = uint8(val)
	binary.LittleEndian.PutUint32(m.Mem, inst)

	if err := m.Step(); err != nil {
		t.Fatalf("%s: %v", instName, err)
	}
	if got, want := m.X[rd], uint64(0); got != want {
		t.Fatalf("%s, got: %d, want: %d", instName, got, want)
	}
}

func TestLBUOutOfBounds(t *testing.T) {
	opcode, funct3 := int(main.OpCodeLoad), int(main.Funct3LoadLBU)
	base, offset := 0, -0x100
	rd, rs1 := 1, 2
	inst := encodeI(offset, rs1, funct3, rd, opcode)
	instName := fmt.Sprintf("LBU x%d, %x(x%d)", rd, offset, rs1)

	m := main.NewMachine(main.WithMemSize(4096))
	m.X[rs1] = main.RAMBase + uint64(base)
	binary.LittleEndian.PutUint32(m.Mem, inst)

	if err := m.Step(); err == nil {
		t.Fatalf("%s: want error, got nil", instName)
	}
}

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
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			val, rd, rs1 := tc.val, tc.rd, tc.rs1
			imm := tc.imm
			inst := encodeI(imm, rs1, funct3, rd, opcode)
			instName := fmt.Sprintf("ADDI x%d, x%d, %x", rd, rs1, imm)

			m := main.NewMachine(main.WithMemSize(4096))
			m.X[rs1] = uint64(val - imm)
			m.X[rd] = uint64(val) ^ 0xffffffffffffffff
			binary.LittleEndian.PutUint32(m.Mem, inst)

			if err := m.Step(); err != nil {
				t.Fatalf("%s: %v", instName, err)
			}
			if got, want := m.X[rd], uint64(val); got != want {
				t.Fatalf("%s, got: %d, want: %d", instName, got, want)
			}
		})
	}
}

func TestADDIZeroDest(t *testing.T) {
	opcode, funct3 := int(main.OpCodeImm), int(main.Funct3ImmADDI)
	val, rd, rs1 := 42, 0, 1
	imm := 25
	inst := encodeI(imm, rs1, funct3, rd, opcode)
	instName := fmt.Sprintf("ADDI x%d, x%d, %x", rd, rs1, imm)

	m := main.NewMachine(main.WithMemSize(4096))
	m.X[rs1] = uint64(val - imm)
	binary.LittleEndian.PutUint32(m.Mem, inst)

	if err := m.Step(); err != nil {
		t.Fatalf("%s: %v", instName, err)
	}
	if got, want := m.X[rd], uint64(0); got != want {
		t.Fatalf("%s, got: %d, want: %d", instName, got, want)
	}
}

func encodeI(imm, rs1, funct3, rd, opcode int) uint32 {
	val := uint32(imm)<<20 |
		uint32(rs1&0b0001_1111)<<15 |
		uint32(funct3&0b0000_0111)<<12 |
		uint32(rd&0b0001_1111)<<7 |
		uint32(opcode&0b0111_1111)
	return val
}
