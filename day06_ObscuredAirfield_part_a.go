package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func parseInput(path string) map[int]map[int]bool {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	adj := make(map[int]map[int]bool)
	add := func(a, b int) {
		if adj[a] == nil {
			adj[a] = make(map[int]bool)
		}
		if adj[b] == nil {
			adj[b] = make(map[int]bool)
		}
		adj[a][b] = true
		adj[b][a] = true
	}

	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "-", 2)
		a, _ := strconv.Atoi(parts[0])
		for _, s := range strings.Split(parts[1], ",") {
			s = strings.TrimSpace(s)
			if s == "" {
				continue
			}
			b, _ := strconv.Atoi(s)
			add(a, b)
		}
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	return adj
}

func degree(adj map[int]map[int]bool, n int) int {
	return len(adj[n])
}

// walkBoundary walks the perimeter starting at corner, stepping first to first.
func walkBoundary(adj map[int]map[int]bool, corner, first int) []int {
	path := []int{corner}
	cur, prev := first, corner
	for cur != corner {
		path = append(path, cur)
		var next int
		found := false
		for n := range adj[cur] {
			if n == prev {
				continue
			}
			if degree(adj, cur) == 2 {
				next = n
				found = true
				break
			}
			// Edge node (deg 3): continue along boundary, skip interior (deg 4).
			if degree(adj, n) <= 3 {
				next = n
				found = true
				break
			}
		}
		if !found {
			panic(fmt.Sprintf("stuck on boundary at %d", cur))
		}
		prev, cur = cur, next
	}
	return path
}

func middleLight(adj map[int]map[int]bool) int {
	var corner int
	for n := range adj {
		if degree(adj, n) == 2 {
			corner = n
			break
		}
	}

	var first int
	for n := range adj[corner] {
		first = n
		break
	}
	boundary := walkBoundary(adj, corner, first)

	// Split boundary into 4 sides between corners.
	var cornerIdx []int
	for i, n := range boundary {
		if degree(adj, n) == 2 {
			cornerIdx = append(cornerIdx, i)
		}
	}
	if len(cornerIdx) != 4 {
		panic(fmt.Sprintf("expected 4 corners, got %d", len(cornerIdx)))
	}

	sides := make([][]int, 4)
	for i := 0; i < 4; i++ {
		a := cornerIdx[i]
		c := cornerIdx[(i+1)%4]
		if c > a {
			sides[i] = append([]int{}, boundary[a:c+1]...)
		} else {
			sides[i] = append([]int{}, boundary[a:]...)
			sides[i] = append(sides[i], boundary[:c+1]...)
		}
	}

	w := len(sides[0])
	h := len(sides[1])
	pos := make(map[int][2]int)
	inv := make(map[[2]int]int)

	place := func(n, x, y int) {
		pos[n] = [2]int{x, y}
		inv[[2]int{x, y}] = n
	}

	for i, n := range sides[0] {
		place(n, i, 0)
	}
	for i, n := range sides[1] {
		place(n, w-1, i)
	}
	for i, n := range sides[2] {
		place(n, w-1-i, h-1)
	}
	for i, n := range sides[3] {
		place(n, 0, h-1-i)
	}

	// Fill interior: each cell is the unique unplaced common neighbor of left and above.
	changed := true
	for changed {
		changed = false
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				key := [2]int{x, y}
				if _, ok := inv[key]; ok {
					continue
				}
				if x == 0 || y == 0 {
					continue
				}
				left := inv[[2]int{x - 1, y}]
				up := inv[[2]int{x, y - 1}]
				var common []int
				for n := range adj[left] {
					if !adj[up][n] {
						continue
					}
					if _, placed := pos[n]; placed {
						continue
					}
					common = append(common, n)
				}
				if len(common) == 1 {
					place(common[0], x, y)
					changed = true
				}
			}
		}
	}

	if len(pos) != len(adj) {
		panic(fmt.Sprintf("placed %d of %d lights", len(pos), len(adj)))
	}

	mx, my := (w-1)/2, (h-1)/2
	return inv[[2]int{mx, my}]
}

func main() {
	path := "dane.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	adj := parseInput(path)
	fmt.Println(middleLight(adj))
}
