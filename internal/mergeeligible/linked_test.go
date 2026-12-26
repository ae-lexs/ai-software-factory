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
	a4 = "a400000000000000000000000000000000000000"

	earlierAt = "repos/o/r/pulls/8/commits?per_page=100&page=1"
	ownAt     = "repos/o/r/pulls/9/commits?per_page=100&page=1"
)

// linked is the timeline's event for a pull request of o/r that names the
// item; closed is its closed_at, as JSON.
func linked(pr int, closed string) string {
	return fmt.Sprintf(`{"event":"cross-referenced","source":{"type":"issue","issue":{"number":%d,"closed_at":%s,"pull_request":{},"repository":{"full_name":"o/r"}}}}`, pr, closed)
}

func filesAt(sha string) string { return "repos/o/r/commits/" + sha + "?per_page=100&page=1" }
func textAt(sha string) string  { return "repos/o/r/contents/docs/work/7/review.md?ref=" + sha }

func shas(s ...string) string { return `[{"sha":"` + strings.Join(s, `"},{"sha":"`) + `"}]` }

// commit answers for a commit with that many parents, whose files are
// "status name" or "status name blob"; a review.md it writes says attempt.
func commit(a map[string]string, sha string, parents, attempt int, files ...string) map[string]string {
	var s []string
	for _, x := range files {
		f := append(strings.Fields(x), sha+x)
		s = append(s, fmt.Sprintf(`{"filename":%q,"status":%q,"sha":%q}`, f[1], f[0], f[2]))
		if strings.HasSuffix(f[1], "/review.md") {
			a[textAt(sha)] = fmt.Sprintf("---\ntype: review\nwork_item: o/r#7\nfindings: []\nattempt: %d\nverdict: pass\nsafety: []\n---\n", attempt)
		}
	}
	a[filesAt(sha)] = `{"sha":"` + sha + `","parents":` + shas(strings.Split(strings.TrimSuffix(strings.Repeat(parent+" ", parents), " "), " ")...) + `,"files":[` + strings.Join(s, ",") + `]}`
	return a
}

const added, modified = "added docs/work/7/review.md", "modified docs/work/7/review.md"

// twoPRs is eligible() with pull request 8 linked to the item too, closed
// after two review rounds: a1 is its code, a2 and a3 its reviews.
func twoPRs() map[string]string {
	a := eligible()
	a[timelineAt] = `[` + linked(8, `"2026-12-22T00:00:00Z"`) + `,` + linked(9, "null") + `]`
	a[earlierAt] = shas(a1, a2, a3)
	commit(a, a1, 1, 0, "modified main.go")
	commit(a, a2, 1, 1, added)
	commit(a, a3, 1, 2, "added docs/work/7/review-1.md", modified)
	return a
}

// oneRound makes pull request 9 show one round: one commit writes review.md,
// with status, and it says attempt 1. tree is the item's folder at its head.
func oneRound(a map[string]string, status, tree string) map[string]string {
	a[roundsAt] = `{"total_commits":1,"commits":[{"sha":"` + sha + `"}],"files":[{"filename":"docs/work/7/review.md","status":"` + status + `"}]}`
	a[historyAt] = `[{"sha":"` + sha + `"}]`
	a[commitAt] = `{"sha":"` + sha + `","parents":[{"sha":"` + parent + `"}],"files":[{"filename":"docs/work/7/review.md","status":"` + status + `"}]}`
	a[dirAt] = tree
	a[ownAt] = shas(sha)
	return commit(a, sha, 1, 1, status+" docs/work/7/review.md")
}

// oneEach has a round on 8, in a2, and a round on 9.
func oneEach() map[string]string {
	a := oneRound(twoPRs(), "added", bare)
	a[earlierAt] = shas(a1, a2)
	return a
}

const (
	bare = `[{"name":"review.md","type":"file"}]`
	kept = `[{"name":"review-1.md","type":"file"},{"name":"review.md","type":"file"}]`
)

// launched are the manifest's rows for n reviews that factory run launched.
func launched(n int) string {
	s := "\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n"
	for i := range n {
		at := fmt.Sprintf("2026-12-2%dT00:30:00Z", i+1)
		s += "| " + at + " | run (attempt) | attempt_started=" + at + " stage=review session=x |\n"
	}
	return s
}

