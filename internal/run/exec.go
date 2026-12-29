package run

import (
	"bytes"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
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
	"github.com/ae-lexs/ai-software-factory/internal/continuation"
	"github.com/ae-lexs/ai-software-factory/internal/iteration"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
	"github.com/ae-lexs/ai-software-factory/internal/queue"
	"github.com/ae-lexs/ai-software-factory/internal/scratchclone"
)

// Exec is the real Env: each action is one of the factory's own commands in
// the clone (scripts/*.sh, bin/factory), git, or gh.
type Exec struct {
	Clone   string // the factory clone (bin/factory, scripts/)
	Repo    string // OWNER/REPO
	RepoDir string // the target repo's clone
	Scratch string // this run's folder, under FACTORY_SCRATCH_ROOT
	// ReviewRoot is where review-folder makes the handed sets and the
	// reviewer's run-attempt OUT: a folder of its own under the account's home,
	// outside every root the reviewer sandbox denies (newReviewRoot). Empty:
	// no review.
	ReviewRoot string
	NotesRepo  string // FACTORY_NOTES_REPO: the execute child's overlay denies it (executeOverlay)
	// DenyRoots are more folders executeOverlay denies: the item's work root,
	// FACTORY_PROMPTS and FACTORY_REPORTS, which can be outside the notes repo
	// (#146). An empty one isn't set.
	DenyRoots []string
	Phase     string
	Started   time.Time
	Reports   string // FACTORY_REPORTS, where the run report goes
	// Deny is PUBLIC_ARTIFACT_DENY_FILE, resolved once from the local config
	// (Main checks it is a readable file). Every command that checks or posts
	// a comment gets it through denyEnv, never from the coordinator's own
	// environment (#215 b).
	Deny string
	// AgentMerge is the run's --agent-merge, carried in every row and
	// comment the loop writes itself (D8).
	AgentMerge bool
	// AgentName and AgentEmail are the agent account's identity, from the
	// local config (config.AgentIdentity): the review commit's author and
	// committer (#222).
	AgentName, AgentEmail string
	Load                  func() (queue.Result, error)

	worktrees map[int]string
}

// sh runs name with args in dir and returns its stdout, stderr and exit code.
func sh(dir, name string, args ...string) (string, string, int, error) {
	return shEnv(dir, nil, name, args...)
}

// shEnv is sh with extra environment entries.
func shEnv(dir string, extra []string, name string, args ...string) (string, string, int, error) {
	cmd := exec.Command(name, args...) //nolint:gosec,noctx // G204: the factory's own commands, arguments as words
	cmd.Dir = dir
	if extra != nil {
		cmd.Env = append(os.Environ(), extra...)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	var err error
	if netcall.Is(name, args) { // a dead connection can't hold the run (#218)
		err = netcall.Bounded(cmd)
	} else {
		err = cmd.Run()
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return out.String(), errb.String(), ee.ExitCode(), nil
	}
	if err != nil {
		return "", "", -1, err
	}
	return out.String(), errb.String(), 0, nil
}

// must runs a command that has to exit 0; anything else is an error naming it.
func must(dir, name string, args ...string) (string, error) {
	return mustEnv(dir, nil, name, args...)
}

// mustEnv is must with extra environment entries.
func mustEnv(dir string, extra []string, name string, args ...string) (string, error) {
	out, errs, code, err := shEnv(dir, extra, name, args...)
	if err != nil {
		return "", fmt.Errorf("%s: %w", filepath.Base(name), err)
	}
	if code != 0 {
		return "", fmt.Errorf("%s %s: exit %d: %s", filepath.Base(name), first(args), code, strings.TrimSpace(errs))
	}
	return out, nil
}

func first(a []string) string {
	if len(a) == 0 {
		return ""
	}
	return a[0]
}

func (e *Exec) script(name string) string { return filepath.Join(e.Clone, "scripts", name) }

// denyEnv is the environment entry for public-artifact-check.sh, run on its
// own or through tracker-gh.sh comment: the config's deny file. A process
// environment that sets PUBLIC_ARTIFACT_DENY_FILE too doesn't change it
// (exec.Cmd uses the last of duplicate keys).
func (e *Exec) denyEnv() []string { return []string{"PUBLIC_ARTIFACT_DENY_FILE=" + e.Deny} }

// Now is the wall clock, in UTC.
func (e *Exec) Now() time.Time { return time.Now().UTC() }

// MainGreen fetches and reads origin/main's checks once (no --wait).
func (e *Exec) MainGreen() error {
	if _, err := must(e.RepoDir, "git", "fetch", "-q", "origin", "main"); err != nil {
		return err
	}
	sha, err := must(e.RepoDir, "git", "rev-parse", "--verify", "origin/main^{commit}")
	if err != nil {
		return err
	}
	// --wait (bounded at 10 minutes): a check still running on a fresh
	// merge is not red (review 1 F9); still pending at the cap stops.
	_, err = must(e.Clone, e.script("merge-checks.sh"), e.Repo, strings.TrimSpace(sha), "--wait")
	return err
}

// Queue is factory queue --phase N.
func (e *Exec) Queue() (queue.Result, error) { return e.Load() }

// Budget is stages.<stage>.clock_minutes plus run.grace_minutes.
func (e *Exec) Budget(stage string) time.Duration {
	b, err := clock.ReadBudgets(filepath.Join(e.Clone, "factory.yaml"))
	if err != nil || b.Clock[stage] <= 0 {
		// Unreadable budgets leave no room: the run stops before a launch
		// it can't bound (K1).
		return 1 << 62
	}
	return time.Duration(b.Clock[stage]+b.Grace) * time.Minute
}

// NewSession is a random version 4 UUID.
func (e *Exec) NewSession() (string, error) { return uuid4() }

func uuid4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// Claim is claim.sh claim MANIFEST U.
func (e *Exec) Claim(it Item, s string) error {
	// The manifest and the tracker agree first (spec step 3): out of sync
	// is a refusal, so the item is skipped.
	if _, err := must(e.Clone, e.script("sync-check.sh"), it.Path); err != nil {
		return err
	}
	_, err := must(e.Clone, e.script("claim.sh"), "claim", it.Path, s)
	return err
}

// Release is claim.sh release MANIFEST U, when U still holds the item.
func (e *Exec) Release(it Item, s string) error {
	out, err := must(e.Clone, e.script("claim.sh"), "status", it.Path)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(out, "owner="+s+" ") {
		return nil
	}
	_, err = must(e.Clone, e.script("claim.sh"), "release", it.Path, s)
	return err
}

func (e *Exec) get(it Item, key string) (string, error) {
	out, err := must(e.Clone, e.script("manifest.sh"), "get", it.Path, key)
	v := strings.TrimSpace(out)
	if err == nil && (v == "" || v == "null") {
		err = fmt.Errorf("the manifest of #%d has no %s", it.ID, key)
	}
	return v, err
}

var promptRE = regexp.MustCompile(`^prompt-(execute|review)-([0-9]+)\.md$`)

// prompts lists the item's prompt-<stage>-<n>.md names, in number order.
func prompts(dir, stage string) ([]string, error) {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	type p struct {
		n    int
		name string
	}
	var ps []p
	for _, d := range ents {
		if m := promptRE.FindStringSubmatch(d.Name()); m != nil && m[1] == stage {
			n, _ := strconv.Atoi(m[2])
			ps = append(ps, p{n, d.Name()})
		}
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].n < ps[j].n })
	out := make([]string, len(ps))
	for i, x := range ps {
		out[i] = x.name
	}
	return out, nil
}

