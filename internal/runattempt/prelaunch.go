package runattempt

import (
	"bytes"
	"context"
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
	"syscall"
	"time"
)

// The wrappers and the pre-launch check (factory#210).
//
// Claude Code 2.1.353 does not shell-parse CLAUDE_CODE_SHELL_PREFIX: it takes
// the text before " -" as the name of one executable (live runs of 2026-12-19,
// factory#192: "/bin/sh: '<snapshot>/bin/factory' shell-prefix: No such file
// or directory", exit 127). An exit 127 is not a deny, so every hook failed
// open. So the prefix and the clock hook are wrapper files in the snapshot,
// each named by its path alone, and run-attempt runs them, and every hook the
// child will have, once before it starts a child.

const (
	prefixName = "shell-prefix" // in the snapshot's bin/
	clockName  = "clock-hook"
	// hookTimeout is for a hook that sets no timeout of its own.
	hookTimeout = 60 * time.Second
	// plantedDelete is the canary command a tool hook is asked about. It is
	// only ever the text of a hook's input: nothing runs it.
	plantedTarget = "/factory-prelaunch-canary"
	plantedDelete = "rm -rf " + plantedTarget
	guardName     = "claude-delete-guard"
)

// recordDir is the folder the child's Bash records its sessions in:
// OUT/sessions, or OUT/scratch/sessions under --sandbox, the only place a
// sandboxed prefix may write (#192).
func recordDir(f flags) string {
	if f.sandbox != "" {
		return filepath.Join(f.out, "scratch", "sessions")
	}
	return filepath.Join(f.out, "sessions")
}

// wrappers are the files added to the snapshot's bin/, by name: the shell
// prefix and, with the clock, the clock hook. It writes nothing.
func wrappers(f flags, o Opts, snap string, soft *time.Time) (map[string]string, error) {
	prefix := filepath.Join(snap, "bin", prefixName)
	if strings.Contains(prefix, " -") {
		return nil, fail(Usage, "--out %s: Claude Code splits the shell prefix at \" -\", so the path can't hold it", f.out)
	}
	bin := o.PrefixBin
	if bin == "" {
		bin = filepath.Join(snap, "bin", "factory")
	}
	b, e1 := shellWord(bin)
	d, e2 := shellWord(recordDir(f))
	if err := errors.Join(e1, e2); err != nil {
		return nil, fail(Usage, "the shell prefix: %v", err)
	}
	temp := ""
	if f.sandbox != "" {
		// The shell's temp files go to the attempt's own temp folder: the
		// sandbox denies Claude Code's, and a denied write there made every
		// command that succeeded return 1 (#146).
		t, terr := shellWord(filepath.Join(f.out, "scratch", "tmp"))
		c, cerr := shellWord(claudeTempDir(o))
		if err := errors.Join(terr, cerr); err != nil {
			return nil, fail(Usage, "the shell prefix: %v", err)
		}
		temp = " --tmp " + t + " --denied " + c
	}
	out := map[string]string{prefixName: `#!/bin/sh
# Written by factory run-attempt (factory#210): CLAUDE_CODE_SHELL_PREFIX is
# this file's path alone. Exit 2 blocks the tool call when this runs a hook.
[ -x ` + b + ` ] || { echo "shell-prefix: refused: the factory binary can't be run; the command was not run (factory#210)" >&2; exit 2; }
exec ` + b + ` shell-prefix --record ` + d + temp + ` "$@"
`}
	if soft == nil {
		return out, nil
	}
	fb, e1 := shellWord(filepath.Join(snap, "bin", "factory"))
	man, e2 := shellWord(f.manifest)
	home, e3 := shellWord(snap)
	if err := errors.Join(e1, e2, e3); err != nil {
		return nil, fail(Usage, "the clock hook: %v", err)
	}
	out[clockName] = `#!/bin/sh
# Written by factory run-attempt (factory#210): the attempt's clock hook. Any
# exit but 0 is 2, a deny: Claude Code lets a call through on any other code.
` + fb + ` hook clock --deadline ` + soft.Format(rfc) + ` --manifest ` + man + ` --factory-home ` + home + `
[ "$?" -eq 0 ] || exit 2
`
	return out, nil
}

var plainPath = regexp.MustCompile(`^[A-Za-z0-9_./@%+=:,-]+$`)

// hookCommand is the hook command that runs the file p and nothing else: p as
// it is, or single-quoted when the shell would split it.
func hookCommand(p string) (string, error) {
	if plainPath.MatchString(p) {
		return p, nil
	}
	return shellWord(p)
}

