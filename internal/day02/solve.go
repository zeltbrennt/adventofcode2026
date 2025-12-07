// Package day02
package day02

import (
	"errors"
	"strconv"
	"strings"
)

type Program []int

func (p Program) ExecuteIntcodeAt(index int) error {
	code := p[index]
	verbAddr := p[index+1]
	nounAddr := p[index+2]
	memoryAddr := p[index+3]
	switch code {
	case 1:
		if memoryAddr >= len(p) || nounAddr >= len(p) || verbAddr >= len(p) {
			return errors.New("index out of bounds")
		}
		p[memoryAddr] = p[verbAddr] + p[nounAddr]
		return nil
	case 2:
		if memoryAddr >= len(p) || nounAddr >= len(p) || verbAddr >= len(p) {
			return errors.New("index out of bounds")
		}
		p[memoryAddr] = p[verbAddr] * p[nounAddr]
		return nil
	default:
		return errors.New("unexpecteed opcode")
	}
}

func ToProgram(input string) Program {
	opcode := make([]int, 0)
	for v := range strings.SplitSeq(strings.TrimSpace(input), ",") {
		n, err := strconv.Atoi(v)
		if err != nil {
			panic(err)
		}
		opcode = append(opcode, n)
	}
	return opcode
}

func (p Program) Run() {
	i := 0
	for p[i] != 99 {
		err := p.ExecuteIntcodeAt(i)
		if err != nil {
			break
		}
		i += 4
	}
}

func Solve(input string) (int, int) {
	part1, part2 := 0, 0
	program := ToProgram(input)
	program[1] = 12
	program[2] = 2
	program.Run()
	part1 = program[0]
	for noun := range 100 {
		for verb := range 100 {
			program = ToProgram(input)
			program[1] = noun
			program[2] = verb
			program.Run()
			if program[0] == 19690720 {
				part2 = 100*noun + verb
				goto end
			}
		}
	}
	panic("No solution found, try to increase the search range")
end:
	return part1, part2
}
