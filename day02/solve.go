// Package day02
package day02

import (
	"slices"
)

func Solve(input string) (int, int) {
	part1, part2 := 0, 0
	puzzle := toNumericArray(input)
	part1 = calculateSteps(puzzle)
	slices.SortFunc(puzzle, func(a, b int) int {
		return b - a // sort reverse
	})
	part2 = calculateSteps(puzzle)
	return part1, part2
}

func toNumeric(r rune) int {
	switch r {
	case 'r':
		return 6 // this sorts correctly but keeps the steps count logic intact
	case 'o':
		return 1
	case 'y':
		return 2
	case 'g':
		return 3
	case 'b':
		return 4
	case 'v':
		return 5
	default:
		return 0
	}
}

func toNumericArray(input string) []int {
	arr := make([]int, len(input))
	for i, rune := range input {
		arr[i] = toNumeric(rune)
	}
	return arr
}

func calculateSteps(puzzle []int) int {
	totalSteps, current := 0, 0
	for _, i := range puzzle {
		step := i - current
		if step <= 0 {
			step = step + 6
		}
		current = i
		totalSteps = totalSteps + step
	}
	return totalSteps
}