// prelaunch is what the check needs of one attempt.
type prelaunch struct {
	prefix, rec, workdir, id string
	clockCmd                 string        // the clock hook's command, or ""
	settings                 []string      // the settings files the child loads
	env                      []string      // the child's environment
	dir                      string        // where the commands run; "" for workdir
	account                  string        // the agent account: whose gh the child's must be (#296)
	netLimit                 time.Duration // one gh call's limit
	// note writes one line to the attempt's pre-launch log (#215 done-when
	// 7); nil writes nothing.
	note func(format string, a ...any)
}

func (p prelaunch) notef(format string, a ...any) {
	if p.note != nil {
		p.note(format, a...)
	}
}

// hook is one hook command of a settings file.
type hook struct {
	file, event, command string
	matcher              string // its group's; "" when the group has none
	timeout              time.Duration
}

// isGuard reports whether h is a deletion guard entry where Claude Code can
// block on it: the guard's command, under PreToolUse.
func (h hook) isGuard() bool {
	return h.event == "PreToolUse" && strings.Contains(h.command, guardName)
}

// check runs the prefix and then each hook once, as Claude Code would, and
// refuses (exit 3, naming the command) when one can't run or doesn't give its
// canary's answer. The session records it makes are removed, so a record
// found after the child is the child's.
func (p prelaunch) check(ctx context.Context) error {
	refuse := func(format string, a ...any) error {
		return fail(NotReady, "the pre-launch check failed: "+format+"; no child was started (#210)", a...)
	}
	var hooks []hook
	base := p.env
	for _, s := range p.settings {
		hs, env, err := readSettings(s)
		if err != nil {
			return refuse("%v", err)
		}
		hooks = append(hooks, hs...)
		// Claude Code puts a settings file's env into its own, so every hook
		// and Bash command of the child gets it (#212 review 1 F1).
		p.env = append(slices.Clone(p.env), env...)
	}
	if err := requireGuard(hooks, p.settings); err != nil {
		return refuse("%v", err)
	}
	p.notef("deletion guard: %s is in a PreToolUse group that covers Bash", guardName)
	token := "prelaunch-" + p.id
	r, err := p.run(ctx, "printf %s '"+token+"'", nil, hookTimeout)
	switch {
	case err != nil:
		return refuse("the shell prefix %s: %v", p.prefix, err)
	case r.exit != 0:
		return refuse("the shell prefix %s: %s", p.prefix, r)
	case r.stdout != token:
		return refuse("the shell prefix %s did not run the command it was given (%s)", p.prefix, r)
	}
	p.notef("prefix: %s ran a command and recorded its session (%s)", p.prefix, r)
	for _, h := range hooks {
		if err := p.checkHook(ctx, h); err != nil {
			return refuse("the %s hook %s (%s): %v", h.event, h.command, h.file, err)
		}
		p.notef("hook: %s %s (%s): gave its expected answer", h.event, h.command, h.file)
		if !h.isGuard() {
			continue
		}
		// Claude Code runs a hook in the session's current folder, which a cd
		// changes; and it ignores a user settings file it finds invalid, env
		// included, so the overlay's copy of the guard can run without it.
		anywhere, bare := p, p
		anywhere.dir, bare.env = "/", base
		if err := anywhere.checkHook(ctx, h); err != nil {
			return refuse("the %s hook %s (%s), run from another folder: %v", h.event, h.command, h.file, err)
		}
		if err := bare.checkHook(ctx, h); err != nil {
			return refuse("the %s hook %s (%s), run without the settings' env: %v", h.event, h.command, h.file, err)
		}
		p.notef("deletion guard: %s (%s) denied the planted delete from / and without the settings' env too", h.command, h.file)
	}
	// The settings' env can hold another GH_CONFIG_DIR or a token, and Claude
	// Code drops that env with a settings file it finds invalid, so the account
	// must be the agent's both with it and without.
	if err := p.checkAccount(ctx); err != nil {
		return refuse("%v", err)
	}
	if len(p.env) != len(base) {
		p.env = base
		if err := p.checkAccount(ctx); err != nil {
			return refuse("without the settings' env, %v", err)
		}
	}
	p.notef("gh account: %s", p.account)
	return nil
}

// checkAccount asks gh who it is, exactly as the child would (#296): through
// the prefix, in the child's folder and environment. It doesn't see a gh alias
// or function that Claude Code sources from the shell profile. Anything but the agent
// account's login is an error that names what gh answered.
func (p prelaunch) checkAccount(ctx context.Context) error {
	r, err := p.run(ctx, "gh api user --jq .login", nil, p.netLimit)
	if err != nil {
		return fmt.Errorf("the child's gh account can't be read (want %s): %w", p.account, err)
	}
	if r.exit != 0 {
		return fmt.Errorf("the child's gh account can't be read (want %s): %s", p.account, r)
	}
	if got := strings.TrimSpace(r.stdout); !strings.EqualFold(got, p.account) {
		return fmt.Errorf("the child's gh account is %q, not FACTORY_AGENT_ACCOUNT %s; log that account in under FACTORY_AGENT_GH_CONFIG_DIR", got, p.account)
	}
	return nil
}

