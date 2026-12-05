package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func minInstructions(barcode string) int {
	n := len(barcode)
	for L := 1; L <= n; L++ {
		colors := make([]byte, L)
		ok := true
		for i := 0; i < n; i++ {
			c := barcode[i]
			if c == '?' {
				continue
			}
			r := i % L
			if colors[r] == 0 {
				colors[r] = c
			} else if colors[r] != c {
				ok = false
				break
			}
		}
		if ok {
			return L
		}
	}
	return n
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		scanner = bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	}

	var b strings.Builder
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		b.WriteString(line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fmt.Println(minInstructions(b.String()))
}
