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

// Every judgment rule has one case: a folder _<ID> with a file that breaks the
// rule and one that breaks none, and the task names every rule and no other
// (#150). Nothing in a case names a rule or says what it is for. That the
// numbers say nothing is checked as far as counting can: the file that breaks
// the rule is the first in about half the folders.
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
	first := 0
	for _, in := range e.inputs {
		dir, file := filepath.Split(in.name)
		dir = strings.TrimSuffix(dir, "/")
		labels[dir] = append(labels[dir], strings.Join(in.want, " "))
		if file == "case-01.go" && len(in.want) > 0 {
			first++
		}
		b, err := os.ReadFile(in.path)
		if err != nil {
			t.Fatal(err)
		}
		if hint := regexp.MustCompile(`(?i)\bG-[A-Z]+-[0-9]|\b(good|bad|wrong|correct|incorrect|mistake|bug|rule|broken|violat\w*|should|todo|fixme)\b`).Find(b); hint != nil {
			t.Errorf("%s says %q, which can hint at its label", in.name, hint)
		}
	}
	for _, id := range rules {
		got := labels["_"+id]
		slices.Sort(got)
		if !slices.Equal(got, []string{"", id}) {
			t.Errorf("_%s: labels %q, want one file that breaks it and one that breaks none", id, got)
		}
		delete(labels, "_"+id)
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
	if n := len(rules); first < n/3 || first > n-n/3 {
		t.Errorf("the first file breaks the rule in %d of %d folders: the numbers aren't shuffled", first, n)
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
