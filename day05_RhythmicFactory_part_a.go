package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Button func(int64) int64

func appendDigit(a int64) Button {
	return func(v int64) int64 {
		if v == 0 {
			return a
		}
		s := strconv.FormatInt(v, 10) + strconv.FormatInt(a, 10)
		n, _ := strconv.ParseInt(s, 10, 64)
		return n
	}
}

func mul(a int64) Button {
	return func(v int64) int64 { return v * a }
}

func div(a int64) Button {
	return func(v int64) int64 { return v / a }
}

func replaceDigits(from, to string) Button {
	return func(v int64) int64 {
		s := strings.ReplaceAll(strconv.FormatInt(v, 10), from, to)
		if s == "" {
			return 0
		}
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return 0
		}
		return n
	}
}

func octal() Button {
	return func(v int64) int64 {
		s := strconv.FormatInt(v, 8)
		n, _ := strconv.ParseInt(s, 10, 64)
		return n
	}
}

func bksp() Button {
	return func(v int64) int64 { return v / 10 }
}

func parseButtons(line string) []Button {
	if i := strings.Index(line, "→"); i >= 0 {
		line = line[i+len("→"):]
	}
	parts := strings.Fields(strings.TrimSpace(line))
	buttons := make([]Button, 0, len(parts))
	for _, p := range parts {
		p = strings.Trim(p, "[]")
		switch {
		case p == "oct":
			buttons = append(buttons, octal())
		case p == "bksp":
			buttons = append(buttons, bksp())
		case strings.HasPrefix(p, "*"):
			a, _ := strconv.ParseInt(p[1:], 10, 64)
			buttons = append(buttons, mul(a))
		case strings.HasPrefix(p, "/"):
			a, _ := strconv.ParseInt(p[1:], 10, 64)
			buttons = append(buttons, div(a))
		case strings.Contains(p, "->"):
			ab := strings.SplitN(p, "->", 2)
			buttons = append(buttons, replaceDigits(ab[0], ab[1]))
		default:
			a, _ := strconv.ParseInt(p, 10, 64)
			buttons = append(buttons, appendDigit(a))
		}
	}
	return buttons
}

func reachable(buttons []Button, maxPresses int) map[int64]bool {
	type state struct {
		val   int64
		depth int
	}
	visited := map[int64]int{0: 0}
	queue := []state{{0, 0}}

	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur.depth >= maxPresses {
			continue
		}
		for _, btn := range buttons {
			next := btn(cur.val)
			nd := cur.depth + 1
			if prev, ok := visited[next]; ok && prev <= nd {
				continue
			}
			visited[next] = nd
			queue = append(queue, state{next, nd})
		}
	}

	seen := make(map[int64]bool, len(visited))
	for v := range visited {
		seen[v] = true
	}
	return seen
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		scanner = bufio.NewScanner(f)
		scanner.Buffer(make([]byte, 1024*1024), 1024*1024)
	}

	var line string
	for scanner.Scan() {
		t := strings.TrimSpace(scanner.Text())
		if t != "" {
			line = t
			break
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if line == "" {
		fmt.Fprintln(os.Stderr, "empty input")
		os.Exit(1)
	}

	reach := reachable(parseButtons(line), 3)
	var sum int64
	for n := range reach {
		sum += n
	}
	fmt.Println(sum)
}
