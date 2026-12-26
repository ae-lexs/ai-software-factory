package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// staleFixture is an origin, the factory clone made from it, and a worktree
// made from that clone as /factory-run makes one. built is the commit all
// three hold.
type staleFixture struct {
	t                       *testing.T
	origin, clone, worktree string
	built                   string
}

func newStaleFixture(t *testing.T) *staleFixture {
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
	f := &staleFixture{t: t, origin: filepath.Join(d, "origin"), clone: filepath.Join(d, "clone"), worktree: filepath.Join(d, "worktree")}
	f.git(d, "init", "-q", "-b", "main", f.origin)
	f.write(filepath.Join(f.origin, "factory.yaml"), "tooling:\n  factory:\n    version: 0.9.0\n")
	f.built = f.commit("internal/x/x.go")
	f.git(d, "clone", "-q", f.origin, f.clone)
	f.git(f.clone, "worktree", "add", "-q", "-b", "test/1-x", f.worktree, "origin/main")
	return f
}

func (f *staleFixture) git(dir string, args ...string) string {
	f.t.Helper()
	cmd := exec.CommandContext(context.Background(), "git", args...) //nolint:gosec // G204: git on this test's own fixture
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		f.t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func (f *staleFixture) write(path, body string) {
	f.t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		f.t.Fatal(err)
	}
}

// commit adds path to origin's main and returns the commit.
func (f *staleFixture) commit(path string) string {
	f.t.Helper()
	f.write(filepath.Join(f.origin, path), path+"\n")
	f.git(f.origin, "add", "-A")
	f.git(f.origin, "commit", "-q", "-m", path)
	return f.git(f.origin, "rev-parse", "HEAD")
}

// #265: `factory run` fetches before it compares. main moves on origin only, so
// the clone's own origin/main still says the binary is current. In the clone
// and in a worktree of it.
func TestRunRefusesAGoChangeTheCloneHasNotFetched(t *testing.T) {
	oldV, oldC := version, commit
	t.Cleanup(func() { version, commit = oldV, oldC })
	for _, in := range []string{"clone", "worktree"} {
		t.Run(in, func(t *testing.T) {
			f := newStaleFixture(t)
			dir := map[string]string{"clone": f.clone, "worktree": f.worktree}[in]
			version, commit = "0.9.0", f.built
			dryRun := func() (int, string) {
				var out, errb bytes.Buffer
				env := mapEnv{"FACTORY_CLONE": dir, "FACTORY_CONFIG": filepath.Join(f.origin, "none")}
				code := run(context.Background(), []string{"run", "--phase", "1", "--dry-run", "o/r"}, env, nil, &out, &errb)
				return code, errb.String()
			}
			if _, stderr := dryRun(); strings.Contains(stderr, "main's last Go change") {
				t.Fatalf("a current binary is refused: %s", stderr)
			}
			last := f.commit("internal/x/y.go")
			code, stderr := dryRun()
			if code != 3 || !strings.Contains(stderr, f.built) || !strings.Contains(stderr, last) {
				t.Fatalf("exit %d, stderr %q; want 3, naming %s and %s", code, stderr, f.built, last)
			}
		})
	}
}

// #265: `factory preflight` is given this binary's commit: a current binary is
// ready, and a stale one with the same pin is not.
func TestPreflightGetsTheCommit(t *testing.T) {
	oldV, oldC := version, commit
	t.Cleanup(func() { version, commit = oldV, oldC })
	f := newStaleFixture(t)
	d := t.TempDir()
	f.write(filepath.Join(d, "deny.txt"), "")
	f.write(filepath.Join(d, "config"), "FACTORY_REPOS=(\n  \"acme/app|"+d+"/work|/src/app\"\n)\nFACTORY_HOME=\""+f.clone+
		"\"\nFACTORY_AGENT_ACCOUNT=bot-account\nPUBLIC_ARTIFACT_DENY_FILE=\""+d+"/deny.txt\"\n")
	gh := filepath.Join(d, "bin", "gh")
	f.write(gh, "#!/bin/sh\necho bot-account\n")
	if err := os.Chmod(gh, 0o700); err != nil { //nolint:gosec // G302: a stand-in gh this test runs
		t.Fatal(err)
	}
	t.Setenv("PATH", filepath.Dir(gh)+string(os.PathListSeparator)+os.Getenv("PATH"))
	version, commit = "0.9.0", f.built
	preflight := func() (int, string) {
		var out, errb bytes.Buffer
		env := mapEnv{"FACTORY_CLONE": f.clone, "FACTORY_CONFIG": filepath.Join(d, "config"), "FACTORY_SESSION_ID": "s-1"}
		// Fields, not a literal: gosec G602 follows a one-item literal into args[1:]
		// and misses the length checks behind it.
		code := run(context.Background(), strings.Fields("preflight"), env, nil, &out, &errb)
		return code, errb.String()
	}
	if code, stderr := preflight(); code != 0 {
		t.Fatalf("a current binary: exit %d, stderr %q; want ready", code, stderr)
	}
	last := f.commit("cmd/factory/main.go")
	f.git(f.clone, "pull", "-q", "--ff-only")
	code, stderr := preflight()
	if code != 3 || !strings.Contains(stderr, f.built) || !strings.Contains(stderr, last) {
		t.Fatalf("a stale binary: exit %d, stderr %q; want 3, naming %s and %s", code, stderr, f.built, last)
	}
}
