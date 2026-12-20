package iteration

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

const (
	shaA = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	shaB = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	shaC = "cccccccccccccccccccccccccccccccccccccccc"
	shaD = "dddddddddddddddddddddddddddddddddddddddd"
)

func fail(failing []string, blocking int, kinds ...string) Observation {
	return Observation{Failing: failing, Blocking: blocking, Kinds: kinds}
}

func pass() Observation { return Observation{Pass: true, Blocking: 0} }

// play runs Decide over a sequence of (stage, head, observation), all in one
// run, and returns the records.
type step struct {
	stage, head string
	obs         Observation
}

func play(t *testing.T, budget int, override func(int) bool, steps ...step) []Record {
	t.Helper()
	var rows []Record
	for _, s := range steps {
		r := Decide(Input{Stage: s.stage, Head: s.head, Obs: s.obs, ThisRun: rows, Budget: budget, Override: override})
		rows = append(rows, r)
	}
	return rows
}

func noOverride(int) bool { return false }

func TestMoved(t *testing.T) {
	cases := []struct {
		name  string
		steps []step
		moved bool
	}{
		{"same SHA: not moved", []step{
			{"execute", shaA, fail([]string{"ci:lint", "gate:test"}, -1)},
			{"execute", shaA, fail([]string{"ci:lint"}, -1)},
		}, false},
		{"new SHA, same failing set: not moved", []step{
			{"execute", shaA, fail([]string{"ci:lint"}, -1)},
			{"execute", shaB, fail([]string{"ci:lint"}, -1)},
		}, false},
		{"new SHA, failing set changed but not a strict subset: not moved", []step{
			{"execute", shaA, fail([]string{"ci:lint"}, -1)},
			{"execute", shaB, fail([]string{"ci:go"}, -1)},
		}, false},
		{"new SHA, strict subset of failing checks: moved", []step{
			{"execute", shaA, fail([]string{"ci:lint", "gate:test"}, -1)},
			{"execute", shaB, fail([]string{"ci:lint"}, -1)},
		}, true},
		{"new SHA, same blocking count: not moved", []step{
			{"review", shaA, fail([]string{"review:open-blocking"}, 2, "test-gap")},
			{"review", shaB, fail([]string{"review:open-blocking"}, 2, "scope-drift")},
		}, false},
		{"new SHA, fewer blocking, a kind seen before: not moved", []step{
			{"review", shaA, fail([]string{"review:open-blocking"}, 3, "fail-open", "test-gap")},
			{"review", shaB, fail([]string{"review:open-blocking"}, 1, "fail-open")},
		}, false},
		{"new SHA, fewer blocking, new kinds only: moved", []step{
			{"review", shaA, fail([]string{"review:open-blocking"}, 3, "fail-open")},
			{"review", shaB, fail([]string{"review:open-blocking"}, 1, "test-gap")},
		}, true},
		{"after a passing row of the same stage, a red one: not moved", []step{
			{"execute", shaA, pass()},
			{"execute", shaB, fail([]string{"ci:lint"}, -1)},
		}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			rows := play(t, 9, noOverride, c.steps...)
			last := rows[len(rows)-1]
			if last.Moved != c.moved {
				t.Fatalf("moved=%v, want %v: %s", last.Moved, c.moved, last)
			}
		})
	}
}

func TestFirstIterationMovesAndPassIsDone(t *testing.T) {
	rows := play(t, 2, noOverride, step{"execute", shaA, fail([]string{"ci:lint"}, -1)})
	if !rows[0].Moved || rows[0].Streak != 0 || rows[0].Next != NextRetry || rows[0].K != 1 {
		t.Fatalf("first: %s", rows[0])
	}
	rows = play(t, 2, noOverride, step{"execute", shaA, pass()})
	if rows[0].Next != NextDone || !rows[0].Pass {
		t.Fatalf("pass: %s", rows[0])
	}
}

func TestTwoNotMovedInARowStop(t *testing.T) {
	// A budget high enough that only the streak can stop it.
	rows := play(t, 9, noOverride,
		step{"execute", shaA, fail([]string{"ci:lint"}, -1)},
		step{"execute", shaB, fail([]string{"ci:lint"}, -1)},
		step{"execute", shaC, fail([]string{"ci:lint"}, -1)},
	)
	if rows[1].Streak != 1 || rows[1].Next != NextRetry {
		t.Fatalf("second: %s", rows[1])
	}
	if rows[2].Streak != 2 || rows[2].Next != NextStop {
		t.Fatalf("third: %s", rows[2])
	}
}

