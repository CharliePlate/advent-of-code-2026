package main

import (
	"fmt"
	"os"
	"slices"
)

func main() {
	f, err := os.ReadFile("./input.txt")
	if err != nil {
		panic(err)
	}

	input := string(f)

	fmt.Printf("Part 1: %d\n", part1(input))
	fmt.Printf("Part 2: %d\n", part2(input))
}

var waypoints = []string{"r", "o", "y", "g", "b", "v"}

func part1(input string) int {
	d := 0
	curr := 0
	n := len(waypoints)

	for _, v := range input {
		next := slices.Index(waypoints, string(v))
		d += (next-curr+n-1)%n + 1
		curr = next
	}

	return d
}

func part2(input string) int {
	counts := map[string]int{}
	for _, v := range input {
		counts[string(v)]++
	}

	ans := ""
	curr := "r"
	cp := slices.Clone(waypoints)
	slices.Reverse(cp)

	for len(ans) < len(input) {
		for range counts[curr] {
			ans += curr
		}
		counts[curr] = 0

		for _, v := range cp {
			if counts[v] > 0 {
				curr = v
				break
			}
		}
	}

	return part1(ans)
}
