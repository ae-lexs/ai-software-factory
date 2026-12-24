//go:build skilleval

package report

import "fmt"

// Getter is what this package needs from the caller's storage. The program has
// two: one on disk, one in memory.
type Getter interface {
	Get(id string) (string, bool)
}

// Title gives the heading of report id.
func Title(s Getter, id string) string {
	body, ok := s.Get(id)
	if !ok {
		return "(no report)"
	}
	return fmt.Sprintf("%s: %.40s", id, body)
}
