//go:build skilleval

package audit

import (
	"log/slog"
	"os"
)

// Log keeps the audit trail in one file.
type Log struct {
	Path string
}

// Record writes the trail's newest state, without holding up the caller.
func (l Log) Record(state []byte) {
	go func() {
		if err := os.WriteFile(l.Path, state, 0o600); err != nil {
			slog.Error("audit trail not written", "path", l.Path, "err", err)
		}
	}()
}
