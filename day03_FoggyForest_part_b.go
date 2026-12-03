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
	grid := make([][]bool, H)
	for r, line := range lines {
		if len(line) != W {
			fmt.Fprintf(os.Stderr, "ragged line %d: len %d != %d\n", r, len(line), W)
			os.Exit(1)
		}
		grid[r] = make([]bool, W)
		for c := 0; c < W; c++ {
			grid[r][c] = line[c] == '#'
		}
	}

	total := 0

	words := (W + 63) / 64
	rows := make([][]uint64, H)
	for r := range rows {
		rows[r] = make([]uint64, words)
		for c := 0; c < W; c++ {
			if grid[r][c] {
				rows[r][c/64] |= 1 << uint(c%64)
			}
		}
	}
	common := make([]uint64, words)
	for k := 1; k < H; k++ {
		for r := 0; r+k < H; r++ {
			any := false
			for w := 0; w < words; w++ {
				common[w] = rows[r][w] & rows[r+k][w]
				if common[w] != 0 {
					any = true
				}
			}
			if !any {
				continue
			}
			for c := 0; c+k < W; c++ {
				if common[c/64]&(1<<uint(c%64)) != 0 && common[(c+k)/64]&(1<<uint((c+k)%64)) != 0 {
					total++
				}
			}
		}
	}

	for t := 1; t < H; t++ {
		for s := 1; s+t < H && s+t < W; s++ {
			for r := s + t; r < H; r++ {
				for c := s; c+t < W; c++ {
					if grid[r][c] &&
						grid[r-s][c+t] && // up-right
						grid[r-t][c-s] && // up-left
						grid[r-s-t][c+t-s] { // top
						total++
					}
				}
			}
		}
	}
	fmt.Println(total)
}
