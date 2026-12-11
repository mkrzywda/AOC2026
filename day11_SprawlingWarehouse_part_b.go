package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

// The program is a straight line of instructions; a condition only decides
// whether the instruction runs. Both instruction forms are affine in acc, so
// instead of simulating every starting value forward (which forks the state
// at each of the 89 conditionals), we run the program BACKWARD from the
// single target value 2026 and compute the exact set of accumulator values
// that reach it. That set is always a union of finite integer intervals.

// iv is a finite inclusive integer interval [lo, hi].
type iv struct{ lo, hi int64 }

// instruction: op 'a' (acc = acc + x) or 'n' (acc = x - acc)
type instr struct {
	op      byte
	x       int64
	hasCond bool
	lt      bool // true: acc < Y, false: acc > Y
	y       int64
}

// merge sorts intervals by lower bound and unites overlapping or touching
// ones, keeping the list a minimal sorted set of disjoint intervals.
func merge(list []iv) []iv {
	if len(list) < 2 {
		return list
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].lo != list[j].lo {
			return list[i].lo < list[j].lo
		}
		return list[i].hi < list[j].hi
	})
	out := list[:1]
	for _, v := range list[1:] {
		last := &out[len(out)-1]
		// touch if v.lo <= last.hi+1, written to avoid overflow:
		// when the first clause is false, last.hi < v.lo so last.hi+1 is safe;
		// when v.lo == MinInt the first clause already holds.
		if v.lo <= last.hi || v.lo-1 <= last.hi {
			if v.hi > last.hi {
				last.hi = v.hi
			}
		} else {
			out = append(out, v)
		}
	}
	return out
}

// invert maps accumulator values AFTER the instruction to values BEFORE it,
// assuming the instruction actually ran.
func invert(s []iv, in instr) []iv {
	out := make([]iv, len(s))
	for i, v := range s {
		if in.op == 'a' { // acc' = acc + x  ->  acc = acc' - x
			out[i] = iv{v.lo - in.x, v.hi - in.x}
		} else { // acc' = x - acc  ->  acc = x - acc'  (flips the interval)
			out[i] = iv{in.x - v.hi, in.x - v.lo}
		}
	}
	return out
}

// capHi keeps only the part of s within (-inf, hi].
func capHi(s []iv, hi int64) []iv {
	var out []iv
	for _, v := range s {
		if v.lo > hi {
			continue
		}
		if v.hi > hi {
			v.hi = hi
		}
		out = append(out, v)
	}
	return out
}

// capLo keeps only the part of s within [lo, +inf).
func capLo(s []iv, lo int64) []iv {
	var out []iv
	for _, v := range s {
		if v.hi < lo {
			continue
		}
		if v.lo < lo {
			v.lo = lo
		}
		out = append(out, v)
	}
	return out
}

// step runs one instruction backward: given the accumulator values after it
// that reach the target, return the values before it that reach the target.
//
// Forward:  if C(acc) then acc' = f(acc) else acc' = acc.
// Backward: acc is kept iff (C(acc) and f(acc) in after) or
//                          (not C(acc) and acc in after).
func step(s []iv, in instr) []iv {
	if !in.hasCond {
		return merge(invert(s, in))
	}
	inv := invert(s, in)
	var out []iv
	if in.lt { // C: acc < Y  <=> acc <= Y-1 ;  not C: acc >= Y
		out = append(out, capHi(inv, in.y-1)...)
		out = append(out, capLo(s, in.y)...)
	} else { // C: acc > Y  <=> acc >= Y+1 ;  not C: acc <= Y
		out = append(out, capLo(inv, in.y+1)...)
		out = append(out, capHi(s, in.y)...)
	}
	return merge(out)
}

// solve returns the disjoint intervals of initial accumulator values (i.e.
// location IDs) whose execution ends with acc = target.
func solve(prog []instr, target int64) []iv {
	s := []iv{{target, target}}
	for i := len(prog) - 1; i >= 0 && len(s) > 0; i-- {
		s = step(s, prog[i])
	}
	return s
}

func count(s []iv) int64 {
	var n int64
	for _, v := range s {
		n += v.hi - v.lo + 1
	}
	return n
}

func parse(path string) []instr {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	var prog []instr
	num := func(s string) int64 {
		v, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			panic(err)
		}
		return v
	}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var in instr
		if i := strings.Index(line, " if acc "); i >= 0 {
			rest := line[i+len(" if acc "):]
			in.hasCond = true
			in.lt = rest[0] == '<'
			in.y = num(strings.TrimSpace(rest[1:]))
			line = line[:i]
		}
		expr, ok := strings.CutPrefix(strings.TrimSpace(line), "acc = ")
		if !ok {
			panic("unknown instruction: " + line)
		}
		if rhs, ok := strings.CutPrefix(expr, "acc + "); ok {
			in.op, in.x = 'a', num(rhs)
		} else if lhs, ok := strings.CutSuffix(expr, " - acc"); ok {
			in.op, in.x = 'n', num(lhs)
		} else {
			panic("unknown instruction: " + line)
		}
		prog = append(prog, in)
	}
	return prog
}

func main() {
	path := "dane11.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	target := int64(2026)
	if len(os.Args) > 2 {
		v, err := strconv.ParseInt(os.Args[2], 10, 64)
		if err != nil {
			panic(err)
		}
		target = v
	}

	intervals := solve(parse(path), target)

	if os.Getenv("VERBOSE") != "" {
		for _, v := range intervals {
			if v.lo == v.hi {
				fmt.Println(v.lo)
			} else {
				fmt.Printf("[%d, %d]\n", v.lo, v.hi)
			}
		}
		fmt.Printf("state: %d intervals\n", len(intervals))
	}
	fmt.Println("number of locations:", count(intervals))
}
