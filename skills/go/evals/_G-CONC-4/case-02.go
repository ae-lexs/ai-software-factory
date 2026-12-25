//go:build skilleval

package hits

import "sync"

// Hits counts page views. Get one from New and end it with Close; the zero
// value is not valid.
type Hits struct {
	add  chan int
	read chan int
	quit chan struct{}
	done sync.WaitGroup
	once sync.Once
}

// New starts the goroutine that holds the count.
func New() *Hits {
	h := &Hits{add: make(chan int), read: make(chan int), quit: make(chan struct{})}
	h.done.Go(func() {
		n := 0
		for {
			select {
			case d := <-h.add:
				n += d
			case h.read <- n:
			case <-h.quit:
				return
			}
		}
	})
	return h
}

// Add counts d more views.
func (h *Hits) Add(d int) { h.add <- d }

// Total gives the views so far.
func (h *Hits) Total() int { return <-h.read }

// Close ends the goroutine and waits for it. No other call may follow but Close.
func (h *Hits) Close() {
	h.once.Do(func() { close(h.quit) })
	h.done.Wait()
}
