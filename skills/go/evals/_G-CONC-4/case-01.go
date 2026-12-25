//go:build skilleval

package hits

import "sync"

// Hits counts page views. It is safe for concurrent use.
type Hits struct {
	mu sync.Mutex
	n  int
}

// Add counts d more views.
func (h *Hits) Add(d int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.n += d
}

// Total gives the views so far.
func (h *Hits) Total() int {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.n
}
