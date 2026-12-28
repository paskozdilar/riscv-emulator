package main

import (
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	memsize := 2 * MemSize(GiB)
	debug := false

	flag.Var(&memsize, "mem-size", "How much memory to use (e.g. 1GiB)")
	flag.BoolVar(&debug, "debug", debug, "Print PC, registers and memory at each step")
	flag.Parse()
	if flag.NArg() != 1 {
		printUsage()
		os.Exit(1)
	}
	binpath := flag.Arg(0)

	m := NewMachine(WithMemSize(memsize))
	if err := m.LoadProgram(binpath); err != nil {
		fmt.Println("opening file:", err)
		os.Exit(1)
	}

	for {
		// TODO: Remove when we have other way to debug
		if debug {
			m.DumpState(512)
			os.Stdin.Read(make([]byte, 1))
		}
		if err := m.Step(); err != nil {
			fmt.Println("runtime error:", err)
			os.Exit(1)
		}
	}
}

func printUsage() {
	progname := filepath.Base(os.Args[0])
	fmt.Println("A simple RISC-V emulator.")
	fmt.Println("Usage:")
	fmt.Println("    ", progname, "[flags] BINFILE")
	fmt.Println("Arguments:")
	fmt.Println("    BINFILE")
	fmt.Println("        File to load at initial memory address (0x8000_0000)")
	fmt.Println("Flags:")
	flag.PrintDefaults()
}

type MemSize int

type Unit int

var (
	B   Unit = 1
	KiB Unit = 1024 * B
	MiB Unit = 1024 * KiB
	GiB Unit = 1024 * MiB
	TiB Unit = 1024 * GiB

	UARTBase       = uint64(0x1000_0000)
	MemSizeDefault = uint64(0x2000_0000)
	RAMBase        = uint64(0x8000_0000)

	ErrMemSize = errors.New("invalid memory size")
)

func (u *Unit) String() string {
	switch *u {
	case B:
		return "B"
	case KiB:
		return "KiB"
	case MiB:
		return "MiB"
	case GiB:
		return "GiB"
	case TiB:
		return "TiB"
	default:
		return "<Invalid Unit>"
	}
}

func (u *Unit) Set(value string) error {
	switch value {
	case "B":
		*u = B
	case "KiB":
		*u = KiB
	case "MiB":
		*u = MiB
	case "GiB":
		*u = GiB
	case "TiB":
		*u = TiB
	default:
		return ErrMemSize
	}
	return nil
}

func (bs *MemSize) String() string {
	unit := new(B)
	num := *bs
	for num > 1024 {
		*unit *= 1024
		num /= 1024
	}
	return fmt.Sprintf("%d%s", num, unit)
}

func (bs *MemSize) Set(value string) error {
	var (
		num  int
		unit Unit
		err  error
	)
	// trim whitespace
	value = strings.TrimSpace(value)

	// find index of first non-digit
	i := 0
	for i != len(value) {
		r := value[i]
		if r < '0' || r > '9' {
			break
		}
		i++
	}
	strNum, strUnit := value[:i], value[i:]

	// parse num
	num, err = strconv.Atoi(strNum)
	if err != nil {
		return ErrMemSize
	}

	// parse unit
	if err := unit.Set(strUnit); err != nil {
		return ErrMemSize
	}

	// Assign to self
	*bs = MemSize(num * int(unit))
	return nil
}

type Machine struct {
	Mem Memory
	X   [32]uint64
	PC  uint64
}

func NewMachine(opts ...MachineOption) *Machine {
	m := &Machine{PC: RAMBase}
	for _, opt := range opts {
		opt(m)
	}
	if m.Mem == nil {
		m.Mem = make(Memory, MemSizeDefault)
	}
	return m
}

type MachineOption func(m *Machine)

func WithMemSize(ms MemSize) MachineOption {
	return func(m *Machine) {
		m.Mem = make(Memory, ms)
	}
}

// LoadProgram reads file from path and loads it into memory.
//
// From the perspective of [Memory] Load* functions, the program will be loaded
// at address
// [RAMBase].
func (m *Machine) LoadProgram(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	offset := 0
	for {
		n, err := f.Read(m.Mem[offset:])
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		offset += n
	}
}

func (m *Machine) DumpState(memrange uint64) {
	// Print PC
	fmt.Println("PC:", m.PC-RAMBase)
	// Print Registers
	fmt.Println("Registers:")
	for i, xi := range m.X {
		fmt.Printf("x[%d]: %d\n", i, xi)
	}
	// Dump memory (first 512 bytes)
	fmt.Println("Memory:")
	fmt.Print(hex.Dump(m.Mem[:memrange]))
}

