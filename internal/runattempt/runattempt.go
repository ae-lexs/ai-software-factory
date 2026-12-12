// Package runattempt is `factory run-attempt` (factory#137, S1 of #82).
// Red stub: every case fails until the implementation lands.
package runattempt

import (
	"context"
	"io"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Exit codes.
const (
	OK       = 0
	Refused  = 1
	Usage    = 2
	NotReady = 3
)

// Opts is what one run reads.
type Opts struct {
	Clone  string
	Env    config.Env
	Claude string
	NewID  func() (string, error)
}

// Run is the subcommand.
func Run(_ context.Context, _ []string, _ Opts, _, _ io.Writer) int { return -1 }

func checkOverlay(string) error { return nil }
