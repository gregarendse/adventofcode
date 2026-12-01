package cli

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// loadDotEnv parses a simple KEY=VALUE .env file. Blank lines, # comments and
// lines without '=' are ignored; an optional "export " prefix and matching
// single or double quotes around the value are stripped. A missing file
// yields an empty map and no error.
func loadDotEnv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}

	vars := map[string]string{}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '"' || value[0] == '\'') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}
		vars[key] = value
	}
	return vars, nil
}

// sessionToken returns the AoC session cookie: the AOC_SESSION env var if set,
// otherwise AOC_SESSION from root/.env, otherwise "".
func sessionToken(root string) (string, error) {
	if s := strings.TrimSpace(os.Getenv("AOC_SESSION")); s != "" {
		return s, nil
	}
	vars, err := loadDotEnv(filepath.Join(root, ".env"))
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(vars["AOC_SESSION"]), nil
}
