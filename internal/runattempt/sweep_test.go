package runattempt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// bashLine is a stub line that runs cmd as Claude Code runs a Bash command
// (factory#192 probe, 2026-12-14): in a new session, through
// CLAUDE_CODE_SHELL_PREFIX when it is set (the prefix string is shell-parsed,
// the command its one argument). Perl's POSIX::setsid stands in for Claude
// Code's detached spawn; the go image has no setsid(1).
func bashLine(cmd string) string {
	return `perl -MPOSIX -e 'defined POSIX::setsid() or die "setsid: $!"; exec @ARGV or die "exec: $!"' sh -c "${CLAUDE_CODE_SHELL_PREFIX:-sh -c}"' "$0"' '` + cmd + `'`
}

// testPrefix is the test binary, which TestMain runs as `factory shell-prefix`.
func testPrefix(t *testing.T) string {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// bgStub is a child whose Bash backgrounds a sleep in its own session, writes
// the sleep's pid to the returned file, prints its result, then runs tail.
func bgStub(t *testing.T, f *fx, tail string) string {
	t.Helper()
	gpid := filepath.Join(f.dir, "bash-bg.pid")
	f.stub(t, bashLine(`sleep 30 >/dev/null 2>&1 </dev/null & `+pidTo(gpid))+`
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"
`+tail)
	return gpid
}

// bgPid reads the backgrounded sleep's pid, and stops it after the test.
func bgPid(t *testing.T, p string) int {
	t.Helper()
	pid, err := strconv.Atoi(strings.TrimSpace(readFile(t, p)))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

// pidTo is shell that writes $! to p whole: to a temporary name, then renamed,
// so a reader that sees p sees the whole pid.
func pidTo(p string) string { return `echo $! > ` + p + `.tmp && mv ` + p + `.tmp ` + p }

// waitFile waits for p to exist, the stub's readiness signal: a process
// started before p was written is running when p appears. It gives up after
// 30 s, long past any normal start, so a stub that never gets there fails the
// test rather than hanging it.
func waitFile(p string) bool {
	for end := time.Now().Add(30 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		if _, err := os.Stat(p); err == nil {
			return true
		}
	}
	return false
}

// firedTimer is a hard-deadline timer the test fires on an event, not at a
// wall-clock time (#192 attempt 3): the watchdog acts only once the stub
// has written its pid file, however long the stub took to start.
type firedTimer struct {
	ready string
	at    chan time.Time // when the deadline fired
}

// afterReady is a firedTimer for Opts.HardAfter that fires once ready exists.
func afterReady(ready string) *firedTimer {
	return &firedTimer{ready: ready, at: make(chan time.Time, 1)}
}

func (ft *firedTimer) after(time.Duration) <-chan time.Time {
	c := make(chan time.Time, 1)
	go func() {
		waitFile(ft.ready)
		now := time.Now()
		ft.at <- now
		c <- now
	}()
	return c
}

// firedAt is when the deadline fired; a deadline that never fired fails t.
func (ft *firedTimer) firedAt(t *testing.T) time.Time {
	t.Helper()
	select {
	case at := <-ft.at:
		return at
	default:
		t.Fatal("the hard deadline never fired")
		return time.Time{}
	}
}

// gone polls briefly for pid to exit: kill(2) returns before the target has
// died. A zombie counts as gone (alive, #191); a process still running after
// two seconds does not.
func gone(pid int) bool {
	for end := time.Now().Add(2 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if !alive(pid) {
			return true
		}
	}
	return !alive(pid)
}

// #192 D: at the hard deadline, a process the child's Bash backgrounded in a
// session of its own is stopped too, not only the child's process group.
func TestWatchdogKillsBashSession(t *testing.T) {
	f, o, _, m := clockFx(t, 1, 240, 1, 100*time.Millisecond)
	o.Now = time.Now
	o.PrefixBin = testPrefix(t)
	write(t, m, "| "+time.Now().UTC().Format(time.RFC3339)+" | execute | Claimed by session `coord`. |\n", 0o600)
	gp := bgStub(t, f, "sleep 30")
	// The deadline fires once the backgrounded sleep is running (its pid
	// file is written after the prefix recorded its session), not 200 ms
	// after launch: a slow stub start was killed before it got there.
	ft := afterReady(gp)
	o.HardAfter = ft.after
	args := append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", time.Now().UTC().Add(-time.Minute).Format(time.RFC3339))
	code, errs := f.runOpts(t, o, args...)
	if code != Refused || !strings.Contains(errs, "killed") {
		t.Fatalf("exit %d, want 1 killed; stderr %q", code, errs)
	}
	ft.firedAt(t)
	if pid := bgPid(t, gp); !gone(pid) {
		t.Errorf("the Bash command's backgrounded sleep %d outlived the hard-limit kill (state %q)", pid, procState(pid))
	}
}

// #192 D: at the end of an attempt (the child exits on its own), with the
// clock and without it, a process the child's Bash backgrounded is stopped.
func TestLeftoverBashSessionStopped(t *testing.T) {
	t.Run("clock", func(t *testing.T) {
		f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
		o.PrefixBin = testPrefix(t)
		gp := bgStub(t, f, "")
		if code, errs := f.runOpts(t, o, clockArgs(f, m)...); code != OK {
			t.Fatalf("exit %d: %s", code, errs)
		}
		if pid := bgPid(t, gp); !gone(pid) {
			t.Errorf("the backgrounded sleep %d outlived the attempt (state %q)", pid, procState(pid))
		}
		if len(rec.rows) != 2 || !strings.HasSuffix(rec.rows[1], "outcome=exit:0") {
			t.Errorf("rows = %q", rec.rows)
		}
	})
	t.Run("no clock", func(t *testing.T) {
		f := newFx(t)
		gp := bgStub(t, f, "")
		o := Opts{Clone: f.clone, Env: f.env, NewID: func() (string, error) { return fixedID, nil }, PrefixBin: testPrefix(t)}
		if code, errs := f.runOpts(t, o, f.args()...); code != OK {
			t.Fatalf("exit %d: %s", code, errs)
		}
		if pid := bgPid(t, gp); !gone(pid) {
			t.Errorf("the backgrounded sleep %d outlived the attempt (state %q)", pid, procState(pid))
		}
	})
}

// The child's environment names the shell prefix: the snapshot's own
// bin/factory, recording into OUT/sessions, a fresh 0700 folder.
func TestShellPrefixEnv(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	recDir := filepath.Join(f.out, "sessions")
	want := "'" + filepath.Join(f.out, "snapshot", "bin", "factory") + "' shell-prefix --record '" + recDir + "'"
	if got := childEnvOf(t, f)["CLAUDE_CODE_SHELL_PREFIX"]; got != want {
		t.Errorf("CLAUDE_CODE_SHELL_PREFIX = %q, want %q", got, want)
	}
	if fi, err := os.Lstat(recDir); err != nil || !fi.IsDir() || fi.Mode().Perm() != 0o700 {
		t.Errorf("record folder %s: %v %v, want a 0700 folder", recDir, fi, err)
	}
	// An OUT that already holds sessions is refused before the child.
	g := newFx(t)
	if err := os.Mkdir(filepath.Join(g.out, "sessions"), 0o700); err != nil {
		t.Fatal(err)
	}
	if code, _, errs := g.run(t); code == OK || !strings.Contains(errs, "sessions") || g.childRan() {
		t.Errorf("OUT holding sessions: exit %d, child ran %v; stderr %q", code, g.childRan(), errs)
	}
}

// User settings that set CLAUDE_CODE_SHELL_PREFIX in env would replace the
// factory's prefix in the child (--setting-sources user): refused, exit 3,
// with no child. So are user settings it can't read (K1).
func TestUserSettingsShellPrefixRefused(t *testing.T) {
	for _, c := range []struct{ name, settings, want string }{
		{"env sets the prefix", `{"env":{"CLAUDE_CODE_SHELL_PREFIX":"/x"}}`, "CLAUDE_CODE_SHELL_PREFIX"},
		{"env not an object", `{"env":["CLAUDE_CODE_SHELL_PREFIX=/x"]}`, "env"},
		{"not JSON", `{`, "settings"},
		{"a folder", "", "settings"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			p := filepath.Join(f.dir, ".claude", "settings.json")
			if c.settings == "" {
				if err := os.MkdirAll(p, 0o700); err != nil {
					t.Fatal(err)
				}
			} else {
				write(t, p, c.settings, 0o600)
			}
			code, _, errs := f.run(t)
			if code != NotReady || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d, want %d naming %q; stderr %q", code, NotReady, c.want, errs)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
		})
	}
	// Other env keys are fine.
	f := newFx(t)
	write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"env":{"FOO":"bar"}}`, 0o600)
	if code, _, errs := f.run(t); code != OK {
		t.Errorf("env without the prefix: exit %d; %s", code, errs)
	}
}

// Fail closed (K1): a sweep that can't read its records refuses the attempt
// (exit 3, nothing recorded); the attempt's end row keeps its real outcome.
func TestSweepFailureRefuses(t *testing.T) {
	f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
	o.PrefixBin = testPrefix(t)
	f.stub(t, `touch `+filepath.Join(f.out, "sessions", "junk")+`
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"`)
	code, errs := f.runOpts(t, o, clockArgs(f, m)...)
	if code != NotReady || !strings.Contains(errs, "junk") || !strings.Contains(errs, "nothing recorded") {
		t.Fatalf("exit %d, want %d naming the bad record; stderr %q", code, NotReady, errs)
	}
	if _, err := os.Stat(filepath.Join(f.out, "result.json")); err == nil {
		t.Error("a result was recorded although the sweep failed")
	}
	if len(rec.rows) != 2 || !strings.HasSuffix(rec.rows[1], "outcome=exit:0") {
		t.Errorf("rows = %q, want the end row's outcome exit:0", rec.rows)
	}
}

