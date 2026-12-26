// Package iteration is S3 of #82 (factory#139): the per-stage exit
// predicate, the "moved" record and N = 2. After each child the coordinator
// runs `factory iteration`, which evaluates the stage's predicates on the
// head from the checks' own output (the gate log, CI, the review artifact on
// the head), compares with the item's earlier `run (iteration)` rows, appends
// one row and prints next=done|retry|stop. Nothing the child wrote is read:
// only the checks and the review's frontmatter.
package iteration

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Help is `factory iteration --help`.
const Help = `factory iteration: one iteration's exit predicate and "moved" record (factory#139, #82 D6).
  factory iteration MANIFEST --stage execute|review --head SHA --run-started T --repo-dir DIR
MANIFEST       the item's manifest; its folder is the work folder (gate-<SHA>.log)
--head         the attempt's head, 40 lower-case hex digits; a commit in DIR
--run-started  when this run started, RFC 3339 in UTC (…Z); rows before it
               belong to earlier runs
--repo-dir     the target repo's clone (the review is read from the head there)
It evaluates stages.<stage>.exit from factory.yaml, a list of names from a
fixed set (nothing in the file runs):
  gate-pass         gate-<SHA>.log in the work folder passes gate_log_check
                    (scripts/lib/gate-log.sh, the rule advance and pre-push use);
                    in a repo that needs no gate log (scripts/manifest.sh
                    needs-gate-log exits 1: pull-request, no gate targets, as
                    RMP), it holds with no log, CI being the evidence (#204);
                    a needs-gate-log that can't tell is an error
  ci-green          scripts/merge-checks.sh REPO SHA exits 0 (one read, no --wait);
                    at execute, with --late NAME for each name in
                    stages.execute.late_checks: those may finish later (#207)
  review-on-head    docs/work/<id>/review.md is in the head commit and its
                    work_item is this item
  no-open-blocking  that review's findings list holds no critical or important
                    finding with status open
Then it appends one manifest row, stage "run (iteration)":
  k=<k> stage=<s> head=<sha> predicate=pass|fail failing=[…] blocking=<n|->
  kinds=[…] repeated=[…] moved=yes|no streak=<m> next=done|retry|stop
and prints next=<…>. An iteration moved when the head changed, and the failing
set is a strict subset of the last same-stage row's in this run or the count
of open blocking findings went down, and no open blocking finding has a kind
an earlier iteration of the item reported. The first iteration of its stage
in a run moved. next=done when the predicate passes; stop after two
not-moved failures in a row (N = 2), or when the failed iterations of the
item, across runs, reach stages.execute.retry_budget with no Alexis override
line for the next attempt; otherwise retry. A split item counts only its
current planned PR's failed iterations, those after its "split (pr)" row
(factory manifest attempt --help, #141); a split plan it can't read refuses.
Call it only once the head's checks have finished: a pending CI check fails
the predicate, and that failed iteration counts toward the cap and the streak.
A critical finding with status deferred makes the review's list unreadable
(review:findings-unreadable): a critical finding is never deferred.
Exit 0 with next=… printed; 2 usage; 3 refused (unreadable manifest, row,
config, head, check output, or a row that can't be written), with no next=.
`

// The next step a run takes after an iteration.
const (
	NextDone  = "done"
	NextRetry = "retry"
	NextStop  = "stop"
)

// RowStage is the manifest log stage of an iteration's row.
const RowStage = "run (iteration)"

// Kinds is the fixed list of finding kinds (D8): the same values, in the same
// order, as stages/review.md's **Finding kinds** line and the review schema's
// enum (TestKindListsAgree). Extended only by a PR that changes all three.
var Kinds = []string{"fail-open", "injection", "claim-without-proof", "docs-code-mismatch", "test-gap", "scope-drift", "other"}

// Severities and Statuses are a finding's other enums (schemas/review.schema.yaml).
var (
	Severities = []string{"critical", "important", "nice-to-have"}
	Statuses   = []string{"open", "fixed", "deferred"}
)

// predicates is the fixed set of names factory.yaml may list (D2).
var predicates = []string{"gate-pass", "ci-green", "review-on-head", "no-open-blocking"}

// stages are the stages an iteration can be at.
var stages = []string{"execute", "review"}

// Observation is what the checks said about one head.
type Observation struct {
	Pass     bool
	Failing  []string // what failed: gate:<target>, ci:<check>, ci-pending:<check>, review:<reason>
	Blocking int      // open critical and important findings; -1 when not read
	Kinds    []string // their kinds
}

