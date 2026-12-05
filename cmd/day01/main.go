package main

import (
	"fmt"
	"os"
	"time"

	"aoc26/day01"
	"aoc26/internal/utils"
)

func main() {
	path := os.Args[1]
	puzzle := utils.ReadPuzzle(path)
	start := time.Now()
	part1, part2 := day01.Solve(puzzle)
	diff := time.Since(start)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
	fmt.Println(">>> Time:", diff)
}