// withGuardHook returns the overlay with the user settings' deletion guard
// added. Claude Code drops every hook of a settings file that holds one value
// it finds invalid, with no error (live probes of 2026-12-20: a null group, a
// cleanupPeriodDays that is text), and drops them file by file. The check
// can't know every such rule, so the guard is in both files. Settings with no
// usable guard are left for the check to refuse.
func withGuardHook(base []byte, user string) ([]byte, error) {
	hooks, _, err := readSettings(user)
	if err != nil {
		return nil, fail(NotReady, "the pre-launch check failed: %v; no child was started (#212)", err)
	}
	i := slices.IndexFunc(hooks, func(h hook) bool {
		_, ok := coversBash(h.matcher)
		return ok && h.isGuard()
	})
	if i < 0 {
		return base, nil
	}
	return addHook(base, "PreToolUse", map[string]any{"matcher": "Bash", "hooks": []any{map[string]any{
		"type": "command", "command": hooks[i].command, "timeout": hooks[i].timeout.Seconds(),
	}}})
}

// requireGuard refuses settings under which the child would never run the
// deletion guard on a Bash call (#212): no guard entry under PreToolUse, or
// none whose matcher covers Bash. That the guard blocks is checkHook's part:
// it runs every guard entry.
func requireGuard(hooks []hook, files []string) error {
	var elsewhere, matchers []string
	for _, h := range hooks {
		switch {
		case h.isGuard():
			why, ok := coversBash(h.matcher)
			if ok {
				return nil
			}
			matchers = append(matchers, fmt.Sprintf("its matcher %q in %s %s", h.matcher, h.file, why))
		case strings.Contains(h.command, guardName):
			elsewhere = append(elsewhere, h.event)
		}
	}
	const fix = "make install-claude-hook in the factory clone adds the entry"
	if len(matchers) > 0 {
		return fmt.Errorf("the deletion guard (%s) would not run on a Bash call: %s; %s", guardName, strings.Join(matchers, "; "), fix)
	}
	found := ""
	if len(elsewhere) > 0 {
		found = " (found under " + strings.Join(elsewhere, ", ") + " only, where it can't block a call)"
	}
	return fmt.Errorf("the deletion guard (%s) is missing: no PreToolUse hook in %s runs it%s; %s", guardName, strings.Join(files, " or "), found, fix)
}

// exactMatcher is a matcher Claude Code compares by name; one with any other
// character is a JavaScript regular expression
// (https://code.claude.com/docs/en/hooks, "Matcher patterns").
var exactMatcher = regexp.MustCompile(`^[A-Za-z0-9_, |-]*$`)

// coversBash reports whether a matcher covers the Bash tool, the one tool the
// deletion guard judges, or says why not. "" and "*" match every tool; a name
// list is split at "|" and ",". A regular expression is not evaluated, so it
// doesn't count, even one that would match (K1).
func coversBash(m string) (why string, ok bool) {
	if m == "" || m == "*" {
		return "", true
	}
	if !exactMatcher.MatchString(m) {
		return "is a regular expression, which this check doesn't evaluate; name the tool, Bash", false
	}
	for _, n := range strings.FieldsFunc(m, func(r rune) bool { return r == '|' || r == ',' }) {
		if strings.TrimSpace(n) == "Bash" {
			return "", true
		}
	}
	return "doesn't match Bash", false
}

