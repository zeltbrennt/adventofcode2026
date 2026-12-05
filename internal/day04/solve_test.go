package day04

import (
	"testing"

	"aoc26/internal"
)

func TestPart1(t *testing.T) {
	examples := []internal.Example{
		{Input: "rgbrgbrgbr", Output: 3},
		{Input: "?rv", Output: 2},
		{Input: "o??v???y", Output: 5},
		{Input: "??bg?v??", Output: 4},
		{Input: "??b?????", Output: 1},
		{Input: "???", Output: 1},
	}

	for _, example := range examples {
		t.Run(example.Input, func(t *testing.T) {
			result := findMinimumInstructions([]rune(example.Input))
			if result != example.Output {
				t.Errorf("expected %d, got %d", example.Output, result)
			}
		})
	}
}
