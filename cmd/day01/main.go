package main

import (
	"fmt"
	"os"
	"time"

	"aoc19/internal/day01"
)

func main() {
	data, err := os.ReadFile("input/day01.txt")
	if err != nil {
		panic("Something wrong with the input")
	}
	start := time.Now()
	part1, part2 := day01.Solve(string(data))
	diff := time.Since(start)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
	fmt.Println("Time:", diff)
}