// Input is one Decide call: this iteration, and the item's earlier rows.
type Input struct {
	Stage, Head string
	Obs         Observation
	ThisRun     []Record       // this run's rows, in order
	Before      []Record       // earlier runs' rows
	Budget      int            // stages.execute.retry_budget
	Override    func(int) bool // Alexis's override line for attempt n
	// CapFrom is how many of the item's rows (Before, then ThisRun, in order)
	// come before a split item's current planned PR: the cap skips them
	// (#141, per-PR cap). 0 for an item that is not split.
	CapFrom int
}

// Record is one run (iteration) row.
type Record struct {
	K               int
	Stage, Head     string
	Pass            bool
	Failing         []string
	Blocking        int
	Kinds, Repeated []string
	Moved           bool
	Streak          int
	Next            string
}

// String is the row's text; names are percent-encoded, so it holds no
// space, comma, bracket, pipe or newline of its own.
func (r Record) String() string {
	b := "-"
	if r.Blocking >= 0 {
		b = strconv.Itoa(r.Blocking)
	}
	return fmt.Sprintf("k=%d stage=%s head=%s predicate=%s failing=[%s] blocking=%s kinds=[%s] repeated=[%s] moved=%s streak=%d next=%s",
		r.K, r.Stage, r.Head, word(r.Pass, "pass", "fail"), list(r.Failing), b, list(r.Kinds), list(r.Repeated), word(r.Moved, "yes", "no"), r.Streak, r.Next)
}

func word(b bool, yes, no string) string {
	if b {
		return yes
	}
	return no
}

func list(xs []string) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = encode(x)
	}
	return strings.Join(out, ",")
}

