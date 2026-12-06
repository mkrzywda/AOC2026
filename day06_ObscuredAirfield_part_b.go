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

// reconstructGrid returns integer grid coordinates for every light.
func reconstructGrid(adj map[int]map[int]bool) map[int][2]int {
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

	changed := true
	for changed {
		changed = false
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if _, ok := inv[[2]int{x, y}]; ok {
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
	return pos
}

// worldCoords maps grid indices to world coordinates using anchors 1, 2, 3:
// world = O + i*U + j*V
func worldCoords(pos map[int][2]int, anchors map[int][2]int, id int) (int, int) {
	i1, j1 := pos[1][0], pos[1][1]
	i2, j2 := pos[2][0], pos[2][1]
	i3, j3 := pos[3][0], pos[3][1]

	di2, dj2 := i2-i1, j2-j1
	di3, dj3 := i3-i1, j3-j1
	dx2 := anchors[2][0] - anchors[1][0]
	dy2 := anchors[2][1] - anchors[1][1]
	dx3 := anchors[3][0] - anchors[1][0]
	dy3 := anchors[3][1] - anchors[1][1]

	det := di2*dj3 - dj2*di3
	if det == 0 {
		panic("degenerate grid basis from lights 1,2,3")
	}

	// Solve for step vectors U, V (must be ±unit axis-aligned for a square grid).
	Ux := float64(dx2*dj3-dj2*dx3) / float64(det)
	Vx := float64(di2*dx3-dx2*di3) / float64(det)
	Uy := float64(dy2*dj3-dj2*dy3) / float64(det)
	Vy := float64(di2*dy3-dy2*di3) / float64(det)

	Ox := float64(anchors[1][0]) - float64(i1)*Ux - float64(j1)*Vx
	Oy := float64(anchors[1][1]) - float64(i1)*Uy - float64(j1)*Vy

	i, j := pos[id][0], pos[id][1]
	x := Ox + float64(i)*Ux + float64(j)*Vx
	y := Oy + float64(i)*Uy + float64(j)*Vy
	return int(x), int(y)
}

func main() {
	path := "dane.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	adj := parseInput(path)
	pos := reconstructGrid(adj)

	anchors := map[int][2]int{
		1: {47, 30},
		2: {29, 59},
		3: {56, 35},
	}
	x, y := worldCoords(pos, anchors, 2026)
	fmt.Printf("%d,%d\n", x, y)
}
