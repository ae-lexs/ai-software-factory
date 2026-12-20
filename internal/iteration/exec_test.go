package iteration

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)...) //nolint:gosec,noctx // G204: git, a test's own arguments
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// repo is a git repo whose factory.yaml lists gate targets for o/r, with one
// commit holding docs/work/7/review.md.
func repo(t *testing.T) (string, string) {
	t.Helper()
	d := t.TempDir()
	gitT(t, d, "init", "-q", "-b", "main")
	_ = os.WriteFile(filepath.Join(d, "factory.yaml"), []byte("repos:\n  o/r:\n    gate: [test, lint]\n"), 0o600)
	_ = os.MkdirAll(filepath.Join(d, "docs", "work", "7"), 0o750)
	_ = os.WriteFile(filepath.Join(d, "docs", "work", "7", "review.md"), review("o/r#7", "findings: []\n"), 0o600)
	gitT(t, d, "add", "-A")
	gitT(t, d, "commit", "-q", "-m", "x")
	return d, gitT(t, d, "rev-parse", "HEAD")
}

func clone(t *testing.T) string {
	t.Helper()
	c, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestExecGate(t *testing.T) {
	r, sha := repo(t)
	e := Exec{Clone: clone(t)}
	work := t.TempDir()
	log := filepath.Join(work, "gate-"+sha+".log")
	write := func(body string) { _ = os.WriteFile(log, []byte(body), 0o600) }
	cases := []struct {
		name, body string
		pass       bool
		failing    string
	}{
		{"PASS with the listed targets", "gate-check: " + sha + "\ntargets: test lint\nok\ngate-check: PASS " + sha + "\n", true, ""},
		{"FAIL at a target", "gate-check: " + sha + "\ntargets: test lint\ngate-check: FAIL " + sha + " lint\n", false, "gate:lint"},
		{"PASS recorded for another SHA", "gate-check: " + shaB + "\ntargets: test lint\ngate-check: PASS " + shaB + "\n", false, "gate:invalid-log"},
		{"PASS with other targets (an override run)", "gate-check: " + sha + "\ntargets: test\ngate-check: PASS " + sha + "\n", false, "gate:invalid-log"},
		{"FAIL line for another SHA", "gate-check: " + sha + "\ntargets: test lint\ngate-check: FAIL " + shaB + " lint\n", false, "gate:invalid-log"},
		{"empty log", "", false, "gate:invalid-log"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			write(c.body)
			ok, failing, err := e.Gate(work, sha, r, "o/r")
			if err != nil || ok != c.pass || failing != c.failing {
				t.Fatalf("ok=%v failing=%q err=%v", ok, failing, err)
			}
		})
	}
	_ = os.Remove(log)
	if ok, failing, err := e.Gate(work, sha, r, "o/r"); ok || failing != "gate:no-log" || err != nil {
		t.Fatalf("no log: %v %q %v", ok, failing, err)
	}
	write("gate-check: " + sha + "\n")
	if _, _, err := (Exec{Clone: t.TempDir()}).Gate(work, sha, r, "o/r"); err == nil {
		t.Fatal("a missing gate-log.sh is not an error")
	}
}

func TestExecShowAndHasCommit(t *testing.T) {
	r, sha := repo(t)
	e := Exec{}
	if err := e.HasCommit(r, sha); err != nil {
		t.Fatal(err)
	}
	if err := e.HasCommit(r, shaA); err == nil {
		t.Fatal("an absent commit passed")
	}
	if b, found, err := e.Show(r, sha, "docs/work/7/review.md"); err != nil || !found || !strings.Contains(string(b), "o/r#7") {
		t.Fatalf("%q %v %v", b, found, err)
	}
	if _, found, err := e.Show(r, sha, "docs/work/8/review.md"); err != nil || found {
		t.Fatalf("absent path: %v %v", found, err)
	}
	// On disk but not committed: not on the head.
	_ = os.WriteFile(filepath.Join(r, "docs", "work", "7", "extra.md"), []byte("x"), 0o600)
	if _, found, _ := e.Show(r, sha, "docs/work/7/extra.md"); found {
		t.Fatal("an uncommitted file was read as on the head")
	}
}

// fakeClone is a clone whose scripts/merge-checks.sh prints out and exits code.
func fakeClone(t *testing.T, out string, code int) string {
	t.Helper()
	c := t.TempDir()
	_ = os.MkdirAll(filepath.Join(c, "scripts"), 0o750)
	body := "#!/usr/bin/env bash\nprintf '%s' \"$OUT\"\nexit " + strconv.Itoa(code) + "\n"
	p := filepath.Join(c, "scripts", "merge-checks.sh")
	_ = os.WriteFile(p, []byte(body), 0o700) //nolint:gosec // G306: a test script must run
	t.Setenv("OUT", out)
	return c
}