// encode keeps A-Z a-z 0-9 . _ : / - and writes any other byte as %XX.
func encode(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("._:/-", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

var itemRE = regexp.MustCompile(`^(?:[A-Za-z0-9._:/-]|%[0-9A-F]{2})+$`)

func decodeList(s string) ([]string, error) {
	if s == "" {
		return nil, nil
	}
	var out []string
	for _, it := range strings.Split(s, ",") {
		if !itemRE.MatchString(it) {
			return nil, fmt.Errorf("list item %q is not encoded", it)
		}
		var b strings.Builder
		for i := 0; i < len(it); i++ {
			if it[i] == '%' {
				n, err := strconv.ParseUint(it[i+1:i+3], 16, 8)
				if err != nil {
					return nil, err
				}
				b.WriteByte(byte(n))
				i += 2
				continue
			}
			b.WriteByte(it[i])
		}
		out = append(out, b.String())
	}
	return out, nil
}

var recordRE = regexp.MustCompile(`^k=([1-9][0-9]*) stage=(execute|review) head=([0-9a-f]{40}) predicate=(pass|fail) failing=\[([^\] ]*)\] blocking=(-|0|[1-9][0-9]*) kinds=\[([^\] ]*)\] repeated=\[([^\] ]*)\] moved=(yes|no) streak=(0|[1-9][0-9]*) next=(done|retry|stop)$`)

// ParseRecord reads a row's text, refusing anything String would not write.
func ParseRecord(s string) (Record, error) {
	m := recordRE.FindStringSubmatch(s)
	if m == nil {
		return Record{}, errors.New("not in the run (iteration) form")
	}
	r := Record{Stage: m[2], Head: m[3], Pass: m[4] == "pass", Moved: m[9] == "yes", Next: m[11], Blocking: -1}
	var err error
	if r.K, err = strconv.Atoi(m[1]); err != nil {
		return Record{}, err
	}
	if m[6] != "-" {
		if r.Blocking, err = strconv.Atoi(m[6]); err != nil {
			return Record{}, err
		}
	}
	if r.Streak, err = strconv.Atoi(m[10]); err != nil {
		return Record{}, err
	}
	if r.Failing, err = decodeList(m[5]); err != nil {
		return Record{}, err
	}
	for _, p := range []struct {
		s   string
		dst *[]string
	}{{m[7], &r.Kinds}, {m[8], &r.Repeated}} {
		if *p.dst, err = decodeList(p.s); err != nil {
			return Record{}, err
		}
		for _, k := range *p.dst {
			if !slices.Contains(Kinds, k) {
				return Record{}, fmt.Errorf("kind %q is not on the list", k)
			}
		}
	}
	return r, nil
}

// Decide is D3 (moved), N = 2 and the attempt cap, from the checks'
// observation and the item's earlier rows only.
func Decide(in Input) Record {
	r := Record{
		K: len(in.ThisRun) + 1, Stage: in.Stage, Head: in.Head, Pass: in.Obs.Pass,
		Failing: sortedSet(in.Obs.Failing), Blocking: in.Obs.Blocking, Kinds: sortedSet(in.Obs.Kinds),
	}
	seen := map[string]bool{}
	for _, rows := range [][]Record{in.Before, in.ThisRun} {
		for _, p := range rows {
			for _, k := range p.Kinds {
				seen[k] = true
			}
		}
	}
	for _, k := range r.Kinds {
		if seen[k] {
			r.Repeated = append(r.Repeated, k)
		}
	}
	if r.Pass {
		r.Moved, r.Next = true, NextDone
		return r
	}
	var prev, lastFail *Record
	for i := range in.ThisRun {
		p := &in.ThisRun[i]
		if p.Stage == in.Stage {
			prev = p
		}
		if !p.Pass {
			lastFail = p
		}
	}
	if prev == nil {
		r.Moved = true // the first iteration of its stage in this run
	} else {
		fewer := r.Blocking >= 0 && prev.Blocking >= 0 && r.Blocking < prev.Blocking
		r.Moved = r.Head != prev.Head && (strictSubset(r.Failing, prev.Failing) || fewer) && len(r.Repeated) == 0
	}
	if !r.Moved {
		r.Streak = 1
		if lastFail != nil && !lastFail.Moved {
			r.Streak = lastFail.Streak + 1
		}
	}
	failed, i := 1, 0
	for _, rows := range [][]Record{in.Before, in.ThisRun} {
		for _, p := range rows {
			if !p.Pass && i >= in.CapFrom {
				failed++
			}
			i++
		}
	}
	over := in.Override
	if over == nil {
		over = func(int) bool { return false }
	}
	switch {
	case r.Streak >= 2:
		r.Next = NextStop
	case failed >= in.Budget && !over(failed+1):
		r.Next = NextStop
	default:
		r.Next = NextRetry
	}
	return r
}

func sortedSet(xs []string) []string {
	if len(xs) == 0 {
		return nil
	}
	out := slices.Clone(xs)
	sort.Strings(out)
	return slices.Compact(out)
}

// strictSubset: every name in a is in b, and b has more.
func strictSubset(a, b []string) bool {
	if len(a) >= len(b) {
		return false
	}
	for _, x := range a {
		if !slices.Contains(b, x) {
			return false
		}
	}
	return true
}

// Config is factory.yaml's part for this package.
type Config struct {
	Exit        map[string][]string // stages.<stage>.exit
	RetryBudget int                 // stages.execute.retry_budget
	Late        []string            // stages.execute.late_checks (#207)
}

// ReadConfig reads stages.execute.exit, stages.review.exit,
// stages.execute.retry_budget and stages.execute.late_checks. A missing,
// empty or non-list exit, an item that is not a known name, a name twice, and
// a budget that is not a positive integer are errors naming the key (exit 3).
// late_checks is optional (absent: none); when set it is a list of check
// names, each non-empty, not starting with "-", with no tab or line break,
// none twice, and it is refused on any other stage (#207).
func ReadConfig(path string) (Config, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the clone's factory.yaml
	if err != nil {
		return Config{}, fmt.Errorf("can't read %s: %w", path, err)
	}
	var f struct {
		Stages map[string]map[string]any `yaml:"stages"`
	}
	if err = yamlio.Decode(b, &f); err != nil {
		return Config{}, fmt.Errorf("%s can't be read: %w", path, err)
	}
	c := Config{Exit: map[string][]string{}}
	for _, s := range stages {
		key := "stages." + s + ".exit"
		v, ok := f.Stages[s]["exit"]
		if !ok || v == nil {
			return Config{}, fmt.Errorf("%s: %s is not set", path, key)
		}
		items, ok := v.([]any)
		if !ok {
			return Config{}, fmt.Errorf("%s: %s is not a list of predicate names", path, key)
		}
		if len(items) == 0 {
			return Config{}, fmt.Errorf("%s: %s is empty", path, key)
		}
		for _, it := range items {
			name, ok := it.(string)
			if !ok || !slices.Contains(predicates, name) {
				return Config{}, fmt.Errorf("%s: %s holds %v, not one of %s", path, key, it, strings.Join(predicates, ", "))
			}
			if slices.Contains(c.Exit[s], name) {
				return Config{}, fmt.Errorf("%s: %s names %s twice", path, key, name)
			}
			c.Exit[s] = append(c.Exit[s], name)
		}
	}
	v := f.Stages["execute"]["retry_budget"]
	n, ok := v.(int)
	if !ok || n <= 0 {
		return Config{}, fmt.Errorf("%s: stages.execute.retry_budget is %v, not a positive whole number", path, v)
	}
	if c.Late, err = readLate(path, f.Stages); err != nil {
		return Config{}, err
	}
	c.RetryBudget = n
	return c, nil
}

// Finding is one entry of a review's findings list (D1).
type Finding struct{ ID, Severity, Kind, Status string }

// ReviewFindings reads the findings list from a review's frontmatter. It
// refuses a review for another item, one without the list (from before
// template v0.4), and any entry that is not exactly {id, severity, kind,
// status} with values from the fixed lists, or a critical finding with
// status deferred: the schema's rules.
func ReviewFindings(b []byte, item string) ([]Finding, error) {
	fm, err := manifest.Frontmatter("review.md", b)
	if err != nil {
		return nil, err
	}
	var r struct {
		WorkItem string            `yaml:"work_item"`
		Findings *[]map[string]any `yaml:"findings"`
	}
	if err = yamlio.Decode(fm, &r); err != nil {
		return nil, fmt.Errorf("review.md frontmatter can't be read: %w", err)
	}
	if r.WorkItem != item {
		return nil, fmt.Errorf("review.md is for %q, not %s", r.WorkItem, item)
	}
	if r.Findings == nil {
		return nil, errors.New("review.md has no findings list (review template v0.4)")
	}
	out := []Finding{}
	for i, m := range *r.Findings {
		if len(m) != 4 {
			return nil, fmt.Errorf("finding %d: want exactly id, severity, kind and status", i+1)
		}
		var f Finding
		for _, p := range []struct {
			k       string
			allowed []string
			dst     *string
		}{{"id", nil, &f.ID}, {"severity", Severities, &f.Severity}, {"kind", Kinds, &f.Kind}, {"status", Statuses, &f.Status}} {
			s, ok := m[p.k].(string)
			if !ok || s == "" || strings.ContainsAny(s, " \t\r\n") {
				return nil, fmt.Errorf("finding %d: %s is missing or not one word", i+1, p.k)
			}
			if p.allowed != nil && !slices.Contains(p.allowed, s) {
				return nil, fmt.Errorf("finding %d: %s %q is not one of %s", i+1, p.k, s, strings.Join(p.allowed, ", "))
			}
			*p.dst = s
		}
		// A critical finding stops the item for Alexis (landing condition):
		// it is open or fixed, never deferred (review 1 F1).
		if f.Severity == "critical" && f.Status == "deferred" {
			return nil, fmt.Errorf("finding %d (%s): a critical finding can't be deferred", i+1, f.ID)
		}
		out = append(out, f)
	}
	return out, nil
}

// Verdict is what a review says of the merge (factory#231): its frontmatter's
// attempt, verdict and safety, with its findings.
type Verdict struct {
	Attempt  int
	Pass     bool
	Safety   []string // the ids of the safety findings in the item's threat class
	Findings []Finding
}

// ReviewVerdict reads a review's verdict from its frontmatter. It refuses what
// ReviewFindings refuses; an attempt, a verdict or a safety list that is
// missing, null or malformed; two findings with one id; and a verdict or a
// safety list that contradicts the findings.
func ReviewVerdict(b []byte, item string) (Verdict, error) {
	var v Verdict
	fs, err := ReviewFindings(b, item)
	if err != nil {
		return v, err
	}
	fm, err := manifest.Frontmatter("review.md", b)
	if err != nil {
		return v, err
	}
	var r struct{ Attempt, Verdict, Safety any }
	if err = yamlio.Decode(fm, &r); err != nil {
		return v, fmt.Errorf("review.md frontmatter can't be read: %w", err)
	}
	n, ok := r.Attempt.(int)
	if !ok || n < 1 {
		return v, errors.New("review.md has no attempt, a number from 1 on (review template v0.6)")
	}
	word, ok := r.Verdict.(string)
	if !ok || (word != "pass" && word != "fail") {
		return v, errors.New("review.md has no verdict, pass or fail (review template v0.6)")
	}
	ids, ok := r.Safety.([]any)
	if !ok {
		return v, errors.New("review.md has no safety list, [] for none (review template v0.6)")
	}
	v = Verdict{Attempt: n, Pass: word == "pass", Findings: fs}
	known := map[string]bool{}
	for _, f := range fs {
		if known[f.ID] {
			return Verdict{}, fmt.Errorf("review.md has two findings %s", f.ID)
		}
		known[f.ID] = true
	}
	for _, id := range ids {
		s, ok := id.(string)
		if !ok || !known[s] {
			return Verdict{}, fmt.Errorf("review.md's safety list names %v, which is no finding of its list", id)
		}
		v.Safety = append(v.Safety, s)
	}
	if open, _ := Blocking(fs); v.Pass != (open == 0) {
		return Verdict{}, fmt.Errorf("review.md contradicts itself: verdict %s with %d critical or important findings open", word, open)
	}
	return v, nil
}

// ReviewAttempt is the attempt a review states in its frontmatter: 0 when it
// has none, as one from before template v0.6. One that is null or isn't a
// number from 1 on is refused.
func ReviewAttempt(b []byte) (int, error) {
	fm, err := manifest.Frontmatter("review.md", b)
	if err != nil {
		return 0, err
	}
	var r map[string]any
	if err = yamlio.Decode(fm, &r); err != nil {
		return 0, fmt.Errorf("review.md frontmatter can't be read: %w", err)
	}
	v, there := r["attempt"]
	if !there {
		return 0, nil
	}
	n, ok := v.(int)
	if !ok || n < 1 {
		return 0, fmt.Errorf("review.md's attempt is %v, not a number from 1 on", v)
	}
	return n, nil
}

// Blocking counts the open critical and important findings, and lists their
// kinds.
func Blocking(fs []Finding) (int, []string) {
	n := 0
	var kinds []string
	for _, f := range fs {
		if f.Status == "open" && (f.Severity == "critical" || f.Severity == "important") {
			n++
			kinds = append(kinds, f.Kind)
		}
	}
	return n, sortedSet(kinds)
}

// Checks are the checks' output. Exec is the real one; tests stub it.
type Checks interface {
	// Gate: pass, or the failing name (gate:<target>, gate:no-log, gate:invalid-log).
	Gate(workDir, sha, repoDir, slug string) (bool, string, error)
	// NeedsGateLog: whether the manifest's repo needs a gate log (#204).
	NeedsGateLog(manifest string) (bool, error)
	// CI: pass, or the failing names (ci:<check>, ci-pending:<check>).
	CI(repo, sha string, late []string) (bool, []string, error)
	// Show: the file at sha, and whether it is in that commit.
	Show(repoDir, sha, path string) ([]byte, bool, error)
	// HasCommit: nil when sha is a commit in repoDir.
	HasCommit(repoDir, sha string) error
}

// Opts are Run's seams; empty fields take the real ones.
type Opts struct {
	Clone      string
	ConfigPath string                                   // default <Clone>/factory.yaml
	Checks     Checks                                   // default Exec{Clone}
	Log        func(manifest, stage, text string) error // default scripts/manifest.sh log
}

var (
	shaRE  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	repoRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)
)

type flags struct {
	manifest, stage, head, repoDir string
	runStarted                     time.Time
}

func parse(args []string) (flags, error) {
	var f flags
	vals := map[string]string{}
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if !strings.HasPrefix(a, "--") {
			pos = append(pos, a)
			continue
		}
		switch a {
		case "--stage", "--head", "--run-started", "--repo-dir":
		default:
			return f, fmt.Errorf("unknown flag %s", a)
		}
		if _, dup := vals[a]; dup {
			return f, fmt.Errorf("%s given twice", a)
		}
		if i+1 >= len(args) {
			return f, fmt.Errorf("%s needs a value", a)
		}
		vals[a] = args[i+1]
		i++
	}
	if len(pos) != 1 {
		return f, errors.New("usage: one MANIFEST")
	}
	f.manifest = pos[0]
	f.stage, f.head, f.repoDir = vals["--stage"], vals["--head"], vals["--repo-dir"]
	if !slices.Contains(stages, f.stage) {
		return f, fmt.Errorf("--stage %q: want execute or review", f.stage)
	}
	if !shaRE.MatchString(f.head) {
		return f, fmt.Errorf("--head %q: want 40 lower-case hex digits", f.head)
	}
	rs := vals["--run-started"]
	t, err := time.Parse(time.RFC3339, rs)
	if err != nil || !strings.HasSuffix(rs, "Z") {
		return f, fmt.Errorf("--run-started %q: want RFC 3339 in UTC (…Z)", rs)
	}
	f.runStarted = t
	if f.repoDir == "" {
		return f, errors.New("--repo-dir: needs the target repo's clone")
	}
	return f, nil
}