// worktree is the item's working copy, made once per run: a clone in the
// run's scratch folder, at the branch's head on origin, or main's (#290).
func (e *Exec) worktree(it Item) (string, error) {
	if w := e.worktrees[it.ID]; w != "" {
		return w, nil
	}
	br, err := e.get(it, "branch")
	if err != nil {
		return "", err
	}
	base := "origin/main"
	// Only "no such branch on origin" (ls-remote's exit 2) starts from main. Any
	// other failure, a call at its limit too, is an error: attempt 2 on main
	// would lose the branch's work (#218).
	_, errs, code, err := sh(e.RepoDir, "git", "ls-remote", "--exit-code", "origin", "refs/heads/"+br)
	switch {
	case err != nil:
		return "", err
	case code == 0:
		if _, err = must(e.RepoDir, "git", "fetch", "-q", "origin", br); err != nil {
			return "", err
		}
		base = "origin/" + br
	case code != 2:
		return "", fmt.Errorf("git ls-remote: exit %d: %s", code, strings.TrimSpace(errs))
	}
	sha, err := must(e.RepoDir, "git", "rev-parse", "--verify", base+"^{commit}")
	if err != nil {
		return "", err
	}
	w := filepath.Join(e.Scratch, strconv.Itoa(it.ID), "wt")
	if err := scratchclone.Make(e.RepoDir, w, strings.TrimSpace(sha)); err != nil {
		return "", err
	}
	if e.worktrees == nil {
		e.worktrees = map[int]string{}
	}
	e.worktrees[it.ID] = w
	return w, nil
}

// dropPosted removes the pr-body.md the child wrote at the top of the item's
// clone, when the pull request's body holds the same text: nothing is lost, and
// Cleanup would keep every clone for it. A tracked, changed or unposted file
// stays, and so does the clone (#290, the live run).
func (e *Exec) dropPosted(it Item, posted string) error {
	w := e.worktrees[it.ID]
	if w == "" {
		return nil
	}
	const name = "pr-body.md"
	st, err := must(w, "git", "status", "--porcelain", "-z", "--untracked-files=normal", "--", name)
	if err != nil || st != "?? "+name+"\x00" {
		return err
	}
	f := filepath.Join(w, name)
	b, err := os.ReadFile(f) //nolint:gosec // G304: the item's own clone
	if err != nil {
		return err
	}
	text := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\r\n", "\n")) }
	if text(string(b)) != text(posted) {
		return nil
	}
	return os.Remove(f)
}

// Cleanup removes the run's clones that have nothing to lose, and says which
// it kept and why (scratchclone.Clear).
func (e *Exec) Cleanup() []string {
	var kept []string
	for id, w := range e.worktrees {
		if err := scratchclone.Clear(e.Scratch, w); err != nil {
			kept = append(kept, fmt.Sprintf("#%d's clone %s: %v", id, w, err))
			continue
		}
		delete(e.worktrees, id)
	}
	sort.Strings(kept)
	return kept
}

var otherIDRE = regexp.MustCompile(`session_id (\S+) is not (\S+),`)

