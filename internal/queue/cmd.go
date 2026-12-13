package queue

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// Help is `factory queue --help`.
const Help = `factory queue: the run queue for one phase, and the leaf check (factory#141).
  factory queue --phase N OWNER/REPO     the items factory run --phase N would run, in order
  factory queue --leaf OWNER/REPO#N      exit 0 for a leaf; refuse a parent, naming its children
--phase  lists three sections, one item per line:
           queue    #<n> <stage> order=<Order|-> (run order: Order, unset last, then number)
           skipped  #<n> <why> (a parent, held by a session, blocked, unreadable)
           not run  #<n> <why> (a stage the loop doesn't run, D1; no manifest yet)
         Only items whose Project Phase is N are listed. A closed issue is never
         queued: if its manifest is not done it is skipped as stale, else left out.
         Stage, owner and blocked_by come from the repo's manifests (its work
         root in the local config); Phase, Order and the sub-issue count from
         scripts/tracker-gh.sh queue-fields; each blocker's state from
         tracker-gh.sh issue-state. A blocker or manifest that can't be read
         keeps its item out, with the reason. It reads; it claims nothing.
--leaf   reads scripts/tracker-gh.sh sub-issues. A parent is refused, for
         example "#16 is a parent; run one of its children: #104, #24"; a
         read that fails refuses too (a parent never reads as a leaf).
Exit 0 ok; 2 usage; 3 refused (a parent, a tracker read refused, an
unreadable config, work root or queue-fields line); 4 deferred (the tracker's
budget is spent or a rate limit couldn't be waited out: try at the next stop).
`

// Exit codes.
const (
	OK       = 0
	Usage    = 2
	Refused  = 3
	Deferred = 4
)

// ErrDeferred is a tracker read that exited 4.
var ErrDeferred = errors.New("deferred (tracker-gh.sh exit 4)")

// Exec is the real Tracker: scripts/tracker-gh.sh in the clone.
type Exec struct{ Clone string }

func (e Exec) run(args ...string) ([]byte, error) {
	cmd := exec.Command(filepath.Join(e.Clone, "scripts", "tracker-gh.sh"), args...) //nolint:gosec,noctx // G204: the clone's own script, arguments as words
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	err := cmd.Run()
	var ee *exec.ExitError
	switch {
	case err == nil:
		return out.Bytes(), nil
	case errors.As(err, &ee) && ee.ExitCode() == 4:
		return nil, fmt.Errorf("%w: %s", ErrDeferred, strings.TrimSpace(errb.String()))
	case errors.As(err, &ee):
		return nil, fmt.Errorf("tracker-gh.sh %s exit %d: %s", args[0], ee.ExitCode(), strings.TrimSpace(errb.String()))
	default:
		return nil, err
	}
}

// QueueFields is tracker-gh.sh queue-fields.
func (e Exec) QueueFields(repo string) ([]byte, error) { return e.run("queue-fields", repo) }

// IssueState is tracker-gh.sh issue-state: OPEN or CLOSED.
func (e Exec) IssueState(ref string) (string, error) {
	r, n, _ := strings.Cut(ref, "#")
	b, err := e.run("issue-state", r, n)
	if err != nil {
		return "", err
	}
	return strings.TrimSuffix(string(b), "\n"), nil
}

// SubIssues is tracker-gh.sh sub-issues: OWNER/REPO#N lines.
func (e Exec) SubIssues(repo string, n int) ([]string, error) {
	b, err := e.run("sub-issues", repo, strconv.Itoa(n))
	if err != nil {
		return nil, err
	}
	s := strings.TrimSuffix(string(b), "\n")
	if s == "" {
		return nil, nil
	}
	kids := strings.Split(s, "\n")
	for _, k := range kids {
		if !refRE.MatchString(k) {
			return nil, fmt.Errorf("tracker-gh.sh sub-issues printed %q, not OWNER/REPO#N", k)
		}
	}
	return kids, nil
}

// Opts are Run's seams.
type Opts struct {
	Clone   string
	Env     config.Env
	Tracker Tracker // default Exec{Clone}
}

var repoRE = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