// Run is `factory iteration`.
func Run(args []string, o Opts, stdout, stderr io.Writer) int {
	f, err := parse(args)
	if err != nil {
		fmt.Fprintf(stderr, "iteration: %v (factory iteration --help)\n", err)
		return config.Usage
	}
	next, err := run(f, o)
	if err != nil {
		fmt.Fprintf(stderr, "iteration: REFUSED %v; no row written, no next\n", err)
		return config.Refused
	}
	fmt.Fprintf(stdout, "next=%s\n", next)
	return config.OK
}

func run(f flags, o Opts) (string, error) {
	if o.ConfigPath == "" {
		o.ConfigPath = filepath.Join(o.Clone, "factory.yaml")
	}
	if o.Checks == nil {
		o.Checks = Exec{Clone: o.Clone}
	}
	if o.Log == nil {
		o.Log = func(m, stage, text string) error {
			return script(o.Clone, "manifest.sh", "log", m, stage, text)
		}
	}
	mb, err := os.ReadFile(f.manifest)
	if err != nil {
		return "", fmt.Errorf("can't read the manifest: %w", err)
	}
	fm, err := manifest.Frontmatter(f.manifest, mb)
	if err != nil {
		return "", fmt.Errorf("the manifest: %w", err)
	}
	var head struct {
		ID   any    `yaml:"id"`
		Repo string `yaml:"repo"`
	}
	if err = yamlio.Decode(fm, &head); err != nil {
		return "", fmt.Errorf("the manifest's frontmatter can't be read: %w", err)
	}
	id, ok := head.ID.(int)
	if !ok || id <= 0 {
		return "", fmt.Errorf("the manifest's id is %v, not a positive issue number", head.ID)
	}
	if !repoRE.MatchString(head.Repo) {
		return "", fmt.Errorf("the manifest's repo %q is not OWNER/REPO", head.Repo)
	}
	item := fmt.Sprintf("%s#%d", head.Repo, id)
	rows, err := clock.Rows(mb)
	if err != nil {
		return "", fmt.Errorf("the manifest: log row: %w", err)
	}
	// A split item's cap counts its current planned PR's failed iterations
	// (#141, per-PR cap); the moved and repeated reads still see every row.
	sp, err := clock.ReadSplit(mb, rows)
	if err != nil {
		return "", fmt.Errorf("the manifest: the split plan: %w", err)
	}
	var this, before []Record
	capFrom := 0
	for i, r := range rows {
		if r.Stage != RowStage {
			continue
		}
		rec, perr := ParseRecord(r.Change)
		if perr != nil {
			return "", fmt.Errorf("a %s row at %s can't be read: %w", RowStage, r.When.Format(time.RFC3339), perr)
		}
		if i < sp.Marker {
			capFrom++
		}
		if r.When.Before(f.runStarted) {
			before = append(before, rec)
		} else {
			this = append(this, rec)
		}
	}
	c, err := ReadConfig(o.ConfigPath)
	if err != nil {
		return "", err
	}
	if err = o.Checks.HasCommit(f.repoDir, f.head); err != nil {
		return "", fmt.Errorf("--head %s is not a commit in %s: %w", f.head, f.repoDir, err)
	}
	// Only execute's ci-green lets a late check finish later (#207).
	var late []string
	if f.stage == "execute" {
		late = c.Late
	}
	obs, err := observe(f, o.Checks, c.Exit[f.stage], late, head.Repo, item, id)
	if err != nil {
		return "", err
	}
	rec := Decide(Input{
		Stage: f.stage, Head: f.head, Obs: obs, ThisRun: this, Before: before, Budget: c.RetryBudget,
		CapFrom: capFrom, Override: func(n int) bool { return sp.HasOverride(mb, n) },
	})
	if err = o.Log(f.manifest, RowStage, rec.String()); err != nil {
		return "", fmt.Errorf("the %s row could not be written to %s: %w", RowStage, f.manifest, err)
	}
	return rec.Next, nil
}

