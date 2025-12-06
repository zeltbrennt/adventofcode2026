package day01

import (
	"fmt"
	"testing"
)

func TestPart1(t *testing.T) {
	testCases := []struct {
		mass, fuel int
	}{
		{12, 2},
		{14, 2},
		{1969, 654},
		{100756, 33583},
	}
	for _, tt := range testCases {
		testname := fmt.Sprintf("Mass of %d should need %d fuel", tt.mass, tt.fuel)

		t.Run(testname, func(t *testing.T) {
			test := CalcFuel(tt.mass)
			expected := tt.fuel
			if test != expected {
				t.Errorf("expected %d got %d", expected, test)
			}
		})
	}
}

func TestPart2(t *testing.T) {
	testCases := []struct {
		mass, fuel int
	}{
		{14, 2},
		{1969, 699},
		{100756, 50346},
	}
	for _, tt := range testCases {
		testname := fmt.Sprintf("Mass of %d should need %d fuel", tt.mass, tt.fuel)

		t.Run(testname, func(t *testing.T) {
			test := CalcFuel(tt.mass)
			expected := tt.fuel
			if test != expected {
				t.Errorf("expected %d got %d", expected, test)
			}
		})
	}
}
