//go:build skilleval

package gauge

import (
	"sync"
	"time"
)

// Watch samples read every second and hands each value to keep. It owns the
// sampling goroutine, and returns when that has ended.
func Watch(read func() float64, keep func(float64)) {
	var wg sync.WaitGroup
	wg.Go(func() {
		tick := time.NewTicker(time.Second)
		defer tick.Stop()
		for range tick.C {
			keep(read())
		}
	})
	wg.Wait()
}
