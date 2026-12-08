package main

import (
	"fmt"
	"os"
	"strconv"
)

func extend(seed string, need int) string {
	b := []byte(seed)
	for step := 1; len(b) < need; step++ {
		// Step N: N letters starting at the Nth letter (1-indexed).
		start := step - 1
		end := start + step
		if end > len(b) {
			panic(fmt.Sprintf("step %d needs [%d,%d) but len=%d", step, start, end, len(b)))
		}
		chunk := b[start:end]
		for i := len(chunk) - 1; i >= 0; i-- {
			b = append(b, chunk[i])
		}
	}
	return string(b)
}

func password(seed string, start, length int) string {
	need := start + length - 1
	s := extend(seed, need)
	return s[start-1 : start-1+length]
}

func main() {
	seed := "rhkgtncq"
	start := 1320
	length := 16

	if len(os.Args) >= 4 {
		seed = os.Args[1]
		var err error
		start, err = strconv.Atoi(os.Args[2])
		if err != nil {
			panic(err)
		}
		length, err = strconv.Atoi(os.Args[3])
		if err != nil {
			panic(err)
		}
	}

	fmt.Println(password(seed, start, length))
}
