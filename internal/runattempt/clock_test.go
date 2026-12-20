package runattempt

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 12, 10, 0, 0, 0, time.UTC)

const budgetsYAML = `stages:
  execute:
    retry_budget: 2
    clock_minutes: %d
    target_minutes: 30
  review:
    clock_minutes: 45
    target_minutes: 15
run:
  item_minutes: %d
  item_target_minutes: 90
  grace_minutes: %d
tooling:
  factory:
    version: 9.9.9
`

// logRec records the rows run-attempt writes and the releases it asks for.
type logRec struct {
	mu       sync.Mutex
	rows     []string
	released []string
}

func (l *logRec) log(_ string, stage, text string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.rows = append(l.rows, stage+" | "+text)
	return nil
}

func (l *logRec) release(_ string, session string) (bool, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.released = append(l.released, session)
	return true, nil
}

// clockFx is newFx with budgets in the clone's factory.yaml (committed and
// pushed, so the clone stays level), a manifest whose run started at t0 with
// a claim row, and Opts with a fixed clock.
func clockFx(t *testing.T, execMin, itemMin, grace int, minute time.Duration) (*fx, Opts, *logRec, string) {
	t.Helper()
	f := newFx(t)
	write(t, filepath.Join(f.clone, "factory.yaml"), fmt.Sprintf(budgetsYAML, execMin, itemMin, grace), 0o600)
	tgit(t, f.clone, "commit", "-q", "-am", "budgets")
	tgit(t, f.clone, "push", "-q", "origin", "main")
	m := filepath.Join(f.dir, "work", "138", "manifest.md")
	write(t, m, "---\nid: 138\n---\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n"+
		"| 2026-12-12T10:00:00Z | execute | Claimed by session `coord`. |\n", 0o600)
	userSettings(t, f, `"permissions":{"allow":["Bash(ls)"]}`)
	rec := &logRec{}
	now := t0
	o := Opts{Clone: f.clone, Env: f.env, Claude: f.claude, NewID: func() (string, error) { return fixedID, nil },
		Now: func() time.Time { return now }, Minute: minute, KillGrace: 300 * time.Millisecond,
		Log: rec.log, Release: rec.release}
	return f, o, rec, m
}

func clockArgs(f *fx, m string) []string {
	return append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", "2026-12-12T09:59:00Z")
}

func TestClockOverlayAndRows(t *testing.T) {
	f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
	settings := filepath.Join(f.dir, ".claude", "settings.json")
	before := readFile(t, settings)
	code, errs := f.runOpts(t, o, clockArgs(f, m)...)
	if code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if readFile(t, settings) != before {
		t.Error("user settings changed (D1)")
	}
	merged := filepath.Join(f.out, "overlay.json")
	args := strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "args"))), "\n")
	if i := slices.Index(args, "--settings"); i < 0 || args[i+1] != merged {
		t.Fatalf("child args %q: --settings is not %s", args, merged)
	}
	var ov struct {
		Permissions json.RawMessage `json:"permissions"`
		Hooks       struct {
			PreToolUse []struct {
				Matcher string `json:"matcher"`
				Hooks   []struct {
					Type, Command string
					Timeout       int
				} `json:"hooks"`
			} `json:"PreToolUse"`
		} `json:"hooks"`
	}
	if err := json.Unmarshal([]byte(readFile(t, merged)), &ov); err != nil {
		t.Fatal(err)
	}
	// The clock's entry, then the copy of the user's deletion guard (#212).
	if p := ov.Hooks.PreToolUse; len(p) != 2 || len(p[0].Hooks) != 1 || len(p[1].Hooks) != 1 ||
		p[1].Matcher != "Bash" || p[1].Hooks[0].Command != guardPath(f) {
		t.Fatalf("hooks = %+v", ov.Hooks)
	}
	h := ov.Hooks.PreToolUse[0]
	snap := filepath.Join(f.out, "snapshot")
	want := snap + "/bin/clock-hook"
	if h.Matcher != "*" || h.Hooks[0].Type != "command" || h.Hooks[0].Command != want || h.Hooks[0].Timeout != 10 {
		t.Errorf("hook = %+v\nwant command %s", h, want)
	}
	line := "'" + snap + "/bin/factory' hook clock --deadline 2026-12-12T11:30:00Z --manifest '" + m + "' --factory-home '" + snap + "'\n"
	if b := readFile(t, want); !strings.Contains(b, line) {
		t.Errorf("%s does not run %s:\n%s", want, line, b)
	}
	if len(rec.rows) != 2 ||
		rec.rows[0] != "run (attempt) | attempt_started=2026-12-12T10:00:00Z stage=execute session="+fixedID+" soft=2026-12-12T11:30:00Z hard=2026-12-12T11:33:00Z" ||
		rec.rows[1] != "run (attempt) | attempt_ended=2026-12-12T10:00:00Z outcome=exit:0" {
		t.Errorf("rows = %q", rec.rows)
	}
	if len(rec.released) != 0 {
		t.Errorf("released %q on a run within its limit", rec.released)
	}
}

