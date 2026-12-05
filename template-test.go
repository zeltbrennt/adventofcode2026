package day00

import (
	"testing"

	"aoc26/internal/utils"
)

func TestSolve(t *testing.T) {
	input := utils.ReadPuzzle("../input/day00_example.txt")
	p1, p2 := Solve(input)
	exp1 := 0
	exp2 := 0
	if p1 != exp1 {
		t.Errorf("expected %d, got %d", exp1, p1)
	}
	if p2 != exp2 {
		t.Errorf("expected %d, got %d", exp2, p2)
	}
}
