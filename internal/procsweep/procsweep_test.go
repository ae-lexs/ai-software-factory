package procsweep

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for `factory shell-prefix`: run as
// `procsweep.test shell-prefix ...` it is the prefix, as Claude Code would
// start it.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "shell-prefix" {
		os.Exit(Prefix(os.Args[2:], os.Getenv, os.Stderr))
	}
	os.Exit(m.Run())
}

// Gone reports whether pid has exited: no such process, or (Linux) a zombie
// waiting for its parent to reap it, which runs nothing (#191).
func gone(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return true
	}
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat") //nolint:gosec // G304: a test reading a process's state
	if err != nil {
		return false
	}
	s := string(b)
	i := strings.LastIndexByte(s, ')')
	return i >= 0 && strings.HasPrefix(s[i+1:], " Z")
}

func waitGone(pid int, d time.Duration) bool {
	for end := time.Now().Add(d); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
		if gone(pid) {
			return true
		}
	}
	return gone(pid)
}

func self(t *testing.T) string {
	t.Helper()
	p, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// session starts `sh -c script` as the leader of a new session, as Claude
// Code starts every Bash command, waits for it to exit, and returns its pid
// (the session id).
func session(t *testing.T, script string) int {
	t.Helper()
	cmd := exec.CommandContext(context.Background(), "sh", "-c", script)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Run(); err != nil {
		t.Fatalf("session %q: %v", script, err)
	}
	return cmd.Process.Pid
}

// orphan starts a new session whose shell backgrounds a sleep and exits; it
// returns the session id and the sleep's pid, cleaned up after the test.
func orphan(t *testing.T) (sid, pid int) {
	t.Helper()
	pf := filepath.Join(t.TempDir(), "pid")
	sid = session(t, "sleep 30 >/dev/null 2>&1 </dev/null & echo $! > "+pf)
	b, err := os.ReadFile(pf) //nolint:gosec // G304: the test's own file
	if err != nil {
		t.Fatal(err)
	}
	if pid, err = strconv.Atoi(strings.TrimSpace(string(b))); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	return sid, pid
}

func record(t *testing.T, dir string, sid int, mtime time.Time) {
	t.Helper()
	p := filepath.Join(dir, strconv.Itoa(sid))
	if err := os.WriteFile(p, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(p, mtime, mtime); err != nil {
		t.Fatal(err)
	}
}

// The prefix records its own session and runs the command in the same
// process (exec), so the command's pid is the recorded session's leader.
func TestPrefixRecordsAndExecs(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(t.TempDir(), "out")
	cmd := exec.CommandContext(context.Background(), self(t), "shell-prefix", "--record", dir, "echo $$ > "+out+"; echo ran") //nolint:gosec // G204: the test binary as the prefix
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	var so bytes.Buffer
	cmd.Stdout = &so
	if err := cmd.Run(); err != nil {
		t.Fatalf("prefix: %v", err)
	}
	pid := strconv.Itoa(cmd.Process.Pid)
	if so.String() != "ran\n" {
		t.Errorf("stdout %q: the command did not run", so.String())
	}
	b, err := os.ReadFile(out) //nolint:gosec // G304: the test's own file
	if err != nil || strings.TrimSpace(string(b)) != pid {
		t.Errorf("the command ran as pid %q, want the prefix's own %s (exec)", b, pid)
	}
	es, err := os.ReadDir(dir)
	if err != nil || len(es) != 1 || es[0].Name() != pid {
		t.Fatalf("records %v (%v), want one named %s", es, err, pid)
	}
}

// A second command in the same session refreshes the record's time (review
// 1 F4): the tracker reads a record whose time moved as the pid recorded
// again, and a live leader is checked against its own record's time. The
// first prefix's command sets its record's time back to 2020, then runs a
// second prefix in the same session.
func TestRecordRefreshesTime(t *testing.T) {
	dir := t.TempDir()
	inner := "'" + self(t) + "' shell-prefix --record '" + dir + "' true"
	cmd := exec.CommandContext(context.Background(), self(t), "shell-prefix", "--record", dir, "touch -t 202001010000 "+dir+"/$$ && "+inner) //nolint:gosec // G204: the test binary as the prefix
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Env = []string{"PATH=/usr/bin:/bin"}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("prefix: %v: %s", err, out)
	}
	fi, err := os.Stat(filepath.Join(dir, strconv.Itoa(cmd.Process.Pid)))
	if err != nil || fi.ModTime().Year() == 2020 {
		t.Errorf("the record's time was not refreshed: %v %v", fi, err)
	}
	if es, _ := os.ReadDir(dir); len(es) != 1 {
		t.Errorf("records %v, want one (both prefixes ran in one session)", es)
	}
}

// inOwnSession runs the named test again in a child test process that leads
// a session of its own, with PROCSWEEP_CHILD set: the go test container's
// PID 1 holds session 1, which the sweep and Record refuse.
func inOwnSession(t *testing.T, name string) bool {
	t.Helper()
	if os.Getenv("PROCSWEEP_CHILD") == name {
		return true
	}
	cmd := exec.CommandContext(context.Background(), self(t), "-test.run=^"+name+"$", "-test.count=1", "-test.v") //nolint:gosec // G204: the test binary
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	cmd.Env = append(os.Environ(), "PROCSWEEP_CHILD="+name)
	out, err := cmd.CombinedOutput()
	if err != nil || !strings.Contains(string(out), "--- PASS: "+name) {
		t.Fatalf("%s in its own session: %v\n%s", name, err, out)
	}
	return false
}

// The sweep never signals a process in its own session, even when that
// session is recorded.
func TestSweepSkipsOwnSession(t *testing.T) {
	if !inOwnSession(t, "TestSweepSkipsOwnSession") {
		return
	}
	dir := t.TempDir()
	own, err := getsid(0)
	if err != nil || own != os.Getpid() {
		t.Fatalf("not a session leader: sid %d pid %d (%v)", own, os.Getpid(), err)
	}
	record(t, dir, own, time.Now())
	sleeper := exec.CommandContext(context.Background(), "sleep", "30")
	if err := sleeper.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = sleeper.Process.Kill(); _ = sleeper.Wait() })
	if _, err := NewTracker(dir, time.Now().Add(-time.Minute)).Sweep(t.Context(), syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	if gone(sleeper.Process.Pid) {
		t.Error("the sweep signalled a process in its own session")
	}
}

