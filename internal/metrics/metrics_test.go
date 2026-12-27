package metrics

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

var now = time.Date(2026, 3, 29, 12, 0, 0, 0, time.UTC)

// world is a factory clone, a repo with a clone, and its records. o/app is
// merged to main; o/dep has a deploy train. Both have the same work root rules.
type world struct {
	t     *testing.T
	d     string
	pages map[string]string // cursor: GitHub's answer
	err   error
}

func newWorld(t *testing.T) *world {
	t.Helper()
	w := &world{t: t, d: t.TempDir()}
	w.write("factory/deploys.yaml", "deploys:\n  - repo: o/dep\n    environment: dev\n    paths: [cmd]\n")
	w.write("config", "FACTORY_REPOS=(\n  \"o/app|"+w.d+"/app/work|"+w.d+"/clone\"\n  \"o/dep|"+w.d+"/dep/work|"+w.d+"/clone\"\n)\n")
	w.write("app/work/README.md", "not an item\n")
	w.write("dep/work/README.md", "not an item\n")
	w.write("dep/env/dev.md", "---\ntype: environment\nschema_version: 1\nproject: o/dep\nenvironment: dev\nevents: ../metrics/deploys.csv\nwindow: null\nnext_window: null\n---\n")
	w.git(".", "init", "-q", "-b", "main", "origin")
	w.commit("cmd/first", "2026-01-01T00:00:00Z")
	w.git(".", "clone", "-q", "origin", "clone")
	w.merged()
	return w
}

func (w *world) write(name, body string) {
	w.t.Helper()
	p := filepath.Join(w.d, name)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		w.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil { //nolint:gosec // G703: a test's own folder
		w.t.Fatal(err)
	}
}

func (w *world) git(dir string, args ...string) string {
	w.t.Helper()
	return w.gitAt(dir, "2026-01-01T00:00:00Z", args...)
}

