package day02

import (
	"testing"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

func TestDay(t *testing.T) {
	aoc.Run(t, Day{}, []aoc.Case{
		{Input: "sample.txt", PartOne: 16, PartTwo: 0},
		{Input: "sample_2.txt", PartOne: 11, PartTwo: 0},
		{Input: "sample_3.txt", PartOne: 30, PartTwo: 0},
		{Input: "sample_4.txt", PartOne: 35, PartTwo: 0},
		{Input: "sample_5.txt", PartOne: 0, PartTwo: 32},
		{Input: "sample_6.txt", PartOne: 0, PartTwo: 33},
		{Input: "sample_7.txt", PartOne: 0, PartTwo: 55},
		{Input: "sample_8.txt", PartOne: 0, PartTwo: 103},
		{Input: "input.txt", PartOne: 3585, PartTwo: 5977},
	})
}
