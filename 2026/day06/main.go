package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

type light struct {
	connections []string
}

func (l light) corner(visited map[string]struct{}) bool {
	var count int
	for _, c := range l.connections {
		if _, ok := visited[c]; !ok {
			count++
		}
	}
	return count == 2
}

func (l light) edge(visited map[string]struct{}) bool {
	var count int
	for _, c := range l.connections {
		if _, ok := visited[c]; !ok {
			count++
		}
	}
	return count == 3
}

func parse(input string) map[string]*light {
	grid := make(map[string]*light)
	for line := range strings.SplitSeq(input, "\n") {
		parts := strings.SplitN(line, "-", 2)
		src := parts[0]
		if _, ok := grid[src]; !ok {
			grid[src] = &light{}
		}
		for dst := range strings.SplitSeq(parts[1], ",") {
			if _, ok := grid[dst]; !ok {
				grid[dst] = &light{}
			}
			grid[src].connections = append(grid[src].connections, dst)
			grid[dst].connections = append(grid[dst].connections, src)
		}
	}
	return grid
}

func partOne(grid map[string]*light) string {
	visited := make(map[string]struct{})
	for len(grid) > len(visited)+1 {
		edge := make(map[string]struct{})
		var corners []string
		for n, l := range grid {
			if l.edge(visited) {
				edge[n] = struct{}{}
			}
			if l.corner(visited) {
				corners = append(corners, n)
			}
		}
		for e := range edge {
			visited[e] = struct{}{}
		}
		for _, c := range corners {
			visited[c] = struct{}{}
		}
	}
	for n := range grid {
		if _, ok := visited[n]; !ok {
			return n
		}
	}
	return ""
}

type xy [2]int

func (x xy) String() string {
	return fmt.Sprintf("%d,%d", x[0], x[1])
}

var (
	orientation = [3]xy{
		{47, 30},
		{29, 59},
		{56, 35},
	}
)

//     | a b tx |
// M = | c d ty |
//     | 0 0 1  |
//
// Such that for point n at un,vn which is mapped by xn,yn:
// | un |   | a b tx || xn |
// | vn | = | c d ty || yn |
// | 1  |   | 0 0 1  || 1  |
//
// Therefore
//
// | u1 u2 u3 |   | a b tx || x1 x2 x3 |
// | v1 v2 v3 | = | c d ty || y1 y2 y3 |
// | 1  1  1  |   | 0 0 1  || 1  1  1  |
//
// Therefore
//
//     | u1 u2 u3 || x1 x2 x3 |^-1
// M = | v1 v2 v3 || y1 y2 y3 |
//     | 1  1  1  || 1  1  1  |
//
// via Cramer's rule
// D = x1(y2-y3) + x2(y3-y1) + x3(y1-y2)
// a = (u1(y2-y3) + u2(y3-y1) + u3(y1-y2)) / D
// b = (u1(x3-x2) + u2(x1-x3) + u3(x2-x1)) / D
// tx = (u1(x2y3-x3y2) + u2(x3y1-x1y3) + u3(x1y2-x2y1)) / D
// c = (v1(y2-y3) + v2(y3-y1) + v3(y1-y2)) / D
// d = (v1(x3-x2) + v2(x1-x3) + v3(x2-x1)) / D
// ty = (v1(x2y3-x3y2) + v2(x3y1-x1y3) + v3(x1y2-x2y1)) / D
//
// and then to find 2026
// u2026 = ax2026 + by2026 + tx
// v2026 = cx2026 + dy2026 + ty

func translate(p [3]xy, p2026 xy) xy {
	// M maps our BFS coordinates (p) onto the real orientation coordinates,
	// so the BFS coordinates are the inputs (x,y) and orientation the outputs (u,v)
	u1, u2, u3, v1, v2, v3 := orientation[0][0], orientation[1][0],
		orientation[2][0], orientation[0][1], orientation[1][1], orientation[2][1]
	x1, x2, x3, y1, y2, y3 := p[0][0], p[1][0], p[2][0],
		p[0][1], p[1][1], p[2][1]

	D := x1*(y2-y3) + x2*(y3-y1) + x3*(y1-y2)
	a := (u1*(y2-y3) + u2*(y3-y1) + u3*(y1-y2)) / D
	b := (u1*(x3-x2) + u2*(x1-x3) + u3*(x2-x1)) / D
	tx := (u1*(x2*y3-x3*y2) + u2*(x3*y1-x1*y3) + u3*(x1*y2-x2*y1)) / D

	c := (v1*(y2-y3) + v2*(y3-y1) + v3*(y1-y2)) / D
	d := (v1*(x3-x2) + v2*(x1-x3) + v3*(x2-x1)) / D
	ty := (v1*(x2*y3-x3*y2) + v2*(x3*y1-x1*y3) + v3*(x1*y2-x2*y1)) / D

	return xy{a*p2026[0] + b*p2026[1] + tx, c*p2026[0] + d*p2026[1] + ty}
}

func partTwo(grid map[string]*light) string {
	cartesian := make(map[string]xy)
	edge := make(map[string]struct{})
	for n, l := range grid {
		if l.corner(nil) {
			// Pick a corner as our datum origin
			cartesian[n] = xy{0, 0}
			// Arbitrarily decide 0,1 and 1,0
			cartesian[l.connections[0]] = xy{0, 1}
			cartesian[l.connections[1]] = xy{1, 0}
			edge[l.connections[0]] = struct{}{}
			edge[l.connections[1]] = struct{}{}
			break
		}
	}

	for len(cartesian) < len(grid) {
		next := make(map[string]struct{})
		for e := range edge {
			for _, c := range grid[e].connections {
				if _, ok := cartesian[c]; ok {
					continue
				}
				if _, ok := next[c]; ok {
					continue
				}
				next[c] = struct{}{}
			}
		}
		for n := range next {
			var pn xy
			for _, c := range grid[n].connections {
				if pc, ok := cartesian[c]; ok {
					pn[0], pn[1] = max(pn[0], pc[0]), max(pn[1], pc[1])
				}
			}
			if pn[0] == 0 {
				pn[1]++
			}
			if pn[1] == 0 {
				pn[0]++
			}
			cartesian[n] = pn
		}
		edge = next
	}
	var p [3]xy
	var p2026 xy
	for n, pn := range cartesian {
		switch n {
		case "1":
			p[0] = pn
		case "2":
			p[1] = pn
		case "3":
			p[2] = pn
		case "2026":
			p2026 = pn
		}
	}
	return translate(p, p2026).String()
}

func main() {
	grid := parse(input)
	fmt.Println("Part one:", partOne(grid))
	fmt.Println("Part two:", partTwo(grid))
}
