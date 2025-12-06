// package internal
//
// Here are some util-functions
package internal

import "os"

func ReadPuzzle(file string) string {
	data, err := os.ReadFile(file)
	if err != nil {
		panic("Something wrong with the input")
	}
	return string(data)
}