// Review 1 F2: the child's settings carry a SessionStart hook, so every
// session runs at least one command through the shell prefix and leaves a
// record; OUT/overlay.json is written for every attempt.
func TestCanaryHook(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	args := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "args"))), "\n")
	i := slices.Index(args, "--settings")
	if i < 0 || args[i+1] != filepath.Join(f.out, "overlay.json") {
		t.Fatalf("child args %q: --settings is not OUT/overlay.json", args)
	}
	var s struct {
		Hooks map[string][]struct {
			Matcher *string                          `json:"matcher"`
			Hooks   []struct{ Type, Command string } `json:"hooks"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(readFile(t, args[i+1])), &s); err != nil {
		t.Fatal(err)
	}
	ss := s.Hooks["SessionStart"]
	if len(ss) != 1 || ss[0].Matcher != nil || len(ss[0].Hooks) != 1 || ss[0].Hooks[0].Type != "command" || ss[0].Hooks[0].Command != "true" {
		t.Errorf("SessionStart hooks %+v, want one entry, no matcher, command true", ss)
	}
	if es, err := os.ReadDir(filepath.Join(f.out, "sessions")); err != nil || len(es) == 0 {
		t.Errorf("the canary left no record: %v %v", es, err)
	}
}

// Review 1 F2: a child that ran to the end and left no record had no shell
// prefix in effect (its Bash went unrecorded, so the sweep found nothing):
// refused, exit 3, nothing recorded.
func TestNoRecordRefused(t *testing.T) {
	f := newFx(t)
	f.noCanary = true
	f.stub(t, `printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","num_turns":1}' "$sid"`)
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, "no record") {
		t.Fatalf("exit %d, want 3 naming no record; stderr %q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(f.out, "result.json")); err == nil {
		t.Error("result.json written for an attempt with no record")
	}
}
