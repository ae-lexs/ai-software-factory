package runattempt

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

// sandboxFx is newFx plus what --sandbox reviewer reads: the notes repo and
// the scratch root in the config file, the two temp folders, and a user
// settings file that must not change (A8).
func sandboxFx(t *testing.T) (*fx, Opts) {
	t.Helper()
	f := newFx(t)
	notes, scratch := filepath.Join(f.dir, "notes"), filepath.Join(f.dir, "scratch")
	userTemp, claudeTemp := filepath.Join(f.dir, "usertemp"), filepath.Join(f.dir, "claude-501")
	for _, d := range []string{notes, scratch, userTemp, claudeTemp} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	write(t, f.cfg, fmt.Sprintf(f.identity()+"FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_NOTES_REPO=%q\nFACTORY_SCRATCH_ROOT=%q\n", f.deny, notes, scratch), 0o600)
	userSettings(t, f, `"permissions":{"allow":["Bash(ls)"]}`)
	return f, Opts{Clone: f.clone, Env: f.env, Claude: f.claude, UserTemp: userTemp, ClaudeTemp: claudeTemp,
		NewID: func() (string, error) { return fixedID, nil }}
}

func resolved(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestSandboxReviewer(t *testing.T) {
	f, o := sandboxFx(t)
	settings := filepath.Join(f.dir, ".claude", "settings.json")
	before := readFile(t, settings)
	overlayBefore := readFile(t, f.overlay)
	code, errs := f.runOpts(t, o, append(f.args(), "--sandbox", "reviewer")...)
	if code != OK {
		t.Fatalf("exit %d, want 0; stderr %q", code, errs)
	}
	// A8: the user settings are byte-identical; the stage overlay is untouched.
	if got := readFile(t, settings); got != before {
		t.Errorf("user settings changed:\n%s", got)
	}
	if got := readFile(t, f.overlay); got != overlayBefore {
		t.Errorf("the --overlay file changed:\n%s", got)
	}
	// The child is given the merged overlay in OUT, not the stage overlay.
	args := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "args"))), "\n")
	merged := filepath.Join(f.out, "overlay.json")
	if i := slices.Index(args, "--settings"); i < 0 || i+1 >= len(args) || args[i+1] != merged {
		t.Fatalf("child args %q: --settings is not %s", args, merged)
	}
	if fi, err := os.Stat(merged); err != nil || fi.Mode().Perm() != 0o600 {
		t.Errorf("merged overlay mode: %v %v, want 0600", fi, err)
	}
	var m struct {
		Permissions json.RawMessage `json:"permissions"`
		Sandbox     struct {
			Enabled    bool `json:"enabled"`
			Filesystem struct {
				DenyRead   []string `json:"denyRead"`
				AllowWrite []string `json:"allowWrite"`
				DenyWrite  []string `json:"denyWrite"`
			} `json:"filesystem"`
		} `json:"sandbox"`
	}
	if err := json.Unmarshal([]byte(readFile(t, merged)), &m); err != nil {
		t.Fatal(err)
	}
	var perms bytes.Buffer
	if err := json.Compact(&perms, m.Permissions); err != nil || perms.String() != `{"allow":["Read","Grep"],"defaultMode":"dontAsk"}` {
		t.Errorf("permissions not carried over: %s (%v)", m.Permissions, err)
	}
	if !m.Sandbox.Enabled {
		t.Error("sandbox not enabled")
	}
	scratch := filepath.Join(resolved(t, f.out), "scratch")
	wantDeny := []string{resolved(t, filepath.Join(f.dir, "notes")), resolved(t, filepath.Join(f.dir, "scratch")), resolved(t, f.clone)}
	for _, p := range wantDeny {
		if !slices.Contains(m.Sandbox.Filesystem.DenyRead, p) || !slices.Contains(m.Sandbox.Filesystem.DenyWrite, p) {
			t.Errorf("%s is not in denyRead and denyWrite: %+v", p, m.Sandbox.Filesystem)
		}
	}
	for _, p := range []string{resolved(t, f.workdir), scratch} {
		if !slices.Contains(m.Sandbox.Filesystem.AllowWrite, p) {
			t.Errorf("%s is not in allowWrite %q", p, m.Sandbox.Filesystem.AllowWrite)
		}
	}
	// D4: TMPDIR is the child's own scratch/tmp, made by the launcher.
	env := readFile(t, filepath.Join(f.childLog, "env"))
	if !strings.Contains(env, "TMPDIR="+filepath.Join(f.out, "scratch", "tmp")+"\n") {
		t.Errorf("child TMPDIR is not OUT/scratch/tmp:\n%s", env)
	}
	if fi, err := os.Stat(filepath.Join(f.out, "scratch", "tmp")); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Errorf("OUT/scratch/tmp: %v %v, want a 0700 folder", fi, err)
	}
}

