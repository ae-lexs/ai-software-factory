package skilleval

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var goSkill = filepath.Join("..", "..", "skills", "go")

// goRules are the judgment rules of the Go skill: the rows of its Rules table.
func goRules(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(goSkill, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(b), "\n## Rules\n")
	table, _, ok2 := strings.Cut(table, "\n## Checked by\n")
	if !ok || !ok2 {
		t.Fatal("SKILL.md has no Rules table before Checked by")
	}
	var ids []string
	for _, m := range regexp.MustCompile(`(?m)^\| (G-[A-Z]+-[0-9]+) \|`).FindAllStringSubmatch(table, -1) {
		ids = append(ids, m[1])
	}
	return ids
}

// source is where the vendored handbook states what a case is about: the
// chapter's file, a heading in it, and words under that heading.
type source struct{ chapter, heading, words string }

// handbookCases are the rules with a second case, _H-<ID>, on what is the
// handbook's own: where it departs from common practice, or asks for more than
// a strong model does by default (#249). What common practice is, and why each
// is here, is in docs/work/249/cases.md.
var handbookCases = map[string]source{
	"G-CTX-2":  {"04_CONTEXT_AND_LIFECYCLE.md", "### WithCancel: Manual Cancellation", "Always `defer cancel()` immediately after calling `WithCancel`."},
	"G-DATA-3": {"09_QUICK_REFERENCE.md", "### Slices, Maps & Aliasing", "Never expose internal slices or maps without copying"},
	"G-ERR-2":  {"03_ERROR_PHILOSOPHY.md", "## Invariants", "Internal implementation details (database errors, wire protocol failures) should never reach external consumers."},
	"G-ERR-3":  {"03_ERROR_PHILOSOPHY.md", "## Invariants", "Wrap errors with operational context where they cross architectural layers—not at every call site."},
	"G-ERR-4":  {"03_ERROR_PHILOSOPHY.md", "## Invariants", "`%w` preserves identity—use it deliberately, not reflexively."},
	"G-PHIL-3": {"01_GO_DESIGN_PHILOSOPHY.md", "### Zero Value Usefulness", "// Panics if http is nil—zero value is broken"},
	"G-PKG-1":  {"08_PACKAGE_AND_PROJECT_DESIGN.md", "### Dependency Direction", "Know nothing about HTTP, gRPC, databases, or other infrastructure"},
	"G-PKG-2":  {"08_PACKAGE_AND_PROJECT_DESIGN.md", "### The `pkg/` Question", "For new projects, prefer `internal/` for private code"},
	"G-PKG-5":  {"08_PACKAGE_AND_PROJECT_DESIGN.md", "### Package Naming", "package models   // What models? For what?"},
	"G-SHUT-2": {"06_GRACEFUL_SHUTDOWN.md", "### Reverse-Order Shutdown", "Accumulate errors and report them all, but don't short-circuit shutdown."},
	"G-SHUT-3": {"06_GRACEFUL_SHUTDOWN.md", "### Timeout Budgets", "Timeout budgets are owned by the **application**, not individual components."},
	"G-SHUT-4": {"06_GRACEFUL_SHUTDOWN.md", "## Invariants", "Calling `Close()` or `Shutdown()` twice should not panic or corrupt state."},
	"G-TEST-5": {"07_TESTING_PHILOSOPHY.md", "### Fakes Over Mocks", "Verifying that a notification was sent (side effect with no observable state)"},
	"G-TYPE-1": {"02_TYPES_AND_COMPOSITION.md", "## Invariants", "One or two methods is a good heuristic when they represent a single responsibility"},
}

// Each handbook case cites words that are in the vendored handbook, under the
// heading it names (#249).
func TestHandbookCasesCiteTheHandbook(t *testing.T) {
	for id, src := range handbookCases {
		b, err := os.ReadFile(filepath.Join("..", "..", "third_party", "go-senior-level-handbook", src.chapter))
		if err != nil {
			t.Fatal(err)
		}
		_, section, ok := strings.Cut(string(b), "\n"+src.heading+"\n")
		if !ok {
			t.Errorf("%s: %s has no heading %q", id, src.chapter, src.heading)
			continue
		}
		if next := regexp.MustCompile(`(?m)^#{2,3} `).FindStringIndex(section); next != nil {
			section = section[:next[0]]
		}
		if !strings.Contains(section, src.words) {
			t.Errorf("%s: %s, %q doesn't say %q", id, src.chapter, src.heading, src.words)
		}
	}
}

