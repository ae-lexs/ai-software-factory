package runattempt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// ghStub answers as gh does: the account is a token's when the environment has
// one, else the login of the config folder GH_CONFIG_DIR names, else the
// machine's own login, a person's. It adds each call to gh.log beside itself.
const ghStub = `#!/bin/sh
echo "dir=${GH_CONFIG_DIR-unset} pwd=$(pwd -P) prefix=${CLAUDE_CODE_SHELL_PREFIX-unset} args=$*" >>"${0%/*}/gh.log"
[ -n "${GH_TOKEN:-}" ] && { echo "$GH_TOKEN"; exit 0; }
[ -n "${GH_CONFIG_DIR:-}" ] || { echo person; exit 0; }
[ -f "$GH_CONFIG_DIR/login" ] || { echo "To get started with GitHub CLI, please run:  gh auth login" >&2; exit 4; }
cat "$GH_CONFIG_DIR/login"
`

// factory#296: a child's gh is the agent account's, from the local config,
// whatever the caller's GH_CONFIG_DIR is, and with none.
func TestChildGetsTheAgentsGHConfig(t *testing.T) {
	for _, caller := range []string{"", "/person/gh"} {
		t.Run("caller "+caller, func(t *testing.T) {
			f := newFx(t)
			if caller != "" {
				f.env["GH_CONFIG_DIR"] = caller
			}
			f.env["GH_TOKEN"], f.env["FACTORY_AGENT_GH_CONFIG_DIR"] = "person", caller
			f.stub(t, `gh api user --jq .login > "$log/login" || exit 7
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","num_turns":1}' "$sid"`)
			if code, _, errs := f.run(t); code != OK {
				t.Fatalf("exit %d; %s", code, errs)
			}
			if got := childEnvOf(t, f)["GH_CONFIG_DIR"]; got != f.ghDir {
				t.Errorf("the child's GH_CONFIG_DIR is %q, want %q", got, f.ghDir)
			}
			if got := strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "login"))); got != agentName {
				t.Errorf("the child's gh is %q, want %q", got, agentName)
			}
			// The check asked first, as the child would: the same folder,
			// working directory and shell prefix.
			first, _, _ := strings.Cut(readFile(t, filepath.Join(f.dir, "bin", "gh.log")), "\n")
			for _, w := range []string{"dir=" + f.ghDir + " ", "pwd=" + resolved(t, f.workdir) + " ", "prefix=" + filepath.Join(f.out, "snapshot", "bin", prefixName), "args=api user --jq .login"} {
				if !strings.Contains(first, w) {
					t.Errorf("the check's call %q lacks %q", first, w)
				}
			}
			if log := readFile(t, filepath.Join(f.out, "prelaunch.log")); !strings.Contains(log, "gh account: "+agentName) {
				t.Errorf("the pre-launch log doesn't name the account:\n%s", log)
			}
		})
	}
}

// A child whose gh would be anyone else is never launched: exit 3 naming the
// account it got and the one it wants, no launch row, the prompt as it was.
func TestAnotherGHAccountRefuses(t *testing.T) {
	login := func(s string) func(*testing.T, *fx) {
		return func(t *testing.T, f *fx) { t.Helper(); write(t, filepath.Join(f.ghDir, "login"), s, 0o600) }
	}
	settingsEnv := func(env string) func(*testing.T, *fx) {
		return func(t *testing.T, f *fx) {
			t.Helper()
			p := filepath.Join(f.dir, ".claude", "settings.json")
			write(t, p, strings.Replace(readFile(t, p), "{", `{"env":`+env+`,`, 1), 0o600)
		}
	}
	for _, c := range []struct {
		name  string
		setup func(*testing.T, *fx)
		want  []string
	}{
		{"the folder is a person's", login("person\n"), []string{`"person"`, agentName}},
		{"nobody is logged in", func(t *testing.T, f *fx) {
			t.Helper()
			if err := os.Remove(filepath.Join(f.ghDir, "login")); err != nil {
				t.Fatal(err)
			}
		}, []string{"exit 4", "gh auth login", agentName}},
		{"gh prints nothing", login(""), []string{`""`, agentName}},
		{"gh prints more than the login", login(agentName + "\nperson\n"), []string{"person", agentName}},
		{"no gh on the child's PATH", func(_ *testing.T, f *fx) { f.env["PATH"] = "/usr/bin:/bin" }, []string{"exit 127", agentName}},
		{"the user settings' env has another folder", settingsEnv(`{"GH_CONFIG_DIR":""}`), []string{`"person"`, agentName}},
		{"the user settings' env has a token", settingsEnv(`{"GH_TOKEN":"token-owner"}`), []string{`"token-owner"`, agentName}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
			c.setup(t, f)
			code, errs := f.runOpts(t, o, clockArgs(f, m)...)
			if code != NotReady {
				t.Errorf("exit %d, want %d; stderr %q", code, NotReady, errs)
			}
			for _, w := range append(c.want, "gh account") {
				if !strings.Contains(errs, w) {
					t.Errorf("stderr %q does not name %q", errs, w)
				}
			}
			if f.childRan() {
				t.Error("the child ran")
			}
			if len(rec.rows) != 0 {
				t.Errorf("rows = %q, want none: a refused launch is not an attempt", rec.rows)
			}
			if readFile(t, f.prompt) != promptTmpl {
				t.Error("the prompt changed")
			}
		})
	}
}

