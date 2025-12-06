// Package day01
// Just apply the formula in the task
package day01

import (
	"strconv"
	"strings"
)

func CalcFuel(mass int) int {
	return mass/3 - 2
}

func CalcFuelCorrectly(mass int) int {
	total := 0
	for {
		mass = CalcFuel(mass)
		if mass <= 0 {
			break
		}
		total += mass
	}
	return total
}

func Solve(input string) (int, int) {
	part1, part2 := 0, 0
	for v := range strings.SplitSeq(input, "\n") {
		n, err := strconv.Atoi(v)
		if err != nil {
			break
		}
		part1 += CalcFuel(n)
		part2 += CalcFuelCorrectly(n)
	}
	// implement part 2
	return part1, part2
}
