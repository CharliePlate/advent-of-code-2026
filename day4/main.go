package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
)

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	input := [][]rune{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		input = append(input, []rune(s.Text()))
	}

	fmt.Println("Part 1: ", part1(input))

	// til how to flatten an array in go :)
	fmt.Println("Part 2: ", part1([][]rune{slices.Concat(input...)}))
}

func part1(input [][]rune) int {
	result := 0
	for _, code := range input {
		window := []rune{}
		for _, letter := range code {
			window = append(window, letter)
			wincp := slices.Clone(window)
			isValidWindow := true

			for ci, cv := range code {
				// find where we are at in the window
				nwi := ci % len(window)

				// if window is a ? and nwv != ? we replace the window with the current letter for future windows to enforce
				if wincp[nwi] == '?' && cv != '?' {
					wincp[nwi] = cv
				}

				if wincp[nwi] == cv || cv == '?' {
					continue
				}

				// we fell through so it is not a valid window
				isValidWindow = false
				break
			}

			if isValidWindow {
				result += len(window)
				break
			}
		}
	}
	return result
}