func (w *world) gitAt(dir, at string, args ...string) string {
	w.t.Helper()
	args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)
	c := exec.CommandContext(context.Background(), "git", args...) //nolint:gosec // G204: a test's own arguments
	c.Dir = filepath.Join(w.d, dir)
	c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_SYSTEM=/dev/null", "GIT_AUTHOR_DATE="+at, "GIT_COMMITTER_DATE="+at)
	out, err := c.CombinedOutput()
	if err != nil {
		w.t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// commit puts a file on origin's main at a time.
func (w *world) commit(path, at string) string {
	w.t.Helper()
	w.write("origin/"+path, path+at)
	w.git("origin", "add", "-A")
	w.gitAt("origin", at, "commit", "-q", "--no-verify", "-m", path)
	return w.git("origin", "rev-parse", "HEAD")
}

func pr(n int, commit, first, merged string) string {
	return fmt.Sprintf(`{"number":%d,"mergedAt":%q,"mergeCommit":{"oid":%q},"commits":{"nodes":[{"commit":{"authoredDate":%q}}]}}`, n, merged, commit, first)
}

func page(next string, prs ...string) string {
	return fmt.Sprintf(`{"data":{"repository":{"pullRequests":{"pageInfo":{"hasNextPage":%t,"endCursor":%q},"nodes":[%s]}}}}`, next != "", next, strings.Join(prs, ","))
}

func (w *world) merged(prs ...string) { w.pages = map[string]string{"": page("", prs...)} }

func (w *world) events(rows ...string) {
	w.t.Helper()
	w.write("dep/metrics/deploys.csv", "id,repo,environment,commit,previous_commit,started,finished,outcome,items,window\n"+strings.Join(rows, "\n")+"\n")
}

func deploy(commit, finished, outcome string) string {
	return "x,o/dep,dev," + commit + ",,2026-01-01T00:00:00Z," + finished + "," + outcome + ",#1,w"
}

// item is a finished item with one claim over its stages; stages are
// "name entered left [why it was sent back]", with hh:mm on 20 March.
func (w *world) item(repo string, n int, head string, stages ...string) {
	w.t.Helper()
	at := func(s string) string { return "2026-03-20T" + s + ":00Z" }
	b := fmt.Sprintf("---\nid: %d\ntitle: \"SECRET\"\nrepo: o/%s\nissue: https://github.com/o/%s/issues/%d\n%sstages:\n", n, repo, repo, n, head)
	first, last := "", ""
	for _, s := range stages {
		f := strings.SplitN(s, " ", 4)
		b += "  - name: " + f[0] + "\n    entered: " + at(f[1]) + "\n    left: " + at(f[2]) + "\n"
		if len(f) == 4 {
			b += "    reopened: \"" + f[3] + "\"\n"
		}
		if first == "" {
			first = f[1]
		}
		last = f[2]
	}
	b += "---\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| " + at(first) + " | x | Claimed by session `s`. |\n| " + at(last) + " | x | Released by session `s`. |\n"
	w.write(fmt.Sprintf("%s/work/%d/manifest.md", repo, n), b)
}

const done = "stage: done\nclosed_as: completed\n"

// review writes a review; findings are "id severity kind status".
func (w *world) review(name string, n, attempt int, created string, findings ...string) {
	w.t.Helper()
	b := fmt.Sprintf("---\ntype: review\nwork_item: o/app#%d\ncreated: %s\nattempt: %d\nfindings:\n", n, created, attempt)
	rows := ""
	for _, s := range findings {
		f := strings.Fields(s)
		b += fmt.Sprintf("  - {id: %s, severity: %s, kind: %s, status: %s}\n", f[0], f[1], f[2], f[3])
		rows += fmt.Sprintf("| %s | %s | **What %s says** of round %d | seen |\n", f[0], f[1], f[0], attempt)
	}
	if len(findings) == 0 {
		b = strings.Replace(b, "findings:", "findings: []", 1)
	}
	w.write(fmt.Sprintf("app/work/%d/%s", n, name), b+"---\n\n"+rows)
}

func (w *world) run(args ...string) (code int, stdout, stderr string) {
	w.t.Helper()
	var out, errs bytes.Buffer
	code = Run(context.Background(), args, Opts{
		Clone: filepath.Join(w.d, "factory"), Env: mapEnv{"FACTORY_CONFIG": filepath.Join(w.d, "config"), "HOME": w.d}, Now: now,
		Merged: func(_ context.Context, _, cursor string) ([]byte, error) { return []byte(w.pages[cursor]), w.err },
	}, &out, &errs)
	return code, out.String(), errs.String()
}

func (w *world) want(code int, args string, has ...string) string {
	w.t.Helper()
	got, out, errs := w.run(strings.Fields(args)...)
	bad := got != code
	for _, h := range has {
		if !strings.Contains(out+errs, h) {
			bad = true
			w.t.Errorf("no %q", h)
		}
	}
	if bad {
		w.t.Fatalf("exit %d, want %d\nstdout:\n%s\nstderr:\n%s", got, code, out, errs)
	}
	return out
}

// Four merges over two pages, one before the period and one commit with no
// pull request. #11 is repaired twice, #12's repair hasn't merged.
func TestDoraByMerge(t *testing.T) {
	w := newWorld(t)
	var c []string
	for _, at := range []string{"2026-02-01T00:00:00Z", "2026-03-10T10:00:00Z", "2026-03-10T20:00:00Z", "2026-03-12T10:00:00Z", "2026-03-13T00:00:00Z"} {
		c = append(c, w.commit("x"+at, at))
	}
	w.pages = map[string]string{
		"":   page("p2", pr(14, c[3], "2026-03-12T07:00:00Z", c14), pr(12, c[2], "2026-03-10T19:00:00Z", "2026-03-10T20:00:00Z")),
		"p2": page("", pr(11, c[1], "2026-03-10T08:00:00Z", "2026-03-10T10:00:00Z"), pr(10, c[0], "2026-01-31T00:00:00Z", "2026-02-01T00:00:00Z")),
	}
	w.item("app", 1, done+"pr: https://github.com/o/app/pull/12\nrepairs: o/app#11\n", "execute 10:00 11:00")
	w.item("app", 2, done+"pr: https://github.com/o/app/pull/14\nrepairs: O/app#11\n", "execute 10:00 11:00")
	w.item("app", 3, "stage: execute\npr: null\nrepairs: o/app#12\n", "execute 10:00 11:00")
	w.item("app", 4, done+"pr: https://github.com/o/app/pull/11\nrepairs: o/app#10\n", "execute 10:00 11:00")
	w.want(0, "dora o/app",
		"## o/app, 2026-03-01 to 2026-03-29 (28 days)", "A deployment here is a merge to main.",
		"| Deployment frequency | 3, 0.8 a week, on 2 days |",
		"| Lead time for changes | median 2 h 00 min, 90th percentile 3 h 00 min, over 3 |",
		"| Change failure rate | at least 2 of 3 (67%) |",
		"| Time to restore | median 2.0 days, 90th percentile 2.0 days, over 1; not restored: 1 |",
		"- Commits that reached main with no pull request, not measured: 1.",
		"Items that do, over all time: 4.")
	w.want(0, "dora --days 60 o/app", "| Change failure rate | at least 3 of 4 (75%) |")
}

const c14 = "2026-03-12T10:00:00Z"

// A train's keys come from its events: a deploy fails and the next good one
// restores it, a last one is still down, and each change's lead time ends at
// the first good deploy that holds it.
func TestDoraByDeploy(t *testing.T) {
	w := newWorld(t)
	first := w.git("origin", "rev-parse", "HEAD")
	a := w.commit("cmd/a", "2026-03-10T10:00:00Z")
	docs := w.commit("docs/x", "2026-03-10T11:00:00Z")
	b := w.commit("cmd/b", "2026-03-11T10:00:00Z")
	late := w.commit("cmd/c", "2026-03-12T10:00:00Z")
	w.merged(pr(1, first, "2026-03-02T00:00:00Z", "2026-03-02T01:00:00Z"), pr(2, a, "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"),
		pr(3, docs, "2026-03-10T09:00:00Z", "2026-03-10T11:00:00Z"), pr(4, b, "2026-03-11T09:00:00Z", "2026-03-11T10:00:00Z"), pr(5, late, "2026-03-12T09:00:00Z", "2026-03-12T10:00:00Z"))
	w.events(deploy(b, "2026-03-11T13:00:00Z", "success"), deploy(first, "2026-03-05T00:00:00Z", "success"),
		deploy(a, "2026-03-10T11:00:00Z", "success"), deploy(b, "2026-03-11T12:30:00Z", "failed"), deploy(b, "2026-03-13T00:00:00Z", "stopped"))
	w.item("dep", 1, done+"pr: https://github.com/o/dep/pull/4\nrepairs: o/dep#2\n", "execute 10:00 11:00")
	w.want(0, "dora o/dep", "A deployment here is a deploy to dev.",
		"| Deployment frequency | 3, 0.8 a week, on 3 days |",
		"| Lead time for changes | median 3 h 00 min, 90th percentile 4 h 00 min, over 2 |",
		"| Change failure rate | 2 of 5 (40%) |",
		"| Time to restore | median 30 min, 90th percentile 30 min, over 1; not restored: 1 |",
		"| Changes repaired after their merge | at least 1 of 5 (20%); time to repair: median 24 h 00 min,",
		"- Lead time is over the 2 changes a deploy of the period took out first. Of the 5 merged in the period, 2 are among them; 1 were in the first good deploy on record, so when they went out isn't known; 2 touch nothing a deploy takes, or aren't deployed.")
}

// A deploy from before the period still says which changes it held.
func TestDoraEarlierDeploy(t *testing.T) {
	w := newWorld(t)
	first := w.git("origin", "rev-parse", "HEAD")
	a := w.commit("cmd/a", "2026-03-10T10:00:00Z")
	w.merged(pr(2, a, "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"))
	w.events(deploy(first, "2026-01-05T00:00:00Z", "success"), deploy(a, "2026-03-10T11:00:00Z", "success"))
	w.want(0, "dora o/dep", "| Deployment frequency | 1, ", "over 1 |", "| Change failure rate | 0 of 1 (0%) |", "| Time to restore | none to measure |",
		"| Changes repaired after their merge | not known: no item says that it repairs one of these |")
	w.want(0, "dora o/app", "| Change failure rate | not known: no item says that it repairs one of these |", "| Time to restore | not known: ")
}

func TestRework(t *testing.T) {
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00", "review 11:00 11:30 F1 is wrong", "execute 11:30 12:00", "review 12:00 12:30")
	w.item("app", 2, done, "execute 10:00 10:30", "review 10:30 10:45 planned PR 2 of 2, after PR 1's merge", "execute 10:45 11:30")
	w.item("app", 3, "stage: done\nclosed_as: wont-do\n", "execute 10:00 11:00 dropped")
	w.item("app", 4, done, "context 10:00 11:00")
	out := w.want(0, "dora o/app", "| Rework: finished items sent back | 1 of 2 (50%) |", "| Rework: time in a stage's later visits | 25% of 4 h held |",
		"| Change failure rate | none to measure |", "| Lead time for changes | none to measure |")
	if strings.Contains(out, "SECRET") || strings.Contains(out, "F1 is wrong") || strings.Contains(out, w.d) {
		t.Errorf("dora shows the notes' words:\n%s", out)
	}
	w.want(0, "corrections o/app", "### Sent back: 2\n", "- #1, review, 2026-03-20: F1 is wrong", "- #3, execute, 2026-03-20: dropped")
}

// An item from before the claims still counts as finished, and as sent back.
func TestReworkWithoutClaims(t *testing.T) {
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00", "review 11:00 11:30 F1", "execute 11:30 12:00")
	p := filepath.Join(w.d, "app/work/1/manifest.md")
	b, err := os.ReadFile(p) //nolint:gosec // G304: a test's own file
	if err != nil {
		t.Fatal(err)
	}
	w.write("app/work/1/manifest.md", strings.ReplaceAll(strings.ReplaceAll(string(b), "Claimed by", "Noted by"), "Released by", "Noted by"))
	w.want(0, "dora o/app", "| Rework: finished items sent back | 1 of 1 (100%) |", "later visits | not known |", "- Finished items with no claim on record, so no time held: 1.")
}

func TestGatePrecision(t *testing.T) {
	w := newWorld(t)
	for n := 1; n <= 7; n++ {
		w.item("app", n, done, "execute 10:00 11:00")
	}
	day := "2026-03-20"
	// 1: one fixed, one not; review.md is the last one, kept by its number too.
	w.review("review-1.md", 1, 1, day, "F1 critical fail-open open", "F2 important other open", "F3 nice-to-have other open")
	w.review("review-2.md", 1, 2, day, "F1 critical fail-open fixed", "F2 important other open", "F3 nice-to-have other fixed")
	w.review("review.md", 1, 2, day, "F1 critical fail-open fixed", "F2 important other open", "F3 nice-to-have other fixed")
	// 2: not fixed, then no stop.
	w.review("review-1.md", 2, 1, day, "F1 important test-gap open")
	w.review("review.md", 2, 2, day, "F1 important test-gap deferred")
	// 3: the next review doesn't name it.
	w.review("review-1.md", 3, 1, day, "F1 important test-gap open")
	w.review("review.md", 3, 2, day)
	// 4: two pull requests of a split item, each with its own rounds.
	w.review("review-pr1-1.md", 4, 1, day, "F1 important other open")
	w.review("review-pr2-1.md", 4, 1, day, "F1 important other fixed")
	// 5: another time. 6: no list. 7: nothing blocks.
	w.review("review-1.md", 5, 1, "2026-01-20", "F1 important other open")
	w.write("app/work/6/review-1.md", "---\ntype: review\nwork_item: o/app#6\ncreated: 2026-03-20\n---\n")
	w.review("review.md", 7, 1, day, "F1 nice-to-have other open")
	w.want(0, "dora o/app",
		"| Gate precision: review stops known to have led to a fix | at least 1 of 5 (20%) |",
		"- Of the other review stops, 2 have no later review, and 2 have one that doesn't say a finding of theirs was fixed. Reviews with no findings list, not read: 1.")
	out := w.want(0, "corrections o/app",
		"### fail-open: 1 findings, 1 items\n\n- #1 F1, fixed: What F1 says of round 1",
		"### test-gap: 2 findings, 2 items\n\n- #2 F1, deferred:", "- #3 F1, the next review doesn't say:",
		"- #1 F2, the next review doesn't say:", "- #1 F2, open:", "- #4 pr1 F1, open:", "- #4 pr2 F1, fixed:",
		"Reviews with no findings list, not read: 1.")
	if strings.Contains(out, "F3") {
		t.Errorf("a nice-to-have finding is listed:\n%s", out)
	}
}

// K1: a record that can't be trusted is named, and the rest still counts.
func TestBadRecords(t *testing.T) {
	for name, x := range map[string]struct {
		spoil func(w *world)
		want  string
	}{
		"a manifest that isn't one":  {func(w *world) { w.write("app/work/2/manifest.md", "x\n") }, "o/app#2: "},
		"no manifest":                {func(w *world) { w.write("app/work/2/spec.md", "x\n") }, "o/app#2: "},
		"another item's manifest":    {func(w *world) { w.item("app", 3, done, "execute 10:00 11:00"); w.move("app/work/3", "app/work/2") }, "o/app#2: its manifest is o/app#3's"},
		"repairs an issue elsewhere": {func(w *world) { w.item("app", 2, done+"repairs: o/dep#1\n", "execute 10:00 11:00") }, `repairs "o/dep#1" is not a pull request of o/app`},
		"repairs what never merged":  {func(w *world) { w.item("app", 2, done+"repairs: o/app#99\n", "execute 10:00 11:00") }, "it repairs #99, which isn't a pull request merged to main"},
		"repairs what came after": {func(w *world) {
			w.item("app", 2, done+"pr: https://github.com/o/app/pull/8\nrepairs: o/app#9\n", "execute 10:00 11:00")
		}, "it repairs #9, which merged after it"},
		"a review of another item": {func(w *world) {
			w.review("review.md", 1, 1, "2026-03-20")
			w.move("app/work/1/review.md", "app/work/2/review.md")
			w.item("app", 2, done, "execute 10:00 11:00")
		}, "o/app#2: review.md: "},
		"a review with a bad finding":  {func(w *world) { w.review("review.md", 1, 1, "2026-03-20", "F1 huge other open") }, `severity "huge"`},
		"a review with no created day": {func(w *world) { w.review("review.md", 1, 1, "soon") }, "its created date"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.merged(pr(8, strings.Repeat("a", 40), "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"), pr(9, strings.Repeat("b", 40), "2026-03-10T09:00:00Z", "2026-03-10T11:00:00Z"))
			w.item("app", 1, done, "execute 10:00 11:00")
			x.spoil(w)
			w.want(1, "dora o/app", x.want, "| Deployment frequency | 2, ")
		})
	}
}

