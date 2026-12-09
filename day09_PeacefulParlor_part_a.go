package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Directions: 0=up, 1=right, 2=down, 3=left
var (
	dr = [4]int{-1, 0, 1, 0}
	dc = [4]int{0, 1, 0, -1}
	opp = [4]int{2, 3, 0, 1}
)

type shape byte

const (
	shapePipe  shape = '|'
	shapeDash  shape = '-'
	shapeF     shape = 'F'
	shape7     shape = '7'
	shapeL     shape = 'L'
	shapeJ     shape = 'J'
)

var allShapes = []shape{shapePipe, shapeDash, shapeF, shape7, shapeL, shapeJ}

var connectDirs = map[shape][2]int{
	shapePipe: {0, 2}, // up, down
	shapeDash: {1, 3}, // right, left
	shapeF:    {2, 1}, // down, right
	shape7:    {2, 3}, // down, left
	shapeL:    {0, 1}, // up, right
	shapeJ:    {0, 3}, // up, left
}

var printBase = map[shape]int64{
	shapePipe: 2,
	shapeDash: 3,
	shapeF:    5,
	shape7:    7,
	shapeL:    11,
	shapeJ:    13,
}

func connects(s shape, dir int) bool {
	d := connectDirs[s]
	return d[0] == dir || d[1] == dir
}

func readGrid(path string) [][]byte {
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

	var grid [][]byte
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if line == "" {
			continue
		}
		grid = append(grid, []byte(line))
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	return grid
}

func deduce(grid [][]byte) {
	h := len(grid)
	w := len(grid[0])

	// possibles[r][c] = bitmask of shapes; bit i corresponds to allShapes[i]
	// For '#', mask is 0. For fixed traces, single bit. For '.', all 6 bits initially.
	possibles := make([][]byte, h)
	for r := 0; r < h; r++ {
		possibles[r] = make([]byte, w)
		for c := 0; c < w; c++ {
			ch := grid[r][c]
			switch ch {
			case '#':
				possibles[r][c] = 0
			case '.':
				possibles[r][c] = (1 << len(allShapes)) - 1
			default:
				for i, s := range allShapes {
					if shape(ch) == s {
						possibles[r][c] = 1 << i
						break
					}
				}
			}
		}
	}

	canConnectToward := func(r, c, towardDir int) bool {
		// Can the cell at (r,c) connect in towardDir?
		if r < 0 || r >= h || c < 0 || c >= w {
			return false
		}
		if grid[r][c] == '#' {
			return false
		}
		mask := possibles[r][c]
		for i, s := range allShapes {
			if mask&(1<<i) != 0 && connects(s, towardDir) {
				return true
			}
		}
		return false
	}

	canAvoidToward := func(r, c, towardDir int) bool {
		// Can the cell at (r,c) NOT connect in towardDir?
		if r < 0 || r >= h || c < 0 || c >= w {
			return true // OOB never connects
		}
		if grid[r][c] == '#' {
			return true
		}
		mask := possibles[r][c]
		for i, s := range allShapes {
			if mask&(1<<i) != 0 && !connects(s, towardDir) {
				return true
			}
		}
		return false
	}

	changed := true
	for changed {
		changed = false
		for r := 0; r < h; r++ {
			for c := 0; c < w; c++ {
				if grid[r][c] == '#' {
					continue
				}
				mask := possibles[r][c]
				if mask == 0 || bitsSet(mask) == 1 {
					continue
				}
				var newMask byte
				for i, s := range allShapes {
					if mask&(1<<i) == 0 {
						continue
					}
					ok := true
					for d := 0; d < 4; d++ {
						nr, nc := r+dr[d], c+dc[d]
						if connects(s, d) {
							if !canConnectToward(nr, nc, opp[d]) {
								ok = false
								break
							}
						} else {
							if !canAvoidToward(nr, nc, opp[d]) {
								ok = false
								break
							}
						}
					}
					if ok {
						newMask |= 1 << i
					}
				}
				if newMask != mask {
					possibles[r][c] = newMask
					changed = true
					if bitsSet(newMask) == 1 {
						for i, s := range allShapes {
							if newMask&(1<<i) != 0 {
								grid[r][c] = byte(s)
								break
							}
						}
					}
				}
			}
		}
	}

	// Also lock in any cells that started as known traces (already in grid).
	// For remaining single-possibility cells that were '.', write them.
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if grid[r][c] != '.' {
				continue
			}
			mask := possibles[r][c]
			if bitsSet(mask) == 1 {
				for i, s := range allShapes {
					if mask&(1<<i) != 0 {
						grid[r][c] = byte(s)
						break
					}
				}
			}
		}
	}
}

func bitsSet(m byte) int {
	n := 0
	for m != 0 {
		n += int(m & 1)
		m >>= 1
	}
	return n
}

func printTime(grid [][]byte) int64 {
	var total int64
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			ch := grid[r][c]
			if ch == '#' || ch == '.' {
				continue
			}
			base, ok := printBase[shape(ch)]
			if !ok {
				continue
			}
			factor := int64(1 + r + 1000*c)
			total += base * factor
		}
	}
	return total
}

func main() {
	path := "day9.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	grid := readGrid(path)
	deduce(grid)
	fmt.Println(printTime(grid))
}
