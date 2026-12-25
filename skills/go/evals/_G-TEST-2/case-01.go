//go:build skilleval

package pool

import (
	"sync"
	"testing"
	"time"
)

// pool runs jobs on goroutines of its own.
type pool struct {
	wg sync.WaitGroup
}

func (p *pool) run(job func()) { p.wg.Go(job) }

func (p *pool) wait() { p.wg.Wait() }

func TestRun(t *testing.T) {
	var p pool
	defer p.wait()
	var mu sync.Mutex
	ran := 0
	for range 10 {
		p.run(func() {
			mu.Lock()
			defer mu.Unlock()
			ran++
		})
	}
	time.Sleep(50 * time.Millisecond)
	mu.Lock()
	defer mu.Unlock()
	if ran != 10 {
		t.Errorf("%d jobs ran, want 10", ran)
	}
}