// The factory's reviews use an id again for a new finding (#12 review 1, F1).
func TestIDsUsedAgain(t *testing.T) {
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	day := "2026-03-20"
	w.review("review-1.md", 1, 1, day, "F1 important fail-open open")
	w.review("review-2.md", 1, 2, day, "F1 important test-gap open")
	w.review("review.md", 1, 3, day, "F1 important test-gap fixed")
	w.want(0, "dora o/app", "| at least 1 of 2 (50%) |", "0 have no later review, and 1 have one that doesn't say")
	w.want(0, "corrections o/app", "### fail-open: 1 findings, 1 items\n\n- #1 F1, the next review doesn't say: What F1 says of round 1",
		"### test-gap: 1 findings, 1 items\n\n- #1 F1, fixed: What F1 says of round 2")
}

// The last review kept twice, one copy edited since, is one review; a review
// under a name that isn't one is counted as not read (F5, F10).
func TestReviewFiles(t *testing.T) {
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	w.review("review-1.md", 1, 1, "2026-03-20", "F1 important other open")
	w.review("review.md", 1, 1, "2026-03-21", "F1 important other open")
	w.review("review-attempt-3.md", 1, 3, "2026-03-20", "F1 important other open")
	w.want(0, "dora o/app", "| not known: no later review says so, over 1 |", "Review files with another name, not read: 1.")
}

