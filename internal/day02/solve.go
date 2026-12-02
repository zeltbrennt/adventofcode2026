// Package day02
package day02

import "strings"

func Solve(input string) (int, int) {
	part1, part2 := 0, 0
	puzzle := toIntArray(strings.TrimRight(input, "\r\n"))
	totalSteps, current := 0, 0
	for _, i := range puzzle {
		step := i - current
		if step <= 0 {
			step = step + 6
		}
		current = i
		totalSteps = totalSteps + step
	}
	part1 = totalSteps

	return part1, part2
}

func toIntArray(input string) []int {
	arr := make([]int, len(input))
	for i, rune := range input {
		var number int
		switch rune {
		case 'r':
			number = 0
		case 'o':
			number = 1
		case 'y':
			number = 2
		case 'g':
			number = 3
		case 'b':
			number = 4
		case 'v':
			number = 5
		}
		arr[i] = number
	}
	return arr
}
