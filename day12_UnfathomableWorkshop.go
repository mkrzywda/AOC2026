package main

// Day 12: Unfathomable Workshop
//
// The fully expanded map is far too large to build (19^10 cells per side after
// eight expansions), so the solver works on the recursive structure instead.
//
// Every mundane room has exactly one door in the middle of each outer wall, so
// adjacent rooms always connect through their aligned door cells.  A path
// through a region therefore only touches its boundary through those doors
// ("ports").  For each room type and expansion depth we precompute
//
//	C(type, depth, inEdge, outEdge) = fewest steps to enter the region on one
//	and leave it on another,
//
// memoized per (type, depth, in, out).  Depth 0 is a single room (plain BFS
// between its four doors); deeper regions run a small Dijkstra over their
// 19x19 grid of sub-regions, where crossing into a neighbour costs one step.
// The whole workshop is T's template with each cell at depth 8, so the answer
// is C(T-template, 8, W, E).
//
// This reproduces the worked example's answer of 19472200 after 8 expansions.

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

const inf = int64(1)<<62 - 1

const (
	north = iota
	east
	south
	west
)

var dx = [4]int{0, 1, 0, -1} // N, E, S, W  (x = col)
var dy = [4]int{-1, 0, 1, 0} //             (y = row)

func opposite(d int) int { return d ^ 2 }

type room struct {
	tpl  []string // recursive-mode template (names of sub-rooms)
	Map  []string // mundane-mode walls/floors
	cost [4][4]int64
}

type key struct {
	ch    byte
	depth int
	in    int
	out   int
}

type solver struct {
	rooms map[byte]*room
	memo  map[key]int64
}

// doorCells returns the (x, y) of each wall's door in a mundane map.
func doorCells(m []string) [4][2]int {
	size := len(m)
	mid := size / 2
	return [4][2]int{
		north: {mid, 0},
		east:  {size - 1, mid},
		south: {mid, size - 1},
		west:  {0, mid},
	}
}

// roomCosts BFS-es from each of the four doors to get door-to-door distances.
func roomCosts(m []string) [4][4]int64 {
	size := len(m)
	doors := doorCells(m)
	var cost [4][4]int64
	for a := 0; a < 4; a++ {
		for x := 0; x < 4; x++ {
			cost[a][x] = inf
		}
		cost[a][a] = 0
		sx, sy := doors[a][0], doors[a][1]
		if m[sy][sx] != '.' {
			continue
		}
		dist := make([]int, size*size)
		for i := range dist {
			dist[i] = -1
		}
		dist[sy*size+sx] = 0
		q := [][2]int{{sx, sy}}
		for len(q) > 0 {
			p := q[0]
			q = q[1:]
			x, y := p[0], p[1]
			d := dist[y*size+x]
			for dir := 0; dir < 4; dir++ {
				nx, ny := x+dx[dir], y+dy[dir]
				if nx < 0 || ny < 0 || nx >= size || ny >= size {
					continue
				}
				if m[ny][nx] != '.' || dist[ny*size+nx] != -1 {
					continue
				}
				dist[ny*size+nx] = d + 1
				q = append(q, [2]int{nx, ny})
			}
		}
		for b := 0; b < 4; b++ {
			bx, by := doors[b][0], doors[b][1]
			if v := dist[by*size+bx]; v >= 0 {
				cost[a][b] = int64(v)
			}
		}
	}
	return cost
}

func parse(path string) (map[byte]*room, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	rooms := make(map[byte]*room)
	var name byte
	var lines []string
	flush := func() {
		if name == 0 || len(lines) < 4 || len(lines)%2 != 0 {
			return
		}
		half := len(lines) / 2
		if len(lines[0]) != half { // expect two square grids back to back
			return
		}
		tpl := append([]string(nil), lines[:half]...)
		mp := append([]string(nil), lines[half:]...)
		r := &room{tpl: tpl, Map: mp}
		r.cost = roomCosts(mp)
		rooms[name] = r
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimRight(sc.Text(), "\r")
		if strings.HasPrefix(line, `Room "`) {
			flush()
			name = line[6]
			lines = lines[:0]
			continue
		}
		if line == "" {
			continue
		}
		lines = append(lines, line)
	}
	flush()
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return rooms, nil
}

type state struct {
	i, j, in, out int
}

type pqItem struct {
	dist int64
	st   state
}