// change edits a file of the world.
func (w *world) change(name, from, to string) {
	w.t.Helper()
	b, err := os.ReadFile(filepath.Join(w.d, name)) //nolint:gosec // G304: a test's own file
	if err != nil {
		w.t.Fatal(err)
	}
	if !strings.Contains(string(b), from) {
		w.t.Fatalf("%s has no %q", name, from)
	}
	w.write(name, strings.Replace(string(b), from, to, 1))
}

// diff gives a review its Diff line.
func (w *world) diff(name, says string) {
	w.t.Helper()
	w.change(name, "---\n\n", "---\n\n**Spec source:** the issue. **Diff:** "+says+", `main...abc`.\n\n")
}

const pair = "Review stops read with a later review where one of the two doesn't name its pull request, so it may be another's: "

// #215's two reviews are about two pull requests, and F1 is another finding in
// each (#278). The first case is that record; the others have no names.
func TestAnotherFindingUnderTheID(t *testing.T) {
	for name, x := range map[string]struct {
		first, second, prs string
		listed             []string
	}{
		"#215": {"F1 important claim-without-proof open", "F1 important fail-open fixed,F2 important claim-without-proof fixed", "216 217",
			[]string{"### claim-without-proof: 2 findings", "- #1 F1, open:", "- #1 F2, fixed:", "### fail-open: 1 findings", "- #1 F1, fixed: What F1 says of round 2"}},
		"another kind": {"F1 important claim-without-proof open", "F1 important fail-open fixed", "",
			[]string{"- #1 F1, the next review doesn't say:", "### fail-open: 1 findings"}},
		"another severity": {"F1 critical fail-open open", "F1 important fail-open fixed", "",
			[]string{"### fail-open: 2 findings", "- #1 F1, the next review doesn't say:", "- #1 F1, fixed: What F1 says of round 2"}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.item("app", 1, done, "execute 10:00 11:00")
			w.review("review-1.md", 1, 1, "2026-03-20", x.first)
			w.review("review.md", 1, 2, "2026-03-20", strings.Split(x.second, ",")...)
			if a, b, ok := strings.Cut(x.prs, " "); ok {
				w.diff("app/work/1/review-1.md", "PR #"+a)
				w.diff("app/work/1/review.md", "PR #"+b)
			}
			w.want(0, "dora o/app", "| not known: no later review says so, over 1 |")
			w.want(0, "corrections o/app", x.listed...)
		})
	}
}

