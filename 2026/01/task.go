package day01

import (
	"log"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

// Day solves 2026 day 1.
type Day struct{}

var _ aoc.Solver = Day{}

func (Day) PartTwo(input string) (int, error) {
	counts, err := parseFile(input)
	if err != nil {
		return 0, err
	}

	values := make([]int, 0, len(counts))
	for _, v := range counts {
		values = append(values, v)
	}

	sort.Ints(values)
	topIds := make([]int, 0, 3)

	newVar := values[:3]

	for id, v := range counts {
		if slices.Contains(newVar, v) {
			topIds = append(topIds, id)
		}
	}

	value := 1
	for _, id := range topIds {
		value *= id
	}

	return value, nil
}

func (Day) PartOne(input string) (int, error) {
	counts, err := parseFile(input)
	if err != nil {
		return 0, err
	}

	values := make([]int, 0, len(counts))
	for _, v := range counts {
		values = append(values, v)
	}

	sort.Ints(values)
	topIds := make([]int, 0, 3)

	newVar := values[len(values)-3:]

	for id, v := range counts {
		if slices.Contains(newVar, v) {
			topIds = append(topIds, id)
		}
	}

	value := 1
	for _, id := range topIds {
		value *= id
	}

	return value, nil
}

func parseFile(input string) (map[int]int, error) {
	file, err := os.ReadFile(input)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(file), "\n")

	counts := map[int]int{}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}

		id, err := strconv.Atoi(line)
		if err != nil {
			log.Printf("Failed to convert to int: %q", id)
			return nil, err
		}

		counts[id] += 1

	}
	return counts, nil
}
