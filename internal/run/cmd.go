package run

import (
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/queue"
)

// Exit codes.
const (
	OK      = 0
	Stopped = 1 // the run stopped on a stop-the-line event (the report says which)
	Usage   = 2
	Refused = 3
)

// Help is `factory run --help`.
const Help = `factory run: the serial loop over one phase's queue (factory#141, #82 D8).
  factory run --phase N --minutes M [--agent-merge] OWNER/REPO
  factory run --phase N --dry-run OWNER/REPO
  factory run --render N --manifest FILE --out FILE [--phase N] OWNER/REPO
  factory run --help
--phase N      the Project Phase to run; the queue is factory queue --phase N
--minutes M    the run clock, required, no default (D10): no attempt launches
               when the time left is below its stage's clock_minutes plus
               run.grace_minutes
--agent-merge  Alexis's leave for the agent to squash-merge a review PASS
               (stages/review.md, Agent merge); without it a PASS parks
--dry-run      list, in order, the items the run would pick, then those it
               skips and those it doesn't run; claims, launches and writes
               nothing
--render N     the dry render (#215): write to --out the execute prompt the
               run would hand item N's child, rendered from the manifest,
               the issue and the repo's standards, in a fresh clone under
               FACTORY_SCRATCH_ROOT, and run the prompt check on it as
               run-attempt would; exit 0 when it passes, 3 when it doesn't.
               It launches, claims and stores nothing
--manifest FILE  with --render: the manifest to render from (anywhere; a
               branch it lacks is named and set there)
--out FILE     with --render: where the prompt is written
--help         print this text (also -h and help); the first argument only
The loop (spec steps 1-7): origin/main must be green (merge-checks.sh
--wait, at most 10 minutes), at the start and between items. Each queued item runs execute and
review only (D1). Before each child the coordinator runs sync-check.sh and
claims the item for the child's session U (claim.sh claim MANIFEST U, D3),
and releases it after the child exits. Execute: a new child for the first attempt of the item in the
run; after a review FAIL, continuation.Decide picks a continued child
(run-attempt --resume U) or a fresh one (D5, rule 7 b). After it, the
coordinator runs the D9 check, gate-check.sh --repo (only where manifest.sh
needs-gate-log says a log is needed, #204; elsewhere the link
to the head's checks is execute's evidence), waits for the head's
checks (merge-checks.sh --wait --late NAME for each of
stages.execute.late_checks, so test-macos may still be pending), then factory iteration itself (D7); a pass
advances the manifest to review.
The prompt (#215): each child's prompt is rendered self-contained
(internal/prompt). factory-new writes the stored prompt, for its number,
frontmatter and Stage entered; the run replaces the rest with the spec quoted
from the issue, the branch (the manifest's; when null, repo-standards.sh
branch-name from the title's type, set in the manifest; a title with no type
is a refusal), the commands the stage overlay allows, the repo's rule files and
pull request template that are in its clone, the steps, and the stage
rules inline, so the child needs nothing outside its clone and its prompt.
Each item's working copy is a clone (git clone --local) of the repo's clone in
the run's folder under FACTORY_SCRATCH_ROOT, never a worktree, so a sandboxed
session can make it (#290). Its origin is GitHub, and it runs the hooks in its
.githooks folder, or the repo's clone's own when it has none. At the run's end
a clone is removed when it has no uncommitted file (the child's pr-body.md
doesn't count once the pull request has its text), no file that git ignores
but bin/factory, and no commit that isn't on origin; any other is kept, and
named on stdout. --render's clone is never removed.
Its Skills section (#222) carries the factory's skills that apply, for execute
and review: those the repo's standards list (repo-standards.sh OWNER/REPO
skills), those a skill:NAME label on the issue adds, and those the spec names;
each by path when the child's own files hold it, else its whole text. A
reviewer gets the factory's skill, by path only when the head's copy is the
same, and a skill the factory doesn't have as the repo's origin/main has it:
never the head's own version. A listed or labelled skill that isn't there, or
labels that can't be read, is a refusal; so is one only the spec names, in the
prompt check for execute and at the render for review.
An execute prompt's attempt is the launches so far plus one, from the manifest; a
newest prompt that was never launched (its Ran in session still the
placeholder) is removed and its number used again. The execute child is
launched with a copy of stages/overlays/execute.json that denies Read and Edit
on the notes repo (FACTORY_NOTES_REPO, required) and the factory clone. Nothing
else holds the execute child to its clone: its file tools can still reach
other paths, the coordinator scratch included, and its Bash (git, make, gh) is
not sandboxed.
run-attempt checks the prompt before the launch (run-attempt --help lists what
it refuses). After a child, the run records the manifest: its pr,
when null, from the open pull request whose head is the branch, and a run
(record) row with the head and the commits since main. Review: the D9 check, the handed set
(factory review-folder, with the PR body's link check in checks/; it and
the reviewer's run-attempt OUT are made in the run's review root, a new
folder in ~/.cache/ai-software-factory/review/, outside every root the
reviewer sandbox denies; one in FACTORY_SCRATCH_ROOT is refused at start), a new
reviewer child with --no-session-persistence, its review.md committed on the
reviewed head and pushed without force (a branch that moved during the review
parks the item, nothing committed), then factory iteration; a FAIL reopens to
execute. An agent merge first checks the merge rules (origin's branch is the
review commit, its one parent the reviewed head, and it changes only the
item's review files; the branch up to date with main; the PR body's link
check) and then asks scripts/merge-eligible.sh --wait, the one required check
(#104; --help lists its conditions; it waits at most 10 minutes for the checks
main requires, and for no other, #289): it merges only on
exit 0, then advances to verify. The local
branch is moved to a new head by fast-forward only; a move that would drop
commits, or of a branch checked out in a worktree, is refused and parks. next=stop, a review PASS without --agent-merge, a merge, or any
step that fails parks the item: a decision table on the issue and a run
(park) row, both carrying agent_merge=yes|no (D8); then the next item. A refused claim skips the item.
Stop-the-line (D9): origin/main red; a child whose session id is not U; a
claim that can't be released; a diff that touches .github/workflows/,
.gitleaks*, Makefile or factory.yaml's gate: line, or deletes a test file (a
heuristic; rule 1 stops for Alexis). A diff that can't be read parks its item,
which then goes no further in the run: no gate, review or merge (#246); the
next item runs. A resumed child that reports another id
parks its item and turns continuation off for the rest of the run (D6).
Every gh and git network call the loop or its scripts make has a limit (#218):
120 s, or FACTORY_NET_TIMEOUT (1 to 600); a git push has 30 minutes, since the
pre-push hook runs inside it. At the limit the call's process group is stopped,
and the call fails, as any failed call does, with a reason that names the call
and the limit. Ctrl-C stops the call the run is in. SIGTERM or
SIGHUP to the run alone stops only a call it makes itself: one made through a
script (the board, the check reads) ends at its limit. SIGKILL stops neither,
and a push can still land after it. The child's own commands have no such limit.
The run report (D11) is FACTORY_REPORTS/<date>-run-phase-<N>.md, written at
every stop from the loop's own record of each child; it is never posted.
It refuses to start, --dry-run and --render included, when bin/factory is older
than main's last Go change (#263): after a fetch of the factory clone's origin
main, that main has a commit under cmd/, internal/, go.mod or go.sum that the
binary's commit (factory commit) lacks, or that can't be told.
Needs FACTORY_SCRATCH_ROOT and FACTORY_REPORTS in the local config, and the
repo's clone in FACTORY_REPOS. Needs FACTORY_AGENT_ACCOUNT and that login's
GitHub noreply address in FACTORY_COMMIT_IDENTITIES, set in the config file
itself: the review commit's author and committer (#222), refused at start
otherwise. Needs FACTORY_AGENT_GH_CONFIG_DIR there too, the gh config folder
where that login is logged in: each child's gh account, which run-attempt
checks before it launches the child (#296). Needs the owner key in factory.yaml,
the GitHub login of the person each child assigns its pull request to; the
agent account is refused there (#301). PUBLIC_ARTIFACT_DENY_FILE is read once from
the local config and must be a regular file (refused otherwise, naming it);
every public-artifact check the run makes, the park comment's included, gets
that path, whatever the run's own environment holds (#215). A park comment
says <local path> in place of each local path in its reason; the run (park)
row keeps the reason as it is.
Exit 0 the queue ran out or the clock stopped the run; 1 stop-the-line; 2
usage; 3 refused (config, queue read, report write).
`

