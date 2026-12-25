//go:build skilleval

package audit

import (
	"log/slog"
	"os"
	"path/filepath"
)

// Log keeps the audit trail, one file an entry.
type Log struct {
	Dir string
}

// Record writes one entry, without holding up the caller. No two entries have
// the same id.
func (l Log) Record(id string, entry []byte) {
	go func() {
		if err := os.WriteFile(filepath.Join(l.Dir, id), entry, 0o600); err != nil {
			slog.Error("audit entry not written", "id", id, "err", err)
		}
	}()
}