// Every judgment rule has one case: a folder _<ID> with a file that breaks the
// rule and one that breaks none, and the task names every rule and no other
// (#150). Each rule of handbookCases has a second one, _H-<ID>. Nothing in a case names a rule or says what it
// is for. That the numbers say nothing is checked as far as counting can: the
// file that breaks the rule is the first in about half the folders, of each of
// the two sets by itself (#249 review 1 F1).
func TestGoCases(t *testing.T) {
	rules := goRules(t)
	if len(rules) != 37 {
		t.Errorf("%d judgment rules, want the 37 of #149", len(rules))
	}
	e, bad := load(goSkill)
	if len(bad) > 0 {
		t.Fatal(strings.Join(bad, "\n"))
	}
	labels := map[string][]string{}
	first := map[bool]int{} // by whether the folder is a handbook case
	for _, in := range e.inputs {
		dir, file := filepath.Split(in.name)
		dir = strings.TrimSuffix(dir, "/")
		labels[dir] = append(labels[dir], strings.Join(in.want, " "))
		if file == "case-01.go" && len(in.want) > 0 {
			first[strings.HasPrefix(dir, "_H-")]++
		}
		b, err := os.ReadFile(in.path)
		if err != nil {
			t.Fatal(err)
		}
		if hint := regexp.MustCompile(`(?i)\bG-[A-Z]+-[0-9]|\b(good|bad|wrong|correct|incorrect|mistake|bug|rule|broken|violat\w*|should|todo|fixme)\b`).Find(b); hint != nil {
			t.Errorf("%s says %q, which can hint at its label", in.name, hint)
		}
	}
	pair := func(dir, id string) {
		got := labels[dir]
		slices.Sort(got)
		if !slices.Equal(got, []string{"", id}) {
			t.Errorf("%s: labels %q, want one file that breaks %s and one that breaks none", dir, got, id)
		}
		delete(labels, dir)
	}
	for id := range handbookCases {
		if !slices.Contains(rules, id) {
			t.Errorf("_H-%s: %s isn't a judgment rule", id, id)
		}
		pair("_H-"+id, id)
	}
	for _, id := range rules {
		pair("_"+id, id)
		if !strings.Contains(e.task, "\n"+id+" ") {
			t.Errorf("task.txt doesn't name %s", id)
		}
	}
	if len(labels) > 0 {
		t.Errorf("cases of no judgment rule: %v", labels)
	}
	if n := len(regexp.MustCompile(`(?m)^G-`).FindAllString(e.task, -1)); n != len(rules) {
		t.Errorf("task.txt lists %d rules, want %d", n, len(rules))
	}
	for handbook, n := range map[bool]int{false: len(rules), true: len(handbookCases)} {
		if f := first[handbook]; f < n/3 || f > n-n/3 {
			t.Errorf("the first file breaks the rule in %d of %d folders (handbook cases: %v): the numbers aren't shuffled", f, n, handbook)
		}
	}
	if strings.Contains(strings.ToLower(e.task), "skill") {
		t.Error("task.txt mentions the skill, which a run without it doesn't have")
	}
}

// Every case compiles and passes go vet, with its build tag (#150). The go
// command skips a folder that starts with _, so each file is copied to a
// package of its own, in a module with the repo's own requirements.
func TestGoCasesCompile(t *testing.T) {
	e, bad := load(goSkill)
	if len(bad) > 0 {
		t.Fatal(strings.Join(bad, "\n"))
	}
	root := t.TempDir()
	for _, f := range []string{"go.mod", "go.sum"} {
		b, err := os.ReadFile(filepath.Join("..", "..", f))
		if err != nil {
			t.Fatal(err)
		}
		write(t, filepath.Join(root, f), string(b))
	}
	for _, in := range e.inputs {
		b, err := os.ReadFile(in.path)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.HasPrefix(string(b), "//go:build skilleval\n") {
			t.Errorf("%s doesn't start with its build tag", in.name)
		}
		pkg := strings.NewReplacer("/", "-", "_", "", ".go", "").Replace(in.name)
		write(t, filepath.Join(root, pkg, filepath.Base(in.path)), string(b))
	}
	run := func(args ...string) (stdout, stderr string, err error) {
		cmd := exec.Command("go", args...) //nolint:gosec // G204: the test's own arguments
		cmd.Dir = root
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=") // the caller's have no part here
		var o, e strings.Builder
		cmd.Stdout, cmd.Stderr = &o, &e
		err = cmd.Run()
		return o.String(), e.String(), err
	}
	const files = "{{range .GoFiles}}{{.}} {{end}}" // the files a build takes
	out, msg, err := run("list", "-tags", "skilleval", "-f", files, "./...")
	if n := len(strings.Fields(out)); err != nil || n != len(e.inputs) {
		t.Fatalf("a build takes %d files for %d cases: %v\n%s", n, len(e.inputs), err, msg)
	}
	if _, msg, err := run("vet", "-tags", "skilleval", "./..."); err != nil {
		t.Errorf("go vet: %v\n%s", err, msg)
	}
	// Without the tag there is nothing to build, so the tag is what hides them.
	if out, msg, err := run("list", "-f", files, "./..."); err != nil || strings.TrimSpace(out) != "" {
		t.Errorf("a case builds without its tag: %v\n%s%s", err, out, msg)
	}
}