// Rounds are paired within one pull request, past another's in between, and a
// pair that may be of two is counted (#278, F5).
func TestRoundsOfOnePullRequest(t *testing.T) {
	const open, fixed = "F1 important other open", "F1 important other fixed"
	for name, x := range map[string]struct {
		a, b string // what each round's Diff line says
		want []string
	}{
		"the same":           {"PR #5", "PR #5", []string{"at least 1 of 1", "0 have no later review"}},
		"the same, as a URL": {"PR https://github.com/o/app/pull/5", "PR [#5](https://github.com/o/app/pull/5)", []string{"at least 1 of 1"}},
		"another":            {"PR #5", "PR #6", []string{"not known: no later review says so, over 1", "1 have no later review"}},
		"one not named":      {"PR #5", "the pull request for #1", []string{"at least 1 of 1", pair + "1."}},
		"an issue's number":  {"PR for #1", "PR for #2", []string{"at least 1 of 1", pair + "1."}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.item("app", 1, done, "execute 10:00 11:00")
			w.review("review-1.md", 1, 1, "2026-03-20", open)
			w.review("review-2.md", 1, 2, "2026-03-20", fixed)
			w.diff("app/work/1/review-1.md", x.a)
			w.diff("app/work/1/review-2.md", x.b)
			out := w.want(0, "dora o/app", x.want...)
			if strings.Contains(out, pair) != strings.Contains(strings.Join(x.want, ""), pair) {
				t.Errorf("the count of unsure pairs:\n%s", out)
			}
		})
	}
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	for i, x := range []struct{ pr, finding string }{{"5", open}, {"6", open}, {"5", fixed}} {
		name := fmt.Sprintf("review-%d.md", i+1)
		w.review(name, 1, i+1, "2026-03-20", x.finding)
		w.diff("app/work/1/"+name, "PR #"+x.pr)
	}
	w.want(0, "dora o/app", "| at least 1 of 2 (50%) |", "1 have no later review, and 0 have one")
	out := w.want(0, "corrections o/app", "### other: 2 findings, 1 items", "- #1 F1, fixed: What F1 says of round 1", "- #1 F1, open: What F1 says of round 2")
	if strings.Contains(out, "of round 3") {
		t.Errorf("the finding that round 3 closes is listed again:\n%s", out)
	}
	// A split item's file names say which pull request, so nothing is unsure.
	w = newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	w.review("review-pr2-1.md", 1, 1, "2026-03-20", open)
	w.review("review-pr2-2.md", 1, 2, "2026-03-20", fixed)
	if out := w.want(0, "dora o/app", "at least 1 of 1"); strings.Contains(out, pair) {
		t.Errorf("unsure of a named one:\n%s", out)
	}
}

