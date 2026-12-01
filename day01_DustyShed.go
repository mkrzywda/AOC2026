package main

import (
	"bufio"
	"fmt"
	"os"
	"sort"
	"strconv"
)

type entry struct {
	id    int
	count int
}

func main() {
	// read IDs from file argument, or stdin
	scanner := bufio.NewScanner(os.Stdin)
	if len(os.Args) > 1 {
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		defer f.Close()
		scanner = bufio.NewScanner(f)
	}
	scanner.Buffer(make([]byte, 1024*1024), 1024*1024)

	counts := make(map[int]int)
	for scanner.Scan() {
		line := scanner.Text()
		if line == "" {
			continue
		}
		id, err := strconv.Atoi(line)
		if err != nil {
			fmt.Fprintf(os.Stderr, "invalid line %q: %v\n", line, err)
			os.Exit(1)
		}
		counts[id]++
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	list := make([]entry, 0, len(counts))
	for id, c := range counts {
		list = append(list, entry{id, c})
	}
	if len(list) < 3 {
		fmt.Fprintln(os.Stderr, "fewer than 3 distinct IDs")
		os.Exit(1)
	}

	// most common first; ties broken by higher ID for determinism
	sort.Slice(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count > list[j].count
		}
		return list[i].id > list[j].id
	})
	fmt.Printf("most common:  %d (x%d), %d (x%d), %d (x%d)\n",
		list[0].id, list[0].count, list[1].id, list[1].count, list[2].id, list[2].count)
	fmt.Println("part 1 answer:", list[0].id*list[1].id*list[2].id)

	// least common first
	sort.Slice(list, func(i, j int) bool {
		if list[i].count != list[j].count {
			return list[i].count < list[j].count
		}
		return list[i].id < list[j].id
	})
	fmt.Printf("least common: %d (x%d), %d (x%d), %d (x%d)\n",
		list[0].id, list[0].count, list[1].id, list[1].count, list[2].id, list[2].count)
	fmt.Println("part 2 answer:", list[0].id*list[1].id*list[2].id)
}
