package main
import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var lines []string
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
	}
	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		if strings.TrimSpace(line) != "" {
			lines = append(lines, line)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	H := len(lines)
	W := len(lines[0])
	words := (W + 63) / 64
	rows := make([][]uint64, H)

	for r, line := range lines {
		if len(line) != W {
			fmt.Fprintf(os.Stderr, "ragged line %d: len %d != %d\n", r, len(line), W)
			os.Exit(1)
		}
		rows[r] = make([]uint64, words)
		for c := 0; c < W; c++ {
			if line[c] == '#' {
				rows[r][c/64] |= 1 << uint(c%64)
			}
		}
	}

	total := 0
	common := make([]uint64, words)
	for d := 1; d < H; d++ {
		for r1 := 0; r1+d < H; r1++ {
			any := false
			for w := 0; w < words; w++ {
				common[w] = rows[r1][w] & rows[r1+d][w]
				if common[w] != 0 {
					any = true
				}
			}
			if !any {
				continue
			}
			// each set column c with c+d also set = top-left corner of side-d square
			for c := 0; c+d < W; c++ {
				if common[c/64]&(1<<uint(c%64)) != 0 && common[(c+d)/64]&(1<<uint((c+d)%64)) != 0 {
					total++
				}
			}
		}
	}
	fmt.Println(total)
}

func popcount(x uint64) int {
	n := 0
	for x != 0 {
		x &= x - 1
		n++
	}
	return n
}