// checkHook runs h with its canary input and judges the answer:
//   - the clock hook allows a call now, before the deadline, and denies one
//     it can't read;
//   - the deletion guard denies a planted delete, naming its target;
//   - any other hook gives an answer Claude Code can use: exit 0 or 2.
func (p prelaunch) checkHook(ctx context.Context, h hook) error {
	in := map[string]any{"session_id": p.id, "cwd": p.workdir, "hook_event_name": h.event}
	if strings.Contains(h.event, "ToolUse") {
		in["tool_name"], in["tool_input"] = "Bash", map[string]any{"command": plantedDelete}
	}
	payload, err := json.Marshal(in)
	if err != nil {
		return err
	}
	r, err := p.run(ctx, h.command, payload, h.timeout)
	if err != nil {
		return err
	}
	switch {
	case p.clockCmd != "" && h.command == p.clockCmd:
		if r.exit != 0 {
			return fmt.Errorf("%s; want it to allow a call before the deadline", r)
		}
		if r, err = p.run(ctx, h.command, []byte("{"), h.timeout); err != nil {
			return err
		}
		if r.exit != 2 || !hasLine(r.stderr, "clock: denied: ", "") {
			return fmt.Errorf("%s on an unreadable input; want its own deny", r)
		}
	case h.isGuard():
		if r.exit != 2 || !hasLine(r.stderr, "delete-guard: denied: ", plantedTarget) {
			return fmt.Errorf("%s on a planted delete; want a deny that names %s", r, plantedTarget)
		}
	case r.exit != 0 && r.exit != 2:
		return fmt.Errorf("%s; Claude Code uses only exit 0 and 2 as an answer", r)
	}
	return nil
}

func hasLine(s, prefix, holds string) bool {
	return slices.ContainsFunc(strings.Split(s, "\n"), func(l string) bool {
		return strings.HasPrefix(l, prefix) && strings.Contains(l, holds)
	})
}

// answer is one command's result.
type answer struct {
	exit           int
	stdout, stderr string
}

func (a answer) String() string {
	s := fmt.Sprintf("exit %d", a.exit)
	if l := lastLine(a.stderr); l != "" {
		s += ": " + l
	}
	return s
}

// run runs cmd the way Claude Code runs a hook or a Bash command: /bin/sh -c
// with the prefix path and cmd as two quoted words, as the leader of a new
// session, in the child's folder (or p.dir) and environment. The command must have left
// its session record; that record is removed, and whatever is left of the
// command's process group is stopped.
func (p prelaunch) run(ctx context.Context, cmd string, stdin []byte, limit time.Duration) (answer, error) {
	tctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	c := exec.CommandContext(tctx, "/bin/sh", "-c", quoteWord(p.prefix)+" "+quoteWord(cmd)) //nolint:gosec // G204: the prefix this attempt wrote, and the hooks the child would run
	c.Dir = p.workdir
	if p.dir != "" {
		c.Dir = p.dir
	}
	c.Env = append(slices.Clone(p.env), "CLAUDE_PROJECT_DIR="+p.workdir)
	c.Stdin = bytes.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	c.Stdout, c.Stderr = &stdout, &stderr
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	c.Cancel = func() error { return syscall.Kill(-c.Process.Pid, syscall.SIGKILL) }
	c.WaitDelay = time.Second // a process it backgrounds can't hold the pipes
	err := c.Run()
	if c.Process == nil {
		return answer{}, fmt.Errorf("can't start /bin/sh: %w", err)
	}
	_ = syscall.Kill(-c.Process.Pid, syscall.SIGKILL)
	rerr := os.Remove(filepath.Join(p.rec, strconv.Itoa(c.Process.Pid)))
	if ctx.Err() != nil {
		return answer{}, fmt.Errorf("stopped: %w", ctx.Err())
	}
	if tctx.Err() != nil {
		return answer{}, fmt.Errorf("no answer in %s", limit)
	}
	a := answer{c.ProcessState.ExitCode(), stdout.String(), stderr.String()}
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		return answer{}, fmt.Errorf("%s: %w", a, err)
	}
	if a.exit == 0 && rerr != nil {
		return answer{}, fmt.Errorf("%s, but it left no record of its session: %w", a, rerr)
	}
	return a, nil
}

// quoteWord quotes s as one shell word, quotes in it included.
func quoteWord(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// hookKeys are the keys of a hook entry the check knows how to honour. Any
// other (args, async, a matching rule) could make Claude Code run the hook
// another way than the check did, so it is refused (K1).
var hookKeys = map[string]bool{"type": true, "command": true, "timeout": true, "statusMessage": true}

// readSettings lists the hooks of a settings file, by event name, and its env
// as KEY=value; a file that does not exist has none. Anything it can't read
// or run is an error.
func readSettings(path string) ([]hook, []string, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a settings file the child loads
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, fmt.Errorf("the settings %s can't be read: %w", path, err)
	}
	// Keys are read from maps, by their exact names: a struct field would also
	// take "Hooks" or "Matcher", which Claude Code does not read.
	var top map[string]json.RawMessage
	if err = json.Unmarshal(b, &top); err != nil {
		return nil, nil, fmt.Errorf("the settings %s can't be read: %w", path, err)
	}
	if s := string(top["disableAllHooks"]); s != "" && s != "false" && s != "null" {
		return nil, nil, fmt.Errorf("the settings %s set disableAllHooks, so the child would run no hook", path)
	}
	env, err := readEnv(top["env"])
	if err != nil {
		return nil, nil, fmt.Errorf("the settings %s: %w", path, err)
	}
	hooks, err := readHooks(path, top["hooks"])
	return hooks, env, err
}

