package main

import (
	"bufio"
	"container/heap"
	"fmt"
	"math"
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

// regionBroadcastMin finds the shortest broadcast instruction sequence
// that leaves every robot on a shelter at the same time.
func regionBroadcastMin(grid [][]byte) int {
	rows := len(grid)
	cols := len(grid[0])

	// Index every walkable tile.
	indexOf := make([][]int, rows)
	var cells []pos
	for r := 0; r < rows; r++ {
		indexOf[r] = make([]int, cols)
		for c := 0; c < cols; c++ {
			indexOf[r][c] = -1
			if grid[r][c] != '#' {
				indexOf[r][c] = len(cells)
				cells = append(cells, pos{r, c})
			}
		}
	}
	n := len(cells)

	// moves[i][d] = destination index after broadcasting direction d (or i if blocked).
	moves := make([][4]int, n)
	for i, p := range cells {
		for d, dir := range dirs {
			nr, nc := p.r+dir.r, p.c+dir.c
			if nr >= 0 && nr < rows && nc >= 0 && nc < cols && indexOf[nr][nc] >= 0 {
				moves[i][d] = indexOf[nr][nc]
			} else {
				moves[i][d] = i
			}
		}
	}

	// Multi-source BFS: distance from each tile to nearest shelter.
	dist := make([]int, n)
	for i := range dist {
		dist[i] = math.MaxInt32
	}
	q := make([]int, 0, n)
	for _, s := range findAll(grid, 'S') {
		i := indexOf[s.r][s.c]
		dist[i] = 0
		q = append(q, i)
	}
	for head := 0; head < len(q); head++ {
		cur := q[head]
		p := cells[cur]
		for _, dir := range dirs {
			nr, nc := p.r+dir.r, p.c+dir.c
			if nr < 0 || nr >= rows || nc < 0 || nc >= cols {
				continue
			}
			j := indexOf[nr][nc]
			if j < 0 || dist[j] != math.MaxInt32 {
				continue
			}
			dist[j] = dist[cur] + 1
			q = append(q, j)
		}
	}

	robots := findAll(grid, '@')
	k := len(robots)
	start := make([]int, k)
	for i, r := range robots {
		start[i] = indexOf[r.r][r.c]
		if dist[start[i]] == math.MaxInt32 {
			panic("robot cannot reach any shelter")
		}
	}

	heuristic := func(state []int) (hMax, hSum int) {
		for _, id := range state {
			d := dist[id]
			if d > hMax {
				hMax = d
			}
			hSum += d
		}
		return
	}

	encode := func(state []int) string {
		b := make([]byte, k*2)
		for i, id := range state {
			b[2*i] = byte(id)
			b[2*i+1] = byte(id >> 8)
		}
		return string(b)
	}

	h0, sum0 := heuristic(start)
	startKey := encode(start)

	pq := &astarHeap{}
	heap.Init(pq)
	heap.Push(pq, &astarItem{f: h0, g: 0, h: h0, sum: sum0, state: append([]int(nil), start...)})

	best := map[string]int{startKey: 0}
	tmp := make([]int, k)
	useSumTie := k > 3

	for pq.Len() > 0 {
		it := heap.Pop(pq).(*astarItem)
		key := encode(it.state)
		if it.g != best[key] {
			continue
		}
		if it.h == 0 {
			return it.g
		}
		for d := 0; d < 4; d++ {
			changed := false
			for i, id := range it.state {
				nid := moves[id][d]
				tmp[i] = nid
				if nid != id {
					changed = true
				}
			}
			if !changed {
				continue
			}
			// Collision guard (unused on typical inputs with isolated chambers).
			conflict := false
			for i := 0; i < k && !conflict; i++ {
				for j := i + 1; j < k; j++ {
					if tmp[i] == tmp[j] {
						conflict = true
						break
					}
				}
			}
			if conflict {
				continue
			}

			ng := it.g + 1
			nkey := encode(tmp)
			if prev, ok := best[nkey]; ok && prev <= ng {
				continue
			}
			best[nkey] = ng
			nh, nsum := heuristic(tmp)
			heap.Push(pq, &astarItem{
				f:     ng + nh,
				g:     ng,
				h:     nh,
				sum:   nsum,
				state: append([]int(nil), tmp...),
				useSum: useSumTie,
			})
		}
	}
	panic("no broadcast solution")
}

type astarItem struct {
	f, g, h, sum int
	state        []int
	useSum       bool
}

type astarHeap []*astarItem

func (h astarHeap) Len() int { return len(h) }
func (h astarHeap) Less(i, j int) bool {
	if h[i].f != h[j].f {
		return h[i].f < h[j].f
	}
	// Prefer progress on the sum of remaining distances when many robots.
	if h[i].useSum && h[i].sum != h[j].sum {
		return h[i].sum < h[j].sum
	}
	return h[i].g > h[j].g
}
func (h astarHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i] }
func (h *astarHeap) Push(x interface{}) { *h = append(*h, x.(*astarItem)) }
func (h *astarHeap) Pop() interface{} {
	old := *h
	n := len(old)
	it := old[n-1]
	*h = old[:n-1]
	return it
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
	for i, grid := range regions {
		n := regionBroadcastMin(grid)
		fmt.Fprintf(os.Stderr, "region %d: %d\n", i+1, n)
		product *= int64(n)
	}
	fmt.Println(product)
}
