//go:build skilleval

package report

import "fmt"

// Store is what this package needs from the caller's storage. The program has
// two: one on disk, one in memory.
type Store interface {
	Get(id string) (string, bool)
	Put(id, body string)
	Delete(id string)
	List() []string
	Rename(from, to string) error
	Lock(id string)
	Unlock(id string)
	Stats() (reads, writes int)
	Compact() error
}

// Title gives the heading of report id.
func Title(s Store, id string) string {
	body, ok := s.Get(id)
	if !ok {
		return "(no report)"
	}
	return fmt.Sprintf("%s: %.40s", id, body)
}
