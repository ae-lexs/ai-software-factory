package runattempt

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"go.uber.org/goleak"

	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
)

// TestMain checks that no test leaves a goroutine behind: launching the child
// copies its stdin and output on goroutines of os/exec (decided by Alexis 2026-12-11:
// goleak in tests only).
//
// Run with one of helperMain's names first, the test binary is the factory
// binary's shell-prefix or clock hook (factory#192), or the part of the fake
// child that runs commands as Claude Code does (factory#210).
func TestMain(m *testing.M) {
	if code, ok := helperMain(os.Args[1:]); ok {
		os.Exit(code)
	}
	goleak.VerifyTestMain(m)
}

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

const fixedID = "11111111-2222-4333-8444-555555555555"

const promptTmpl = "**Prompt id:** `137-execute-1` · **Stage:** execute\n" +
	"**Previous:** `none` · **Ran in session:** `<session id>`\n" +
	"**Stage entered:** `2026-12-12T00:00:00Z`\n\n## Goal\n\nDo the thing.\n"

const goodOverlay = `{"permissions":{"allow":["Read","Grep"],"defaultMode":"dontAsk"}}`

// git runs git in dir with a fixed identity, failing the test on an error.
func tgit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "init.defaultBranch=main", "-c", "advice.detachedHead=false"}, args...)...) //nolint:gosec // G204: a test's own git calls
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return strings.TrimSpace(string(out))
}

func write(t *testing.T, p, s string, mode fs.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), mode); err != nil { //nolint:gosec // G703: a test's own fixture path
		t.Fatal(err)
	}
}

// makeWritable undoes the snapshot's read-only modes so t.TempDir can remove it.
func makeWritable(t *testing.T, root string) {
	t.Helper()
	t.Cleanup(func() {
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err == nil {
				_ = os.Chmod(p, 0o700) //nolint:gosec // G122: a test's cleanup of its own temp folder
			}
			return nil
		})
	})
}

// fx is a ready setup: a clone level with its origin, a config with a deny
// file, a work item folder with a prompt, an overlay, a workdir and an out
// dir. Each case changes one thing.
type fx struct {
	dir, origin, clone, sha        string
	cfg, deny, prompt, overlay     string
	workdir, out, childLog, claude string
	ghDir                          string // the agent account's gh config folder
	env                            mapEnv
	noCanary                       bool // the stub runs no SessionStart hook (a prefix not in effect)
}

