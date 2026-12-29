package scratchclone

import (
	"context"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// #290. Real git repos in temp folders: a bare origin, the source clone, and
// the scratch folder.

func g(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := tryGit(t, dir, args...)
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return out
}

func tryGit(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "commit.gpgsign=false"}, args...)...) //nolint:gosec,noctx // G204: git, a test's own arguments
	out, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(out)), err
}

func put(t *testing.T, path, text string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), mode); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, dir, name string) string {
	t.Helper()
	put(t, filepath.Join(dir, name), name+"\n", 0o600)
	g(t, dir, "add", "-A")
	g(t, dir, "commit", "-q", "-m", "c "+name)
	return g(t, dir, "rev-parse", "HEAD")
}

type repos struct{ origin, src, scratch, main string }

// fixture: src's main is one commit ahead of origin's, so a clone that took
// src's branches for origin's shows it. src has the hooks folder in its tree
// when hook is not "".
func fixture(t *testing.T, hook string) repos {
	t.Helper()
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.invalid", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.invalid"} {
		t.Setenv(k, v)
	}
	root := t.TempDir()
	r := repos{origin: filepath.Join(root, "origin.git"), src: filepath.Join(root, "src"), scratch: filepath.Join(root, "scratch")}
	for _, d := range []string{r.src, r.scratch} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	g(t, root, "init", "-q", "--bare", "-b", "main", r.origin)
	g(t, r.src, "init", "-q", "-b", "main")
	g(t, r.src, "remote", "add", "origin", r.origin)
	if hook != "" {
		put(t, filepath.Join(r.src, ".githooks", "pre-push"), hook, 0o700)
	}
	r.main = commit(t, r.src, "a.txt")
	g(t, r.src, "push", "-q", "--no-verify", "origin", "main")
	commit(t, r.src, "local-only.txt")
	return r
}

