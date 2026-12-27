// Package metrics is `factory metrics` (factory#12): not written yet.
package metrics

import (
	"context"
	"io"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Opts is where a run reads from.
type Opts struct {
	Clone  string
	Env    config.Env
	Now    time.Time
	Merged func(ctx context.Context, repo, cursor string) ([]byte, error)
}

// Run does nothing yet.
func Run(context.Context, []string, Opts, io.Writer, io.Writer) int { return config.OK }