func TestPassingRowsDoNotResetTheStreak(t *testing.T) {
	// Each attempt: execute passes, then review fails without moving.
	rows := play(t, 9, noOverride,
		step{"execute", shaA, pass()},
		step{"review", shaA, fail([]string{"review:open-blocking"}, 2, "test-gap")},
		step{"execute", shaB, pass()},
		step{"review", shaB, fail([]string{"review:open-blocking"}, 2, "scope-drift")},
		step{"execute", shaC, pass()},
		step{"review", shaC, fail([]string{"review:open-blocking"}, 2, "other")},
	)
	if got := rows[5]; got.Streak != 2 || got.Next != NextStop {
		t.Fatalf("last review: %s", got)
	}
}

func TestAttemptCap(t *testing.T) {
	// retry_budget 2: the second failed attempt stops even though it moved.
	rows := play(t, 2, noOverride,
		step{"execute", shaA, fail([]string{"ci:lint", "gate:test"}, -1)},
		step{"execute", shaB, fail([]string{"ci:lint"}, -1)},
	)
	if !rows[1].Moved || rows[1].Next != NextStop || rows[1].Streak != 0 {
		t.Fatalf("second failed attempt: %s", rows[1])
	}
	// A cap reached while not moved once: stop with streak 1.
	rows = play(t, 2, noOverride,
		step{"execute", shaA, fail([]string{"ci:lint"}, -1)},
		step{"execute", shaB, fail([]string{"ci:lint"}, -1)},
	)
	if rows[1].Streak != 1 || rows[1].Next != NextStop {
		t.Fatalf("cap with streak 1: %s", rows[1])
	}
	// Alexis's override line for attempt 3 lets a third attempt run.
	over := func(n int) bool { return n == 3 }
	rows = play(t, 2, over,
		step{"execute", shaA, fail([]string{"ci:lint", "gate:test"}, -1)},
		step{"execute", shaB, fail([]string{"ci:lint"}, -1)},
		step{"execute", shaC, fail([]string{}, -1)},
	)
	if rows[1].Next != NextRetry {
		t.Fatalf("override for attempt 3: %s", rows[1])
	}
	if rows[2].Next != NextStop {
		t.Fatalf("no override for attempt 4: %s", rows[2])
	}
}

func TestEarlierRunsCountTowardCapAndKinds(t *testing.T) {
	before := play(t, 9, noOverride, step{"review", shaA, fail([]string{"review:open-blocking"}, 3, "fail-open")})
	r := Decide(Input{Stage: "review", Head: shaB, Obs: fail([]string{"review:open-blocking"}, 1, "fail-open"), Before: before, Budget: 2, Override: noOverride})
	// First iteration in this run: moved, but the kind is reported as repeated,
	// and the earlier run's failed attempt counts toward the cap.
	if !r.Moved || r.K != 1 || strings.Join(r.Repeated, ",") != "fail-open" || r.Next != NextStop {
		t.Fatalf("got %s", r)
	}
}

// TestBacktest134 runs #134's three review rounds (PR #135, context E4) as
// fixtures: blocking 3 → 1 with a repeated kind, then 1 → 3. With Alexis's
// overrides past the cap (#134 had one for attempt 3), N = 2 alone stops it
// at attempt 3.
func TestBacktest134(t *testing.T) {
	// Overrides for every later attempt: only N = 2 can stop round 3.
	over := func(n int) bool { return n >= 3 }
	rows := play(t, 2, over,
		step{"execute", shaA, pass()},
		step{"review", shaA, fail([]string{"review:open-blocking"}, 3, "fail-open", "test-gap", "claim-without-proof")},
		step{"execute", shaB, pass()},
		step{"review", shaB, fail([]string{"review:open-blocking"}, 1, "fail-open")},
		step{"execute", shaC, pass()},
		step{"review", shaC, fail([]string{"review:open-blocking"}, 3, "fail-open", "docs-code-mismatch", "claim-without-proof")},
	)
	want := []struct {
		moved  bool
		streak int
		next   string
	}{{true, 0, NextRetry}, {false, 1, NextRetry}, {false, 2, NextStop}}
	for i, w := range want {
		r := rows[2*i+1]
		if r.Moved != w.moved || r.Streak != w.streak || r.Next != w.next {
			t.Fatalf("round %d: %s, want moved=%v streak=%d next=%s", i+1, r, w.moved, w.streak, w.next)
		}
	}
}

