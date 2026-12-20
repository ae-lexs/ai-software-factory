package run

import (
	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Review 141d-1 F1: Exec.Gate must run gate-check.sh on the target repo's
// clone (--repo RepoDir); without it gate-check resolves the head SHA in the
// factory clone (its cwd) and never writes the item's gate log.
func TestReviewReproGateRunsOnTheTargetRepo(t *testing.T) {
	clone, repo, work := t.TempDir(), t.TempDir(), t.TempDir()
	rec := filepath.Join(t.TempDir(), "args")
	if err := os.MkdirAll(filepath.Join(clone, "scripts"), 0o750); err != nil {
		t.Fatal(err)
	}
	stub := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + rec + "\n"
	if err := os.WriteFile(filepath.Join(clone, "scripts", "gate-check.sh"), []byte(stub), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stub script in its temp folder
		t.Fatal(err)
	}
	// #204: the gate runs only where a gate log is needed; this repo needs one.
	if err := os.WriteFile(filepath.Join(clone, "scripts", "manifest.sh"), []byte("#!/bin/sh\nexit 0\n"), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stub script in its temp folder
		t.Fatal(err)
	}
	e := &Exec{Clone: clone, RepoDir: repo}
	if err := e.Gate(Item{ID: 7, Path: filepath.Join(work, "manifest.md")}, "abc"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(rec)
	if !strings.Contains(string(b), "--repo\n"+repo+"\n") {
		t.Fatalf("gate-check.sh args %q: no --repo %s (it runs in the factory clone)", b, repo)
	}
}

// Review 141d-1 F4: an item queued at review is merged under --agent-merge
// with no D9 check of its diff; a diff touching .github/workflows/ must stop
// the line before the review and the merge, as it does after execute.
func TestReviewReproReviewStageSkipsD9(t *testing.T) {
	f := newFake()
	f.q = one(8, "review")
	f.touched = []string{".github/workflows/ci.yaml"}
	f.iters = []Next{Done}
	r := Run(f, Opts{Phase: "2", Minutes: 600, AgentMerge: true})
	for _, c := range f.calls {
		if strings.HasPrefix(c, "merge") {
			t.Fatalf("merged a diff touching check configuration: stop %q, calls %q", r.Stop, f.calls)
		}
	}
}

// Review 141d-1 F3: the loop passes the path Exec.Prompt returned (factory-new
// prints the full path) as continues, and fill writes it verbatim, but
// session-check --attempt accepts only Continues = prompt-execute-<n> (the
// base name, no .md; templates/compiled-prompt.md), so every real
// continuation is refused.
func TestReviewReproContinuesIsTheBaseName(t *testing.T) {
	clone, work := t.TempDir(), t.TempDir()
	if err := os.MkdirAll(filepath.Join(clone, "scripts"), 0o750); err != nil {
		t.Fatal(err)
	}
	tpl, err := os.ReadFile(filepath.Join("..", "..", "templates", "compiled-prompt.md"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(work, "tpl.md"), tpl, 0o600); err != nil { //nolint:gosec // G703: a test's own temp folder
		t.Fatal(err)
	}
	stub := "#!/bin/sh\nn=$(ls " + work + " | grep -c '^prompt-execute-')\nn=$((n+1))\ncp " + work + "/tpl.md " + work + "/prompt-execute-$n.md\necho " + work + "/prompt-execute-$n.md\n"
	if err = os.WriteFile(filepath.Join(clone, "scripts", "factory-new.sh"), []byte(stub), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stub script in its temp folder
		t.Fatal(err)
	}
	e := &Exec{Clone: clone, Repo: "o/r", Reports: t.TempDir(), Phase: "2"}
	it := Item{ID: 7, Path: filepath.Join(work, "manifest.md")}
	p1, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	// What item() does after a review FAIL with Decide = continue.
	p2, err := e.Prompt(it, "u", p1)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p2)
	got := sessioncheck.Field(string(b), "Continues", "<continued prompt, or none>")
	if got != "prompt-execute-1" {
		t.Fatalf("Continues is %q; session-check --attempt wants %q", got, "prompt-execute-1")
	}
}

// Review 141d-1 F8: git diff --name-status reports a rename as
// R<score> OLD NEW; touched reads only NEW, so moving the workflow out of
// .github/workflows/ (CI off) or renaming a test file away is not caught.
func TestReviewReproTouchedRenames(t *testing.T) {
	for _, ns := range []string{
		"R100\t.github/workflows/ci.yaml\tdisabled/ci.yaml",
		"R100\tinternal/x/x_test.go\tinternal/x/x_test.go.off",
	} {
		if hit := touched(ns, ""); len(hit) == 0 {
			t.Errorf("%q: not caught", ns)
		}
	}
}