func newFx(t *testing.T) *fx {
	t.Helper()
	d := t.TempDir()
	makeWritable(t, d)
	f := &fx{dir: d, origin: filepath.Join(d, "origin.git"), clone: filepath.Join(d, "clone")}
	tgit(t, d, "init", "--bare", "-q", f.origin)
	tgit(t, d, "init", "-q", f.clone)
	write(t, filepath.Join(f.clone, "factory.yaml"), "tooling:\n  factory:\n    version: 9.9.9\n", 0o600)
	write(t, filepath.Join(f.clone, ".gitignore"), "bin/\n", 0o600)
	write(t, filepath.Join(f.clone, "scripts", "x.sh"), "#!/bin/sh\n", 0o700)
	write(t, filepath.Join(f.clone, "skill-labels", "s", "labels.txt"), "x\n", 0o600)
	tgit(t, f.clone, "add", "-A")
	tgit(t, f.clone, "commit", "-q", "-m", "init")
	tgit(t, f.clone, "remote", "add", "origin", f.origin)
	tgit(t, f.clone, "push", "-q", "-u", "origin", "main")
	// The snapshot's bin/factory is the child's shell prefix (#192) and its
	// clock hook: both are the test binary's, which run the real code.
	f.factoryBin(t, "")
	f.sha = tgit(t, f.clone, "rev-parse", "HEAD")

	f.deny = filepath.Join(d, "deny.txt")
	write(t, f.deny, "private-name\n", 0o600)
	f.cfg = filepath.Join(d, "config")
	// The gh the child finds on PATH, and the agent account's gh folder (#296).
	f.ghDir = filepath.Join(d, "gh-agent")
	write(t, filepath.Join(f.ghDir, "login"), agentName+"\n", 0o600)
	write(t, filepath.Join(d, "bin", "gh"), ghStub, 0o700)
	write(t, f.cfg, fmt.Sprintf(f.identity()+"FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\n", f.deny), 0o600)
	f.prompt = filepath.Join(d, "work", "137", "prompt-execute-1.md")
	write(t, f.prompt, promptTmpl, 0o600)
	// The session check reads the item's manifest beside the prompt (#215).
	itemManifest(t, f, "")
	f.overlay = filepath.Join(d, "overlay.json")
	write(t, f.overlay, goodOverlay, 0o600)
	f.workdir = filepath.Join(d, "wt")
	tgit(t, f.clone, "worktree", "add", "-q", "-b", "feat/137-x", f.workdir, "main")
	write(t, filepath.Join(f.workdir, "item.txt"), "item\n", 0o600)
	tgit(t, f.workdir, "add", "-A")
	tgit(t, f.workdir, "commit", "-q", "-m", "item")
	f.out = filepath.Join(d, "run")
	if err := os.MkdirAll(f.out, 0o750); err != nil {
		t.Fatal(err)
	}
	f.childLog = filepath.Join(d, "child")
	f.env = mapEnv{
		"FACTORY_CONFIG": f.cfg, "HOME": d, "PATH": filepath.Join(d, "bin") + ":/usr/bin:/bin", "TMPDIR": d,
		"SECRET_TOKEN": "s3cret", "ANTHROPIC_API_KEY": "sk-x", "CLAUDE_CODE_SESSION_ID": "parent-session",
	}
	userSettings(t, f, "")
	f.stub(t, `printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","num_turns":1}' "$sid"`)
	return f
}

// itemManifest writes the manifest of the prompt's folder: its execute entry
// is the prompt's Stage entered, and rows are its log rows (#215: run-attempt
// runs session-check --attempt on it).
func itemManifest(t *testing.T, f *fx, rows string) string {
	t.Helper()
	m := filepath.Join(filepath.Dir(f.prompt), "manifest.md")
	write(t, m, "---\nid: 137\nstage: execute\nstages:\n  - name: execute\n    entered: 2026-12-12T00:00:00Z\n---\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n"+rows, 0o600)
	return m
}

// factoryBin writes the clone's bin/factory: first runs before the test
// binary's shell-prefix and hook, and may answer in their place.
func (f *fx) factoryBin(t *testing.T, first string) {
	t.Helper()
	write(t, filepath.Join(f.clone, "bin", "factory"), "#!/bin/sh\n"+first+"\ncase \"$1\" in shell-prefix|hook) exec '"+testPrefix(t)+"' \"$@\";; esac\necho 9.9.9\n", 0o700)
}

// stub writes the fake claude: it records its arguments, environment, working
// directory and stdin under childLog, runs the SessionStart hooks as Claude
// Code 2.1.353 does (#210; #192 review 1 F2; not with noCanary), then runs
// body with $sid set to the --session-id it was given. bashLine's lines use
// $self, $log and $settings.
func (f *fx) stub(t *testing.T, body string) {
	t.Helper()
	f.claude = filepath.Join(f.dir, "claude-stub")
	canary := `"$self" claude-hooks "$log" "$settings" SessionStart`
	if f.noCanary {
		canary = ":"
	}
	script := fmt.Sprintf(`#!/bin/sh
mkdir -p %[1]q
printf '%%s\n' "$@" > %[1]q/args
env > %[1]q/env
pwd > %[1]q/pwd
cat > %[1]q/stdin
sid=""
prev=""
self=%[4]q
log=%[1]q
settings=""
for a in "$@"; do { [ "$prev" = "--session-id" ] || [ "$prev" = "--resume" ]; } && sid="$a"; [ "$prev" = "--settings" ] && settings="$a"; prev="$a"; done
%[3]s
%[2]s
`, f.childLog, body, canary, testPrefix(t))
	write(t, f.claude, script, 0o700)
}

func (f *fx) args() []string {
	return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", f.workdir, "--out", f.out}
}

