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
		ok := true
		for r := 0; r < L; r++ {
			var color byte
			for i := r; i < n; i += L {
				c := barcode[i]
				if c == '?' {
					continue
				}
				if color == 0 {
					color = c
				} else if color != c {
					ok = false
					break
				}
			}
			if !ok {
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

	total := 0
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		total += minInstructions(line)
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println(total)
}
