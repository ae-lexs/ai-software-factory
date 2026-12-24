package skilleval

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// skillsRoot is an empty skills folder; the labels go beside it.
func skillsRoot(t *testing.T) string {
	t.Helper()
	return filepath.Join(t.TempDir(), "skills")
}

// labelFile is the path of a file of a skill's labels folder, outside the
// skill (#242).
func labelFile(dir, name string) string {
	return filepath.Join(dir, "..", "..", "skill-labels", filepath.Base(dir), name)
}

// walled is a stub wall, for a machine with no real one: the probe can read
// the control file and nothing else. The agent runs as it is.
func walled([]string) ([]string, error) {
	return []string{"sh", "-c", `if [ "$0" = /bin/cat ]; then case "$1" in */control) ;; *) exit 1 ;; esac; fi; exec "$0" "$@"`}, nil
}

// skill writes a skill folder under root: SKILL.md and, for each name in
// files, evals/<name> with its text, or the skill's labels file for "labels".
func skill(t *testing.T, root, name string, files map[string]string) string {
	t.Helper()
	dir := filepath.Join(root, name)
	write(t, filepath.Join(dir, "SKILL.md"), "# "+name+"\n\nRule G-1: do the thing.\n")
	for p, s := range files {
		if p == "labels" {
			write(t, labelFile(dir, "labels.txt"), s)
			continue
		}
		write(t, filepath.Join(dir, "evals", p), s)
	}
	return dir
}

func write(t *testing.T, p, s string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil { //nolint:gosec // G703: the test's own temp folder
		t.Fatal(err)
	}
}

// cases is a skill with one case folder: case-02.go breaks G-1, case-01.go
// breaks nothing. Only the labels file says which; the names don't (#84).
func cases() map[string]string {
	return map[string]string{
		"task.txt":       "Review this file with the skill. Report each rule it breaks.\n",
		"bar.txt":        "recall 0.9\nfalse-flags 0\n",
		"g-1/case-02.go": "package x\n\nfunc Bad() {}\n",
		"g-1/case-01.go": "package x\n\nfunc Good() {}\n",
		"labels":         "g-1/case-01.go: none\ng-1/case-02.go: G-1\n",
	}
}

// agent is a stub agent command: it reports G-1 for a prompt that holds
// "func Bad", and nothing otherwise.
var agent = []string{"sh", "-c", `if grep -q "func Bad" ; then echo "I found it."; echo "FINDING: G-1"; else echo "Nothing to report."; echo "FINDING: none"; fi`}

func run(t *testing.T, dir string, without bool, cmd []string) (Result, string, error) {
	t.Helper()
	var out bytes.Buffer
	r, err := Run(context.Background(), dir, Opts{Agent: cmd, Wall: walled, Without: without, Limit: 20 * time.Second, Now: func() time.Time { return time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC) }}, &out)
	return r, out.String(), err
}

func TestRunJudgesByExactIDs(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	r, out, err := run(t, dir, false, agent)
	if err != nil {
		t.Fatalf("run: %v\n%s", err, out)
	}
	if !r.Pass || r.Recall != 1 || r.FalseFlags != 0 || len(r.Cases) != 2 {
		t.Errorf("result %+v", r)
	}
	b, err := os.ReadFile(labelFile(dir, "result.txt"))
	if err != nil {
		t.Fatalf("no result.txt: %v", err)
	}
	for _, s := range []string{"case g-1/case-02.go expected G-1 got G-1 pass", "case g-1/case-01.go expected none got none pass", "verdict pass"} {
		if !strings.Contains(string(b), s) {
			t.Errorf("no %q in result.txt:\n%s", s, b)
		}
	}
}

