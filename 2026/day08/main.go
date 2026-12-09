package main

import (
	_ "embed"
	"fmt"
	"math"
	"strings"
)

//go:embed input.txt
var input string

type generator struct {
	seed          string
	start, length int
}

func parse(input string) generator {
	var g generator
	fmt.Sscanf(input, "Seed: %s\nPassword start: %d\nPassword length: %d", &g.seed, &g.start, &g.length)
	return g
}

// Step  1 2 3 4 5 6 7 8 9 0 1
// seedP 0 2 4 2 4 2 0 3 1 0 2
//         1 3 0 1 3 2 4 4 2 4
//           2 4 2 4 2 0 3 1 0
//             3 0 1 3 2 4 4 2
//               4 2 4 2 0 3 1
//                 0 1 3 2 4 4
//                   2 4 2 0 3
//                     1 3 2 4
//                       4 2 0
//                         3 2
//                           2
// Step  1 2 3 4 5 6
// absP  0 2 4 6 810
//         1 3 5 7 9
//           2 4 6 8
//             3 5 7
//               4 6
//                 5
// absP = 2 * (step-1) - r (where r is the 0 indexed row number, i.e. the offset within that step)
// r = absP - minP

// From sum of integers a(a+1)/2
// a = s-1 (because s is 1 indexed)
// l is the seed length
// minP = l + (s-1)s/2
// minP - l = s(s-1)/2
// 2(minP - l) = s^2 - s
// s^2 - s - 2(minP - l) = 0

// Quadratic formula
// s = (1 + sqrt(1 + 8(minP - L)))/2

// maxP is just the next minP (i.e. a(a+1)/2, a = s) minus 1
// maxP = l + s(s+1)/2 - 1

func minP(s, l int) int {
	return l + ((s+1)*s)/2
}

func (g generator) Character(p int) byte {
	// If we're inside the seed it's easy
	if p < len(g.seed) {
		return g.seed[p]
	}

	// Otherwise figure out the which step we're in
	// and the offset within that step

	// Calculate which step we're in using the quadratic
	// formula we derived above
	s := int((1 + math.Sqrt(float64(1+8*(p-len(g.seed))))) / 2)

	// Check off by one boundaries because we're in large int sqrt error
	// territory for part 2. We have to loop to recalculate min/maxP after
	// s is corrected.
	var minp, maxp int
	for {
		minp = minP(s-1, len(g.seed))
		maxp = minP(s, len(g.seed)) - 1
		if p < minp {
			s--
			continue
		}
		if p > maxp {
			s++
			continue
		}
		break
	}
	// Recurse with the previous step's p
	return g.Character(2*(s-1) - (p - minp))
}

func (g generator) Password(offset int) string {
	var b strings.Builder
	for i := offset + g.start - 1; i < offset+g.length+g.start-1; i++ {
		b.WriteByte(g.Character(i))
	}
	return b.String()
}

func main() {
	fmt.Println("Part one:", parse(input).Password(0))
	fmt.Println("Part two:", parse(input).Password(100000000000000))
}
