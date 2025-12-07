package day02

import (
	"fmt"
	"testing"
)

func TestSolve1(t *testing.T) {
	testCases := []struct {
		program string
		result  int
	}{
		{"1,9,10,3,2,3,11,0,99,30,40,50", 3500},
		{"1,0,0,0,99", 2},
		{"2,3,0,3,99", 6},
		{"2,4,4,5,99,0", 9801},
		{"1,1,1,4,99,5,6,0,99", 30},
	}
	for i, tt := range testCases {
		testName := fmt.Sprintf("Programm %s should result in %d", tt.program, tt.result)
		t.Run(testName, func(t *testing.T) {
			program := ToProgram(tt.program)
			program.Run()
			var check int
			switch i {
			case 2:
				check = 3
			case 3:
				check = 5
			default:
				check = 0
			}
			if program[check] != tt.result {
				t.Errorf("Expected %d, got %d", tt.result, program[check])
			}
		})

	}
}