// An exact copy is one review, also with no attempt; the reviews of two pull
// requests are two, whatever they say (#278, N1).
func TestCopiesOfAReview(t *testing.T) {
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	for _, name := range []string{"review-1.md", "review.md"} {
		w.review(name, 1, 1, "2026-03-20", "F1 important other open")
		w.change("app/work/1/"+name, "attempt: 1\n", "")
	}
	w.want(0, "dora o/app", "over 1 |", "1 have no later review")

	w = newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	w.review("review-1.md", 1, 1, "2026-03-20", "F1 important other open")
	w.review("review.md", 1, 1, "2026-03-20", "F1 important other open")
	w.diff("app/work/1/review-1.md", "PR #5")
	w.diff("app/work/1/review.md", "PR #6")
	w.want(0, "dora o/app", "over 2 |", "2 have no later review")

	// An edited copy under the other form of name, as #141 has.
	w = newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	w.review("review-1c-2.md", 1, 2, "2026-03-20", "F1 important other open")
	w.review("review-pr196-2.md", 1, 2, "2026-03-21", "F1 important other open")
	w.diff("app/work/1/review-1c-2.md", "PR #196")
	w.diff("app/work/1/review-pr196-2.md", "PR #196")
	w.want(0, "dora o/app", "over 1 |", "1 have no later review")
}

// The pull request is the one the review's own Diff line names, not one that a
// finding quotes (#278, review 1 F1).
func TestQuotedDiffLine(t *testing.T) {
	for name, x := range map[string]struct{ own, want string }{
		"its own names none": {"**Diff:** the pull request for #1, `main...abc`.\n", "at least 1 of 1"},
		"it has none":        {"", "at least 1 of 1"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.item("app", 1, done, "execute 10:00 11:00")
			w.review("review-1.md", 1, 1, "2026-03-20", "F1 important other open")
			w.review("review-2.md", 1, 2, "2026-03-20", "F1 important other fixed")
			w.diff("app/work/1/review-1.md", "PR #5")
			w.change("app/work/1/review-2.md", "---\n\n", "---\n\n# Review\n\n"+x.own+"\n## Findings\n\nThe earlier one says **Diff:** PR #9.\n\n")
			w.want(0, "dora o/app", x.want, "0 have no later review", pair+"1.")
		})
	}
}

// One review kept under two forms of name belongs to both, and two forms are
// one pull request's when both name it (#278, review 1 F2, F5).
func TestTwoFormsOfName(t *testing.T) {
	const open, fixed = "F1 important other open", "F1 important other fixed"
	for name, x := range map[string]struct {
		files []string // "name attempt pull-request finding"
		want  []string
	}{
		"a copy, then a round under the second form": {[]string{"review-1.md 1 0 " + open, "review-pr2-1.md 1 0 " + open, "review-pr2-2.md 2 0 " + fixed}, []string{"at least 1 of 1"}},
		"a copy, then a round under the first form":  {[]string{"review-1.md 1 0 " + open, "review-pr2-1.md 1 0 " + open, "review-2.md 2 0 " + fixed}, []string{"at least 1 of 1", pair + "1."}},
		"rounds under two forms, both named":         {[]string{"review-pr2-1.md 1 5 " + open, "review.md 2 5 " + fixed}, []string{"at least 1 of 1", "0 have no later review"}},
		"rounds under two forms, one not named":      {[]string{"review-pr2-1.md 1 5 " + open, "review.md 2 0 " + fixed}, []string{"over 1 |", "1 have no later review"}},
		"one form, two pull requests":                {[]string{"review-pr2-1.md 1 5 " + open, "review-pr2-2.md 2 6 " + fixed}, []string{"over 1 |", "1 have no later review"}},
		"equal lists, one not named":                 {[]string{"review-1.md 1 5 " + open, "review.md 1 0 " + open}, []string{"over 2 |", pair + "1."}},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.item("app", 1, done, "execute 10:00 11:00")
			for _, f := range x.files {
				s := strings.SplitN(f, " ", 4)
				w.review(s[0], 1, int(s[1][0]-'0'), "2026-03-20", s[3])
				if s[2] != "0" {
					w.diff("app/work/1/"+s[0], "PR #"+s[2])
				}
			}
			w.want(0, "dora o/app", x.want...)
		})
	}
}

// A finding is left out of the list only when its pair is sure, or counted as
// unsure (#278, review 1 F4).
func TestLeftOutOnlyWhenCounted(t *testing.T) {
	for says, n := range map[string]int{"PR #5": 1, "the pull request for #1": 2} {
		w := newWorld(t)
		w.item("app", 1, done, "execute 10:00 11:00")
		w.review("review-1.md", 1, 1, "2026-03-20", "F1 important other fixed")
		w.review("review-2.md", 1, 2, "2026-03-20", "F1 important other fixed")
		w.diff("app/work/1/review-1.md", "PR #5")
		w.diff("app/work/1/review-2.md", says)
		w.want(0, "corrections o/app", fmt.Sprintf("### other: %d findings, 1 items", n))
	}
}

