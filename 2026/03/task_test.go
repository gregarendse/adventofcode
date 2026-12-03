package day03

import (
	"testing"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

func TestDay(t *testing.T) {
	aoc.Run(t, Day{}, []aoc.Case{
		{Input: "sample.txt", PartOne: 1, PartTwo: 1},
		{Input: "sample_2.txt", PartOne: 1, PartTwo: 0},
		{Input: "sample_3.txt", PartOne: 1, PartTwo: 0},
		{Input: "sample_4.txt", PartOne: 1, PartTwo: 0},
		{Input: "sample_5.txt", PartOne: 2, PartTwo: 0},
		{Input: "sample_6.txt", PartOne: 2, PartTwo: 0},
		{Input: "sample_7.txt", PartOne: 2, PartTwo: 0},
		{Input: "sample_8.txt", PartOne: 2, PartTwo: 0},
		{Input: "sample_9.txt", PartOne: 5, PartTwo: 0},
		{Input: "sample_10.txt", PartOne: 30, PartTwo: 0},
		{Input: "sample_11.txt", PartOne: 0, PartTwo: 1},
		{Input: "sample_12.txt", PartOne: 0, PartTwo: 1},
		{Input: "sample_13.txt", PartOne: 0, PartTwo: 1},
		{Input: "sample_14.txt", PartOne: 0, PartTwo: 6},
		{Input: "sample_15.txt", PartOne: 0, PartTwo: 6},
		{Input: "sample_16.txt", PartOne: 0, PartTwo: 5},
		{Input: "sample_17.txt", PartOne: 0, PartTwo: 196},
		{Input: "input.txt", PartOne: 312, PartTwo: 1417},
	})
}
