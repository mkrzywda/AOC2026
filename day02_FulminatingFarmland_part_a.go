package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	program := ""
	scanner := bufio.NewScanner(os.Stdin)
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		scanner = bufio.NewScanner(f)
	}
	if scanner.Scan() {
		program = strings.TrimSpace(scanner.Text())
	}

	idx := map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

	total, pos := 0, 0
	for _, c := range program {
		i, ok := idx[c]
		if !ok {
			fmt.Fprintf(os.Stderr, "invalid character %q\n", c)
			os.Exit(1)
		}
		d := ((i - pos - 1) % 6 + 6) % 6
		total += d + 1
		pos += d + 1
	}
	fmt.Println(total)
}
