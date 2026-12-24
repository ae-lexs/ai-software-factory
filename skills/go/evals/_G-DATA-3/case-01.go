//go:build skilleval

package roster

import (
	"slices"
	"sync"
)

// Roster is the set of people on call. It is safe for concurrent use.
type Roster struct {
	mu    sync.Mutex
	names []string
}

// Add puts name on call.
func (r *Roster) Add(name string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.names = append(r.names, name)
}

// Names gives everyone on call.
func (r *Roster) Names() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.names)
}