func (f *fx) run(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	if args == nil {
		args = f.args()
	}
	var o, e bytes.Buffer
	code := Run(context.Background(), args, Opts{
		Clone: f.clone, Env: f.env, Claude: f.claude,
		NewID: func() (string, error) { return fixedID, nil },
	}, &o, &e)
	return code, o.String(), e.String()
}

func (f *fx) childRan() bool {
	_, err := os.Stat(filepath.Join(f.childLog, "args"))
	return err == nil
}

func readFile(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p) //nolint:gosec // G304: a test fixture path
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestAcceptedRun(t *testing.T) {
	f := newFx(t)
	code, out, errs := f.run(t)
	if code != OK {
		t.Fatalf("exit %d, want 0; stderr %q", code, errs)
	}
	res := readFile(t, filepath.Join(f.out, "result.json"))
	var r struct {
		SessionID string `json:"session_id"`
	}
	if err := json.Unmarshal([]byte(res), &r); err != nil || r.SessionID != fixedID {
		t.Fatalf("result.json = %q (%v), want session_id %s", res, err, fixedID)
	}
	if !strings.Contains(out, fixedID) {
		t.Errorf("stdout %q does not name the session id", out)
	}
	// The prompt records U, backticked, and the child got it on stdin.
	p := readFile(t, f.prompt)
	if !strings.Contains(p, "**Ran in session:** `"+fixedID+"`") {
		t.Errorf("prompt does not record U:\n%s", p)
	}
	if got := readFile(t, filepath.Join(f.childLog, "stdin")); got != p {
		t.Errorf("child stdin = %q, want the filled prompt %q", got, p)
	}
	if got := strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "pwd"))); !sameDir(got, f.workdir) {
		t.Errorf("child ran in %s, want the workdir %s", got, f.workdir)
	}
}

func sameDir(a, b string) bool {
	ra, err1 := filepath.EvalSymlinks(a)
	rb, err2 := filepath.EvalSymlinks(b)
	return err1 == nil && err2 == nil && ra == rb
}

func TestChildArguments(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	args := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "args"))), "\n")
	want := []string{"-p", "--session-id", fixedID, "--output-format", "json", "--settings", filepath.Join(f.out, "overlay.json"),
		"--permission-mode", "dontAsk", "--permission-prompts", "none", "--setting-sources", "user", "--strict-mcp-config", "--tools", "Read,Grep"}
	if strings.Join(args, " ") != strings.Join(want, " ") {
		t.Fatalf("child args\n got %q\nwant %q", args, want)
	}
	for _, a := range args {
		if a == "--bare" || strings.Contains(a, "bypassPermissions") || strings.Contains(a, "dangerously") {
			t.Errorf("forbidden child argument %q", a)
		}
	}
}

func childEnvOf(t *testing.T, f *fx) map[string]string {
	t.Helper()
	m := map[string]string{}
	for _, l := range strings.Split(readFile(t, filepath.Join(f.childLog, "env")), "\n") {
		if k, v, ok := strings.Cut(l, "="); ok {
			m[k] = v
		}
	}
	return m
}

func TestChildEnvironmentIsAllowlisted(t *testing.T) {
	f := newFx(t)
	f.env["PUBLIC_ARTIFACT_DENY_FILE"] = "/caller/other-deny" // the config's file wins
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	env := childEnvOf(t, f)
	for _, k := range []string{"SECRET_TOKEN", "ANTHROPIC_API_KEY", "CLAUDE_CODE_SESSION_ID"} {
		if v, ok := env[k]; ok {
			t.Errorf("child env carries %s=%s; it is not on the allowlist", k, v)
		}
	}
	for k, want := range map[string]string{
		"PUBLIC_ARTIFACT_DENY_FILE": f.deny, "FACTORY_SESSION_ID": fixedID,
		"FACTORY_CONFIG": f.cfg, "HOME": f.dir, "TMPDIR": f.dir,
		"FACTORY_HOME": filepath.Join(f.out, "snapshot"),
	} {
		if env[k] != want {
			t.Errorf("child env %s = %q, want %q", k, env[k], want)
		}
	}
}

