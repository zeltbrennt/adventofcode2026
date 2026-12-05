// Package day04
package day04

import (
	"slices"
	"strings"

	"aoc26/internal/deque"
)

var colors = []rune("roybgv")

func Solve(input string) (int, int) {
	puzzle := strings.Split(input, "\n")
	part1, part2 := 0, 0
	for _, p := range puzzle {
		part1 += findMinimumInstructions([]rune(p))
	}

	return part1, part2
}

func findMinimumInstructions(input []rune) int {
	var count int
	queue := deque.New[[]rune]()
	for _, color := range colors {
		queue.PushBack([]rune{color})
	}
	for {
		instruction, _ := queue.PopFront()
		count = len(instruction)
		if count > len(input) {
			break
		}
		if instructionProducesBarcode(instruction, input) {
			return count
		}
		for _, color := range colors {
			next := append(slices.Clone(instruction), color)
			queue.PushBack(next)
		}
	}
	return -1
}

func instructionProducesBarcode(instruction, barcode []rune) bool {
	length := len(instruction)
	for i, code := range barcode {
		if code == '?' {
			continue
		}
		if code != instruction[i%length] {
			return false
		}
	}
	return true
}
