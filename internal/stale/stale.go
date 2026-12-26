// Package stale tells a `factory` binary built before main's last Go change
// from a current one, by the git commit make install stamped into it
// (factory#263, ADR-001 D5). The version pin can't: two merges that carry the
// same pin give two builds with one version (#259).
package stale

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// ErrStale is returned when main has a Go change the binary's commit lacks.
var ErrStale = errors.New("bin/factory is older than main's last Go change")

// ErrUnknown is returned when that can't be told.
var ErrUnknown = errors.New("can't tell whether bin/factory is older than main's last Go change")

// Runner runs an external command (git) in dir and returns its stdout.
type Runner interface {
	Output(ctx context.Context, dir, name string, args ...string) (string, error)
}

const mainRef = "refs/remotes/origin/main"

// commitRE is a full commit id: scripts/build-commit.sh writes one only for a
// build with no uncommitted Go change.
var commitRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

// goPaths are the paths scripts/pin-bump-check.sh counts as Go code, from the
// top of the tree and in any case, as there.
var goPaths = []string{":(top,icase)cmd", ":(top,icase)internal", ":(top,icase)go.mod", ":(top,icase)go.sum"}

// Check compares commit, the one the binary was built from, with origin/main
// as clone has it. The binary is stale when main has a commit under the Go
// paths that isn't in commit's history. A commit that contains main passes,
// on main or not: it isn't older.
func Check(ctx context.Context, r Runner, clone, commit string) error {
	if err := checkStamp(clone, commit); err != nil {
		return err
	}
	for _, ref := range []string{mainRef, commit} {
		if _, err := r.Output(ctx, clone, "git", "rev-parse", "--verify", "--quiet", ref+"^{commit}"); err != nil {
			return unknown(clone, "it was built from %s, and the clone has no commit %s", commit, ref)
		}
	}
	out, err := r.Output(ctx, clone, "git", append([]string{"rev-list", "-1", commit + ".." + mainRef, "--"}, goPaths...)...)
	if err != nil {
		return unknown(clone, "%w", err)
	}
	if last := strings.TrimSpace(out); last != "" {
		return fmt.Errorf("%w: it was built from %s, main's last Go change is %s; run make install in %s", ErrStale, commit, last, clone)
	}
	return nil
}

func unknown(clone, format string, a ...any) error {
	return fmt.Errorf("%w: %w; run make install in %s", ErrUnknown, fmt.Errorf(format, a...), clone)
}

// checkStamp refuses a stamp that names no single commit; it needs no git.
func checkStamp(clone, commit string) error {
	if !commitRE.MatchString(commit) {
		return unknown(clone, "it was built from %q, not from a clean commit", commit)
	}
	return nil
}

// FetchAndCheck is Check after a fetch of origin's main. A failed fetch names
// no make install: a rebuild wouldn't help.
func FetchAndCheck(ctx context.Context, r Runner, clone, commit string) error {
	if err := checkStamp(clone, commit); err != nil {
		return err
	}
	if _, err := r.Output(ctx, clone, "git", "fetch", "--quiet", "origin", "main"); err != nil {
		return fmt.Errorf("%w: can't fetch origin main in %s: %w", ErrUnknown, clone, err)
	}
	return Check(ctx, r, clone, commit)
}
