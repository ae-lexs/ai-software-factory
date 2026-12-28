package preflight

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

// fakeRunner answers each command line ("name arg arg") from a table; a line
// it doesn't know fails, so a check that runs an unexpected command fails.
type fakeRunner struct {
	out   map[string]string
	fail  map[string]bool
	calls []string
}

func (f *fakeRunner) Output(_ context.Context, _, name string, args ...string) (string, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	f.calls = append(f.calls, line)
	if f.fail[line] {
		return "", fmt.Errorf("%s: exit status 1", line)
	}
	o, ok := f.out[line]
	if !ok {
		return "", fmt.Errorf("unexpected command %q", line)
	}
	return o, nil
}

const (
	ghUser     = "gh api user --jq .login"
	gitBranch  = "git symbolic-ref --quiet --short HEAD"
	gitStatus  = "git status --porcelain"
	gitFetch   = "git fetch --quiet origin main"
	gitMain    = "git rev-parse --verify --quiet refs/heads/main^{commit}"
	gitOrigin  = "git rev-parse --verify --quiet refs/remotes/origin/main^{commit}"
	built      = "1111111111111111111111111111111111111111"
	lastGo     = "2222222222222222222222222222222222222222"
	gitBuilt   = "git rev-parse --verify --quiet " + built + "^{commit}"
	gitStale   = "git rev-list -1 " + built + "..refs/remotes/origin/main -- :(top,icase)cmd :(top,icase)internal :(top,icase)go.mod :(top,icase)go.sum"
	sessionID  = "s-1"
	agentLogin = "bot-account"
)

// setup is a ready machine: every check passes until a case changes one thing.
type setup struct {
	clone, root, deny, cfgPath string
	cfg                        map[string]string
	env                        mapEnv
	run                        *fakeRunner
	own                        string
	commit                     string
}

