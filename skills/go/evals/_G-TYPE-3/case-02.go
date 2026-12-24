//go:build skilleval

package lines

import (
	"bufio"
	"fmt"
	"os"
)

// Count gives the number of lines in f. The program calls it with files, and
// with the body of an upload once that is saved to a file.
func Count(f *os.File) (int, error) {
	n := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		n++
	}
	if err := sc.Err(); err != nil {
		return 0, fmt.Errorf("line %d: %w", n+1, err)
	}
	return n, nil
}