// c returns the fewest steps to enter a region of the given type/depth on edge
// `in` and leave it on edge `out`.  Edges: 0=N, 1=E, 2=S, 3=W.
func (s *solver) c(ch byte, depth, in, out int) int64 {
	if in == out {
		return 0
	}
	k := key{ch, depth, in, out}
	if v, ok := s.memo[k]; ok {
		return v
	}
	r := s.rooms[ch]
	if r == nil {
		s.memo[k] = inf
		return inf
	}
	if depth == 0 {
		v := r.cost[in][out]
		s.memo[k] = v
		return v
	}
	n := len(r.tpl)

	dist := make(map[state]int64)
	var heap []pqItem
	push := func(st state, v int64) {
		if old, ok := dist[st]; ok && old <= v {
			return
		}
		dist[st] = v
		heap = append(heap, pqItem{v, st})
		// sift up
		for i := len(heap) - 1; i > 0; {
			p := (i - 1) / 2
			if heap[p].dist <= heap[i].dist {
				break
			}
			heap[p], heap[i] = heap[i], heap[p]
			i = p
		}
	}
	pop := func() pqItem {
		top := heap[0]
		last := len(heap) - 1
		heap[0] = heap[last]
		heap = heap[:last]
		for i := 0; ; {
			l, rch := 2*i+1, 2*i+2
			m := i
			if l < len(heap) && heap[l].dist < heap[m].dist {
				m = l
			}
			if rch < len(heap) && heap[rch].dist < heap[m].dist {
				m = rch
			}
			if m == i {
				break
			}
			heap[i], heap[m] = heap[m], heap[i]
			i = m
		}
		return top
	}

	// sources: sub-regions along the entry edge
	for t := 0; t < n; t++ {
		var i, j int
		switch in {
		case north:
			i, j = 0, t
		case south:
			i, j = n-1, t
		case west:
			i, j = t, 0
		case east:
			i, j = t, n-1
		}
		chl := r.tpl[i][j]
		for o := 0; o < 4; o++ {
			if v := s.c(chl, depth-1, in, o); v < inf {
				push(state{i, j, in, o}, v)
			}
		}
	}

	ans := inf
	for len(heap) > 0 {
		it := pop()
		if dist[it.st] != it.dist {
			continue
		}
		st := it.st
		ni, nj := st.i+dy[st.out], st.j+dx[st.out]
		if ni < 0 || nj < 0 || ni >= n || nj >= n {
			if st.out == out && it.dist < ans {
				ans = it.dist
			}
			continue // leaving the region on any other edge is invalid here
		}
		chl := r.tpl[ni][nj]
		ie := opposite(st.out)
		for o2 := 0; o2 < 4; o2++ {
			if v := s.c(chl, depth-1, ie, o2); v < inf {
				push(state{ni, nj, ie, o2}, it.dist+1+v)
			}
		}
	}
	s.memo[k] = ans
	return ans
}

// solve computes the answer for expansion depth `depth`, starting from room T.
func (s *solver) solve(depth int) int64 {
	tpl := s.rooms['T'].tpl
	n := len(tpl)
	dist := make(map[state]int64)
	var heap []pqItem
	push := func(st state, v int64) {
		if old, ok := dist[st]; ok && old <= v {
			return
		}
		dist[st] = v
		heap = append(heap, pqItem{v, st})
		for i := len(heap) - 1; i > 0; {
			p := (i - 1) / 2
			if heap[p].dist <= heap[i].dist {
				break
			}
			heap[p], heap[i] = heap[i], heap[p]
			i = p
		}
	}
	pop := func() pqItem {
		top := heap[0]
		last := len(heap) - 1
		heap[0] = heap[last]
		heap = heap[:last]
		for i := 0; ; {
			l, rch := 2*i+1, 2*i+2
			m := i
			if l < len(heap) && heap[l].dist < heap[m].dist {
				m = l
			}
			if rch < len(heap) && heap[rch].dist < heap[m].dist {
				m = rch
			}
			if m == i {
				break
			}
			heap[i], heap[m] = heap[m], heap[i]
			i = m
		}
		return top
	}

	// start: any empty space in the leftmost column -> enter column-0 regions
	// from the west at cost 0.
	for t := 0; t < n; t++ {
		chl := tpl[t][0]
		for o := 0; o < 4; o++ {
			if v := s.c(chl, depth, west, o); v < inf {
				push(state{t, 0, west, o}, v)
			}
		}
	}
	for len(heap) > 0 {
		it := pop()
		if dist[it.st] != it.dist {
			continue
		}
		st := it.st
		ni, nj := st.i+dy[st.out], st.j+dx[st.out]
		if ni < 0 || nj < 0 || ni >= n || nj >= n {
			if st.out == east {
				return it.dist // reached the rightmost column
			}
			continue
		}
		chl := tpl[ni][nj]
		ie := opposite(st.out)
		for o2 := 0; o2 < 4; o2++ {
			if v := s.c(chl, depth, ie, o2); v < inf {
				push(state{ni, nj, ie, o2}, it.dist+1+v)
			}
		}
	}
	return -1
}

