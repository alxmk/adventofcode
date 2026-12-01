package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type count struct {
	id    string
	count int
}

func main() {
	lines := strings.Split(input, "\n")
	slices.Sort(lines)
	reverse := make([]string, len(lines))
	copy(reverse, lines)
	slices.Reverse(lines)
	var counts []count
	done := make(map[string]struct{})
	for _, line := range lines {
		if _, ok := done[line]; ok {
			continue
		}
		counts = append(counts, count{id: line, count: len(lines) - slices.Index(reverse, line) - slices.Index(lines, line)})
		done[line] = struct{}{}
	}
	slices.SortFunc(counts, func(a, b count) int {
		return b.count - a.count
	})
	parts := [2]int{1, 1}
	for i := range 3 {
		v, _ := strconv.Atoi(counts[i].id)
		parts[0] *= v
		v, _ = strconv.Atoi(counts[len(counts)-1-i].id)
		parts[1] *= v
	}
	fmt.Println("Part one:", parts[0])
	fmt.Println("Part two:", parts[1])
}
