package clock

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

// A split item's attempt cap (orchestrator, 2026-12-13, factory#141,
// https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7667027269):
// an item split into PRs that each merge on their own gets
// stages.execute.retry_budget execute attempts per PR, against a plan declared
// in its manifest. A PR beyond the plan needs Alexis (a new plan line).
//
// The plan is one line of the manifest's body, at column 0:
//
//	Split plan: <n> PRs, <YYYY-MM-DD>, <https link to the recorded decision>
//
// Each planned PR opens with one log row of stage "split (pr)" whose text
// starts "pr=<k>" (then the end, or ": <title>"), written with
// `manifest.sh log MANIFEST 'split (pr)' 'pr=<k>: <title>'`. A PR's attempts
// are the ones after its row. The override for attempt n of PR k is
//
//	Override: PR <k> execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>
//
// Everything else fails closed: two plan lines, a marker row with no plan, a
// marker that can't be read, a PR number over the plan, or one not above every
// earlier marker's (a PR is opened once, so a cap can't be reset).

// SplitStage is the log stage of a planned PR's marker row.
const SplitStage = "split (pr)"

var (
	planRE   = regexp.MustCompile(`(?m)^Split plan: ([1-9][0-9]?) PRs, \d{4}-\d\d-\d\d, https://\S+$`)
	planAny  = regexp.MustCompile(`(?m)^Split plan:`)
	markerRE = regexp.MustCompile(`^pr=([1-9][0-9]?)(: .*)?$`)
)

// Split is a split item's plan and the planned PR its attempts count against.
type Split struct {
	Planned int       // the plan's PR count; 0 when the item has no plan
	PR      int       // the current planned PR: 1 when the plan has no marker yet
	Marker  int       // the index in rows of the current PR's marker; -1 when none
	Since   time.Time // the marker's time; zero when none
}

// ReadSplit reads the plan from the manifest and the current PR from its log
// rows (Rows(manifest)). An item with no plan and no marker is not split.
func ReadSplit(manifest []byte, rows []Row) (Split, error) {
	s := Split{Marker: -1}
	if n := len(planAny.FindAll(manifest, -1)); n > 1 {
		return s, fmt.Errorf("the manifest has %d 'Split plan:' lines; it must have at most one", n)
	}
	if planAny.Match(manifest) {
		m := planRE.FindSubmatch(manifest)
		if m == nil {
			return s, fmt.Errorf("the manifest's 'Split plan:' line is not 'Split plan: <n> PRs, <YYYY-MM-DD>, <https link>'")
		}
		s.Planned, _ = strconv.Atoi(string(m[1]))
		s.PR = 1
	}
	for i, r := range rows {
		if r.Stage != SplitStage {
			continue
		}
		if s.Planned == 0 {
			return s, fmt.Errorf("a %q row at %s, but the manifest has no 'Split plan:' line", SplitStage, r.When.Format(time.RFC3339))
		}
		m := markerRE.FindStringSubmatch(r.Change)
		if m == nil {
			return s, fmt.Errorf("the %q row at %s doesn't start 'pr=<k>'", SplitStage, r.When.Format(time.RFC3339))
		}
		k, _ := strconv.Atoi(m[1])
		if k > s.Planned {
			return s, fmt.Errorf("the %q row at %s opens PR %d, beyond the plan's %d PRs: a PR beyond the plan needs Alexis (a new plan line)", SplitStage, r.When.Format(time.RFC3339), k, s.Planned)
		}
		if s.Marker >= 0 && k <= s.PR {
			return s, fmt.Errorf("the %q row at %s opens PR %d after PR %d; each planned PR opens once, in order", SplitStage, r.When.Format(time.RFC3339), k, s.PR)
		}
		s.PR, s.Marker, s.Since = k, i, r.When
	}
	return s, nil
}

// Scope is the rows a split item's current PR counts: those after its marker.
// An item that is not split, or has no marker yet, counts every row.
func (s Split) Scope(rows []Row) []Row {
	if s.Marker < 0 {
		return rows
	}
	return rows[s.Marker+1:]
}

// HasOverride reports whether the manifest holds Alexis's override line for
// execute attempt n: of the current PR for a split item, of the item otherwise.
func (s Split) HasOverride(manifest []byte, n int) bool {
	if s.Planned == 0 {
		return HasOverride(manifest, n)
	}
	re := regexp.MustCompile(fmt.Sprintf(`(?m)^Override: PR %d execute attempt %d, Alexis \d{4}-\d\d-\d\d, https://\S+$`, s.PR, n))
	return re.Match(manifest)
}

// OverrideLine is the line the refusal asks for.
func (s Split) OverrideLine(n int) string {
	if s.Planned == 0 {
		return fmt.Sprintf("Override: execute attempt %d, Alexis <YYYY-MM-DD>, <https link>", n)
	}
	return fmt.Sprintf("Override: PR %d execute attempt %d, Alexis <YYYY-MM-DD>, <https link>", s.PR, n)
}

// What names the attempt's scope in a message: "" or " of planned PR k of n".
func (s Split) What() string {
	if s.Planned == 0 {
		return ""
	}
	return fmt.Sprintf(" of planned PR %d of %d", s.PR, s.Planned)
}