// factory#256: the rounds of every pull request linked to the item count, so
// a revert or an overwrite of its review files doesn't lose them.
func TestRoundsAcrossLinkedPullRequests(t *testing.T) {
	split := func(when string) string {
		return "\nSplit plan: 2 PRs, 2026-12-20, https://github.com/o/r/issues/7#issuecomment-2\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| " + when + " | split (pr) | pr=2 |\n"
	}
	set := func(a map[string]string, at, v string) map[string]string { a[at] = v; return a }
	page2 := strings.Replace(timelineAt, "&page=1", "&page=2", 1)
	many := `[` + strings.TrimSuffix(strings.Repeat(`{"event":"labeled"},`, 100), ",") + `]`
	reverted := func() map[string]string { return oneRound(twoPRs(), "added", bare) }
	for name, c := range map[string]struct {
		answers  map[string]string
		manifest string
		code     int
		why      string
	}{
		// #253 review 2, F5: 8 was merged and reverted, so the tree holds only 9's review.
		"merged then reverted":               {reverted(), entries(2), 1, "3 review rounds"},
		"merged then reverted, the override": {reverted(), entries(2) + override(3), 0, ""},
		// F5: 8 stays on main, and 9 overwrites its review.md, keeping no copy.
		"review.md overwritten": {oneRound(twoPRs(), "modified", kept), entries(2), 1, "3 review rounds"},
		// B37: attempts 1 to 3 on one pull request, one execute entry; one commit holds all three reviews (#252).
		"three rounds in one commit, one entry": {set(set(eligible(), historyAt, shas(sha)), roundsAt, three()[roundsAt]), entries(1), 1, "3 review rounds"},
		"an earlier one's in one commit":        {commit(oneEach(), a2, 1, 1, "added docs/work/7/review-1.md", added), entries(1), 1, "3 review rounds"},
		"an earlier one's, renamed and copied":  {commit(oneEach(), a2, 1, 1, "renamed docs/work/7/review-1.md", "copied docs/work/7/review-2.md"), entries(1), 1, "3 review rounds"},
		"an earlier one's commits, no new file": {commit(commit(reverted(), a2, 1, 1, modified), a3, 1, 2, modified), entries(1), 1, "3 review rounds"},
		"a commit that only deletes review.md":  {commit(reverted(), a3, 1, 1, "removed docs/work/7/review.md"), entries(1), 0, ""},
		"another item's review":                 {commit(reverted(), a3, 1, 1, "added docs/work/70/review.md"), entries(1), 0, ""},
		"a file that isn't a review":            {commit(reverted(), a3, 1, 1, "added docs/work/7/review.md.bak", "added docs/work/7/review-1.md.bak"), entries(1), 0, ""},
		"another repo's pull request":           {set(reverted(), timelineAt, `[`+strings.Replace(linked(8, "null"), "o/r", "o/x", 1)+`,`+linked(9, "null")+`]`), entries(1), 0, ""},
		"an issue that names the item":          {set(reverted(), timelineAt, `[`+strings.Replace(linked(8, "null"), `"pull_request":{},`, "", 1)+`,`+linked(9, "null")+`]`), entries(1), 0, ""},
		"linked twice, counted once":            {set(oneEach(), timelineAt, `[`+linked(8, "null")+`,`+linked(9, "null")+`,`+linked(8, "null")+`,`+linked(9, "null")+`]`), entries(1), 0, ""},
		"this one isn't linked":                 {set(eligible(), timelineAt, `[{"event":"labeled"}]`), entries(1), 1, "isn't linked"},
		"on the timeline's third page": {set(set(set(reverted(), timelineAt, many), page2, many),
			strings.Replace(timelineAt, "&page=1", "&page=3", 1), `[`+linked(8, `"2026-12-22T00:00:00Z"`)+`,`+linked(9, "null")+`]`), entries(1), 1, "3 review rounds"},
		"a split item, 8 was an earlier planned PR": {reverted(), entries(1) + split("2026-12-23T00:00:00Z"), 0, ""},
		"a split item, 8 was this planned PR's":     {reverted(), entries(1) + split("2026-12-21T12:00:00Z"), 1, "for PR 2"},

		// Review 1 F1: a hand session ran two rounds and committed once, saying attempt 2.
		"an earlier one's attempt":          {commit(oneEach(), a2, 1, 2, added), entries(1), 1, "3 review rounds"},
		"this one's attempt, after a round": {set(commit(oneEach(), sha, 1, 2, added), reviewAt, attempt2), entries(1), 1, "3 review rounds"},
		"factory run's attempt, item-wide":  {set(commit(oneEach(), sha, 1, 2, added), reviewAt, attempt2), entries(2) + launched(2), 0, ""},
		"factory run's attempt, a third":    {set(commit(oneEach(), sha, 1, 3, added), reviewAt, strings.Replace(attempt2, "2", "3", 1)), entries(2) + launched(3), 1, "3 review rounds"},
		"an old review with no attempt":     {set(oneEach(), textAt(a2), "---\ntype: review\n---\n"), entries(1), 0, ""},
		"a split PR's attempt, no launch":   {set(commit(oneRound(eligible(), "added", bare), sha, 1, 3, added), reviewAt, strings.Replace(attempt2, "2", "3", 1)), entries(1) + split("2026-12-23T00:00:00Z"), 1, "for PR 2"},
		// Review 1 F2: 9 ran round 1 (a4), merged main keeping its review.md, then ran round 2.
		"a round behind a merge": {behindAMerge(), entries(1), 1, "3 review rounds"},
		"a merge that brings main's review": {func() map[string]string {
			a := commit(oneEach(), a2, 1, 1, added+" blob8")
			a[ownAt] = shas(a4, sha)
			return commit(a, a4, 2, 1, added+" blob8")
		}(), entries(1), 0, ""},
		"a merge that writes a review of its own": {func() map[string]string {
			a := commit(oneEach(), a2, 1, 1, added+" blob8")
			a[ownAt] = shas(a4, sha)
			return commit(a, a4, 2, 1, added+" blob9")
		}(), entries(1), 1, "3 review rounds"},
		// Review 1 F3: 8 was closed after a round, and 9 opened from the same branch.
		"a commit on both": {func() map[string]string {
			a := oneRound(twoPRs(), "added", bare)
			a[earlierAt], a[ownAt], a[historyAt] = shas(a1, a2), shas(a1, a2, sha), shas(sha, a2)
			a[roundsAt] = strings.Replace(strings.Replace(a[roundsAt], `"total_commits":1`, `"total_commits":3`, 1), `"commits":[`, `"commits":[{"sha":"`+a1+`"},{"sha":"`+a2+`"},`, 1)
			return set(commit(a, sha, 1, 2, modified), reviewAt, attempt2)
		}(), entries(1), 0, ""},
		"a commit with many files": {func() map[string]string {
			a := oneEach()
			a[filesAt(a2)] = `{"sha":"` + a2 + `","parents":[],"files":[` + strings.TrimSuffix(strings.Repeat(`{"filename":"x","status":"added","sha":"1"},`, 100), ",") + `]}`
			a[strings.Replace(filesAt(a2), "&page=1", "&page=2", 1)] = `{"sha":"` + a2 + `","parents":[],"files":[{"filename":"docs/work/7/review-1.md","status":"added","sha":"2"},{"filename":"docs/work/7/review-2.md","status":"added","sha":"3"}]}`
			return a
		}(), entries(1), 1, "3 review rounds"},
	} {
		t.Run(name, func(t *testing.T) {
			c.answers[manifestAt] = c.manifest
			code, out, errs := eval(before(c.answers), checks{out: green})
			if code != c.code || !strings.Contains(errs, c.why) || (code == 1 && !strings.Contains(out, "rounds\tREFUSED")) {
				t.Fatalf("exit %d, want %d naming %q: %q, %q", code, c.code, c.why, out, errs)
			}
		})
	}
}

