package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// The waypoint line repeats "roygbv" every 6 positions; color c sits at
// position i where i%6 == idx[c]. After instruction c the robot moves from
// position p to the next position > p with the right color:
//   dist = ((idx[c] - p - 1) mod 6) + 1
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

	total, pos := 0, 0 // robot starts at red waypoint, position 0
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
