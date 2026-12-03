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
	return 0
}
