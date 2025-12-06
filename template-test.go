package day00

import (
	"testing"

	"aoc19/internal"
)

func TestSolve(t *testing.T) {
	input := internal.ReadPuzzle("example.txt")
	p1, p2 := Solve(input)

	if p1 != 0 {
		t.Errorf("expected 0, got %d", p1)
	}
	if p2 != 0 {
		t.Errorf("expected 0, got %d", p2)
	}
}
