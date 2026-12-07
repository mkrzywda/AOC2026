package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type ruleKind int

const (
	ruleAt ruleKind = iota
	ruleFrom
	ruleBetween
)

type rule struct {
	kind       ruleKind
	name       string
	x, y       int
	from       string
	a, b       string
}

var (
	reAt      = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	reFrom    = regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
	reBetween = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
)

func parseRules(path string) []rule {
	f, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	var rules []rule
	sc := bufio.NewScanner(f)
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		if m := reAt.FindStringSubmatch(line); m != nil {
			x, _ := strconv.Atoi(m[2])
			y, _ := strconv.Atoi(m[3])
			rules = append(rules, rule{kind: ruleAt, name: m[1], x: x, y: y})
			continue
		}
		if m := reFrom.FindStringSubmatch(line); m != nil {
			dx, _ := strconv.Atoi(m[2])
			dy, _ := strconv.Atoi(m[3])
			rules = append(rules, rule{kind: ruleFrom, name: m[1], x: dx, y: dy, from: m[4]})
			continue
		}
		if m := reBetween.FindStringSubmatch(line); m != nil {
			rules = append(rules, rule{kind: ruleBetween, name: m[1], a: m[2], b: m[3]})
			continue
		}
		panic("unparsed: " + line)
	}
	if err := sc.Err(); err != nil {
		panic(err)
	}
	return rules
}

func collectNames(rules []rule) []string {
	seen := make(map[string]bool)
	var names []string
	add := func(n string) {
		if n == "" || seen[n] {
			return
		}
		seen[n] = true
		names = append(names, n)
	}
	for _, r := range rules {
		add(r.name)
		add(r.from)
		add(r.a)
		add(r.b)
	}
	return names
}

// solveAxis treats each instruction as a linear equation on one coordinate.
// Returns uniquely determined values (ok=false when free/inconsistent for that name).
func solveAxis(rules []rule, names []string, target string, rhs func(rule) float64) (int, bool) {
	idx := make(map[string]int, len(names))
	for i, n := range names {
		idx[n] = i
	}
	n := len(names)

	var mat [][]float64
	for _, r := range rules {
		row := make([]float64, n+1)
		switch r.kind {
		case ruleAt:
			row[idx[r.name]] = 1
			row[n] = rhs(r)
		case ruleFrom:
			row[idx[r.name]] = 1
			row[idx[r.from]] = -1
			row[n] = rhs(r)
		case ruleBetween:
			row[idx[r.name]] = 2
			row[idx[r.a]] = -1
			row[idx[r.b]] = -1
			row[n] = 0
		}
		mat = append(mat, row)
	}

	rows := len(mat)
	pivotOf := make([]int, n)
	for i := range pivotOf {
		pivotOf[i] = -1
	}

	row := 0
	for col := 0; col < n && row < rows; col++ {
		piv := -1
		for i := row; i < rows; i++ {
			if math.Abs(mat[i][col]) > 1e-9 {
				piv = i
				break
			}
		}
		if piv < 0 {
			continue
		}
		mat[row], mat[piv] = mat[piv], mat[row]
		div := mat[row][col]
		for j := col; j <= n; j++ {
			mat[row][j] /= div
		}
		for i := 0; i < rows; i++ {
			if i == row {
				continue
			}
			f := mat[i][col]
			if math.Abs(f) < 1e-12 {
				continue
			}
			for j := col; j <= n; j++ {
				mat[i][j] -= f * mat[row][j]
			}
		}
		pivotOf[col] = row
		row++
	}

	for i := 0; i < rows; i++ {
		allZero := true
		for j := 0; j < n; j++ {
			if math.Abs(mat[i][j]) > 1e-8 {
				allZero = false
				break
			}
		}
		if allZero && math.Abs(mat[i][n]) > 1e-6 {
			panic("inconsistent equation system")
		}
	}

	ti := idx[target]
	if pivotOf[ti] < 0 {
		return 0, false
	}
	pr := pivotOf[ti]
	for j := 0; j < n; j++ {
		if j == ti {
			continue
		}
		if math.Abs(mat[pr][j]) > 1e-9 {
			return 0, false
		}
	}
	return int(math.Round(mat[pr][n])), true
}

func main() {
	path := "day7.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	rules := parseRules(path)
	names := collectNames(rules)

	x, okx := solveAxis(rules, names, "X", func(r rule) float64 {
		if r.kind == ruleFrom || r.kind == ruleAt {
			return float64(r.x)
		}
		return 0
	})
	y, oky := solveAxis(rules, names, "X", func(r rule) float64 {
		if r.kind == ruleFrom || r.kind == ruleAt {
			return float64(r.y)
		}
		return 0
	})
	if !okx || !oky {
		panic("X not uniquely determined")
	}
	fmt.Printf("%d,%d\n", x, y)
}
