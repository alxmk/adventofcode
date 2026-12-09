package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGeneratorPassword(t *testing.T) {
	input := `Seed: abcde
Password start: 60
Password length: 8`
	assert.Equal(t, "dceacbed", parse(input).Password(0))
}
