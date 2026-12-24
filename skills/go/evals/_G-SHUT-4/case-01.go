//go:build skilleval

package spool

import "sync"

// Spool prints jobs one at a time. Get one from New; the zero value is not
// valid.
type Spool struct {
	quit chan struct{}
	once sync.Once
	done sync.WaitGroup
}

// New starts printing what arrives on jobs.
func New(jobs <-chan string, emit func(string)) *Spool {
	s := &Spool{quit: make(chan struct{})}
	s.done.Go(func() {
		for {
			select {
			case j := <-jobs:
				emit(j)
			case <-s.quit:
				return
			}
		}
	})
	return s
}

// Close stops the spool and waits for the job under way.
func (s *Spool) Close() {
	s.once.Do(func() { close(s.quit) })
	s.done.Wait()
}
