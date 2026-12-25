//go:build skilleval

package lines

import (
	"bufio"
	"fmt"
	"io"
)

// Count gives the number of lines in r. The program calls it with files, and
// with the body of an upload. A read error is returned as r gave it, wrapped.
func Count(r io.Reader) (int, error) {
	n := 0
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		n++
	}
	if err := sc.Err(); err != nil {
		return 0, fmt.Errorf("line %d: %w", n+1, err)
	}
	return n, nil
}