func TestRunCountsMissesAndFalseFlags(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	always := []string{"sh", "-c", `cat >/dev/null; echo "FINDING: G-1"`}
	r, _, err := run(t, dir, false, always)
	if err != nil {
		t.Fatal(err)
	}
	if r.Pass || r.FalseFlags != 1 || r.Recall != 1 {
		t.Errorf("an ID on the good file: %+v", r)
	}
	never := []string{"sh", "-c", `cat >/dev/null; echo "FINDING: none"`}
	r, _, err = run(t, dir, false, never)
	if err != nil {
		t.Fatal(err)
	}
	if r.Pass || r.Recall != 0 {
		t.Errorf("no ID on the bad file: %+v", r)
	}
}

// An agent that fails, prints nothing or runs past the limit is a case with
// no verdict: a failed run, never one left out (K1).
func TestRunNoVerdictFails(t *testing.T) {
	for name, cmd := range map[string][]string{
		"exit 1":  {"sh", "-c", `cat >/dev/null; echo "FINDING: G-1"; exit 1`},
		"nothing": {"sh", "-c", `cat >/dev/null`},
		"missing": {filepath.Join(t.TempDir(), "no-such-agent")},
	} {
		dir := skill(t, skillsRoot(t), "s", cases())
		r, _, err := run(t, dir, false, cmd)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if r.Pass {
			t.Errorf("%s: passes: %+v", name, r)
		}
		b, _ := os.ReadFile(labelFile(dir, "result.txt"))
		if !strings.Contains(string(b), "no verdict") || !strings.Contains(string(b), "verdict fail") {
			t.Errorf("%s: result.txt:\n%s", name, b)
		}
	}
	dir := skill(t, skillsRoot(t), "s", cases())
	var out bytes.Buffer
	r, err := Run(context.Background(), dir, Opts{Agent: []string{"sleep", "30"}, Wall: walled, Limit: 200 * time.Millisecond, Now: time.Now}, &out)
	if err != nil || r.Pass {
		t.Errorf("past the limit: %+v, %v", r, err)
	}
}

// Without the skill, the prompt leaves SKILL.md out and no result is written:
// it is #150's comparison, printed only.
func TestRunWithoutTheSkill(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	saw := filepath.Join(t.TempDir(), "prompts")
	cmd := []string{"sh", "-c", `cat >> "$0"; echo`, saw}
	_, out, err := run(t, dir, true, cmd)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(saw)
	if strings.Contains(string(b), "Rule G-1: do the thing.") || !strings.Contains(string(b), "func Bad") {
		t.Errorf("the prompt without the skill:\n%s", b)
	}
	if _, err := os.Stat(labelFile(dir, "result.txt")); err == nil {
		t.Error("a run without the skill wrote result.txt")
	}
	if !strings.Contains(out, "g-1/case-02.go") {
		t.Errorf("stdout:\n%s", out)
	}
	_, _, _ = run(t, dir, false, cmd)
	b, _ = os.ReadFile(saw)
	if !strings.Contains(string(b), "Rule G-1: do the thing.") {
		t.Error("the prompt with the skill doesn't hold it")
	}
}

// The MVP row's "a changed skill fails its eval in CI" (#84).
func TestCheckFailsAChangedSkill(t *testing.T) {
	root := skillsRoot(t)
	dir := skill(t, root, "s", cases())
	if _, _, err := run(t, dir, false, agent); err != nil {
		t.Fatal(err)
	}
	if err := Check(root); err != nil {
		t.Fatalf("a current, passing result: %v", err)
	}
	write(t, filepath.Join(dir, "SKILL.md"), "# s\n\nRule G-1: do the thing, mostly.\n")
	err := Check(root)
	if err == nil || !strings.Contains(err.Error(), "s: changed since its eval ran") {
		t.Errorf("a changed SKILL.md: %v", err)
	}
	if _, _, err := run(t, dir, false, agent); err != nil {
		t.Fatal(err)
	}
	if err := Check(root); err != nil {
		t.Errorf("after the eval ran again: %v", err)
	}
	write(t, filepath.Join(dir, "evals", "g-1", "case-01.go"), "package x\n\nfunc Good() { _ = 1 }\n")
	if err := Check(root); err == nil || !strings.Contains(err.Error(), "changed since its eval ran") {
		t.Errorf("a changed case: %v", err)
	}
}

