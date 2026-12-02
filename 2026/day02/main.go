package main

import (
	_ "embed"
	"fmt"
	"slices"
)

//go:embed input.txt
var input string

var pattern = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

var optimal = map[rune]int{'r': 0, 'o': 5, 'y': 4, 'g': 3, 'b': 2, 'v': 1}

func main() {
	runes := []rune(input)
	fmt.Println("Part one:", distance(runes))
	slices.SortFunc(runes, func(a, b rune) int {
		return optimal[a] - optimal[b]
	})
	fmt.Println("Part two:", distance(runes))
}

func distance(input []rune) int {
	var overall, offset int
	for _, r := range input {
		next := pattern[r]
		if next <= offset {
			overall += len(pattern) - offset
			offset = 0
		}
		overall += next - offset
		offset = next
	}
	return overall
}