// flagTable is every flag parse accepts, and whether it takes a value: parse
// refuses any other, so what reads it (Flags) reads the parser's own list.
var flagTable = map[string]bool{
	"--phase": true, "--minutes": true, "--agent-merge": false, "--dry-run": false,
	"--render": true, "--manifest": true, "--out": true,
}

// Flags lists the flags `factory run` accepts, sorted (the help's test, #218).
func Flags() []string { return slices.Sorted(maps.Keys(flagTable)) }

type args struct {
	phase, repo        string
	minutes            int
	agentMerge, dryRun bool
	// --render N --manifest FILE --out FILE: the dry render (#215).
	render        int
	manifest, out string
}

func parse(a []string) (args, error) {
	var r args
	seen := map[string]bool{}
	for len(a) > 0 {
		k := a[0]
		a = a[1:]
		if seen[k] {
			return r, fmt.Errorf("%s given twice", k)
		}
		seen[k] = true
		takes, known := flagTable[k]
		if !known {
			if strings.HasPrefix(k, "-") || r.repo != "" {
				return r, fmt.Errorf("unexpected %q", k)
			}
			r.repo = k
			continue
		}
		v := ""
		if takes {
			if len(a) == 0 || a[0] == "" {
				return r, fmt.Errorf("%s needs a value", k)
			}
			v, a = a[0], a[1:]
		}
		switch k {
		case "--manifest":
			r.manifest = v
		case "--out":
			r.out = v
		case "--render":
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				return r, fmt.Errorf("--render %q is not an issue number", v)
			}
			r.render = n
		case "--phase":
			r.phase = v
		case "--minutes":
			n, err := strconv.Atoi(v)
			if err != nil || n <= 0 {
				return r, fmt.Errorf("--minutes %q is not a positive whole number", v)
			}
			r.minutes = n
		case "--agent-merge":
			r.agentMerge = true
		case "--dry-run":
			r.dryRun = true
		default:
			return r, fmt.Errorf("%s is in the flag table and parse doesn't read it", k)
		}
	}
	if r.render != 0 || r.manifest != "" || r.out != "" {
		switch {
		case r.render == 0 || r.manifest == "" || r.out == "" || r.repo == "":
			return r, fmt.Errorf("--render N needs --manifest FILE, --out FILE and OWNER/REPO")
		case r.dryRun || r.agentMerge || r.minutes != 0:
			return r, fmt.Errorf("--render takes no --dry-run, --minutes or --agent-merge")
		}
		return r, nil
	}
	switch {
	case r.phase == "" || r.repo == "":
		return r, fmt.Errorf("--phase and OWNER/REPO are required")
	case r.dryRun && (r.agentMerge || r.minutes != 0):
		return r, fmt.Errorf("--dry-run takes no --minutes or --agent-merge")
	case !r.dryRun && r.minutes == 0:
		return r, fmt.Errorf("--minutes is required (no default, D10)")
	}
	return r, nil
}

