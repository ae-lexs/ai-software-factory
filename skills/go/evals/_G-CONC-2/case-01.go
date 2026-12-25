//go:build skilleval

package fetch

import (
	"sync/atomic"
	"time"
)

// First runs get and hands over what it found, or gives up after limit. get
// always returns, within its own limit.
func First(get func() string, limit time.Duration) (string, bool) {
	var found string
	var ready atomic.Bool
	go func() {
		found = get()
		ready.Store(true)
	}()
	for waited := time.Duration(0); waited < limit; waited += time.Millisecond {
		if ready.Load() {
			return found, true
		}
		time.Sleep(time.Millisecond)
	}
	return "", false
}
