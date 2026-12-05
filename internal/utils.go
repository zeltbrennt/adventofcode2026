// Package internal
//
// Here are some util-functions
package internal

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func ReadPuzzle(file string) string {
	data, err := os.ReadFile(file)
	if err != nil {
		panic(fmt.Sprintf("Something wrong with the input: %s", err))
	}
	return strings.TrimRight(string(data), "\r\n")
}

func ToIntArray(s []string) ([]int, error) {
	integers := make([]int, 0)
	for _, v := range s {
		if v == "" {
			continue
		}
		v, err := strconv.Atoi(v)
		if err != nil {
			return nil, err
		}
		integers = append(integers, v)
	}
	return integers, nil
}

type Count[T any] struct {
	Key   T
	Count int
}

type Example struct {
	Input  string
	Output int
}