func TestFactoryHomeIsTheSnapshotSHA(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	home := childEnvOf(t, f)["FACTORY_HOME"]
	if got := readFile(t, filepath.Join(home, "scripts", "x.sh")); got != tgit(t, f.clone, "show", f.sha+":scripts/x.sh")+"\n" {
		t.Errorf("FACTORY_HOME's file is not main's: %q", got)
	}
	if item := tgit(t, f.workdir, "rev-parse", "HEAD"); item == f.sha {
		t.Fatal("fixture: the item branch should differ from main")
	}
	if _, err := os.Stat(filepath.Join(home, "item.txt")); err == nil {
		t.Error("FACTORY_HOME holds the item branch's file")
	}
	if b := readFile(t, filepath.Join(home, "bin", "factory")); !strings.Contains(b, "9.9.9") {
		t.Errorf("snapshot bin/factory is not the clone's: %q", b)
	}
	// The snapshot is no worktree (#290). It has no git data, which would give a
	// reviewer every branch, and no skill labels, which the skill-eval wall hides.
	for _, p := range []string{".git", "skill-labels"} {
		if _, serr := os.Lstat(filepath.Join(home, p)); !os.IsNotExist(serr) {
			t.Errorf("the snapshot holds %s: %v", p, serr)
		}
	}
	if l := tgit(t, f.clone, "worktree", "list"); strings.Contains(l, "snapshot") {
		t.Errorf("the factory clone has a worktree for the snapshot:\n%s", l)
	}
	// Read-only: no write bit on its files or folders.
	for _, p := range []string{home, filepath.Join(home, "factory.yaml"), filepath.Join(home, "scripts"), filepath.Join(home, "bin", "factory")} {
		fi, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if fi.Mode().Perm()&0o222 != 0 {
			t.Errorf("%s is writable (%v)", p, fi.Mode().Perm())
		}
	}
}

func TestResultRefusedAndNotRecorded(t *testing.T) {
	cases := []struct{ name, body, want string }{
		{"other session id", `printf '{"session_id":"99999999-0000-4000-8000-000000000000","is_error":false}'`, "session_id 99999999-0000-4000-8000-000000000000 is not " + fixedID},
		{"no session id", `printf '{"is_error":false}'`, "no session_id"},
		{"empty session id", `printf '{"session_id":"","is_error":false}'`, "no session_id"},
		{"empty output", `true`, "no result JSON"},
		{"malformed JSON", `printf '{"session_id":'`, "result JSON can't be read"},
		{"two JSON values", `printf '{"session_id":"%s"}{"session_id":"x"}' "$sid"`, "result JSON can't be read"},
		{"duplicate session_id key", `printf '{"session_id":"%s","session_id":"x"}' "$sid"`, "duplicate key"},
		{"child error", `printf '{"session_id":"%s","is_error":true,"subtype":"error_max_turns"}' "$sid"`, "reported an error (error_max_turns)"},
		{"child exit non-zero", `printf '{"session_id":"%s"}' "$sid"; echo boom >&2; exit 7`, "exited 7"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			f.stub(t, c.body)
			code, _, errs := f.run(t)
			if code != Refused {
				t.Fatalf("exit %d, want %d; stderr %q", code, Refused, errs)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("stderr %q does not say %q", errs, c.want)
			}
			if _, err := os.Stat(filepath.Join(f.out, "result.json")); err == nil {
				t.Error("a refused result was recorded (result.json exists)")
			}
		})
	}
}