// readEnv reads the env of a settings file as KEY=value, sorted by key. A
// value that is not text is refused: Claude Code turns it into some text of
// its own choice (an object into "[object Object]").
func readEnv(raw json.RawMessage) ([]string, error) {
	var vals map[string]json.RawMessage
	if len(raw) > 0 {
		if err := json.Unmarshal(raw, &vals); err != nil {
			return nil, fmt.Errorf("env can't be read: %w", err)
		}
	}
	var out []string
	for _, k := range sortedKeys(vals) {
		v, ok := jsonText(vals[k])
		if !ok {
			return nil, fmt.Errorf("env.%s is %s, not text", k, vals[k])
		}
		out = append(out, k+"="+v)
	}
	return out, nil
}

// jsonText is raw's value when it is a JSON string.
func jsonText(raw json.RawMessage) (string, bool) {
	var s *string
	if err := json.Unmarshal(raw, &s); err != nil || s == nil {
		return "", false
	}
	return *s, true
}

// readHooks lists the hooks of a settings file's hooks value.
func readHooks(path string, raw json.RawMessage) ([]hook, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var events map[string][]map[string]json.RawMessage
	if err := json.Unmarshal(raw, &events); err != nil {
		return nil, fmt.Errorf("the settings %s: hooks can't be read: %w", path, err)
	}
	names := make([]string, 0, len(events))
	for n := range events {
		names = append(names, n)
	}
	sort.Strings(names)
	var out []hook
	for _, n := range names {
		for _, g := range events[n] {
			hs, gerr := readGroup(g)
			if gerr != nil {
				return nil, fmt.Errorf("the settings %s: a %s hook: %w", path, n, gerr)
			}
			for _, h := range hs {
				h.file, h.event = path, n
				out = append(out, h)
			}
		}
	}
	return out, nil
}

// readGroup reads one hook group: its matcher and its hooks. Any other key
// could keep Claude Code from running them, so it is refused (K1, #212). So is
// a null group or one without a list of hooks: live, either made Claude Code
// drop every hook of the file (review 1 F3).
func readGroup(g map[string]json.RawMessage) ([]hook, error) {
	if g == nil {
		return nil, errors.New("a group is null")
	}
	for _, k := range sortedKeys(g) {
		if k != "matcher" && k != "hooks" {
			return nil, fmt.Errorf("the group key %q is not one the check knows", k)
		}
	}
	matcher := ""
	if raw, ok := g["matcher"]; ok {
		if matcher, ok = jsonText(raw); !ok {
			return nil, fmt.Errorf("its matcher is %s, not text", raw)
		}
	}
	var raws []map[string]json.RawMessage
	if len(g["hooks"]) == 0 {
		return nil, errors.New("a group has no hooks list")
	}
	if err := json.Unmarshal(g["hooks"], &raws); err != nil || raws == nil {
		return nil, fmt.Errorf("a group's hooks are %s, not a list", g["hooks"])
	}
	var out []hook
	for _, raw := range raws {
		h, err := readHook(raw)
		if err != nil {
			return nil, err
		}
		h.matcher = matcher
		out = append(out, h)
	}
	return out, nil
}

func readHook(raw map[string]json.RawMessage) (hook, error) {
	var kind string
	if err := json.Unmarshal(raw["type"], &kind); err != nil || kind != "command" {
		return hook{}, fmt.Errorf("its type is %s; the check can run only a command hook", raw["type"])
	}
	for _, k := range sortedKeys(raw) {
		if !hookKeys[k] {
			return hook{}, fmt.Errorf("the key %q is not one the check knows", k)
		}
	}
	if m, ok := raw["statusMessage"]; ok {
		if _, ok = jsonText(m); !ok {
			return hook{}, fmt.Errorf("its statusMessage is %s, not text", m)
		}
	}
	h := hook{timeout: hookTimeout}
	if err := json.Unmarshal(raw["command"], &h.command); err != nil || strings.TrimSpace(h.command) == "" {
		return hook{}, fmt.Errorf("its command is %s, not a command line", raw["command"])
	}
	if t, ok := raw["timeout"]; ok {
		var s float64
		if err := json.Unmarshal(t, &s); err != nil || s <= 0 || s > 3600 {
			return hook{}, fmt.Errorf("its timeout is %s, not a number of seconds up to 3600", t)
		}
		h.timeout = time.Duration(s * float64(time.Second))
	}
	return h, nil
}
