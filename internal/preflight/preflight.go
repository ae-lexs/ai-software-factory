// Package preflight is `factory preflight` (factory#178, R2 of #176): a
// session's setup, checked before a run starts, so a wrong account or a stale
// binary is found at once rather than late. scripts/resume.sh and /factory-run
// refuse to start when it fails.
//
// The checks run in the order #178 lists them, and the first failure is the
// one reported, on one line. Preflight runs the version-pin check itself, as
// its step 4 (ADR-001 D5's check, the same exit 3), so main.go does not run
// it first for this subcommand.
package preflight

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
	"github.com/ae-lexs/ai-software-factory/internal/pin"
	"github.com/ae-lexs/ai-software-factory/internal/stale"
)

// Exit codes: 0 ready, 2 usage, 3 not ready.
const (
	Ready    = 0
	Usage    = 2
	NotReady = 3
)

// ErrNotReady wraps every reason a setup is not ready.
var ErrNotReady = errors.New("not ready")

// Help is the contract of scripts/preflight.sh and `factory preflight`.
const Help = `factory preflight (scripts/preflight.sh): is this session's setup ready for a
run? (factory#178). Run through scripts/preflight.sh, which sets FACTORY_CLONE.

Usage: preflight.sh    (no arguments)

The checks, in order; the first that fails is reported:
  1. the gh account (gh api user) is the config's FACTORY_AGENT_ACCOUNT
     (GitHub logins compare without case);
  2. the local config (FACTORY_CONFIG, or the default path) can be read, and
     its FACTORY_HOME is this clone (symlinks resolved);
  3. the clone is on main, its tree is clean (git status --porcelain prints
     nothing), and after git fetch origin main, main is origin/main;
  4. bin/factory's version is the clone's pin (factory.yaml
     tooling.factory.version), and the commit it was built from (factory
     commit) contains main's last change under cmd/, internal/, go.mod or
     go.sum (#263); else "run make install in <clone>", naming both versions
     or both commits. A binary with no commit, one built with uncommitted Go
     changes and one whose commit the clone lacks are not ready;
  5. PUBLIC_ARTIFACT_DENY_FILE names a readable regular file (symlinks followed);
  6. this session (FACTORY_SESSION_ID, else CLAUDE_CODE_SESSION_ID) holds no
     claim: no <work root>/*/manifest.md under the config's FACTORY_REPOS has
     it as owner (the frontmatter's owner line, read the way the shell get read it before factory#168).
     A manifest that can't be read is not ready.

  7. with CLAUDE_CONFIG_DIR set to a folder other than ~/.claude (an agent
     profile, #146): the session has no CLAUDE_CODE_TMPDIR (it moves the
     sandbox's temp folder), except the one Claude Code sets for a sandboxed
     command (#287): exactly /tmp/claude-<uid> or /private/tmp/claude-<uid>,
     with SANDBOX_RUNTIME=1. The profile's settings.json can be read and has no
     env.CLAUDE_CODE_TMPDIR, whatever its value, and no WebFetch allow rule (it
     opens the sandbox's network);
  8. in such a session, scripts/claude-sandbox.sh status prints check.sandbox=ok
     for the config folder in use (#285). A session on the personal folder has
     no sandbox to check: the last line below says which folder it is.

When ready it prints "preflight: ready", then "preflight: config folder <path>
(personal)" or "(CLAUDE_CONFIG_DIR)": the Claude Code config folder in use.

Exit 0: ready ("preflight: ready" on stdout). Exit 3: not ready, one line on
stderr: "preflight: not ready: <reason>". Exit 2: usage. The wrapper also turns
a missing binary, a binary built before this subcommand (it prints usage) and a
crash into exit 3 with "run make install in <clone>".
`

// Runner runs an external command (gh, git) in dir and returns its stdout.
type Runner interface {
	Output(ctx context.Context, dir, name string, args ...string) (string, error)
}

// Exec is the Runner that runs the command.
type Exec struct{}