// What a repair's record leaves out is said (#278, N2, N3).
func TestRepairsLeftOut(t *testing.T) {
	const dropped, unmatched = "Items that say so but were closed without finishing, so not counted: ", "Finished repairs whose own pull request isn't one merged to main, so their time isn't known: "
	merges := []string{pr(8, strings.Repeat("a", 40), "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"), pr(9, strings.Repeat("c", 40), "2026-03-11T09:00:00Z", "2026-03-11T10:00:00Z")}
	for name, x := range map[string]struct {
		head, want string
	}{
		"won't do":               {"stage: done\nclosed_as: wont-do\n", dropped + "1."},
		"merged into another":    {"stage: done\nclosed_as: merged\n", dropped + "1."},
		"a duplicate":            {"stage: done\nclosed_as: duplicate\n", dropped + "1."},
		"no pull request":        {done, unmatched + "1."},
		"one that isn't merged":  {done + "pr: https://github.com/o/app/pull/99\n", unmatched + "1."},
		"not finished":           {"stage: execute\n", ""},
		"finished, as it should": {done + "pr: https://github.com/o/app/pull/9\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.merged(merges...)
			w.item("app", 1, x.head+"repairs: o/app#8\n", "execute 10:00 11:00")
			out := w.want(0, "dora o/app", x.want)
			for _, line := range []string{dropped, unmatched} {
				if strings.Contains(out, line) != strings.HasPrefix(x.want, line) {
					t.Errorf("%q in\n%s", line, out)
				}
			}
		})
	}
}

// Both commands count what they didn't read (#278, F10, N6).
func TestNotReadIsCounted(t *testing.T) {
	w := newWorld(t)
	w.item("app", 1, done, "execute 10:00 11:00")
	w.review("prep/review-1.md", 1, 1, "2026-03-20", "F1 important other open")
	w.review("prep/deep/review.md", 1, 2, "2026-03-20", "F1 important other open")
	w.review("prep/review-2.md", 1, 2, "2025-03-20", "F1 important other open")
	w.review("review-attempt-3.md", 1, 3, "2026-03-20", "F1 important other open")
	w.review("review-attempt-2.md", 1, 2, "2025-03-20", "F1 important other open")
	w.write("app/work/1/review-notes.md", "no date to read\n")
	w.write("app/work/2/manifest.md", "x\n")
	for _, cmd := range []string{"dora o/app", "corrections o/app"} {
		w.want(1, cmd, "Review files with another name, not read: 2.", "Review files in a subfolder, not read: 2.", "Records that can't be read, so left out: 1.")
	}
}

// A change that waited since before the period counts when it is deployed in it,
// and a rollback of the first deploy on record starts nothing again (F2, F6).
func TestLeadTimeEdges(t *testing.T) {
	w := newWorld(t)
	first := w.git("origin", "rev-parse", "HEAD")
	old := w.commit("cmd/old", "2026-02-02T00:00:00Z")
	a := w.commit("cmd/a", "2026-03-10T10:00:00Z")
	b := w.commit("cmd/b", "2026-03-11T10:00:00Z")
	never := w.commit("cmd/never", "2026-03-02T00:00:00Z")
	prs := []string{pr(1, old, "2026-02-01T00:00:00Z", "2026-02-02T00:00:00Z"), pr(2, a, "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"),
		pr(3, b, "2026-03-11T09:00:00Z", "2026-03-11T10:00:00Z"), pr(4, never, "2026-03-01T13:00:00Z", "2026-03-02T00:00:00Z")}
	w.merged(prs...)
	w.events(deploy(first, "2026-01-05T00:00:00Z", "success"), deploy(a, "2026-03-10T11:00:00Z", "success"))
	w.want(0, "dora o/dep", "| Lead time for changes | median 18.8 days, 90th percentile 37.5 days, over 2 |",
		"Lead time is over the 2 changes a deploy of the period took out first. Of the 3 merged in the period, 1 are among them; 0 were")
	w.events(deploy(a, "2026-03-10T11:00:00Z", "success"), deploy(first, "2026-03-11T00:00:00Z", "success"), deploy(b, "2026-03-20T11:00:00Z", "success"))
	w.want(0, "dora o/dep", "over 1 |", "Of the 3 merged in the period, 1 are among them; 1 were in the first good deploy on record, so when they went out isn't known; 1 touch")
}

