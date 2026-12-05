// Package day03
package day03

import (
	"strings"
)

func Solve(input string) (int, int) {
	return part1(input), part2(input)
}

func part1(input string) int {
	rows := strings.Split(input, "\n")
	size := len(rows) - 1
	squares := 0
	for i := range size {
		for j := range size {
			if rows[i][j] != '#' {
				continue
			}
			for k := 1; k+j <= size && k+i <= size; k++ {
				if rows[i][j+k] != '#' {
					continue
				}
				if rows[i+k][j] != '#' {
					continue
				}
				if rows[i+k][j+k] != '#' {
					continue
				}
				squares++
			}
		}
	}
	return squares
}

func part2(input string) int {
	rows := strings.Split(input, "\n")
	size := len(rows) - 1
	squares := 0
	for y1 := range size {
		for x1 := range size {
			if rows[y1][x1] != '#' {
				continue
			}
			for y2 := y1; y2 <= size; y2++ {
				for x2 := x1 + 1; x2 <= size; x2++ {
					xDiff := x2 - x1
					yDiff := y2 - y1
					if rows[y2][x2] != '#' {
						continue
					}
					if x2-yDiff < 0 || y2+xDiff > size {
						continue
					}
					if rows[y2+xDiff][x2-yDiff] != '#' {
						continue
					}
					if x1-yDiff < 0 || y1+xDiff > size {
						continue
					}
					if rows[y1+xDiff][x1-yDiff] != '#' {
						continue
					}
					squares++
				}
			}
		}
	}
	return squares
}