// Step executes a single Fetch-Decode-Execute loop based on current value of
// [Machine.PC].
func (m *Machine) Step() error {
	// fetch
	val, ok := m.Mem.Load32(m.PC)
	if !ok {
		return fmt.Errorf("load access fault at: 0x%x", m.PC)
	}
	inst := Inst(val)
	pcInst := m.PC
	m.PC += 4

	// decode
	opcode := inst.OpCode()
	rd := inst.Rd()
	rs1 := inst.Rs1()
	rs2 := inst.Rs2()
	funct3 := inst.Funct3()

	// execute
	switch opcode {
	case OpCodeLoad:
		imm := inst.ImmI()
		switch Funct3Load(funct3) {
		case Funct3LoadLBU:
			addr := m.X[rs1] + uint64(imm)
			val, ok := m.Mem.Load8(addr)
			if !ok {
				return fmt.Errorf("load access fault at: 0x%x", addr)
			}
			if rd != 0 {
				m.X[rd] = uint64(val)
			}
		default:
			return fmt.Errorf("unimplemented funct3 %x for opcode %x", funct3, opcode)
		}
	case OpCodeImm:
		imm := inst.ImmI()
		switch Funct3Imm(funct3) {
		case Funct3ImmADDI:
			if rd != 0 {
				m.X[rd] = m.X[rs1] + uint64(imm)
			}
		default:
			return fmt.Errorf("unimplemented funct3 %x for opcode %x", funct3, opcode)
		}
	case OpCodeAUIPC:
		imm := inst.ImmU()
		if rd != 0 {
			m.X[rd] = pcInst + uint64(imm)
		}
	case OpCodeStore:
		imm := inst.ImmS()
		addr := m.X[rs1] + uint64(imm)
		switch Funct3Store(funct3) {
		case Funct3StoreSB:
			val := uint8(m.X[rs2])
			if ok := m.Mem.Store8(addr, val); !ok {
				return fmt.Errorf("store access fault at: 0x%x", addr)
			}
		default:
			return fmt.Errorf("unimplemented funct3 %x for opcode %x", funct3, opcode)
		}
	case OpCodeLUI:
		imm := inst.ImmU()
		if rd != 0 {
			m.X[rd] = uint64(imm)
		}
	case OpCodeBranch:
		imm := inst.ImmB()
		switch Funct3Branch(funct3) {
		case Funct3BranchBNE:
			if m.X[rs1] != m.X[rs2] {
				m.PC = pcInst + uint64(imm)
			}
		default:
			return fmt.Errorf("unimplemented funct3 %x for opcode %x", funct3, opcode)
		}
	default:
		return fmt.Errorf("unimplemented opcode %x on address %x", opcode, pcInst)
	}
	return nil
}

type Memory []byte

func (m Memory) Load8(addr uint64) (val uint8, ok bool) {
	if addr < RAMBase {
		return 0, false
	}
	addr -= RAMBase
	if addr >= uint64(len(m)) {
		return 0, false
	}
	return m[addr], true
}

func (m Memory) Load16(addr uint64) (val uint16, ok bool) {
	val1, ok := m.Load8(addr)
	if !ok {
		return 0, false
	}
	val2, ok := m.Load8(addr + 1)
	if !ok {
		return 0, false
	}
	return uint16(val1) | uint16(val2)<<8, true
}

func (m Memory) Load32(addr uint64) (val uint32, ok bool) {
	val1, ok := m.Load16(addr)
	if !ok {
		return 0, false
	}
	val2, ok := m.Load16(addr + 2)
	if !ok {
		return 0, false
	}
	return uint32(val1) | uint32(val2)<<16, true
}

func (m Memory) Load64(addr uint64) (val uint64, ok bool) {
	val1, ok := m.Load32(addr)
	if !ok {
		return 0, false
	}
	val2, ok := m.Load32(addr + 4)
	if !ok {
		return 0, false
	}
	return uint64(val1) | uint64(val2)<<32, true
}

func (m Memory) Store8(addr uint64, val uint8) (ok bool) {
	if addr == UARTBase {
		fmt.Printf("%c", val)
		return true
	}
	if addr < RAMBase {
		return false
	}
	addr -= RAMBase
	if addr >= uint64(len(m)) {
		return false
	}
	m[addr] = val
	return true
}

// OpCode is the 7-bit opcode field (bits [6:0]) present in every 32-bit
// RISC-V instruction.
type OpCode uint8

const (
	OpCodeLoad   OpCode = 0x03 // LOAD    I-type  rd = mem[rs1 + imm]
	OpCodeImm    OpCode = 0x13 // OP-IMM  I-type  rd = rs1 <funct3> imm
	OpCodeAUIPC  OpCode = 0x17 // AUIPC   U-type  rd = pcInst + imm
	OpCodeStore  OpCode = 0x23 // STORE   S-type  mem[rs1 + imm] = rs2
	OpCodeLUI    OpCode = 0x37 // LUI     U-type  rd = imm (upper 20 bits, lower 12 bits zeroed)
	OpCodeBranch OpCode = 0x63 // BRANCH  B-type  pc = pcInst + imm if rs1 <funct3> rs2
)