func TestCheckRefuses(t *testing.T) {
	passing := func(t *testing.T) (string, string) {
		t.Helper()
		root := skillsRoot(t)
		dir := skill(t, root, "s", cases())
		if _, _, err := run(t, dir, false, agent); err != nil {
			t.Fatal(err)
		}
		return root, dir
	}
	for name, c := range map[string]struct {
		edit func(t *testing.T, dir string)
		want string
	}{
		"no evals": {func(t *testing.T, dir string) {
			t.Helper()
			must(t, os.RemoveAll(filepath.Join(dir, "evals")))
		}, "s: no evals/ and no evals/NONE"},
		"below the bar": {func(t *testing.T, dir string) {
			t.Helper()

			must(t, os.Remove(labelFile(dir, "result.txt")))
			if _, _, err := run(t, dir, false, []string{"sh", "-c", `cat >/dev/null; echo "FINDING: none"`}); err != nil {
				t.Fatal(err)
			}
		}, "s: its eval fails"},
		"no result": {func(t *testing.T, dir string) {
			t.Helper()
			must(t, os.Remove(labelFile(dir, "result.txt")))
		}, "s: skill-labels/s/result.txt"},
		"bad bar": {func(t *testing.T, dir string) {
			t.Helper()
			write(t, filepath.Join(dir, "evals", "bar.txt"), "recall high\n")
		}, "s: evals/bar.txt"},
		"bad expect": {func(t *testing.T, dir string) {
			t.Helper()

			write(t, labelFile(dir, "labels.txt"), "g-1/case-02.go G-1\n")
		}, "s: skill-labels/s/labels.txt"},
		"expect a file that isn't there": {func(t *testing.T, dir string) {
			t.Helper()

			write(t, labelFile(dir, "labels.txt"), "g-1/case-02.go: G-1\ng-1/case-09.go: none\ng-1/case-01.go: none\n")
		}, "case-09.go"},
		"an input file with no line": {func(t *testing.T, dir string) {
			t.Helper()

			write(t, filepath.Join(dir, "evals", "g-1", "case-03.go"), "package x\n")
		}, "case-03.go"},
		"no task": {func(t *testing.T, dir string) {
			t.Helper()
			must(t, os.Remove(filepath.Join(dir, "evals", "task.txt")))
		}, "s: evals/task.txt"},
		"edited result": {func(t *testing.T, dir string) {
			t.Helper()

			p := labelFile(dir, "result.txt")
			b, _ := os.ReadFile(p)
			write(t, p, strings.Replace(string(b), "got G-1 pass", "got none pass", 1))
		}, "s: skill-labels/s/result.txt"},
		"no labels": {func(t *testing.T, dir string) {
			t.Helper()
			must(t, os.Remove(labelFile(dir, "labels.txt")))
		}, "s: skill-labels/s/labels.txt"},
		"changed labels": {func(t *testing.T, dir string) {
			t.Helper()
			write(t, labelFile(dir, "labels.txt"), "g-1/case-01.go: G-1\ng-1/case-02.go: G-1\n")
		}, "s: changed since its eval ran"},
		"labels beside the cases": {func(t *testing.T, dir string) {
			t.Helper()
			write(t, filepath.Join(dir, "evals", "g-1", "expect.txt"), "case-02.go: G-1\n")
		}, "s: evals/g-1/expect.txt: the labels live outside the skill, in skill-labels/s/labels.txt"},
		"a result beside the cases": {func(t *testing.T, dir string) {
			t.Helper()
			write(t, filepath.Join(dir, "evals", "result.txt"), "verdict pass\n")
		}, "s: evals/result.txt"},
		"another file with the labels": {func(t *testing.T, dir string) {
			t.Helper()
			write(t, labelFile(dir, "notes.txt"), "x\n")
		}, "s: skill-labels/s/notes.txt"},
		"NONE and labels": {func(t *testing.T, dir string) {
			t.Helper()
			must(t, os.RemoveAll(filepath.Join(dir, "evals")))
			write(t, filepath.Join(dir, "evals", "NONE"), "#150\n")
		}, "s: evals/NONE: with it, there is no skill-labels/s/"},
		"NONE and cases": {func(t *testing.T, dir string) {
			t.Helper()
			write(t, filepath.Join(dir, "evals", "NONE"), "#150\n")
		}, "s: evals/NONE"},
	} {
		t.Run(name, func(t *testing.T) {
			root, dir := passing(t)
			c.edit(t, dir)
			err := Check(root)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("Check = %v, want an error naming %q", err, c.want)
			}
		})
	}
}

