package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type pos struct{ r, c int }

var dirs = [4]pos{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}

func readRegions(path string) [][][]byte {
	var sc *bufio.Scanner
	if path == "" {
		sc = bufio.NewScanner(os.Stdin)
	} else {
		f, err := os.Open(path)
		if err != nil {
			panic(err)
		}
		defer f.Close()
		sc = bufio.NewScanner(f)
	}
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)

	var regions [][][]byte
	var cur [][]byte
	flush := func() {
		if len(cur) > 0 {
			regions = append(regions, cur)
			cur = nil
		}
	}
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			flush()
			continue
		}
		cur = append(cur, []byte(line))
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	flush()
	return regions
}

func findAll(grid [][]byte, ch byte) []pos {
	var out []pos
	for r, row := range grid {
		for c, x := range row {
			if x == ch {
				out = append(out, pos{r, c})
			}
		}
	}
	return out
}

func walkable(grid [][]byte, p pos) bool {
	if p.r < 0 || p.r >= len(grid) || p.c < 0 || p.c >= len(grid[0]) {
		return false
	}
	return grid[p.r][p.c] != '#'
}

// shortestToShelter returns the fewest steps from start to any shelter tile.
func shortestToShelter(grid [][]byte, start pos) int {
	type node struct {
		p pos
		d int
	}
	q := []node{{start, 0}}
	seen := make([][]bool, len(grid))
	for i := range seen {
		seen[i] = make([]bool, len(grid[0]))
	}
	seen[start.r][start.c] = true

	for head := 0; head < len(q); head++ {
		cur := q[head]
		if grid[cur.p.r][cur.p.c] == 'S' {
			return cur.d
		}
		for _, d := range dirs {
			np := pos{cur.p.r + d.r, cur.p.c + d.c}
			if !walkable(grid, np) || seen[np.r][np.c] {
				continue
			}
			seen[np.r][np.c] = true
			q = append(q, node{np, cur.d + 1})
		}
	}
	panic(fmt.Sprintf("no shelter reachable from (%d,%d)", start.r, start.c))
}

// regionMinInstructions is the fewest moves to get every robot onto a shelter.
// In these maps each robot is walled into its own chamber with one shelter, so
// the optimum is the sum of independent shortest paths.
func regionMinInstructions(grid [][]byte) int {
	robots := findAll(grid, '@')
	total := 0
	for _, r := range robots {
		total += shortestToShelter(grid, r)
	}
	return total
}

func main() {
	path := ""
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	regions := readRegions(path)
	if len(regions) == 0 {
		panic("no regions in input")
	}

	product := int64(1)
	for _, grid := range regions {
		product *= int64(regionMinInstructions(grid))
	}
	fmt.Println(product)
}
