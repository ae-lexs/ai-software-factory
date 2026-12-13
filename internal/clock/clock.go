// Package clock is S2 of #82 (factory#138): the run-time limits of one
// attempt. The coordinator reads the budgets from factory.yaml (D6, D8),
// computes the deadlines once before the launch (D3), and gives the child a
// soft deadline through a PreToolUse hook in the attempt's overlay (D1, D2).
// The hard deadline is the launcher's watchdog (D4, internal/runattempt).
//
// Limits (D8, wall-clock, enforced): execute 90 min and review 45 min per
// attempt, the item 240 min from its first claim in this run, grace 3 min.
// Targets (not enforced, recorded in metrics/flow.csv): 30/15/90 min.
package clock

import (
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/hookinput"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Budgets are factory.yaml's limits and targets, in minutes.
type Budgets struct {
	Clock       map[string]int // stages.<stage>.clock_minutes, execute and review
	Target      map[string]int // stages.<stage>.target_minutes
	ItemMinutes int            // run.item_minutes
	ItemTarget  int            // run.item_target_minutes
	Grace       int            // run.grace_minutes
	RetryBudget int            // stages.execute.retry_budget
}

// Stages are the stages an attempt can be in.
var Stages = []string{"execute", "review"}

type file struct {
	Stages map[string]map[string]any `yaml:"stages"`
	Run    map[string]any            `yaml:"run"`
}

// ReadBudgets reads the budgets from the factory.yaml at path. A missing,
// zero, negative or non-integer value is an error naming its key (exit 3).
func ReadBudgets(path string) (Budgets, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the clone's factory.yaml
	if err != nil {
		return Budgets{}, fmt.Errorf("can't read %s: %w", path, err)
	}
	var f file
	if err = yamlio.Decode(b, &f); err != nil {
		return Budgets{}, fmt.Errorf("%s can't be read: %w", path, err)
	}
	get := func(m map[string]any, field, key string) (int, error) {
		v, ok := m[field]
		if !ok || v == nil {
			return 0, fmt.Errorf("%s: %s is not set", path, key)
		}
		n, ok := v.(int)
		if !ok {
			return 0, fmt.Errorf("%s: %s is %v, not a whole number of minutes", path, key, v)
		}
		if n <= 0 {
			return 0, fmt.Errorf("%s: %s is %d; it must be more than 0", path, key, n)
		}
		if n > maxMinutes {
			return 0, fmt.Errorf("%s: %s is %d, over %d (a week)", path, key, n, maxMinutes)
		}
		return n, nil
	}
	out := Budgets{Clock: map[string]int{}, Target: map[string]int{}}
	for _, s := range Stages {
		m := f.Stages[s]
		if out.Clock[s], err = get(m, "clock_minutes", "stages."+s+".clock_minutes"); err != nil {
			return Budgets{}, err
		}
		if out.Target[s], err = get(m, "target_minutes", "stages."+s+".target_minutes"); err != nil {
			return Budgets{}, err
		}
	}
	if out.RetryBudget, err = get(f.Stages["execute"], "retry_budget", "stages.execute.retry_budget"); err != nil {
		return Budgets{}, err
	}
	for _, k := range []struct {
		key string
		dst *int
	}{{"item_minutes", &out.ItemMinutes}, {"item_target_minutes", &out.ItemTarget}, {"grace_minutes", &out.Grace}} {
		if *k.dst, err = get(f.Run, k.key, "run."+k.key); err != nil {
			return Budgets{}, err
		}
	}
	return out, nil
}

// Deadlines are one attempt's soft and hard deadlines (D3): soft is the
// earlier of the stage's limit from the attempt's start and the item's limit
// from its first claim in this run; hard is soft plus the grace. ItemBound
// says the item's limit set soft, so a stop there parks the item (D8).
type Deadlines struct {
	Soft, Hard time.Time
	ItemBound  bool
}

// Compute returns the deadlines; minute is one minute (tests shorten it).
func Compute(b Budgets, stage string, attemptStarted, itemStarted time.Time, minute time.Duration) Deadlines {
	stageEnd := attemptStarted.Add(time.Duration(b.Clock[stage]) * minute)
	itemEnd := itemStarted.Add(time.Duration(b.ItemMinutes) * minute)
	d := Deadlines{Soft: stageEnd}
	if !itemEnd.After(stageEnd) {
		d.Soft, d.ItemBound = itemEnd, true
	}
	d.Hard = d.Soft.Add(time.Duration(b.Grace) * minute)
	return d
}

// rowRE is one manifest log row: | <UTC> | <stage> | <change> |.
// maxMinutes caps a budget, so minutes stay far inside time.Duration.
const maxMinutes = 7 * 24 * 60

// legacyRE is an older manifest's date-only row (| YYYY-MM-DD | change |):
// not one of the clock's rows, skipped.
var legacyRE = regexp.MustCompile(`^\| \d{4}-\d\d-\d\d \|`)

var rowRE = regexp.MustCompile(`^\| (\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ) \| ([^|]+?) \| (.*) \|$`)

// Row is one manifest log row.
type Row struct {
	When          time.Time
	Stage, Change string
}

// Rows reads the manifest's log rows, in order. A line that looks like a row
// (a time in its first cell) but can't be read is an error, never skipped.
func Rows(manifest []byte) ([]Row, error) {
	var out []Row
	for i, l := range strings.Split(string(manifest), "\n") {
		if !strings.HasPrefix(l, "| 2") || legacyRE.MatchString(l) {
			continue
		}
		m := rowRE.FindStringSubmatch(l)
		if m == nil {
			return nil, fmt.Errorf("line %d looks like a log row but can't be read", i+1)
		}
		t, err := time.Parse(time.RFC3339, m[1])
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		out = append(out, Row{t, m[2], m[3]})
	}
	return out, nil
}

// ItemStarted is the time of the first "Claimed by session" row at or after
// runStarted (D3: a run starts when an unclaimed item is claimed).
func ItemStarted(rows []Row, runStarted time.Time) (time.Time, error) {
	for _, r := range rows {
		if !r.When.Before(runStarted) && strings.HasPrefix(r.Change, "Claimed by session ") {
			return r.When, nil
		}
	}
	return time.Time{}, fmt.Errorf("no \"Claimed by session\" row at or after the run's start %s", runStarted.UTC().Format(time.RFC3339))
}

// AttemptStage is the stage of a run (attempt) row's launch record.
const AttemptStage = "run (attempt)"

// Attempts counts the launch rows of stage's attempts, across every run: an
// attempt stopped at its limit counts like any other (D8).
func Attempts(rows []Row, stage string) int {
	n := 0
	for _, r := range rows {
		if r.Stage == AttemptStage && strings.HasPrefix(r.Change, "attempt_started=") && strings.Contains(" "+r.Change+" ", " stage="+stage+" ") {
			n++
		}
	}
	return n
}

// HasOverride reports whether the manifest's body holds Alexis's override
// line for execute attempt n, in the form manifest.sh's attempt guard reads.
func HasOverride(manifest []byte, n int) bool {
	re := regexp.MustCompile(fmt.Sprintf(`(?m)^Override: execute attempt %d, Alexis \d{4}-\d\d-\d\d, https://\S+$`, n))
	return re.Match(Body(manifest))
}

// HookHelp is `factory hook clock --help`.
const HookHelp = `factory hook clock: the soft clock limit of one attempt (factory#138 D1, D2).
A PreToolUse hook, only ever in a per-attempt overlay that run-attempt writes:
  factory hook clock --deadline <RFC 3339 UTC> --manifest PATH --factory-home DIR
Before the deadline: exit 0, no output. At or after it: exit 2 (the call is
denied) unless the call is Bash and its command is exactly one of
  <DIR>/scripts/checkpoint.sh <PATH> '<text>'
  <DIR>/scripts/claim.sh release <PATH>
with each path written as one shell word: bare when it holds only
A-Z a-z 0-9 _ . / @ % + = : , -, otherwise in single quotes; <text> in single
quotes, with no quote and no control character. Anything else, a missing or
unreadable flag, a repeated or unknown flag, and unreadable input: exit 2.
The hook exits only 0 or 2: any other code would let the call through.
`

// Hook is `factory hook clock`; it returns 0 (allow) or 2 (deny) only.
func Hook(args []string, stdin io.Reader, now time.Time, stderr io.Writer) int {
	deny := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(stderr, "clock: denied: %s\n", fmt.Sprintf(format, a...))
		return 2
	}
	var deadline, manifest, home string
	dst := map[string]*string{"--deadline": &deadline, "--manifest": &manifest, "--factory-home": &home}
	seen := map[string]bool{}
	if len(args)%2 != 0 {
		return deny("usage: hook clock --deadline T --manifest PATH --factory-home DIR (each once); the hook fails closed")
	}
	for i := 0; i+1 < len(args); i += 2 {
		k, v := args[i], args[i+1]
		p, ok := dst[k]
		if !ok || seen[k] || v == "" {
			return deny("usage: hook clock --deadline T --manifest PATH --factory-home DIR (each once); the hook fails closed")
		}
		seen[k] = true
		*p = v
	}
	if len(seen) != len(dst) {
		return deny("usage: hook clock --deadline T --manifest PATH --factory-home DIR (each once); the hook fails closed")
	}
	dl, err := time.Parse(time.RFC3339, deadline)
	if err != nil || !strings.HasSuffix(deadline, "Z") {
		return deny("--deadline %q is not an RFC 3339 UTC time; the hook fails closed", deadline)
	}
	in, err := hookinput.Read(stdin)
	if err != nil {
		return deny("the hook input can't be read (%v); the hook fails closed", err)
	}
	tool, _, err := in.String("tool_name")
	if err != nil {
		return deny("the hook input can't be read (%v); the hook fails closed", err)
	}
	ti, _, err := in.Object("tool_input")
	if err != nil {
		return deny("the hook input can't be read (%v); the hook fails closed", err)
	}
	cmd := ""
	if ti != nil && tool == "Bash" {
		if cmd, _, err = ti.String("command"); err != nil {
			return deny("the hook input can't be read (%v); the hook fails closed", err)
		}
	}
	if now.Before(dl) {
		return 0
	}
	if tool == "Bash" && Allowed(cmd, home, manifest) {
		return 0
	}
	return deny("the attempt's soft deadline %s has passed; only these two commands run now, exactly as written: %s release %s, and %s %s '<text>'",
		deadline, word(home+"/scripts/claim.sh"), word(manifest), word(home+"/scripts/checkpoint.sh"), word(manifest))
}

