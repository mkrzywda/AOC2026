package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Directions: 0=up, 1=right, 2=down, 3=left
var (
	dr  = [4]int{-1, 0, 1, 0}
	dc  = [4]int{0, 1, 0, -1}
	opp = [4]int{2, 3, 0, 1}
)

type shape byte

var allShapes = []shape{'|', '-', 'F', '7', 'L', 'J'}

var connectDirs = [6][2]int{
	{0, 2}, // |
	{1, 3}, // -
	{2, 1}, // F
	{2, 3}, // 7
	{0, 1}, // L
	{0, 3}, // J
}

var printBase = [6]int64{2, 3, 5, 7, 11, 13}

const (
	edgeUnknown = 0
	edgeYes     = 1
	edgeNo      = 2
)

func shapeIndex(ch byte) int {
	for i, s := range allShapes {
		if shape(ch) == s {
			return i
		}
	}
	return -1
}

func connectsIdx(si, dir int) bool {
	d := connectDirs[si]
	return d[0] == dir || d[1] == dir
}

func bitsSet(m byte) int {
	n := 0
	for x := m; x != 0; x >>= 1 {
		n += int(x & 1)
	}
	return n
}

func readGrid(path string) [][]byte {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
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

type solver struct {
	h, w, n int
	grid    [][]byte // '#' or '.' or known; updated as we fix shapes
	active  []bool   // non-obstacle
	total   int      // number of trace cells

	// Edge between cell and neighbor in dir 1 (right) or 2 (down) only stored once.
	// horiz[r][c] = edge (r,c)-(r,c+1); vert[r][c] = edge (r,c)-(r+1,c)
	horiz [][]byte
	vert  [][]byte

	poss [][]byte // shape bitmask per cell

	// Union-find over Yes-edges (paths/cycles)
	parent []int
	sz     []int
	deg    []int // Yes-degree

	queue []int // cell ids to re-propagate
	inQ   []bool
}

func newSolver(grid [][]byte) *solver {
	h, w := len(grid), len(grid[0])
	n := h * w
	s := &solver{
		h: h, w: w, n: n,
		grid:   grid,
		active: make([]bool, n),
		horiz:  make([][]byte, h),
		vert:   make([][]byte, h),
		poss:   make([][]byte, h),
		parent: make([]int, n),
		sz:     make([]int, n),
		deg:    make([]int, n),
		inQ:    make([]bool, n),
	}
	for r := 0; r < h; r++ {
		s.horiz[r] = make([]byte, w)
		s.vert[r] = make([]byte, w)
		s.poss[r] = make([]byte, w)
		for c := 0; c < w; c++ {
			id := r*w + c
			s.parent[id] = id
			s.sz[id] = 1
			if grid[r][c] == '#' {
				continue
			}
			s.active[id] = true
			s.total++
			if grid[r][c] == '.' {
				s.poss[r][c] = 63 // all 6
			} else {
				si := shapeIndex(grid[r][c])
				s.poss[r][c] = 1 << si
			}
		}
	}
	// Mark edges to obstacles / OOB as No; init others Unknown
	for r := 0; r < h; r++ {
		for c := 0; c < w; c++ {
			if c+1 < w {
				if !s.active[r*w+c] || !s.active[r*w+c+1] {
					s.horiz[r][c] = edgeNo
				}
			}
			if r+1 < h {
				if !s.active[r*w+c] || !s.active[(r+1)*w+c] {
					s.vert[r][c] = edgeNo
				}
			}
		}
	}
	return s
}

func (s *solver) id(r, c int) int { return r*s.w + c }

func (s *solver) find(x int) int {
	for s.parent[x] != x {
		s.parent[x] = s.parent[s.parent[x]]
		x = s.parent[x]
	}
	return x
}

func (s *solver) edgeState(r, c, dir int) byte {
	nr, nc := r+dr[dir], c+dc[dir]
	if nr < 0 || nr >= s.h || nc < 0 || nc >= s.w {
		return edgeNo
	}
	switch dir {
	case 0: // up -> vert[nr][nc]
		return s.vert[nr][nc]
	case 1: // right
		return s.horiz[r][c]
	case 2: // down
		return s.vert[r][c]
	case 3: // left -> horiz[r][nc]
		return s.horiz[r][nc]
	}
	return edgeNo
}

func (s *solver) enqueue(id int) {
	if !s.active[id] || s.inQ[id] {
		return
	}
	s.inQ[id] = true
	s.queue = append(s.queue, id)
}

func (s *solver) enqueueAll() {
	for id, ok := range s.active {
		if ok {
			s.enqueue(id)
		}
	}
}

// setEdge sets undirected edge between (r,c) and neighbor in dir to yes/no.
// Returns false on contradiction.
func (s *solver) setEdge(r, c, dir int, val byte) bool {
	nr, nc := r+dr[dir], c+dc[dir]
	if nr < 0 || nr >= s.h || nc < 0 || nc >= s.w {
		return val == edgeNo
	}
	a, b := s.id(r, c), s.id(nr, nc)
	if !s.active[a] || !s.active[b] {
		return val == edgeNo
	}

	var cur *byte
	switch dir {
	case 0:
		cur = &s.vert[nr][nc]
	case 1:
		cur = &s.horiz[r][c]
	case 2:
		cur = &s.vert[r][c]
	case 3:
		cur = &s.horiz[r][nc]
	}
	if *cur == val {
		return true
	}
	if *cur != edgeUnknown {
		return false // conflict
	}
	*cur = val

	if val == edgeYes {
		if s.deg[a] >= 2 || s.deg[b] >= 2 {
			return false
		}
		fa, fb := s.find(a), s.find(b)
		if fa == fb {
			// Closing a cycle: only OK if this component already has all cells
			// and both are endpoints (deg 1). After adding, deg becomes 2.
			if s.sz[fa] != s.total {
				return false
			}
		} else {
			// Merge paths; both must be endpoints (deg < 2 already checked)
			if s.sz[fa] < s.sz[fb] {
				fa, fb = fb, fa
			}
			s.parent[fb] = fa
			s.sz[fa] += s.sz[fb]
		}
		s.deg[a]++
		s.deg[b]++
	}

	s.enqueue(a)
	s.enqueue(b)
	return true
}

func (s *solver) filterShapes(r, c int) bool {
	id := s.id(r, c)
	if !s.active[id] {
		return true
	}
	mask := s.poss[r][c]
	if mask == 0 {
		return false
	}
	var newMask byte
	for si := 0; si < 6; si++ {
		if mask&(1<<si) == 0 {
			continue
		}
		ok := true
		for d := 0; d < 4; d++ {
			st := s.edgeState(r, c, d)
			want := connectsIdx(si, d)
			if want {
				if st == edgeNo {
					ok = false
					break
				}
			} else {
				if st == edgeYes {
					ok = false
					break
				}
			}
		}
		if ok {
			newMask |= 1 << si
		}
	}
	if newMask == 0 {
		return false
	}
	if newMask != mask {
		s.poss[r][c] = newMask
		s.enqueue(id)
		if bitsSet(newMask) == 1 {
			for si := 0; si < 6; si++ {
				if newMask&(1<<si) != 0 {
					s.grid[r][c] = byte(allShapes[si])
					break
				}
			}
		}
	}
	return true
}

func (s *solver) forceFromShape(r, c int) bool {
	mask := s.poss[r][c]
	if bitsSet(mask) != 1 {
		// Edges required/forbidden by ALL remaining shapes
		for d := 0; d < 4; d++ {
			allYes, allNo := true, true
			for si := 0; si < 6; si++ {
				if mask&(1<<si) == 0 {
					continue
				}
				if connectsIdx(si, d) {
					allNo = false
				} else {
					allYes = false
				}
			}
			if allYes {
				if !s.setEdge(r, c, d, edgeYes) {
					return false
				}
			} else if allNo {
				if !s.setEdge(r, c, d, edgeNo) {
					return false
				}
			}
		}
		return true
	}
	var si int
	for i := 0; i < 6; i++ {
		if mask&(1<<i) != 0 {
			si = i
			break
		}
	}
	for d := 0; d < 4; d++ {
		if connectsIdx(si, d) {
			if !s.setEdge(r, c, d, edgeYes) {
				return false
			}
		} else {
			if !s.setEdge(r, c, d, edgeNo) {
				return false
			}
		}
	}
	return true
}

func (s *solver) forceDegree(r, c int) bool {
	id := s.id(r, c)
	if !s.active[id] {
		return true
	}
	yes, no, unk := 0, 0, 0
	var unkDirs [4]int
	nUnk := 0
	for d := 0; d < 4; d++ {
		switch s.edgeState(r, c, d) {
		case edgeYes:
			yes++
		case edgeNo:
			no++
		default:
			unkDirs[nUnk] = d
			nUnk++
			unk++
		}
	}
	if yes > 2 {
		return false
	}
	if yes+unk < 2 {
		return false
	}
	if yes == 2 {
		for i := 0; i < nUnk; i++ {
			if !s.setEdge(r, c, unkDirs[i], edgeNo) {
				return false
			}
		}
	} else if yes+unk == 2 {
		for i := 0; i < nUnk; i++ {
			if !s.setEdge(r, c, unkDirs[i], edgeYes) {
				return false
			}
		}
	}
	return true
}

// forbidEarlyCycle: if an unknown edge would close a small cycle, set it No.
func (s *solver) forbidEarlyCycle(r, c int) bool {
	id := s.id(r, c)
	if !s.active[id] || s.deg[id] != 1 {
		return true
	}
	for d := 0; d < 4; d++ {
		if s.edgeState(r, c, d) != edgeUnknown {
			continue
		}
		nr, nc := r+dr[d], c+dc[d]
		if nr < 0 || nr >= s.h || nc < 0 || nc >= s.w {
			continue
		}
		nid := s.id(nr, nc)
		if !s.active[nid] || s.deg[nid] != 1 {
			continue
		}
		if s.find(id) == s.find(nid) && s.sz[s.find(id)] != s.total {
			if !s.setEdge(r, c, d, edgeNo) {
				return false
			}
		}
	}
	return true
}

func (s *solver) propagate() bool {
	for len(s.queue) > 0 {
		id := s.queue[0]
		s.queue = s.queue[1:]
		s.inQ[id] = false
		r, c := id/s.w, id%s.w
		if !s.filterShapes(r, c) {
			return false
		}
		if !s.forceFromShape(r, c) {
			return false
		}
		if !s.forceDegree(r, c) {
			return false
		}
		if !s.forbidEarlyCycle(r, c) {
			return false
		}
	}
	return true
}

func (s *solver) clone() *solver {
	ns := &solver{
		h: s.h, w: s.w, n: s.n, total: s.total,
		grid:   make([][]byte, s.h),
		active: s.active, // immutable
		horiz:  make([][]byte, s.h),
		vert:   make([][]byte, s.h),
		poss:   make([][]byte, s.h),
		parent: append([]int(nil), s.parent...),
		sz:     append([]int(nil), s.sz...),
		deg:    append([]int(nil), s.deg...),
		inQ:    make([]bool, s.n),
	}
	for r := 0; r < s.h; r++ {
		ns.grid[r] = append([]byte(nil), s.grid[r]...)
		ns.horiz[r] = append([]byte(nil), s.horiz[r]...)
		ns.vert[r] = append([]byte(nil), s.vert[r]...)
		ns.poss[r] = append([]byte(nil), s.poss[r]...)
	}
	return ns
}

func (s *solver) isSolved() bool {
	for r := 0; r < s.h; r++ {
		for c := 0; c < s.w; c++ {
			if !s.active[s.id(r, c)] {
				continue
			}
			if bitsSet(s.poss[r][c]) != 1 {
				return false
			}
			if s.deg[s.id(r, c)] != 2 {
				return false
			}
		}
	}
	// Single component
	var root int = -1
	for id, ok := range s.active {
		if !ok {
			continue
		}
		if root < 0 {
			root = s.find(id)
		} else if s.find(id) != root {
			return false
		}
	}
	return true
}

func (s *solver) pickBranch() (r, c int, mask byte, ok bool) {
	bestCount := 7
	br, bc := -1, -1
	var bmask byte
	for r := 0; r < s.h; r++ {
		for c := 0; c < s.w; c++ {
			if !s.active[s.id(r, c)] {
				continue
			}
			m := s.poss[r][c]
			bcnt := bitsSet(m)
			if bcnt <= 1 {
				continue
			}
			if bcnt < bestCount {
				bestCount = bcnt
				br, bc, bmask = r, c, m
				if bcnt == 2 {
					return br, bc, bmask, true
				}
			}
		}
	}
	if br < 0 {
		return 0, 0, 0, false
	}
	return br, bc, bmask, true
}

func (s *solver) assignShape(r, c, si int) bool {
	s.poss[r][c] = 1 << si
	s.grid[r][c] = byte(allShapes[si])
	s.enqueue(s.id(r, c))
	// also neighbors
	for d := 0; d < 4; d++ {
		nr, nc := r+dr[d], c+dc[d]
		if nr >= 0 && nr < s.h && nc >= 0 && nc < s.w {
			s.enqueue(s.id(nr, nc))
		}
	}
	return s.propagate()
}

func (s *solver) solve() bool {
	s.enqueueAll()
	if !s.propagate() {
		return false
	}
	return s.search()
}

func (s *solver) search() bool {
	if s.isSolved() {
		return true
	}
	r, c, mask, ok := s.pickBranch()
	if !ok {
		// No ambiguous cells; check if fully solved or stuck
		return s.isSolved()
	}
	for si := 0; si < 6; si++ {
		if mask&(1<<si) == 0 {
			continue
		}
		ns := s.clone()
		if ns.assignShape(r, c, si) && ns.search() {
			// copy solution back
			for rr := 0; rr < s.h; rr++ {
				copy(s.grid[rr], ns.grid[rr])
				copy(s.horiz[rr], ns.horiz[rr])
				copy(s.vert[rr], ns.vert[rr])
				copy(s.poss[rr], ns.poss[rr])
			}
			copy(s.parent, ns.parent)
			copy(s.sz, ns.sz)
			copy(s.deg, ns.deg)
			return true
		}
	}
	return false
}

func printTime(grid [][]byte) int64 {
	var total int64
	for r := 0; r < len(grid); r++ {
		for c := 0; c < len(grid[r]); c++ {
			ch := grid[r][c]
			if ch == '#' || ch == '.' {
				continue
			}
			si := shapeIndex(ch)
			if si < 0 {
				continue
			}
			factor := int64(1 + r + 1000*c)
			total += printBase[si] * factor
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
	s := newSolver(grid)
	if !s.solve() {
		fmt.Println("no solution")
		os.Exit(1)
	}
	fmt.Println(printTime(s.grid))
}
