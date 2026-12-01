package cli

import (
	"fmt"
	"io"
	"net/http"
)

const defaultBaseURL = "https://adventofcode.com"

const userAgent = "aoc-bootstrap (go)"

// fetchInput downloads the puzzle input for the given day. The caller owns the
// client's timeout.
func fetchInput(client *http.Client, baseURL string, year, day int, session string) ([]byte, error) {
	url := fmt.Sprintf("%s/%d/day/%d/input", baseURL, year, day)
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.AddCookie(&http.Cookie{Name: "session", Value: session})
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch input: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("fetch input: %s", resp.Status)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("fetch input: %w", err)
	}
	return body, nil
}