// observe evaluates the stage's predicates, in factory.yaml's order. A check
// that can't be read is an error (refused), never a pass.
func observe(f flags, ch Checks, names, late []string, repo, item string, id int) (Observation, error) {
	obs := Observation{Pass: true, Blocking: -1}
	failed := func(names ...string) {
		obs.Pass = false
		obs.Failing = append(obs.Failing, names...)
	}
	var body []byte
	var found, read bool
	readReview := func() error {
		if read {
			return nil
		}
		var err error
		body, found, err = ch.Show(f.repoDir, f.head, fmt.Sprintf("docs/work/%d/review.md", id))
		if err != nil {
			return fmt.Errorf("the review can't be read from the head: %w", err)
		}
		read = true
		return nil
	}
	for _, n := range names {
		switch n {
		case "gate-pass":
			need, err := ch.NeedsGateLog(f.manifest)
			if err != nil {
				return obs, fmt.Errorf("whether the repo needs a gate log can't be read: %w", err)
			}
			if !need {
				continue // #204: a pull-request repo with no gate targets; ci-green is the evidence
			}
			ok, name, err := ch.Gate(filepath.Dir(f.manifest), f.head, f.repoDir, repo)
			if err != nil {
				return obs, fmt.Errorf("the gate log check can't run: %w", err)
			}
			if !ok {
				failed(cmpOr(name, "gate:invalid-log"))
			}
		case "ci-green":
			ok, failing, err := ch.CI(repo, f.head, late)
			if err != nil {
				return obs, fmt.Errorf("CI on the head can't be read: %w", err)
			}
			if !ok {
				if len(failing) == 0 {
					failing = []string{"ci:unknown"}
				}
				failed(failing...)
			}
		case "review-on-head":
			if err := readReview(); err != nil {
				return obs, err
			}
			switch {
			case !found:
				failed("review:absent")
			case !reviewIsFor(body, item):
				failed("review:not-this-item")
			}
		case "no-open-blocking":
			if err := readReview(); err != nil {
				return obs, err
			}
			if !found {
				failed("review:absent")
				continue
			}
			fs, err := ReviewFindings(body, item)
			if err != nil {
				failed("review:findings-unreadable")
				continue
			}
			obs.Blocking, obs.Kinds = Blocking(fs)
			if obs.Blocking > 0 {
				failed("review:open-blocking")
			}
		}
	}
	return obs, nil
}

