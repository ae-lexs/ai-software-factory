// Package preflight is `factory preflight` (factory#178, R2 of #176): a
// session's setup, checked before a run starts. Red skeleton: every check is
// still missing.
package preflight

import (
	"context"
	"errors"
	"io"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Exit codes: 0 ready, 2 usage, 3 not ready.
const (
	Ready    = 0
	Usage    = 2
	NotReady = 3
)

// ErrNotReady wraps every reason a setup is not ready.
var ErrNotReady = errors.New("not ready")

// Runner runs an external command (gh, git) in dir and returns its stdout.
type Runner interface {
	Output(ctx context.Context, dir, name string, args ...string) (string, error)
}

// Opts is what one preflight run reads.
type Opts struct {
	Clone  string     // the factory clone (FACTORY_CLONE, set by scripts/preflight.sh)
	Own    string     // this binary's version
	Env    config.Env // the process environment
	Runner Runner
}

// Check runs the checks in order and returns the first failure, wrapping ErrNotReady.
func Check(_ context.Context, _ Opts) error { return nil }

// Run is the subcommand: no arguments; prints the result, returns the exit code.
func Run(ctx context.Context, args []string, o Opts, stdout, _ io.Writer) int {
	_ = ctx
	_ = args
	_ = o
	_, _ = io.WriteString(stdout, "preflight: ready\n")
	return Ready
}