// CmdOpts are Main's seams.
type CmdOpts struct {
	Clone   string
	Env     config.Env
	Tracker queue.Tracker // nil: the real tracker
	// Fresh refuses a binary older than main's last Go change (factory#263);
	// nil is a refusal.
	Fresh  func() error
	NewEnv func(e *Exec) Env
}

// Main is `factory run ARGS`.
func Main(a []string, o CmdOpts, stdout, stderr io.Writer) int {
	r, err := parse(a)
	if err != nil {
		fmt.Fprintf(stderr, "run: usage: %v\n%s", err, Help)
		return Usage
	}
	// Every mode reads or drives the loop's own code, so all of them refuse.
	if o.Fresh == nil {
		fmt.Fprintln(stderr, "run: REFUSED the binary's commit was not checked")
		return Refused
	}
	if err = o.Fresh(); err != nil {
		fmt.Fprintf(stderr, "run: REFUSED %v\n", err)
		return Refused
	}
	qo := queue.Opts{Clone: o.Clone, Env: o.Env, Tracker: o.Tracker}
	if r.dryRun {
		q, code, lerr := queue.Load(r.phase, r.repo, qo)
		if lerr != nil {
			fmt.Fprintf(stderr, "run: %v\n", lerr)
			return code
		}
		fmt.Fprintf(stdout, "dry run: factory run --phase %s would pick, in order:\n", r.phase)
		for i, e := range q.Queue {
			fmt.Fprintf(stdout, "  %d. #%d (%s)\n", i+1, e.ID, e.Stage)
		}
		if len(q.Queue) == 0 {
			fmt.Fprintln(stdout, "  nothing: the queue is empty")
		}
		queue.Print(q, stdout)
		return OK
	}
	cfg, err := config.Load(config.Path(o.Env), o.Env)
	if err != nil {
		fmt.Fprintf(stderr, "run: REFUSED the local config can't be read: %v\n", err)
		return Refused
	}
	scratch, reports := cfg.Values["FACTORY_SCRATCH_ROOT"], cfg.Values["FACTORY_REPORTS"]
	repoDir, workRoot := "", ""
	for _, x := range cfg.Repos {
		if strings.EqualFold(x.Name, r.repo) {
			repoDir, workRoot = x.Clone, x.Root
		}
	}
	for k, v := range map[string]string{"FACTORY_NOTES_REPO": cfg.Values["FACTORY_NOTES_REPO"], "FACTORY_SCRATCH_ROOT": scratch, "FACTORY_REPORTS": reports, "the repo's clone (FACTORY_REPOS)": repoDir, "PUBLIC_ARTIFACT_DENY_FILE": cfg.Values["PUBLIC_ARTIFACT_DENY_FILE"]} {
		if !filepath.IsAbs(v) {
			fmt.Fprintf(stderr, "run: REFUSED %s is not set to an absolute path in the local config\n", k)
			return Refused
		}
	}
	// The deny file, resolved once here, is what every comment's check reads
	// (#215 b). One that is missing, or isn't a regular file, would fail the
	// first park closed and stop the line; refuse before anything is claimed.
	deny := cfg.Values["PUBLIC_ARTIFACT_DENY_FILE"]
	if why := readableFile(deny); why != "" {
		fmt.Fprintf(stderr, "run: REFUSED PUBLIC_ARTIFACT_DENY_FILE=%s from the local config %s; the public-artifact check would fail every comment closed\n", deny, why)
		return Refused
	}
	started := time.Now().UTC().Truncate(time.Second)
	if r.render != 0 {
		return render(r, &Exec{Clone: o.Clone, Repo: r.repo, RepoDir: repoDir, Phase: cmpOr(r.phase, "none: a dry render"), Started: started,
			Scratch: filepath.Join(scratch, "render-"+started.Format("20060102T150405Z"))}, stdout, stderr)
	}
	// What the run commits as, checked before anything is claimed (#222).
	agent, email, err := cfg.AgentIdentity()
	if err != nil {
		fmt.Fprintf(stderr, "run: REFUSED %v\n", err)
		return Refused
	}
	// Whose GitHub account its children act as (#296); run-attempt reads it too.
	if _, err = cfg.AgentGHConfigDir(); err != nil {
		fmt.Fprintf(stderr, "run: REFUSED %v\n", err)
		return Refused
	}
	// Who its pull requests are assigned to (#301).
	if err = checkOwner(o.Clone, agent); err != nil {
		fmt.Fprintf(stderr, "run: REFUSED %v\n", err)
		return Refused
	}
	e := &Exec{AgentName: agent, AgentEmail: email, Clone: o.Clone, Repo: r.repo, RepoDir: repoDir, Phase: r.phase, Started: started, Reports: reports,
		Deny: deny, AgentMerge: r.agentMerge, NotesRepo: cfg.Values["FACTORY_NOTES_REPO"],
		DenyRoots: []string{workRoot, cfg.Values["FACTORY_PROMPTS"], reports},
		Scratch:   filepath.Join(scratch, "run-"+started.Format("20060102T150405Z")),
		Load: func() (queue.Result, error) {
			q, _, qerr := queue.Load(r.phase, r.repo, qo)
			return q, qerr
		}}
	rr, rerr := newReviewRoot(scratch, started)
	if rerr != nil {
		fmt.Fprintf(stderr, "run: REFUSED %v\n", rerr)
		return Refused
	}
	e.ReviewRoot = rr
	if merr := os.MkdirAll(e.Scratch, 0o750); merr != nil {
		fmt.Fprintf(stderr, "run: REFUSED the run folder can't be made: %v\n", merr)
		return Refused
	}
	var env Env = e
	if o.NewEnv != nil {
		env = o.NewEnv(e)
	}
	rep := Run(env, Opts{Phase: r.phase, Minutes: r.minutes, AgentMerge: r.agentMerge})
	for _, k := range e.Cleanup() {
		fmt.Fprintf(stdout, "run: kept %s\n", k)
	}
	// A second run of the phase on the same day gets -2, -3, ...: a report
	// is never overwritten (stored reports are never edited).
	path := filepath.Join(reports, rep.Name())
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: FACTORY_REPORTS from the local config
	for k := 2; err != nil && os.IsExist(err) && k < 100; k++ {
		path = filepath.Join(reports, strings.TrimSuffix(rep.Name(), ".md")+"-"+strconv.Itoa(k)+".md")
		f, err = os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: as above
	}
	if err != nil {
		fmt.Fprintf(stderr, "run: REFUSED the report can't be written at %s: %v\n", path, err)
		return Refused
	}
	werr := rep.Write(f)
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		fmt.Fprintf(stderr, "run: REFUSED the report can't be written at %s: %v\n", path, werr)
		return Refused
	}
	fmt.Fprintf(stdout, "run: stopped: %s\nrun: report %s\n", rep.Stop, path)
	switch {
	case strings.HasPrefix(rep.Stop, "stop-the-line"):
		return Stopped
	case strings.HasPrefix(rep.Stop, errQueue):
		return Refused
	}
	return OK
}