// launch is run-attempt.sh; a child that reported another session id comes
// back as that id with no error, so the loop can apply D6 and D9.
func (e *Exec) launch(args ...string) (Launch, error) {
	out := args[len(args)-1]
	args = args[:len(args)-1]
	_, errs, code, err := sh(e.Clone, e.script("run-attempt.sh"), args...)
	if err != nil {
		return Launch{Exit: -1}, err
	}
	if m := otherIDRE.FindStringSubmatch(errs); code == 1 && m != nil {
		return Launch{Session: m[1], Exit: 1}, nil
	}
	if code != 0 {
		return Launch{Exit: code}, fmt.Errorf("run-attempt exit %d: %s", code, strings.TrimSpace(errs))
	}
	b, err := os.ReadFile(filepath.Join(out, "result.json")) //nolint:gosec // G304: run-attempt's own output
	if err != nil {
		return Launch{}, err
	}
	var r struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.SessionID == "" {
		return Launch{}, fmt.Errorf("result.json has no session_id")
	}
	return Launch{Session: r.SessionID}, nil
}

func (e *Exec) outDir(it Item, stage string) (string, error) {
	base := filepath.Join(e.Scratch, strconv.Itoa(it.ID))
	for k := 1; ; k++ {
		d := filepath.Join(base, fmt.Sprintf("%s-%d", stage, k))
		_, err := os.Lstat(d)
		if errors.Is(err, os.ErrNotExist) {
			return d, os.MkdirAll(d, 0o750)
		}
		if err != nil {
			return "", fmt.Errorf("the run folder %s can't be read: %w", d, err)
		}
	}
}

// executeOverlay writes this launch's copy of the execute overlay into the
// item's run folder and returns its path: the stage overlay with
// permissions.deny rules for Read and Edit on the notes repo, the factory
// clone and DenyRoots, each as given and resolved, as review-folder writes them for the
// reviewer (review 1 F2). The coordinator scratch is not denied: the child's
// clone is in it, and a deny rule beats an allow. With no notes repo it
// refuses: the child would be free to read the manifests.
func (e *Exec) executeOverlay(it Item) (string, error) {
	if e.NotesRepo == "" {
		return "", errors.New("the run has no notes repo (FACTORY_NOTES_REPO): the execute overlay can't deny it")
	}
	b, err := os.ReadFile(filepath.Join(e.Clone, "stages", "overlays", "execute.json"))
	if err != nil {
		return "", err
	}
	var o map[string]any
	if err = json.Unmarshal(b, &o); err != nil {
		return "", fmt.Errorf("stages/overlays/execute.json: %w", err)
	}
	perms, ok := o["permissions"].(map[string]any)
	if !ok {
		return "", errors.New("stages/overlays/execute.json has no permissions object")
	}
	var deny []string
	if d, isList := perms["deny"].([]any); isList {
		for _, x := range d {
			if r, isStr := x.(string); isStr {
				deny = append(deny, r)
			}
		}
	}
	for _, root := range append([]string{e.NotesRepo, e.Clone}, e.DenyRoots...) {
		if root == "" {
			continue
		}
		if !filepath.IsAbs(root) {
			return "", fmt.Errorf("the execute overlay can't deny %q: not an absolute path", root)
		}
		ps := []string{filepath.Clean(root)}
		if r, rerr := filepath.EvalSymlinks(root); rerr == nil && r != ps[0] {
			ps = append(ps, r)
		}
		for _, p := range ps {
			for _, tool := range []string{"Read", "Edit"} {
				if rule := tool + "(/" + p + "/**)"; !slices.Contains(deny, rule) {
					deny = append(deny, rule)
				}
			}
		}
	}
	perms["deny"] = deny
	out, err := json.MarshalIndent(o, "", "  ")
	if err != nil {
		return "", err
	}
	base := filepath.Join(e.Scratch, strconv.Itoa(it.ID))
	if err = os.MkdirAll(base, 0o750); err != nil {
		return "", err
	}
	for k := 1; ; k++ {
		p := filepath.Join(base, fmt.Sprintf("overlay-execute-%d.json", k))
		f, ferr := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: the run's own folder
		if errors.Is(ferr, os.ErrExist) {
			continue
		}
		if ferr != nil {
			return "", ferr
		}
		_, werr := f.Write(append(out, '\n'))
		if cerr := f.Close(); werr == nil {
			werr = cerr
		}
		return p, werr
	}
}

// reviewOut is a new OUT for the reviewer's run-attempt, in the review root:
// it holds the child's scratch, a sandbox write root, which may not sit in
// the coordinator scratch.
func (e *Exec) reviewOut(it Item) (string, error) {
	base := filepath.Join(e.ReviewRoot, strconv.Itoa(it.ID))
	for k := 1; ; k++ {
		d := filepath.Join(base, fmt.Sprintf("out-review-%d", k))
		_, err := os.Lstat(d)
		if errors.Is(err, os.ErrNotExist) {
			return d, os.MkdirAll(d, 0o750)
		}
		if err != nil {
			return "", fmt.Errorf("the review OUT %s can't be read: %w", d, err)
		}
	}
}

// Execute launches the executor child.
func (e *Exec) Execute(it Item, prompt, s string, resume bool) (Launch, error) {
	w, err := e.worktree(it)
	if err != nil {
		return Launch{}, err
	}
	out, err := e.outDir(it, "execute")
	if err != nil {
		return Launch{}, err
	}
	who := "--session-id"
	if resume {
		who = "--resume"
	}
	ov, err := e.executeOverlay(it)
	if err != nil {
		return Launch{}, err
	}
	return e.launch("--prompt", prompt, "--overlay", ov,
		"--workdir", w, "--out", out, "--stage", "execute", "--manifest", it.Path,
		"--run-started", e.Started.Format(time.RFC3339), who, s, out)
}