func cmpOr(s, def string) string {
	if s == "" {
		return def
	}
	return s
}

func reviewIsFor(b []byte, item string) bool {
	fm, err := manifest.Frontmatter("review.md", b)
	if err != nil {
		return false
	}
	var r struct {
		WorkItem string `yaml:"work_item"`
	}
	return yamlio.Decode(fm, &r) == nil && r.WorkItem == item
}

// Exec is the real Checks: the clone's own scripts and git.
type Exec struct{ Clone string }

var gateFailRE = regexp.MustCompile(`^gate-check: FAIL ([0-9a-f]{40}) (\S+)$`)

// Gate runs gate_log_check from scripts/lib/gate-log.sh on
// <workDir>/gate-<sha>.log; on a refusal it names the failing target from the
// log's last line, else gate:invalid-log.
func (e Exec) Gate(workDir, sha, repoDir, slug string) (bool, string, error) {
	log := filepath.Join(workDir, "gate-"+sha+".log")
	if _, err := os.Stat(log); errors.Is(err, os.ErrNotExist) {
		return false, "gate:no-log", nil
	} else if err != nil {
		return false, "", err
	}
	lib := filepath.Join(e.Clone, "scripts", "lib", "gate-log.sh")
	cmd := exec.Command("bash", "-c", `. "$1" || exit 2; gate_log_check "$2" "$3" "$4" "$5"`, "gate-log", lib, log, sha, repoDir, slug) //nolint:gosec,noctx // G204: the clone's own library, arguments as words
	var ee *exec.ExitError
	switch err := cmd.Run(); {
	case err == nil:
		return true, "", nil
	case errors.As(err, &ee) && ee.ExitCode() == 1:
	default:
		return false, "", err
	}
	b, err := os.ReadFile(log) //nolint:gosec // G304: the work folder's gate log
	if err != nil {
		return false, "", err
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if m := gateFailRE.FindStringSubmatch(lines[len(lines)-1]); m != nil && m[1] == sha {
		return false, "gate:" + m[2], nil
	}
	return false, "gate:invalid-log", nil
}

// NeedsGateLog runs scripts/manifest.sh needs-gate-log MANIFEST, advance's own
// rule (#204): exit 0 needs a log, 1 needs none; anything else, a crash or no
// script included, is an error carrying its output, never "needs none" (K1).
func (e Exec) NeedsGateLog(manifest string) (bool, error) {
	cmd := exec.Command(filepath.Join(e.Clone, "scripts", "manifest.sh"), "needs-gate-log", manifest) //nolint:gosec,noctx // G204: the clone's own script, arguments as words
	var errb bytes.Buffer
	cmd.Stderr = &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return true, nil
	case errors.As(err, &ee) && ee.ExitCode() == 1:
		return false, nil
	default:
		return false, fmt.Errorf("manifest.sh needs-gate-log: %w: %s", err, strings.TrimSpace(errb.String()))
	}
}

