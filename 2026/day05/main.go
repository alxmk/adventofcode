package main

import (
	_ "embed"
	"fmt"
	"iter"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

type button interface {
	Push(in int) (out int)
}

func limit(n, next, limit int) int {
	if next > limit {
		return n
	}
	return next
}

type num int

func (n num) Push(in int) (out int) {
	return limit(in, in*10+int(n), 9999)
}

type mul int

func (n mul) Push(in int) (out int) {
	return limit(in, in*int(n), 9999)
}

type div int

func (n div) Push(in int) (out int) {
	return in / int(n)
}

type oct struct{}

func (oct) Push(in int) (out int) {
	idx := 1
	for in != 0 {
		remainder := in % 8
		out += remainder * idx
		in /= 8
		idx *= 10
	}
	return limit(in, out, 9999)
}

type bksp struct{}

func (bksp) Push(in int) (out int) {
	return in / 10
}

type replace struct {
	old, new byte
}

func (r replace) Push(in int) (out int) {
	v, _ := strconv.Atoi(strings.ReplaceAll(strconv.Itoa(in), string(r.old), string(r.new)))
	return v
}

func parse(in string) button {
	switch in[1] {
	case '*':
		return mul(in[2] - '0')
	case '/':
		return div(in[2] - '0')
	case 'o':
		return oct{}
	case 'b':
		return bksp{}
	default:
		switch in[2] {
		case '-':
			return replace{old: in[1], new: in[4]}
		}
	}
	return num(in[1] - '0')
}

func simulate(presses []button) int {
	in := 0
	for _, press := range presses {
		in = press.Push(in)
	}
	return in
}

func permutations(options []button, k int) iter.Seq[[]button] {
	return func(yield func([]button) bool) {
		if k <= 0 || len(options) == 0 {
			return
		}

		current := make([]button, k)
		var backtrack func(depth int) bool
		backtrack = func(depth int) bool {
			if depth == k {
				comb := make([]button, k)
				copy(comb, current)
				return yield(comb)
			}

			for _, opt := range options {
				current[depth] = opt
				if !backtrack(depth + 1) {
					return false
				}
			}
			return true
		}

		backtrack(0)
	}
}

func partOne(buttons []button) int {
	possibilities := map[int]struct{}{0: {}}
	for i := range 3 {
		for perm := range permutations(buttons, i+1) {
			possibilities[simulate(perm)] = struct{}{}
		}
	}
	return sum(possibilities)
}

func simulateEndless(value int, buttons []button, possibilities map[int]struct{}) {
	for _, b := range buttons {
		out := b.Push(value)
		if _, ok := possibilities[out]; ok || out > 9999 {
			continue
		}
		possibilities[out] = struct{}{}
		simulateEndless(out, buttons, possibilities)
	}
}

func partTwo(buttons []button) int {
	possibilities := map[int]struct{}{0: {}}
	simulateEndless(0, buttons, possibilities)
	return sum(possibilities)
}

func sum(possibilities map[int]struct{}) int {
	var sum int
	for possibility := range possibilities {
		sum += possibility
	}
	return sum
}

func main() {
	var buttons []button
	for txt := range strings.FieldsSeq(input) {
		buttons = append(buttons, parse(txt))
	}
	fmt.Println("Part one:", partOne(buttons))
	fmt.Println("Part two:", partTwo(buttons))
}
