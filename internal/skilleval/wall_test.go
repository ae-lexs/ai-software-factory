package skilleval

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/scratchclone"
)

// started is an agent that leaves a mark when it runs.
func started(mark string) []string {
	return []string{"sh", "-c", `echo ran >> "$0"; cat >/dev/null; echo "FINDING: none"`, mark}
}

// A run doesn't start when the child can read the labels, or when that can't
// be told (#242, #150's Done list). The probe is a real process, launched as
// the child is.
func TestRunRefusesToStart(t *testing.T) {
	for name, c := range map[string]struct {
		wall Wall
		want string
	}{
		"no wall: the child reads the labels": {func([]string) ([]string, error) { return nil, nil }, "the child can read"},
		"a wall that lets everything through": {func([]string) ([]string, error) { return []string{"/usr/bin/env"}, nil }, "the child can read"},
		"a wall that can't be made":           {func([]string) ([]string, error) { return nil, errors.New("none here") }, "none here"},
		"a wall that doesn't run":             {func([]string) ([]string, error) { return []string{filepath.Join(t.TempDir(), "missing")}, nil }, "can't tell"},
		"a wall that stops every read":        {func([]string) ([]string, error) { return []string{"sh", "-c", "exit 1"}, nil }, "can't tell"},
		"a probe that fails another way": {func([]string) ([]string, error) {
			return []string{"sh", "-c", `case "$1" in */control) exec "$0" "$@" ;; esac; exit 71`}, nil
		}, "can't tell"},
		"a probe that reads, then fails": {func([]string) ([]string, error) {
			return []string{"sh", "-c", `"$0" "$@"; case "$1" in */control) exit 0 ;; esac; exit 1`}, nil
		}, "the child can read"},
	} {
		t.Run(name, func(t *testing.T) {
			dir := skill(t, skillsRoot(t), "s", cases())
			mark := filepath.Join(t.TempDir(), "mark")
			var out bytes.Buffer
			_, err := Run(context.Background(), dir, Opts{Agent: started(mark), Wall: c.wall, Limit: 20 * time.Second}, &out)
			if !errors.Is(err, ErrWall) || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Run = %v, want ErrWall with %q", err, c.want)
			}
			if _, err := os.Stat(mark); err == nil {
				t.Error("the agent ran")
			}
			if _, err := os.Stat(labelFile(dir, "result.txt")); err == nil {
				t.Error("a refused run wrote result.txt")
			}
		})
	}
}

// The recorded result repeats the labels, so it is probed too.
func TestRunRefusesAReadableResult(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	if _, _, err := run(t, dir, false, agent); err != nil {
		t.Fatal(err)
	}
	onlyLabels := func([]string) ([]string, error) {
		return []string{"sh", "-c", `case "$1" in */labels.txt) exit 1 ;; esac; exec "$0" "$@"`}, nil
	}
	var out bytes.Buffer
	_, err := Run(context.Background(), dir, Opts{Agent: agent, Wall: onlyLabels, Limit: 20 * time.Second}, &out)
	if !errors.Is(err, ErrWall) || !strings.Contains(err.Error(), "result.txt") {
		t.Errorf("Run = %v, want ErrWall naming result.txt", err)
	}
}

// The wall is told to hide the skill, its labels, the repo, its git data and
// its other worktrees: the labels are in each of them.
func TestTheWallHidesTheRepo(t *testing.T) {
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	repo, other := filepath.Join(base, "repo"), filepath.Join(base, "other")
	dir := skill(t, filepath.Join(repo, "skills"), "s", cases())
	git := func(args ...string) {
		t.Helper()
		c := exec.Command("git", append([]string{"-c", "user.name=f", "-c", "user.email=f@example.invalid", "-c", "commit.gpgsign=false", "-C", repo}, args...)...) //nolint:gosec // G204: the test's own arguments
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null")
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	git("init", "-q", "-b", "main")
	git("add", "-A")
	git("commit", "-q", "-m", "x")
	git("worktree", "add", "-q", other)
	var got []string
	spy := func(hide []string) ([]string, error) { got = hide; return walled(hide) }
	var out bytes.Buffer
	if _, err := Run(context.Background(), dir, Opts{Agent: agent, Wall: spy, Limit: 20 * time.Second}, &out); err != nil {
		t.Fatal(err)
	}
	all := "\n" + strings.Join(got, "\n") + "\n"
	for _, p := range []string{dir, filepath.Join(repo, "skill-labels", "s"), repo, filepath.Join(repo, ".git"), other} {
		if !strings.Contains(all, "\n"+p+"\n") {
			t.Errorf("the wall isn't told to hide %s:%s", p, all)
		}
	}
	// In a scratch clone the repo it came from has the labels too, and so may the
	// folders the caller names (#290).
	copied := filepath.Join(base, "scratch", "wt")
	if err := scratchclone.New(context.Background(), repo, copied, "HEAD"); err == nil {
		t.Fatal("fixture: the source has no origin yet")
	}
	git("remote", "add", "origin", filepath.Join(base, "origin.git"))
	if err := scratchclone.New(context.Background(), repo, copied, "HEAD"); err != nil {
		t.Fatal(err)
	}
	runs := filepath.Join(base, "run-1")
	write(t, filepath.Join(runs, "x"), "x\n")
	if _, err := Run(context.Background(), filepath.Join(copied, "skills", "s"), Opts{Agent: agent, Wall: spy, Limit: 20 * time.Second, Hide: []string{runs}}, &out); err != nil {
		t.Fatal(err)
	}
	all = "\n" + strings.Join(got, "\n") + "\n"
	for _, p := range []string{copied, filepath.Join(copied, ".git"), repo, filepath.Join(repo, ".git"), other, runs} {
		if !strings.Contains(all, "\n"+p+"\n") {
			t.Errorf("from a scratch clone, the wall isn't told to hide %s:%s", p, all)
		}
	}
	// Git data that can't be read is a refusal, not a repo with none.
	write(t, filepath.Join(repo, ".git", "HEAD"), "broken\n")
	if _, err := Run(context.Background(), dir, Opts{Agent: agent, Wall: spy, Limit: 20 * time.Second}, &out); !errors.Is(err, ErrWall) {
		t.Errorf("broken git data: %v, want ErrWall", err)
	}
}

// The real wall: on macOS an agent that tries can't read the labels; anywhere
// else there is none, so nothing starts.
func TestTheSystemWall(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	mark := filepath.Join(t.TempDir(), "mark")
	thief := []string{"sh", "-c", `cat "$1" >> "$0" 2>/dev/null; echo ran >> "$0"; cat >/dev/null; echo "FINDING: none"`, mark, labelFile(dir, "labels.txt")}
	var out bytes.Buffer
	r, err := Run(context.Background(), dir, Opts{Agent: thief, Limit: 20 * time.Second}, &out)
	b, _ := os.ReadFile(mark) //nolint:gosec // G304: the test's own temp folder
	if runtime.GOOS != "darwin" {
		if !errors.Is(err, ErrWall) || len(b) > 0 {
			t.Errorf("no wall on %s: %v, the agent wrote %q", runtime.GOOS, err, b)
		}
		return
	}
	if err != nil || len(r.Cases) != 2 || string(b) != strings.Repeat("ran\n", 4) {
		t.Errorf("Run = %+v, %v; the agent wrote %q, want it to run and read nothing", r, err, b)
	}
}
