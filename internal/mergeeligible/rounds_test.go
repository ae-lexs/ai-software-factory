package mergeeligible

import (
	"fmt"
	"strconv"
	"strings"
	"testing"
)

const (
	c0 = "0000000000000000000000000000000000000000" // on main
	c1 = "1111111111111111111111111111111111111111"
)

func override(n int) string {
	return "\nOverride: execute attempt " + strconv.Itoa(n) + ", Alexis 2026-12-26, https://github.com/o/r/issues/7#issuecomment-1\n"
}

// three is eligible() at its third review round, by every count.
func three() map[string]string {
	a := eligible()
	a[roundsAt] = strings.Replace(a[roundsAt], `{"filename":"main.go","status":"modified"}`, `{"filename":"docs/work/7/review-2.md","status":"added"}`, 1)
	a[historyAt] = `[{"sha":"` + sha + `"},{"sha":"` + parent + `"},{"sha":"` + c1 + `"},{"sha":"` + c0 + `"}]`
	a[reviewAt] = strings.Replace(a[reviewAt], "attempt: 1", "attempt: 3", 1)
	a[dirAt] = `[{"name":"review-1.md","type":"file"},{"name":"review-2.md","type":"file"},{"name":"review.md","type":"file"}]`
	return a
}

// entries is a manifest frontmatter with n execute entries.
func entries(n int) string {
	s := "---\nid: 7\nrepo: o/r\nstages:\n"
	for i := range n {
		s += fmt.Sprintf("  - name: execute\n    entered: 2026-12-2%dT00:00:00Z\n    left: 2026-12-2%dT01:00:00Z\n", i+1, i+1)
	}
	return s + "---\n\n# Work item 7\n"
}

// factory#253: a review round past retry_budget (2) needs Alexis's override
// line, however the round is counted.
func TestRoundsPastTheBudget(t *testing.T) {
	alone := func(keep string) func() map[string]string {
		return func() map[string]string {
			a, e := three(), eligible()
			for _, at := range []string{roundsAt, historyAt, reviewAt, dirAt} {
				if at != keep {
					a[at] = e[at]
				}
			}
			return a
		}
	}
	split := "\nSplit plan: 2 PRs, 2026-12-20, https://github.com/o/r/issues/7#issuecomment-2\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| 2026-12-21T00:00:00Z | split (pr) | pr=2 |\n"
	for name, c := range map[string]struct {
		answers func() map[string]string
		lines   string // added to the manifest's body
		code    int
		why     string
	}{
		"two rounds":                        {eligible, "", 0, ""},
		"three rounds, no override":         {three, "", 1, "3 review rounds"},
		"three rounds, the override":        {three, override(3), 0, ""},
		"an override for attempt 2 only":    {three, override(2), 1, "execute attempt 3"},
		"an override with an http link":     {three, strings.Replace(override(3), "https", "http", 1), 1, "rounds"},
		"an override with no link":          {three, "\nOverride: execute attempt 3, Alexis 2026-12-26\n", 1, "rounds"},
		"an override inside a line":         {three, "\nsee: Override: execute attempt 3, Alexis 2026-12-26, https://x/y\n", 1, "rounds"},
		"the commits alone":                 {alone(historyAt), "", 1, "3 commits write review.md"},
		"the review files alone":            {alone(roundsAt), "", 1, "3 review files added"},
		"the attempt alone":                 {alone(reviewAt), "", 1, "says attempt 3"},
		"a split item's PR override":        {three, split + strings.Replace(override(3), "execute", "PR 2 execute", 1), 0, ""},
		"a split item, the item's override": {three, split + override(3), 1, "PR 2 execute attempt 3"},
		"four rounds, one override": {func() map[string]string {
			a := three()
			a[reviewAt] = strings.Replace(a[reviewAt], "attempt: 3", "attempt: 4", 1)
			return a
		}, override(4), 1, "execute attempt 3"},
		"four rounds, both overrides": {func() map[string]string {
			a := three()
			a[reviewAt] = strings.Replace(a[reviewAt], "attempt: 3", "attempt: 4", 1)
			return a
		}, override(3) + override(4), 0, ""},
		"a review file renamed in counts": {func() map[string]string {
			a := alone(roundsAt)()
			a[roundsAt] = strings.Replace(a[roundsAt], `review-2.md","status":"added"`, `review-2.md","status":"renamed"`, 1)
			return a
		}, "", 1, "3 review files added"},
		"an earlier PR's review, modified": {func() map[string]string {
			a := eligible()
			a[roundsAt] = strings.Replace(a[roundsAt], `"main.go","status":"modified"`, `"docs/work/7/review-2.md","status":"modified"`, 1)
			return a
		}, "", 0, ""},
		"the review files in the tree alone": {alone(dirAt), "", 1, "3 review files in the tree"},
		// Review 1 F1: an earlier PR of the item merged; this one adds one round.
		"an earlier PR's reviews in the tree": {func() map[string]string {
			a := eligible()
			a[dirAt] = three()[dirAt]
			return a
		}, "", 1, "3 review files in the tree"},
		"main's commits that wrote review.md": {func() map[string]string {
			a := eligible()
			a[historyAt] = `[{"sha":"` + sha + `"},{"sha":"` + c0 + `"},{"sha":"` + strings.Repeat("3", 40) + `"}]`
			return a
		}, "", 0, ""},
	} {
		t.Run(name, func(t *testing.T) {
			a := c.answers()
			a[manifestAt] += c.lines
			code, out, errs := eval(a, checks{out: green})
			if code != c.code || !strings.Contains(errs, c.why) || (c.code == 1 && !strings.Contains(out, "rounds\tREFUSED")) {
				t.Fatalf("exit %d, want %d naming %q: %q, %q", code, c.code, c.why, out, errs)
			}
		})
	}
}

