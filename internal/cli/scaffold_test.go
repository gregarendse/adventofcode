package cli

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDayDir(t *testing.T) {
	got := dayDir("/r", 2026, 2)
	want := filepath.Join("/r", "2026", "02")
	if got != want {
		t.Fatalf("dayDir = %q, want %q", got, want)
	}
}

func TestScaffoldCreatesFiles(t *testing.T) {
	tmp := t.TempDir()
	dir, err := scaffold(tmp, 2026, 2)
	if err != nil {
		t.Fatal(err)
	}
	if dir != dayDir(tmp, 2026, 2) {
		t.Fatalf("dir = %q", dir)
	}

	for _, name := range []string{"sample.txt", "input.txt"} {
		fi, err := os.Stat(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if fi.Size() != 0 {
			t.Errorf("%s size = %d, want 0", name, fi.Size())
		}
	}

	task := readFile(t, filepath.Join(dir, "task.go"))
	if _, err := format.Source([]byte(task)); err != nil {
		t.Errorf("task.go does not format: %v", err)
	}
	for _, want := range []string{"package day02", "var _ aoc.Solver = Day{}"} {
		if !strings.Contains(task, want) {
			t.Errorf("task.go missing %q", want)
		}
	}

	test := readFile(t, filepath.Join(dir, "task_test.go"))
	if _, err := format.Source([]byte(test)); err != nil {
		t.Errorf("task_test.go does not format: %v", err)
	}
	if !strings.Contains(test, "aoc.Run(t, Day{}") {
		t.Errorf("task_test.go missing aoc.Run call")
	}
}

func TestScaffoldRefusesExistingGoFiles(t *testing.T) {
	tmp := t.TempDir()
	dir := dayDir(tmp, 2026, 2)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "HoofIt.go"), []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	_, err := scaffold(tmp, 2026, 2)
	if err == nil {
		t.Fatal("expected error")
	}
	if !strings.Contains(err.Error(), dir) {
		t.Errorf("error %q does not mention %q", err, dir)
	}
	if _, err := os.Stat(filepath.Join(dir, "task.go")); !os.IsNotExist(err) {
		t.Errorf("task.go should not exist, stat err = %v", err)
	}
}

func TestScaffoldKeepsExistingInput(t *testing.T) {
	tmp := t.TempDir()
	dir := dayDir(tmp, 2026, 2)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "input.txt")
	if err := os.WriteFile(p, []byte("data"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := scaffold(tmp, 2026, 2); err != nil {
		t.Fatal(err)
	}
	if got := readFile(t, p); got != "data" {
		t.Errorf("input.txt = %q, want %q", got, "data")
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
