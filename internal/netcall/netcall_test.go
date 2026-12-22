package netcall

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"strings"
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
	rc := Main(context.Background(), []string{"sh", "-c", "sleep 20 & wait"}, strings.NewReader(""), &bytes.Buffer{}, &errb)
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
