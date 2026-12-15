package main

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPartOne(t *testing.T) {
	var buttons []button
	for txt := range strings.FieldsSeq("[9] [*9] [/2] [1->9] [oct] [bksp]") {
		buttons = append(buttons, parse(txt))
	}
	assert.Equal(t, 4268, partOne(buttons))
}

func TestSimulate(t *testing.T) {
	var buttons []button
	for txt := range strings.FieldsSeq("[9] [*9] [/2] [1->9] [oct] [bksp]") {
		buttons = append(buttons, parse(txt))
	}
	for _, tt := range []struct {
		presses []button
		expect  int
	}{
		{
			presses: nil,
			expect:  0,
		},
		{
			presses: []button{buttons[0], buttons[4], buttons[5]},
			expect:  1,
		},
		{
			expect:  2,
			presses: []button{buttons[0], buttons[2], buttons[2]},
		},
		{
			expect:  4,
			presses: []button{buttons[0], buttons[2]},
		},
		{
			expect:  5,
			presses: []button{buttons[0], buttons[4], buttons[2]},
		},
		{
			expect:  8,
			presses: []button{buttons[0], buttons[1], buttons[5]},
		},
		{
			expect:  9,
			presses: []button{buttons[0]},
		},
		{
			expect:  11,
			presses: []button{buttons[0], buttons[4]},
		},
		{
			expect:  13,
			presses: []button{buttons[0], buttons[4], buttons[4]},
		},
		{
			expect:  36,
			presses: []button{buttons[0], buttons[2], buttons[1]},
		},
		{
			expect:  40,
			presses: []button{buttons[0], buttons[1], buttons[2]},
		},
		{
			expect:  49,
			presses: []button{buttons[0], buttons[0], buttons[2]},
		},
		{
			expect:  81,
			presses: []button{buttons[0], buttons[1]},
		},
		{
			expect:  89,
			presses: []button{buttons[0], buttons[1], buttons[3]},
		},
		{
			expect:  99,
			presses: []button{buttons[0], buttons[0]},
		},
		{
			expect:  119,
			presses: []button{buttons[0], buttons[4], buttons[0]},
		},
		{
			expect:  121,
			presses: []button{buttons[0], buttons[1], buttons[4]},
		},
		{
			expect:  143,
			presses: []button{buttons[0], buttons[0], buttons[4]},
		},
		{
			expect:  729,
			presses: []button{buttons[0], buttons[1], buttons[1]},
		},
		{
			expect:  819,
			presses: []button{buttons[0], buttons[1], buttons[0]},
		},
		{
			expect:  891,
			presses: []button{buttons[0], buttons[0], buttons[1]},
		},
		{
			expect:  999,
			presses: []button{buttons[0], buttons[0], buttons[0]},
		},
	} {
		assert.Equal(t, tt.expect, simulate(tt.presses))
	}
}