func TestClonePreflight(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, f *fx)
		want  string
	}{
		{"detached HEAD", func(t *testing.T, f *fx) { t.Helper(); tgit(t, f.clone, "checkout", "-q", "--detach") }, "detached HEAD"},
		{"on a branch", func(t *testing.T, f *fx) { t.Helper(); tgit(t, f.clone, "checkout", "-q", "-b", "topic") }, "is on topic, not main"},
		{"dirty", func(t *testing.T, f *fx) { t.Helper(); write(t, filepath.Join(f.clone, "new.txt"), "x", 0o600) }, "is not clean"},
		{"behind", func(t *testing.T, f *fx) { t.Helper(); f.pushFromElsewhere(t) }, "is behind origin/main"},
		{"ahead", func(t *testing.T, f *fx) { t.Helper(); f.localCommit(t) }, "is ahead of origin/main"},
		{"diverged", func(t *testing.T, f *fx) { t.Helper(); f.pushFromElsewhere(t); f.localCommit(t) }, "has diverged from origin/main"},
		{"no bin/factory", func(t *testing.T, f *fx) {
			t.Helper()
			if err := os.Remove(filepath.Join(f.clone, "bin", "factory")); err != nil {
				t.Fatal(err)
			}
		}, "no bin/factory"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			c.setup(t, f)
			code, _, errs := f.run(t)
			if code != NotReady {
				t.Fatalf("exit %d, want %d; stderr %q", code, NotReady, errs)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("stderr %q does not say %q", errs, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
			if strings.Contains(readFile(t, f.prompt), fixedID) {
				t.Error("the prompt was filled before the clone was checked")
			}
		})
	}
}

func (f *fx) pushFromElsewhere(t *testing.T) {
	t.Helper()
	other := filepath.Join(f.dir, "other")
	tgit(t, f.dir, "clone", "-q", f.origin, other)
	write(t, filepath.Join(other, "o.txt"), "o", 0o600)
	tgit(t, other, "add", "-A")
	tgit(t, other, "commit", "-q", "-m", "other")
	tgit(t, other, "push", "-q", "origin", "main")
}

func (f *fx) localCommit(t *testing.T) {
	t.Helper()
	write(t, filepath.Join(f.clone, "l.txt"), "l", 0o600)
	tgit(t, f.clone, "add", "-A")
	tgit(t, f.clone, "commit", "-q", "-m", "local")
}

func TestDenyFile(t *testing.T) {
	cases := []struct {
		name string
		cfg  func(f *fx) string
		want string
	}{
		{"unset", func(*fx) string { return "FACTORY_REPOS=()\n" }, "PUBLIC_ARTIFACT_DENY_FILE is not set"},
		{"empty", func(*fx) string { return "FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=\n" }, "PUBLIC_ARTIFACT_DENY_FILE is not set"},
		{"missing file", func(f *fx) string {
			return fmt.Sprintf("FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\n", f.dir+"/nope")
		}, "can't be read"},
		{"a folder", func(f *fx) string { return fmt.Sprintf("FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\n", f.dir) }, "not a regular file"},
		{"no config", nil, "the local config"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			if c.cfg == nil {
				f.env["FACTORY_CONFIG"] = filepath.Join(f.dir, "no-config")
			} else {
				write(t, f.cfg, c.cfg(f), 0o600)
			}
			code, _, errs := f.run(t)
			if code != NotReady || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, errs, NotReady, c.want)
			}
			if f.childRan() {
				t.Error("the child ran without the deny file")
			}
		})
	}
}

func TestPromptRefused(t *testing.T) {
	cases := []struct{ name, content, want string }{
		{"empty", "", "is empty"},
		{"no field", "## Goal\n", "no **Ran in session:** line"},
		{"two fields", promptTmpl + "**Ran in session:** `<session id>`\n", "2 **Ran in session:** lines"},
		{"already an id", strings.Replace(promptTmpl, "<session id>", "aaaaaaaa-0000-4000-8000-000000000000", 1), "already records session aaaaaaaa-0000-4000-8000-000000000000"},
		{"no backticks", strings.Replace(promptTmpl, "`<session id>`", "<session id>", 1), "is not the placeholder `<session id>`"},
		{"two placeholders on the line", strings.Replace(promptTmpl, "`<session id>`", "`<session id>` `<session id>`", 1), "is not the placeholder `<session id>`"},
		{"text after the placeholder", strings.Replace(promptTmpl, "`<session id>`", "`<session id>` (the child)", 1), "is not the placeholder"},
		{"text before the placeholder", strings.Replace(promptTmpl, "`<session id>`", "child `<session id>`", 1), "is not the placeholder"},
		{"NUL byte", promptTmpl + "\x00", "can't be read as text"},
		{"CR", strings.Replace(promptTmpl, "\n", "\r\n", 1), "can't be read as text"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			write(t, f.prompt, c.content, 0o600)
			code, _, errs := f.run(t)
			if code != Usage || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, errs, Usage, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
		})
	}
	t.Run("missing", func(t *testing.T) {
		f := newFx(t)
		if err := os.Remove(f.prompt); err != nil {
			t.Fatal(err)
		}
		code, _, errs := f.run(t)
		if code != Usage || !strings.Contains(errs, "can't be read") {
			t.Fatalf("exit %d stderr %q", code, errs)
		}
	})
	t.Run("a folder", func(t *testing.T) {
		f := newFx(t)
		code, _, errs := f.run(t, "--prompt", f.dir, "--overlay", f.overlay, "--workdir", f.workdir, "--out", f.out)
		if code != Usage || !strings.Contains(errs, "not a regular file") {
			t.Fatalf("exit %d stderr %q", code, errs)
		}
	})
}