// The stage overlay's own PreToolUse hooks are kept; the clock is added.
func TestClockKeepsOverlayHooks(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	x := filepath.Join(f.dir, "x")
	write(t, x, "#!/bin/sh\nexit 0\n", 0o700) // a hook that runs: the pre-launch check refuses one that can't (#210)
	write(t, f.overlay, `{"permissions":{"allow":["Read"]},"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"`+x+`"}]}]}}`, 0o600)
	if code, errs := f.runOpts(t, o, clockArgs(f, m)...); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	s := readFile(t, filepath.Join(f.out, "overlay.json"))
	if !strings.Contains(s, `"command": "`+x+`"`) || !strings.Contains(s, "/bin/clock-hook") {
		t.Errorf("merged hooks lost one:\n%s", s)
	}
}

// alive reports whether pid still runs. kill(pid, 0) succeeds on a zombie
// too: a killed grandchild is reparented to PID 1 and stays a zombie until
// PID 1 reaps it, which the go test container's PID 1 may not do (#191). So
// on Linux a zombie (/proc/<pid>/stat state Z), which runs nothing, is not
// alive; a process in any other state is.
func alive(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	return procState(pid) != "Z"
}

// procState is pid's state letter from /proc/<pid>/stat (Linux), or "" when
// it can't be read (macOS, or the process is gone).
func procState(pid int) string {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat") //nolint:gosec // G304: a test reading a process's state
	if err != nil {
		return ""
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	if i < 0 || len(s) < i+3 {
		return ""
	}
	return s[i+2 : i+3]
}

// D4: a sleeping child and its sleeping grandchild are both gone after hard
// + the kill grace; the outcome is killed whatever the child printed (D5).
func TestWatchdogKillsGroup(t *testing.T) {
	f, o, rec, m := clockFx(t, 1, 240, 1, 100*time.Millisecond)
	o.Now = time.Now
	write(t, filepath.Join(f.dir, "work", "138", "manifest.md"), "| "+time.Now().UTC().Format(time.RFC3339)+" | execute | Claimed by session `coord`. |\n", 0o600)
	gpid := filepath.Join(f.dir, "grandchild.pid")
	f.stub(t, `sleep 30 & `+pidTo(gpid)+`
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"
sleep 30`)
	// The deadline fires once the grandchild is running (#192 attempt 3),
	// not 200 ms after launch, which a slow stub start missed.
	ft := afterReady(gpid)
	o.HardAfter = ft.after
	args := append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", time.Now().UTC().Add(-time.Minute).Format(time.RFC3339))
	code, errs := f.runOpts(t, o, args...)
	if code != Refused || !strings.Contains(errs, "killed") {
		t.Fatalf("exit %d, want 1 killed; stderr %q", code, errs)
	}
	if el := time.Since(ft.firedAt(t)); el > 3*time.Second {
		t.Errorf("took %v from the hard deadline; the watchdog did not stop the child near hard", el)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(readFile(t, gpid)))
	if err != nil {
		t.Fatal(err)
	}
	if !gone(pid) {
		t.Errorf("the grandchild outlived the watchdog (state %q)", procState(pid))
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
	if len(rec.rows) != 3 || !strings.HasSuffix(rec.rows[1], "outcome=killed") || !strings.Contains(rec.rows[2], "released after clock limit") {
		t.Errorf("rows = %q", rec.rows)
	}
	if !slices.Equal(rec.released, []string{fixedID}) {
		t.Errorf("released = %q, want the child's session", rec.released)
	}
	if _, err := os.Stat(filepath.Join(f.out, "result.json")); err == nil {
		t.Error("a killed attempt recorded a result")
	}
	for _, r := range rec.rows {
		if strings.Contains(r, "parked") {
			t.Errorf("an attempt-limit stop parked the item: %q", r)
		}
	}
}

// D8: a stop at the item limit parks the item, with the reason logged.
func TestItemLimitParks(t *testing.T) {
	f, o, rec, m := clockFx(t, 5, 2, 1, time.Second)
	o.Now = time.Now
	write(t, m, "| "+time.Now().UTC().Format(time.RFC3339)+" | execute | Claimed by session `coord`. |\n", 0o600)
	f.stub(t, `sleep 30`)
	args := append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", time.Now().UTC().Add(-time.Minute).Format(time.RFC3339))
	if code, errs := f.runOpts(t, o, args...); code != Refused || !strings.Contains(errs, "killed") {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if !slices.ContainsFunc(rec.rows, func(r string) bool { return strings.Contains(r, "parked: the item limit") }) {
		t.Errorf("no park row: %q", rec.rows)
	}
}

// D3: an attempt whose soft deadline is already past is not launched.
func TestItemBudgetSpent(t *testing.T) {
	f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
	o.Now = func() time.Time { return t0.Add(240 * time.Minute) }
	code, errs := f.runOpts(t, o, clockArgs(f, m)...)
	if code != NotReady || !strings.Contains(errs, "item budget spent") {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if f.childRan() {
		t.Error("the child ran")
	}
	if len(rec.rows) != 1 || !strings.Contains(rec.rows[0], "parked: the item limit") {
		t.Errorf("rows = %q, want one park row", rec.rows)
	}
}

// D8: an attempt stopped at its limit counts like any other: a third execute
// attempt needs Alexis's override line.
func TestRetryBudget(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	rows := "| 2026-12-11T09:10:00Z | run (attempt) | attempt_started=2026-12-11T09:10:00Z stage=execute session=a soft=x hard=y |\n" +
		"| 2026-12-11T10:43:00Z | run (attempt) | attempt_ended=2026-12-11T10:43:00Z outcome=killed |\n" +
		"| 2026-12-12T09:59:30Z | run (attempt) | attempt_started=2026-12-12T09:59:30Z stage=execute session=b soft=x hard=y |\n"
	base := readFile(t, m)
	write(t, m, base+rows, 0o600)
	code, errs := f.runOpts(t, o, clockArgs(f, m)...)
	if code != NotReady || !strings.Contains(errs, "retry_budget") {
		t.Fatalf("attempt 3: exit %d: %s", code, errs)
	}
	write(t, m, strings.Replace(base, "---\n\n", "---\nOverride: execute attempt 3, Alexis 2026-12-12, https://example.invalid/a\n\n", 1)+rows, 0o600)
	if code, errs := f.runOpts(t, o, clockArgs(f, m)...); code != OK {
		t.Fatalf("attempt 3 with the override: exit %d: %s", code, errs)
	}
}

// Fail closed: each clock input refusal, with no child.
func TestClockRefusals(t *testing.T) {
	for _, c := range []struct {
		name string
		mod  func(t *testing.T, f *fx, m string) []string
		code int
		want string
	}{
		{"stage without manifest", func(_ *testing.T, f *fx, _ string) []string {
			return append(f.args(), "--stage", "execute", "--run-started", "2026-12-12T09:59:00Z")
		}, Usage, "usage"},
		{"manifest without run-started", func(_ *testing.T, f *fx, m string) []string {
			return append(f.args(), "--stage", "execute", "--manifest", m)
		}, Usage, "usage"},
		{"stage twice", func(_ *testing.T, f *fx, m string) []string {
			return append(clockArgs(f, m), "--stage", "review")
		}, Usage, "usage"},
		{"unknown stage", func(_ *testing.T, f *fx, m string) []string {
			return append(f.args(), "--stage", "verify", "--manifest", m, "--run-started", "2026-12-12T09:59:00Z")
		}, Usage, "--stage"},
		{"run-started malformed", func(_ *testing.T, f *fx, m string) []string {
			return append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", "yesterday")
		}, Usage, "--run-started"},
		{"run-started not UTC", func(_ *testing.T, f *fx, m string) []string {
			return append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", "2026-12-12T09:59:00+01:00")
		}, Usage, "--run-started"},
		{"manifest missing", func(_ *testing.T, f *fx, _ string) []string {
			return append(f.args(), "--stage", "execute", "--manifest", filepath.Join(f.dir, "none.md"), "--run-started", "2026-12-12T09:59:00Z")
		}, NotReady, "manifest"},
		{"no claim since the run started", func(_ *testing.T, f *fx, m string) []string {
			return append(f.args(), "--stage", "execute", "--manifest", m, "--run-started", "2026-12-12T10:00:01Z")
		}, NotReady, "Claimed by session"},
		{"broken log row", func(t *testing.T, f *fx, m string) []string {
			t.Helper()
			write(t, m, readFile(t, m)+"| 2026-12-12T10:01:00Z | broken\n", 0o600)
			return clockArgs(f, m)
		}, NotReady, "can't be read"},
		{"empty stage", func(_ *testing.T, f *fx, m string) []string {
			return append(f.args(), "--stage", "", "--manifest", m, "--run-started", "2026-12-12T09:59:00Z")
		}, Usage, "usage"},
		{"manifest twice", func(_ *testing.T, f *fx, m string) []string {
			return append(clockArgs(f, m), "--manifest", m)
		}, Usage, "usage"},
		{"overlay hooks not an object", func(t *testing.T, f *fx, m string) []string {
			t.Helper()
			write(t, f.overlay, `{"permissions":{"allow":["Read"]},"hooks":[]}`, 0o600)
			return clockArgs(f, m)
		}, Usage, "hooks"},
		{"overlay PreToolUse not a list", func(t *testing.T, f *fx, m string) []string {
			t.Helper()
			write(t, f.overlay, `{"permissions":{"allow":["Read"]},"hooks":{"PreToolUse":{}}}`, 0o600)
			return clockArgs(f, m)
		}, Usage, "PreToolUse"},
		{"manifest path with a quote", func(t *testing.T, f *fx, m string) []string {
			t.Helper()
			q := filepath.Join(f.dir, "it's.md")
			write(t, q, readFile(t, m), 0o600)
			return append(f.args(), "--stage", "execute", "--manifest", q, "--run-started", "2026-12-12T09:59:00Z")
		}, Usage, "one shell word"},
		{"budget missing", func(t *testing.T, f *fx, m string) []string {
			t.Helper()
			write(t, filepath.Join(f.clone, "factory.yaml"), strings.Replace(fmt.Sprintf(budgetsYAML, 90, 240, 3), "  grace_minutes: 3\n", "", 1), 0o600)
			tgit(t, f.clone, "commit", "-q", "-am", "no grace")
			tgit(t, f.clone, "push", "-q", "origin", "main")
			return clockArgs(f, m)
		}, NotReady, "run.grace_minutes is not set"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
			code, errs := f.runOpts(t, o, c.mod(t, f, m)...)
			if code != c.code || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d, want %d naming %q; stderr %q", code, c.code, c.want, errs)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
			if _, err := os.Stat(filepath.Join(f.out, "snapshot")); err == nil {
				t.Error("refused after the snapshot was made")
			}
			if readFile(t, f.prompt) != promptTmpl {
				t.Error("refused after the prompt was filled")
			}
		})
	}
}

func (f *fx) runOpts(t *testing.T, o Opts, args ...string) (int, string) {
	t.Helper()
	o.Claude = f.claude
	var out, errs strings.Builder
	code := Run(t.Context(), args, o, &out, &errs)
	return code, errs.String()
}

// F1 (review 1): a launch row that can't be written stops the attempt
// before the child; an end row that can't be written is an error too.
func TestRowWriteFailures(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	o.Log = func(string, string, string) error { return errors.New("disk full") }
	code, errs := f.runOpts(t, o, clockArgs(f, m)...)
	if code != NotReady || !strings.Contains(errs, "disk full") || f.childRan() {
		t.Fatalf("start row lost: exit %d, child ran %v; stderr %q", code, f.childRan(), errs)
	}
	f, o, _, m = clockFx(t, 90, 240, 3, time.Minute)
	n := 0
	o.Log = func(string, string, string) error {
		n++
		if n > 1 {
			return errors.New("disk full")
		}
		return nil
	}
	code, errs = f.runOpts(t, o, clockArgs(f, m)...)
	if code != NotReady || !strings.Contains(errs, "disk full") {
		t.Fatalf("end row lost: exit %d; stderr %q", code, errs)
	}
	if _, err := os.Stat(filepath.Join(f.out, "result.json")); err == nil {
		t.Error("a result was recorded although its end row was lost")
	}
}

// F2 (review 1): a tool process the child leaves running when it exits on
// its own is stopped with the child's group.
func TestLeftoverGroupStopped(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	gpid := filepath.Join(f.dir, "grandchild.pid")
	f.stub(t, `sleep 30 >/dev/null 2>&1 </dev/null & echo $! > `+gpid+`
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"`)
	if code, errs := f.runOpts(t, o, clockArgs(f, m)...); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(readFile(t, gpid)))
	if err != nil {
		t.Fatal(err)
	}
	if !gone(pid) {
		t.Errorf("a leftover tool process outlived the attempt (state %q)", procState(pid))
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

// F3 (review 1): when the coordinator is cancelled (a signal), the child's
// whole group is stopped, not just the child.
func TestCancelStopsGroup(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	gpid := filepath.Join(f.dir, "grandchild.pid")
	f.stub(t, `sleep 30 >/dev/null 2>&1 </dev/null & `+pidTo(gpid)+`
sleep 30`)
	// The cancel comes once the grandchild is running (#192 attempt 3), not
	// 500 ms after the start, which a slow stub start missed.
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		waitFile(gpid)
		cancel()
	}()
	o.Claude = f.claude
	var out, errs strings.Builder
	if code := Run(ctx, clockArgs(f, m), o, &out, &errs); code == OK {
		t.Fatal("a cancelled attempt was accepted")
	}
	pid, err := strconv.Atoi(strings.TrimSpace(readFile(t, gpid)))
	if err != nil {
		t.Fatal(err)
	}
	if !gone(pid) {
		t.Errorf("the child's group outlived the coordinator's cancel (state %q)", procState(pid))
		_ = syscall.Kill(pid, syscall.SIGKILL)
	}
}

// A split item gets retry_budget execute attempts per planned PR
// (orchestrator 2026-12-13, factory#141): PR 3's attempt 1 starts after PR 1
// and PR 2 each used two; a PR beyond the plan, or an item-level override in a
// split item, is refused. Each case gets its own fixture: an attempt that
// starts fills its prompt and its folder once.
func TestSplitRetryBudget(t *testing.T) {
	plan := "Split plan: 4 PRs, 2026-12-13, https://example.invalid/plan\n"
	att := func(ts, s string) string {
		return "| " + ts + " | run (attempt) | attempt_started=" + ts + " stage=execute session=" + s + " soft=x hard=y |\n" +
			"| " + ts + " | run (attempt) | attempt_ended=" + ts + " outcome=exit:0 |\n"
	}
	mark := func(ts string, k int) string { return fmt.Sprintf("| %s | split (pr) | pr=%d: part |\n", ts, k) }
	rows := mark("2026-12-11T09:00:00Z", 1) + att("2026-12-11T09:10:00Z", "a") + att("2026-12-11T10:10:00Z", "a") +
		mark("2026-12-11T11:00:00Z", 2) + att("2026-12-11T11:10:00Z", "b") + att("2026-12-11T12:10:00Z", "b")
	three := rows + mark("2026-12-12T09:59:10Z", 3) + att("2026-12-12T09:59:20Z", "c") + att("2026-12-12T09:59:30Z", "c")
	for _, c := range []struct {
		name, extra, rows string
		noPlan            bool
		code              int
		want              string
	}{
		{"PR 3 attempt 1 after PR 1 and PR 2 each used 2", "", rows + mark("2026-12-12T09:59:10Z", 3), false, OK, ""},
		{"a 5th, unplanned PR", "", rows + mark("2026-12-12T09:59:10Z", 5), false, NotReady, "beyond the plan"},
		{"PR 3 attempt 3, an item-level override", "Override: execute attempt 3, Alexis 2026-12-13, https://example.invalid/o\n", three, false, NotReady, "PR 3 execute attempt 3"},
		{"PR 3 attempt 3, Alexis's PR 3 override", "Override: PR 3 execute attempt 3, Alexis 2026-12-13, https://example.invalid/o\n", three, false, OK, ""},
		{"a marker with no plan", "", mark("2026-12-12T09:59:10Z", 1), true, NotReady, "no 'Split plan:' line"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
			base := readFile(t, m)
			if !c.noPlan {
				base = strings.Replace(base, "---\n\n", "---\n"+plan+c.extra+"\n", 1)
			}
			write(t, m, base+c.rows, 0o600)
			code, errs := f.runOpts(t, o, clockArgs(f, m)...)
			if code != c.code || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d: %s", code, errs)
			}
		})
	}
}