// Without --sandbox nothing changes but two hooks: the SessionStart canary
// (#192 review 1 F2) and the copy of the user's deletion guard (#212). The
// child's settings are the stage overlay, every key as it was, plus those; no
// sandbox block, no scratch.
func TestNoSandboxUnchanged(t *testing.T) {
	f, o := sandboxFx(t)
	if code, errs := f.runOpts(t, o, f.args()...); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	merged := filepath.Join(f.out, "overlay.json")
	if !strings.Contains(readFile(t, filepath.Join(f.childLog, "args")), "--settings\n"+merged+"\n") {
		t.Fatal("without --sandbox the child did not get OUT/overlay.json")
	}
	var got, want map[string]any
	if err := json.Unmarshal([]byte(readFile(t, merged)), &got); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(readFile(t, f.overlay)), &want); err != nil {
		t.Fatal(err)
	}
	hooks, _ := got["hooks"].(map[string]any)
	ss, _ := hooks["SessionStart"].([]any)
	if len(ss) == 0 {
		t.Fatalf("no SessionStart canary in %v", got)
	}
	if hooks["SessionStart"] = ss[:len(ss)-1]; len(ss) == 1 {
		delete(hooks, "SessionStart")
	}
	guard := []any{map[string]any{"matcher": "Bash", "hooks": []any{
		map[string]any{"type": "command", "command": guardPath(f), "timeout": 60.0},
	}}}
	if !reflect.DeepEqual(hooks["PreToolUse"], guard) {
		t.Errorf("PreToolUse = %v, want only the guard's copy %v", hooks["PreToolUse"], guard)
	}
	if delete(hooks, "PreToolUse"); len(hooks) == 0 {
		delete(got, "hooks")
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("without --sandbox the settings are not the stage overlay plus the canary and the guard:\n got %v\nwant %v", got, want)
	}
	if _, err := os.Lstat(filepath.Join(f.out, "scratch")); err == nil {
		t.Error("OUT/scratch written without --sandbox")
	}
}

