package day01

import (
	"testing"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

func TestDay(t *testing.T) {
	aoc.Run(t, Day{}, []aoc.Case{
		{Input: "sample.txt", PartOne: 186276, PartTwo: 193050},
		{Input: "input.txt", PartOne: 134626765, PartTwo: 220355787},
	})
}
