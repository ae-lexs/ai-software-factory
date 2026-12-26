package mergeeligible

import (
	"fmt"
	"strings"
	"testing"
)

const (
	a1 = "a100000000000000000000000000000000000000"
	a2 = "a200000000000000000000000000000000000000"
	a3 = "a300000000000000000000000000000000000000"

	earlierAt = "repos/o/r/pulls/8/commits?per_page=100&page=1"
	headAt    = "repos/o/r/pulls/8"
	changesAt = "repos/o/r/commits?sha=" + a3 + "&path=docs/work/7&per_page=100"
)

// linked is the timeline's event for a pull request of o/r that names the
// item; closed is its closed_at, as JSON.
func linked(pr int, closed string) string {
	return fmt.Sprintf(`{"event":"cross-referenced","source":{"type":"issue","issue":{"number":%d,"closed_at":%s,"pull_request":{},"repository":{"full_name":"o/r"}}}}`, pr, closed)
}

func files(sha string, f ...string) string {
	var s []string
	for _, x := range f {
		status, name, _ := strings.Cut(x, " ")
		s = append(s, `{"filename":"`+name+`","status":"`+status+`"}`)
	}
	return `{"sha":"` + sha + `","files":[` + strings.Join(s, ",") + `]}`
}

// twoPRs is eligible() with pull request 8 linked to the item too, closed
// after two review rounds: a1 is its code, a2 and a3 its reviews.
func twoPRs() map[string]string {
	a := eligible()
	a[timelineAt] = `[` + linked(8, `"2026-12-22T00:00:00Z"`) + `,` + linked(9, "null") + `]`
	a[earlierAt] = `[{"sha":"` + a1 + `"},{"sha":"` + a2 + `"},{"sha":"` + a3 + `"}]`
	a[headAt] = `{"head":{"sha":"` + a3 + `"}}`
	a[changesAt] = `[{"sha":"` + a3 + `"},{"sha":"` + a2 + `"},{"sha":"` + c0 + `"}]`
	a["repos/o/r/commits/"+a2] = files(a2, "added docs/work/7/review.md")
	a["repos/o/r/commits/"+a3] = files(a3, "added docs/work/7/review-1.md", "modified docs/work/7/review.md")
	return a
}

// oneRound makes pull request 9 show one round: one commit writes review.md,
// with status, and it says attempt 1. tree is the item's folder at its head.
func oneRound(a map[string]string, status, tree string) map[string]string {
	a[roundsAt] = `{"total_commits":1,"commits":[{"sha":"` + sha + `"}],"files":[{"filename":"docs/work/7/review.md","status":"` + status + `"}]}`
	a[historyAt] = `[{"sha":"` + sha + `"}]`
	a[commitAt] = `{"sha":"` + sha + `","parents":[{"sha":"` + parent + `"}],"files":[{"filename":"docs/work/7/review.md","status":"` + status + `"}]}`
	a[dirAt] = tree
	return a
}

const (
	bare = `[{"name":"review.md","type":"file"}]`
	kept = `[{"name":"review-1.md","type":"file"},{"name":"review.md","type":"file"}]`
)

// factory#256: the rounds of every pull request linked to the item count, so
// a revert or an overwrite of its review files doesn't lose them.
func TestRoundsAcrossLinkedPullRequests(t *testing.T) {
	split := func(when string) string {
		return "\nSplit plan: 2 PRs, 2026-12-20, https://github.com/o/r/issues/7#issuecomment-2\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| " + when + " | split (pr) | pr=2 |\n"
	}
	set := func(a map[string]string, at, v string) map[string]string { a[at] = v; return a }
	for name, c := range map[string]struct {
		answers  map[string]string
		manifest string
		code     int
		why      string
	}{
		// #253 review 2, F5: 8 was merged and reverted, so the tree holds only 9's review.
		"merged then reverted":               {oneRound(twoPRs(), "added", bare), entries(2), 1, "3 review rounds"},
		"merged then reverted, the override": {oneRound(twoPRs(), "added", bare), entries(2) + override(3), 0, ""},
		// F5: 8 stays on main, and 9 overwrites its review.md, keeping no copy.
		"review.md overwritten": {oneRound(twoPRs(), "modified", kept), entries(2), 1, "3 review rounds"},
		// B37: attempts 1 to 3 on one pull request, one execute entry; one commit holds all three reviews (#252).
		"three rounds in one commit, one entry": {set(set(eligible(), historyAt, `[{"sha":"`+sha+`"}]`), roundsAt, three()[roundsAt]), entries(1), 1, "3 review rounds"},
		"an earlier one's in one commit": {set(set(oneRound(twoPRs(), "added", bare), changesAt, `[{"sha":"`+a3+`"}]`), "repos/o/r/commits/"+a3,
			files(a3, "added docs/work/7/review-1.md", "added docs/work/7/review.md")), entries(1), 1, "3 review rounds"},
		"a commit that only deletes review.md": {set(oneRound(twoPRs(), "added", bare), "repos/o/r/commits/"+a3, files(a3, "removed docs/work/7/review.md")), entries(1), 0, ""},
		"another item's review":                {set(oneRound(twoPRs(), "added", bare), "repos/o/r/commits/"+a3, files(a3, "added docs/work/70/review.md")), entries(1), 0, ""},
		"another repo's pull request":          {set(twoPRs(), timelineAt, `[`+strings.Replace(linked(8, "null"), "o/r", "o/x", 1)+`,`+linked(9, "null")+`]`), entries(1), 0, ""},
		"an issue that names the item":         {set(twoPRs(), timelineAt, `[`+strings.Replace(linked(8, "null"), `"pull_request":{},`, "", 1)+`,`+linked(9, "null")+`]`), entries(1), 0, ""},
		"linked twice, counted once":           {set(oneRound(twoPRs(), "added", bare), timelineAt, `[`+linked(9, "null")+`,`+linked(9, "null")+`]`), entries(1), 0, ""},
		"this one isn't linked":                {set(eligible(), timelineAt, `[{"event":"labeled"}]`), entries(1), 1, "isn't linked"},
		"on the timeline's second page": {set(set(oneRound(twoPRs(), "added", bare), timelineAt, `[`+strings.TrimSuffix(strings.Repeat(`{"event":"labeled"},`, 100), ",")+`]`),
			strings.Replace(timelineAt, "&page=1", "&page=2", 1), `[`+linked(8, `"2026-12-22T00:00:00Z"`)+`,`+linked(9, "null")+`]`), entries(1), 1, "3 review rounds"},
		"a split item, 8 was an earlier planned PR": {oneRound(twoPRs(), "added", bare), entries(1) + split("2026-12-23T00:00:00Z"), 0, ""},
		"a split item, 8 was this planned PR's":     {oneRound(twoPRs(), "added", bare), entries(1) + split("2026-12-21T12:00:00Z"), 1, "for PR 2"},
	} {
		t.Run(name, func(t *testing.T) {
			c.answers[manifestAt] = c.manifest
			code, out, errs := eval(c.answers, checks{out: green})
			if code != c.code || !strings.Contains(errs, c.why) || (code == 1 && !strings.Contains(out, "rounds\tREFUSED")) {
				t.Fatalf("exit %d, want %d naming %q: %q, %q", code, c.code, c.why, out, errs)
			}
		})
	}
}

