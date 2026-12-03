package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type xy [2]int

// square is defined by the 4 corners starting top left and proceeding clockwise
type square [4]xy

// findsquares based on the following points starting from a:
// a...b
// .....
// .....
// .....
// d...c
func findsquares(grid map[xy]bool, allowRotations bool) map[square]struct{} {
	squares := make(map[square]struct{})
	// Iterate through potential "a"s
	for a := range grid {
		// Find the options for "b"s
		for b := range grid {
			// Skip everything that's not to the right or above the corner
			if b[0] <= a[0] || b[1] < a[1] {
				continue
			}
			// If we disallow rotations skip everything that's not on the same y-axis
			if !allowRotations && b[1] != a[1] {
				continue
			}
			// Find where c and d would be based on the vector delta between a and b
			delta := xy{b[0] - a[0], b[1] - a[1]}
			c := xy{b[0] - delta[1], b[1] + delta[0]}
			d := xy{a[0] - delta[1], a[1] + delta[0]}
			// If they both exist we have a square
			if grid[c] && grid[d] {
				squares[square{a, b, c, d}] = struct{}{}
			}
		}
	}
	return squares
}

func main() {
	grid := make(map[xy]bool)
	for y, row := range strings.Split(input, "\n") {
		for x, r := range row {
			if r == '#' {
				grid[xy{x, y}] = true
			}
		}
	}
	fmt.Println("Part one:", len(findsquares(grid, false)))
	fmt.Println("Part two:", len(findsquares(grid, true)))
}
