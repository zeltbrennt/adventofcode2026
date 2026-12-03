package day03

import (
	"fmt"
	"strings"
	"testing"
)

type example struct {
	input  string
	output int
}

func TestPart1(t *testing.T) {
	examples := []example{
		{`
#...#
.....
.....
.....
#...#
`, 1},
		{`
.#..#
.....
.....
.#..#
.....
`, 1},
		{`
.....
.....
.##..
.##..
.....
`, 1},
		{`
#.###
.##.#
##.##
.#.#.
.##.#
`, 1},
		{`
#..#
.##.
.##.
#..#
`, 2},
		{`
#...#
.....
..#.#
.....
#.#.#
`, 2},
		{`
#...#..
.......
..#...#
.......
#...#..
.......
..#...#
`, 2},
		{`
.##..
.##.#
.....
#.##.
..##.
`, 2},
		{`
#.#.#
.....
#.#.#
.....
#.#.#
`, 5},
		{`
#####
#####
#####
#####
#####
`, 30},
	}
	for i, example := range examples {
		t.Run(fmt.Sprintf("example %02d/10", i), func(tt *testing.T) {
			p1 := part1(strings.Trim(example.input, "\r\n"))
			if p1 != example.output {
				t.Errorf("expected %02d, got %d", example.output, p1)
			}
		})
	}
}
