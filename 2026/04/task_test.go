package day04

import (
	"testing"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

func TestDay(t *testing.T) {
	aoc.Run(t, Day{}, []aoc.Case{
		{Input: "sample.txt", PartOne: 16, PartTwo: 0},
		{Input: "sample_2.txt", PartOne: 0, PartTwo: 16},
		{Input: "input.txt", PartOne: 8041, PartTwo: 1601},
	})
}
