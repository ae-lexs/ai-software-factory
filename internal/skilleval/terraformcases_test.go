package skilleval

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var tfSkill = filepath.Join("..", "..", "skills", "terraform")

// tfRules are the judgement rules of the Terraform skill: the rows of its
// Rules table (#80).
func tfRules(t *testing.T) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(tfSkill, "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, table, ok := strings.Cut(string(b), "\n## Rules\n")
	table, _, ok2 := strings.Cut(table, "\n## Checked by\n")
	if !ok || !ok2 {
		t.Fatal("SKILL.md has no Rules table before Checked by")
	}
	var ids []string
	for _, m := range regexp.MustCompile(`(?m)^\| (TF-[A-Z]+-[0-9]+) \|`).FindAllStringSubmatch(table, -1) {
		ids = append(ids, m[1])
	}
	return ids
}

// tfCaseRow is one row of docs/work/80/cases.md: a folder, its rule, the file
// that breaks it, and whether the rule is the guides' own or common practice.
type tfCaseRow struct{ rule, file, class string }

// tfCaseRows reads the table of cases.md, which the child can't read either:
// skill-eval walls it off from the whole repo.
func tfCaseRows(t *testing.T) map[string]tfCaseRow {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "docs", "work", "80", "cases.md"))
	if err != nil {
		t.Fatal(err)
	}
	rows := map[string]tfCaseRow{}
	re := regexp.MustCompile("(?m)^\\| `(t[0-9]{2})` \\| (TF-[A-Z]+-[0-9]+) \\| `(case-0[12]\\.tf)` \\| (guide|common) \\|")
	for _, m := range re.FindAllStringSubmatch(string(b), -1) {
		if _, dup := rows[m[1]]; dup {
			t.Errorf("cases.md lists %s twice", m[1])
		}
		rows[m[1]] = tfCaseRow{rule: m[2], file: m[3], class: m[4]}
	}
	return rows
}

// Every judgement rule has one case: a folder t<nn> with a file that breaks
// the rule and one that breaks none, and the task names every rule and no
// other (#80). The folders' names say nothing: t01 to t30, in an order that
// isn't the skill's. Nothing in a file names a rule or says what it is for.
// The file that breaks the rule is the first in about half the folders.
// cases.md records each folder's rule and class, as the labels do.
func TestTerraformCases(t *testing.T) {
	rules := tfRules(t)
	if len(rules) != 30 {
		t.Errorf("%d judgement rules, want the 30 of #80", len(rules))
	}
	e, bad := load(tfSkill)
	if len(bad) > 0 {
		t.Fatal(strings.Join(bad, "\n"))
	}
	hintRE := regexp.MustCompile(`(?i)\bTF-[A-Z]+-[0-9]|\b(good|bad|wrong|correct|incorrect|mistake|bug|rules?|broken|violat\w*|should|todo|fixme|must|never|avoid|best|recommended)\b`)
	labels := map[string][]string{}
	breaking := map[string]string{}
	first := 0
	for _, in := range e.inputs {
		dir, file := filepath.Split(in.name)
		dir = strings.TrimSuffix(dir, "/")
		labels[dir] = append(labels[dir], strings.Join(in.want, " "))
		if len(in.want) > 0 {
			breaking[dir] = file
			if file == "case-01.tf" {
				first++
			}
		}
		b, err := os.ReadFile(in.path)
		if err != nil {
			t.Fatal(err)
		}
		if hint := hintRE.Find(b); hint != nil {
			t.Errorf("%s says %q, which can hint at its label", in.name, hint)
		}
		if !strings.HasPrefix(string(b), "# ") {
			t.Errorf("%s doesn't open with the comment that says where it is", in.name)
		}
	}
	var folders []string
	for dir := range labels {
		folders = append(folders, dir)
	}
	slices.Sort(folders)
	for i, dir := range folders {
		if want := fmt.Sprintf("t%02d", i+1); dir != want {
			t.Errorf("folder %s, want %s: the folders are t01 to t%02d", dir, want, len(rules))
			break
		}
	}
	rows := tfCaseRows(t)
	byRule := map[string]string{}
	inOrder := 0
	for _, dir := range folders {
		got := labels[dir]
		slices.Sort(got)
		if len(got) != 2 || got[0] != "" || !slices.Contains(rules, got[1]) {
			t.Errorf("%s: labels %q, want one file that breaks a judgement rule and one that breaks none", dir, got)
			continue
		}
		id := got[1]
		if other, dup := byRule[id]; dup {
			t.Errorf("%s and %s both break %s", other, dir, id)
		}
		byRule[id] = dir
		if slices.Index(rules, id) == slices.Index(folders, dir) {
			inOrder++
		}
		if r := rows[dir]; r.rule != id || r.file != breaking[dir] {
			t.Errorf("cases.md says %s is %s in %s, the labels %s in %s", dir, r.rule, r.file, id, breaking[dir])
		}
	}
	for _, id := range rules {
		if _, ok := byRule[id]; !ok {
			t.Errorf("%s has no case", id)
		}
		if !strings.Contains(e.task, "\n"+id+" ") {
			t.Errorf("task.txt doesn't name %s", id)
		}
	}
	if len(rows) != len(rules) {
		t.Errorf("cases.md has %d rows, want %d", len(rows), len(rules))
	}
	if inOrder > len(rules)/5 {
		t.Errorf("%d folders hold the rule of the same place in the skill: the folders aren't shuffled", inOrder)
	}
	if n := len(regexp.MustCompile(`(?m)^TF-`).FindAllString(e.task, -1)); n != len(rules) {
		t.Errorf("task.txt lists %d rules, want %d", n, len(rules))
	}
	if n := len(rules); first < n/3 || first > n-n/3 {
		t.Errorf("the first file breaks the rule in %d of %d folders: the numbers aren't shuffled", first, n)
	}
	if strings.Contains(strings.ToLower(e.task), "skill") {
		t.Error("task.txt mentions the skill, which a run without it doesn't have")
	}
}
