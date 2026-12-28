package main_test

import (
	"testing"

	main "github.com/paskozdilar/riscv-emulator"
)

func TestLBU(t *testing.T) {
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

			m := main.NewMachine(main.WithMemSize(4096))
			m.X[rs1] = main.RAMBase + uint64(base)
			m.X[rd] = uint64(val) ^ 0xffffffff
			m.Mem[base+offset] = uint8(val)

			// LBU x2, -128(x1)
			funct3 := int(main.Funct3LoadLBU)
			opcode := int(main.OpCodeLoad)
			inst := encodeI(offset, rs1, funct3, rd, opcode)
			for i := range 5 {
				m.Mem[i] = uint8(inst & 0xff)
				inst >>= 8
			}

			if err := m.Step(); err != nil {
				t.Fatalf("error during machine step: %v", err)
			}
			if got, want := m.X[rd], uint64(val); got != want {
				t.Fatalf("LBU x2, -128(x1), got: %d, want: %d", got, want)
			}
		})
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
