package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	s := bufio.NewScanner(os.Stdin)
	w := bufio.NewWriter(os.Stdout)
	defer w.Flush()
	lineno := 0
NEXT_LINE:
	for s.Scan() {
		line := s.Text()
		lineno++
		for field := range strings.FieldsSeq(line) {
			if field == "#" {
				continue NEXT_LINE
			}
			val, ok := parseHexByte(field)
			if !ok {
				fatalf("line %d: not a valid hex byte: %s\n", lineno, field)
			}
			w.Write([]byte{val})
		}
	}
	if err := s.Err(); err != nil {
		fatalf("read stdin: %v", err)
	}
}

func parseHexByte(s string) (val byte, ok bool) {
	uval64, err := strconv.ParseUint(s, 16, 8)
	if err != nil {
		return 0, false
	}
	return byte(uval64), true
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, format, args...)
	os.Exit(1)
}
