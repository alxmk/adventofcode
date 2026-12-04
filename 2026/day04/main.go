package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func valid(period int, target string) bool {
	for i := range period {
		specific := byte('?')
		for j := i; j < len(target); j += period {
			c := target[j]
			switch c {
			case '?', specific:
				continue
			default:
				if specific != '?' && specific != c {
					return false
				}
				specific = c
			}
		}
	}
	return true
}

func period(target string) int {
	limit := len(target)
	for period := 1; period <= limit; period++ {
		if valid(period, target) {
			return period
		}
	}
	return limit
}

func main() {
	var partOne int
	for line := range strings.SplitSeq(input, "\n") {
		partOne += period(line)
	}
	fmt.Println("Part one:", partOne)
	fmt.Println("Part two:", period(strings.ReplaceAll(input, "\n", "")))
}