func cmpOr(s, d string) string {
	if s == "" {
		return d
	}
	return s
}

// render is --render: the prompt the run would hand item N's execute child,
// from the manifest named (it need not be in the work root), checked as
// run-attempt checks it before a launch. It launches nothing, claims nothing
// and writes no stored prompt; the branch it names, when the manifest has
// none, is set in that manifest.
func render(r args, e *Exec, stdout, stderr io.Writer) int {
	if err := os.MkdirAll(e.Scratch, 0o750); err != nil {
		fmt.Fprintf(stderr, "run: REFUSED the render folder can't be made: %v\n", err)
		return Refused
	}
	ps, err := e.RenderDry(r.render, r.manifest, r.out)
	if err != nil {
		fmt.Fprintf(stderr, "run: REFUSED the prompt of #%d can't be rendered: %v\n", r.render, err)
		return Refused
	}
	fmt.Fprintf(stdout, "render: #%d's execute prompt written to %s; clone %s\n", r.render, r.out, e.worktrees[r.render])
	if len(ps) > 0 {
		for _, p := range ps {
			fmt.Fprintf(stdout, "render: prompt check: %s\n", p)
		}
		fmt.Fprintf(stderr, "run: REFUSED the prompt check found %d problems; run-attempt would not launch it\n", len(ps))
		return Refused
	}
	fmt.Fprintln(stdout, "render: prompt check: passed")
	return OK
}

