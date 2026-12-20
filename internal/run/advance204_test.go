package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #204 review 1 F1: where needs-gate-log says the item's repo needs no gate
// log, none is written, so Advance to review cites the head's CI; it cited
// gate-<head>.log, which manifest.sh refuses when the file is missing, and the
// item parked.

// fixture204 is fixture201 with this repo's own manifest.sh, schemas and
// factory.yaml in the factory clone, and a manifest at execute for repo.
// Stubs: artifact-check.sh (the real one needs Docker;
// gate-check-advance.test.sh runs advance with it), factory-config.sh, which
// locates the target clone, and bin/factory, which answers
// `manifest get M branch`.
func fixture204(t *testing.T, repo string) (*Exec, Item, string) {
	t.Helper()
	e, it, head, _ := fixture201(t)
	e.Repo = repo
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range []string{"scripts", "schemas"} {
		dst := filepath.Join(e.Clone, d)
		if err = os.RemoveAll(dst); err != nil {
			t.Fatal(err)
		}
		if err = os.CopyFS(dst, os.DirFS(filepath.Join(root, d))); err != nil {
			t.Fatal(err)
		}
	}
	fy, err := os.ReadFile(filepath.Join(root, "factory.yaml")) //nolint:gosec // G304: this repo's own factory.yaml
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(e.Clone, "bin"), 0o750); err != nil {
		t.Fatal(err)
	}
	tracker := filepath.Join(t.TempDir(), "tracker")
	manifest := `---
type: manifest
schema_version: 1
id: 7
title: "fixture"
stage: execute
issue: https://github.com/` + repo + `/issues/7
pr: null
branch: ` + br201 + `
repo: ` + repo + `
artifacts: []
stages:
  - name: execute
    entered: 2026-12-05T00:00:00Z
    left: null
    gate_evidence: null
updated: 2026-12-05T00:00:00Z
---

# Work item 7

## Log

| When (UTC) | Stage | Change |
|---|---|---|
`
	for p, s := range map[string]string{
		filepath.Join(e.Clone, "factory.yaml"):                 string(fy),
		filepath.Join(e.Clone, "scripts", "artifact-check.sh"): "#!/bin/sh\nexit 0\n",
		filepath.Join(e.Clone, "scripts", "factory-config.sh"): "#!/bin/sh\necho 'clone=" + e.RepoDir + "'\n",
		filepath.Join(e.Clone, "bin", "factory"):               "#!/bin/sh\n[ \"$1 $2 $4\" = 'manifest get branch' ] || exit 2\necho " + br201 + "\n",
		tracker:                                                "#!/bin/sh\nexit 0\n",
		it.Path:                                                manifest,
	} {
		if err := os.WriteFile(p, []byte(s), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own files and stub scripts
			t.Fatal(err)
		}
	}
	t.Setenv("FACTORY_TRACKER", tracker) // never the network
	return e, it, head
}

// An item in a repo with no gate targets goes from execute to review through
// the real manifest.sh: no gate log is written, and CI is the evidence.
func TestAdvanceToReviewWithNoGateTargets(t *testing.T) {
	for _, repo := range []string{"ae-lexs/factory-fixture", "ae-lexs/realtime-messaging-platform"} {
		t.Run(repo, func(t *testing.T) {
			e, it, head := fixture204(t, repo)
			if err := e.Gate(it, head); err != nil {
				t.Fatal(err)
			}
			if err := e.Advance(it, "review", head); err != nil {
				t.Fatalf("execute -> review in a repo with no gate targets: %v", err)
			}
			b, err := os.ReadFile(it.Path)
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range []string{"\nstage: review\n", "\n    gate_evidence: https://github.com/" + repo + "/commit/" + head + "/checks\n"} {
				if !strings.Contains(string(b), want) {
					t.Errorf("the manifest has no %q:\n%s", want, b)
				}
			}
		})
	}
}

// A repo that lists gate targets still advances only on the head's gate log:
// with none in the work folder it is refused, and CI is never cited instead.
func TestAdvanceToReviewStillNeedsTheGateLog(t *testing.T) {
	e, it, head := fixture204(t, "ae-lexs/ai-software-factory")
	err := e.Advance(it, "review", head)
	if err == nil || !strings.Contains(err.Error(), "gate-"+head+".log") {
		t.Fatalf("err %v, want a refusal naming the missing gate log", err)
	}
	if b, _ := os.ReadFile(it.Path); !strings.Contains(string(b), "\nstage: execute\n") {
		t.Fatalf("the stage changed:\n%s", b)
	}
}

// A repo whose rule can't be read (here: not listed) is an error before
// anything moves: no branch, no advance (K1).
func TestAdvanceToReviewRefusesAnUnreadableRule(t *testing.T) {
	e, it, head := fixture204(t, "o/unlisted")
	err := e.Advance(it, "review", head)
	if err == nil || !strings.Contains(err.Error(), "needs-gate-log") {
		t.Fatalf("err %v, want needs-gate-log's refusal", err)
	}
	if b := localBranch(t, e); b != "" {
		t.Fatalf("the local branch was created at %s", b)
	}
	if b, _ := os.ReadFile(it.Path); !strings.Contains(string(b), "\nstage: execute\n") {
		t.Fatalf("the stage changed:\n%s", b)
	}
}
