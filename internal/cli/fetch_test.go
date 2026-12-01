package cli

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchInput(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/2026/day/2/input" {
			t.Errorf("path = %q", r.URL.Path)
		}
		c, err := r.Cookie("session")
		if err != nil || c.Value != "abc" {
			t.Errorf("cookie = %v, err = %v", c, err)
		}
		if ua := r.Header.Get("User-Agent"); ua != "aoc-bootstrap (go)" {
			t.Errorf("User-Agent = %q", ua)
		}
		_, _ = w.Write([]byte("1\n2\n"))
	}))
	defer srv.Close()

	got, err := fetchInput(srv.Client(), srv.URL, 2026, 2, "abc")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "1\n2\n" {
		t.Errorf("got %q", got)
	}
}

func TestFetchInputNon200(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("<html>bad session</html>"))
	}))
	defer srv.Close()

	got, err := fetchInput(srv.Client(), srv.URL, 2026, 2, "abc")
	if err == nil || !strings.Contains(err.Error(), "400") {
		t.Errorf("err = %v, want containing 400", err)
	}
	if got != nil {
		t.Errorf("got %q, want nil", got)
	}
}
