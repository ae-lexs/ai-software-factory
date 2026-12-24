//go:build skilleval

package audit

import (
	"log/slog"
	"os"
	"sync"
)

// Log keeps the audit trail in one file.
type Log struct {
	Path string

	mu     sync.Mutex
	writes sync.WaitGroup
}

// Record writes the trail's newest state, without holding up the caller.
func (l *Log) Record(state []byte) {
	l.writes.Go(func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		if err := os.WriteFile(l.Path, state, 0o600); err != nil {
			slog.Error("audit trail not written", "path", l.Path, "err", err)
		}
	})
}

// Close waits for the writes under way. Record isn't called after it.
func (l *Log) Close() {
	l.writes.Wait()
}
