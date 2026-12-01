package aoc

import (
	"errors"
	"path/filepath"
	"testing"
)

func TestEvaluate(t *testing.T) {
	ok := func(string) (int, error) { return 42, nil }
	boom := func(string) (int, error) { return 0, errors.New("boom") }
	never := func(string) (int, error) { panic("solver must not be called") }

	missing := filepath.Join(t.TempDir(), "missing.txt")

	tests := []struct {
		name    string
		part    func(string) (int, error)
		input   string
		want    int
		status  status
		got     int
		wantErr bool
	}{
		{"pass", ok, writeFile(t, "data\n"), 42, statusPass, 42, false},
		{"fail mismatch", ok, writeFile(t, "data\n"), 41, statusFail, 42, false},
		{"unknown", ok, writeFile(t, "data\n"), 0, statusUnknown, 42, false},
		{"solver error", boom, writeFile(t, "data\n"), 0, statusFail, 0, true},
		{"missing file", never, missing, 42, statusSkip, 0, false},
		{"empty file", never, writeFile(t, ""), 42, statusSkip, 0, false},
		{"newline only", never, writeFile(t, "\n"), 42, statusSkip, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := evaluate(tt.part, tt.input, tt.want)
			if o.status != tt.status {
				t.Errorf("status = %v, want %v", o.status, tt.status)
			}
			if o.got != tt.got {
				t.Errorf("got = %d, want %d", o.got, tt.got)
			}
			if (o.err != nil) != tt.wantErr {
				t.Errorf("err = %v, wantErr %v", o.err, tt.wantErr)
			}
		})
	}
}

type stub struct{}

func (stub) PartOne(string) (int, error) { return 1, nil }
func (stub) PartTwo(string) (int, error) { return 2, nil }

func TestRunSmoke(t *testing.T) {
	f := writeFile(t, "data\n")
	Run(t, stub{}, []Case{{Input: f, PartOne: 1, PartTwo: 2}})
}