// Whatever of a linked pull request can't be read is unreadable, never a pass.
func TestLinkedUnreadable(t *testing.T) {
	commit := `{"sha":"` + a1 + `"},`
	for name, c := range map[string]struct{ at, old, now string }{
		"an event with no name":              {timelineAt, `[`, `[{},`},
		"a reference with no source":         {timelineAt, `[`, `[{"event":"cross-referenced"},`},
		"a pull request with no number":      {timelineAt, `"number":8,`, ``},
		"a pull request with no repo":        {timelineAt, `"full_name":"o/r"`, ``},
		"closed at no time":                  {timelineAt, `2026-12-22T00:00:00Z`, `yesterday`},
		"the commits missing":                {earlierAt, "", ""},
		"the commits null":                   {earlierAt, `[{"sha":"` + a1 + `"},{"sha":"` + a2 + `"},{"sha":"` + a3 + `"}]`, `null`},
		"the head missing":                   {headAt, "", ""},
		"no sha for the head":                {headAt, `"sha"`, `"x"`},
		"a head that isn't a commit of it":   {headAt, a3, c1},
		"a commit with no sha":               {earlierAt, `{"sha":"` + a1 + `"}`, `{}`},
		"the changes missing":                {changesAt, "", ""},
		"the changes null":                   {changesAt, `[{"sha":"` + a3 + `"},{"sha":"` + a2 + `"},{"sha":"` + c0 + `"}]`, `null`},
		"a full page of changes":             {changesAt, `[`, `[` + strings.Repeat(commit, 97)},
		"a change with no sha":               {changesAt, `{"sha":"` + c0 + `"}`, `{"sha":null}`},
		"a commit missing":                   {"repos/o/r/commits/" + a2, "", ""},
		"a commit with no files":             {"repos/o/r/commits/" + a2, `"files"`, `"x"`},
		"another commit":                     {"repos/o/r/commits/" + a2, a2, a1},
		"a file with no status":              {"repos/o/r/commits/" + a2, `,"status":"added"`, ``},
		"more files than a commit can list":  {"repos/o/r/commits/" + a2, `[`, `[` + strings.Repeat(`{"filename":"x","status":"added"},`, 299)},
		"more commits than GitHub ever says": {earlierAt, `[`, `[` + strings.Repeat(commit, 97)},
	} {
		t.Run(name, func(t *testing.T) {
			a := twoPRs()
			if c.old == "" {
				delete(a, c.at)
			} else if n := strings.Replace(a[c.at], c.old, c.now, 1); n == a[c.at] {
				t.Fatalf("the case changes nothing: %s", n)
			} else {
				a[c.at] = n
			}
			if name == "more commits than GitHub ever says" {
				full := `[` + strings.TrimSuffix(strings.Repeat(commit, 100), ",") + `]`
				a[strings.Replace(earlierAt, "&page=1", "&page=2", 1)] = full
				a[strings.Replace(earlierAt, "&page=1", "&page=3", 1)] = full
			}
			if code, out, errs := eval(a, checks{out: green}); code != 2 || !strings.Contains(out, "rounds\tUNREADABLE") {
				t.Fatalf("exit %d, %q, %q", code, out, errs)
			}
		})
	}
}
