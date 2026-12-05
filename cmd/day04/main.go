package main

import (
	"fmt"
	"time"

	"aoc26/day04"
	"aoc26/internal/utils"
)

func main() {
	puzzle := utils.ReadPuzzle("input/day04.txt")
	start := time.Now()
	part1, part2 := day04.Solve(puzzle)
	diff := time.Since(start)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
	fmt.Println(">>> Time:", diff)
}
