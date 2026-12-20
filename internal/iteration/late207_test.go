package iteration

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #207: stages.execute.late_checks names checks execute's CI wait doesn't
// hold for (test-macos, whose runner queue stalls); ci-green at execute
// passes them to merge-checks as --late, every other stage passes none.

const lateYAML = `stages:
  execute:
    retry_budget: 2
    late_checks: [test-macos]
    exit: [gate-pass, ci-green]
  review:
    exit: [review-on-head, no-open-blocking, ci-green]
`

func TestReadConfigLateChecks(t *testing.T) {
	c, err := ReadConfig(writeYAML(t, lateYAML))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Late, ",") != "test-macos" {
		t.Fatalf("late %q, want [test-macos]", c.Late)
	}
	// A GitHub check name may hold spaces: one argument, as given.
	if c, err = ReadConfig(writeYAML(t, strings.Replace(lateYAML, "[test-macos]", `[test-macos, "Unit Tests"]`, 1))); err != nil || strings.Join(c.Late, ",") != "test-macos,Unit Tests" {
		t.Fatalf("a name with a space: late %q err %v", c.Late, err)
	}
	// Not configured is a decided state: no late checks.
	if c, err = ReadConfig(writeYAML(t, goodYAML)); err != nil || len(c.Late) != 0 {
		t.Fatalf("no late_checks: late %q err %v, want none", c.Late, err)
	}
	bad := map[string]string{
		"not a list":            strings.Replace(lateYAML, "[test-macos]", "test-macos", 1),
		"an empty name":         strings.Replace(lateYAML, "[test-macos]", `[test-macos, ""]`, 1),
		"a non-string item":     strings.Replace(lateYAML, "[test-macos]", "[test-macos, 3]", 1),
		"a null item":           strings.Replace(lateYAML, "[test-macos]", "[test-macos, ~]", 1),
		"a map item":            strings.Replace(lateYAML, "[test-macos]", "[{name: test-macos}]", 1),
		"a name twice":          strings.Replace(lateYAML, "[test-macos]", "[test-macos, test-macos]", 1),
		"a name with a newline": strings.Replace(lateYAML, "[test-macos]", `["test-macos\n"]`, 1),
		"a name with a tab":     strings.Replace(lateYAML, "[test-macos]", `["test-macos\t"]`, 1),
		"a name like a flag":    strings.Replace(lateYAML, "[test-macos]", `["--wait"]`, 1),
		"null":                  strings.Replace(lateYAML, "[test-macos]", "~", 1),
		"on review":             strings.Replace(lateYAML, "    exit: [review-on-head", "    late_checks: [test-macos]\n    exit: [review-on-head", 1),
	}
	for name, body := range bad {
		_, err := ReadConfig(writeYAML(t, body))
		if err == nil {
			t.Errorf("%s: no error", name)
		} else if !strings.Contains(err.Error(), "late_checks") {
			t.Errorf("%s: error doesn't name late_checks: %v", name, err)
		}
	}
}

// The factory's own factory.yaml names test-macos late (#207).
func TestFactoryYAMLLateChecks(t *testing.T) {
	c, err := ReadConfig("../../factory.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(c.Late, ",") != "test-macos" {
		t.Fatalf("late %q, want [test-macos]", c.Late)
	}
}

// ci-green at execute gets the late checks; at review it gets none.
func TestCIGreenLateOnlyAtExecute(t *testing.T) {
	for _, c := range []struct{ stage, want string }{{"execute", "test-macos"}, {"review", ""}} {
		f := newFixture(t)
		f.yaml = writeYAML(t, lateYAML)
		if code, out, errs := f.run(t, base(f, c.stage, shaA)...); code != 0 {
			t.Fatalf("%s: code %d out %q err %q", c.stage, code, out, errs)
		}
		if len(f.s.ciLate) != 1 || strings.Join(f.s.ciLate[0], ",") != c.want {
			t.Fatalf("%s: ci-green got late %q, want [%s]", c.stage, f.s.ciLate, c.want)
		}
	}
}

// Exec.CI passes each late name as --late NAME; a "pending (late)" line is
// not a failing name, so the #206 state passes ci-green at execute.
func TestExecCILate(t *testing.T) {
	sum := "merge-checks: o/r@" + shaA + ": 5 passed (0 accepted), 0 pending, 0 failed; late: test-macos\n"
	c := fakeClone(t, "go\tpassed\t-\tsuccess\ntest-macos\tpending (late)\t-\tqueued/-\n"+sum, 0)
	rec := filepath.Join(t.TempDir(), "args")
	p := filepath.Join(c, "scripts", "merge-checks.sh")
	body := "#!/usr/bin/env bash\nprintf '%s\\n' \"$*\" >\"$REC\"\nprintf '%s' \"$OUT\"\nexit 0\n"
	if err := os.WriteFile(p, []byte(body), 0o700); err != nil { //nolint:gosec // G306: a test script must run
		t.Fatal(err)
	}
	t.Setenv("REC", rec)
	ok, failing, err := Exec{Clone: c}.CI("o/r", shaA, []string{"test-macos"})
	if err != nil || !ok || len(failing) != 0 {
		t.Fatalf("ok=%v failing=%q err=%v", ok, failing, err)
	}
	b, _ := os.ReadFile(rec) //nolint:gosec // G304: the test's own record
	if got := strings.TrimSpace(string(b)); got != "o/r "+shaA+" --late test-macos" {
		t.Fatalf("merge-checks args %q", got)
	}
	if n := CIFailing("test-macos\tpending (late)\t-\tqueued/-\n"); len(n) != 0 {
		t.Fatalf("a late pending line read as failing: %q", n)
	}
}
