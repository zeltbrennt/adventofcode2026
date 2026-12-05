package main

import (
	"fmt"
	"time"

	"aoc26/internal"
	"aoc26/internal/day05"
)

func main() {
	puzzle := internal.ReadPuzzle("input/day05.txt")
	start := time.Now()
	part1, part2 := day05.Solve(puzzle)
	diff := time.Since(start)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
	fmt.Println(">>> Time:", diff)
}
