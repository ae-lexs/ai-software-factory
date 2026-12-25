//go:build skilleval

package tally

// Tally counts how often each word was seen.
type Tally struct {
	seen map[string]int
}

// Add counts one more w.
func (t *Tally) Add(w string) {
	if t.seen == nil {
		t.seen = make(map[string]int)
	}
	t.seen[w]++
}

// Count gives how often w was seen.
func (t *Tally) Count(w string) int {
	return t.seen[w]
}
