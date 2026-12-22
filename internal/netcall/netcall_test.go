package netcall

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

func TestIsAndName(t *testing.T) {
	for _, c := range []struct {
		argv string
		is   bool
		name string
	}{
		{"gh api graphql -f query=q", true, "gh api graphql"},
		{"gh pr view 9 --json body", true, "gh pr view"},
		{"git fetch -q origin main", true, "git fetch"},
		{"/usr/bin/git -C /repo fetch origin", true, "git fetch"},
		{"git ls-remote origin", true, "git ls-remote"},
		{"git push -q origin HEAD:refs/heads/b", true, "git push"},
		{"git -c http.version=HTTP/1.1 fetch origin", true, "git fetch"},
		{"git --no-pager -C /repo --git-dir=/repo/.git push origin", true, "git push"},
		{"git --git-dir /repo/.git fetch", true, "git fetch"},
		{"git remote update", true, "git remote update"},
		{"git submodule update --init", true, "git submodule update"},
		{"git remote get-url origin", false, "git remote"},
		{"git rev-parse HEAD", false, "git rev-parse"},
		{"git -C fetch status", false, "git status"},
		{"scripts/gate-check.sh fetch", false, "gate-check.sh fetch"},
	} {
		w := strings.Fields(c.argv)
		if got := Is(w[0], w[1:]); got != c.is {
			t.Errorf("Is(%q) = %v", c.argv, got)
		}
		if got := Name(w[0], w[1:]); got != c.name {
			t.Errorf("Name(%q) = %q, want %q", c.argv, got, c.name)
		}
	}
}

// An override can't turn the limit off, and a push keeps its own.
func TestFor(t *testing.T) {
	for v, want := range map[string]time.Duration{"": Limit, "1": time.Second, "600": Max} {
		if got, err := For("gh", []string{"api"}, v); err != nil || got != want {
			t.Errorf("%q: %s %v, want %s", v, got, err, want)
		}
	}
	for _, v := range []string{"0", "-1", "601", "1.5", "2m", " 1", "9223372036854775807"} {
		if got, err := For("gh", nil, v); err == nil {
			t.Errorf("%q gave %s", v, got)
		}
	}
	if got, err := For("git", []string{"push", "origin"}, "1"); err != nil || got != PushLimit {
		t.Errorf("a push: %s %v", got, err)
	}
}

func TestMainPassesTheCommandThrough(t *testing.T) {
	for _, c := range []struct {
		argv []string
		rc   int
		out  string
	}{
		{[]string{"sh", "-c", "cat; exit 0"}, 0, "in"},
		{[]string{"sh", "-c", "exit 7"}, 7, ""},
		{[]string{"sh", "-c", "kill -9 $$"}, 137, ""},
		{[]string{"/no/such/command"}, 127, ""},
		{nil, 2, ""},
		{[]string{"--nope"}, 2, ""},
	} {
		var out, errb bytes.Buffer
		if rc := Main(context.Background(), c.argv, strings.NewReader("in"), &out, &errb); rc != c.rc || out.String() != c.out {
			t.Errorf("%q: rc %d out %q (%s)", c.argv, rc, out.String(), errb.String())
		}
	}
}

func TestMainAtTheLimit(t *testing.T) {
	t.Setenv(LimitVar, "1")
	var errb bytes.Buffer
	start := time.Now()
	pid := filepath.Join(t.TempDir(), "pid")
	rc := Main(context.Background(), []string{"sh", "-c", `sleep 20 & echo $! >"$0"; wait`, pid}, strings.NewReader(""), &bytes.Buffer{}, &errb)
	gone(t, pid)
	if rc != Expired || !strings.Contains(errb.String(), "no answer in 1s") || time.Since(start) > 10*time.Second {
		t.Errorf("rc %d after %s: %s", rc, time.Since(start), errb.String())
	}
	t.Setenv(LimitVar, "off")
	if rc = Main(context.Background(), []string{"true"}, strings.NewReader(""), &bytes.Buffer{}, &errb); rc != 2 {
		t.Errorf("a refused limit: %d", rc)
	}
}

func TestRunEndsWithItsContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	time.AfterFunc(200*time.Millisecond, cancel)
	start := time.Now()
	err := Run(ctx, exec.Command("sleep", "20")) //nolint:noctx // Run ends it with ctx
	if !errors.Is(err, context.Canceled) || time.Since(start) > 10*time.Second {
		t.Errorf("%v after %s", err, time.Since(start))
	}
}

// gone fails when the process whose id is in file is still there.
func gone(t *testing.T, file string) {
	t.Helper()
	b, err := os.ReadFile(file) //nolint:gosec // G304: the test's own file
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	for range 40 {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Errorf("process %d is still there", pid)
}

// The group gets SIGTERM first, so a nested `factory timeout` can end its own
// child, which is in another group. An exit 0 on that signal is still a call
// that was stopped, and one that ignores the signal is killed.
func TestTheLimitAsksBeforeItKills(t *testing.T) {
	t.Setenv(LimitVar, "1")
	dir := t.TempDir()
	asked, pid := filepath.Join(dir, "asked"), filepath.Join(dir, "pid")
	var errb bytes.Buffer
	rc := Main(context.Background(), []string{"sh", "-c", `trap 'echo yes >"$0"; exit 0' TERM; sleep 20 & wait`, asked}, strings.NewReader(""), &bytes.Buffer{}, &errb)
	if _, err := os.Stat(asked); err != nil || rc != Expired {
		t.Errorf("rc %d, SIGTERM seen: %v: %s", rc, err == nil, errb.String())
	}
	start := time.Now()
	rc = Main(context.Background(), []string{"sh", "-c", `trap '' TERM; echo $$ >"$0"; sleep 20; sleep 20`, pid}, strings.NewReader(""), &bytes.Buffer{}, &errb)
	if rc != Expired || time.Since(start) > 15*time.Second {
		t.Errorf("one that ignores SIGTERM: rc %d after %s", rc, time.Since(start))
	}
	gone(t, pid)
}

// A call in its own group doesn't get the terminal's signal, so Bounded passes
// the stop on: Ctrl-C ends the run's git push, not only the run.
func TestBoundedEndsWithASignal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP} {
		t.Run(sig.String(), func(t *testing.T) {
			keep := make(chan os.Signal, 1) // as main does: the signal doesn't end this process
			signal.Notify(keep, sig)
			defer signal.Stop(keep)
			pid := filepath.Join(t.TempDir(), "pid")
			time.AfterFunc(time.Second, func() { _ = syscall.Kill(os.Getpid(), sig) })
			start := time.Now()
			err := Bounded(exec.Command("sh", "-c", `echo $$ >"$0"; sleep 12; exit 0`, pid)) //nolint:noctx // Bounded ends it
			if !errors.Is(err, errStopped) || time.Since(start) > 9*time.Second {
				t.Errorf("%v after %s", err, time.Since(start))
			}
			gone(t, pid)
		})
	}
}
