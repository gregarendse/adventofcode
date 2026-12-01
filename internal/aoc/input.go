package aoc

import (
	"os"
	"strings"
)

// Read returns the contents of the file at path with surrounding whitespace trimmed.
func Read(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(b)), nil
}

// Lines reads the file at path and splits it into lines, normalising \r\n to \n.
func Lines(path string) ([]string, error) {
	s, err := Read(path)
	if err != nil {
		return nil, err
	}
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.Split(s, "\n"), nil
}
