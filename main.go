// Command adventofcode scaffolds a new Advent of Code day: go run . [-year Y] [-day D]
package main

import (
	"os"
	"time"

	"github.com/gregarendse/adventofcode/internal/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], time.Now(), os.Stdout, os.Stderr))
}