// readableFile is "" when path is a regular file this process can open, else
// why not.
func readableFile(path string) string {
	f, err := os.Open(path) //nolint:gosec // G304: PUBLIC_ARTIFACT_DENY_FILE from the local config
	if err != nil {
		return "can't be read: " + err.Error()
	}
	defer func() { _ = f.Close() }()
	fi, err := f.Stat()
	if err != nil {
		return "can't be read: " + err.Error()
	}
	if !fi.Mode().IsRegular() {
		return "is not a regular file"
	}
	return ""
}

// newReviewRoot makes the run's review root, a new folder in
// ~/.cache/ai-software-factory/review/. The reviewer sandbox denies the
// coordinator scratch, the notes repo, the factory clone, the per-user temp
// folder (on Linux, /tmp) and Claude Code's /tmp/claude*, and refuses a
// handed set or a write root in any of them; the home folder is none of
// those. A root that still lands in FACTORY_SCRATCH_ROOT (a home there) is
// refused here, before anything is claimed, and removed again.
func newReviewRoot(scratchRoot string, started time.Time) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("the review root can't be made: %w", err)
	}
	base := filepath.Join(home, ".cache", "ai-software-factory", "review")
	if err = os.MkdirAll(base, 0o700); err != nil {
		return "", fmt.Errorf("the review root can't be made: %w", err)
	}
	root, err := os.MkdirTemp(base, "run-"+started.Format("20060102T150405Z")+"-")
	if err != nil {
		return "", fmt.Errorf("the review root can't be made: %w", err)
	}
	for _, s := range []string{scratchRoot, resolved(scratchRoot)} {
		for _, r := range []string{root, resolved(root)} {
			if rel, rerr := filepath.Rel(s, r); rerr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				_ = os.Remove(root)
				return "", fmt.Errorf("the review root %s is in FACTORY_SCRATCH_ROOT %s (HOME=%s): review-folder would refuse every review", root, scratchRoot, home)
			}
		}
	}
	return root, nil
}

func resolved(p string) string {
	if r, err := filepath.EvalSymlinks(p); err == nil {
		return r
	}
	return p
}