// Head is origin/<branch> after a fetch; it records the manifest from git
// and GitHub (record).
func (e *Exec) Head(it Item) (string, error) {
	br, err := e.get(it, "branch")
	if err != nil {
		return "", err
	}
	if _, ferr := must(e.RepoDir, "git", "fetch", "-q", "origin", br); ferr != nil {
		return "", ferr
	}
	out, err := must(e.RepoDir, "git", "rev-parse", "--verify", "origin/"+br+"^{commit}")
	if err != nil {
		return "", err
	}
	head := strings.TrimSpace(out)
	// The child never writes the manifest: the parent records it (#215).
	if rerr := e.record(it, br, head); rerr != nil {
		return "", fmt.Errorf("the manifest can't be recorded from git and GitHub: %w", rerr)
	}
	return head, nil
}

// needsGateLog is scripts/manifest.sh needs-gate-log on the item's manifest:
// exit 0 is true, exit 1 (pull-request, no gate targets: RMP, the fixture) is
// false, CI being the evidence; any other exit is an error (#204, K1).
func (e *Exec) needsGateLog(it Item) (bool, error) {
	_, errs, code, err := sh(e.Clone, e.script("manifest.sh"), "needs-gate-log", it.Path)
	switch {
	case err != nil:
		return false, fmt.Errorf("manifest.sh needs-gate-log: %w", err)
	case code == 0 || code == 1:
		return code == 0, nil
	}
	return false, fmt.Errorf("manifest.sh needs-gate-log: exit %d: %s", code, strings.TrimSpace(errs))
}

// Gate is gate-check.sh --out <work folder> head, where the item's repo needs
// a gate log (needsGateLog); where it needs none, or the rule can't be read
// (an error), it runs nothing (#204).
func (e *Exec) Gate(it Item, head string) error {
	need, err := e.needsGateLog(it)
	if err != nil || !need {
		return err
	}
	_, err = must(e.Clone, e.script("gate-check.sh"), "--out", filepath.Dir(it.Path), "--repo", e.RepoDir, head)
	return err
}

// checkPaths are the paths whose change stops the line (D9; a heuristic, the
// review lens is still the main check for rule 1).
var checkPaths = []string{".github/workflows/", ".gitleaks", "Makefile"}

// change is one record of `git diff --name-status -z`: its status, and its
// path, or the old and the new path of a rename or copy.
type change struct {
	status string
	paths  []string
}

// statusRE is each status a diff of two commits gives; R and C carry a score.
var statusRE = regexp.MustCompile(`^(?:[ADMT]|[RC][0-9]{1,3})$`)

// changes reads the output of `git diff --name-status -z`: a status, then one
// path or, for a rename or copy, two, each ended by a NUL. With -z git prints
// a path as it is. Without it, one with a non-ASCII character or a tab comes
// in quotes, and the check missed it (#248). A record of any other shape is an
// error, never a clean diff (K1). No output is a diff with no change.
func changes(out string) ([]change, error) {
	if out == "" {
		return nil, nil
	}
	body, ended := strings.CutSuffix(out, "\x00")
	if !ended {
		return nil, errors.New("git diff --name-status -z: the last record isn't ended")
	}
	var cs []change
	for f := strings.Split(body, "\x00"); len(f) > 0; {
		st, n := f[0], 1
		if !statusRE.MatchString(st) {
			return nil, fmt.Errorf("git diff --name-status -z: %q isn't a status this check knows", st)
		}
		if st[0] == 'R' || st[0] == 'C' {
			n = 2
		}
		if len(f) < 1+n || slices.Contains(f[1:1+n], "") {
			return nil, fmt.Errorf("git diff --name-status -z: a %s record lacks a path", st)
		}
		cs = append(cs, change{status: st, paths: f[1 : 1+n]})
		f = f[1+n:]
	}
	return cs, nil
}

