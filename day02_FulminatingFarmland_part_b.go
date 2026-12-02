package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Part 2: rearrange the program so that at every step the robot takes the
// instruction with the maximum current distance. Distances 1..6 are all
// distinct for the six colors from any position, so greedy is deterministic:
//   dist(c, pos) = ((idx[c] - pos - 1) mod 6) + 1
// We only need the letter counts, not the original order.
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

	counts := make([]int, 6)
	for _, c := range program {
		i := strings.IndexRune("roygbv", c)
		if i < 0 {
			fmt.Fprintf(os.Stderr, "invalid character %q\n", c)
			os.Exit(1)
		}
		counts[i]++
	}

	total, pos := 0, 0
	for step := 0; step < len(program); step++ {
		best, bestDist := -1, -1
		for i := 0; i < 6; i++ {
			if counts[i] == 0 {
				continue
			}
			d := ((i-pos-1)%6 + 6) % 6 + 1
			if d > bestDist {
				best, bestDist = i, d
			}
		}
		counts[best]--
		pos += bestDist
		total += bestDist
	}
	fmt.Println(total)
}