func TestRecordRoundTrip(t *testing.T) {
	r := Record{K: 3, Stage: "execute", Head: shaA, Failing: []string{"ci:CodeQL / analyze (go)", "gate:test", "ci:a,b]|c"}, Blocking: -1, Kinds: nil, Repeated: nil, Moved: false, Streak: 1, Next: NextRetry}
	s := r.String()
	if strings.ContainsAny(s, "|\n") {
		t.Fatalf("row text holds a pipe or newline: %q", s)
	}
	got, err := ParseRecord(s)
	if err != nil {
		t.Fatal(err)
	}
	if got.String() != s || strings.Join(got.Failing, "\x00") != strings.Join(r.Failing, "\x00") {
		t.Fatalf("round trip: %q -> %q (%q)", s, got.String(), got.Failing)
	}
	for _, bad := range []string{
		"", "k=1", strings.Replace(s, "k=3", "k=0", 1), strings.Replace(s, "next=retry", "next=maybe", 1),
		strings.Replace(s, "stage=execute", "stage=verify", 1), strings.Replace(s, shaA, "abc", 1),
		s + " extra=1", strings.Replace(s, "blocking=-", "blocking=x", 1),
		strings.Replace(s, "failing=[", "failing=[ci:%zz,", 1),
	} {
		if _, err := ParseRecord(bad); err == nil {
			t.Errorf("ParseRecord(%q) = nil error", bad)
		}
	}
}

// --- config (D2) ---

func writeYAML(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "factory.yaml")
	if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

const goodYAML = `stages:
  execute:
    retry_budget: 2
    exit: [gate-pass, ci-green]
  review:
    exit: [review-on-head, no-open-blocking]
`

func TestReadConfig(t *testing.T) {
	c, err := ReadConfig(writeYAML(t, goodYAML))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Exit["execute"], ",") != "gate-pass,ci-green" || strings.Join(c.Exit["review"], ",") != "review-on-head,no-open-blocking" || c.RetryBudget != 2 {
		t.Fatalf("got %+v", c)
	}
	bad := map[string]string{
		"unknown predicate name":   strings.Replace(goodYAML, "ci-green]", "ci-green, make-test]", 1),
		"empty list":               strings.Replace(goodYAML, "[review-on-head, no-open-blocking]", "[]", 1),
		"missing exit":             strings.Replace(goodYAML, "    exit: [gate-pass, ci-green]\n", "", 1),
		"exit not a list":          strings.Replace(goodYAML, "[gate-pass, ci-green]", "gate-pass", 1),
		"a non-string item":        strings.Replace(goodYAML, "[gate-pass, ci-green]", "[gate-pass, {run: x}]", 1),
		"a repeated name":          strings.Replace(goodYAML, "[gate-pass, ci-green]", "[gate-pass, gate-pass]", 1),
		"a null item":              strings.Replace(goodYAML, "[gate-pass, ci-green]", "[gate-pass, ~]", 1),
		"retry_budget missing":     strings.Replace(goodYAML, "    retry_budget: 2\n", "", 1),
		"retry_budget zero":        strings.Replace(goodYAML, "retry_budget: 2", "retry_budget: 0", 1),
		"retry_budget not integer": strings.Replace(goodYAML, "retry_budget: 2", "retry_budget: two", 1),
		"not YAML":                 "stages: [",
	}
	for name, body := range bad {
		if _, err := ReadConfig(writeYAML(t, body)); err == nil {
			t.Errorf("%s: no error", name)
		} else if name != "not YAML" && !strings.Contains(err.Error(), "stages.") {
			t.Errorf("%s: error doesn't name the key: %v", name, err)
		}
	}
	if _, err := ReadConfig(filepath.Join(t.TempDir(), "absent.yaml")); err == nil {
		t.Error("absent file: no error")
	}
}

// The factory's own factory.yaml holds both lists (DoD 2).
func TestFactoryYAMLHasExitLists(t *testing.T) {
	c, err := ReadConfig("../../factory.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Exit["execute"], ",") != "gate-pass,ci-green" || strings.Join(c.Exit["review"], ",") != "review-on-head,no-open-blocking" {
		t.Fatalf("got %+v", c.Exit)
	}
}

// --- review findings (D1, D8) ---

func review(item, findings string) []byte {
	return []byte("---\ntype: review\nschema_version: 1\nwork_item: " + item + "\ncreated: 2026-12-12\n" + findings + "---\n\n# Review\n")
}

