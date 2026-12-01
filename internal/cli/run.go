// Package cli implements the day scaffolder run by the repo-root main.go.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"
	_ "time/tzdata" // make America/New_York available on any machine
)

const usage = "usage: go run . [-year YYYY] [-day D]"

// baseURL is the AoC site root; a variable so tests can point it at httptest.
var baseURL = defaultBaseURL

// maxDay returns the last puzzle day of the given year (12 days from 2025 on).
func maxDay(year int) int {
	if year >= 2025 {
		return 12
	}
	return 25
}

// targetDate fills year/day (0 = default) from now in America/New_York and validates.
func targetDate(now time.Time, year, day int) (int, int, error) {
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		return 0, 0, err
	}
	et := now.In(loc)
	if year == 0 {
		year = et.Year()
	}
	if day == 0 {
		if et.Month() != time.December {
			return 0, 0, errors.New("not December in America/New_York; pass -day (and -year)")
		}
		day = et.Day()
	}
	if year < 2015 {
		return 0, 0, fmt.Errorf("invalid year %d: must be 2015 or later", year)
	}
	if max := maxDay(year); day < 1 || day > max {
		return 0, 0, fmt.Errorf("invalid day %d: must be between 1 and %d for %d", day, max, year)
	}
	return year, day, nil
}

// findModuleRoot walks up from start to the nearest directory containing go.mod.
func findModuleRoot(start string) (string, error) {
	dir := start
	for {
		if info, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil && !info.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("go.mod not found above %s", start)
		}
		dir = parent
	}
}

// Run scaffolds a day folder and returns the process exit code.
func Run(args []string, now time.Time, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("aoc", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintln(stderr, usage)
		fs.PrintDefaults()
	}
	yearFlag := fs.Int("year", 0, "puzzle year (default: current year in America/New_York)")
	dayFlag := fs.Int("day", 0, "puzzle day (default: current day in America/New_York)")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "unexpected argument %q\n%s\n", fs.Arg(0), usage)
		return 2
	}

	year, day, err := targetDate(now, *yearFlag, *dayFlag)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	root, err := findModuleRoot(cwd)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	dir, err := scaffold(root, year, day)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		rel = dir
	}
	fmt.Fprintf(stdout, "created %s\n", rel)

	inputPath := filepath.Join(dir, "input.txt")
	session, err := sessionToken(root)
	if err != nil {
		fmt.Fprintf(stderr, "warning: could not read .env: %v\n", err)
	}
	if session != "" {
		if info, err := os.Stat(inputPath); err == nil && info.Size() == 0 {
			client := &http.Client{Timeout: 30 * time.Second}
			data, err := fetchInput(client, baseURL, year, day, session)
			if err == nil {
				err = os.WriteFile(inputPath, data, 0o644)
			}
			if err != nil {
				fmt.Fprintf(stderr, "warning: could not download input: %v\n", err)
				fmt.Fprintf(stdout, "paste your input into %s\n", filepath.Join(rel, "input.txt"))
			} else {
				fmt.Fprintf(stdout, "downloaded input to %s\n", filepath.Join(rel, "input.txt"))
			}
		}
	} else {
		fmt.Fprintf(stdout, "AOC_SESSION not set (env or .env); paste your input into %s\n", filepath.Join(rel, "input.txt"))
	}

	fmt.Fprintf(stdout, "next: go test -v ./%s\n", filepath.ToSlash(rel))
	return 0
}