func newSetup(t *testing.T) *setup {
	t.Helper()
	d := t.TempDir()
	s := &setup{
		clone: filepath.Join(d, "clone"), root: filepath.Join(d, "work"),
		deny: filepath.Join(d, "deny.txt"), cfgPath: filepath.Join(d, "config"), own: "0.9.0", commit: built,
	}
	for _, p := range []string{s.clone, filepath.Join(s.root, "7"), filepath.Join(s.root, "8")} {
		if err := os.MkdirAll(p, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(s.clone, "factory.yaml"), "tooling:\n  factory:\n    version: 0.9.0\n")
	write(t, s.deny, "private-name\n")
	write(t, filepath.Join(s.root, "7", "manifest.md"), "---\nid: 7\nowner: other-session  # a comment\nclaimed_at: x\n---\n\nowner: s-1\n")
	write(t, filepath.Join(s.root, "8", "manifest.md"), "---\nid: 8\nowner: null\n---\n")
	s.cfg = map[string]string{
		"FACTORY_HOME":              s.clone,
		"FACTORY_AGENT_ACCOUNT":     agentLogin,
		"PUBLIC_ARTIFACT_DENY_FILE": s.deny,
	}
	s.env = mapEnv{"FACTORY_CONFIG": s.cfgPath, "FACTORY_SESSION_ID": sessionID}
	s.run = &fakeRunner{out: map[string]string{
		ghUser: agentLogin + "\n", gitBranch: "main\n", gitStatus: "", gitFetch: "",
		gitMain: "abc123\n", gitOrigin: "abc123\n",
		gitBuilt: built + "\n", gitStale: "",
	}, fail: map[string]bool{}}
	return s
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}

func (s *setup) writeConfig(t *testing.T) {
	t.Helper()
	var b strings.Builder
	fmt.Fprintf(&b, "FACTORY_REPOS=(\n  \"acme/app|%s|/src/app\"\n)\n", s.root)
	for _, k := range []string{"FACTORY_HOME", "FACTORY_AGENT_ACCOUNT", "PUBLIC_ARTIFACT_DENY_FILE"} {
		if v, ok := s.cfg[k]; ok {
			fmt.Fprintf(&b, "%s=%q\n", k, v)
		}
	}
	write(t, s.cfgPath, b.String())
}

func (s *setup) run1(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	s.writeConfig(t)
	var o, e bytes.Buffer
	code := Run(context.Background(), args, Opts{Clone: s.clone, Own: s.own, Commit: s.commit, Env: s.env, Runner: s.run}, &o, &e)
	return code, o.String(), e.String()
}

func TestPreflight(t *testing.T) {
	cases := []struct {
		name   string
		change func(t *testing.T, s *setup)
		args   []string
		code   int
		err    string // a substring of stderr; "" means stdout is "preflight: ready"
	}{
		{name: "ready: every check passes", code: Ready},
		{name: "an argument: usage", args: []string{"x"}, code: Usage, err: "usage"},
		// 1. the gh account
		{name: "1 the gh account is another one", change: func(_ *testing.T, s *setup) { s.run.out[ghUser] = "ae-lexs\n" }, code: NotReady, err: "gh account is ae-lexs, the config's FACTORY_AGENT_ACCOUNT is bot-account"},
		{name: "1 the gh account differs only in case: ready (GitHub logins ignore case)", change: func(_ *testing.T, s *setup) { s.run.out[ghUser] = "Bot-Account\n" }, code: Ready},
		{name: "1 gh fails", change: func(_ *testing.T, s *setup) { s.run.fail[ghUser] = true }, code: NotReady, err: "can't read the gh account"},
		{name: "1 gh prints nothing", change: func(_ *testing.T, s *setup) { s.run.out[ghUser] = "\n" }, code: NotReady, err: "can't read the gh account"},
		{name: "1 no FACTORY_AGENT_ACCOUNT in the config", change: func(_ *testing.T, s *setup) { delete(s.cfg, "FACTORY_AGENT_ACCOUNT") }, code: NotReady, err: "FACTORY_AGENT_ACCOUNT is not set"},
		// 2. the config resolves to this clone
		{name: "2 no config at the path", change: func(_ *testing.T, s *setup) { s.env["FACTORY_CONFIG"] = filepath.Join(s.root, "none") }, code: NotReady, err: "no local config"},
		{name: "2 a refused config", change: func(_ *testing.T, s *setup) { s.cfg["FACTORY_HOME"] = "$HOME/x" }, code: NotReady, err: "REFUSED"},
		{name: "2 FACTORY_HOME is another clone", change: func(_ *testing.T, s *setup) { s.cfg["FACTORY_HOME"] = s.root }, code: NotReady, err: "FACTORY_HOME is "},
		{name: "2 no FACTORY_HOME", change: func(_ *testing.T, s *setup) { delete(s.cfg, "FACTORY_HOME") }, code: NotReady, err: "FACTORY_HOME is not set"},
		{name: "2 FACTORY_HOME through a symlink to this clone: ready", change: func(t *testing.T, s *setup) {
			t.Helper()
			l := filepath.Join(filepath.Dir(s.clone), "link")
			if err := os.Symlink(s.clone, l); err != nil {
				t.Fatal(err)
			}
			s.cfg["FACTORY_HOME"] = l
		}, code: Ready},
		// 3. main clean and level with origin/main
		{name: "3 the clone is on another branch", change: func(_ *testing.T, s *setup) { s.run.out[gitBranch] = "feat/x\n" }, code: NotReady, err: "on feat/x, not main"},
		{name: "3 a detached HEAD", change: func(_ *testing.T, s *setup) { s.run.fail[gitBranch] = true }, code: NotReady, err: "not on a branch"},
		{name: "3 a dirty tree", change: func(_ *testing.T, s *setup) { s.run.out[gitStatus] = " M factory.yaml\n" }, code: NotReady, err: "not clean"},
		{name: "3 the fetch fails", change: func(_ *testing.T, s *setup) { s.run.fail[gitFetch] = true }, code: NotReady, err: "can't fetch origin main"},
		{name: "3 main differs from origin/main", change: func(_ *testing.T, s *setup) { s.run.out[gitOrigin] = "def456\n" }, code: NotReady, err: "not level with origin/main"},
		{name: "3 no origin/main", change: func(_ *testing.T, s *setup) { s.run.fail[gitOrigin] = true }, code: NotReady, err: "can't read origin/main"},
		// 4. the binary matches the clone's pin
		{name: "4 the binary is older than the clone's pin", change: func(_ *testing.T, s *setup) { s.own = "0.8.0" }, code: NotReady, err: "run make install in "},
		{name: "4 the pin can't be read", change: func(t *testing.T, s *setup) {
			t.Helper()
			write(t, filepath.Join(s.clone, "factory.yaml"), "stages: {}\n")
		}, code: NotReady, err: "the pin can't be read"},
		// 5. the deny file
		{name: "5 no PUBLIC_ARTIFACT_DENY_FILE", change: func(_ *testing.T, s *setup) { delete(s.cfg, "PUBLIC_ARTIFACT_DENY_FILE") }, code: NotReady, err: "PUBLIC_ARTIFACT_DENY_FILE is not set"},
		{name: "5 the deny file is missing", change: func(_ *testing.T, s *setup) { s.cfg["PUBLIC_ARTIFACT_DENY_FILE"] = filepath.Join(s.root, "none") }, code: NotReady, err: "PUBLIC_ARTIFACT_DENY_FILE"},
		{name: "5 the deny file is a directory", change: func(_ *testing.T, s *setup) { s.cfg["PUBLIC_ARTIFACT_DENY_FILE"] = s.root }, code: NotReady, err: "not a regular file"},
		{name: "5 the deny file through a symlink: ready", change: func(t *testing.T, s *setup) {
			t.Helper()
			l := filepath.Join(filepath.Dir(s.deny), "deny-link")
			if err := os.Symlink(s.deny, l); err != nil {
				t.Fatal(err)
			}
			s.cfg["PUBLIC_ARTIFACT_DENY_FILE"] = l
		}, code: Ready},
		// 6. no claim held by this session
		{name: "6 no session id", change: func(_ *testing.T, s *setup) { delete(s.env, "FACTORY_SESSION_ID") }, code: NotReady, err: "no session id"},
		{name: "6 CLAUDE_CODE_SESSION_ID is the fallback", change: func(_ *testing.T, s *setup) {
			delete(s.env, "FACTORY_SESSION_ID")
			s.env["CLAUDE_CODE_SESSION_ID"] = "other-session"
		}, code: NotReady, err: "holds a claim"},
		{name: "6 this session holds an item", change: func(t *testing.T, s *setup) {
			t.Helper()
			write(t, filepath.Join(s.root, "8", "manifest.md"), "---\nid: 8\nowner: s-1\n---\n")
		}, code: NotReady, err: filepath.Join("8", "manifest.md")},
		{name: "6 this session holds an item, owner quoted", change: func(t *testing.T, s *setup) {
			t.Helper()
			write(t, filepath.Join(s.root, "8", "manifest.md"), "---\nid: 8\nowner: \"s-1\"\n---\n")
		}, code: NotReady, err: "holds a claim"},
		{name: "6 an owner line in the body is not a claim: ready", code: Ready},
		{name: "6 an unreadable manifest: not ready", change: func(t *testing.T, s *setup) {
			t.Helper()
			if err := os.Mkdir(filepath.Join(s.root, "9"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.Mkdir(filepath.Join(s.root, "9", "manifest.md"), 0o750); err != nil {
				t.Fatal(err)
			}
		}, code: NotReady, err: "can't read"},
		// 4, second half: the commit, with the pin matching (factory#263)
		{name: "4 main has a later Go change: both commits named", change: func(_ *testing.T, s *setup) { s.run.out[gitStale] = lastGo + "\n" }, code: NotReady, err: "built from " + built + ", main's last Go change is " + lastGo},
		{name: "4 a binary with no commit", change: func(_ *testing.T, s *setup) { s.commit = "" }, code: NotReady, err: "run make install in "},
		{name: "4 a binary built with uncommitted Go changes", change: func(_ *testing.T, s *setup) { s.commit = built + "-dirty" }, code: NotReady, err: built + "-dirty"},
		{name: "4 the clone lacks the binary's commit", change: func(_ *testing.T, s *setup) { s.run.fail[gitBuilt] = true }, code: NotReady, err: built},
		{name: "4 the pin and the commit both fail, the pin is named", change: func(_ *testing.T, s *setup) { s.own, s.commit = "0.8.0", "" }, code: NotReady, err: "this binary is 0.8.0"},
		// order: the first failing check is the one reported
		{name: "order: account and dirty tree both fail, the account is named", change: func(_ *testing.T, s *setup) {
			s.run.out[ghUser] = "ae-lexs\n"
			s.run.out[gitStatus] = "?? x\n"
		}, code: NotReady, err: "gh account"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s := newSetup(t)
			if c.change != nil {
				c.change(t, s)
			}
			code, stdout, stderr := s.run1(t, c.args...)
			if code != c.code {
				t.Fatalf("exit %d, want %d; stdout %q stderr %q", code, c.code, stdout, stderr)
			}
			if c.err == "" {
				if !strings.HasPrefix(stdout, "preflight: ready\n") || stderr != "" {
					t.Fatalf("stdout %q stderr %q, want ready", stdout, stderr)
				}
				return
			}
			if !strings.Contains(stderr, c.err) {
				t.Fatalf("stderr %q, want it to contain %q", stderr, c.err)
			}
			if c.code == NotReady && (!strings.HasPrefix(stderr, "preflight: not ready: ") || strings.Count(stderr, "\n") != 1) {
				t.Fatalf("stderr %q, want one line starting \"preflight: not ready: \"", stderr)
			}
		})
	}
}

// The pin failure names the clone to rebuild (Alexis, 2026-12-11).
func TestPreflightPinNamesClone(t *testing.T) {
	s := newSetup(t)
	s.own = "0.8.0"
	_, _, stderr := s.run1(t)
	if !strings.Contains(stderr, "run make install in "+s.clone) {
		t.Fatalf("stderr %q, want run make install in %s", stderr, s.clone)
	}
}

// Check returns ErrNotReady for a failure, so a caller can match it.
func TestCheckWrapsErrNotReady(t *testing.T) {
	s := newSetup(t)
	s.run.out[ghUser] = "ae-lexs\n"
	s.writeConfig(t)
	err := Check(context.Background(), Opts{Clone: s.clone, Own: s.own, Commit: s.commit, Env: s.env, Runner: s.run})
	if !errors.Is(err, ErrNotReady) {
		t.Fatalf("err %v, want ErrNotReady", err)
	}
}

// Preflight names the config folder in use, and checks an agent profile for the
// two settings that loosen its sandbox (#146).
func TestConfigDir(t *testing.T) {
	const ok = `{"permissions":{"allow":["Read(//c/**)"]}}`
	const moved, plain = "not the sandbox's own", "isn't sandboxed"
	own := "/tmp/claude-" + strconv.Itoa(os.Getuid())
	sandboxed := func(tmp string) map[string]string {
		return map[string]string{"CLAUDE_CODE_TMPDIR": tmp, "SANDBOX_RUNTIME": "1"}
	}
	for _, c := range []struct {
		name, settings, out, err string
		env                      map[string]string
		personal                 bool
		sandbox                  string // what the status prints; "" is ok, "fail" is a status that can't run
	}{
		{name: "no CLAUDE_CONFIG_DIR: the personal folder", personal: true, out: "HOME/.claude (personal)"},
		{name: "CLAUDE_CONFIG_DIR is the personal folder", personal: true, env: map[string]string{"CLAUDE_CONFIG_DIR": "HOME/.claude/"}, settings: `{"permissions":{"allow":["WebFetch"]}}`, out: "HOME/.claude (personal)"},
		{name: "a profile", settings: ok, out: "PROFILE (CLAUDE_CONFIG_DIR)"},
		{name: "a profile with CLAUDE_CODE_TMPDIR", settings: `{"env":{"CLAUDE_CODE_TMPDIR":"/x"}}`, err: "env.CLAUDE_CODE_TMPDIR"},
		{name: "a profile with an empty CLAUDE_CODE_TMPDIR", settings: `{"env":{"CLAUDE_CODE_TMPDIR":""}}`, err: "env.CLAUDE_CODE_TMPDIR"},
		{name: "CLAUDE_CODE_TMPDIR in a profile's session", settings: ok, env: map[string]string{"CLAUDE_CODE_TMPDIR": "/x"}, err: "CLAUDE_CODE_TMPDIR"},
		// Claude Code sets the variable itself for a sandboxed command (#287).
		{name: "sandboxed, the sandbox's own temp folder (#287)", settings: ok, env: sandboxed(own), out: "PROFILE (CLAUDE_CONFIG_DIR)"},
		{name: "sandboxed, its /private form (#287)", settings: ok, env: sandboxed("/private" + own), out: "PROFILE (CLAUDE_CONFIG_DIR)"},
		{name: "sandboxed, a moved temp folder (#287)", settings: ok, env: sandboxed("/x" + own), err: moved},
		{name: "sandboxed, another user's temp folder (#287)", settings: ok, env: sandboxed(own + "0"), err: moved},
		{name: "sandboxed, a folder inside its own (#287)", settings: ok, env: sandboxed(own + "/x"), err: moved},
		{name: "sandboxed, its own folder with a trailing slash (#287)", settings: ok, env: sandboxed(own + "/"), err: moved},
		{name: "sandboxed, the folder above its own (#287)", settings: ok, env: sandboxed("/tmp"), err: moved},
		{name: "not sandboxed, the sandbox's own temp folder (#287)", settings: ok, env: map[string]string{"CLAUDE_CODE_TMPDIR": own}, err: plain},
		{name: "not sandboxed, its /private form (#287)", settings: ok, env: map[string]string{"CLAUDE_CODE_TMPDIR": "/private" + own}, err: plain},
		{name: "not sandboxed, another folder (#287)", settings: ok, env: map[string]string{"CLAUDE_CODE_TMPDIR": "/x"}, err: plain},
		{name: "SANDBOX_RUNTIME isn't 1 (#287)", settings: ok, env: map[string]string{"CLAUDE_CODE_TMPDIR": own, "SANDBOX_RUNTIME": "0"}, err: plain},
		{name: "sandboxed, its own temp folder, and the profile sets it too (#287)", settings: `{"env":{"CLAUDE_CODE_TMPDIR":"/tmp"}}`, env: sandboxed(own), err: "env.CLAUDE_CODE_TMPDIR"},
		{name: "sandboxed, its own temp folder, and the sandbox's status isn't ok (#287)", settings: ok, env: sandboxed(own), sandbox: "check.sandbox=WARN x", err: "the sandbox is not ok"},
		{name: "a profile with a WebFetch rule", settings: `{"permissions":{"allow":["WebFetch(domain:x.org)"]}}`, err: "WebFetch(domain:x.org)"},
		{name: "a profile with a bare WebFetch rule", settings: `{"permissions":{"allow":["WebFetch"]}}`, err: "WebFetch"},
		{name: "a profile with no settings", err: "can't be read"},
		{name: "a profile that isn't JSON", settings: `{`, err: "isn't"},
		{name: "a profile that is null", settings: `null`, err: "isn't"},
		{name: "a profile with an allow list of another type", settings: `{"permissions":{"allow":"x"}}`, err: "isn't"},
		{name: "a profile whose sandbox is off (#285)", settings: ok, sandbox: "check.sandbox=WARN sandbox.enabled is not true (x)", err: "the sandbox is not ok: sandbox.enabled is not true"},
		{name: "a profile whose sandbox status fails (#285)", settings: ok, sandbox: "fail", err: "the sandbox status can't be read"},
		{name: "a profile whose sandbox status prints nothing (#285)", settings: ok, sandbox: "\n", err: "the sandbox is not ok"},
		{name: "a profile whose sandbox status says more than ok (#285)", settings: ok, sandbox: "check.sandbox=ok\ncheck.sandbox=WARN x", err: "the sandbox is not ok"},
		{name: "the personal folder needs no sandbox (#285)", personal: true, sandbox: "check.sandbox=WARN off", out: "HOME/.claude (personal)"},
		{name: "a relative CLAUDE_CONFIG_DIR", settings: ok, env: map[string]string{"CLAUDE_CONFIG_DIR": "x"}, err: "absolute"},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newSetup(t)
			home, prof := t.TempDir(), t.TempDir()
			dir := prof
			if c.personal {
				dir = filepath.Join(home, ".claude")
				if err := os.Mkdir(dir, 0o700); err != nil {
					t.Fatal(err)
				}
			} else {
				s.env["CLAUDE_CONFIG_DIR"] = prof
			}
			s.env["HOME"] = home
			sub := strings.NewReplacer("HOME", home, "PROFILE", prof)
			for k, v := range c.env {
				s.env[k] = sub.Replace(v)
			}
			if c.settings != "" {
				write(t, filepath.Join(dir, "settings.json"), c.settings)
			}
			line := sandboxStatus(s.clone)
			s.run.out[line] = "check.sandbox=ok\n"
			if c.sandbox == "fail" {
				s.run.fail[line] = true
			} else if c.sandbox != "" {
				s.run.out[line] = c.sandbox + "\n"
			}
			code, stdout, stderr := s.run1(t)
			if c.personal && slices.Contains(s.run.calls, line) {
				t.Fatalf("the personal folder's sandbox was asked for")
			}
			if c.err != "" {
				if code != NotReady || !strings.HasPrefix(stderr, "preflight: not ready: ") || !strings.Contains(stderr, c.err) {
					t.Fatalf("exit %d stderr %q, want not ready with %q", code, stderr, c.err)
				}
				return
			}
			if want := "preflight: ready\npreflight: config folder " + sub.Replace(c.out) + "\n"; code != Ready || stdout != want {
				t.Fatalf("exit %d stdout %q stderr %q, want %q", code, stdout, stderr, want)
			}
		})
	}
}

