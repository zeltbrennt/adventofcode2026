// Package day01
package day01

import (
	"slices"
	"strings"

	"aoc26/internal"
)

func Solve(input string) (int, int) {
	part1, part2 := 0, 0
	puzzle := strings.Split(strings.TrimSuffix(input, "\n"), "\n")

	counts := countValues(puzzle)
	sorted := sortTable(counts)
	top3, err := internal.ToIntArray([]string{sorted[len(sorted)-1].Key, sorted[len(sorted)-2].Key, sorted[len(sorted)-3].Key})
	if err != nil {
		panic(err)
	}
	bottom3, err := internal.ToIntArray([]string{sorted[0].Key, sorted[1].Key, sorted[2].Key})
	if err != nil {
		panic(err)
	}
	part1 = top3[0] * top3[1] * top3[2]
	part2 = bottom3[0] * bottom3[1] * bottom3[2]

	return part1, part2
}

func countValues(values []string) map[string]int {
	table := make(map[string]int)
	for _, v := range values {
		table[v] = table[v] + 1
	}
	return table
}

func sortTable(table map[string]int) []internal.Count[string] {
	keys := make([]internal.Count[string], 0, len(table))
	for key, value := range table {
		keys = append(keys, internal.Count[string]{Key: key, Count: value})
	}
	slices.SortFunc(keys, func(a, b internal.Count[string]) int {
		return a.Count - b.Count
	})
	return keys
}
