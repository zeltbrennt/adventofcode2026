package day02

import (
	"testing"
)

type example struct {
	program string
	steps   int
}

func TestPart1(t *testing.T) {
	part1 := []example{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	}
	for _, tt := range part1 {
		t.Run(tt.program, func(t *testing.T) {
			p1, _ := Solve(tt.program)
			if p1 != tt.steps {
				t.Errorf("expected %d, got %d", tt.steps, p1)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	part2 := []example{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	}
	for _, tt := range part2 {
		t.Run(tt.program, func(t *testing.T) {
			_, p2 := Solve(tt.program)
			if p2 != tt.steps {
				t.Errorf("expected %d, got %d", tt.steps, p2)
			}
		})
	}
}