func TestCheckReadsNONE(t *testing.T) {
	root := skillsRoot(t)
	skill(t, root, "a", map[string]string{"NONE": "#150: its cases are that issue's\n"})
	skill(t, root, "b", map[string]string{"NONE": "\n"})
	err := Check(root)
	if err == nil || strings.Contains(err.Error(), "a:") || !strings.Contains(err.Error(), "b: evals/NONE") {
		t.Errorf("Check = %v, want only b refused", err)
	}
	if err := os.WriteFile(filepath.Join(root, "b", "evals", "NONE"), []byte("process skill\nsecond line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := Check(root); err == nil || !strings.Contains(err.Error(), "b: evals/NONE") {
		t.Errorf("two lines in NONE: %v", err)
	}
	if err := Check(filepath.Join(root, "missing")); err == nil {
		t.Error("a missing skills folder passes")
	}
}

func TestFingerprint(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	a, err := Fingerprint(dir)
	if err != nil || len(a) != 64 {
		t.Fatalf("Fingerprint = %q, %v", a, err)
	}
	write(t, labelFile(dir, "result.txt"), "anything\n")
	if b, _ := Fingerprint(dir); b != a {
		t.Error("result.txt changes the fingerprint")
	}
	write(t, filepath.Join(dir, "evals", "g-1", "notes.md"), "x")
	if b, _ := Fingerprint(dir); b == a {
		t.Error("a new file under evals/ doesn't change the fingerprint")
	}
}

// The repo's own skills pass: this is the check CI runs, in the go job.
func TestTheRepoSkills(t *testing.T) {
	if err := Check(filepath.Join("..", "..", "skills")); err != nil {
		t.Error(err)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

// Only the exact form counts: any other line that names a finding, or an
// answer with no FINDING line, is no verdict, never a clean file (#84 review
// 1 F1, F2).
func TestRunReadsOnlyTheExactForm(t *testing.T) {
	for _, good := range []string{
		"- FINDING: G-1", "**FINDING:** G-1", "`FINDING: G-1`", "Finding: G-1", "FINDING:G-1",
		"FINDING: G-1: a reason", "FINDING: G-1 - a reason", "FINDING: G-1, line 3",
		"Error: rate limited", "FINDING: none\nFINDING: G-1",
	} {
		dir := skill(t, skillsRoot(t), "s", cases())
		cmd := []string{"sh", "-c", `if grep -q "func Bad"; then echo "FINDING: G-1"; else printf '%b\n' "$0"; fi`, good}
		r, _, err := run(t, dir, false, cmd)
		if err != nil {
			t.Fatal(err)
		}
		var c CaseResult
		for _, x := range r.Cases {
			if x.Name == "g-1/case-01.go" {
				c = x
			}
		}
		if r.Pass || c.Pass || c.NoVerdict == "" {
			t.Errorf("%q on the good file: %+v, want no verdict and a failed run", good, c)
		}
	}
	dir := skill(t, skillsRoot(t), "s", cases())
	cmd := []string{"sh", "-c", `if grep -q "func Bad"; then printf 'Some text first.\n  FINDING: G-1  \n'; else echo "FINDING: none"; fi`}
	if r, _, err := run(t, dir, false, cmd); err != nil || !r.Pass {
		t.Errorf("the exact form, with text around it: %+v, %v", r, err)
	}
}

// check names the skills it passes with evals/NONE: they aren't evaluated
// (#84 review 1 F3).
func TestNotEvaluatedIsNamed(t *testing.T) {
	root := skillsRoot(t)
	skill(t, root, "b", map[string]string{"NONE": "#150\n"})
	skill(t, root, "a", map[string]string{"NONE": "a reason\n"})
	dir := skill(t, root, "c", cases())
	if _, _, err := run(t, dir, false, agent); err != nil {
		t.Fatal(err)
	}
	got, err := NotEvaluated(root)
	if err != nil || strings.Join(got, " ") != "a b" {
		t.Errorf("NotEvaluated = %v, %v, want [a b]", got, err)
	}
}

// A zero Opts.Now is the wall clock, not a panic after every agent has run
// (#84 review 1 F5).
func TestRunWithoutAClock(t *testing.T) {
	dir := skill(t, skillsRoot(t), "s", cases())
	var out bytes.Buffer
	r, err := Run(context.Background(), dir, Opts{Agent: agent, Wall: walled}, &out)
	if err != nil || !r.Pass {
		t.Errorf("Run with no Now: %+v, %v", r, err)
	}
}

// An input file's name goes into the prompt, so it can't say what the file is
// for: only case-<nn>.<ext> is read, by run and by check (#84, the
// orchestrator's rule of 2026-12-24).
func TestCaseNamesAreNeutral(t *testing.T) {
	for _, name := range []string{"bad.go", "good.go", "case-1.go", "case-02-bad.go", "case-02.bad.go", "case-02", "Case-02.go"} {
		root := skillsRoot(t)
		files := cases()
		files["g-1/"+name] = files["g-1/case-02.go"]
		delete(files, "g-1/case-02.go")
		files["labels"] = "g-1/case-01.go: none\ng-1/" + name + ": G-1\n"
		dir := skill(t, root, "s", files)
		want := "evals/g-1/" + name + ": an input file is named case-<nn>.<ext>"
		if _, _, err := run(t, dir, false, agent); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("run with %s: %v, want %q", name, err, want)
		}
		if err := Check(root); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("check with %s: %v, want %q", name, err, want)
		}
	}
}

// The model gets the file's own name and text, never its folder's name, its
// label or another case (#84).
func TestThePromptHoldsNoLabel(t *testing.T) {
	files := cases()
	for _, f := range []string{"case-01.go", "case-02.go"} {
		files["label-g-1/"+f] = files["g-1/"+f]
		delete(files, "g-1/"+f)
	}
	files["labels"] = "label-g-1/case-01.go: none\nlabel-g-1/case-02.go: G-1\n"
	dir := skill(t, skillsRoot(t), "s", files)
	saw := filepath.Join(t.TempDir(), "prompts")
	if _, _, err := run(t, dir, true, []string{"sh", "-c", `cat >> "$0"; echo "=====" >> "$0"; echo "FINDING: none"`, saw}); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(saw) //nolint:gosec // G304: the test's own temp folder
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"label-g-1", "skill-labels", "G-1"} {
		if strings.Contains(string(b), s) {
			t.Errorf("%q in the prompts:\n%s", s, b)
		}
	}
	for i, one := range strings.Split(strings.TrimSuffix(string(b), "=====\n"), "=====\n") {
		if strings.Count(one, "case-0") != 1 || strings.Count(one, "package x") != 1 {
			t.Errorf("prompt %d doesn't hold exactly one case:\n%s", i+1, one)
		}
	}
}
