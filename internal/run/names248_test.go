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

// #248 (#246 F1): git prints a path with a non-ASCII character, a tab or a
// quote in quotes, and ChecksTouched read the quoted text: a deleted
// t/é_test.go was a clean diff. Real git, one branch a case.
func TestChecksTouchedReadsEveryName(t *testing.T) {
	for _, v := range []string{"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE"} {
		t.Setenv(v, "") // restored after the test; ChecksTouched inherits the environment
		if err := os.Unsetenv(v); err != nil {
			t.Fatal(err)
		}
	}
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