// touched is D9's heuristic over a diff's changes and the factory.yaml hunks:
// a check path changed, a test file deleted, or a gate: line changed.
func touched(cs []change, yamlDiff string) []string {
	var hit []string
	for _, ch := range cs {
		// A rename or copy names both paths, old then new: either one
		// on a check path counts, and a test renamed away counts as deleted
		// (review 1 F8).
		for _, p := range ch.paths {
			for _, c := range checkPaths {
				if strings.HasPrefix(p, c) {
					hit = append(hit, p)
				}
			}
		}
		isTest := func(p string) bool { return strings.HasSuffix(p, "_test.go") || strings.Contains(p, "/tests/") }
		gone := ch.status == "D" || (ch.status[0] == 'R' && !isTest(ch.paths[1]))
		if gone && isTest(ch.paths[0]) {
			hit = append(hit, ch.paths[0]+" (deleted)")
		}
	}
	for _, l := range strings.Split(yamlDiff, "\n") {
		if (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")) && !strings.HasPrefix(l, "+++") && !strings.HasPrefix(l, "---") &&
			strings.HasPrefix(strings.TrimSpace(l[1:]), "gate:") {
			hit = append(hit, "factory.yaml (gate:)")
			break
		}
	}
	return hit
}

// ChecksTouched is touched over origin/main...head.
func (e *Exec) ChecksTouched(_ Item, head string) ([]string, error) {
	names, err := must(e.RepoDir, "git", "diff", "--name-status", "-z", "origin/main..."+head)
	if err != nil {
		return nil, err
	}
	cs, err := changes(names)
	if err != nil {
		return nil, err
	}
	// touched looks for lines that start with + or -, so git's settings and
	// attributes must not change how it prints them (#248 review 1 F1).
	y, err := must(e.RepoDir, "git", "diff", "-U0", "--no-color", "--no-ext-diff", "--no-textconv", "--text",
		"origin/main..."+head, "--", "factory.yaml")
	if err != nil {
		return nil, err
	}
	return touched(cs, y), nil
}

// Review builds the handed set, launches the reviewer, and commits its
// review.md to the branch (earlier review.md kept as review-<k>.md).
func (e *Exec) Review(it Item, head, s string) (string, Launch, error) {
	pr, err := e.get(it, "pr")
	if err != nil {
		return head, Launch{}, err
	}
	base := filepath.Join(e.Scratch, strconv.Itoa(it.ID))
	// A run can start at review (the item parked there in an earlier run):
	// then no execute in this run has made the item's folder.
	if merr := os.MkdirAll(base, 0o750); merr != nil {
		return head, Launch{}, merr
	}
	body := filepath.Join(base, "pr-body-"+head[:7]+".md")
	b, err := must(e.RepoDir, "gh", "pr", "view", pr, "--json", "body", "-q", ".body")
	if err != nil {
		return head, Launch{}, err
	}
	if werr := os.WriteFile(body, []byte(b), 0o600); werr != nil {
		return head, Launch{}, werr
	}
	if derr := e.dropPosted(it, b); derr != nil {
		return head, Launch{}, derr
	}
	m, err := os.ReadFile(it.Path)
	if err != nil {
		return head, Launch{}, err
	}
	rows, err := clock.Rows(m)
	if err != nil {
		return head, Launch{}, err
	}
	n := clock.Attempts(rows, "review") + 1
	// The checks the reviewer can't run (#51 D-B a): the gate log of the head
	// when there is one, and the PR body's link check (review 1 F7).
	link := filepath.Join(base, "link-check-"+head[:7]+".txt")
	lo, le, _, lerr := shEnv(e.Clone, e.denyEnv(), e.script("public-artifact-check.sh"), body)
	if lerr != nil {
		return head, Launch{}, lerr
	}
	if werr := os.WriteFile(link, []byte(lo+le), 0o600); werr != nil {
		return head, Launch{}, werr
	}
	if e.ReviewRoot == "" {
		return head, Launch{}, errors.New("the run has no review root (newReviewRoot): no review folder can be made")
	}
	root := filepath.Join(e.ReviewRoot, strconv.Itoa(it.ID))
	if merr := os.MkdirAll(root, 0o750); merr != nil {
		return head, Launch{}, merr
	}
	fargs := []string{"review-folder", it.Path, "--attempt", strconv.Itoa(n),
		"--head", head, "--repo-dir", e.RepoDir, "--root", root, "--pr-body", body, "--check", link}
	folder, err := must(e.Clone, filepath.Join(e.Clone, "bin", "factory"), fargs...)
	if err != nil {
		return head, Launch{}, err
	}
	folder = strings.TrimSpace(folder)
	p, err := e.reviewPrompt(it, n, folder)
	if err != nil {
		return head, Launch{}, err
	}
	out, err := e.reviewOut(it)
	if err != nil {
		return head, Launch{}, err
	}
	ln, err := e.launch("--prompt", p, "--overlay", filepath.Join(folder, "overlay.json"), "--workdir", filepath.Join(folder, "out"),
		"--out", out, "--sandbox", "reviewer", "--deny-file", filepath.Join(folder, "deny.txt"),
		"--stage", "review", "--manifest", it.Path, "--run-started", e.Started.Format(time.RFC3339), "--session-id", s, out)
	if err != nil || ln.Session != s {
		return head, ln, err
	}
	nh, err := e.commitReview(it, filepath.Join(folder, "out", "review.md"), n, head)
	return nh, ln, err
}

// commitReview commits the reviewer's review.md on the reviewed head and
// pushes it without force (#201, #141 review 2 N1). A branch that moved while
// the reviewer ran is refused, with nothing committed or pushed: the review
// covers the reviewed head only, and a commit on the tip would carry an
// unreviewed change into the merge. A push that lands after this check is
// rejected by git, since the push is not forced.
func (e *Exec) commitReview(it Item, review string, n int, reviewed string) (string, error) {
	if e.AgentName == "" || e.AgentEmail == "" {
		return "", errors.New("the run has no identity for the agent account; no review committed")
	}
	w, err := e.worktree(it)
	if err != nil {
		return "", err
	}
	br, err := e.get(it, "branch")
	if err != nil {
		return "", err
	}
	if _, ferr := must(w, "git", "fetch", "-q", "origin", br); ferr != nil {
		return "", ferr
	}
	tip, err := must(w, "git", "rev-parse", "--verify", "origin/"+br+"^{commit}")
	if err != nil {
		return "", err
	}
	if tip = strings.TrimSpace(tip); tip != reviewed {
		return "", fmt.Errorf("the branch moved during the review: origin/%s is %s, the reviewed head is %s; no review committed", br, tip, reviewed)
	}
	if _, cerr := must(w, "git", "checkout", "-q", "--detach", reviewed); cerr != nil {
		return "", cerr
	}
	rel := filepath.Join("docs", "work", strconv.Itoa(it.ID))
	if merr := os.MkdirAll(filepath.Join(w, rel), 0o750); merr != nil {
		return "", merr
	}
	dst := filepath.Join(w, rel, "review.md")
	add := []string{"add", "--", filepath.Join(rel, "review.md")}
	if _, serr := os.Stat(dst); serr == nil {
		old := filepath.Join(rel, nextReviewName(filepath.Join(w, rel)))
		if _, err = must(w, "git", "mv", filepath.Join(rel, "review.md"), old); err != nil {
			return "", err
		}
		add = append(add, old)
	}
	b, err := os.ReadFile(review) //nolint:gosec // G304: the reviewer's out/review.md
	if err != nil {
		return "", fmt.Errorf("the reviewer wrote no review.md: %w", err)
	}
	if err = os.WriteFile(dst, b, 0o600); err != nil { //nolint:gosec // G703: the item's own clone
		return "", err
	}
	for _, c := range [][]string{
		add,
		{"commit", "-q", "-m", fmt.Sprintf("docs(review): #%d review %d, committed by factory run (#%d)", it.ID, n, it.ID)},
		{"push", "-q", "origin", "HEAD:refs/heads/" + br},
	} {
		if _, err = mustEnv(w, e.identityEnv(), "git", c...); err != nil {
			return "", err
		}
	}
	out, err := must(w, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	// The next steps read this commit in the target clone, which shares no
	// objects with the scratch clone it was made in (#290).
	if _, err = must(e.RepoDir, "git", "fetch", "-q", "origin", br); err != nil {
		return "", fmt.Errorf("the review commit is pushed, but the target clone can't fetch it: %w", err)
	}
	return strings.TrimSpace(out), nil
}

// identityEnv is the agent account's identity for a commit the coordinator
// makes itself (#222): it wins over the coordinator's own environment and the
// machine's git config.
func (e *Exec) identityEnv() []string {
	return []string{"GIT_AUTHOR_NAME=" + e.AgentName, "GIT_AUTHOR_EMAIL=" + e.AgentEmail,
		"GIT_COMMITTER_NAME=" + e.AgentName, "GIT_COMMITTER_EMAIL=" + e.AgentEmail}
}

var nextRE = regexp.MustCompile(`(?m)^next=(done|retry|stop)$`)

// Iterate is scripts/iteration.sh; its next=… line is the verdict.
func (e *Exec) Iterate(it Item, stage, head string) (Next, error) {
	out, err := must(e.Clone, e.script("iteration.sh"), it.Path, "--stage", stage, "--head", head,
		"--run-started", e.Started.Format(time.RFC3339), "--repo-dir", e.RepoDir)
	if err != nil {
		return "", err
	}
	m := nextRE.FindAllStringSubmatch(out, -1)
	if len(m) != 1 {
		return "", fmt.Errorf("factory iteration printed no single next= line")
	}
	return Next(m[0][1]), nil
}

// Decide is continuation.Decide over the manifest's log (D5).
func (e *Exec) Decide(it Item, executor string) (bool, string, error) {
	b, err := os.ReadFile(it.Path)
	if err != nil {
		return true, "", err
	}
	rows, err := clock.Rows(b)
	if err != nil {
		return true, "", err
	}
	return continuation.Decide(rows, executor, e.Started)
}

// Reopen is manifest.sh reopen MANIFEST execute REASON.
func (e *Exec) Reopen(it Item, reason string) error {
	_, err := must(e.Clone, e.script("manifest.sh"), "reopen", it.Path, "execute", e.flag()+" "+reason)
	return err
}

// Merge is a squash merge of the item's PR at head (D8).
func (e *Exec) Merge(it Item, reviewed, head string) error {
	pr, err := e.get(it, "pr")
	if err != nil {
		return err
	}
	// The head merged is the review commit on the reviewed head, nothing more
	// (#201, #141 review 2 N1).
	if rerr := e.reviewCommitOnly(it, reviewed, head); rerr != nil {
		return rerr
	}
	// The agent-merge rules (stages/review.md, review 1 F6): the branch up to
	// date with main, and the PR body's link check clean. Branch protection
	// still applies on GitHub's side. The checks are merge-eligible's, below.
	if _, ferr := must(e.RepoDir, "git", "fetch", "-q", "origin", "main"); ferr != nil {
		return ferr
	}
	if _, aerr := must(e.RepoDir, "git", "merge-base", "--is-ancestor", "origin/main", head); aerr != nil {
		return fmt.Errorf("the branch is not up to date with main: %w", aerr)
	}
	body, err := must(e.RepoDir, "gh", "pr", "view", pr, "--json", "body", "-q", ".body")
	if err != nil {
		return err
	}
	f := filepath.Join(e.Scratch, strconv.Itoa(it.ID), "merge-body-"+head[:7]+".md")
	if werr := os.WriteFile(f, []byte(body), 0o600); werr != nil {
		return werr
	}
	_, errs, code, lerr := shEnv(e.Clone, e.denyEnv(), e.script("public-artifact-check.sh"), f)
	if lerr != nil {
		return fmt.Errorf("the PR body's link check can't run: %w", lerr)
	}
	if code != 0 {
		return fmt.Errorf("the PR body's link check failed (exit %d): %s", code, strings.TrimSpace(errs))
	}
	// The one required check (#104), last, right before the merge: anything but
	// exit 0, a script that isn't there included, is no merge. --wait: it waits
	// for the checks main requires, and for no other (#289).
	if _, merr := must(e.Clone, e.script("merge-eligible.sh"), "--wait", "--manifest", it.Path, e.Repo+"#"+strconv.Itoa(it.ID), pr[strings.LastIndex(pr, "/")+1:], head); merr != nil {
		return merr
	}
	_, err = must(e.RepoDir, "gh", "pr", "merge", pr, "--squash", "--match-head-commit", head)
	return err
}

// reviewCommitOnly refuses unless origin's branch is head, head's only parent
// is reviewed, and head changes only this item's review files
// (docs/work/<id>/review.md and review-<k>.md, the earlier one kept).
func (e *Exec) reviewCommitOnly(it Item, reviewed, head string) error {
	br, err := e.get(it, "branch")
	if err != nil {
		return err
	}
	if _, ferr := must(e.RepoDir, "git", "fetch", "-q", "origin", br); ferr != nil {
		return ferr
	}
	tip, err := must(e.RepoDir, "git", "rev-parse", "--verify", "origin/"+br+"^{commit}")
	if err != nil {
		return err
	}
	if tip = strings.TrimSpace(tip); tip != head {
		return fmt.Errorf("the branch moved after the review: origin/%s is %s, the review commit is %s; not merged", br, tip, head)
	}
	par, err := must(e.RepoDir, "git", "rev-list", "--parents", "-n", "1", head)
	if err != nil {
		return err
	}
	if f := strings.Fields(par); len(f) != 2 || f[1] != reviewed {
		return fmt.Errorf("the head %s is not one review commit on the reviewed head %s (parents %v); not merged", head, reviewed, f[1:])
	}
	// Only what commitReview makes: review files added or modified, never
	// deleted (#201 review 1 F5). -z keeps odd paths whole.
	names, err := must(e.RepoDir, "git", "diff", "--no-renames", "--name-status", "-z", reviewed, head)
	if err != nil {
		return err
	}
	ok := regexp.MustCompile(`^docs/work/` + strconv.Itoa(it.ID) + `/review(-[0-9]+)?\.md$`)
	f := strings.Split(strings.TrimSuffix(names, "\x00"), "\x00")
	if len(f) < 2 || len(f)%2 != 0 {
		return fmt.Errorf("the review commit %s changes nothing this check can read; not merged", head)
	}
	for i := 0; i < len(f); i += 2 {
		if (f[i] != "A" && f[i] != "M") || !ok.MatchString(f[i+1]) {
			return fmt.Errorf("the review commit %s has %s %q, not only this item's review files added or changed; not merged", head, f[i], f[i+1])
		}
	}
	return nil
}

// localPathRE is a local path in a park reason: an absolute path ("/" then a
// name, then at least one more "/"), or one under ~/, at the start or after
// any character that is not part of a name or a path (review 1 F3: "[",
// "{", "<", ",", ":", non-ASCII, as the check's own patterns allow). It ends
// at a space, a quote, a backtick, "|", ",", ";" or a closing bracket. A
// URL's "//" is not one (its second "/" follows a "/"), nor is origin/main
// (its "/" follows a name).
var localPathRE = regexp.MustCompile("(^|[^A-Za-z0-9_./~])(/[A-Za-z0-9._-]+(?:/[^\\s`'\"|,;)\\]}>»]*)+|~/[^\\s`'\"|,;)\\]}>»]*)")

// publicWhy is why with each local path replaced by <local path>, for the
// park comment, a public artifact (#215: a run-attempt refusal names the
// clone, a git error a scratch clone, and the public-artifact check refused the
// whole comment, which stopped the line). The run (park) row keeps why as
// it is. The check still runs on the comment: a private name from the deny
// file is not replaced, and still refuses it.
func publicWhy(why string) string { return localPathRE.ReplaceAllString(why, "${1}<local path>") }

// Park posts why on the issue (tracker-gh.sh comment, which runs the public
// check first, with the config's deny file; local paths in why replaced,
// publicWhy) and writes the run (park) log row, with why as it is. A deny
// file that can't be read fails the check closed: nothing is posted and no
// row is written.
func (e *Exec) Park(it Item, why string) error {
	f := filepath.Join(e.Scratch, strconv.Itoa(it.ID), "park.md")
	if err := os.MkdirAll(filepath.Dir(f), 0o750); err != nil {
		return err
	}
	text := parkText(e.Phase, e.Started.Format(time.RFC3339), e.AgentMerge, publicWhy(why))
	if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
		return err
	}
	if _, err := mustEnv(e.Clone, e.denyEnv(), e.script("tracker-gh.sh"), "comment", e.Repo, strconv.Itoa(it.ID), f); err != nil {
		return err
	}
	_, err := must(e.Clone, e.script("manifest.sh"), "log", it.Path, "run (park)", e.flag()+" "+why)
	return err
}

func (e *Exec) flag() string {
	if e.AgentMerge {
		return "agent_merge=yes"
	}
	return "agent_merge=no"
}

var reviewNRE = regexp.MustCompile(`^review-([0-9]+)\.md$`)

// nextReviewName is review-<n>.md, one past the highest numbered review in
// dir (review 1 F10: never a name that is already taken).
func nextReviewName(dir string) string {
	hi := 0
	ents, _ := os.ReadDir(dir)
	for _, d := range ents {
		if m := reviewNRE.FindStringSubmatch(d.Name()); m != nil {
			if n, err := strconv.Atoi(m[1]); err == nil && n > hi {
				hi = n
			}
		}
	}
	return fmt.Sprintf("review-%d.md", hi+1)
}

// Advance is manifest.sh advance: to review with the head's gate log, or,
// where the item's repo needs none, with the link to the head's checks on
// GitHub, which factory iteration's ci-green has just passed (#204 review 1
// F1); to verify with the review on the head (review 1 F2). advance reads the
// branch's head in the local clone, so the local branch is moved to head
// first, by fast-forward only (moveBranch, #201).
func (e *Exec) Advance(it Item, to, head string) error {
	br, err := e.get(it, "branch")
	if err != nil {
		return err
	}
	var ev string
	switch to {
	case "review":
		need, nerr := e.needsGateLog(it)
		if nerr != nil {
			return nerr
		}
		ev = "gate-" + head + ".log"
		if !need {
			ev = fmt.Sprintf("https://github.com/%s/commit/%s/checks", e.Repo, head)
		}
	case "verify":
		ev = fmt.Sprintf("https://github.com/%s/blob/%s/docs/work/%d/review.md", e.Repo, head, it.ID)
	default:
		return fmt.Errorf("advance to %q is not one the loop makes", to)
	}
	if berr := moveBranch(e.RepoDir, br, head); berr != nil {
		return berr
	}
	_, err = must(e.Clone, e.script("manifest.sh"), "advance", it.Path, ev, to, fmt.Sprintf("%s factory run: → %s at %s", e.flag(), to, head))
	return err
}

// moveBranch sets the local branch br to head (#201, #141 review 2 N2): it
// creates a missing branch, leaves one already at head, and otherwise moves
// it only by fast-forward, compare-and-swap, never with branch -f. A move that
// would drop commits is refused and names them; a branch checked out in any
// worktree of the clone is never moved.
func moveBranch(dir, br, head string) error {
	ref := "refs/heads/" + br
	old, _, code, err := sh(dir, "git", "rev-parse", "--verify", "-q", ref+"^{commit}")
	switch {
	case err != nil:
		return err
	case code == 1:
		_, cerr := must(dir, "git", "branch", "--no-track", br, head)
		return cerr
	case code != 0:
		return fmt.Errorf("git rev-parse %s: exit %d", ref, code)
	}
	if old = strings.TrimSpace(old); old == head {
		return nil
	}
	// A branch a worktree is rebasing or bisecting shows as detached in
	// `worktree list`; its git dir names it (#201 review 1 F1).
	if serr := inProgress(dir, br); serr != nil {
		return serr
	}
	wts, err := must(dir, "git", "worktree", "list", "--porcelain")
	if err != nil {
		return err
	}
	at := ""
	for _, l := range strings.Split(wts, "\n") {
		if p, ok := strings.CutPrefix(l, "worktree "); ok {
			at = p
		}
		if l == "branch "+ref {
			return fmt.Errorf("branch %s is checked out in %s; not moved (it is at %s, the head is %s): switch that worktree off it, or bring it to the head", br, at, old, head)
		}
	}
	_, aes, c, aerr := sh(dir, "git", "merge-base", "--is-ancestor", old, head)
	switch {
	case aerr != nil:
		return aerr
	case c > 1:
		return fmt.Errorf("can't tell whether moving %s from %s to %s is a fast-forward (merge-base exit %d: %s); not moved", br, old, head, c, strings.TrimSpace(aes))
	case c == 1:
		drop, _ := must(dir, "git", "log", "--oneline", head+".."+old)
		return fmt.Errorf("moving %s from %s to %s is not a fast-forward; it would drop: %s", br, old, head, strings.TrimSpace(drop))
	}
	_, err = must(dir, "git", "update-ref", ref, head, old)
	return err
}

// inProgress refuses when a worktree of the clone is rebasing or bisecting
// br: rebase-merge/head-name or rebase-apply/head-name holds refs/heads/br,
// or BISECT_START holds br. It reads the git dirs themselves (the common dir
// and each worktrees/<name>), so a worktree whose folder is gone is still
// read. A state file that exists but can't be read is a refusal (K1).
func inProgress(dir, br string) error {
	common, err := must(dir, "git", "rev-parse", "--path-format=absolute", "--git-common-dir")
	if err != nil {
		return err
	}
	common = strings.TrimSpace(common)
	dirs := []string{common}
	linked, err := filepath.Glob(filepath.Join(common, "worktrees", "*"))
	if err != nil {
		return err
	}
	dirs = append(dirs, linked...)
	for _, d := range dirs {
		for _, s := range []struct{ file, want, what string }{
			{"rebase-merge/head-name", "refs/heads/" + br, "being rebased"},
			{"rebase-apply/head-name", "refs/heads/" + br, "being rebased"},
			{"BISECT_START", br, "being bisected"},
		} {
			b, rerr := os.ReadFile(filepath.Join(d, s.file)) //nolint:gosec // G304: the clone's own git dir
			switch {
			case errors.Is(rerr, fs.ErrNotExist):
				continue
			case rerr != nil:
				return fmt.Errorf("can't read %s to tell whether %s is in use: %w; not moved", filepath.Join(d, s.file), br, rerr)
			}
			if v := strings.TrimSpace(string(b)); v == s.want || v == "refs/heads/"+br {
				return fmt.Errorf("branch %s is %s (%s); not moved: finish or abort that first", br, s.what, filepath.Join(d, s.file))
			}
		}
	}
	return nil
}

// WaitChecks is execute's wait: merge-checks.sh --wait on head with --late
// NAME for each name in factory.yaml's stages.execute.late_checks (#207), so
// a late check (test-macos) may still be pending. A factory.yaml it can't
// read is an error, never a wait without the late checks (K1). It is nil once
// every other check has finished, green or not (a failure is factory
// iteration's ci-green to judge); an error when one is still pending at the cap
// or the read failed.
func (e *Exec) WaitChecks(_ Item, head string) error {
	c, err := iteration.ReadConfig(filepath.Join(e.Clone, "factory.yaml"))
	if err != nil {
		return fmt.Errorf("the late checks can't be read: %w", err)
	}
	args := []string{e.script("merge-checks.sh"), e.Repo, head, "--wait"}
	for _, n := range c.Late {
		args = append(args, "--late", n)
	}
	_, errs, code, err := sh(e.Clone, args[0], args[1:]...)
	switch {
	case err != nil:
		return err
	case code == 0 || code == 1:
		return nil
	default:
		return fmt.Errorf("merge-checks exit %d: %s", code, strings.TrimSpace(errs))
	}
}
