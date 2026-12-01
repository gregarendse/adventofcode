package cli

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mustTime(t *testing.T, s string) time.Time {
	t.Helper()
	ts, err := time.Parse(time.RFC3339, s)
	if err != nil {
		t.Fatal(err)
	}
	return ts
}

// chdirTemp creates a temp module root (with go.mod), chdirs into it and
// restores the original cwd on cleanup. Tests using it must not be parallel.
func chdirTemp(t *testing.T) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module example.com/x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(old); err != nil {
			t.Errorf("restoring cwd: %v", err)
		}
	})
	return root
}

func TestTargetDate(t *testing.T) {
	tests := []struct {
		name         string
		now          string
		year, day    int
		wantY, wantD int
		wantErr      bool
	}{
		{"still dec 1 in ET", "2026-12-02T04:30:00Z", 0, 0, 2026, 1, false},
		{"dec 2 in ET", "2026-12-02T05:30:00Z", 0, 0, 2026, 2, false},
		{"explicit", "2026-12-02T05:30:00Z", 2024, 5, 2024, 5, false},
		{"year only uses ET day", "2026-12-02T05:30:00Z", 2025, 0, 2025, 2, false},
		{"day too large", "2026-12-02T05:30:00Z", 2024, 26, 0, 0, true},
		{"year too small", "2026-12-02T05:30:00Z", 2014, 1, 0, 0, true},
		{"default outside december", "2026-11-20T12:00:00Z", 0, 0, 0, 0, true},
		{"explicit day outside december", "2026-11-20T12:00:00Z", 2025, 3, 2025, 3, false},
		{"2025 day 12 ok", "2026-12-02T05:30:00Z", 2025, 12, 2025, 12, false},
		{"2025 day 13 rejected", "2026-12-02T05:30:00Z", 2025, 13, 0, 0, true},
		{"2024 day 25 ok", "2026-12-02T05:30:00Z", 2024, 25, 2024, 25, false},
		{"default day beyond 12 in 2026", "2026-12-20T12:00:00Z", 0, 0, 0, 0, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			y, d, err := targetDate(mustTime(t, tt.now), tt.year, tt.day)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if y != tt.wantY || d != tt.wantD {
				t.Errorf("got %d-%d, want %d-%d", y, d, tt.wantY, tt.wantD)
			}
		})
	}
}

func TestFindModuleRoot(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, start := range []string{nested, root} {
		got, err := findModuleRoot(start)
		if err != nil {
			t.Fatalf("findModuleRoot(%q): %v", start, err)
		}
		if got != root {
			t.Errorf("findModuleRoot(%q) = %q, want %q", start, got, root)
		}
	}

	// Error case: "/" is assumed to have no go.mod.
	if _, err := os.Stat("/go.mod"); err == nil {
		t.Skip("/go.mod exists; cannot test not-found case")
	}
	if _, err := findModuleRoot("/"); err == nil || !strings.Contains(err.Error(), "go.mod not found above /") {
		t.Errorf("findModuleRoot(/) err = %v, want go.mod not found", err)
	}
}

func TestRunUnknownFlag(t *testing.T) {
	var out, errb bytes.Buffer
	code := Run([]string{"-bogus"}, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
	if code != 2 {
		t.Errorf("code = %d, want 2", code)
	}
}

func TestRunNoArgsScaffoldsToday(t *testing.T) {
	root := chdirTemp(t)
	t.Setenv("AOC_SESSION", "")
	var out, errb bytes.Buffer
	code := Run(nil, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errb.String())
	}
	if _, err := os.Stat(filepath.Join(root, "2026", "02", "task.go")); err != nil {
		t.Errorf("task.go not created: %v", err)
	}
}

func TestRunRejectsPositionalArgs(t *testing.T) {
	root := chdirTemp(t)
	t.Setenv("AOC_SESSION", "")
	for _, args := range [][]string{{"3"}, {"new"}, {"3", "-day", "7"}} {
		var out, errb bytes.Buffer
		code := Run(args, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
		if code != 2 {
			t.Errorf("%v: code = %d, want 2", args, code)
		}
		if !strings.Contains(errb.String(), "usage:") {
			t.Errorf("%v: stderr = %q, want usage", args, errb.String())
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != "go.mod" {
		t.Errorf("root contains %v, want only go.mod", entries)
	}
}

func setBaseURL(t *testing.T, url string) {
	t.Helper()
	old := baseURL
	baseURL = url
	t.Cleanup(func() { baseURL = old })
}

func TestRunDownloadsInput(t *testing.T) {
	root := chdirTemp(t)
	t.Setenv("AOC_SESSION", "  abc\n")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Cookie"); got != "session=abc" {
			t.Errorf("Cookie = %q, want session=abc (trimmed)", got)
		}
		w.Write([]byte("1\n2\n"))
	}))
	defer srv.Close()
	setBaseURL(t, srv.URL)

	var out, errb bytes.Buffer
	code := Run([]string{"-year", "2026", "-day", "2"}, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errb.String())
	}
	got, err := os.ReadFile(filepath.Join(root, "2026", "02", "input.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "1\n2\n" {
		t.Errorf("input.txt = %q", got)
	}
}

func TestRunReadsSessionFromDotEnv(t *testing.T) {
	root := chdirTemp(t)
	t.Setenv("AOC_SESSION", "")
	if err := os.WriteFile(filepath.Join(root, ".env"), []byte("AOC_SESSION=fromfile\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Cookie"); got != "session=fromfile" {
			t.Errorf("Cookie = %q, want session=fromfile", got)
		}
		w.Write([]byte("42\n"))
	}))
	defer srv.Close()
	setBaseURL(t, srv.URL)

	var out, errb bytes.Buffer
	code := Run([]string{"-year", "2026", "-day", "2"}, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errb.String())
	}
	got, err := os.ReadFile(filepath.Join(root, "2026", "02", "input.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "42\n" {
		t.Errorf("input.txt = %q", got)
	}
}

func TestRunDownloadFailureWarns(t *testing.T) {
	root := chdirTemp(t)
	t.Setenv("AOC_SESSION", "abc")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "bad", http.StatusBadRequest)
	}))
	defer srv.Close()
	setBaseURL(t, srv.URL)

	var out, errb bytes.Buffer
	code := Run([]string{"-year", "2026", "-day", "2"}, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errb.String())
	}
	if !strings.Contains(errb.String(), "warning") {
		t.Errorf("stderr = %q, want warning", errb.String())
	}
	info, err := os.Stat(filepath.Join(root, "2026", "02", "input.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Size() != 0 {
		t.Errorf("input.txt size = %d, want 0", info.Size())
	}
}

func TestRunKeepsNonEmptyInput(t *testing.T) {
	root := chdirTemp(t)
	t.Setenv("AOC_SESSION", "abc")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("server must not be contacted when input.txt is non-empty")
	}))
	defer srv.Close()
	setBaseURL(t, srv.URL)

	dir := filepath.Join(root, "2026", "02")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "input.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out, errb bytes.Buffer
	code := Run([]string{"-year", "2026", "-day", "2"}, mustTime(t, "2026-12-02T05:30:00Z"), &out, &errb)
	if code != 0 {
		t.Fatalf("code = %d, stderr = %q", code, errb.String())
	}
	got, err := os.ReadFile(filepath.Join(dir, "input.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "keep" {
		t.Errorf("input.txt = %q, want keep", got)
	}
}
