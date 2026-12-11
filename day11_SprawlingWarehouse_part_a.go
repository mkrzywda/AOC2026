package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func atoi(s, line string) int {
	x, err := strconv.Atoi(s)
	if err != nil {
		fmt.Fprintln(os.Stderr, "zła liczba w:", line, "->", s)
	}
	return x
}

func run(program []string, acc int) int {
	for _, line := range program {
		// odetnij warunek " if acc < Y" / " if acc > Y"
		condOp, condVal := "", 0
		if i := strings.Index(line, " if acc "); i >= 0 {
			rest := line[i+len(" if acc "):]
			condOp = rest[:1]
			condVal, _ = strconv.Atoi(strings.TrimSpace(rest[1:]))
			line = line[:i]
		}
		if condOp == "<" && !(acc < condVal) {
			continue
		}
		if condOp == ">" && !(acc > condVal) {
			continue
		}
		line = strings.TrimSpace(line)

		expr, ok := strings.CutPrefix(line, "acc = ")
		if !ok {
			fmt.Fprintln(os.Stderr, "nieznana instrukcja:", line)
			continue
		}
		if rhs, ok := strings.CutPrefix(expr, "acc + "); ok {
			acc += atoi(rhs, line)
		} else if lhs, ok := strings.CutSuffix(expr, " - acc"); ok {
			acc = atoi(lhs, line) - acc
		} else {
			fmt.Fprintln(os.Stderr, "nieznana instrukcja:", line)
		}
	}
	return acc
}

func main() {
	path := "dane11.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var program []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		if line := strings.TrimSpace(sc.Text()); line != "" {
			program = append(program, line)
		}
	}

	item := 2026
	if len(os.Args) > 2 {
		item, _ = strconv.Atoi(os.Args[2])
	}
	fmt.Println(run(program, item))
}