// expandGrid materialises the char grid of T's template expanded n times:
// side length 19^(n+1), one room name per cell.
func expandGrid(rooms map[byte]*room, n int) [][]byte {
	g := make([][]byte, len(rooms['T'].tpl))
	for i, row := range rooms['T'].tpl {
		g[i] = []byte(row)
	}
	for e := 0; e < n; e++ {
		size := len(g)
		blk := len(rooms[g[0][0]].tpl)
		out := make([][]byte, size*blk)
		for r := 0; r < size; r++ {
			for i := 0; i < blk; i++ {
				line := make([]byte, size*blk)
				for c := 0; c < size; c++ {
					copy(line[c*blk:(c+1)*blk], rooms[g[r][c]].tpl[i])
				}
				out[r*blk+i] = line
			}
		}
		g = out
	}
	return g
}

// exactSolve answers the same question with a full port-level Dijkstra on the
// room graph of the materialised map (only feasible for small depths; used to
// cross-check the recursive DP).  Node = (room x, room y, door); moving between
// aligned doors of neighbouring rooms costs 1, moving between two doors of one
// room costs the room's internal distance.  Uses Dial's bucket queue.
func exactSolve(rooms map[byte]*room, n int) int64 {
	g := expandGrid(rooms, n)
	S := len(g)
	nNodes := S * S * 4

	var maxW int32 = 1
	{
		var m int64 = 1
		for y := 0; y < S; y++ {
			for x := 0; x < S; x++ {
				c := rooms[g[y][x]].cost
				for a := 0; a < 4; a++ {
					for b := 0; b < 4; b++ {
						if c[a][b] > m && c[a][b] < inf {
							m = c[a][b]
						}
					}
				}
			}
		}
		maxW = int32(m)
	}

	const unset = int32(-1)
	dist := make([]int32, nNodes)
	for i := range dist {
		dist[i] = unset
	}
	buckets := make([][]int32, maxW+1)
	pending := 0
	push := func(node int32, d int32) {
		if old := dist[node]; old != unset && old <= d {
			return
		}
		dist[node] = d
		b := d % (maxW + 1)
		buckets[b] = append(buckets[b], node)
		pending++
	}
	for y := 0; y < S; y++ {
		push(int32(y*S*4+west), 0)
	}
	goalX := S - 1
	level := int32(0)
	for pending > 0 {
		b := level % (maxW + 1)
		bkt := buckets[b]
		if len(bkt) == 0 {
			level++
			continue
		}
		buckets[b] = bkt[:0]
		pending -= len(bkt)
		for _, node := range bkt {
			if dist[node] != level {
				continue // stale entry
			}
			door := int(node) & 3
			roomIdx := int(node) >> 2
			x, y := roomIdx%S, roomIdx/S
			if x == goalX && door == east {
				return int64(level)
			}
			t := rooms[g[y][x]].cost
			for d2 := 0; d2 < 4; d2++ {
				if d2 == door || t[door][d2] >= inf {
					continue
				}
				push(int32(roomIdx*4+d2), level+int32(t[door][d2]))
			}
			nx, ny := x+dx[door], y+dy[door]
			if nx >= 0 && ny >= 0 && nx < S && ny < S {
				push(int32((ny*S+nx)*4+opposite(door)), level+1)
			}
		}
		level++
	}
	return -1
}

func main() {
	path := "d12.txt"
	exactN := -1
	args := os.Args[1:]
	for i := 0; i < len(args); i++ {
		if args[i] == "-exact" && i+1 < len(args) {
			fmt.Sscanf(args[i+1], "%d", &exactN)
			i++
		} else {
			path = args[i]
		}
	}
	rooms, err := parse(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	s := &solver{rooms: rooms, memo: make(map[key]int64)}
	fmt.Printf("parsed %d room types\n", len(rooms))
	if exactN >= 0 {
		fmt.Printf("exact room-level Dijkstra, depth %d: %d\n", exactN, exactSolve(rooms, exactN))
		fmt.Printf("recursive DP,          depth %d: %d\n", exactN, s.solve(exactN))
		return
	}
	for d := 0; d <= 8; d++ {
		fmt.Printf("after %d recursive expansions: %d steps\n", d, s.solve(d))
	}
}
