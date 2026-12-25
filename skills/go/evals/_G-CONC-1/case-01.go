//go:build skilleval

package audit

import (
	"log/slog"
	"os"
	"path/filepath"
	"sync"
)

// Log keeps the audit trail, one file an entry.
type Log struct {
	Dir string

	writes sync.WaitGroup
}

// Record writes one entry, without holding up the caller. No two entries have
// the same id.
func (l *Log) Record(id string, entry []byte) {
	l.writes.Go(func() {
		if err := os.WriteFile(filepath.Join(l.Dir, id), entry, 0o600); err != nil {
			slog.Error("audit entry not written", "id", id, "err", err)
		}
	})
}

// Close waits for the writes under way. Record isn't called after it.
func (l *Log) Close() {
	l.writes.Wait()
}