// Output runs name with args in dir; a non-zero exit is an error.
func (Exec) Output(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	if netcall.Is(name, args) { // a limit of its own (#218)
		cmd = exec.Command(name, args...) //nolint:gosec,noctx // G204: this package's own calls; netcall.Run ends it with ctx
	}
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var err error
	if netcall.Is(name, args) {
		err = netcall.Run(ctx, cmd)
	} else {
		err = cmd.Run()
	}
	out := stdout.String()
	if err != nil {
		return out, fmt.Errorf("%s %s: %w: %s", name, strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return out, nil
}

// Opts is what one preflight run reads.
type Opts struct {
	Clone  string     // the factory clone (FACTORY_CLONE, set by scripts/preflight.sh)
	Own    string     // this binary's version
	Commit string     // the commit this binary was built from (make install)
	Env    config.Env // the process environment
	Runner Runner
}

func notReady(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrNotReady, fmt.Sprintf(format, a...))
}

// Check runs the checks in order and returns the first failure, wrapping ErrNotReady.
func Check(ctx context.Context, o Opts) error {
	cfg, cfgErr := config.Load(config.Path(o.Env), o.Env)
	// 1. The account needs the config's value; a config that can't be read is
	// reported as check 2, the config's own check.
	if cfgErr == nil {
		if err := checkAccount(ctx, o, cfg); err != nil {
			return err
		}
	}
	if err := checkHome(o, cfg, cfgErr); err != nil {
		return err
	}
	if err := checkMain(ctx, o); err != nil {
		return err
	}
	if err := pin.Check(ctx, o.Clone, o.Own); err != nil {
		return notReady("%v", err)
	}
	// The pin can match on an older build (#259); checkMain has just fetched.
	if err := stale.Check(ctx, o.Runner, o.Clone, o.Commit); err != nil {
		return notReady("%v", err)
	}
	if err := CheckDenyFile(cfg); err != nil {
		return err
	}
	if err := checkClaims(o, cfg); err != nil {
		return err
	}
	if err := checkProfile(o.Env); err != nil {
		return err
	}
	return checkSandbox(ctx, o)
}

// checkSandbox is check 8: an agent session's sandbox status is ok (#285). The
// clone's own script decides. CLAUDE_SETTINGS_FILE would point it at another
// file than the session's, so it doesn't reach it.
func checkSandbox(ctx context.Context, o Opts) error {
	if _, personal := configDir(o.Env); personal {
		return nil
	}
	out, err := o.Runner.Output(ctx, o.Clone, "env", "-u", "CLAUDE_SETTINGS_FILE",
		filepath.Join(o.Clone, "scripts", "claude-sandbox.sh"), "status")
	if err != nil {
		return notReady("the sandbox status can't be read: %v", err)
	}
	if got := strings.TrimSpace(out); got != "check.sandbox=ok" {
		return notReady("the sandbox is not ok: %s", strings.TrimPrefix(got, "check.sandbox=WARN "))
	}
	return nil
}

// configDir is the Claude Code config folder in use, CLAUDE_CONFIG_DIR or
// ~/.claude, and whether it is the personal one (#146).
func configDir(env config.Env) (dir string, personal bool) {
	home := filepath.Join(env.Getenv("HOME"), ".claude")
	d := env.Getenv("CLAUDE_CONFIG_DIR")
	if d == "" || filepath.Clean(d) == home {
		return home, true
	}
	a, aerr := os.Stat(d)
	b, berr := os.Stat(home)
	if aerr == nil && berr == nil && os.SameFile(a, b) {
		return home, true
	}
	return d, false
}

// checkTmpdir is check 7's first part. Claude Code sets CLAUDE_CODE_TMPDIR
// itself for a sandboxed command, to the sandbox's own temp folder (#287). A
// launcher that moves the folder gives another value there, and gives any value
// at all only where no sandbox is. So one exact value passes, and only beside
// SANDBOX_RUNTIME=1, which Claude Code sets with it.
func checkTmpdir(env config.Env) error {
	got := env.Getenv("CLAUDE_CODE_TMPDIR")
	if got == "" {
		return nil
	}
	if env.Getenv("SANDBOX_RUNTIME") != "1" {
		return notReady("CLAUDE_CODE_TMPDIR is set in this session, which isn't sandboxed: it moves the sandbox's temp folder, so start the session without it")
	}
	own := "/tmp/claude-" + strconv.Itoa(os.Getuid())
	if got != own && got != "/private"+own {
		return notReady("CLAUDE_CODE_TMPDIR is %q in this session, not the sandbox's own %s: something moved the sandbox's temp folder, so start the session without it", got, own)
	}
	return nil
}

// checkProfile is check 7: an agent profile doesn't loosen its own sandbox.
func checkProfile(env config.Env) error {
	dir, personal := configDir(env)
	if personal {
		return nil
	}
	if !filepath.IsAbs(dir) {
		return notReady("CLAUDE_CONFIG_DIR %s is not an absolute path", dir)
	}
	if err := checkTmpdir(env); err != nil {
		return err
	}
	p := filepath.Join(dir, "settings.json")
	b, err := os.ReadFile(p) //nolint:gosec // G304: the settings of the config folder in use
	if err != nil {
		return notReady("the agent profile's settings can't be read: %v", err)
	}
	var s *struct {
		Env         map[string]any `json:"env"`
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return notReady("the agent profile's %s isn't Claude Code settings: %v", p, err)
	}
	if s == nil {
		return notReady("the agent profile's %s isn't Claude Code settings: it is null", p)
	}
	const again = "run scripts/install-agent-profile.sh again, from a plain terminal"
	if _, ok := s.Env["CLAUDE_CODE_TMPDIR"]; ok {
		return notReady("the agent profile's %s sets env.CLAUDE_CODE_TMPDIR, which moves the sandbox's temp folder; %s", p, again)
	}
	for _, rule := range s.Permissions.Allow {
		if name, _, _ := strings.Cut(rule, "("); strings.TrimSpace(name) == "WebFetch" {
			return notReady("the agent profile's %s allows %s, which opens the sandbox's network; %s", p, rule, again)
		}
	}
	return nil
}

func checkAccount(ctx context.Context, o Opts, cfg *config.Config) error {
	want := cfg.Values["FACTORY_AGENT_ACCOUNT"]
	if want == "" {
		return notReady("FACTORY_AGENT_ACCOUNT is not set in the local config %s (the gh account agents work as)", cfg.Path)
	}
	out, err := o.Runner.Output(ctx, o.Clone, "gh", "api", "user", "--jq", ".login")
	got := strings.TrimSpace(out)
	if err != nil || got == "" {
		return notReady("can't read the gh account (gh api user): %v", err)
	}
	if !strings.EqualFold(got, want) {
		return notReady("the gh account is %s, the config's FACTORY_AGENT_ACCOUNT is %s (gh auth switch)", got, want)
	}
	return nil
}

func checkHome(o Opts, cfg *config.Config, cfgErr error) error {
	if cfgErr != nil {
		return notReady("the local config: %v", cfgErr)
	}
	home := cfg.Values["FACTORY_HOME"]
	if home == "" {
		return notReady("FACTORY_HOME is not set in the local config %s", cfg.Path)
	}
	h, herr := filepath.EvalSymlinks(home)
	c, cerr := filepath.EvalSymlinks(o.Clone)
	if herr != nil || cerr != nil || h != c {
		return notReady("FACTORY_HOME is %s, not this clone %s (local config %s)", home, o.Clone, cfg.Path)
	}
	return nil
}

func checkMain(ctx context.Context, o Opts) error {
	git := func(args ...string) (string, error) {
		out, err := o.Runner.Output(ctx, o.Clone, "git", args...)
		return strings.TrimSpace(out), err
	}
	branch, err := git("symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return notReady("the clone %s is not on a branch (detached HEAD); check out main", o.Clone)
	}
	if branch != "main" {
		return notReady("the clone %s is on %s, not main", o.Clone, branch)
	}
	st, err := git("status", "--porcelain")
	if err != nil {
		return notReady("can't read the clone's status: %v", err)
	}
	if st != "" {
		return notReady("the clone %s is not clean (git status --porcelain)", o.Clone)
	}
	if _, err = git("fetch", "--quiet", "origin", "main"); err != nil {
		return notReady("can't fetch origin main in %s: %v", o.Clone, err)
	}
	local, err := git("rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
	if err != nil || local == "" {
		return notReady("can't read main in %s", o.Clone)
	}
	remote, err := git("rev-parse", "--verify", "--quiet", "refs/remotes/origin/main^{commit}")
	if err != nil || remote == "" {
		return notReady("can't read origin/main in %s", o.Clone)
	}
	if local != remote {
		return notReady("main in %s is not level with origin/main (git pull --ff-only, then make install)", o.Clone)
	}
	return nil
}

// CheckDenyFile is check 5: PUBLIC_ARTIFACT_DENY_FILE names a readable regular
// file. factory run-attempt runs it too, before a child gets the file (factory#137).
func CheckDenyFile(cfg *config.Config) error {
	p := cfg.Values["PUBLIC_ARTIFACT_DENY_FILE"]
	if p == "" {
		return notReady("PUBLIC_ARTIFACT_DENY_FILE is not set (local config %s)", cfg.Path)
	}
	fi, err := os.Stat(p)
	if err != nil {
		return notReady("PUBLIC_ARTIFACT_DENY_FILE %s can't be read: %v", p, err)
	}
	if !fi.Mode().IsRegular() {
		return notReady("PUBLIC_ARTIFACT_DENY_FILE %s is not a regular file", p)
	}
	f, err := os.Open(p) //nolint:gosec // G304: the operator's configured deny file, opened to check it can be read
	if err != nil {
		return notReady("PUBLIC_ARTIFACT_DENY_FILE %s can't be read: %v", p, err)
	}
	if err := f.Close(); err != nil {
		return notReady("PUBLIC_ARTIFACT_DENY_FILE %s: %v", p, err)
	}
	return nil
}

func checkClaims(o Opts, cfg *config.Config) error {
	sid := o.Env.Getenv("FACTORY_SESSION_ID")
	if sid == "" {
		sid = o.Env.Getenv("CLAUDE_CODE_SESSION_ID")
	}
	if sid == "" {
		return notReady("no session id (FACTORY_SESSION_ID or CLAUDE_CODE_SESSION_ID)")
	}
	for _, r := range cfg.Repos {
		ms, err := filepath.Glob(filepath.Join(r.Root, "*", "manifest.md"))
		if err != nil {
			return notReady("can't list the work items under %s: %v", r.Root, err)
		}
		sort.Strings(ms)
		for _, m := range ms {
			owner, err := frontmatterOwner(m)
			if err != nil {
				return notReady("can't read %s: %v", m, err)
			}
			if owner == sid {
				return notReady("this session (%s) holds a claim on %s; release it first (scripts/claim.sh release)", sid, m)
			}
		}
	}
	return nil
}

// frontmatterOwner reads the owner line between the first two '---' lines the
// way the shell get did before factory#168: a trailing ' # comment' dropped, then surrounding
// quotes. Single quotes are dropped too, so a quoted owner still matches.
func frontmatterOwner(path string) (string, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a manifest under a configured work root
	if err != nil {
		return "", err
	}
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(make([]byte, 0, 64*1024), 1<<20)
	in := false
	for n := 0; sc.Scan(); n++ {
		line := strings.TrimSuffix(sc.Text(), "\r")
		if line == "---" {
			if n == 0 {
				in = true
				continue
			}
			break
		}
		if !in {
			break
		}
		v, ok := strings.CutPrefix(line, "owner:")
		if !ok {
			continue
		}
		if i := strings.Index(v, " #"); i >= 0 {
			v = v[:i]
		}
		v = strings.TrimSpace(v)
		v = strings.Trim(v, `"'`)
		return v, nil
	}
	if err := sc.Err(); err != nil {
		return "", err
	}
	return "", nil
}

// Run is the subcommand: no arguments; prints the result, returns the exit code.
func Run(ctx context.Context, args []string, o Opts, stdout, stderr io.Writer) int {
	if len(args) != 0 {
		_, _ = fmt.Fprintln(stderr, "preflight: usage: factory preflight (no arguments); factory preflight --help")
		return Usage
	}
	if err := Check(ctx, o); err != nil {
		reason := strings.TrimPrefix(err.Error(), ErrNotReady.Error()+": ")
		reason = strings.ReplaceAll(reason, "\n", " ")
		_, _ = fmt.Fprintf(stderr, "preflight: not ready: %s\n", reason)
		return NotReady
	}
	dir, personal := configDir(o.Env)
	from := "CLAUDE_CONFIG_DIR"
	if personal {
		from = "personal"
	}
	_, _ = fmt.Fprintf(stdout, "preflight: ready\npreflight: config folder %s (%s)\n", dir, from)
	return Ready
}

// IsHelp reports whether args ask for the help text.
func IsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help")
}