// Fail closed (K1): the prefix runs nothing when it can't record, and exits 2,
// which also blocks a PreToolUse hook's tool call.
func TestPrefixRefuses(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(t.TempDir(), link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name string
		args []string
		env  []string
	}{
		{"no arguments", nil, nil},
		{"no command", []string{"--record", t.TempDir()}, nil},
		{"two commands", []string{"--record", t.TempDir(), "true", "true"}, nil},
		{"not --record", []string{"--log", t.TempDir(), "CMD"}, nil},
		{"empty dir", []string{"--record", "", "CMD"}, nil},
		{"relative dir", []string{"--record", "rel", "CMD"}, nil},
		{"missing dir", []string{"--record", filepath.Join(t.TempDir(), "none"), "CMD"}, nil},
		{"dir is a file", []string{"--record", file, "CMD"}, nil},
		{"dir is a symlink", []string{"--record", link, "CMD"}, nil},
		{"relative SHELL", []string{"--record", t.TempDir(), "CMD"}, []string{"SHELL=sh"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "ran")
			args := append([]string{"shell-prefix"}, c.args...)
			if n := len(args); n > 0 && args[n-1] == "CMD" {
				args[n-1] = "touch " + marker
			}
			cmd := exec.CommandContext(context.Background(), self(t), args...) //nolint:gosec // G204: the test binary as the prefix
			cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
			cmd.Env = append([]string{"PATH=/usr/bin:/bin"}, c.env...)
			var se bytes.Buffer
			cmd.Stderr = &se
			err := cmd.Run()
			var ee *exec.ExitError
			if !errors.As(err, &ee) || ee.ExitCode() != 2 {
				t.Fatalf("exit %v, want 2; stderr %q", err, se.String())
			}
			if !strings.Contains(se.String(), "shell-prefix") {
				t.Errorf("stderr %q does not name shell-prefix", se.String())
			}
			if _, err := os.Stat(marker); err == nil {
				t.Error("the command ran")
			}
		})
	}
}