// tree is every path under dir with its mode, size and time.
func tree(t *testing.T, dir string) string {
	t.Helper()
	var b strings.Builder
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		fi, err := d.Info()
		if err != nil {
			return err
		}
		b.WriteString(p + " " + fi.Mode().String() + " " + fi.ModTime().String() + "\n")
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

func newClone(t *testing.T, r repos) string {
	t.Helper()
	dir := filepath.Join(r.scratch, "7", "wt")
	if err := New(context.Background(), r.src, dir, r.main); err != nil {
		t.Fatal(err)
	}
	return dir
}

// Done-when 1 and 2.
func TestNewIsACloneOfGitHubNotAWorktree(t *testing.T) {
	r := fixture(t, "")
	before := tree(t, filepath.Join(r.src, ".git"))
	dir := newClone(t, r)
	commit(t, dir, "work.txt")
	if after := tree(t, filepath.Join(r.src, ".git")); after != before {
		t.Errorf("the source's git folder changed:\n%s\n---\n%s", before, after)
	}
	if fi, err := os.Stat(filepath.Join(dir, ".git")); err != nil || !fi.IsDir() {
		t.Errorf("not a clone of its own: %v", err)
	}
	if n := len(strings.Split(g(t, r.src, "worktree", "list"), "\n")); n != 1 {
		t.Errorf("the source lists %d worktrees", n)
	}
	if u := g(t, dir, "remote", "get-url", "origin"); u != r.origin {
		t.Errorf("origin is %s, want %s", u, r.origin)
	}
	if got := g(t, dir, "rev-parse", "origin/main"); got != r.main {
		t.Errorf("origin/main is %s, want GitHub's %s, not the source's local main", got, r.main)
	}
	if got := g(t, dir, "rev-parse", "HEAD~1"); got != r.main {
		t.Errorf("the checkout started at %s, want %s", got, r.main)
	}
	if b := g(t, dir, "for-each-ref", "--format=%(refname)", "refs/heads"); b != "" {
		t.Errorf("local branches came along: %s", b)
	}
}

// Done-when 3: a real push, with a hook that refuses and one that passes.
func TestAPushFromTheCloneRunsTheHook(t *testing.T) {
	hook := "#!/bin/sh\necho ran >>\"$HOOK_LOG\"\nexit \"$HOOK_EXIT\"\n"
	for _, c := range []struct{ name, exit string }{{"a failing hook stops the push", "1"}, {"a passing hook lets it through", "0"}} {
		t.Run(c.name, func(t *testing.T) {
			r := fixture(t, hook) // src never ran `make hooks`: the clone has them on all the same
			dir := newClone(t, r)
			log := filepath.Join(r.scratch, "log")
			t.Setenv("HOOK_LOG", log)
			t.Setenv("HOOK_EXIT", c.exit)
			commit(t, dir, "work.txt")
			out, err := tryGit(t, dir, "push", "-q", "origin", "HEAD:refs/heads/x")
			if b, _ := os.ReadFile(log); string(b) != "ran\n" { //nolint:gosec // G304: a test's own file
				t.Errorf("the hook ran %q times", b)
			}
			_, rerr := tryGit(t, r.origin, "rev-parse", "--verify", "refs/heads/x")
			if pushed := err == nil && rerr == nil; pushed != (c.exit == "0") {
				t.Errorf("pushed %v: %s", pushed, out)
			}
		})
	}
}

// A repo with no .githooks folder keeps the hooks its own clone runs.
func TestARepoWithoutTheFolderKeepsItsHooks(t *testing.T) {
	r := fixture(t, "")
	put(t, filepath.Join(r.src, ".git", "hooks", "pre-push"), "#!/bin/sh\nexit 1\n", 0o700)
	dir := newClone(t, r)
	commit(t, dir, "work.txt")
	if out, err := tryGit(t, dir, "push", "-q", "origin", "HEAD:refs/heads/x"); err == nil {
		t.Errorf("the source's hook didn't run: %s", out)
	}
}

func TestNewRefuses(t *testing.T) {
	r := fixture(t, "")
	dir := filepath.Join(r.scratch, "taken")
	put(t, filepath.Join(dir, "keep"), "x", 0o600)
	if err := New(context.Background(), r.src, dir, r.main); err == nil {
		t.Error("a folder that is there already was used")
	}
	if _, err := os.Stat(filepath.Join(dir, "keep")); err != nil {
		t.Errorf("its content is gone: %v", err)
	}
	half := filepath.Join(r.scratch, "half")
	if err := New(context.Background(), r.src, half, "no-such-rev"); err == nil {
		t.Error("a revision that isn't there passed")
	}
	if _, err := os.Lstat(half); !os.IsNotExist(err) {
		t.Errorf("a half-made clone was left: %v", err)
	}
	g(t, r.src, "remote", "remove", "origin")
	if err := New(context.Background(), r.src, half, r.main); err == nil {
		t.Error("a source with no origin passed: the clone would push to the source")
	}
}

// Review 1 F2: an exported GIT_DIR points git at another repo, and origin/HEAD
// would name the source's local default branch.
func TestNewIgnoresTheCallersGitVariables(t *testing.T) {
	r := fixture(t, "")
	t.Setenv("GIT_DIR", filepath.Join(t.TempDir(), "nowhere"))
	dir := filepath.Join(r.scratch, "7", "wt")
	if err := New(context.Background(), r.src, dir, r.main); err != nil {
		t.Fatalf("GIT_DIR reached git: %v", err)
	}
	if b, err := os.ReadFile(filepath.Join(dir, ".git", "refs", "remotes", "origin", "HEAD")); err == nil {
		t.Errorf("the clone has origin/HEAD: %s", b)
	}
}

// Done-when 4.
func TestRemove(t *testing.T) {
	gone := func(p string) bool { _, err := os.Lstat(p); return os.IsNotExist(err) }
	for _, c := range []struct {
		name  string
		setup func(t *testing.T, r repos) string
		want  string // "" is removed; else what the refusal says
	}{
		{"clean and pushed", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			commit(t, dir, "work.txt")
			g(t, dir, "push", "-q", "origin", "HEAD:refs/heads/x")
			return dir
		}, ""},
		{"a commit not on origin", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			commit(t, dir, "work.txt")
			return dir
		}, "not on origin"},
		{"a commit only on a local branch", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			g(t, dir, "checkout", "-q", "-b", "side")
			commit(t, dir, "work.txt")
			g(t, dir, "checkout", "-q", "--detach", r.main)
			return dir
		}, "not on origin"},
		{"a commit left behind on a detached HEAD", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			commit(t, dir, "work.txt")
			g(t, dir, "checkout", "-q", "--detach", r.main)
			return dir
		}, "not on origin"},
		{"a stash", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			put(t, filepath.Join(dir, "a.txt"), "changed\n", 0o600)
			g(t, dir, "stash", "-q")
			return dir
		}, "not on origin"},
		{"an untracked file", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			put(t, filepath.Join(dir, "new.txt"), "x", 0o600)
			return dir
		}, "uncommitted"},
		{"an untracked file, with git set to hide them", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			g(t, dir, "config", "status.showUntrackedFiles", "no")
			put(t, filepath.Join(dir, "new.txt"), "x", 0o600)
			return dir
		}, "uncommitted"},
		// Review 1 F1: what git ignores, a log or a local settings file, exists nowhere else.
		{"a file git ignores", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			put(t, filepath.Join(dir, ".git", "info", "exclude"), "*.log\n", 0o600)
			put(t, filepath.Join(dir, "red.log"), "x", 0o600)
			return dir
		}, "git ignores"},
		{"a file git ignores, in an ignored folder", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			put(t, filepath.Join(dir, ".git", "info", "exclude"), "/bin/\n", 0o600)
			put(t, filepath.Join(dir, "bin", "factory"), "x", 0o700)
			put(t, filepath.Join(dir, "bin", "notes"), "x", 0o600)
			return dir
		}, "git ignores"},
		{"only the binary make install builds", func(t *testing.T, r repos) string {
			t.Helper()
			dir := newClone(t, r)
			put(t, filepath.Join(dir, ".git", "info", "exclude"), "/bin/\n", 0o600)
			put(t, filepath.Join(dir, "bin", "factory"), "x", 0o700)
			return dir
		}, ""},
		{"a source tag that no origin branch has", func(t *testing.T, r repos) string {
			t.Helper()
			g(t, r.src, "tag", "local-tag")
			return newClone(t, r)
		}, ""},
		{"a source tag named like its branch", func(t *testing.T, r repos) string {
			t.Helper()
			g(t, r.src, "tag", "main")
			return newClone(t, r)
		}, ""},
		{"a clone the factory didn't make", func(t *testing.T, r repos) string {
			t.Helper()
			dir := filepath.Join(r.scratch, "by-hand")
			g(t, r.scratch, "clone", "-q", r.origin, dir)
			return dir
		}, "didn't make"},
		{"a factory clone that was moved or copied", func(t *testing.T, r repos) string {
			t.Helper()
			to := filepath.Join(r.scratch, "moved")
			if err := os.Rename(newClone(t, r), to); err != nil {
				t.Fatal(err)
			}
			return to
		}, "didn't make"},
		{"outside the scratch folder", func(t *testing.T, r repos) string {
			t.Helper()
			dir := filepath.Join(filepath.Dir(r.scratch), "elsewhere")
			if err := New(context.Background(), r.src, dir, r.main); err != nil {
				t.Fatal(err)
			}
			return dir
		}, "not in the scratch folder"},
		{"a link in the scratch folder to the source clone", func(t *testing.T, r repos) string {
			t.Helper()
			l := filepath.Join(r.scratch, "link")
			if err := os.Symlink(r.src, l); err != nil {
				t.Fatal(err)
			}
			return l
		}, "not in the scratch folder"},
		{"the scratch folder itself", func(_ *testing.T, r repos) string { return r.scratch }, "not in the scratch folder"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := fixture(t, "")
			dir := c.setup(t, r)
			err := Remove(context.Background(), r.scratch, dir)
			switch {
			case c.want == "" && (err != nil || !gone(dir)):
				t.Errorf("not removed: %v", err)
			case c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)):
				t.Errorf("err %v, want one saying %q", err, c.want)
			case c.want != "" && gone(dir):
				t.Error("removed all the same")
			}
			if g(t, r.src, "rev-parse", "HEAD~1") != r.main {
				t.Error("the source clone changed")
			}
		})
	}
}