func TestReviewFindings(t *testing.T) {
	f, err := ReviewFindings(review("o/r#1", "findings:\n  - {id: F1, severity: important, kind: test-gap, status: open}\n  - {id: F2, severity: critical, kind: fail-open, status: fixed}\n  - {id: N1, severity: nice-to-have, kind: other, status: open}\n"), "o/r#1")
	if err != nil || len(f) != 3 {
		t.Fatalf("%v %v", f, err)
	}
	if n, kinds := Blocking(f); n != 1 || strings.Join(kinds, ",") != "test-gap" {
		t.Fatalf("blocking %d %v", n, kinds)
	}
	if _, err = ReviewFindings(review("o/r#1", "findings: []\n"), "o/r#1"); err != nil {
		t.Fatalf("empty list: %v", err)
	}
	bad := map[string][]byte{
		"no findings (a v0.3 review)": review("o/r#1", ""),
		"another item":                review("o/r#2", "findings: []\n"),
		"unlisted kind":               review("o/r#1", "findings:\n  - {id: F1, severity: important, kind: typo, status: open}\n"),
		"missing kind":                review("o/r#1", "findings:\n  - {id: F1, severity: important, status: open}\n"),
		"unknown severity":            review("o/r#1", "findings:\n  - {id: F1, severity: major, kind: other, status: open}\n"),
		"unknown status":              review("o/r#1", "findings:\n  - {id: F1, severity: important, kind: other, status: closed}\n"),
		"an extra field":              review("o/r#1", "findings:\n  - {id: F1, severity: important, kind: other, status: open, note: x}\n"),
		"empty id":                    review("o/r#1", "findings:\n  - {id: '', severity: important, kind: other, status: open}\n"),
		"findings not a list":         review("o/r#1", "findings: none\n"),
		"no frontmatter":              []byte("# Review\n"),
		"a critical finding deferred": review("o/r#1", "findings:\n  - {id: F1, severity: critical, kind: other, status: deferred}\n"),
	}
	for name, b := range bad {
		if _, err := ReviewFindings(b, "o/r#1"); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

// TestKindListsAgree keeps the three copies of the D8 list equal: the review
// contract's line, the schema's enum and this package's Kinds.
func TestKindListsAgree(t *testing.T) {
	contract, err := os.ReadFile("../../stages/review.md")
	if err != nil {
		t.Fatal(err)
	}
	line := regexp.MustCompile(`(?m)^- \*\*Finding kinds\*\*.*$`).Find(contract)
	if line == nil {
		t.Fatal("stages/review.md has no \"- **Finding kinds**\" line")
	}
	// The list is the line's first sentence; later sentences name other things.
	if i := bytes.Index(line, []byte(". ")); i >= 0 {
		line = line[:i]
	}
	var fromContract []string
	for _, m := range regexp.MustCompile("`([a-z-]+)`").FindAllSubmatch(line, -1) {
		fromContract = append(fromContract, string(m[1]))
	}
	schema, err := os.ReadFile("../../schemas/review.schema.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var s struct {
		Properties struct {
			Findings struct {
				Items struct {
					Properties map[string]struct {
						Enum []string `yaml:"enum"`
					} `yaml:"properties"`
				} `yaml:"items"`
			} `yaml:"findings"`
		} `yaml:"properties"`
	}
	if err := yamlio.Decode(schema, &s); err != nil {
		t.Fatal(err)
	}
	fromSchema := s.Properties.Findings.Items.Properties["kind"].Enum
	want := strings.Join(Kinds, ",")
	if strings.Join(fromContract, ",") != want || strings.Join(fromSchema, ",") != want {
		t.Fatalf("kinds differ:\n code     %s\n contract %s\n schema   %s", want, strings.Join(fromContract, ","), strings.Join(fromSchema, ","))
	}
	for _, f := range []string{"severity", "status"} {
		got := strings.Join(s.Properties.Findings.Items.Properties[f].Enum, ",")
		w := map[string]string{"severity": strings.Join(Severities, ","), "status": strings.Join(Statuses, ",")}[f]
		if got != w {
			t.Errorf("%s enum %q, code %q", f, got, w)
		}
	}
}

// --- predicates and Run ---

// stub is the checks' output, as a test sets it.
type stub struct {
	gatePass    bool
	gateFailing string
	gateErr     error
	ciFailing   []string
	ciLate      [][]string
	ciErr       error
	reviewFound bool
	reviewBody  []byte
	showErr     error
	headErr     error
	logged      []string
	logErr      error
	// #204: noGateLog is manifest.sh needs-gate-log exit 1 (a pull-request
	// repo with no gate targets); needErr is a read it couldn't make (exit 2).
	noGateLog bool
	needErr   error
	needArg   string
	gateCalls int
}

func (s *stub) Gate(workDir, sha, repoDir, slug string) (bool, string, error) {
	s.gateCalls++
	return s.gatePass, s.gateFailing, s.gateErr
}
func (s *stub) NeedsGateLog(manifest string) (bool, error) {
	s.needArg = manifest
	return !s.noGateLog, s.needErr
}
func (s *stub) CI(repo, sha string, late []string) (bool, []string, error) {
	s.ciLate = append(s.ciLate, late)
	return s.ciErr == nil && len(s.ciFailing) == 0, s.ciFailing, s.ciErr
}
func (s *stub) Show(repoDir, sha, path string) ([]byte, bool, error) {
	return s.reviewBody, s.reviewFound, s.showErr
}
func (s *stub) HasCommit(repoDir, sha string) error { return s.headErr }

type env map[string]string

func (e env) Getenv(k string) string { return e[k] }

const manifestHead = `---
type: manifest
schema_version: 1
id: 7
repo: o/r
---

# Work item 7

## Log

| When (UTC) | Stage | Change |
|---|---|---|
| 2026-12-12T10:00:00Z | execute | Claimed by session ` + "`s`" + `. |
`

type fixture struct {
	dir, manifest, yaml string
	s                   *stub
	now                 time.Time
}

func newFixture(t *testing.T, rows ...string) *fixture {
	t.Helper()
	d := t.TempDir()
	m := filepath.Join(d, "manifest.md")
	body := manifestHead
	for _, r := range rows {
		body += r + "\n"
	}
	if err := os.WriteFile(m, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return &fixture{dir: d, manifest: m, yaml: writeYAML(t, goodYAML), s: &stub{gatePass: true, reviewFound: true, reviewBody: review("o/r#7", "findings: []\n")}, now: time.Date(2026, 12, 12, 12, 0, 0, 0, time.UTC)}
}

func (f *fixture) run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	o := Opts{
		ConfigPath: f.yaml,
		Checks:     f.s,
		Log: func(m, stage, text string) error {
			if f.s.logErr != nil {
				return f.s.logErr
			}
			f.s.logged = append(f.s.logged, stage+": "+text)
			// Append like manifest.sh log does, so the next call reads it.
			b, _ := os.ReadFile(m)
			b = append(b, []byte(fmt.Sprintf("| %s | %s | %s |\n", f.now.Format(time.RFC3339), stage, text))...)
			return os.WriteFile(m, b, 0o600) //nolint:gosec // G703: the fixture's own manifest
		},
	}
	code := Run(args, o, &out, &errb)
	return code, out.String(), errb.String()
}

func base(f *fixture, stage, head string) []string {
	return []string{f.manifest, "--stage", stage, "--head", head, "--run-started", "2026-12-12T09:00:00Z", "--repo-dir", f.dir}
}

func TestRunExecutePass(t *testing.T) {
	f := newFixture(t)
	code, out, errs := f.run(t, base(f, "execute", shaA)...)
	if code != 0 || strings.TrimSpace(out) != "next=done" {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if len(f.s.logged) != 1 || !strings.HasPrefix(f.s.logged[0], "run (iteration): k=1 stage=execute head="+shaA+" predicate=pass") {
		t.Fatalf("logged %q", f.s.logged)
	}
}

func TestPredicates(t *testing.T) {
	cases := []struct {
		name    string
		stage   string
		set     func(s *stub)
		pass    bool
		failing string
	}{
		{"gate log PASS for another SHA (gate fails)", "execute", func(s *stub) { s.gatePass, s.gateFailing = false, "gate:invalid-log" }, false, "gate:invalid-log"},
		{"no gate log", "execute", func(s *stub) { s.gatePass, s.gateFailing = false, "gate:no-log" }, false, "gate:no-log"},
		{"no gate log, in a repo that needs none (#204)", "execute", func(s *stub) { s.noGateLog, s.gatePass, s.gateFailing = true, false, "gate:no-log" }, true, ""},
		{"a pending CI check", "execute", func(s *stub) { s.ciFailing = []string{"ci-pending:lint"} }, false, "ci-pending:lint"},
		{"a failed CI check", "execute", func(s *stub) { s.ciFailing = []string{"ci:test-linux"} }, false, "ci:test-linux"},
		{"review.md absent from the head", "review", func(s *stub) { s.reviewFound, s.reviewBody = false, nil }, false, "review:absent"},
		{"review.md for another item", "review", func(s *stub) { s.reviewBody = review("o/r#8", "findings: []\n") }, false, "review:not-this-item"},
		{"an open important finding", "review", func(s *stub) {
			s.reviewBody = review("o/r#7", "findings:\n  - {id: F1, severity: important, kind: test-gap, status: open}\n")
		}, false, "review:open-blocking"},
		{"a nice-to-have only", "review", func(s *stub) {
			s.reviewBody = review("o/r#7", "findings:\n  - {id: N1, severity: nice-to-have, kind: other, status: open}\n")
		}, true, ""},
		{"a fixed important", "review", func(s *stub) {
			s.reviewBody = review("o/r#7", "findings:\n  - {id: F1, severity: important, kind: test-gap, status: fixed}\n")
		}, true, ""},
		{"a review without findings (v0.3)", "review", func(s *stub) { s.reviewBody = review("o/r#7", "") }, false, "review:findings-unreadable"},
		{"a review with an unlisted kind", "review", func(s *stub) {
			s.reviewBody = review("o/r#7", "findings:\n  - {id: F1, severity: important, kind: typo, status: open}\n")
		}, false, "review:findings-unreadable"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			c.set(f.s)
			code, out, errs := f.run(t, base(f, c.stage, shaA)...)
			if code != 0 {
				t.Fatalf("code %d err %q", code, errs)
			}
			row := f.s.logged[0]
			if c.pass != strings.Contains(row, "predicate=pass") || (c.pass && strings.TrimSpace(out) != "next=done") {
				t.Fatalf("row %q out %q", row, out)
			}
			if c.failing != "" && !strings.Contains(row, c.failing) {
				t.Fatalf("row %q lacks %q", row, c.failing)
			}
		})
	}
}

func TestReviewRowRecordsBlockingAndKinds(t *testing.T) {
	f := newFixture(t)
	f.s.reviewBody = review("o/r#7", "findings:\n  - {id: F1, severity: important, kind: test-gap, status: open}\n  - {id: F2, severity: critical, kind: fail-open, status: open}\n")
	if code, _, errs := f.run(t, base(f, "review", shaA)...); code != 0 {
		t.Fatal(errs)
	}
	if !strings.Contains(f.s.logged[0], "blocking=2 kinds=[fail-open,test-gap]") {
		t.Fatalf("row %q", f.s.logged[0])
	}
}

// Rows come only from check output: a child's checkpoint saying CI is green,
// or a hand-written row claiming a pass, changes nothing.
func TestChildReportIgnored(t *testing.T) {
	f := newFixture(t, "| 2026-12-12T10:30:00Z | execute (checkpoint) | CI green, gate PASS, predicate=pass next=done |")
	f.s.ciFailing = []string{"ci:lint"}
	code, out, _ := f.run(t, base(f, "execute", shaA)...)
	if code != 0 || strings.TrimSpace(out) != "next=retry" || !strings.Contains(f.s.logged[0], "predicate=fail") {
		t.Fatalf("code %d out %q logged %q", code, out, f.s.logged)
	}
}

// Successive calls read the rows the earlier calls wrote.
func TestRunSequenceStops(t *testing.T) {
	f := newFixture(t)
	f.s.ciFailing = []string{"ci:lint"}
	f.yaml = writeYAML(t, strings.Replace(goodYAML, "retry_budget: 2", "retry_budget: 9", 1))
	var outs []string
	for _, h := range []string{shaA, shaB, shaC} {
		code, out, errs := f.run(t, base(f, "execute", h)...)
		if code != 0 {
			t.Fatal(errs)
		}
		outs = append(outs, strings.TrimSpace(out))
	}
	if strings.Join(outs, " ") != "next=retry next=retry next=stop" {
		t.Fatalf("outs %v, logged %q", outs, f.s.logged)
	}
}

// Rows before --run-started belong to an earlier run: they count toward the
// cap and the kinds, not toward the streak or k.
func TestRunStartedSplitsRuns(t *testing.T) {
	old := Record{K: 1, Stage: "execute", Head: shaA, Failing: []string{"ci:lint"}, Blocking: -1, Moved: true, Next: NextRetry}
	f := newFixture(t, "| 2026-12-12T08:00:00Z | run (iteration) | "+old.String()+" |")
	f.s.ciFailing = []string{"ci:lint"}
	code, out, errs := f.run(t, base(f, "execute", shaB)...)
	if code != 0 {
		t.Fatal(errs)
	}
	// k restarts and the row moved (first in the run), but the cap of 2 is hit.
	if !strings.Contains(f.s.logged[0], "k=1 ") || !strings.Contains(f.s.logged[0], "moved=yes") || strings.TrimSpace(out) != "next=stop" {
		t.Fatalf("out %q logged %q", out, f.s.logged)
	}
}

// TestRefusals is the fail-closed table for every new refusal (#139 DoD 6):
// each exits 2 (usage) or 3 (refused), names its reason, prints no next=
// and writes no row.
func TestRefusals(t *testing.T) {
	type tc struct {
		name string
		want int
		msg  string
		prep func(f *fixture) []string
	}
	args := func(f *fixture, drop string, set ...string) []string {
		a := base(f, "execute", shaA)
		out := []string{}
		for i := 0; i < len(a); i++ {
			if a[i] == drop {
				i++
				continue
			}
			out = append(out, a[i])
		}
		return append(out, set...)
	}
	cases := []tc{
		{"no arguments", 2, "usage", func(f *fixture) []string { return nil }},
		{"no manifest", 2, "usage", func(f *fixture) []string { return base(f, "execute", shaA)[1:] }},
		{"two manifests", 2, "usage", func(f *fixture) []string { return append(base(f, "execute", shaA), "x.md") }},
		{"missing --stage", 2, "--stage", func(f *fixture) []string { return args(f, "--stage") }},
		{"unknown --stage", 2, "--stage", func(f *fixture) []string { return args(f, "--stage", "--stage", "verify") }},
		{"repeated flag", 2, "--head", func(f *fixture) []string { return append(base(f, "execute", shaA), "--head", shaB) }},
		{"unknown flag", 2, "--force", func(f *fixture) []string { return append(base(f, "execute", shaA), "--force") }},
		{"flag without a value", 2, "--repo-dir", func(f *fixture) []string { return append(args(f, "--repo-dir"), "--repo-dir") }},
		{"short --head", 2, "--head", func(f *fixture) []string { return args(f, "--head", "--head", "abc1234") }},
		{"upper-case --head", 2, "--head", func(f *fixture) []string { return args(f, "--head", "--head", strings.ToUpper(shaA)) }},
		{"missing --head", 2, "--head", func(f *fixture) []string { return args(f, "--head") }},
		{"--run-started not UTC RFC 3339", 2, "--run-started", func(f *fixture) []string {
			return args(f, "--run-started", "--run-started", "2026-12-12T09:00:00+01:00")
		}},
		{"missing --run-started", 2, "--run-started", func(f *fixture) []string { return args(f, "--run-started") }},
		{"missing --repo-dir", 2, "--repo-dir", func(f *fixture) []string { return args(f, "--repo-dir") }},
		{"manifest unreadable", 3, "manifest", func(f *fixture) []string {
			a := base(f, "execute", shaA)
			a[0] = filepath.Join(f.dir, "absent.md")
			return a
		}},
		{"manifest without id", 3, "id", func(f *fixture) []string {
			_ = os.WriteFile(f.manifest, []byte(strings.Replace(manifestHead, "id: 7\n", "", 1)), 0o600)
			return base(f, "execute", shaA)
		}},
		{"manifest with a bad repo", 3, "repo", func(f *fixture) []string {
			_ = os.WriteFile(f.manifest, []byte(strings.Replace(manifestHead, "repo: o/r", "repo: o r", 1)), 0o600)
			return base(f, "execute", shaA)
		}},
		{"a log row that can't be read", 3, "log row", func(f *fixture) []string {
			b, _ := os.ReadFile(f.manifest)
			_ = os.WriteFile(f.manifest, append(b, []byte("| 2026-12-12T10:00:00Z broken\n")...), 0o600) //nolint:gosec // G703: the fixture's own manifest
			return base(f, "execute", shaA)
		}},
		{"a run (iteration) row that can't be read", 3, "run (iteration)", func(f *fixture) []string {
			b, _ := os.ReadFile(f.manifest)
			_ = os.WriteFile(f.manifest, append(b, []byte("| 2026-12-12T10:00:00Z | run (iteration) | k=1 predicate=pass |\n")...), 0o600) //nolint:gosec // G703: the fixture's own manifest
			return base(f, "execute", shaA)
		}},
		{"unknown predicate in factory.yaml", 3, "stages.execute.exit", func(f *fixture) []string {
			f.yaml = writeYAMLAt(f.dir, strings.Replace(goodYAML, "ci-green]", "ci-green, make-test]", 1))
			return base(f, "execute", shaA)
		}},
		{"empty predicate list", 3, "stages.review.exit", func(f *fixture) []string {
			f.yaml = writeYAMLAt(f.dir, strings.Replace(goodYAML, "[review-on-head, no-open-blocking]", "[]", 1))
			return base(f, "review", shaA)
		}},
		{"head not in the repo", 3, "head", func(f *fixture) []string {
			f.s.headErr = errors.New("not a commit")
			return base(f, "execute", shaA)
		}},
		{"gate check can't run", 3, "gate", func(f *fixture) []string {
			f.s.gateErr = errors.New("bash missing")
			return base(f, "execute", shaA)
		}},
		{"CI can't be read", 3, "CI", func(f *fixture) []string {
			f.s.ciErr = errors.New("gh api failed")
			return base(f, "execute", shaA)
		}},
		{"review can't be read from the head", 3, "review", func(f *fixture) []string {
			f.s.showErr = errors.New("git failed")
			return base(f, "review", shaA)
		}},
		{"row can't be written", 3, "row", func(f *fixture) []string {
			f.s.logErr = errors.New("disk full")
			return base(f, "execute", shaA)
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFixture(t)
			a := c.prep(f)
			code, out, errs := f.run(t, a...)
			if code != c.want || strings.Contains(out, "next=") || !strings.Contains(errs, c.msg) {
				t.Fatalf("code %d (want %d) out %q err %q (want %q)", code, c.want, out, errs, c.msg)
			}
			if c.name != "row can't be written" && len(f.s.logged) != 0 {
				t.Fatalf("a refusal wrote a row: %q", f.s.logged)
			}
		})
	}
}

// writeYAMLAt writes factory.yaml into dir (a fixture's own folder).
func writeYAMLAt(dir, body string) string {
	p := filepath.Join(dir, "factory.yaml")
	_ = os.WriteFile(p, []byte(body), 0o600)
	return p
}

// A split item's cap counts its current planned PR's failed iterations
// (orchestrator 2026-12-13, factory#141): after PR 1 and PR 2 each failed
// twice, PR 3's first failed iteration retries; a PR beyond the plan refuses.
func TestSplitCapPerPlannedPR(t *testing.T) {
	failRow := func(ts string, k int, head string) string {
		r := Record{K: k, Stage: "execute", Head: head, Failing: []string{"gate:test"}, Blocking: -1, Moved: true, Next: NextRetry}
		return fmt.Sprintf("| %s | %s | %s |", ts, RowStage, r.String())
	}
	mark := func(ts string, k int) string { return fmt.Sprintf("| %s | split (pr) | pr=%d: part |", ts, k) }
	earlier := []string{
		mark("2026-12-11T08:00:00Z", 1), failRow("2026-12-11T08:10:00Z", 1, shaA), failRow("2026-12-11T08:20:00Z", 2, shaB),
		mark("2026-12-11T09:00:00Z", 2), failRow("2026-12-11T09:10:00Z", 1, shaA), failRow("2026-12-11T09:20:00Z", 2, shaB),
	}
	for _, c := range []struct {
		name, plan string
		pr         int
		code       int
		out, err   string
	}{
		{"PR 3 attempt 1 after PR 1 and PR 2 each used 2", "Split plan: 4 PRs, 2026-12-13, https://example.invalid/p", 3, 0, "next=retry", ""},
		{"a 5th, unplanned PR", "Split plan: 4 PRs, 2026-12-13, https://example.invalid/p", 5, 3, "", "beyond the plan"},
		{"no plan: the item's cap", "", 0, 0, "next=stop", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			rows := append([]string{}, earlier...)
			if c.plan == "" {
				rows = []string{failRow("2026-12-11T08:10:00Z", 1, shaA), failRow("2026-12-11T08:20:00Z", 2, shaB)}
			} else {
				rows = append(rows, mark("2026-12-12T08:00:00Z", c.pr))
			}
			f := newFixture(t, rows...)
			if c.plan != "" {
				b, _ := os.ReadFile(f.manifest)
				b = []byte(strings.Replace(string(b), "# Work item 7\n", "# Work item 7\n\n"+c.plan+"\n", 1))
				if err := os.WriteFile(f.manifest, b, 0o600); err != nil { //nolint:gosec // G703: the fixture's own manifest
					t.Fatal(err)
				}
			}
			f.s.gatePass, f.s.gateFailing = false, "gate:test"
			code, out, errs := f.run(t, base(f, "execute", shaC)...)
			if code != c.code || strings.TrimSpace(out) != c.out || !strings.Contains(errs, c.err) {
				t.Fatalf("code %d out %q err %q", code, out, errs)
			}
		})
	}
}

// #204: gate-pass asks manifest.sh needs-gate-log, with this item's manifest,
// before it reads a gate log. A repo that needs none (pull-request, no gate
// targets: RMP, the fixture) passes on CI alone and its log is never read; a
// read it couldn't make is an error, never a pass (K1).
func TestGatePassNeedsGateLog(t *testing.T) {
	f := newFixture(t)
	f.s.noGateLog, f.s.gatePass, f.s.gateFailing = true, false, "gate:no-log"
	code, out, errs := f.run(t, base(f, "execute", shaA)...)
	if code != 0 || strings.TrimSpace(out) != "next=done" {
		t.Fatalf("code %d out %q err %q", code, out, errs)
	}
	if f.s.gateCalls != 0 {
		t.Fatalf("the gate log was read %d times in a repo that needs none", f.s.gateCalls)
	}
	if f.s.needArg == "" || filepath.Base(f.s.needArg) != "manifest.md" {
		t.Fatalf("needs-gate-log got %q, not the item's manifest", f.s.needArg)
	}

	g := newFixture(t)
	g.s.needErr, g.s.gatePass = errors.New("needs-gate-log: exit 2"), true
	code, out, _ = g.run(t, base(g, "execute", shaA)...)
	if code == 0 || strings.Contains(out, "next=done") {
		t.Fatalf("a needs-gate-log error passed: code %d out %q", code, out)
	}
	for _, r := range g.s.logged {
		if strings.Contains(r, "predicate=pass") {
			t.Fatalf("a needs-gate-log error logged a pass: %q", r)
		}
	}

	h := newFixture(t)
	h.s.gatePass, h.s.gateFailing = false, "gate:no-log"
	if _, _, _ = h.run(t, base(h, "execute", shaA)...); h.s.gateCalls != 1 {
		t.Fatalf("a repo that needs a gate log: Gate called %d times, want 1", h.s.gateCalls)
	}
}
