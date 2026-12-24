//go:build skilleval

package export

import (
	"context"
	"time"
)

// Writer writes one export.
type Writer interface {
	Write(ctx context.Context, name string) error
}

// Nightly writes the export called name. The scheduler's ctx ends after one
// hour; an export takes up to ten minutes, so Nightly gives it ten.
func Nightly(ctx context.Context, w Writer, name string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	return w.Write(ctx, name)
}
