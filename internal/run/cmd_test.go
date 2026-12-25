package run

import (
	"bytes"
	"strings"
	"testing"
)

// D10 and the flags: --minutes is required, no default; each refusal exits 2.
func TestMainUsage(t *testing.T) {
	for name, a := range map[string][]string{
		"no --minutes":           {"--phase", "2", "o/r"},
		"--minutes zero":         {"--phase", "2", "--minutes", "0", "o/r"},
		"--minutes not a number": {"--phase", "2", "--minutes", "1h", "o/r"},
		"no --phase":             {"--minutes", "60", "o/r"},
		"no repo":                {"--phase", "2", "--minutes", "60"},
		"two repos":              {"--phase", "2", "--minutes", "60", "o/r", "o/s"},
		"--phase twice":          {"--phase", "2", "--phase", "3", "--minutes", "60", "o/r"},
		"unknown flag":           {"--phase", "2", "--minutes", "60", "--fast", "o/r"},
		"--dry-run with minutes": {"--phase", "2", "--dry-run", "--minutes", "60", "o/r"},
		"--dry-run, agent-merge": {"--phase", "2", "--dry-run", "--agent-merge", "o/r"},
		"--phase with no value":  {"o/r", "--phase"},
	} {
		t.Run(name, func(t *testing.T) {
			var out, errb bytes.Buffer
			if code := Main(a, CmdOpts{}, &out, &errb); code != Usage || out.Len() != 0 {
				t.Fatalf("exit %d out %q err %q", code, out.String(), errb.String())
			}
		})
	}
	if _, err := parse([]string{"--phase", "2", "--minutes", "60", "--agent-merge", "o/r"}); err != nil {
		t.Fatal(err)
	}
	if r, err := parse([]string{"--phase", "2", "--dry-run", "o/r"}); err != nil || !r.dryRun {
		t.Fatal(r, err)
	}
}

// D9's heuristic over the diff.
func TestTouched(t *testing.T) {
	ns := "M\t.github/workflows/ci.yaml\nM\tinternal/run/run.go\nD\tinternal/x/x_test.go\nD\tscripts/tests/a.test.sh\nM\tMakefile\nR100\told.go\t.gitleaks.toml\nD\tinternal/x/x.go"
	y := "@@ -10 +10 @@\n-    gate: [test, lint]\n+    gate: [test]\n"
	got := strings.Join(touched(nameStatus(t, ns), y), ",")
	for _, w := range []string{".github/workflows/ci.yaml", "internal/x/x_test.go (deleted)", "scripts/tests/a.test.sh (deleted)", "Makefile", ".gitleaks.toml", "factory.yaml (gate:)"} {
		if !strings.Contains(got, w) {
			t.Fatalf("touched %q lacks %q", got, w)
		}
	}
	if strings.Contains(got, "run.go") || strings.Contains(got, "x.go (deleted)") {
		t.Fatalf("touched %q holds an ordinary change", got)
	}
	if h := touched(nameStatus(t, "M\tinternal/run/run.go"), "@@ -1 +1 @@\n-  name: a\n+  name: b\n"); len(h) != 0 {
		t.Fatalf("an ordinary diff: %v", h)
	}
}
