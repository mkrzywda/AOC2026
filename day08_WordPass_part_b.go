package main

import (
	"fmt"
	"os"
	"strconv"
)

const offset = 100_000_000_000_000

func tri(k int64) int64 {
	return k * (k + 1) / 2
}

// minK returns the smallest k with k(k+1)/2 >= t.
func minK(t int64) int64 {
	if t <= 0 {
		return 0
	}
	lo, hi := int64(1), int64(1)
	for tri(hi) < t {
		hi *= 2
	}
	for lo < hi {
		mid := lo + (hi-lo)/2
		if tri(mid) >= t {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return lo
}

// charAt returns the 1-indexed character without building the full string.
// Position P created at step k maps back to source 2k - i, where i is the
// offset within the chunk appended at that step.
func charAt(seed string, pos int64) byte {
	L0 := int64(len(seed))
	for pos > L0 {
		t := pos - L0
		k := minK(t)
		i := t - tri(k-1) // 1..k
		pos = 2*k - i
	}
	return seed[pos-1]
}

func password(seed string, start int64, length int) string {
	out := make([]byte, length)
	for i := 0; i < length; i++ {
		out[i] = charAt(seed, start+int64(i))
	}
	return string(out)
}

func main() {
	seed := "rhkgtncq"
	start := int64(1320) + offset
	length := 16

	if len(os.Args) >= 4 {
		seed = os.Args[1]
		var err error
		start, err = strconv.ParseInt(os.Args[2], 10, 64)
		if err != nil {
			panic(err)
		}
		length64, err := strconv.ParseInt(os.Args[3], 10, 64)
		if err != nil {
			panic(err)
		}
		length = int(length64)
	}

	fmt.Println(password(seed, start, length))
}