// CI runs scripts/merge-checks.sh REPO SHA once, with --late NAME for each
// late check (#207): exit 0 passes; 1 and 3 give the failing and pending
// checks from its lines; anything else is an error.
func (e Exec) CI(repo, sha string, late []string) (bool, []string, error) {
	args := []string{repo, sha}
	for _, n := range late {
		args = append(args, "--late", n)
	}
	cmd := exec.Command(filepath.Join(e.Clone, "scripts", "merge-checks.sh"), args...) //nolint:gosec,noctx // G204: the clone's own script
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	code := 0
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		code = ee.ExitCode()
	} else if err != nil {
		return false, nil, err
	}
	if code != 0 && code != 1 && code != 3 {
		return false, nil, fmt.Errorf("merge-checks.sh exit %d: %s", code, strings.TrimSpace(errb.String()))
	}
	names := CIFailing(out.String())
	return code == 0 && len(names) == 0, names, nil
}

// CIFailing reads merge-checks.sh's lines (name, verdict, completed_at,
// latest, tab-separated): FAILED and FAILED-THEN-PASSED are ci:<name>,
// pending is ci-pending:<name>, "pending (late)" is none (#207), and a summary
// saying no check runs yet is ci-pending:no-check-runs.
func CIFailing(out string) []string {
	var names []string
	for _, l := range strings.Split(out, "\n") {
		f := strings.Split(l, "\t")
		if len(f) == 4 {
			switch f[1] {
			case "FAILED", "FAILED-THEN-PASSED":
				names = append(names, "ci:"+f[0])
			case "pending":
				names = append(names, "ci-pending:"+f[0])
			}
			continue
		}
		if strings.HasPrefix(l, "merge-checks: ") && strings.Contains(l, "no check runs yet") {
			names = append(names, "ci-pending:no-check-runs")
		}
	}
	return names
}

