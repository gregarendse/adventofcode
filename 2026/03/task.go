// Advent of Code 2026 — Day 3: https://adventofcode.com/2026/day/3
package day03

import (
	"fmt"
	"sort"
	"strings"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

type Day struct{}

var _ aoc.Solver = Day{}

func parseMap(input []string) [][]bool {
	inputLength := len(input)
	output := make([][]bool, inputLength)
	for i, l := range input {
		for j, c := range l {
			if c == '#' {
				if output[i] == nil {
					output[i] = make([]bool, inputLength)
				}
				output[i][j] = true
			}
		}
	}
	return output
}

func (Day) PartOne(input string) (int, error) {
	lines, err := aoc.Lines(input)
	if err != nil {
		return 0, err
	}
	parsedMap := parseMap(lines)

	c := 0
	for i, row := range parsedMap {
		for j, start := range row {
			if !start {
				continue
			}
			for n, end := range row[j+1:] {
				if !end {
					continue
				}
				d := n + 1

				if i+d >= len(parsedMap) || j+d >= len(parsedMap[i+d]) {
					continue
				}
				if parsedMap[i+d] != nil && (parsedMap[i+d][j] && parsedMap[i+d][j+d]) {
					c += 1
				}
			}

		}
	}

	return c, nil
}

type Point struct {
	i int
	j int
}

func (p Point) Compare(other Point) int {
	return p.i - other.i
}

type Square struct {
	points []Point
}

func (s Square) String() string {
	var o strings.Builder
	for _, v := range s.points {
		fmt.Fprintf(&o, "%d,%d ", v.i, v.j)
	}
	return o.String()
}

func (s Square) equal(other Square) bool {
	c := 0
	for _, v := range s.points {
		for _, o := range other.points {
			if v.i == o.i && v.j == o.j {
				c += 1
				break
			}
		}
	}
	return c == 4
}

func NewSquare(points []Point) Square {
	return Square{
		points: points,
	}
}

var seen = []Square{}

func hasSeen(square Square) bool {
	sort.Slice(square.points, func(i, j int) bool {
		return square.points[i].i > square.points[j].i
	})

	for _, s := range seen {
		if s.equal(square) {
			return true
		}
	}

	seen = append(seen, square)
	return false
}

func (Day) PartTwo(input string) (int, error) {
	lines, err := aoc.Lines(input)
	if err != nil {
		return 0, err
	}
	parsedMap := parseMap(lines)

	c := 0
	for i, row := range parsedMap[:len(parsedMap)-1] {
		if len(row) == 0 {
			continue
		}
		for j, start := range row[:len(row)-1] {
			if !start {
				continue
			}

			for end_i, end_row := range parsedMap[i:] {
				if len(end_row) == 0 {
					continue
				}
				for end_j, end := range end_row[j:] {
					if !end {
						continue
					}

					d_i := end_i
					d_j := end_j

					i2 := i + d_i
					j2 := j + d_j

					i3 := i + d_j
					j3 := j - d_i

					i4 := i3 + d_i
					j4 := j3 + d_j

					d1 := distance(i, j, i2, j2)
					d2 := distance(i3, j3, i4, j4)
					d3 := distance(i, j, i3, j3)
					d4 := distance(i2, j2, i4, j4)

					if d1 == 0 || d1 != d2 || d1 != d3 || d1 != d4 {
						continue
					}

					if !boundyCheck(parsedMap, i, j) ||
						!boundyCheck(parsedMap, i2, j2) ||
						!boundyCheck(parsedMap, i3, j3) ||
						!boundyCheck(parsedMap, i4, j4) {
						continue
					}

					points := []Point{
						{i: i, j: j},
						{i: i2, j: j2},
						{i: i3, j: j3},
						{i: i4, j: j4},
					}
					square := Square{points: points}
					if hasSeen(square) {
						continue
					}

					if parsedMap[i][j] &&
						parsedMap[i2][j2] &&
						parsedMap[i3][j3] &&
						parsedMap[i4][j4] {
						c += 1
					} else {
					}

				}
			}
		}
	}

	return c, nil
}

func boundyCheck(inputMap [][]bool, i int, j int) bool {
	return i >= 0 && j >= 0 && i < len(inputMap) && j < len(inputMap[i])
}

func distance(i1, j1, i2, j2 int) int {
	id := i2 - i1
	if id < 0 {
		id *= -1
	}
	jd := j2 - j1
	if jd < 0 {
		jd *= -1
	}

	return id + jd
}
