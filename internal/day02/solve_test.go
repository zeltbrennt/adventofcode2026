package day02

import (
	"testing"
)

var examples = []struct {
	program string
	steps   int
}{
	{"obbvb", 16},
	{"roygbv", 11},
	{"vbgyor", 30},
	{"vvvvvv", 35},
}

func TestPart1(t *testing.T) {
	for _, tt := range examples {
		t.Run(tt.program, func(t *testing.T) {
			p1, _ := Solve(tt.program)
			if p1 != tt.steps {
				t.Errorf("expected %d, got %d", tt.steps, p1)
			}
		})
	}
}
