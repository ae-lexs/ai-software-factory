package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #290: the item's working copy is a clone in the run's scratch folder, so
// making it needs no write in the target clone's git folder.
func TestTheItemWorksInAScratchClone(t *testing.T) {
	e, it, head, _ := fixture201(t)
	// The sandbox's refusal: .git/worktrees can't be made.
	if err := os.WriteFile(filepath.Join(e.RepoDir, ".git", "worktrees"), nil, 0o400); err != nil {
		t.Fatal(err)
	}
	w, err := e.worktree(it)
	if err != nil {
		t.Fatal(err)
	}
	if fi, serr := os.Stat(filepath.Join(w, ".git")); serr != nil || !fi.IsDir() {
		t.Errorf("%s is not a clone of its own: %v", w, serr)
	}
	if !strings.HasPrefix(w, e.Scratch+string(filepath.Separator)) {
		t.Errorf("%s is not in the run's scratch folder", w)
	}
	if got := g(t, w, "rev-parse", "HEAD"); got != head {
		t.Errorf("it starts at %s, want the branch's %s", got, head)
	}
	if got, want := g(t, w, "remote", "get-url", "origin"), g(t, e.RepoDir, "remote", "get-url", "origin"); got != want {
		t.Errorf("origin is %s, want %s", got, want)
	}
}

// The branch is read from origin, not from what the target clone last fetched.
func TestTheScratchCloneHasTheBranchOriginHas(t *testing.T) {
	e, it, _, _ := fixture201(t)
	other := filepath.Join(t.TempDir(), "other")
	g(t, e.RepoDir, "clone", "-q", "-b", br201, g(t, e.RepoDir, "remote", "get-url", "origin"), other)
	tip := commitFile(t, other, "c.txt", "c\n")
	g(t, other, "push", "-q", "origin", br201)
	w, err := e.worktree(it)
	if err != nil {
		t.Fatal(err)
	}
	if got := g(t, w, "rev-parse", "HEAD"); got != tip {
		t.Errorf("it starts at %s, want origin's %s", got, tip)
	}
}

// At the run's end a clone with nothing to lose goes, and one with work that
// isn't on origin stays and is named.
func TestCleanup(t *testing.T) {
	e, it, _, _ := fixture201(t)
	w, err := e.worktree(it)
	if err != nil {
		t.Fatal(err)
	}
	commitFile(t, w, "unpushed.txt", "x\n")
	if kept := e.Cleanup(); len(kept) != 1 || !strings.Contains(kept[0], w) || !strings.Contains(kept[0], "not on origin") {
		t.Errorf("kept %q, want the clone and why", kept)
	}
	if _, err = os.Stat(filepath.Join(w, "unpushed.txt")); err != nil {
		t.Errorf("unpushed work is gone: %v", err)
	}
	g(t, w, "push", "-q", "origin", "HEAD:refs/heads/"+br201)
	if kept := e.Cleanup(); len(kept) != 0 {
		t.Errorf("kept %q", kept)
	}
	if _, err = os.Lstat(w); !os.IsNotExist(err) {
		t.Errorf("the clone is still there: %v", err)
	}
	if _, err = os.Stat(e.RepoDir); err != nil {
		t.Errorf("the target clone: %v", err)
	}
}
