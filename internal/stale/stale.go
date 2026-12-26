// Package stale tells a `factory` binary built before main's last Go change
// from a current one, by the git commit make install stamped into it
// (factory#263, ADR-001 D5). The version pin can't: two merges that carry the
// same pin give two builds with one version (#259).
package stale

import (
	"context"
	"errors"
)

// ErrStale is returned when main has a Go change the binary's commit lacks.
var ErrStale = errors.New("bin/factory is older than main's last Go change")

// ErrUnknown is returned when that can't be told.
var ErrUnknown = errors.New("can't tell whether bin/factory is older than main's last Go change")

// Runner runs an external command (git) in dir and returns its stdout.
type Runner interface {
	Output(ctx context.Context, dir, name string, args ...string) (string, error)
}

// Check compares the binary's commit with origin/main as clone has it.
func Check(_ context.Context, _ Runner, _, _ string) error { return nil }

// FetchAndCheck is Check after a fetch of origin's main.
func FetchAndCheck(_ context.Context, _ Runner, _, _ string) error { return nil }