func TestExecCI(t *testing.T) {
	sum := "merge-checks: o/r@" + shaA + ": 1 passed (0 accepted), 0 pending, 0 failed\n"
	cases := []struct {
		name    string
		out     string
		code    int
		pass    bool
		failing string
		err     bool
	}{
		{"all passed", "lint\tpassed\t2026-12-12T00:00:00Z\tsuccess\n" + sum, 0, true, "", false},
		{"accepted flake", "test\tACCEPTED\t-\tsuccess\n" + sum, 0, true, "", false},
		{"one failed", "lint\tFAILED\t-\tfailure\ntest\tpassed\t-\tsuccess\n" + sum, 1, false, "ci:lint", false},
		{"failed then passed", "lint\tFAILED-THEN-PASSED\t-\tsuccess\n" + sum, 1, false, "ci:lint", false},
		{"pending", "go\tpending\t-\tin_progress\n" + sum, 3, false, "ci-pending:go", false},
		{"no check runs yet", "merge-checks: o/r@x: 0 passed (0 accepted), 0 pending, 0 failed; no check runs yet\n", 3, false, "ci-pending:no-check-runs", false},
		{"exit 1 with no line read", sum, 1, false, "", false},
		{"exit 0 but a failed line", "lint\tFAILED\t-\tfailure\n" + sum, 0, false, "ci:lint", false},
		{"GitHub read failed", "", 2, false, "", true},
		{"killed", "", 9, false, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := Exec{Clone: fakeClone(t, c.out, c.code)}
			ok, failing, err := e.CI("o/r", shaA, nil)
			if (err != nil) != c.err || ok != c.pass || strings.Join(failing, ",") != c.failing {
				t.Fatalf("ok=%v failing=%q err=%v", ok, failing, err)
			}
		})
	}
}

// #204: Exec.NeedsGateLog runs the clone's scripts/manifest.sh needs-gate-log
// MANIFEST: exit 0 needs a log, 1 needs none, anything else (2, a crash, no
// script) is an error naming the output, never "needs none" (K1).
func TestExecNeedsGateLog(t *testing.T) {
	clone := t.TempDir()
	if err := os.MkdirAll(filepath.Join(clone, "scripts"), 0o750); err != nil {
		t.Fatal(err)
	}
	rec, codeFile := filepath.Join(t.TempDir(), "args"), filepath.Join(t.TempDir(), "code")
	stub := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + rec + "\necho 'needs-gate-log: said so' >&2\nexit $(cat " + codeFile + ")\n"
	if err := os.WriteFile(filepath.Join(clone, "scripts", "manifest.sh"), []byte(stub), 0o700); err != nil { //nolint:gosec // G306: a test's own stub script in its temp folder
		t.Fatal(err)
	}
	n, ok := any(Exec{Clone: clone}).(interface {
		NeedsGateLog(manifest string) (bool, error)
	})
	if !ok {
		t.Fatal("Exec has no NeedsGateLog (#204)")
	}
	m := filepath.Join(t.TempDir(), "manifest.md")
	for _, c := range []struct {
		code       string
		need, fail bool
	}{{"0", true, false}, {"1", false, false}, {"2", false, true}, {"3", false, true}, {"127", false, true}} {
		if err := os.WriteFile(codeFile, []byte(c.code), 0o600); err != nil {
			t.Fatal(err)
		}
		need, err := n.NeedsGateLog(m)
		if (err != nil) != c.fail || (!c.fail && need != c.need) {
			t.Fatalf("exit %s: need=%v err=%v", c.code, need, err)
		}
		if c.fail && !strings.Contains(err.Error(), "said so") {
			t.Fatalf("exit %s: the error doesn't carry the script's output: %v", c.code, err)
		}
		if b, _ := os.ReadFile(rec); string(b) != "needs-gate-log\n"+m+"\n" {
			t.Fatalf("exit %s: args %q", c.code, b)
		}
	}
	gone, _ := any(Exec{Clone: t.TempDir()}).(interface {
		NeedsGateLog(manifest string) (bool, error)
	})
	if gone != nil {
		if _, err := gone.NeedsGateLog(m); err == nil {
			t.Fatal("a missing manifest.sh is not an error")
		}
	}
}
