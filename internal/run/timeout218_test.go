package run

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The limit is 4 s, not 1: a healthy local call must end inside it on a loaded
// machine, and the hung one is told apart by the 30 s it would take.

// hang puts a stub of tool first on PATH: a call whose arguments match pat
// (a shell pattern) records its own pid and a child's in the returned file and
// doesn't answer for 30 s; every other call runs the real tool.
func hang(t *testing.T, tool, pat string) string {
	t.Helper()
	other, err := exec.LookPath(tool)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	pids := filepath.Join(dir, "pids")
	s := "#!/bin/sh\ncase \"$*\" in\n" + pat + ") sleep 30 & echo $$ $! >'" + pids + "'; wait; echo 'the connection is dead' >&2; exit 1;;\nesac\nexec '" + other + "' \"$@\"\n"
	if err = os.WriteFile(filepath.Join(dir, tool), []byte(s), 0o700); err != nil { //nolint:gosec // G306: a test's own stub
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return pids
}

// ended fails unless the hung call came back at its limit, with a reason that
// names the call and the limit, and with none of its processes left.
func ended(t *testing.T, call string, start time.Time, pids string, err error) {
	t.Helper()
	if took := time.Since(start); took > 20*time.Second {
		t.Errorf("%s held the run for %s; its limit is 4 s", call, took.Round(time.Second))
	}
	if err == nil || !strings.Contains(err.Error(), call) || !strings.Contains(err.Error(), "no answer in 4s") {
		t.Errorf("the reason doesn't name %q and its limit: %v", call, err)
	}
	b, rerr := os.ReadFile(pids) //nolint:gosec // G304: the stub's own record
	if rerr != nil {
		t.Fatalf("the stub never ran: %v", rerr)
	}
	for _, f := range strings.Fields(string(b)) {
		pid, perr := strconv.Atoi(f)
		if perr != nil {
			t.Fatal(perr)
		}
		gone := false
		for range 20 {
			if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
				gone = true
				break
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !gone {
			t.Errorf("%s: process %d is still there", call, pid)
		}
	}
}

// Done-when 5: B23's first case, a git fetch on a dead connection.
func TestAHungFetchEndsAtItsLimit(t *testing.T) {
	e, _, _, _ := fixture201(t)
	t.Setenv("FACTORY_NET_TIMEOUT", "4")
	pids := hang(t, "git", "'fetch '*")
	start := time.Now()
	ended(t, "git fetch", start, pids, e.MainGreen())
}

// A fetch that hangs is not "the branch isn't on origin": attempt 2 would
// start from main, without the branch's work. A branch that isn't there still
// starts from main.
func TestAHungBranchFetchGivesNoWorktree(t *testing.T) {
	e, it, head, _ := fixture201(t)
	if w, err := e.worktree(it); err != nil || g(t, w, "rev-parse", "HEAD") != head {
		t.Errorf("the branch on origin: %s %v", w, err)
	}
	e, it, _, _ = fixture201(t)
	g(t, e.RepoDir, "push", "-q", "origin", ":"+br201)
	if w, err := e.worktree(it); err != nil || g(t, w, "rev-parse", "HEAD") != g(t, e.RepoDir, "rev-parse", "origin/main") {
		t.Errorf("no such branch on origin: %s %v", w, err)
	}
	e, it, _, _ = fixture201(t)
	t.Setenv("FACTORY_NET_TIMEOUT", "4")
	pids := hang(t, "git", "'fetch '*")
	start := time.Now()
	w, err := e.worktree(it)
	ended(t, "git fetch", start, pids, err)
	if w != "" {
		t.Errorf("a worktree all the same: %s", w)
	}
}

// The run's own gh calls too.
func TestAHungGHCallEndsAtItsLimit(t *testing.T) {
	e, _, _, _ := fixture201(t)
	t.Setenv("FACTORY_NET_TIMEOUT", "4")
	pids := hang(t, "gh", "'pr view '*")
	start := time.Now()
	_, err := must(e.RepoDir, "gh", "pr", "view", "9", "--json", "body")
	ended(t, "gh pr view", start, pids, err)
}

var bareRE = regexp.MustCompile(`(^|[;&|(!{]|\b(if|then|else|do|command|exec)|(^|\s)\w+=([^\s"(]*|"[^"$]*"))\s*(gh|curl)\s|(^|[;&|(!{]|\b(if|then|else|do|command|exec)|(^|\s)\w+=([^\s"(]*|"[^"$]*"))\s*git ((-C|-c) \S+ |--\S+ )*(fetch|push|pull|clone|ls-remote|remote update|submodule update)\b`)

// bareCall reports whether a script's line calls the network without net. The
// text of a message (echo, warn, die) isn't a call, but a $( ) inside it is.
func bareCall(l string) bool {
	for _, m := range []string{"echo ", "warn ", `die "`} {
		if i := strings.Index(l, m); i >= 0 {
			rest := l[i:]
			l = l[:i]
			if j := strings.Index(rest, "$("); j >= 0 {
				l += rest[j:]
			}
		}
	}
	return bareRE.MatchString(l)
}

// Done-when 3: no script the two commands run calls gh, or git on the
// network, without a limit. A line that may is named here with its reason.
func TestEveryScriptNetworkCallHasALimit(t *testing.T) {
	may := map[string]string{
		"resume.sh":             "a person's command; neither factory run nor run-attempt calls it",
		"shared-drift-check.sh": "CI's check; curl has its own --max-time",
	}
	for l, want := range map[string]bool{
		`out="$(gh api x)"`: true, `echo "$(gh api x)"`: true, `{ gh api x; }`: true, `GH_TOKEN= gh api x`: true, `command gh api x`: true,
		`git -c k=v fetch`: true, `git --no-pager -C "${d}" push`: true, `git remote update`: true, `if ! gh api x; then`: true,
		`net gh api x`: false, `net git -C "${d}" fetch`: false, `git remote get-url origin`: false, `echo "run gh auth login"`: false, `call gh api x`: false,
	} {
		if bareCall(l) != want {
			t.Errorf("bareCall(%q) = %v", l, !want)
		}
	}
	files, err := filepath.Glob("../../scripts/*.sh")
	if err != nil || len(files) == 0 {
		t.Fatalf("no scripts: %v", err)
	}
	lib, err := filepath.Glob("../../scripts/lib/*.sh")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range append(files, lib...) {
		if may[filepath.Base(f)] != "" {
			continue
		}
		b, rerr := os.ReadFile(f) //nolint:gosec // G304: the repo's own scripts
		if rerr != nil {
			t.Fatal(rerr)
		}
		for i, l := range strings.Split(string(b), "\n") {
			if s := strings.TrimSpace(l); strings.HasPrefix(s, "#") {
				continue
			}
			if bareCall(l) {
				t.Errorf("%s:%d calls the network with no limit: %s", filepath.Base(f), i+1, strings.TrimSpace(l))
			}
		}
	}
}
