package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #207: execute's CI wait holds only for the checks not named in
// stages.execute.late_checks (test-macos, whose runner queue stalls); the
// merge waits for every check. merge-checks.sh is a stub that plays the #206
// state: the Linux checks green, test-macos in the state file (queued,
// failure or success). With --late test-macos a queued macOS is exit 0;
// without it, exit 3 (pending).

const yaml207 = `stages:
  execute:
    retry_budget: 2
    late_checks: [test-macos]
    exit: [gate-pass, ci-green]
  review:
    exit: [review-on-head, no-open-blocking]
`

// fixture207 is fixture201 with factory.yaml in the clone and that
// merge-checks stub. It returns the state file and the stub's argument record.
func fixture207(t *testing.T) (*Exec, Item, string, string, string, string) {
	t.Helper()
	e, it, head, rec := fixture201(t)
	if err := os.WriteFile(filepath.Join(e.Clone, "factory.yaml"), []byte(yaml207), 0o600); err != nil {
		t.Fatal(err)
	}
	state, args := filepath.Join(t.TempDir(), "macos"), filepath.Join(t.TempDir(), "mc.args")
	stub := `#!/bin/sh
echo "$*" >>"` + args + `"
late=0; prev=""
for a in "$@"; do [ "$prev" = --late ] && [ "$a" = test-macos ] && late=1; prev="$a"; done
case "$(cat "` + state + `")" in
  success) echo "test-macos	passed	-	completed/success"; exit 0 ;;
  failure) echo "test-macos	FAILED	-	completed/failure"; exit 1 ;;
  queued) if [ $late = 1 ]; then echo "test-macos	pending (late)	-	queued/-"; exit 0; fi
          echo "test-macos	pending	-	queued/-"; echo "merge-checks: still pending" >&2; exit 3 ;;
esac
exit 9
`
	if err := os.WriteFile(filepath.Join(e.Clone, "scripts", "merge-checks.sh"), []byte(stub), 0o700); err != nil { //nolint:gosec // G306: a test's own stub script
		t.Fatal(err)
	}
	setMacOS(t, state, "queued")
	return e, it, head, rec, state, args
}

func setMacOS(t *testing.T, state, v string) {
	t.Helper()
	if err := os.WriteFile(state, []byte(v+"\n"), 0o600); err != nil { //nolint:gosec // G703: the test's own state file
		t.Fatal(err)
	}
}

func calls(t *testing.T, args string) []string {
	t.Helper()
	b, _ := os.ReadFile(args) //nolint:gosec // G304: the test's own record
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

// Execute's wait passes with test-macos still queued, and asks merge-checks
// to wait with test-macos late.
func TestExecuteWaitPassesWithMacOSQueued(t *testing.T) {
	e, it, head, _, _, args := fixture207(t)
	if err := e.WaitChecks(it, head); err != nil {
		t.Fatalf("execute's wait with test-macos queued: %v", err)
	}
	if c := calls(t, args); len(c) != 1 || c[0] != "o/r "+head+" --wait --late test-macos" {
		t.Fatalf("merge-checks calls %q", c)
	}
}

// The merge refuses while test-macos is queued or failed, merges nothing,
// never passes --late; once test-macos is green it merges.
func TestMergeRefusesUntilMacOSIsGreen(t *testing.T) {
	e, it, head, rec, state, args := fixture207(t)
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"queued", "failure"} {
		setMacOS(t, state, s)
		if err := e.Merge(it, head, nh); err == nil {
			t.Fatalf("test-macos %s: the merge went ahead", s)
		}
		if ghMerged(t, rec) {
			t.Fatalf("test-macos %s: gh pr merge ran", s)
		}
	}
	setMacOS(t, state, "success")
	if err := e.Merge(it, head, nh); err != nil {
		t.Fatalf("test-macos green: %v", err)
	}
	if !ghMerged(t, rec) {
		t.Fatal("test-macos green: no gh pr merge")
	}
	for _, c := range calls(t, args) {
		if strings.Contains(c, "--late") {
			t.Fatalf("the merge passed --late: %q", c)
		}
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
			e, it, head, _, _, args := fixture207(t)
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