// Funct3Load is the 3-bit funct3 field for OP-LOAD (0x03)
//
// All instructions under this major opcode compute rd = mem[rs1 + imm]
type Funct3Load uint8

const (
	Funct3LoadLBU Funct3Load = 0x4 // Load byte unsigned (8-bit, zero-extended)
)

// Funct3Imm is the 3-bit funct3 field for OP-IMM (0x13) instructions.
//
// All instructions under this major opcode compute rd = rs1 <funct3> imm
type Funct3Imm uint8

const (
	Funct3ImmADDI Funct3Imm = 0x0 // Add immediate
)

// Funct3Store is the 3-bit funct3 field for the OP-STORE (0x23) instructions.
//
// All instructions under this major opcode write mem[rs1 + imm] = rs2 (truncated to
// <funct3> width).
type Funct3Store uint8

const (
	Funct3StoreSB Funct3Store = 0x0 // Store byte (8-bit)
	// Funct3StoreSH Funct3Store = 0x1 // Store half-word (16-bit)
	// Funct3StoreSW Funct3Store = 0x2 // Store word (32-bit)
	// Funct3StoreSD Funct3Store = 0x3 // Store double-word (64-bit)
)

// Funct3Branch is the 3-bit funct3 field for the BRANCH (0x63) instructions.
//
// All instructions under this major opcode set pc = pcInst + imm if rs1 <funct3> rs2
type Funct3Branch uint8

const (
	Funct3BranchBNE Funct3Branch = 0x1 // Branch if not equal
)

// Inst represents a raw 32-bit RISC-V instruction.
//
// Bits [6:0] always hold the opcode. The remaining bits depend on the
// instruction format (R, I, S, B, U, J), but always occupy fixed bit
// positions:
//
//	opcode  [6:0]   (7 bits) - all formats
//	rd      [11:7]  (5 bits) - R, I, U, J
//	funct3  [14:12] (3 bits) - R, I, S, B
//	rs1     [19:15] (5 bits) - R, I, S, B
//	rs2     [24:20] (5 bits) - R, S, B
//	funct7  [31:25] (7 bits) - R
//
// The remaining bits carry format-specific immediates.
type Inst uint32

func (i Inst) OpCode() OpCode { return OpCode(i & 0x7f) }
func (i Inst) Rd() uint8      { return uint8((i >> 7) & 0x1f) }
func (i Inst) Funct3() uint8  { return uint8((i >> 12) & 0x7) }
func (i Inst) Rs1() uint8     { return uint8((i >> 15) & 0x1f) }
func (i Inst) Rs2() uint8     { return uint8((i >> 20) & 0x1f) }

// ImmI returns a I-type (immediate) instruction.
// It returns a 12-bit value:
//
//	imm[11:0]  [31:20] (12 bits)
func (i Inst) ImmI() int64 {
	imm := i >> 20
	return extendSigned(uint32(imm), 12)
}

// ImmS returns a S-type (store) instruction.
// It returns a 12-bit value:
//
//	imm[11:5]  [31:25] (7 bits)
//	imm[4:0]   [11:7]  (5 bits)
func (i Inst) ImmS() int64 {
	imm11_5 := (i >> 25) & 0b1111111
	imm4_0 := (i >> 7) & 0b11111
	imm := (imm11_5 << 5) | imm4_0
	return extendSigned(uint32(imm), 12)
}

// ImmU returns a U-type (upper immediate) instruction.
// It returns a 20-bit value:
//
//	imm[31:12]  [31:12] (20 bits)
func (i Inst) ImmU() int64 {
	imm := i & 0xffff_f000
	return extendSigned(uint32(imm), 32)
}

// ImmB returns a B-type (branch) instruction.
// It returns a 13-bit value:
//
//	imm[12]    [31]        (1 bit)
//	imm[10:5]  [30:25]     (6 bits)
//	imm[4:1]   [11:8]      (4 bits)
//	imm[11]    [7]         (1 bit)
//	imm[0]     implicit 0  (1 bit)
func (i Inst) ImmB() int64 {
	imm12 := (i >> 31) & 0b1
	imm10_5 := (i >> 25) & 0b11_1111
	imm4_1 := (i >> 8) & 0b1111
	imm11 := (i >> 7) & 0b1
	imm := (imm12 << 12) |
		(imm11 << 11) |
		(imm10_5 << 5) |
		(imm4_1 << 1)
	return extendSigned(uint32(imm), 13)
}

// extendSigned extends an arbitraty-size value into int64, respecting the
// negative sign.
func extendSigned(val uint32, bits int) int64 {
	shift := 32 - bits
	return int64(int32(val<<shift) >> shift)
}
