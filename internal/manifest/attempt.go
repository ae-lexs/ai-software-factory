package manifest

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// AttemptHelp is the contract of `attempt`, the execute-attempt guard that
// scripts/manifest.sh advance (into execute) and reopen (to execute) call
// before they write (#177; per planned PR, factory#141).
const AttemptHelp = `factory manifest attempt (scripts/manifest.sh's attempt guard): may the manifest
open its next execute entry?

Usage: factory manifest attempt MANIFEST   (FACTORY_CLONE set: its factory.yaml)

Two execute attempts per item: factory.yaml's stages.execute.retry_budget
(Alexis, 2026-12-11, #177). The next attempt is the count of the frontmatter's
execute entries plus one. Opening an attempt past the budget needs Alexis's
override line for it, on its own line in the manifest's body:
  Override: execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>

A split item (a body line "Split plan: <n> PRs, <YYYY-MM-DD>, <https link>",
orchestrator 2026-12-13, factory#141) has the budget per planned PR. A PR
opens with a log row of stage "split (pr)" whose text starts "pr=<k>"; its
attempts are the execute entries entered at or after that row, plus the
entry that was open when the row was written. The override names the PR:
  Override: PR <k> execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>
A marker past the plan, out of order, unreadable, or with no plan, and two
plan lines, are refused: a PR beyond the plan needs Alexis.

The plan and override lines are read in the body only (after the
frontmatter), as manifest.sh's guard read them before it moved to Go.

A lone --help after attempt prints this text and exits 2, never 0 (0 means
the attempt may open).
Exit 0: the attempt may open (one "manifest: execute attempt <n>" line on
stdout). Exit 2: refused, or the manifest, its log or factory.yaml can't be
read (one "manifest: " line on stderr). Exit 3: refused pin.
`

// Attempt is `attempt MANIFEST`: the next execute attempt's number and its
// scope, or an error (refused) that names why.
func Attempt(clone, path string) (int, clock.Split, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the manifest the caller names, read on purpose
	if err != nil {
		return 0, clock.Split{}, fmt.Errorf("cannot read %s", path)
	}
	bud, err := clock.ReadBudgets(filepath.Join(clone, "factory.yaml"))
	if err != nil {
		return 0, clock.Split{}, fmt.Errorf("can't read stages.execute.retry_budget: %w", err)
	}
	done, sp, err := ExecuteEntries(path, b)
	if err != nil {
		return 0, sp, err
	}
	n := done + 1
	if n > bud.RetryBudget && !sp.HasOverride(b, n) {
		return n, sp, fmt.Errorf("this would open execute attempt %d%s; %d attempts per item (factory.yaml retry_budget; Alexis, 2026-12-11, #177%s). An attempt past it needs Alexis's override line in the manifest body: '%s'; otherwise park the item; stage not changed", n, sp.What(), bud.RetryBudget, splitNote(sp), sp.OverrideLine(n))
	}
	return n, sp, nil
}

// counts reports whether an execute entry belongs to the PR that opened at
// since: entered at or after it, or still open at it (left empty, or at or
// after it). An entry time that can't be read is an error, never skipped.
func counts(entered, left string, since time.Time) (bool, error) {
	e, err := time.Parse(time.RFC3339, entered)
	if err != nil {
		return false, fmt.Errorf("entered %q is not an RFC 3339 time", entered)
	}
	if !e.Before(since) {
		return true, nil
	}
	if left == "" || left == "null" {
		return true, nil
	}
	l, err := time.Parse(time.RFC3339, left)
	if err != nil {
		return false, fmt.Errorf("left %q is not an RFC 3339 time", left)
	}
	return !l.Before(since), nil
}

func splitNote(sp clock.Split) string {
	if sp.Planned == 0 {
		return ""
	}
	return "; per planned PR, factory#141"
}

// ExecuteEntries counts the manifest's execute entries that are attempts:
// every one for an item that isn't split, else the current PR's (entered at
// or after its marker, or open at it). The attempt guard's next attempt is
// that count plus one; merge-eligible reads it too (factory#253).
func ExecuteEntries(path string, b []byte) (int, clock.Split, error) {
	fm, err := Frontmatter(path, b)
	if err != nil {
		return 0, clock.Split{}, err
	}
	var head struct {
		Stages []struct {
			Name    string `yaml:"name"`
			Entered string `yaml:"entered"`
			Left    string `yaml:"left"`
		} `yaml:"stages"`
	}
	if err = yamlio.Decode(fm, &head); err != nil {
		return 0, clock.Split{}, fmt.Errorf("%s: the frontmatter's stages can't be read: %w", path, err)
	}
	rows, err := clock.Rows(b)
	if err != nil {
		return 0, clock.Split{}, fmt.Errorf("%s: %w", path, err)
	}
	sp, err := clock.ReadSplit(b, rows)
	if err != nil {
		return 0, sp, fmt.Errorf("%s: the split plan: %w", path, err)
	}
	n := 0
	for _, s := range head.Stages {
		if s.Name != "execute" {
			continue
		}
		if sp.Marker < 0 {
			n++
			continue
		}
		in, ierr := counts(s.Entered, s.Left, sp.Since)
		if ierr != nil {
			return 0, sp, fmt.Errorf("%s: an execute entry: %w", path, ierr)
		}
		if in {
			n++
		}
	}
	return n, sp, nil
}