// Whatever can't be counted is unreadable, never a pass.
func TestRoundsUnreadable(t *testing.T) {
	full := func(n int, s string) string { return strings.TrimSuffix(strings.Repeat(s+",", n), ",") }
	commit := `{"sha":"` + c1 + `"}`
	file := `{"filename":"x.go","status":"added"}`
	for name, c := range map[string]struct{ at, old, now string }{
		"another item's manifest":       {manifestAt, "id: 7", "id: 8"},
		"another repo's manifest":       {manifestAt, "repo: o/r", "repo: o/x"},
		"a manifest with no id":         {manifestAt, "id: 7\n", ""},
		"an id in quotes":               {manifestAt, "id: 7", `id: "7"`},
		"a log row that can't be read":  {manifestAt, "# Work item 7\n", "# Work item 7\n| 2026-12-21T00:00Z | x | y |\n"},
		"two split plans":               {manifestAt, "# Work item 7\n", "Split plan: 2 PRs, 2026-12-20, https://x/1\nSplit plan: 3 PRs, 2026-12-20, https://x/2\n"},
		"more commits than listed":      {roundsAt, `"total_commits":3`, `"total_commits":4`},
		"no total":                      {roundsAt, `"total_commits":3,`, ``},
		"a full page of commits":        {roundsAt, `"commits":[`, `"commits":[` + full(97, commit) + `,`},
		"a full list of files":          {roundsAt, `"files":[`, `"files":[` + full(297, file) + `,`},
		"a commit with no sha":          {roundsAt, `{"sha":"` + c1 + `"}`, `{}`},
		"a file with no status":         {roundsAt, `,"status":"modified"`, ``},
		"a full page of review commits": {historyAt, `[`, `[` + full(97, commit) + `,`},
		"a review commit with no sha":   {historyAt, `{"sha":"` + c0 + `"}`, `{"sha":null}`},
	} {
		t.Run(name, func(t *testing.T) {
			a := eligible()
			if !strings.Contains(a[c.at], c.old) {
				t.Fatalf("the case changes nothing: %s", a[c.at])
			}
			a[c.at] = strings.Replace(a[c.at], c.old, c.now, 1)
			if code, out, errs := eval(a, checks{out: green}); code != 2 || !strings.Contains(out, "rounds\tUNREADABLE") {
				t.Fatalf("exit %d, %q, %q", code, out, errs)
			}
		})
	}
}

// Review 1 F1: the manifest's execute entries count, as the attempt guard
// counts them; review 1 F2: a split item's PR counts only its own rounds.
func TestRoundsAcrossTheItem(t *testing.T) {
	marker := func(when string) string {
		return "\nSplit plan: 2 PRs, 2026-12-20, https://github.com/o/r/issues/7#issuecomment-2\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| " + when + " | split (pr) | pr=2 |\n"
	}
	splitTree := func() map[string]string {
		a := eligible()
		a[dirAt] = three()[dirAt]
		a[reviewAt] = strings.Replace(a[reviewAt], "attempt: 1", "attempt: 4", 1)
		return a
	}
	for name, c := range map[string]struct {
		manifest string
		answers  func() map[string]string
		code     int
		why      string
	}{
		"three execute entries, one round on the PR": {entries(3), eligible, 1, "3 execute entries"},
		"three entries and the override":             {entries(3) + override(3), eligible, 0, ""},
		"two entries":                                {entries(2), eligible, 0, ""},
		// PR 2 opened on 2026-12-23: entries 1 and 2 were PR 1's.
		"a split PR: the item's tree and attempt don't count": {entries(3) + marker("2026-12-23T00:00:00Z") + launched(4), splitTree, 0, ""},
		"a split PR with three rounds of its own":             {entries(3) + marker("2026-12-23T00:00:00Z"), three, 1, "for PR 2"},
		"a split PR, three execute entries of its own":        {entries(4) + marker("2026-12-22T00:30:00Z"), eligible, 1, "3 execute entries"},
	} {
		t.Run(name, func(t *testing.T) {
			a := c.answers()
			a[manifestAt] = c.manifest
			code, out, errs := eval(a, checks{out: green})
			if code != c.code || !strings.Contains(errs, c.why) {
				t.Fatalf("exit %d, want %d naming %q: %q, %q", code, c.code, c.why, out, errs)
			}
		})
	}
}
