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
	memsize := 2 * ByteSize(GiB)
	debug := false

	flag.Var(&memsize, "mem-size", "How much memory to use (e.g. 1GiB)")
	flag.BoolVar(&debug, "debug", debug, "Print PC, registers and memory at each step")
	flag.Parse()
	if flag.NArg() != 1 {
		printUsage()
		os.Exit(1)
	}
	binpath := flag.Arg(0)

	m := NewMachine(memsize)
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

type ByteSize int

type Unit int

var (
	B   Unit = 1
	KiB Unit = 1024 * B
	MiB Unit = 1024 * KiB
	GiB Unit = 1024 * MiB
	TiB Unit = 1024 * GiB

	RAMBase  = uint64(0x8000_0000)
	UARTBase = uint64(0x1000_0000)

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

func (bs *ByteSize) String() string {
	unit := new(B)
	num := *bs
	for num > 1024 {
		*unit *= 1024
		num /= 1024
	}
	return fmt.Sprintf("%d%s", num, unit)
}

func (bs *ByteSize) Set(value string) error {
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
	*bs = ByteSize(num * int(unit))
	return nil
}

type Machine struct {
	Mem Memory
	X   [32]uint64
	PC  uint64
}

func NewMachine(memSize ByteSize) *Machine {
	return &Machine{
		Mem: make(Memory, memSize),
		PC:  RAMBase,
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
	m.PC += 4

	// decode
	opcode := inst.OpCode()

	// execute
	switch opcode {
	case OpImm:
		inst := InstI(inst)
		funct3 := inst.Funct3()
		imm := inst.Imm()
		rd := inst.Rd()
		rs1 := inst.Rs1()

		switch funct3 {
		case OpImmADDI:
			if rd != 0 {
				m.X[rd] = m.X[rs1] + uint64(imm)
			}
		default:
			return fmt.Errorf("unimplemented funct3: %x", funct3)
		}
	case OpLUI:
		inst := InstU(inst)
		imm := inst.Imm()
		rd := inst.Rd()
		if rd != 0 {
			m.X[rd] = uint64(imm)
		}
	default:
		return fmt.Errorf("unimplemented opcode: %x", opcode)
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
	OpImm OpCode = 0x13
	OpLUI OpCode = 0x37
)

// OpImmFunct3 is the 3-bit funct3 field for OP-IMM (0x13) instructions.
type OpImmFunct3 uint8

const (
	OpImmADDI OpImmFunct3 = 0x0
)

// Inst represents a raw 32-bit RISC-V instruction.
//
// Bits [6:0] always hold the opcode.
// The remaining bits depend on the instruction format (R, I, S, B, U, J).
type Inst uint32

func (i Inst) OpCode() OpCode { return OpCode(i & 0x7f) }
func (i Inst) rd() uint8      { return uint8((i >> 7) & 0x1f) }
func (i Inst) funct3() uint8  { return uint8((i >> 12) & 0x7) }
func (i Inst) rs1() uint8     { return uint8((i >> 15) & 0x1f) }

// InstI is an I-type instruction:
//
//	| imm[11:0] (31..20) | rs1 (19..15) | funct3 (14..12) | rd (11..7) | opcode (6..0) |
type InstI Inst

func (i InstI) Rd() uint8           { return Inst(i).rd() }
func (i InstI) Rs1() uint8          { return Inst(i).rs1() }
func (i InstI) Funct3() OpImmFunct3 { return OpImmFunct3(Inst(i).funct3()) }
func (i InstI) Imm() int64          { return int64(int32(i) >> 20) }

// InstU is a U-type instruction:
//
//	| imm[31:12] (31..12) | rd (11..7) | opcode (6..0) |
type InstU Inst

func (i InstU) Rd() uint8  { return Inst(i).rd() }
func (i InstU) Imm() int64 { return int64(int32(i & 0xffff_f000)) }
