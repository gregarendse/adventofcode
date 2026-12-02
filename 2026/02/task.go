// Advent of Code 2026 — Day 2: https://adventofcode.com/2026/day/2
package day02

import (
	"errors"
	"slices"
	"strings"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

type Day struct{}

var _ aoc.Solver = Day{}

// red (r), orange (o), yellow (y), green (g), blue (b), and violet (v).
type Waypoint int

const (
	WaypointRed = iota
	WaypointOrage
	WaypointYellow
	WaypointGreen
	WaypointBlue
	WaypointViolet
)

var WaypointValue = map[Waypoint]string{
	WaypointRed:    "r",
	WaypointOrage:  "o",
	WaypointYellow: "y",
	WaypointGreen:  "g",
	WaypointBlue:   "b",
	WaypointViolet: "v",
}

func NewWaypoint(waypointValue rune) (Waypoint, error) {
	switch waypointValue {
	case 'r':
		return WaypointRed, nil
	case 'o':
		return WaypointOrage, nil
	case 'y':
		return WaypointYellow, nil
	case 'g':
		return WaypointGreen, nil
	case 'b':
		return WaypointBlue, nil
	case 'v':
		return WaypointViolet, nil
	default:
		return 0, errors.New("Unsupported input: " + string(waypointValue))
	}
}

func parseInput(input string) ([]Waypoint, error) {
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)

	output := make([]Waypoint, 0, len(input))
	for _, v := range input {
		waypoint, err := NewWaypoint(v)
		if err != nil {
			return nil, err
		}
		output = append(output, waypoint)
	}
	return output, nil
}

func (Day) PartOne(input string) (int, error) {
	lines, err := aoc.Lines(input)
	if err != nil {
		return 0, err
	}

	instructions, err := parseInput(lines[0])
	if err != nil {
		return 0, err
	}

	// Assume starting at position Red (0)
	position := 0
	for _, instuction := range instructions {
		relativePosition := position % 6
		distance := int(instuction) - relativePosition
		if distance <= 0 {
			distance += 6
		}
		position += distance
	}

	return position, nil
}

func (Day) PartTwo(input string) (int, error) {
	lines, err := aoc.Lines(input)
	if err != nil {
		return 0, err
	}

	instructions, err := parseInput(lines[0])
	if err != nil {
		return 0, err
	}

	slices.SortFunc(instructions, func(a, b Waypoint) int {
		if a == WaypointRed {
			a = 6
		}
		if b == WaypointRed {
			b = 6
		}
		return int(b) - int(a)
	})

	// Assume starting at position Red (0)
	position := 0
	for _, instuction := range instructions {
		relativePosition := position % 6
		distance := int(instuction) - relativePosition
		if distance <= 0 {
			distance += 6
		}
		position += distance
	}

	return position, nil
}
