package day04

import (
	"testing"

	"aoc26/internal/test"
)

var examples = []test.Example{
	{Input: "rgbrgbrgbr", Output: 3},
	{Input: "?rv", Output: 2},
	{Input: "o??v???y", Output: 5},
	{Input: "??bg?v??", Output: 4},
	{Input: "??b?????", Output: 1},
	{Input: "???", Output: 1},
}

func TestPart1(t *testing.T) {
	for _, example := range examples {
		t.Run(example.Input, func(t *testing.T) {
			result := findMinimumInstructions([]rune(example.Input))
			if result != example.Output {
				t.Errorf("expected %d, got %d", example.Output, result)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	longExample := ""
	for _, example := range examples {
		longExample += example.Input
	}
	expected := 16
	output := findMinimumInstructions([]rune(longExample))
	if expected != output {
		t.Errorf("expected %d, got %d", expected, output)
	}
}
