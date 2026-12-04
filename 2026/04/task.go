// Advent of Code 2026 — Day 4: https://adventofcode.com/2026/day/4
package day04

import (
	"errors"
	"fmt"
	"strings"

	"github.com/gregarendse/adventofcode/internal/aoc"
)

type Day struct{}

var _ aoc.Solver = Day{}

func match(instruction, input string) (bool, string) {
	l := min(len(instruction), len(input))
	for i := 0; i < l; i++ {
		if input[i] == '?' {
			continue
		}
		if instruction[i] == '?' {
			instruction = fmt.Sprintf("%s%s%s", instruction[:i], string(input[i]), instruction[i+1:])
			continue
		}
		if input[i] != instruction[i] {
			return false, instruction
		}
	}
	return true, instruction
}

func compare(instruction, input string) bool {
	// log.Printf("compare(%s,%s)", instruction, input)
	workingInstruction := instruction
	for j := 0; j < len(input); j += len(workingInstruction) {
		start := j
		end := min(start+len(workingInstruction), len(input))

		// log.Printf("match(%s,%s)", workingInstruction, input[start:end])
		m, newInstruction := match(workingInstruction, input[start:end])
		if !m {
			return false
		}
		workingInstruction = newInstruction
	}
	return true
}

func findInstruction(input string) string {
	instruction := ""
	for i := 1; i <= len(input); i++ {
		instruction = input[:i]

		if compare(instruction, input) {
			return instruction
		}
	}
	return ""
}

func (Day) PartOne(input string) (int, error) {
	lines, err := aoc.Lines(input)
	if err != nil {
		return 0, err
	}

	instructions := []string{}
	total := 0
	for _, l := range lines {
		l = strings.TrimSpace(l)
		instruction := findInstruction(l)

		if len(instruction) == 0 {
			return 0, errors.New("Unable to find instruction for input: '" + l + "'")
		}

		instructions = append(instructions, instruction)
		total += len(instruction)
	}

	return total, nil
}

func (Day) PartTwo(input string) (int, error) {
	lines, err := aoc.Lines(input)
	if err != nil {
		return 0, err
	}
	barcode := ""
	for _, l := range lines {
		barcode += l
	}

	instruction := findInstruction(barcode)

	if len(instruction) == 0 {
		return 0, errors.New("Unable to find instruction for input: '" + barcode + "'")
	}

	return len(instruction), nil
}
