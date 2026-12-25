package run

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// gitRepo runs git in dir as a fixture identity, with none of the caller's
// git environment or configuration.
func gitRepo(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...) //nolint:gosec // G204: the test's own arguments
	cmd.Dir = dir
	for _, v := range os.Environ() {
		if !strings.HasPrefix(v, "GIT_") {
			cmd.Env = append(cmd.Env, v)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=fixture", "GIT_AUTHOR_EMAIL=fixture@example.invalid",
		"GIT_COMMITTER_NAME=fixture", "GIT_COMMITTER_EMAIL=fixture@example.invalid")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

// cleanGit keeps the caller's git environment and configuration from what
// ChecksTouched runs, as it inherits both (#248 review 1 F2).
func cleanGit(t *testing.T) {
	t.Helper()
	for _, v := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_EXTERNAL_DIFF", "GIT_CONFIG_COUNT", "GIT_CONFIG_PARAMETERS"} {
		t.Setenv(v, "") // restored after the test
		if err := os.Unsetenv(v); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
}

// #248 (#246 F1): git prints a path with a non-ASCII character, a tab or a
// quote in quotes, and ChecksTouched read the quoted text: a deleted
// t/é_test.go was a clean diff. Real git, one branch a case.
func TestChecksTouchedReadsEveryName(t *testing.T) {
	cleanGit(t)
	dir := t.TempDir()
	gitRepo(t, dir, "init", "-q", "-b", "main")
	for _, p := range []string{
		"t/a_test.go", "t/é_test.go", "t/tab\there_test.go", "t/quote\"d_test.go", "s/tests/é.sh",
		".github/workflows/é.yaml", ".github/workflows/ci.yaml", "é.go", "a.go",
	} {
		f := filepath.Join(dir, p)
		if err := os.MkdirAll(filepath.Dir(f), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f, []byte("one\ntwo\nthree\n"+p+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	gitRepo(t, dir, "add", "-A")
	gitRepo(t, dir, "commit", "-q", "-m", "main")
	gitRepo(t, dir, "update-ref", "refs/remotes/origin/main", "main")
	e := &Exec{RepoDir: dir}

	change := func(p string) func(*testing.T) {
		return func(t *testing.T) {
			t.Helper()
			if err := os.WriteFile(filepath.Join(dir, p), []byte("changed\n"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	gone := func(p string) func(*testing.T) {
		return func(t *testing.T) { t.Helper(); gitRepo(t, dir, "rm", "-q", "--", p) }
	}
	move := func(from, to string) func(*testing.T) {
		return func(t *testing.T) { t.Helper(); gitRepo(t, dir, "mv", "--", from, to) }
	}
	for name, c := range map[string]struct {
		do   func(*testing.T)
		want string // the one hit; empty for none
	}{
		"a test deleted":                         {gone("t/a_test.go"), "t/a_test.go (deleted)"},
		"a non-ASCII test deleted":               {gone("t/é_test.go"), "t/é_test.go (deleted)"},
		"a test with a tab in its name deleted":  {gone("t/tab\there_test.go"), "t/tab\there_test.go (deleted)"},
		"a test with a quote in its name gone":   {gone("t/quote\"d_test.go"), "t/quote\"d_test.go (deleted)"},
		"a non-ASCII file under tests/ deleted":  {gone("s/tests/é.sh"), "s/tests/é.sh (deleted)"},
		"a non-ASCII test renamed away":          {move("t/é_test.go", "t/é.off"), "t/é_test.go (deleted)"},
		"a test renamed to a non-ASCII non-test": {move("t/a_test.go", "t/é.off"), "t/a_test.go (deleted)"},
		"a workflow changed":                     {change(".github/workflows/ci.yaml"), ".github/workflows/ci.yaml"},
		"a non-ASCII workflow changed":           {change(".github/workflows/é.yaml"), ".github/workflows/é.yaml"},
		"a non-ASCII workflow added":             {change(".github/workflows/ü.yaml"), ".github/workflows/ü.yaml"},
		"a workflow renamed to a non-ASCII name": {move(".github/workflows/ci.yaml", "ü.yaml"), ".github/workflows/ci.yaml"},
		"a non-ASCII test renamed to a test":     {move("t/é_test.go", "t/ü_test.go"), ""},
		"a test renamed to a non-ASCII test":     {move("t/a_test.go", "t/ä_test.go"), ""},
		"ordinary files changed":                 {func(t *testing.T) { t.Helper(); change("é.go")(t); change("a.go")(t) }, ""},
	} {
		t.Run(name, func(t *testing.T) {
			gitRepo(t, dir, "checkout", "-q", "-B", "work", "main")
			c.do(t)
			gitRepo(t, dir, "add", "-A")
			gitRepo(t, dir, "commit", "-q", "-m", "work")
			hit, err := e.ChecksTouched(Item{}, gitRepo(t, dir, "rev-parse", "HEAD"))
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(hit, ","); got != c.want {
				t.Errorf("ChecksTouched = %q, want %q", got, c.want)
			}
		})
	}
}

// nameStatus is the changes of a `git diff --name-status` written with tabs
// and newlines, for a test that is easier to read that way.
func nameStatus(t *testing.T, lines string) []change {
	t.Helper()
	cs, err := changes(strings.NewReplacer("\t", "\x00", "\n", "\x00").Replace(lines) + "\x00")
	if err != nil {
		t.Fatal(err)
	}
	return cs
}

// A record the check doesn't know is an error, which parks the item (#246),
// never a change that is left out (K1).
func TestChangesRefusesWhatItCannotRead(t *testing.T) {
	for name, out := range map[string]string{
		"not ended":              "M\x00a.go",
		"quoted lines, no -z":    "D\t\"t/\\303\\251_test.go\"\n",
		"an unknown status":      "X\x00a.go\x00",
		"an unmerged path":       "U\x00a.go\x00",
		"a rename with no score": "R\x00a.go\x00b.go\x00",
		"a rename with one path": "R100\x00a.go\x00",
		"a status with no path":  "M\x00a.go\x00D\x00",
		"an empty path":          "D\x00\x00",
		"only a NUL":             "\x00",
		"a path out of step":     "M\x00a.go\x00b.go\x00D\x00c_test.go\x00",
	} {
		if cs, err := changes(out); err == nil {
			t.Errorf("%s: read as %v, want an error", name, cs)
		}
	}
	if cs, err := changes(""); err != nil || len(cs) != 0 {
		t.Errorf("no change: %v, %v", cs, err)
	}
}

// #248 review 1 F1: how git shows a diff depends on its settings, and the check
// looks for lines that start with + or -. A changed gate: line is found
// whatever they say.
func TestChecksTouchedReadsTheGateLineUnderAnySetting(t *testing.T) {
	cleanGit(t)
	put := func(t *testing.T, f, text string) {
		t.Helper()
		if err := os.WriteFile(f, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for name, set := range map[string]func(t *testing.T, dir string){
		"none":              func(*testing.T, string) {},
		"color.ui":          func(t *testing.T, dir string) { t.Helper(); gitRepo(t, dir, "config", "color.ui", "always") },
		"color.diff":        func(t *testing.T, dir string) { t.Helper(); gitRepo(t, dir, "config", "color.diff", "always") },
		"diff.external":     func(t *testing.T, dir string) { t.Helper(); gitRepo(t, dir, "config", "diff.external", "true") },
		"GIT_EXTERNAL_DIFF": func(t *testing.T, _ string) { t.Helper(); t.Setenv("GIT_EXTERNAL_DIFF", "true") },
		"no diff, by attributes": func(t *testing.T, dir string) {
			t.Helper()
			put(t, filepath.Join(dir, ".git", "info", "attributes"), "factory.yaml -diff\n")
		},
		"a textconv": func(t *testing.T, dir string) {
			t.Helper()
			put(t, filepath.Join(dir, ".git", "info", "attributes"), "factory.yaml diff=x\n")
			gitRepo(t, dir, "config", "diff.x.textconv", "wc -l <")
		},
	} {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			gitRepo(t, dir, "init", "-q", "-b", "main")
			f := filepath.Join(dir, "factory.yaml")
			put(t, f, "a: 1\n  gate: make ci\n")
			gitRepo(t, dir, "add", "-A")
			gitRepo(t, dir, "commit", "-q", "-m", "main")
			gitRepo(t, dir, "update-ref", "refs/remotes/origin/main", "main")
			put(t, f, "a: 1\n  gate: true\n")
			gitRepo(t, dir, "commit", "-q", "-a", "-m", "work")
			head := gitRepo(t, dir, "rev-parse", "HEAD")
			if err := os.MkdirAll(filepath.Join(dir, ".git", "info"), 0o750); err != nil {
				t.Fatal(err)
			}
			set(t, dir)
			hit, err := (&Exec{RepoDir: dir}).ChecksTouched(Item{}, head)
			if err != nil {
				t.Fatal(err)
			}
			if got := strings.Join(hit, ","); got != "factory.yaml (gate:)" {
				t.Errorf("ChecksTouched = %q, want the gate: line", got)
			}
		})
	}
}

// A list of names that can't be read is ChecksTouched's error too, which parks
// the item (#248 review 1 F3).
func TestChecksTouchedGivesTheReadersError(t *testing.T) {
	bin := t.TempDir()
	if err := os.WriteFile(filepath.Join(bin, "git"), []byte("#!/bin/sh\nprintf 'M\\000a.go'\n"), 0o700); err != nil { //nolint:gosec // G306: a stand-in that runs
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if hit, err := (&Exec{RepoDir: bin}).ChecksTouched(Item{}, "head"); err == nil {
		t.Errorf("ChecksTouched = %v, want an error", hit)
	}
}

// Copies and type changes are read, not refused (#248 review 1 F3).
func TestChangesReadsCopiesAndTypeChanges(t *testing.T) {
	got := touched(nameStatus(t, "C100\ta.go\t.github/workflows/b.yaml\nT\tt/a_test.go"), "")
	if strings.Join(got, ",") != ".github/workflows/b.yaml" {
		t.Errorf("touched = %q", got)
	}
}

// The stop names a file on one line, whatever is in its name (#248 review 1 F4).
func TestTheStopIsOneLine(t *testing.T) {
	var out Outcome
	err := (&loop{env: named{}}).d9(&out, "head")
	if err == nil || strings.Contains(err.Error()+out.Why, "\n") {
		t.Errorf("d9 = %v, Why %q, want one line", err, out.Why)
	}
}

// named is an Env whose diff deletes a test with a newline in its name.
type named struct{ Env }

func (named) ChecksTouched(Item, string) ([]string, error) {
	return []string{"t/a\nb_test.go (deleted)"}, nil
}