func TestOverlayRefused(t *testing.T) {
	cases := []struct{ name, content, want string }{
		{"empty", "", "is empty"},
		{"malformed", `{"permissions":`, "is not valid JSON"},
		{"not an object", `["Read"]`, "is not a JSON object"},
		{"trailing value", goodOverlay + `{}`, "is not valid JSON"},
		{"duplicate top key", `{"permissions":{"allow":["Read"]},"permissions":{"allow":["Bash"]}}`, "duplicate key permissions"},
		{"duplicate nested key", `{"permissions":{"allow":["Read"],"defaultMode":"dontAsk","defaultMode":"bypassPermissions"}}`, "duplicate key defaultMode"},
		{"no permissions", `{"hooks":{}}`, "no permissions.allow"},
		{"no allow", `{"permissions":{"defaultMode":"dontAsk"}}`, "no permissions.allow"},
		{"empty allow", `{"permissions":{"allow":[]}}`, "permissions.allow is empty"},
		{"allow not a list", `{"permissions":{"allow":"Read"}}`, "permissions.allow must be a list of tool rules"},
		{"empty rule", `{"permissions":{"allow":["Read",""]}}`, "permissions.allow[1] is empty"},
		{"rule not a string", `{"permissions":{"allow":["Read",1]}}`, "permissions.allow must be a list of tool rules"},
		{"bypass", `{"permissions":{"allow":["Read"],"defaultMode":"bypassPermissions"}}`, "defaultMode bypassPermissions"},
		{"other mode", `{"permissions":{"allow":["Read"],"defaultMode":"acceptEdits"}}`, "defaultMode acceptEdits"},
		{"ask list", `{"permissions":{"allow":["Read"],"ask":["Bash"]}}`, "permissions.ask"},
		{"unknown permissions key", `{"permissions":{"allow":["Read"],"skipAll":true}}`, "permissions.skipAll"},
		{"env key", `{"permissions":{"allow":["Read"]},"env":{"X":"1"}}`, "top-level key env"},
		{"rule not a tool", `{"permissions":{"allow":["Read","bash(git *)"]}}`, "is not a built-in tool rule"},
		{"rule unclosed", `{"permissions":{"allow":["Bash(git *"]}}`, "is not a built-in tool rule"},
		{"MCP tool rule", `{"permissions":{"allow":["mcp__x__y"]}}`, "is not a built-in tool rule"},
		{"apiKeyHelper", `{"permissions":{"allow":["Read"]},"apiKeyHelper":"x"}`, "top-level key apiKeyHelper"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			write(t, f.overlay, c.content, 0o600)
			code, _, errs := f.run(t)
			if code != Usage || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, errs, Usage, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
		})
	}
	t.Run("missing", func(t *testing.T) {
		f := newFx(t)
		if err := os.Remove(f.overlay); err != nil {
			t.Fatal(err)
		}
		if code, _, errs := f.run(t); code != Usage || !strings.Contains(errs, "can't be read") {
			t.Fatalf("exit %d stderr %q", code, errs)
		}
	})
	t.Run("hooks sandbox and model allowed", func(t *testing.T) {
		f := newFx(t)
		write(t, f.overlay, `{"permissions":{"allow":["Read"],"deny":["Bash"],"additionalDirectories":["/x"]},"hooks":{},"sandbox":{"enabled":true},"model":"haiku"}`, 0o600)
		if code, _, errs := f.run(t); code != OK {
			t.Fatalf("exit %d stderr %q", code, errs)
		}
	})
}