// Review 1 F3: a resumed child and a sandboxed reviewer get the same folder and
// the same check as a fresh one.
func TestEveryKindOfChildIsChecked(t *testing.T) {
	for name, extra := range map[string][]string{"resumed": {"--resume", givenID}, "sandboxed": {"--sandbox", "reviewer"}} {
		t.Run(name, func(t *testing.T) {
			f, o := sandboxFx(t)
			if code, errs := f.runOpts(t, o, append(f.args(), extra...)...); code != OK {
				t.Fatalf("exit %d; %s", code, errs)
			}
			if got := childEnvOf(t, f)["GH_CONFIG_DIR"]; got != f.ghDir {
				t.Errorf("the child's GH_CONFIG_DIR is %q, want %q", got, f.ghDir)
			}
			f, o = sandboxFx(t)
			write(t, filepath.Join(f.ghDir, "login"), "person\n", 0o600)
			code, errs := f.runOpts(t, o, append(f.args(), extra...)...)
			if code != NotReady || !strings.Contains(errs, `"person"`) || f.childRan() {
				t.Errorf("exit %d, child ran %v, stderr %q; want %d naming person", code, f.childRan(), errs, NotReady)
			}
		})
	}
}

// A gh that gives no answer ends at the network limit, and launches nothing.
func TestAGHThatHangsRefuses(t *testing.T) {
	f := newFx(t)
	f.env["FACTORY_NET_TIMEOUT"] = "1"
	write(t, filepath.Join(f.dir, "bin", "gh"), "#!/bin/sh\nsleep 20\n", 0o700)
	start := time.Now()
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, "no answer in 1s") || f.childRan() {
		t.Errorf("exit %d, child ran %v, stderr %q; want %d at the limit", code, f.childRan(), errs, NotReady)
	}
	if d := time.Since(start); d > 15*time.Second {
		t.Errorf("it took %s", d)
	}
}

// Claude Code ignores a user settings file it finds invalid, env included, so
// a settings env that names the agent's account can't stand in for the
// config's folder.
func TestTheSettingsEnvDoesNotHideAnotherAccount(t *testing.T) {
	f := newFx(t)
	write(t, filepath.Join(f.ghDir, "login"), "person\n", 0o600)
	p := filepath.Join(f.dir, ".claude", "settings.json")
	write(t, p, strings.Replace(readFile(t, p), "{", `{"env":{"GH_TOKEN":"`+agentName+`"},`, 1), 0o600)
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, `"person"`) || f.childRan() {
		t.Errorf("exit %d, child ran %v, stderr %q; want %d naming person", code, f.childRan(), errs, NotReady)
	}
}

// The folder comes from the config file alone; with none that can be used,
// nothing is launched, and the caller's environment never fills it in.
func TestNoAgentGHConfigRefuses(t *testing.T) {
	for _, c := range []struct{ name, line string }{
		{"unset", ""},
		{"empty", "FACTORY_AGENT_GH_CONFIG_DIR=\"\"\n"},
		{"relative", "FACTORY_AGENT_GH_CONFIG_DIR=\"gh-agent\"\n"},
		{"missing", "FACTORY_AGENT_GH_CONFIG_DIR=\"/factory-no-such-folder\"\n"},
		{"a file", "FACTORY_AGENT_GH_CONFIG_DIR=\"FILE\"\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			f.env["GH_CONFIG_DIR"], f.env["FACTORY_AGENT_GH_CONFIG_DIR"] = f.ghDir, f.ghDir
			write(t, f.cfg, fmt.Sprintf("FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\n%s%s", f.deny, identityCfg, strings.Replace(c.line, "FILE", f.deny, 1)), 0o600)
			code, _, errs := f.run(t)
			if code != NotReady || !strings.Contains(errs, "FACTORY_AGENT_GH_CONFIG_DIR") {
				t.Errorf("exit %d, stderr %q; want %d naming the key", code, errs, NotReady)
			}
			if f.childRan() || readFile(t, f.prompt) != promptTmpl {
				t.Error("the child ran, or the prompt changed")
			}
		})
	}
}
