package day01

import (
	"testing"

	"aoc26/internal"
)

func TestToInt(t *testing.T) {
	input := []string{"1", "2", "3"}
	output, err := internal.ToIntArray(input)
	expected := []int{1, 2, 3}
	if err != nil {
		t.Error(err)
	}
	for i, v := range output {
		if v != expected[i] {
			t.Errorf("expected %d, got %d", expected[i], v)
		}
	}
}

func TestHistogram(t *testing.T) {
	input := []string{"1", "2", "2", "3", "3", "3"}
	expected := make(map[string]int, 3)
	expected["1"] = 1
	expected["2"] = 2
	expected["3"] = 3
	output := countValues(input)
	for k, v := range output {
		if v != expected[k] {
			t.Errorf("expected %d, got %d", expected[k], v)
		}
	}
}

func TestSortHistogram(t *testing.T) {
	input := make(map[string]int, 3)
	input["4"] = 4
	input["1"] = 1
	input["99"] = 99
	expected := make([]internal.Count[int], 0)
	expected = append(expected, internal.Count[int]{Key: 1, Count: 1})
	expected = append(expected, internal.Count[int]{Key: 4, Count: 4})
	expected = append(expected, internal.Count[int]{Key: 99, Count: 99})
	output := sortTable(input)
	for i, v := range output {
		if v.Count != expected[i].Count {
			t.Errorf("expected %v, got %v", expected[i], v)
		}
	}
}

func TestSolve(t *testing.T) {
	input := internal.ReadPuzzle("../../input/day01_example.txt")
	p1, p2 := Solve(input)
	exp1 := 186276
	exp2 := 193050

	if p1 != exp1 {
		t.Errorf("expected %d, got %d", exp1, p1)
	}
	if p2 != exp2 {
		t.Errorf("expected %d, got %d", exp2, p2)
	}
}