// Show reads path at sha with git; a path not in the commit is not found.
func (e Exec) Show(repoDir, sha, path string) ([]byte, bool, error) {
	spec := sha + ":" + path
	if exec.Command("git", "-C", repoDir, "cat-file", "-e", spec).Run() != nil { //nolint:gosec,noctx // G204: git, arguments as words
		return nil, false, nil
	}
	b, err := exec.Command("git", "-C", repoDir, "show", spec).Output() //nolint:gosec,noctx // G204: git, arguments as words
	if err != nil {
		return nil, false, err
	}
	return b, true, nil
}

// HasCommit checks sha is a commit in repoDir.
func (e Exec) HasCommit(repoDir, sha string) error {
	out, err := exec.Command("git", "-C", repoDir, "cat-file", "-e", sha+"^{commit}").CombinedOutput() //nolint:gosec,noctx // G204: git, arguments as words
	if err != nil {
		return fmt.Errorf("%w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func script(clone, name string, args ...string) error {
	cmd := exec.Command(filepath.Join(clone, "scripts", name), args...) //nolint:gosec,noctx // G204: the clone's own script
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// readLate reads stages.execute.late_checks (#207): the checks execute's CI
// wait doesn't hold for. Absent is none; anything not a list of names is
// refused, and so is the key on any other stage, where nothing reads it.
func readLate(path string, st map[string]map[string]any) ([]string, error) {
	for s, m := range st {
		if _, ok := m["late_checks"]; ok && s != "execute" {
			return nil, fmt.Errorf("%s: stages.%s.late_checks is set; only stages.execute.late_checks is read", path, s)
		}
	}
	v, ok := st["execute"]["late_checks"]
	if !ok {
		return nil, nil
	}
	const key = "stages.execute.late_checks"
	items, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%s: %s is %v, not a list of check names", path, key, v)
	}
	var late []string
	for _, it := range items {
		name, ok := it.(string)
		switch {
		case !ok || name == "":
			return nil, fmt.Errorf("%s: %s holds %v, not a check name", path, key, it)
		case strings.HasPrefix(name, "-") || strings.ContainsAny(name, "\t\r\n"):
			return nil, fmt.Errorf("%s: %s holds %q: a check name doesn't start with - or hold a tab or line break", path, key, name)
		case slices.Contains(late, name):
			return nil, fmt.Errorf("%s: %s names %s twice", path, key, name)
		}
		late = append(late, name)
	}
	return late, nil
}
