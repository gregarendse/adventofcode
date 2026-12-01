package cli

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

//go:embed templates/*.tmpl
var templateFS embed.FS

type templateData struct {
	Year, Day int
	Package   string
}

// generated maps template file name to the output file it produces.
var generated = []struct{ tmpl, out string }{
	{"templates/task.go.tmpl", "task.go"},
	{"templates/task_test.go.tmpl", "task_test.go"},
}

// dayDir returns root/YYYY/DD.
func dayDir(root string, year, day int) string {
	return filepath.Join(root, fmt.Sprintf("%d", year), fmt.Sprintf("%02d", day))
}

// scaffold creates root/YYYY/DD with task.go, task_test.go, sample.txt,
// input.txt (each .txt only if absent). Returns the day dir.
func scaffold(root string, year, day int) (string, error) {
	dir := dayDir(root, year, day)

	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".go") {
			return "", fmt.Errorf("%s already contains Go files; refusing to overwrite", dir)
		}
	}

	data := templateData{Year: year, Day: day, Package: fmt.Sprintf("day%02d", day)}

	// Render everything before touching the filesystem.
	rendered := make(map[string][]byte, len(generated))
	for _, g := range generated {
		tmpl, err := template.ParseFS(templateFS, g.tmpl)
		if err != nil {
			return "", err
		}
		var buf bytes.Buffer
		if err := tmpl.Execute(&buf, data); err != nil {
			return "", err
		}
		src, err := format.Source(buf.Bytes())
		if err != nil {
			return "", fmt.Errorf("formatting %s: %w", g.out, err)
		}
		rendered[g.out] = src
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	for _, g := range generated {
		if err := os.WriteFile(filepath.Join(dir, g.out), rendered[g.out], 0o644); err != nil {
			return "", err
		}
	}

	for _, name := range []string{"sample.txt", "input.txt"} {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if err := f.Close(); err != nil {
			return "", err
		}
	}

	return dir, nil
}
