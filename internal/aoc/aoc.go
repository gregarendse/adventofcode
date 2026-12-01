// Package aoc provides the Solver interface and a test helper shared by
// every Advent of Code day.
package aoc

import (
	"errors"
	"os"
	"testing"
)

// Solver is implemented by each day.
type Solver interface {
	PartOne(input string) (int, error)
	PartTwo(input string) (int, error)
}

// Case describes one input file and its expected answers.
type Case struct {
	Input   string // path relative to the day folder
	PartOne int    // 0 = unknown
	PartTwo int    // 0 = unknown
}

type status int

const (
	statusPass status = iota
	statusFail
	statusSkip
	statusUnknown
)

type outcome struct {
	status status
	got    int
	err    error
}

// evaluate runs part against the file at input and compares with want.
// A missing or empty input file is skipped without calling part.
func evaluate(part func(string) (int, error), input string, want int) outcome {
	info, err := os.Stat(input)
	if errors.Is(err, os.ErrNotExist) || (err == nil && info.Size() == 0) {
		return outcome{status: statusSkip}
	}
	if err != nil {
		return outcome{status: statusFail, err: err}
	}
	content, err := Read(input)
	if err != nil {
		return outcome{status: statusFail, err: err}
	}
	if content == "" {
		return outcome{status: statusSkip}
	}

	got, err := part(input)
	switch {
	case err != nil:
		return outcome{status: statusFail, got: got, err: err}
	case want == 0:
		return outcome{status: statusUnknown, got: got}
	case got != want:
		return outcome{status: statusFail, got: got}
	}
	return outcome{status: statusPass, got: got}
}

// Run executes both parts of s against every case as subtests.
// Missing or empty inputs are skipped; unknown expected values are logged.
func Run(t *testing.T, s Solver, cases []Case) {
	t.Helper()
	for _, c := range cases {
		c := c
		parts := []struct {
			name string
			fn   func(string) (int, error)
			want int
		}{
			{"PartOne", s.PartOne, c.PartOne},
			{"PartTwo", s.PartTwo, c.PartTwo},
		}
		for _, p := range parts {
			t.Run(c.Input+"/"+p.name, func(t *testing.T) {
				t.Helper()
				o := evaluate(p.fn, c.Input, p.want)
				switch o.status {
				case statusSkip:
					t.Skipf("no input: %s", c.Input)
				case statusUnknown:
					t.Logf("answer: %d (no expected value yet)", o.got)
				case statusFail:
					if o.err != nil {
						t.Errorf("error: %v", o.err)
					} else {
						t.Errorf("got %d, want %d", o.got, p.want)
					}
				case statusPass:
					t.Logf("answer: %d", o.got)
				}
			})
		}
	}
}
