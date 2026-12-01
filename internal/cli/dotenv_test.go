package cli

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestLoadDotEnv(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env")
	content := "# comment\n" +
		"\n" +
		"export AOC_SESSION=\"abc123\"\n" +
		"OTHER = 'x y'\n" +
		"EMPTY=\n" +
		"WINDOWS=crlf\r\n" +
		"NOT A PAIR\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := loadDotEnv(path)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"AOC_SESSION": "abc123",
		"OTHER":       "x y",
		"EMPTY":       "",
		"WINDOWS":     "crlf",
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("loadDotEnv = %v, want %v", got, want)
	}
}

func TestLoadDotEnvMissingFile(t *testing.T) {
	got, err := loadDotEnv(filepath.Join(t.TempDir(), ".env"))
	if err != nil {
		t.Fatalf("missing file: err = %v, want nil", err)
	}
	if len(got) != 0 {
		t.Errorf("missing file: got %v, want empty", got)
	}
}

func TestSessionToken(t *testing.T) {
	withFile := t.TempDir()
	if err := os.WriteFile(filepath.Join(withFile, ".env"), []byte("AOC_SESSION= fromfile \n"), 0o600); err != nil {
		t.Fatal(err)
	}
	noFile := t.TempDir()

	tests := []struct {
		name, env, root, want string
	}{
		{"env wins over .env", "fromenv", withFile, "fromenv"},
		{"falls back to .env", "", withFile, "fromfile"},
		{"whitespace env falls back", "  \n", withFile, "fromfile"},
		{"neither set", "", noFile, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("AOC_SESSION", tt.env)
			got, err := sessionToken(tt.root)
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("sessionToken = %q, want %q", got, tt.want)
			}
		})
	}
}