const attempt2 = "---\ntype: review\nwork_item: o/r#7\nfindings: []\nattempt: 2\nverdict: pass\nsafety: []\n---\n"

// behindAMerge has a round on 8 and two on 9, the first of which its path
// history leaves out, as GitHub's does.
func behindAMerge() map[string]string {
	a := commit(oneEach(), a2, 1, 1, added+" blob8")
	a[ownAt] = shas(a4, a3, sha)
	commit(a, a4, 1, 1, added)
	commit(a, a3, 2, 1, modified+" blob8")
	a[roundsAt] = strings.Replace(strings.Replace(a[roundsAt], `"total_commits":1`, `"total_commits":3`, 1), `"commits":[`, `"commits":[{"sha":"`+a4+`"},{"sha":"`+a3+`"},`, 1)
	return a
}

// Whatever of a linked pull request can't be read is unreadable, never a pass.
func TestLinkedUnreadable(t *testing.T) {
	const file = `{"filename":"x","status":"added","sha":"1"},`
	for name, c := range map[string]struct{ at, old, now string }{
		"an event with no name":            {timelineAt, `[`, `[{},`},
		"a reference with no source":       {timelineAt, `[`, `[{"event":"cross-referenced"},`},
		"a pull request with no number":    {timelineAt, `"number":8,`, ``},
		"a pull request with no repo":      {timelineAt, `"full_name":"o/r"`, ``},
		"closed at no time":                {timelineAt, `2026-12-22T00:00:00Z`, `yesterday`},
		"the commits missing":              {earlierAt, "", ""},
		"the commits null":                 {earlierAt, shas(a1, a2, a3), `null`},
		"a commit with no sha":             {earlierAt, `{"sha":"` + a1 + `"}`, `{}`},
		"this one's commits, not its head": {ownAt, sha, a4},
		"a commit missing":                 {filesAt(a2), "", ""},
		"a commit with no files":           {filesAt(a2), `"files"`, `"x"`},
		"a commit with no parents":         {filesAt(a2), `"parents"`, `"x"`},
		"another commit":                   {filesAt(a2), `"sha":"` + a2 + `","parents"`, `"sha":"` + a1 + `","parents"`},
		"a file with no status":            {filesAt(a2), `"status":"added"`, `"x":1`},
		"a review file with no sha":        {filesAt(a2), `"added","sha"`, `"added","x"`},
		"the second page of files missing": {filesAt(a2), `"files":[`, `"files":[` + strings.Repeat(file, 99)},
		"a review's text missing":          {textAt(a2), "", ""},
		"a review with no frontmatter":     {textAt(a2), "---\n", ""},
		"a review with a null attempt":     {textAt(a2), "attempt: 1", "attempt: null"},
		"a review whose attempt isn't one": {textAt(a2), "attempt: 1", "attempt: one"},
		"a review whose attempt is 0":      {textAt(a2), "attempt: 1", "attempt: 0"},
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
			unreadable(t, a)
		})
	}
	// Past what GitHub lists: page after full page.
	for name, c := range map[string]struct {
		at, body string
		pages    int
	}{
		"as many commits as GitHub lists": {earlierAt, `[` + strings.TrimSuffix(strings.Repeat(`{"sha":"`+a1+`"},`, 100), ",") + `]`, 3},
		"as many files as GitHub lists":   {filesAt(a2), `{"sha":"` + a2 + `","parents":[],"files":[` + strings.TrimSuffix(strings.Repeat(file, 100), ",") + `]}`, 30},
		"a timeline past its limit":       {timelineAt, `[` + linked(9, "null") + strings.Repeat(`,{"event":"labeled"}`, 99) + `]`, 50},
	} {
		t.Run(name, func(t *testing.T) {
			a := twoPRs()
			for i := range c.pages {
				a[strings.Replace(c.at, "&page=1", fmt.Sprintf("&page=%d", i+1), 1)] = c.body
			}
			if name == "a timeline past its limit" { // readable, if it were asked for
				a[strings.Replace(c.at, "&page=1", "&page=51", 1)] = `[]`
			}
			unreadable(t, a)
		})
	}
}

func unreadable(t *testing.T, a map[string]string) {
	t.Helper()
	if code, out, errs := eval(a, checks{out: green}); code != 2 || !strings.Contains(out, "rounds\tUNREADABLE") {
		t.Fatalf("exit %d, %q, %q", code, out, errs)
	}
}

// before adds the answers attempt 1's code asks for: 8's head, the path
// history as GitHub simplifies it, and each commit. Red only.
func before(a map[string]string) map[string]string {
	a["repos/o/r/pulls/8"] = `{"head":{"sha":"` + a3 + `"}}`
	if !strings.Contains(a[earlierAt], a3) {
		a["repos/o/r/pulls/8"] = `{"head":{"sha":"` + a2 + `"}}`
	}
	for _, h := range []string{a2, a3} {
		a["repos/o/r/commits?sha="+h+"&path=docs/work/7&per_page=100"] = a[earlierAt]
	}
	for _, c := range []string{a1, a2, a3} {
		a["repos/o/r/commits/"+c] = a[filesAt(c)]
	}
	return a
}
