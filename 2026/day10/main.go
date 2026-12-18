package main

import (
	"container/heap"
	_ "embed"
	"encoding/binary"
	"fmt"
	"math"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

type xy [2]int

func (c xy) Next(dir xy) xy {
	return xy{c[0] + dir[0], c[1] + dir[1]}
}

func (c xy) ManhattanDistance(to xy) int {
	return absint(to[0]-c[0]) + absint(to[1]-c[1])
}

var (
	north = xy{0, 1}
	south = xy{0, -1}
	west  = xy{-1, 0}
	east  = xy{1, 0}

	directions = []xy{north, south, east, west}
)

func absint(i int) int {
	if i < 0 {
		return i * -1
	}
	return i
}

type defaultMaxMap[T comparable] map[T]int

func (d defaultMaxMap[T]) Get(c T) int {
	if v, ok := d[c]; ok {
		return v
	}
	return math.MaxInt
}

type region map[xy]rune

func (r region) GetAll(tile rune) []xy {
	var matching []xy
	for c, t := range r {
		if t == tile {
			matching = append(matching, c)
		}
	}
	return matching
}

type robots []xy

func (r robots) MaxManhattanDistance(to robots) int {
	var longest int
	for i, rb := range r {
		longest = max(longest, rb.ManhattanDistance(to[i]))
	}
	return longest
}

func encode(key robots) string {
	b := make([]byte, 0, len(key)*16)
	for _, p := range key {
		b = binary.LittleEndian.AppendUint64(b, uint64(p[0]))
		b = binary.LittleEndian.AppendUint64(b, uint64(p[1]))
	}
	return string(b)
}

func decode(k string) robots {
	out := make(robots, 0, len(k)/16)
	for i := 0; i < len(k); i += 16 {
		out = append(out, [2]int{
			int(binary.LittleEndian.Uint64([]byte(k[i : i+8]))),
			int(binary.LittleEndian.Uint64([]byte(k[i+8 : i+16]))),
		})
	}
	return out
}

// node is an entry in the NAstar priority queue.
type node struct {
	key string
	g   int
	f   int
}

// pq implements container/heap.Interface ordered by f
type pq []node

func (p pq) Len() int           { return len(p) }
func (p pq) Less(i, j int) bool { return p[i].f < p[j].f }
func (p pq) Swap(i, j int)      { p[i], p[j] = p[j], p[i] }
func (p *pq) Push(x any)        { *p = append(*p, x.(node)) }
func (p *pq) Pop() any {
	old := *p
	n := old[len(old)-1]
	*p = old[:len(old)-1]
	return n
}

func (r region) NAstar(from, to robots) (int, bool) {
	fe := encode(from)

	gScore := defaultMaxMap[string]{
		fe: 0,
	}

	open := &pq{{key: fe, g: 0, f: from.MaxManhattanDistance(to)}}

	for open.Len() != 0 {
		n := heap.Pop(open).(node)
		ce := n.key
		if n.g > gScore.Get(ce) {
			continue
		}
		current := decode(ce)

		if slices.Equal(current, to) {
			return n.g, true
		}

		for _, d := range directions {
			neighbour := make(robots, len(current))
			for i, rb := range current {
				neighbour[i] = rb.Next(d)
				if r[neighbour[i]] == '#' {
					neighbour[i] = rb
				}
			}
			tentativeG := gScore.Get(ce) + 1

			ne := encode(neighbour)
			if tentativeG < gScore.Get(ne) {
				gScore[ne] = tentativeG
				heap.Push(open, node{key: ne, g: tentativeG, f: tentativeG + neighbour.MaxManhattanDistance(to)})
			}
		}
	}

	return 0, false
}

func (r region) Astar(from, to xy) (int, bool) {
	openSet := map[xy]struct{}{from: {}}

	gScore := defaultMaxMap[xy]{
		from: 0,
	}

	fScore := defaultMaxMap[xy]{
		from: gScore[from] + from.ManhattanDistance(from),
	}

	var found bool

	for len(openSet) != 0 {
		lowestScore := int(math.MaxInt)
		var current xy

		for c := range openSet {
			if score := fScore.Get(c); score < lowestScore {
				lowestScore = score
				current = c
			}
		}

		if current == to {
			found = true
		}

		delete(openSet, current)
		for _, d := range directions {
			neighbour := current.Next(d)
			tentativeG := gScore.Get(current)
			if tentativeG != math.MaxInt {
				tentativeG++
			}
			if r[neighbour] == '#' {
				tentativeG = math.MaxInt
			}

			if tentativeG < gScore.Get(neighbour) {
				gScore[neighbour] = tentativeG
				fScore[neighbour] = tentativeG + from.ManhattanDistance(neighbour)
				openSet[neighbour] = struct{}{}
			}
		}
	}

	return gScore[to], found
}

func partTwo(regions []region) int {
	product := 1
	for _, region := range regions {
		shelters := region.GetAll('S')
		var sum int
		sortedShelters := make(robots, len(shelters))
		rbs := region.GetAll('@')
		for i, r := range rbs {
			best := math.MaxInt
			var bestdest xy
			for _, s := range shelters {
				distance, passable := region.Astar(r, s)
				if passable {
					best = min(best, distance)
					if best == distance {
						bestdest = s
					}
				}
			}
			sum += best
			sortedShelters[i] = bestdest
		}
		sum, _ = region.NAstar(rbs, sortedShelters)
		product *= sum
	}
	return product
}

func partOne(regions []region) int {
	product := 1
	for _, region := range regions {
		shelters := region.GetAll('S')
		var sum int
		for _, r := range region.GetAll('@') {
			best := math.MaxInt
			for _, s := range shelters {
				distance, passable := region.Astar(r, s)
				if passable {
					best = min(best, distance)
				}
			}
			sum += best
		}
		product *= sum
	}
	return product
}

func parse(input string) []region {
	var regions []region
	for block := range strings.SplitSeq(input, "\n\n") {
		reg := make(region)
		for y, line := range strings.Split(block, "\n") {
			for x, r := range line {
				reg[xy{x, y}] = r
			}
		}
		regions = append(regions, reg)
	}
	return regions
}

func main() {
	regions := parse(input)
	fmt.Println("Part one:", partOne(regions))
	fmt.Println("Part two:", partTwo(regions))
}
