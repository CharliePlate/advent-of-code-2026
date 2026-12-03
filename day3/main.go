package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	f, err := os.Open("./input.txt")
	if err != nil {
		panic(err)
	}

	input := [][]rune{}
	s := bufio.NewScanner(f)
	for s.Scan() {
		t := s.Text()
		input = append(input, []rune(t))
	}

	fmt.Println("Part 1: ", part1(input))
	fmt.Println("Part 2: ", part2(input))

	// fmt.Println(findRotatedPoints(4, 0, 0, 2))
	// fmt.Println(findRotatedPoints({'#', '#'}, {'#', '#'}))
}

// .#...
// ....#
// .....
// #....
// ...#.
// x1, y1 = 1, 0
// x2, y2 = 4, 1
// x3, y3 = 3, 4
// x4, y4 = 0, 3
//
// xDiff, yDiff = 3, 1 (if xDiff >= 0)
// x2 = x1 + xDiff | y2 = y1 + yDiff
// x3 = x2 - yDiff | y3 = y2 + xDiff
// x4 = x3 - xDiff | y4 = y3 - yDiff

// sliding window
func part1(input [][]rune) int {
	result := 0

	for yi, yv := range input {
		for xi, xv := range yv {
			if xv != '#' {
				continue
			}

			for r := xi + 1; r < len(yv); r++ {
				if yv[r] != '#' {
					continue
				}

				dist := r - xi
				if yi+dist < len(input) && input[yi+dist][xi] == '#' && input[yi+dist][r] == '#' {
					result++
				}
			}
		}
	}

	return result
}

func part2(input [][]rune) int {
	result := 0

	for yi, yv := range input {
		for xi, xv := range yv {
			if xv != '#' {
				continue
			}

			x1, y1 := xi, yi
			for tyi := yi; tyi < len(input); tyi++ {
				for txi := xi + 1; txi < len(input[0]); txi++ {
					if input[tyi][txi] != '#' {
						continue
					}

					x2, y2 := txi, tyi
					pts := findRotatedPoints(x1, y1, x2, y2)

					isAllPound := true
					for _, pt := range pts {
						// bounds check
						if pt[1] >= len(input) ||
							pt[1] < 0 ||
							pt[0] >= len(input[0]) ||
							pt[0] < 0 ||
							// make sure we dont go back up
							input[pt[1]][pt[0]] != '#' {
							isAllPound = false
						}
					}

					if isAllPound {
						result++
					}
				}
			}
		}
	}

	return result
}

func findRotatedPoints(x1, y1, x2, y2 int) [][]int {
	res := [][]int{{x1, y1}, {x2, y2}}
	xDiff, yDiff := x2-x1, y2-y1

	x3, y3 := x2-yDiff, y2+xDiff
	x4, y4 := x3-xDiff, y3-yDiff

	res = append(res, []int{x3, y3}, []int{x4, y4})

	return res
}
