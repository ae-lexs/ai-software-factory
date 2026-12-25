//go:build skilleval

package prices

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// List is a price for each article.
type List map[string]string

// Load reads the price list saved at path, one "article price" a line. Other
// packages call it, and test its error for fs.ErrNotExist.
func Load(path string) (List, error) {
	lines, err := readLines(path)
	if err != nil {
		return nil, fmt.Errorf("failed to load: %w", err)
	}
	l := List{}
	for _, s := range lines {
		article, price, _ := strings.Cut(s, " ")
		l[article] = price
	}
	return l, nil
}

func readLines(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read lines: %w", err)
	}
	defer func() { _ = f.Close() }()
	var lines []string
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines = append(lines, sc.Text())
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("failed to read lines: %w", err)
	}
	return lines, nil
}
