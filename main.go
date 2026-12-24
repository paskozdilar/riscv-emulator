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
	MemSize := 2 * ByteSize(GiB)
	flag.Var(&MemSize, "mem-size", "How much memory to use (e.g. 1GiB)")
	flag.Parse()
	if flag.NArg() != 1 {
		printUsage()
		os.Exit(1)
	}
	binpath := flag.Arg(0)

	mem := Memory(make([]byte, MemSize))
	x := [32]uint64{}
	pc := RAMBase

	if err := mem.ReadFileAt(binpath, 0); err != nil {
		fmt.Println("opening file:", err)
	}

	for {
		// fetch
		fmt.Println("PC:", pc-RAMBase)
		inst := Inst(mem.Load32(pc))
		pc += 4

		// decode
		opcode := inst.OpCode()
		rd := inst.Rd()
		rs1 := inst.Rs1()

		// execute
		switch opcode {
		case OpImm:
			funct3 := InstI(inst).Funct3()
			imm := InstI(inst).Imm()

			switch funct3 {
			case OpImmADDI:
				if rd != 0 {
					x[rd] = x[rs1] + uint64(imm)
				}
			default:
				fmt.Printf("unimplemented funct3: %x\n", funct3)
				os.Exit(1)
			}
		default:
			fmt.Printf("unimplemented opcode: %x\n", opcode)
			os.Exit(1)
		}

		fmt.Println("Registers:")
		for i, xi := range x {
			fmt.Printf("x[%d]: %d\n", i, xi)
		}
		fmt.Println("Memory:")
		fmt.Print(hex.Dump(mem[:64]))
		var b [1]byte
		os.Stdin.Read(b[:])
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

	RAMBase = uint64(0x8000_0000)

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

type Memory []byte

func (m Memory) ReadFileAt(path string, offset uint64) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	for {
		n, err := f.Read(m[offset:])
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		offset += uint64(n)
	}
}

func (m Memory) Load8(addr uint64) uint8 {
	return m[addr-RAMBase]
}

func (m Memory) Load16(addr uint64) uint16 {
	return uint16(m.Load8(addr)) |
		uint16(m.Load8(addr+1))<<8
}

func (m Memory) Load32(addr uint64) uint32 {
	return uint32(m.Load16(addr)) |
		uint32(m.Load16(addr+2))<<16
}

func (m Memory) Load64(addr uint64) uint64 {
	return uint64(m.Load32(addr)) |
		uint64(m.Load32(addr+4))<<32
}

// Inst represents a raw 32-bit RISC-V instruction.
type Inst uint32

func (i Inst) OpCode() OpCode { return OpCode(i & 0x7f) }
func (i Inst) Rd() uint8      { return uint8((i >> 7) & 0x1f) }
func (i Inst) Funct3() uint8  { return uint8((i >> 12) & 0x7) }
func (i Inst) Rs1() uint8     { return uint8((i >> 15) & 0x1f) }

type OpCode uint8

const (
	OpImm OpCode = 0x13
)

type OpImmFunct3 uint8

const (
	OpImmADDI OpImmFunct3 = 0x0
)

type InstI Inst

func (i InstI) Funct3() OpImmFunct3 { return OpImmFunct3(Inst(i).Funct3()) }
func (i InstI) Imm() int64          { return int64(int32(i) >> 20) }