// #192: a process a Bash command backgrounded in its own session is stopped
// by the sweep, though it is in no group the coordinator knows.
func TestSweepStopsRecordedSession(t *testing.T) {
	launched := time.Now().Add(-time.Second)
	dir := t.TempDir()
	sid, pid := orphan(t)
	record(t, dir, sid, time.Now())
	n, err := NewTracker(dir, launched).Sweep(t.Context(), syscall.SIGKILL)
	if err != nil {
		t.Fatal(err)
	}
	if n < 1 || !waitGone(pid, 2*time.Second) {
		t.Errorf("signalled %d; the backgrounded sleep %d outlived the sweep", n, pid)
	}
	// SIGTERM is swept the same way.
	sid, pid = orphan(t)
	record(t, dir, sid, time.Now())
	if _, err := NewTracker(dir, launched).Sweep(t.Context(), syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if !waitGone(pid, 2*time.Second) {
		t.Errorf("the sleep %d outlived a SIGTERM sweep", pid)
	}
}

// An empty record folder (the child ran no Bash) is nothing to sweep.
func TestSweepEmpty(t *testing.T) {
	if n, err := NewTracker(t.TempDir(), time.Now()).Sweep(t.Context(), syscall.SIGKILL); n != 0 || err != nil {
		t.Errorf("Sweep = %d, %v", n, err)
	}
}

// The sweep never signals a process that started before the launch, or a
// session whose live leader started after its record (a reused pid).
func TestSweepSkips(t *testing.T) {
	t.Run("started before the launch", func(t *testing.T) {
		dir := t.TempDir()
		sid, pid := orphan(t)
		future := time.Now().Add(5 * time.Second)
		record(t, dir, sid, future)
		if _, err := NewTracker(dir, future).Sweep(t.Context(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		if gone(pid) {
			t.Error("the sweep signalled a process that started before the launch")
		}
	})
	t.Run("reused leader", func(t *testing.T) {
		dir := t.TempDir()
		leader := exec.CommandContext(context.Background(), "sleep", "30")
		leader.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
		if err := leader.Start(); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = leader.Process.Kill(); _ = leader.Wait() })
		past := time.Now().Add(-10 * time.Second)
		record(t, dir, leader.Process.Pid, past)
		if _, err := NewTracker(dir, past.Add(-10*time.Second)).Sweep(t.Context(), syscall.SIGKILL); err != nil {
			t.Fatal(err)
		}
		if gone(leader.Process.Pid) {
			t.Error("the sweep signalled a session whose leader started after its record")
		}
	})
}

// Fail closed (K1): a record folder that is missing or not a folder, a record
// that is not a session id above 1 or not a regular file, or one older than
// the launch is an error; the valid records are still swept. A bad record that
// looks like a session id is the orphan's id plus one, never a fixed number: a
// fixed one is some run's orphan id, and then the bad record replaces the valid
// one, or can't be made (#209).
func TestSweepRefuses(t *testing.T) {
	if _, err := NewTracker(filepath.Join(t.TempDir(), "none"), time.Now()).Sweep(t.Context(), syscall.SIGKILL); err == nil {
		t.Error("a missing record folder swept nothing and no error")
	}
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewTracker(file, time.Now()).Sweep(t.Context(), syscall.SIGKILL); err == nil {
		t.Error("a record folder that is a file: no error")
	}
	for _, c := range []struct{ name, entry string }{
		{"not a number", "abc"},
		{"negative", "-5"},
		{"leading zero", "012"},
		{"session 1", "1"},
		{"session 0", "0"},
		{"a folder", ""},
		{"older than the launch", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			launched := time.Now().Add(-time.Second)
			dir := t.TempDir()
			sid, pid := orphan(t)
			record(t, dir, sid, time.Now())
			entry := c.entry
			switch c.name {
			case "a folder":
				entry = strconv.Itoa(sid + 1)
				if err := os.Mkdir(filepath.Join(dir, entry), 0o700); err != nil {
					t.Fatal(err)
				}
			case "older than the launch":
				entry = strconv.Itoa(sid + 1)
				record(t, dir, sid+1, launched.Add(-time.Hour))
			default:
				if err := os.WriteFile(filepath.Join(dir, entry), nil, 0o600); err != nil {
					t.Fatal(err)
				}
			}
			_, err := NewTracker(dir, launched).Sweep(t.Context(), syscall.SIGKILL)
			if want := fmt.Sprintf("the record %q", entry); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("err %v, want one naming %s", err, want)
			}
			if !waitGone(pid, 2*time.Second) {
				t.Error("a bad record stopped the sweep of the valid ones")
			}
		})
	}
}