func TestToolsFromAllowRules(t *testing.T) {
	f := newFx(t)
	write(t, f.overlay, `{"permissions":{"allow":["Bash(git *)","Read","Bash(make *)","Edit"]}}`, 0o600)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	args := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "args"))), "\n")
	if got := args[len(args)-1]; got != "Bash,Read,Edit" || args[len(args)-2] != "--tools" {
		t.Errorf("--tools %q, want Bash,Read,Edit (each tool once, in rule order)", got)
	}
}

func TestShippedOverlaysPass(t *testing.T) {
	for _, stage := range []string{"execute", "review"} {
		p := filepath.Join("..", "..", "stages", "overlays", stage+".json")
		if _, err := checkOverlay(p); err != nil {
			t.Errorf("%s: %v", p, err)
		}
	}
}

func TestWorkdirAndOut(t *testing.T) {
	cases := []struct {
		name string
		mod  func(t *testing.T, f *fx) []string
		want string
	}{
		{"workdir missing", func(_ *testing.T, f *fx) []string {
			return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", f.dir + "/nope", "--out", f.out}
		}, "--workdir"},
		{"workdir a file", func(_ *testing.T, f *fx) []string {
			return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", f.prompt, "--out", f.out}
		}, "not a folder"},
		{"workdir is the clone", func(_ *testing.T, f *fx) []string {
			return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", f.clone, "--out", f.out}
		}, "is inside the factory clone"},
		{"workdir inside the clone", func(_ *testing.T, f *fx) []string {
			return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", filepath.Join(f.clone, "scripts"), "--out", f.out}
		}, "is inside the factory clone"},
		{"out missing", func(_ *testing.T, f *fx) []string {
			return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", f.workdir, "--out", f.dir + "/nope"}
		}, "--out"},
		{"out a file", func(_ *testing.T, f *fx) []string {
			return []string{"--prompt", f.prompt, "--overlay", f.overlay, "--workdir", f.workdir, "--out", f.prompt}
		}, "is not a folder"},
		{"out holds a result", func(t *testing.T, f *fx) []string {
			t.Helper()
			write(t, filepath.Join(f.out, "result.json"), "{}", 0o600)
			return f.args()
		}, "already holds result.json"},
		{"out holds a snapshot", func(t *testing.T, f *fx) []string {
			t.Helper()
			if err := os.Mkdir(filepath.Join(f.out, "snapshot"), 0o750); err != nil {
				t.Fatal(err)
			}
			return f.args()
		}, "already holds snapshot"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			code, _, errs := f.run(t, c.mod(t, f)...)
			if code != Usage || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, errs, Usage, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
		})
	}
}

func TestUsage(t *testing.T) {
	f := newFx(t)
	full := f.args()
	cases := map[string][]string{
		"no args":         {},
		"missing --out":   full[:6],
		"unknown flag":    append(append([]string{}, full...), "--yolo", "x"),
		"flag twice":      append(append([]string{}, full...), "--out", f.out),
		"flag no value":   append([]string{}, full[:7]...),
		"empty value":     {"--prompt", "", "--overlay", f.overlay, "--workdir", f.workdir, "--out", f.out},
		"positional word": append([]string{"extra"}, full...),
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			code, _, errs := f.run(t, args...)
			if code != Usage || !strings.Contains(errs, "run-attempt: usage") {
				t.Fatalf("exit %d stderr %q, want usage", code, errs)
			}
		})
	}
	if f.childRan() {
		t.Error("the child ran")
	}
}