// Run is `factory queue ARGS`.
func Run(args []string, o Opts, stdout, stderr io.Writer) int {
	switch {
	case len(args) == 3 && args[0] == "--phase":
		return RunPhase(args[1], args[2], o, stdout, stderr)
	case len(args) == 2 && args[0] == "--leaf":
		m := refRE.FindStringSubmatch(args[1])
		if m == nil {
			fmt.Fprintf(stderr, "queue: usage: --leaf wants OWNER/REPO#N, got %q\n", args[1])
			return Usage
		}
		t := o.Tracker
		if t == nil {
			t = Exec{o.Clone}
		}
		n, err := strconv.Atoi(m[2])
		if err != nil {
			fmt.Fprintf(stderr, "queue: usage: %q: %v\n", args[1], err)
			return Usage
		}
		if err := Leaf(m[1], n, t); err != nil {
			fmt.Fprintf(stderr, "queue: REFUSED %v\n", err)
			return codeOf(err)
		}
		fmt.Fprintf(stdout, "%s: a leaf\n", args[1])
		return OK
	}
	fmt.Fprint(stderr, Help)
	return Usage
}

// RunPhase is `factory queue --phase N OWNER/REPO` (args after the flag).
func RunPhase(phase, repo string, o Opts, stdout, stderr io.Writer) int {
	r, code, err := Load(phase, repo, o)
	if err != nil {
		fmt.Fprintf(stderr, "queue: %v\n", err)
		return code
	}
	Print(r, stdout)
	return OK
}

// Load builds the queue for phase in repo: the manifests under the repo's work
// root, the Project's fields, each blocker's state. The error carries the
// exit code (Usage, Refused or Deferred) and says why (factory#141: shared
// by factory queue and factory run).
func Load(phase, repo string, o Opts) (Result, int, error) {
	t := o.Tracker
	if t == nil {
		t = Exec{o.Clone}
	}
	if phase == "" || strings.ContainsAny(phase, " \t\n") {
		return Result{}, Usage, fmt.Errorf("usage: --phase %q is not a phase name", phase)
	}
	if !repoRE.MatchString(repo) {
		return Result{}, Usage, fmt.Errorf("usage: %q is not OWNER/REPO", repo)
	}
	cfg, err := config.Load(config.Path(o.Env), o.Env)
	if err != nil {
		return Result{}, Refused, fmt.Errorf("REFUSED the local config can't be read: %w", err)
	}
	root := ""
	for _, r := range cfg.Repos {
		if strings.EqualFold(r.Name, repo) {
			root = r.Root
		}
	}
	if root == "" {
		return Result{}, Refused, fmt.Errorf("REFUSED %s is not in the local config's FACTORY_REPOS", repo)
	}
	ms, err := ReadManifests(root, repo)
	if err != nil {
		return Result{}, Refused, fmt.Errorf("REFUSED %w", err)
	}
	raw, err := t.QueueFields(repo)
	if err != nil {
		return Result{}, codeOf(err), fmt.Errorf("REFUSED the Project can't be read: %w", err)
	}
	fields, err := ParseFields(raw)
	if err != nil {
		return Result{}, Refused, fmt.Errorf("REFUSED %w", err)
	}
	return Build(repo, phase, ms, fields, t), OK, nil
}

func codeOf(err error) int {
	if errors.Is(err, ErrDeferred) {
		return Deferred
	}
	return Refused
}

// Print writes r's three sections.
func Print(r Result, w io.Writer) {
	fmt.Fprintln(w, "queue")
	for _, e := range r.Queue {
		o := "-"
		if e.HasOrder {
			o = strconv.FormatFloat(e.Order, 'f', -1, 64)
		}
		fmt.Fprintf(w, "  #%d %s order=%s\n", e.ID, e.Stage, o)
	}
	fmt.Fprintln(w, "skipped")
	for _, s := range r.Skipped {
		fmt.Fprintf(w, "  #%d %s\n", s.ID, s.Reason)
	}
	fmt.Fprintln(w, "not run")
	for _, s := range r.NotRun {
		fmt.Fprintf(w, "  #%d %s\n", s.ID, s.Reason)
	}
}
