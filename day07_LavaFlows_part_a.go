package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

type Point struct{ X, Y int }

type ruleKind int

const (
	ruleAt ruleKind = iota
	ruleFrom
	ruleBetween
)

type rule struct {
	kind       ruleKind
	name       string
	x, y       int    // absolute or offset
	from       string // for From
	a, b       string // for Between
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

func set(loc map[string]Point, name string, p Point) bool {
	if old, ok := loc[name]; ok {
		if old != p {
			panic(fmt.Sprintf("conflict for %s: %v vs %v", name, old, p))
		}
		return false
	}
	loc[name] = p
	return true
}

func resolve(rules []rule) map[string]Point {
	loc := make(map[string]Point)
	changed := true
	for changed {
		changed = false
		for _, r := range rules {
			switch r.kind {
			case ruleAt:
				if set(loc, r.name, Point{r.x, r.y}) {
					changed = true
				}
			case ruleFrom:
				if base, ok := loc[r.from]; ok {
					if set(loc, r.name, Point{base.X + r.x, base.Y + r.y}) {
						changed = true
					}
				}
				if tgt, ok := loc[r.name]; ok {
					if set(loc, r.from, Point{tgt.X - r.x, tgt.Y - r.y}) {
						changed = true
					}
				}
			case ruleBetween:
				pa, oka := loc[r.a]
				pb, okb := loc[r.b]
				pm, okm := loc[r.name]
				if oka && okb {
					mx := (pa.X + pb.X) / 2
					my := (pa.Y + pb.Y) / 2
					if (pa.X+pb.X)%2 != 0 || (pa.Y+pb.Y)%2 != 0 {
						panic(fmt.Sprintf("non-integer midpoint for %s", r.name))
					}
					if set(loc, r.name, Point{mx, my}) {
						changed = true
					}
				}
				if okm && oka {
					if set(loc, r.b, Point{2*pm.X - pa.X, 2*pm.Y - pa.Y}) {
						changed = true
					}
				}
				if okm && okb {
					if set(loc, r.a, Point{2*pm.X - pb.X, 2*pm.Y - pb.Y}) {
						changed = true
					}
				}
			}
		}
	}
	return loc
}

func main() {
	path := "day7.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	rules := parseRules(path)
	loc := resolve(rules)
	p, ok := loc["SHOVEL"]
	if !ok {
		panic("SHOVEL not resolved")
	}
	fmt.Printf("%d,%d\n", p.X, p.Y)
}