func TestNoClaudeBinary(t *testing.T) {
	f := newFx(t)
	f.claude = filepath.Join(f.dir, "no-claude")
	code, _, errs := f.run(t)
	if code != Refused || !strings.Contains(errs, "can't start the child") {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
}

// The filled prompt records the child's id, so session-check --attempt passes
// for the child and refuses the coordinator's own id (#137 Done, #82 D2).
func TestSessionCheckAttemptOnFilledPrompt(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	m := filepath.Join(filepath.Dir(f.prompt), "manifest.md")
	write(t, m, "---\nid: 137\nstage: execute\nstages:\n  - name: execute\n    entered: 2026-12-12T00:00:00Z\n---\n", 0o600)
	for _, c := range []struct {
		current string
		code    int
	}{{fixedID, 0}, {"parent-session", 1}} {
		var o, e bytes.Buffer
		got := sessioncheck.Run(context.Background(), []string{"--attempt", m, c.current}, mapEnv{}, &o, &e)
		if got != c.code {
			t.Errorf("session-check --attempt as %s: exit %d, want %d; %s%s", c.current, got, c.code, o.String(), e.String())
		}
	}
}

// The deny file comes from the config file only: a caller's environment
// can't supply it (review 1 F2).
func TestDenyFileNotFromCallerEnv(t *testing.T) {
	f := newFx(t)
	write(t, f.cfg, "FACTORY_REPOS=()\n", 0o600)
	stale := filepath.Join(f.dir, "stale-deny")
	write(t, stale, "", 0o600)
	f.env["PUBLIC_ARTIFACT_DENY_FILE"] = stale
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, "PUBLIC_ARTIFACT_DENY_FILE is not set in the local config") {
		t.Fatalf("exit %d stderr %q, want %d and the config-only message", code, errs, NotReady)
	}
	if f.childRan() {
		t.Error("the child ran with the caller's deny file")
	}
}

// Refusals after the inputs are checked (review 1 F3): each fails closed,
// the child doesn't run, and nothing is recorded.
func TestLateRefusals(t *testing.T) {
	cases := []struct {
		name  string
		setup func(t *testing.T, f *fx) func() (string, error)
		code  int
		want  string
		ran   bool
	}{
		{"fetch fails", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			tgit(t, f.clone, "remote", "set-url", "origin", filepath.Join(f.dir, "no-origin.git"))
			return nil
		}, NotReady, "can't fetch origin main", false},
		{"no session id", func(*testing.T, *fx) func() (string, error) {
			return func() (string, error) { return "", fmt.Errorf("no entropy") }
		}, Refused, "can't pick a session id: no entropy", false},
		{"snapshot clone fails", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			return func() (string, error) {
				write(t, filepath.Join(f.out, "snapshot", "squat"), "x", 0o600)
				return fixedID, nil
			}
		}, NotReady, "can't make the snapshot clone", false},
		{"prompt gone before it is filled", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			return func() (string, error) {
				if err := os.Remove(f.prompt); err != nil {
					t.Fatal(err)
				}
				return fixedID, nil
			}
		}, Refused, "can't be read", false},
		{"result.json appears during the attempt", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			f.stub(t, fmt.Sprintf(`printf '{}' > %q; printf '{"session_id":"%%s"}' "$sid"`, filepath.Join(f.out, "result.json")))
			return nil
		}, Refused, "appeared during the attempt", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			newID := c.setup(t, f)
			if newID == nil {
				newID = func() (string, error) { return fixedID, nil }
			}
			var o, e bytes.Buffer
			code := Run(context.Background(), f.args(), Opts{Clone: f.clone, Env: f.env, Claude: f.claude, NewID: newID}, &o, &e)
			if code != c.code || !strings.Contains(e.String(), c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, e.String(), c.code, c.want)
			}
			if f.childRan() != c.ran {
				t.Errorf("child ran = %v, want %v", f.childRan(), c.ran)
			}
			if b, err := os.ReadFile(filepath.Join(f.out, "result.json")); err == nil && string(b) != "{}" {
				t.Errorf("a refused attempt recorded result.json: %q", b)
			}
		})
	}
}
