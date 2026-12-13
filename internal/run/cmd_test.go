package run

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// D10 and the flags: --minutes is required, no default; each refusal exits 2.
func TestMainUsage(t *testing.T) {
	for name, a := range map[string][]string{
		"no --minutes":            {"--phase", "2", "o/r"},
		"--minutes zero":          {"--phase", "2", "--minutes", "0", "o/r"},
		"--minutes not a number":  {"--phase", "2", "--minutes", "1h", "o/r"},
		"no --phase":              {"--minutes", "60", "o/r"},
		"no repo":                 {"--phase", "2", "--minutes", "60"},
		"two repos":               {"--phase", "2", "--minutes", "60", "o/r", "o/s"},
		"--phase twice":           {"--phase", "2", "--phase", "3", "--minutes", "60", "o/r"},
		"unknown flag":            {"--phase", "2", "--minutes", "60", "--fast", "o/r"},
		"--dry-run with minutes":  {"--phase", "2", "--dry-run", "--minutes", "60", "o/r"},
		"--dry-run, agent-merge":  {"--phase", "2", "--dry-run", "--agent-merge", "o/r"},
		"--phase with no value":   {"o/r", "--phase"},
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
	got := strings.Join(touched(ns, y), ",")
	for _, w := range []string{".github/workflows/ci.yaml", "internal/x/x_test.go (deleted)", "scripts/tests/a.test.sh (deleted)", "Makefile", ".gitleaks.toml", "factory.yaml (gate:)"} {
		if !strings.Contains(got, w) {
			t.Fatalf("touched %q lacks %q", got, w)
		}
	}
	if strings.Contains(got, "run.go") || strings.Contains(got, "x.go (deleted)") {
		t.Fatalf("touched %q holds an ordinary change", got)
	}
	if h := touched("M\tinternal/run/run.go", "@@ -1 +1 @@\n-  name: a\n+  name: b\n"); len(h) != 0 {
		t.Fatalf("an ordinary diff: %v", h)
	}
}

// The prompt's fields are filled once each; a template missing one refuses.
func TestFill(t *testing.T) {
	dir := t.TempDir()
	tmpl := "**Issued by:** <who>, 2026 · **Run report:** `<path where the run report must be written>`\n**Previous:** `<previous prompt, or none>` · **Ran in session:** `<session id>`\n**Continues:** `<continued prompt, or none>`\n<One paragraph: the outcome, and where the run stops (for example \"stop before merge\").>\n- Where commits go (direct to `main`, or a PR branch from `main`).\n- Report format: <status view on screen; full report to the named path>.\n"
	p := filepath.Join(dir, "prompt-execute-2.md")
	if err := os.WriteFile(p, []byte(tmpl), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fill(p, "execute", "prompt-execute-1.md", "prompt-execute-1.md", "/r/x.md", "the goal"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(p) //nolint:gosec // G304: the test's own file
	s := string(b)
	for _, w := range []string{"**Continues:** `prompt-execute-1.md`", "**Previous:** `prompt-execute-1.md`", "`<session id>`", "the goal", "`/r/x.md`"} {
		if !strings.Contains(s, w) {
			t.Fatalf("filled prompt lacks %q:\n%s", w, s)
		}
	}
	if err := os.WriteFile(p, []byte("no fields\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := fill(p, "execute", "", "", "/r", "g"); err == nil {
		t.Fatal("a template with no fields was filled")
	}
}
