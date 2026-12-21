package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// The second live check of #215 PR 2 (factory-fixture#5, 2026-12-21): the
// first factory run to reach review parked there. Review passed
// --root <run scratch>/<id> to factory review-folder, and review-folder
// refuses a root in the coordinator scratch (FACTORY_SCRATCH_ROOT), which its
// overlay denies to the reviewer: "REFUSED the review folder ... overlaps the
// coordinator scratch".

// reviewFolderStub makes bin/factory record its arguments and refuse, so
// Review stops right after the review-folder call.
func reviewFolderStub(t *testing.T, e *Exec, rec string) {
	t.Helper()
	stubs := map[string]string{
		filepath.Join(e.Clone, "bin", "factory"):                      "#!/bin/sh\necho factory \"$@\" >> " + rec + "\nexit 3\n",
		filepath.Join(e.Clone, "scripts", "public-artifact-check.sh"): "#!/bin/sh\necho clean\n",
	}
	for p, s := range stubs {
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stubs
			t.Fatal(err)
		}
	}
}

// withPR gives the item a pull request, as Head records after execute.
func withPR(t *testing.T, it Item) {
	t.Helper()
	k := filepath.Join(filepath.Dir(it.Path), "keys")
	if err := os.WriteFile(k, []byte(strings.Replace(read(t, k), "pr=null", "pr=https://github.com/o/r/pull/42", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
}

func rootArg(t *testing.T, rec string) string {
	t.Helper()
	for _, l := range strings.Split(read(t, rec), "\n") {
		if !strings.HasPrefix(l, "factory review-folder ") {
			continue
		}
		f := strings.Fields(l)
		for i, a := range f {
			if a == "--root" && i+1 < len(f) {
				return f[i+1]
			}
		}
	}
	return ""
}

// The third live check (factory-fixture#5 on dd93929): a run that starts at
// review (the item parked there in an earlier run) has no <run scratch>/<id>/
// yet, which only an execute in the same run made, and Review's write of the
// PR body there failed: "open .../5/pr-body-6862bef.md: no such file or
// directory". These tests start Review on a run with no such folder.
func TestReviewFolderRootIsOutsideTheRunScratch(t *testing.T) {
	e, it, rec := fixture215b(t, "docs: add a line", br201)
	e.ReviewRoot = t.TempDir()
	reviewFolderStub(t, e, rec)
	withPR(t, it)
	_, _, _ = e.Review(it, strings.Repeat("a", 40), "u")
	root := rootArg(t, rec)
	if root == "" {
		t.Fatalf("review-folder was not called with --root; calls:\n%s", read(t, rec))
	}
	if want := filepath.Join(e.ReviewRoot, "7"); root != want {
		t.Fatalf("--root %s, want %s (the run's review root, not its scratch %s)", root, want, e.Scratch)
	}
	if rel, err := filepath.Rel(e.Scratch, root); err == nil && !strings.HasPrefix(rel, "..") {
		t.Fatalf("--root %s is inside the run scratch %s", root, e.Scratch)
	}
}

func TestReviewWithNoReviewRootFailsClosed(t *testing.T) {
	e, it, rec := fixture215b(t, "docs: add a line", br201)
	reviewFolderStub(t, e, rec)
	withPR(t, it)
	_, _, err := e.Review(it, strings.Repeat("a", 40), "u")
	if err == nil || !strings.Contains(err.Error(), "review root") {
		t.Fatalf("Review with no review root: err %v, want a refusal naming the review root", err)
	}
	if root := rootArg(t, rec); root != "" {
		t.Fatalf("review-folder ran with --root %s and no review root", root)
	}
}

// The fourth live check (factory-fixture#5 on 9d8f7f8): a review root in the
// system temp folder was refused too, by run-attempt's sandbox, which denies
// the per-user temp folder (on Linux, /tmp itself) to the reviewer:
// "the working folder .../T/factory-review-.../out overlaps the denied root
// the per-user temp folder". So the root is made under the account's home,
// outside every root the sandbox denies.
func TestReviewRootIsMadeOutsideTheScratchRoot(t *testing.T) {
	started := time.Date(2026, 12, 21, 4, 24, 25, 0, time.UTC)
	scratch := t.TempDir()
	home := t.TempDir()
	t.Setenv("HOME", home)
	root, err := newReviewRoot(scratch, started)
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(home, ".cache", "ai-software-factory", "review")
	if filepath.Dir(root) != base || !strings.HasPrefix(filepath.Base(root), "run-20261221T042425Z-") {
		t.Fatalf("review root %s, want a new run-20261221T042425Z-* folder in %s", root, base)
	}
	if fi, serr := os.Stat(root); serr != nil || !fi.IsDir() {
		t.Fatalf("review root %s was not made: %v", root, serr)
	}
	// A home inside the scratch root is refused: review-folder would refuse
	// every review.
	t.Setenv("HOME", filepath.Join(scratch, "home"))
	if err = os.MkdirAll(filepath.Join(scratch, "home"), 0o750); err != nil {
		t.Fatal(err)
	}
	if got, rerr := newReviewRoot(scratch, started); rerr == nil || !strings.Contains(rerr.Error(), "FACTORY_SCRATCH_ROOT") {
		t.Fatalf("a home in the scratch root: got %q, err %v, want a refusal naming FACTORY_SCRATCH_ROOT", got, rerr)
	}
}

// The reviewer's run-attempt OUT holds the child's scratch, a sandbox write
// root, so it can't be in the coordinator scratch either: it is made in the
// review root, next to the handed set.
func TestReviewOutIsInTheReviewRoot(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	e.ReviewRoot = t.TempDir()
	out, err := e.reviewOut(it)
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(e.ReviewRoot, "7", "out-review-1"); out != want {
		t.Fatalf("review OUT %s, want %s", out, want)
	}
	if again, _ := e.reviewOut(it); again != filepath.Join(e.ReviewRoot, "7", "out-review-2") {
		t.Fatalf("the second review OUT is %s, want a new folder", again)
	}
}
