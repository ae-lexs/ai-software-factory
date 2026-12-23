package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// #201: #141 review 2's N1 (the review committed on the branch tip, not the
// reviewed head) and N2 (Advance force-moved the local branch). Real git
// repos in temp folders; the factory's scripts and gh are stubs.

func g(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "commit.gpgsign=false"}, args...)...) //nolint:gosec,noctx // G204: git, a test's own arguments
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commitFile(t *testing.T, dir, path, text string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, path), []byte(text), 0o600); err != nil { //nolint:gosec // G703: a test's own temp repo
		t.Fatal(err)
	}
	g(t, dir, "add", "--", path)
	g(t, dir, "commit", "-q", "-m", "c "+path)
	return g(t, dir, "rev-parse", "HEAD")
}

const br201 = "fix/7-x"

// fixture201 is a bare origin, the target clone (RepoDir) with branch br201
// pushed at one commit past main, and a factory clone whose manifest.sh,
// merge-checks.sh and public-artifact-check.sh are stubs. gh is a stub on
// PATH that records its arguments. It returns the Exec, the item, the
// branch head, and the gh record file.
func fixture201(t *testing.T) (*Exec, Item, string, string) {
	t.Helper()
	for k, v := range map[string]string{"GIT_AUTHOR_NAME": "t", "GIT_AUTHOR_EMAIL": "t@example.invalid", "GIT_COMMITTER_NAME": "t", "GIT_COMMITTER_EMAIL": "t@example.invalid"} {
		t.Setenv(k, v)
	}
	root := t.TempDir()
	origin, repo, clone, bin, work := filepath.Join(root, "origin.git"), filepath.Join(root, "repo"), filepath.Join(root, "clone"), filepath.Join(root, "bin"), filepath.Join(root, "work")
	for _, d := range []string{repo, filepath.Join(clone, "scripts"), bin, work, filepath.Join(root, "scratch")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	g(t, root, "init", "-q", "--bare", "-b", "main", origin)
	g(t, repo, "init", "-q", "-b", "main")
	g(t, repo, "remote", "add", "origin", origin)
	commitFile(t, repo, "a.txt", "a\n")
	g(t, repo, "push", "-q", "origin", "main")
	g(t, repo, "checkout", "-q", "-b", br201)
	head := commitFile(t, repo, "b.txt", "b\n")
	g(t, repo, "push", "-q", "origin", br201)
	g(t, repo, "checkout", "-q", "main")
	g(t, repo, "branch", "-q", "-D", br201)
	rec := filepath.Join(root, "gh.rec")
	stubs := map[string]string{
		filepath.Join(clone, "scripts", "manifest.sh"):              "#!/bin/sh\ncase \"$1\" in get) case \"$3\" in branch) echo " + br201 + ";; pr) echo https://github.com/o/r/pull/9;; esac;; advance) echo advance \"$@\" >>" + rec + ";; esac\n",
		filepath.Join(clone, "scripts", "merge-checks.sh"):          "#!/bin/sh\nexit 0\n",
		filepath.Join(clone, "scripts", "public-artifact-check.sh"): "#!/bin/sh\nexit 0\n",
		filepath.Join(clone, "scripts", "merge-eligible.sh"):        "#!/bin/sh\nexit 0\n",
		filepath.Join(bin, "gh"):                                    "#!/bin/sh\necho gh \"$@\" >>" + rec + "\ncase \"$1 $2\" in 'pr view') echo body;; esac\n",
	}
	for p, s := range stubs {
		if err := os.WriteFile(p, []byte(s), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stub scripts
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	e := &Exec{AgentName: "t", AgentEmail: "t@users.noreply.github.com", Clone: clone, Repo: "o/r", RepoDir: repo, Scratch: filepath.Join(root, "scratch")}
	return e, Item{ID: 7, Path: filepath.Join(work, "manifest.md")}, head, rec
}

// pushAside pushes one more commit to origin's branch from a second clone:
// someone pushing while the reviewer runs, or after the review.
func pushAside(t *testing.T, e *Exec, path string) string {
	t.Helper()
	other := filepath.Join(t.TempDir(), "other")
	origin := g(t, e.RepoDir, "remote", "get-url", "origin")
	g(t, filepath.Dir(other), "clone", "-q", "-b", br201, origin, other)
	h := commitFile(t, other, path, "late\n")
	g(t, other, "push", "-q", "origin", br201)
	return h
}

func reviewFile(t *testing.T) string {
	t.Helper()
	f := filepath.Join(t.TempDir(), "review.md")
	if err := os.WriteFile(f, []byte("# review\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	return f
}

func ghMerged(t *testing.T, rec string) bool {
	t.Helper()
	b, _ := os.ReadFile(rec) //nolint:gosec // G304: the test's own record
	return strings.Contains(string(b), "gh pr merge")
}

// (a) The review commit sits on the reviewed head.
func TestReviewCommittedOnTheReviewedHead(t *testing.T) {
	e, it, head, _ := fixture201(t)
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	if p := g(t, e.RepoDir, "rev-parse", nh+"^"); p != head {
		t.Fatalf("the review commit's parent is %s, not the reviewed head %s", p, head)
	}
	g(t, e.RepoDir, "fetch", "-q", "origin", br201)
	if o := g(t, e.RepoDir, "rev-parse", "origin/"+br201); o != nh {
		t.Fatalf("origin's branch is %s, not the review commit %s", o, nh)
	}
}

// (a) A push while the reviewer ran: refused, nothing committed or pushed.
func TestReviewRefusedWhenTheBranchMovedDuringTheReview(t *testing.T) {
	e, it, head, _ := fixture201(t)
	late := pushAside(t, e, "late.txt")
	if _, err := e.commitReview(it, reviewFile(t), 1, head); err == nil || !strings.Contains(err.Error(), "moved") {
		t.Fatalf("commitReview on a branch that moved during the review: err %v, want a refusal naming the move", err)
	}
	g(t, e.RepoDir, "fetch", "-q", "origin", br201)
	if o := g(t, e.RepoDir, "rev-parse", "origin/"+br201); o != late {
		t.Fatalf("origin's branch is %s; the refusal must push nothing (want %s)", o, late)
	}
}

// (a) The happy path merges.
func TestMergeOfTheReviewCommitOnTheReviewedHead(t *testing.T) {
	e, it, head, rec := fixture201(t)
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Merge(it, head, nh); err != nil {
		t.Fatal(err)
	}
	if !ghMerged(t, rec) {
		t.Fatal("no gh pr merge")
	}
}

// (a) A commit pushed on top of the review commit: the merge refuses.
func TestMergeRefusedWhenTheBranchMovedAfterTheReview(t *testing.T) {
	e, it, head, rec := fixture201(t)
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	pushAside(t, e, "after.txt")
	if err := e.Merge(it, head, nh); err == nil {
		t.Fatal("merged with a commit on top of the review commit")
	}
	if ghMerged(t, rec) {
		t.Fatal("gh pr merge ran")
	}
}

// (a) The merged head must be the review commit on the reviewed head: a
// head two commits past the reviewed one, or a "review" commit touching
// another path, is refused.
func TestMergeRefusedWhenTheHeadIsNotOnlyTheReviewCommit(t *testing.T) {
	for _, c := range []struct{ name, path string }{
		{"another path", "b.txt"},
		{"another item's review", "docs/work/8/review.md"},
	} {
		t.Run(c.name, func(t *testing.T) {
			e, it, head, rec := fixture201(t)
			w := filepath.Join(t.TempDir(), "w")
			g(t, filepath.Dir(w), "clone", "-q", "-b", br201, g(t, e.RepoDir, "remote", "get-url", "origin"), w)
			if err := os.MkdirAll(filepath.Join(w, "docs", "work", "7"), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(w, "docs", "work", "7", "review.md"), []byte("r\n"), 0o600); err != nil { //nolint:gosec // G703: a test's own temp repo
				t.Fatal(err)
			}
			g(t, w, "add", "docs")
			nh := commitFile(t, w, c.path, "changed\n")
			g(t, w, "push", "-q", "origin", br201)
			if err := e.Merge(it, head, nh); err == nil {
				t.Fatalf("merged a review commit that also changes %s", c.path)
			}
			if ghMerged(t, rec) {
				t.Fatal("gh pr merge ran")
			}
		})
	}
	t.Run("two commits past the reviewed head", func(t *testing.T) {
		e, it, head, rec := fixture201(t)
		pushAside(t, e, "c.txt")
		g(t, e.RepoDir, "fetch", "-q", "origin", br201)
		mid := g(t, e.RepoDir, "rev-parse", "origin/"+br201)
		nh, err := e.commitReview(it, reviewFile(t), 1, mid)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.Merge(it, head, nh); err == nil {
			t.Fatal("merged a head whose parent is not the reviewed head")
		}
		if ghMerged(t, rec) {
			t.Fatal("gh pr merge ran")
		}
	})
}

func localBranch(t *testing.T, e *Exec) string {
	t.Helper()
	out, _ := exec.Command("git", "-C", e.RepoDir, "rev-parse", "--verify", "-q", "refs/heads/"+br201).Output() //nolint:gosec,noctx // G204: a test's own arguments
	return strings.TrimSpace(string(out))
}

// (b) A missing local branch is created at head.
func TestAdvanceCreatesAMissingBranch(t *testing.T) {
	e, it, head, _ := fixture201(t)
	if err := e.Advance(it, "review", head); err != nil {
		t.Fatal(err)
	}
	if b := localBranch(t, e); b != head {
		t.Fatalf("local branch %q, want %s", b, head)
	}
}

// (b) A branch behind head is fast-forwarded.
func TestAdvanceFastForwards(t *testing.T) {
	e, it, head, _ := fixture201(t)
	g(t, e.RepoDir, "branch", "-q", br201, head+"^")
	if err := e.Advance(it, "review", head); err != nil {
		t.Fatal(err)
	}
	if b := localBranch(t, e); b != head {
		t.Fatalf("local branch %q, want %s", b, head)
	}
}

// (b) N2: an unpushed local commit is never dropped.
func TestAdvanceRefusesToDropAnUnpushedCommit(t *testing.T) {
	e, it, head, rec := fixture201(t)
	g(t, e.RepoDir, "checkout", "-q", "-b", br201, head+"^")
	local := commitFile(t, e.RepoDir, "local.txt", "unpushed\n")
	g(t, e.RepoDir, "checkout", "-q", "main")
	err := e.Advance(it, "review", head)
	if err == nil || !strings.Contains(err.Error(), "fast-forward") {
		t.Fatalf("Advance over an unpushed commit: err %v, want a fast-forward refusal", err)
	}
	if b := localBranch(t, e); b != local {
		t.Fatalf("local branch %s, want the unpushed commit %s kept", b, local)
	}
	b, _ := os.ReadFile(rec) //nolint:gosec // G304: the test's own record
	if strings.Contains(string(b), "advance") {
		t.Fatal("manifest.sh advance ran after the refusal")
	}
}

// (b) A checked-out branch is never moved.
func TestAdvanceRefusesACheckedOutBranch(t *testing.T) {
	e, it, head, _ := fixture201(t)
	g(t, e.RepoDir, "checkout", "-q", "-b", br201, head+"^")
	err := e.Advance(it, "review", head)
	if err == nil || !strings.Contains(err.Error(), "checked out") {
		t.Fatalf("Advance of a checked-out branch: err %v, want a refusal naming it", err)
	}
	if b := localBranch(t, e); b != g(t, e.RepoDir, "rev-parse", head+"^") {
		t.Fatalf("the checked-out branch moved to %s", b)
	}
}

// (b) A checked-out branch already at head needs no move: it passes.
func TestAdvanceCheckedOutAtHeadPasses(t *testing.T) {
	e, it, head, _ := fixture201(t)
	g(t, e.RepoDir, "checkout", "-q", "-b", br201, head)
	if err := e.Advance(it, "review", head); err != nil {
		t.Fatal(err)
	}
}

// (b) Checked out in another worktree of the clone: refused too.
func TestAdvanceRefusesABranchCheckedOutInAWorktree(t *testing.T) {
	e, it, head, _ := fixture201(t)
	g(t, e.RepoDir, "branch", "-q", br201, head+"^")
	g(t, e.RepoDir, "worktree", "add", "-q", filepath.Join(t.TempDir(), "wt"), br201)
	if err := e.Advance(it, "review", head); err == nil || !strings.Contains(err.Error(), "checked out") {
		t.Fatalf("Advance of a branch checked out in a worktree: err %v", err)
	}
}

// Review 1 F1: a branch a worktree is rebasing or bisecting reads as
// detached in `worktree list`, and is still never moved.
func TestAdvanceRefusesABranchInARebaseOrBisect(t *testing.T) {
	for _, c := range []struct {
		name, says string
		op         func(t *testing.T, wt, main string)
	}{
		{"rebase", "being rebased", func(t *testing.T, wt, _ string) {
			t.Helper()
			_, _ = exec.Command("git", "-C", wt, "-c", "commit.gpgsign=false", "rebase", "-x", "false", "--root").CombinedOutput() //nolint:gosec,noctx // G204: a test's own arguments
		}},
		{"bisect", "being bisected", func(t *testing.T, wt, _ string) {
			t.Helper()
			g(t, wt, "bisect", "start")
		}},
	} {
		for _, where := range []string{"worktree", "main checkout"} {
			t.Run(c.name+" in the "+where, func(t *testing.T) {
				e, it, head, _ := fixture201(t)
				main := g(t, e.RepoDir, "rev-parse", "main")
				g(t, e.RepoDir, "branch", "-q", br201, head+"^")
				wt := e.RepoDir
				if where == "worktree" {
					wt = filepath.Join(t.TempDir(), "wt")
					g(t, e.RepoDir, "worktree", "add", "-q", wt, br201)
				} else {
					g(t, e.RepoDir, "checkout", "-q", br201)
				}
				c.op(t, wt, main)
				before := localBranch(t, e)
				if err := e.Advance(it, "review", head); err == nil || !strings.Contains(err.Error(), c.says) {
					t.Fatalf("Advance of a branch in a %s: err %v, want a refusal naming the %s", c.name, err, c.name)
				}
				if b := localBranch(t, e); b != before {
					t.Fatalf("the branch moved from %s to %s", before, b)
				}
			})
		}
	}
}

// Review 1 F4: a head the clone doesn't hold is refused with its own message,
// not "it would drop:" and an empty list.
func TestAdvanceNamesAHeadItCantCompare(t *testing.T) {
	e, it, head, _ := fixture201(t)
	g(t, e.RepoDir, "branch", "-q", br201, head+"^")
	err := e.Advance(it, "review", "1111111111111111111111111111111111111111")
	if err == nil || strings.Contains(err.Error(), "would drop") {
		t.Fatalf("Advance to a missing head: err %v, want a refusal that says it can't compare", err)
	}
}

// Review 1 F5: a review commit that deletes an earlier review file is not
// what commitReview makes, and is refused.
func TestMergeRefusesAReviewCommitThatDeletes(t *testing.T) {
	e, it, head, rec := fixture201(t)
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	nh2, err := e.commitReview(it, reviewFile(t), 2, nh)
	if err != nil {
		t.Fatal(err)
	}
	w := filepath.Join(t.TempDir(), "w")
	g(t, filepath.Dir(w), "clone", "-q", "-b", br201, g(t, e.RepoDir, "remote", "get-url", "origin"), w)
	g(t, w, "rm", "-q", "docs/work/7/review-1.md")
	g(t, w, "commit", "-q", "-m", "a review commit deleting review-1")
	g(t, w, "push", "-q", "origin", br201)
	del := g(t, w, "rev-parse", "HEAD")
	if err := e.Merge(it, nh2, del); err == nil {
		t.Fatal("merged a review commit that deletes an earlier review file")
	}
	if ghMerged(t, rec) {
		t.Fatal("gh pr merge ran")
	}
}