// What couldn't be read is said under the table too, without its name, and a
// rate is never 0% because nobody said (F3, F7, F9).
func TestSaidUnderTheTable(t *testing.T) {
	w := newWorld(t)
	w.merged(pr(8, strings.Repeat("a", 40), "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"), pr(7, strings.Repeat("b", 40), "2026-02-01T09:00:00Z", "2026-02-01T10:00:00Z"),
		pr(9, strings.Repeat("c", 40), "2026-03-11T09:00:00Z", "2026-03-11T10:00:00Z"))
	w.item("app", 1, done+"repairs: o/app#99\n", "execute 10:00 11:00")
	w.item("app", 2, done+"repairs: o/app#7\npr: https://github.com/o/app/pull/8\n", "execute 10:00 11:00")
	w.write("app/work/3/manifest.md", "x\n")
	_, out, _ := w.run("dora", "o/app")
	for _, h := range []string{"| Change failure rate | not known: no item says that it repairs one of these |", "- **Records that can't be read, so left out: 2.**"} {
		if !strings.Contains(out, h) {
			t.Errorf("no %q in\n%s", h, out)
		}
	}
	// A repair that was dropped holds nothing open.
	w = newWorld(t)
	w.merged(pr(8, strings.Repeat("a", 40), "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z"), pr(9, strings.Repeat("c", 40), "2026-03-11T09:00:00Z", "2026-03-11T10:00:00Z"))
	w.item("app", 1, "stage: done\nclosed_as: wont-do\nrepairs: o/app#8\n", "execute 10:00 11:00")
	w.item("app", 2, done+"repairs: o/app#8\npr: https://github.com/o/app/pull/9\n", "execute 10:00 11:00")
	w.want(0, "dora o/app", "| at least 1 of 2 (50%) |", "| Time to restore | median 24 h 00 min, 90th percentile 24 h 00 min, over 1 |")
}

func (w *world) move(from, to string) {
	w.t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(w.d, to)), 0o750); err != nil {
		w.t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(w.d, from), filepath.Join(w.d, to)); err != nil {
		w.t.Fatal(err)
	}
}

// K1: without these no number is right, so none is printed.
func TestRefusals(t *testing.T) {
	good := pr(8, "c", "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z")
	for name, x := range map[string]struct {
		spoil func(w *world)
		repo  string
		want  string
	}{
		"gh fails":              {func(w *world) { w.err = errors.New("HTTP 502") }, "o/app", "HTTP 502"},
		"not JSON":              {func(w *world) { w.pages[""] = "<html>" }, "o/app", "merged pull requests"},
		"an error with data":    {func(w *world) { w.pages[""] = strings.Replace(page("", good), "{", `{"errors":[{"message":"x"}],`, 1) }, "o/app", "an error, or not a whole page"},
		"no repository":         {func(w *world) { w.pages[""] = `{"data":{"repository":null}}` }, "o/app", "not a whole page"},
		"no page info":          {func(w *world) { w.pages[""] = `{"data":{"repository":{"pullRequests":{"nodes":[]}}}}` }, "o/app", "not a whole page"},
		"the second page fails": {func(w *world) { w.pages[""] = page("p2", good) }, "o/app", "merged pull requests"},
		"a page that repeats":   {func(w *world) { w.pages[""] = page("p2", good); w.pages["p2"] = page("p2", good) }, "o/app", "a page with no next one"},
		"no merge commit":       {func(w *world) { w.merged(pr(8, "", "2026-03-10T09:00:00Z", "2026-03-10T10:00:00Z")) }, "o/app", "#8 has no merge"},
		"no first commit": {func(w *world) {
			w.merged(strings.Replace(good, `{"commit":{"authoredDate":"2026-03-10T09:00:00Z"}}`, "", 1))
		}, "o/app", "#8 has no merge, or no first commit"},
		"main can't be fetched": {func(w *world) { w.move("origin", "gone") }, "o/app", "can't fetch main"},
		"no work root":          {func(w *world) { w.move("app/work", "gone") }, "o/app", "its work root can't be read"},
		"bad declared deploys":  {func(w *world) { w.write("factory/deploys.yaml", "deploys: 3\n") }, "o/app", "deploys.yaml"},
		"no events file":        {func(*world) {}, "o/dep", "deploys.csv"},
		"a bad event":           {func(w *world) { w.events("x,y") }, "o/dep", "deploys.csv"},
		"no environment":        {func(w *world) { w.move("dep/env", "gone") }, "o/dep", "dev.md"},
		"a deploy git can't see": {func(w *world) {
			w.events(deploy(strings.Repeat("a", 40), "2026-03-05T00:00:00Z", "success"), deploy(strings.Repeat("b", 40), "2026-03-06T00:00:00Z", "success"))
		}, "o/dep", "can't list commits"},
		"a repo not configured": {func(*world) {}, "o/else", "o/else isn't in FACTORY_REPOS"},
		"no config":             {func(w *world) { w.move("config", "gone") }, "o/app", "REFUSED"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			x.spoil(w)
			if out := w.want(3, "dora "+x.repo, x.want); strings.Contains(out, "|") {
				t.Errorf("a refusal printed numbers:\n%s", out)
			}
		})
	}
}

// One repo that is refused doesn't hide the other, and the exit says so.
func TestEveryRepoOnItsOwn(t *testing.T) {
	w := newWorld(t)
	w.want(3, "dora", "## o/app,", "metrics: o/dep: REFUSED")
}

func TestUsage(t *testing.T) {
	w := newWorld(t)
	for _, a := range []string{"", "x", "dora --days", "dora --days 0", "dora --days x", "dora --all", "corrections --days -1"} {
		if out := w.want(2, a, "usage: "); out != "" {
			t.Errorf("%q printed to stdout", a)
		}
	}
}