// Each refusal of --sandbox: its exit code, a message naming the cause, and
// no child, no snapshot (fail-closed rows, factory#101 convention).
func TestSandboxRefusals(t *testing.T) {
	for _, c := range []struct {
		name string
		mod  func(t *testing.T, f *fx, o *Opts) []string
		code int
		want string
	}{
		{"unknown role", func(_ *testing.T, f *fx, _ *Opts) []string { return append(f.args(), "--sandbox", "builder") },
			NotReady, `unknown role "builder"`},
		{"empty role", func(_ *testing.T, f *fx, _ *Opts) []string { return append(f.args(), "--sandbox", "") }, Usage, "usage"},
		{"role missing", func(_ *testing.T, f *fx, _ *Opts) []string { return append(f.args(), "--sandbox") }, Usage, "usage"},
		{"sandbox twice", func(_ *testing.T, f *fx, _ *Opts) []string {
			return append(f.args(), "--sandbox", "reviewer", "--sandbox", "reviewer")
		}, Usage, "usage"},
		{"overlay has its own sandbox", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, f.overlay, `{"permissions":{"allow":["Read"]},"sandbox":{"enabled":false}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "has its own sandbox block"},
		{"notes repo only in the environment", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, f.cfg, fmt.Sprintf(f.identity()+"FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_SCRATCH_ROOT=%q\n", f.deny, filepath.Join(f.dir, "scratch")), 0o600)
			f.env["FACTORY_NOTES_REPO"] = filepath.Join(f.dir, "notes")
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "FACTORY_NOTES_REPO) is not set"},
		{"scratch root only in the environment", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, f.cfg, fmt.Sprintf(f.identity()+"FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_NOTES_REPO=%q\n", f.deny, filepath.Join(f.dir, "notes")), 0o600)
			f.env["FACTORY_SCRATCH_ROOT"] = filepath.Join(f.dir, "scratch")
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "FACTORY_SCRATCH_ROOT) is not set"},
		{"out under the scratch root", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			out := filepath.Join(f.dir, "scratch", "run")
			if err := os.MkdirAll(out, 0o750); err != nil {
				t.Fatal(err)
			}
			f.out = out
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "overlaps the denied root"},
		{"workdir under the notes repo", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			wd := filepath.Join(f.dir, "notes", "wd")
			if err := os.MkdirAll(wd, 0o750); err != nil {
				t.Fatal(err)
			}
			f.workdir = wd
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "overlaps the denied root"},
		// Attempt 2, review 1 F2: OUT holds the child's --settings file and
		// its FACTORY_HOME, and the working folder is always writable.
		{"out is the workdir", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			f.out = f.workdir
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "overlaps the working folder"},
		{"out inside the workdir", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			f.out = filepath.Join(f.workdir, "run")
			if err := os.MkdirAll(f.out, 0o750); err != nil {
				t.Fatal(err)
			}
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "overlaps the working folder"},
		{"workdir inside out", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			f.workdir = filepath.Join(f.out, "wd")
			if err := os.MkdirAll(f.workdir, 0o750); err != nil {
				t.Fatal(err)
			}
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "overlaps the working folder"},
		{"overlay sandbox null", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, f.overlay, `{"permissions":{"allow":["Read"]},"sandbox":null}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "has its own sandbox block"},
		// Attempt 2, review 1 F1: what Claude Code adds to the sandbox's
		// write scope from the permissions.
		{"overlay additionalDirectories", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, f.overlay, `{"permissions":{"allow":["Read"],"additionalDirectories":["/elsewhere"]}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "additionalDirectories"},
		{"overlay Edit rule outside the workdir", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, f.overlay, `{"permissions":{"allow":["Read","Edit(//elsewhere/**)"]}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "outside the working folder"},
		{"overlay Write rule with ..", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			wd := resolved(t, f.workdir)
			write(t, f.overlay, `{"permissions":{"allow":["Read","Write(/`+wd+`/../x/**)"]}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "outside the working folder"},
		// Attempt 2, review 1 F3: --setting-sources user merges the user's
		// sandbox and permission lists into the child.
		{"user settings with a sandbox block", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"sandbox":{"excludedCommands":["docker *"]}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "user settings"},
		{"user settings with additionalDirectories", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"permissions":{"additionalDirectories":["/x"]}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "user settings"},
		{"user settings with an Edit rule", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"permissions":{"allow":["Edit(/x/**)"]}}`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "user settings"},
		{"user settings unreadable JSON", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{`, 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, NotReady, "user settings"},
		{"out already holds scratch", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			if err := os.MkdirAll(filepath.Join(f.out, "scratch"), 0o750); err != nil {
				t.Fatal(err)
			}
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "already holds scratch"},
		{"out already holds overlay.json", func(t *testing.T, f *fx, _ *Opts) []string {
			t.Helper()
			write(t, filepath.Join(f.out, "overlay.json"), "{}", 0o600)
			return append(f.args(), "--sandbox", "reviewer")
		}, Usage, "already holds overlay.json"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o := sandboxFx(t)
			args := c.mod(t, f, &o)
			code, errs := f.runOpts(t, o, args...)
			if code != c.code {
				t.Fatalf("exit %d, want %d; stderr %q", code, c.code, errs)
			}
			if !strings.Contains(errs, c.want) {
				t.Errorf("stderr %q does not name %q", errs, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
			if _, err := os.Lstat(filepath.Join(f.out, "snapshot")); err == nil {
				t.Error("a snapshot was made")
			}
		})
	}
}

// Attempt 2: an Edit rule inside the working folder (#140's out/ allow), no
// user settings at all (the deletion guard is then the overlay's, #212), and a
// Claude Code temp folder that doesn't exist yet are all accepted.
func TestSandboxAccepts(t *testing.T) {
	f, o := sandboxFx(t)
	wd := resolved(t, f.workdir)
	write(t, f.overlay, `{"permissions":{"allow":["Read","Edit(/`+wd+`/**)","Write"]},"hooks":{"PreToolUse":[`+hookGroup("Bash", guardPath(f))+`]}}`, 0o600)
	if err := os.Remove(filepath.Join(f.dir, ".claude", "settings.json")); err != nil {
		t.Fatal(err)
	}
	o.ClaudeTemp = filepath.Join(f.dir, "not-yet")
	if code, errs := f.runOpts(t, o, append(f.args(), "--sandbox", "reviewer")...); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
}

// --sandbox with the clock flags (#51 rebased on #138): the child gets one
// overlay, OUT/overlay.json, holding the stage overlay's keys, the sandbox
// block and the clock hook; TMPDIR is OUT/scratch/tmp.
func TestSandboxWithClock(t *testing.T) {
	f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
	// The temp folders of a sandbox fixture; the roots in this one's config.
	_, so := sandboxFx(t)
	notes, scratch := filepath.Join(f.dir, "notes"), filepath.Join(f.dir, "scratch")
	for _, d := range []string{notes, scratch} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	write(t, f.cfg, fmt.Sprintf(f.identity()+"FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_NOTES_REPO=%q\nFACTORY_SCRATCH_ROOT=%q\n", f.deny, notes, scratch), 0o600)
	o.UserTemp, o.ClaudeTemp = so.UserTemp, so.ClaudeTemp
	code, errs := f.runOpts(t, o, append(clockArgs(f, m), "--sandbox", "reviewer")...)
	if code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	merged := filepath.Join(f.out, "overlay.json")
	args := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "args"))), "\n")
	if i := slices.Index(args, "--settings"); i < 0 || i+1 >= len(args) || args[i+1] != merged {
		t.Fatalf("child args %q: --settings is not %s", args, merged)
	}
	var ov struct {
		Permissions json.RawMessage `json:"permissions"`
		Sandbox     struct {
			Enabled bool `json:"enabled"`
		} `json:"sandbox"`
		Hooks struct {
			PreToolUse []struct {
				Hooks []struct{ Command string } `json:"hooks"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(readFile(t, merged)), &ov); err != nil {
		t.Fatal(err)
	}
	if !ov.Sandbox.Enabled {
		t.Error("sandbox block missing from the overlay")
	}
	if p := ov.Hooks.PreToolUse; len(p) != 2 || len(p[0].Hooks) != 1 || len(p[1].Hooks) != 1 ||
		!strings.Contains(p[0].Hooks[0].Command, "/snapshot/bin/clock-hook") || p[1].Hooks[0].Command != guardPath(f) {
		t.Errorf("want the clock hook and the guard's copy: %+v", ov.Hooks)
	}
	var perms bytes.Buffer
	if err := json.Compact(&perms, ov.Permissions); err != nil || !strings.Contains(perms.String(), `"allow"`) {
		t.Errorf("permissions not carried over: %s (%v)", ov.Permissions, err)
	}
	if !strings.Contains(readFile(t, filepath.Join(f.childLog, "env")), "TMPDIR="+filepath.Join(f.out, "scratch", "tmp")+"\n") {
		t.Error("child TMPDIR is not OUT/scratch/tmp")
	}
	// #192: the sandboxed shell prefix can write only OUT/scratch, so its
	// record folder is there.
	recDir := filepath.Join(f.out, "scratch", "sessions")
	if want := "CLAUDE_CODE_SHELL_PREFIX=" + filepath.Join(f.out, "snapshot", "bin", "shell-prefix") + "\n"; !strings.Contains(readFile(t, filepath.Join(f.childLog, "env")), want) {
		t.Errorf("child env has no %q", want)
	}
	if fi, err := os.Lstat(recDir); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Errorf("record folder %s: %v %v, want a 0700 folder", recDir, fi, err)
	}
	if len(rec.rows) != 2 {
		t.Errorf("rows = %q", rec.rows)
	}
}

// The clock flags still come all together or not at all with --sandbox.
func TestSandboxWithPartialClockFlags(t *testing.T) {
	f, o := sandboxFx(t)
	for _, extra := range [][]string{
		{"--stage", "execute"},
		{"--stage", "execute", "--run-started", "2026-12-12T09:59:00Z"},
		{"--manifest", filepath.Join(f.dir, "m.md")},
	} {
		args := append(append(f.args(), "--sandbox", "reviewer"), extra...)
		if code, errs := f.runOpts(t, o, args...); code != Usage {
			t.Errorf("%q: exit %d, want %d; stderr %q", extra, code, Usage, errs)
		}
		if f.childRan() {
			t.Fatalf("%q: the child ran", extra)
		}
	}
}