// safeWord is a word the shell reads as itself, with no quoting.
var safeWord = regexp.MustCompile(`^[A-Za-z0-9_./@%+=:,-]+$`)

// word is p as one shell word, or "" when p can't be one (it holds a quote or
// a control character).
func word(p string) string {
	if safeWord.MatchString(p) {
		return p
	}
	if p == "" || strings.ContainsAny(p, "'") || hasControl(p) {
		return ""
	}
	return "'" + p + "'"
}

func hasControl(s string) bool {
	return strings.IndexFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0
}

// Allowed reports whether cmd is exactly one of the two forms (D2 a). There
// is no grammar: cmd is compared with the forms built from home and manifest.
func Allowed(cmd, home, manifest string) bool {
	ck, cl, m := word(home+"/scripts/checkpoint.sh"), word(home+"/scripts/claim.sh"), word(manifest)
	if ck == "" || cl == "" || m == "" {
		return false
	}
	if cmd == cl+" release "+m {
		return true
	}
	rest, ok := strings.CutPrefix(cmd, ck+" "+m+" '")
	if !ok || !strings.HasSuffix(rest, "'") {
		return false
	}
	text := strings.TrimSuffix(rest, "'")
	return text != "" && !strings.ContainsAny(text, "'") && !hasControl(text)
}