// sandboxStatus is the command line of the sandbox status check (#285).
func sandboxStatus(clone string) string {
	return "env -u CLAUDE_SETTINGS_FILE " + filepath.Join(clone, "scripts", "claude-sandbox.sh") + " status"
}

// The status is the clone's own script, run for real, on the config folder in use:
// CLAUDE_SETTINGS_FILE, which points it at another file, doesn't reach it (#285).
func TestSandboxStatusRuns(t *testing.T) {
	s := newSetup(t)
	if err := os.Mkdir(filepath.Join(s.clone, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(s.clone, "scripts", "claude-sandbox.sh")
	write(t, p, "#!/bin/sh\n[ \"$1\" = status ] && [ -z \"${CLAUDE_SETTINGS_FILE+x}\" ] && echo check.sandbox=ok || echo 'check.sandbox=WARN seam'\n")
	if err := os.Chmod(p, 0o700); err != nil { //nolint:gosec // G302: a script the test runs
		t.Fatal(err)
	}
	t.Setenv("CLAUDE_SETTINGS_FILE", "/elsewhere.json")
	s.env["HOME"], s.env["CLAUDE_CONFIG_DIR"] = t.TempDir(), t.TempDir()
	write(t, filepath.Join(s.env["CLAUDE_CONFIG_DIR"], "settings.json"), `{}`)
	s.writeConfig(t)
	r := &envRunner{fake: s.run}
	if err := Check(context.Background(), Opts{Clone: s.clone, Own: s.own, Commit: s.commit, Env: s.env, Runner: r}); err != nil {
		t.Fatalf("got %v, want ready", err)
	}
	if r.ran != 1 {
		t.Fatalf("the sandbox status ran %d times, want 1", r.ran)
	}
}

// envRunner runs env commands for real and gives the rest to the fake.
type envRunner struct {
	fake *fakeRunner
	ran  int
}

func (e *envRunner) Output(ctx context.Context, dir, name string, args ...string) (string, error) {
	if name == "env" {
		e.ran++
		return Exec{}.Output(ctx, dir, name, args...)
	}
	return e.fake.Output(ctx, dir, name, args...)
}
