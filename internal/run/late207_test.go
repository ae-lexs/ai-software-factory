package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #207: execute's CI wait holds only for the checks not named in
// stages.execute.late_checks (test-macos, whose runner queue stalls); the
// merge waits for the required checks (#289). merge-checks.sh is a stub that plays the #206
// state: the Linux checks green, test-macos queued. With --late test-macos it
// is exit 0; without it, exit 3 (pending).

const yaml207 = `stages:
  execute:
    retry_budget: 2
    late_checks: [test-macos]
    exit: [gate-pass, ci-green]
  review:
    exit: [review-on-head, no-open-blocking]
`

// fixture207 is fixture201 with factory.yaml in the clone and that
// merge-checks stub. It returns the stub's argument record.
func fixture207(t *testing.T) (*Exec, Item, string, string, string) {
	t.Helper()
	e, it, head, rec := fixture201(t)
	if err := os.WriteFile(filepath.Join(e.Clone, "factory.yaml"), []byte(yaml207), 0o600); err != nil {
		t.Fatal(err)
	}
	args := filepath.Join(t.TempDir(), "mc.args")
	stub := `#!/bin/sh
echo "$*" >>"` + args + `"
prev=""
for a in "$@"; do
  [ "$prev" = --late ] && [ "$a" = test-macos ] && { echo "test-macos	pending (late)	-	queued/-"; exit 0; }
  prev="$a"
done
echo "test-macos	pending	-	queued/-"; echo "merge-checks: still pending" >&2; exit 3
`
	if err := os.WriteFile(filepath.Join(e.Clone, "scripts", "merge-checks.sh"), []byte(stub), 0o700); err != nil { //nolint:gosec // G306: a test's own stub script
		t.Fatal(err)
	}
	return e, it, head, rec, args
}

func calls(t *testing.T, args string) []string {
	t.Helper()
	b, _ := os.ReadFile(args) //nolint:gosec // G304: the test's own record
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// Execute's wait passes with test-macos still queued, and asks merge-checks
// to wait with test-macos late.
func TestExecuteWaitPassesWithMacOSQueued(t *testing.T) {
	e, it, head, _, args := fixture207(t)
	if err := e.WaitChecks(it, head); err != nil {
		t.Fatalf("execute's wait with test-macos queued: %v", err)
	}
	if c := calls(t, args); len(c) != 1 || c[0] != "o/r "+head+" --wait --late test-macos" {
		t.Fatalf("merge-checks calls %q", c)
	}
}

// #289 (orchestrator, 2026-12-28; replaces #207's "the merge waits for every
// check"): the merge leaves the checks to merge-eligible --wait, which waits
// for the required ones only. A queued test-macos that main doesn't require
// doesn't stop it, and a refusal from merge-eligible does.
func TestMergeLeavesTheChecksToMergeEligible(t *testing.T) {
	e, it, head, rec, args := fixture207(t) // test-macos is queued
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	asked := filepath.Join(t.TempDir(), "eligible.args")
	eligible := func(end string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(e.Clone, "scripts", "merge-eligible.sh"), []byte("#!/bin/sh\necho \"$*\" >>\""+asked+"\"\n"+end+"\n"), 0o700); err != nil { //nolint:gosec // G306: a test's own stub script
			t.Fatal(err)
		}
	}
	eligible("echo 'merge-eligible: no: required-checks: ci-pending:test-macos' >&2; exit 1")
	if err := e.Merge(it, head, nh); err == nil || !strings.Contains(err.Error(), "ci-pending:test-macos") || ghMerged(t, rec) {
		t.Fatalf("merge-eligible refused: err %v, merged %v", err, ghMerged(t, rec))
	}
	eligible("exit 0")
	if err := e.Merge(it, head, nh); err != nil || !ghMerged(t, rec) {
		t.Fatalf("merge-eligible said yes: err %v, merged %v", err, ghMerged(t, rec))
	}
	want := "--wait --manifest " + it.Path + " o/r#7 9 " + nh
	if c := calls(t, asked); len(c) != 2 || c[0] != want || c[1] != want {
		t.Fatalf("merge-eligible calls %q, want %q twice", c, want)
	}
	if _, err := os.Stat(args); err == nil {
		t.Fatalf("the merge read the checks itself: %q", calls(t, args))
	}
}

// A factory.yaml execute's wait can't read is a refusal, never a wait
// without late checks or a pass (K1).
func TestExecuteWaitRefusesAnUnreadableConfig(t *testing.T) {
	for name, body := range map[string]string{
		"absent":        "",
		"late not list": strings.Replace(yaml207, "[test-macos]", "test-macos", 1),
		"not YAML":      "stages: [",
		"no exit lists": "stages:\n  execute:\n    late_checks: [test-macos]\n",
	} {
		t.Run(name, func(t *testing.T) {
			e, it, head, _, args := fixture207(t)
			p := filepath.Join(e.Clone, "factory.yaml")
			if body == "" {
				_ = os.Remove(p)
			} else if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := e.WaitChecks(it, head); err == nil || !strings.Contains(err.Error(), "factory.yaml") {
				t.Fatalf("err %v, want a refusal naming factory.yaml", err)
			}
			if _, err := os.Stat(args); err == nil {
				t.Fatal("merge-checks ran on a config that can't be read")
			}
		})
	}
}
