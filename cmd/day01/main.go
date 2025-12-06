package main

import (
	"fmt"
	"time"

	"aoc19/internal"
	"aoc19/internal/day01"
)

func main() {
	puzzle := internal.ReadPuzzle("input/day01.txt")
	start := time.Now()
	part1, part2 := day01.Solve(puzzle)
	diff := time.Since(start)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
	fmt.Println(">>> Time:", diff)
}
