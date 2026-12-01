package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	m := map[int]int{}

	s := bufio.NewScanner(f)
	for s.Scan() {
		line := s.Text()

		v, err := strconv.Atoi(line)
		if err != nil {
			panic(err)
		}

		m[v]++
	}

	k := slices.Collect(maps.Keys(m))

	slices.SortFunc(k, func(a int, b int) int {
		return cmp.Compare(m[b], m[a])
	})

	fmt.Printf("Most: %d\n", k[0]*k[1]*k[2])
	fmt.Printf("Least: %d\n", k[len(k)-1]*k[len(k)-2]*k[len(k)-3])
}