// Every elapsed-time form macOS and Linux ps print (#192 attempt 3). The
// "real" rows are ps output seen on a Mac (macOS 26.6, 2026-12-15 and
// 2026-12-19: one process went 59:59, 60:00, 01:00:01) and from procps on
// Linux; the edges are the boundaries between the forms.
func TestParseEtime(t *testing.T) {
	const h, mi, s = time.Hour, time.Minute, time.Second
	for _, c := range []struct {
		in, from string
		want     time.Duration
	}{
		{"00:05", "procps, macOS", 5 * s},
		{"1:05", "short minutes", 65 * s},
		{"21:29", "macOS", 21*mi + 29*s},
		{"59:59", "macOS, the last mm:ss below an hour", 59*mi + 59*s},
		{"60:00", "macOS, exactly one hour with no hour field", h},
		{"60:59", "minutes past 60, no hour field", h + 59*s},
		{"99:59", "two-digit minutes, the edge", 99*mi + 59*s},
		{"100:00", "three-digit minutes, no hour field", 100 * mi},
		{"01:00:01", "macOS, right after 60:00", h + s},
		{"1:00:00", "a one-digit hour", h},
		{"01:02:03", "procps", h + 2*mi + 3*s},
		{"04:35:08", "macOS", 4*h + 35*mi + 8*s},
		{"23:59:59", "the last hh:mm:ss below a day", 23*h + 59*mi + 59*s},
		{"24:00:00", "hours past 23, no day field", 24 * h},
		{"1-00:00:00", "exactly one day", 24 * h},
		{"2-01:02:03", "procps", 49*h + 2*mi + 3*s},
		{"99-20:28:50", "procps", 99*24*h + 20*h + 28*mi + 50*s},
		{"106751-23:47:16", "the longest time.Duration, in whole seconds", 106751*24*h + 23*h + 47*mi + 16*s},
		{"104-23:54:49", "macOS", 104*24*h + 23*h + 54*mi + 49*s},
		// procps-ng 4.0.4 prints this one value for a process that started
		// after ps took its time (CI run 50523048087; reproduced in the go
		// image while forking: 3 of 3000 listings): just started, age 0.
		{"441077234-00:18:40", "procps-ng 4.0.4, a process started during the ps run", 0},
	} {
		if got, err := parseEtime(c.in); err != nil || got != c.want {
			t.Errorf("parseEtime(%q) (%s) = %v, %v; want %v", c.in, c.from, got, err, c.want)
		}
	}
	for _, in := range []string{
		"", "5", "1:2:3:4", "x:05", "-1:05", "1--2:03:04", "00:+5", "00:5 ", " 00:05", "00:5",
		"00:60",      // seconds past 59
		"1:60:00",    // minutes past 59 with an hour field
		"1-00:05",    // days with no hour field
		"1-24:00:00", // hours past 23 with a day field
		"1234567:00", // a part too long to be a real age
		"1-1234567:00:00",
		"106751-23:47:17", // one second more than a time.Duration holds (#209)
		"106752-00:00:00",
		"999999-23:59:59",
		"441077235-00:18:40", // not procps's value: a day count no real age has
		"441077234-00:18:41",
	} {
		got, err := parseEtime(in)
		if err == nil {
			t.Errorf("parseEtime(%q) = %v, want an error", in, got)
			continue
		}
		if !strings.Contains(err.Error(), strconv.Quote(in)) {
			t.Errorf("parseEtime(%q): the error %q doesn't name the raw value", in, err)
		}
	}
}

// A ps line the reader can't read refuses the whole list, and the error names
// the raw line and why (fail closed, K1).
func TestParsePS(t *testing.T) {
	now := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	ps, err := parsePS([]byte("  712 60:00\n    1 104-23:54:49\n 8001 00:05\n 6599 441077234-00:18:40\n"), now)
	if err != nil {
		t.Fatalf("parsePS: %v", err)
	}
	want := []proc{{1, now.Add(-(104*24*time.Hour + 23*time.Hour + 54*time.Minute + 49*time.Second))}, {712, now.Add(-time.Hour)}, {6599, now}, {8001, now.Add(-5 * time.Second)}}
	if len(ps) != len(want) {
		t.Fatalf("parsePS = %v, want %v", ps, want)
	}
	for i := range want {
		if ps[i] != want[i] {
			t.Errorf("parsePS[%d] = %v, want %v", i, ps[i], want[i])
		}
	}
	for _, c := range []struct{ out, want string }{
		{"  712 61:5\n", `"712 61:5"`},
		{"  712 1-60:00\n", `"1-60:00"`},
		{"  712\n", `"712"`},
		{"  x 00:05\n", `"x"`},
		{"  712 00:05 extra\n", `"712 00:05 extra"`},
		{"  712 200000-00:00:00\n", `"200000-00:00:00"`}, // past a time.Duration (#209)
	} {
		_, err := parsePS([]byte(c.out), now)
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "can't read the ps line") {
			t.Errorf("parsePS(%q) = %v, want an error naming %s", c.out, err, c.want)
		}
	}
}
