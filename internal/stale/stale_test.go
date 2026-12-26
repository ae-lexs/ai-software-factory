package stale

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitRunner runs the real git, so the cases hold for what git answers.
type gitRunner struct{ failOn string }

func (g gitRunner) Output(ctx context.Context, dir, name string, args ...string) (string, error) {
	if g.failOn != "" && len(args) > 0 && args[0] == g.failOn {
		return "", fmt.Errorf("%s %s: exit status 128", name, g.failOn)
	}
	cmd := exec.CommandContext(ctx, name, args...) //nolint:gosec // G204: git on this test's own fixture
	cmd.Dir = dir
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %v: %w: %s", args, err, errb.String())
	}
	return out.String(), nil
}

// fixture is an origin and the factory clone made from it.
type fixture struct {
	t             *testing.T
	origin, clone string
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	for _, kv := range os.Environ() {
		if k, _, _ := strings.Cut(kv, "="); strings.HasPrefix(k, "GIT_") {
			t.Setenv(k, "") // recorded, so it comes back after the test
			if err := os.Unsetenv(k); err != nil {
				t.Fatal(err)
			}
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	for _, who := range []string{"AUTHOR", "COMMITTER"} {
		t.Setenv("GIT_"+who+"_NAME", "t")
		t.Setenv("GIT_"+who+"_EMAIL", "t@example.invalid")
	}
	d := t.TempDir()
	f := &fixture{t: t, origin: filepath.Join(d, "origin"), clone: filepath.Join(d, "clone")}
	f.git(d, "init", "-q", "-b", "main", f.origin)
	f.commit("internal/x/x.go", "one")
	f.git(d, "clone", "-q", f.origin, f.clone)
	return f
}

func (f *fixture) git(dir string, args ...string) string {
	f.t.Helper()
	out, err := gitRunner{}.Output(context.Background(), dir, "git", args...)
	if err != nil {
		f.t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

// commit writes path at origin's checked-out branch and returns the commit.
func (f *fixture) commit(path, body string) string {
	f.t.Helper()
	p := filepath.Join(f.origin, path)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body+"\n"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.git(f.origin, "add", "-A")
	f.git(f.origin, "commit", "-q", "-m", path)
	return f.git(f.origin, "rev-parse", "HEAD")
}

func (f *fixture) head() string { f.t.Helper(); return f.git(f.origin, "rev-parse", "HEAD") }

func (f *fixture) check(commit string) error {
	f.t.Helper()
	return FetchAndCheck(context.Background(), gitRunner{}, f.clone, commit)
}

func TestFreshBinaryPasses(t *testing.T) {
	f := newFixture(t)
	built := f.head()
	if err := f.check(built); err != nil {
		t.Fatalf("built from main's tip: %v", err)
	}
	f.commit("docs/a.md", "x")
	f.commit("scripts/internal/a.sh", "x")
	f.commit("cmdx/a.go", "x")
	f.commit("factory.yaml", "x")
	if err := f.check(built); err != nil {
		t.Fatalf("main moved, no Go path changed: %v", err)
	}
	f.git(f.origin, "checkout", "-q", "-b", "work")
	ahead := f.commit("internal/x/x.go", "ahead")
	f.git(f.clone, "fetch", "-q", "origin", "work")
	if err := f.check(ahead); err != nil {
		t.Fatalf("a branch that contains main isn't older: %v", err)
	}
}

func TestStaleBinaryIsRefusedNamingBothCommits(t *testing.T) {
	for _, p := range []string{"cmd/factory/main.go", "internal/x/x.go", "internal/new/n.go", "go.mod", "go.sum", "Internal/x/y.go", "GO.SUM"} {
		t.Run(p, func(t *testing.T) {
			f := newFixture(t)
			built := f.head()
			last := f.commit(p, "two")
			f.commit("docs/a.md", "x") // main's tip is not its last Go change
			err := f.check(built)
			if !errors.Is(err, ErrStale) {
				t.Fatalf("got %v, want ErrStale", err)
			}
			for _, want := range []string{built, last, "make install in " + f.clone} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("%q doesn't name %q", err, want)
				}
			}
		})
	}
}

// A binary built on a branch that was then squash-merged: main's commit is
// another one, so it is refused until make install.
func TestBranchBehindMainIsStale(t *testing.T) {
	f := newFixture(t)
	f.git(f.origin, "checkout", "-q", "-b", "work")
	built := f.commit("internal/x/x.go", "work")
	f.git(f.clone, "fetch", "-q", "origin", "work")
	f.git(f.origin, "checkout", "-q", "main")
	f.commit("internal/y/y.go", "main")
	if err := f.check(built); !errors.Is(err, ErrStale) {
		t.Fatalf("got %v, want ErrStale", err)
	}
}

// Everything that can't be told is a refusal (K1).
func TestUnknownIsRefused(t *testing.T) {
	f := newFixture(t)
	built := f.head()
	for name, commit := range map[string]string{
		"no stamp": "", "outside git": "unknown", "uncommitted Go changes": built + "-dirty",
		"a short id": built[:12], "a ref": "main", "an option": "--all", "a commit the clone lacks": strings.Repeat("a", 40),
	} {
		t.Run(name, func(t *testing.T) {
			err := f.check(commit)
			if !errors.Is(err, ErrUnknown) || !strings.Contains(err.Error(), "make install in "+f.clone) {
				t.Fatalf("got %v, want ErrUnknown naming make install", err)
			}
		})
	}
	for _, sub := range []string{"fetch", "rev-parse", "rev-list"} {
		t.Run("git "+sub+" fails", func(t *testing.T) {
			if err := FetchAndCheck(context.Background(), gitRunner{failOn: sub}, f.clone, built); !errors.Is(err, ErrUnknown) {
				t.Fatalf("got %v, want ErrUnknown", err)
			}
		})
	}
	t.Run("no origin/main", func(t *testing.T) {
		f.git(f.clone, "update-ref", "-d", "refs/remotes/origin/main")
		if err := Check(context.Background(), gitRunner{}, f.clone, built); !errors.Is(err, ErrUnknown) {
			t.Fatalf("got %v, want ErrUnknown", err)
		}
	})
}
