package run

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// #215 (b): factory run resolves the public-artifact deny file once, from the
// local config, and hands it to every command that checks or posts a comment.
// Before this, Park ran tracker-gh.sh comment with the coordinator's own
// environment, public-artifact-check.sh found PUBLIC_ARTIFACT_DENY_FILE unset
// and failed closed, and every park stopped the line (B21, F2).

type env215 map[string]string

func (m env215) Getenv(k string) string { return m[k] }

// realScript copies the repo's own script into the fixture clone, so the
// check that runs is the real one.
func realScript(t *testing.T, clone, rel string) {
	t.Helper()
	_, here, _, _ := runtime.Caller(0)
	src := filepath.Join(filepath.Dir(here), "..", "..", "scripts", rel)
	b, err := os.ReadFile(src) //nolint:gosec // G304: the repo's own script
	if err != nil {
		t.Fatal(err)
	}
	dst := filepath.Join(clone, "scripts", rel)
	if err := os.MkdirAll(filepath.Dir(dst), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dst, b, 0o700); err != nil { //nolint:gosec // G306, G703: a test's own copy
		t.Fatal(err)
	}
}

// fixture215 is fixture201 with the real public-artifact-check.sh, and a
// tracker-gh.sh stub whose comment does what the real one does first (line
// 182: run the check on FILE, refuse on a non-zero exit), then records the
// post. manifest.sh records its log rows. The process environment has no
// PUBLIC_ARTIFACT_DENY_FILE: the deny file is only in e.Deny, as the
// config gives it.
func fixture215(t *testing.T) (*Exec, Item, string) {
	t.Helper()
	e, it, _, rec := fixture201(t)
	realScript(t, e.Clone, "public-artifact-check.sh")
	realScript(t, e.Clone, "lib/tmp.sh")
	stubs := map[string]string{
		"tracker-gh.sh": "#!/bin/sh\nH=\"$(dirname \"$0\")\"\n[ \"$1\" = comment ] || exit 9\n\"$H/public-artifact-check.sh\" \"$4\" >&2 || { rc=$?; echo \"tracker-gh: $4 did not pass the public-artifact check (exit $rc); nothing sent\" >&2; exit $rc; }\necho \"comment $2 $3\" >>" + rec + "\ncat \"$4\" >>" + rec + "\n",
		"manifest.sh":   "#!/bin/sh\necho \"manifest $1 $3 $4\" >>" + rec + "\n",
	}
	for n, s := range stubs {
		if err := os.WriteFile(filepath.Join(e.Clone, "scripts", n), []byte(s), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stub
			t.Fatal(err)
		}
	}
	t.Setenv("PUBLIC_ARTIFACT_DENY_FILE", "")
	if err := os.Unsetenv("PUBLIC_ARTIFACT_DENY_FILE"); err != nil {
		t.Fatal(err)
	}
	deny := filepath.Join(t.TempDir(), "deny.txt")
	if err := os.WriteFile(deny, []byte("# no private names\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	e.Deny, e.Phase = deny, "Fixture"
	return e, it, rec
}

// A deny file set only in the config gets the park comment posted, and the
// run (park) row written.
func TestParkPostsWithTheDenyFileFromTheConfig(t *testing.T) {
	e, it, rec := fixture215(t)
	if err := e.Park(it, "the review passed; merge is Alexis's"); err != nil {
		t.Fatalf("Park: %v", err)
	}
	b, _ := os.ReadFile(rec) //nolint:gosec // G304: the test's own record
	if !strings.Contains(string(b), "comment o/r 7") || !strings.Contains(string(b), "manifest log run (park)") {
		t.Fatalf("want the comment posted and the run (park) row; record:\n%s", b)
	}
}

// The deny file the config names is gone by the time of the park: the check
// still fails closed, nothing is posted, no row is written, and the error
// names the path.
func TestParkFailsClosedWhenTheDenyFileIsGone(t *testing.T) {
	e, it, rec := fixture215(t)
	if err := os.Remove(e.Deny); err != nil {
		t.Fatal(err)
	}
	err := e.Park(it, "x")
	if err == nil || !strings.Contains(err.Error(), e.Deny) {
		t.Fatalf("want a refusal naming %s, got %v", e.Deny, err)
	}
	if b, _ := os.ReadFile(rec); bytes.Contains(b, []byte("comment")) || bytes.Contains(b, []byte("run (park)")) { //nolint:gosec // G304: as above
		t.Fatalf("nothing should be posted or logged; record:\n%s", b)
	}
}

// The run's start: a config whose deny file is missing, or isn't a regular
// file, is refused before anything is claimed, and the error names the path.
func TestRunRefusesAMissingDenyFile(t *testing.T) {
	root := t.TempDir()
	clone := filepath.Join(root, "repo")
	for _, d := range []string{clone, filepath.Join(root, "scratch"), filepath.Join(root, "reports"), filepath.Join(root, "a-folder")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	for _, deny := range []string{filepath.Join(root, "no-such-deny.txt"), filepath.Join(root, "a-folder")} {
		cfg := filepath.Join(root, "config")
		text := "FACTORY_REPOS=(\n  \"o/r|" + filepath.Join(root, "work") + "|" + clone + "\"\n)\n" +
			"PUBLIC_ARTIFACT_DENY_FILE=\"" + deny + "\"\n" +
			"FACTORY_SCRATCH_ROOT=\"" + filepath.Join(root, "scratch") + "\"\n" +
			"FACTORY_NOTES_REPO=\"" + filepath.Join(root, "notes") + "\"\n" +
			"FACTORY_REPORTS=\"" + filepath.Join(root, "reports") + "\"\n"
		if err := os.WriteFile(cfg, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		var out, errb bytes.Buffer
		launched := false
		code := Main([]string{"--phase", "Fixture", "--minutes", "5", "o/r"},
			CmdOpts{Clone: root, Fresh: fresh, Env: env215{"FACTORY_CONFIG": cfg}, NewEnv: func(e *Exec) Env { launched = true; return e }}, &out, &errb)
		if code != Refused || !strings.Contains(errb.String(), deny) || !strings.Contains(errb.String(), "PUBLIC_ARTIFACT_DENY_FILE") {
			t.Fatalf("deny %s: want exit %d naming the key and the path, got %d: %s", deny, Refused, code, errb.String())
		}
		if launched {
			t.Fatalf("deny %s: the loop started", deny)
		}
		if ents, _ := os.ReadDir(filepath.Join(root, "scratch")); len(ents) != 0 {
			t.Fatalf("deny %s: the run folder was made", deny)
		}
	}
}

// A park whose reason names a local path (a run-attempt refusal names the
// clone; a git error names a worktree) is still posted: the comment says
// <local path> in its place, and the public check passes on that text. The
// run (park) row, which stays local, keeps the reason as it was. Found by
// PR 1's first live check: the park stopped the line on its own text.
func TestParkPostsAReasonThatNamesALocalPath(t *testing.T) {
	e, it, rec := fixture215(t)
	why := "execute launch: run-attempt exit 3: run-attempt: not ready: the clone /private/tmp/claude-501/s/x/wt-1 is on fix/215-x, not main; " +
		"also /Users/someone/notes/work/1/manifest.md, '/var/folders/ab/T/y', (~/notes/z) and =/home/u/q; see https://github.com/o/r/pull/9 and origin/main"
	if err := e.Park(it, why); err != nil {
		t.Fatalf("Park: %v", err)
	}
	b, _ := os.ReadFile(rec) //nolint:gosec // G304: the test's own record
	got := string(b)
	posted := got[strings.Index(got, "comment o/r 7"):strings.Index(got, "manifest log")]
	for _, leak := range []string{"/private/tmp", "/Users/", "/var/folders", "~/notes", "/home/u"} {
		if strings.Contains(posted, leak) {
			t.Fatalf("the comment names %q:\n%s", leak, posted)
		}
	}
	for _, keep := range []string{"the clone <local path> is on fix/215-x, not main", "https://github.com/o/r/pull/9", "origin/main", "'<local path>'", "(<local path>)", "=<local path>"} {
		if !strings.Contains(posted, keep) {
			t.Fatalf("the comment lacks %q:\n%s", keep, posted)
		}
	}
	if !strings.Contains(got, "manifest log run (park) agent_merge=no "+why) {
		t.Fatalf("the run (park) row should keep the reason as it was; record:\n%s", got)
	}
}

// Review 1 F3: a path after any character that isn't part of a name or a
// path ("[", "{", "<", ",", ":", non-ASCII; Go's %v of a []string) is
// replaced too, as the check's own patterns would find it there.
func TestParkReplacesALocalPathAfterAnyBoundary(t *testing.T) {
	e, it, rec := fixture215(t)
	why := "failing=[/private/tmp/a/b /Users/x/y] {/var/folders/q/T/r} </home/u/v> a,/Users/k/l b:/private/var/m/n «/Users/o/p» see https://github.com/o/r/blob/main/x.go, refs/heads/main"
	if err := e.Park(it, why); err != nil {
		t.Fatalf("Park: %v", err)
	}
	b, _ := os.ReadFile(rec) //nolint:gosec // G304: the test's own record
	got := string(b)
	posted := got[strings.Index(got, "comment o/r 7"):strings.Index(got, "manifest log")]
	for _, keep := range []string{"failing=[<local path> <local path>]", "{<local path>}", "<<local path>>", "a,<local path>", "b:<local path>", "«<local path>»", "https://github.com/o/r/blob/main/x.go", "refs/heads/main"} {
		if !strings.Contains(posted, keep) {
			t.Fatalf("the comment lacks %q:\n%s", keep, posted)
		}
	}
}

// Review 1 F2: a PUBLIC_ARTIFACT_DENY_FILE in the run's own environment
// doesn't replace the config's: here it names a file that doesn't exist, and
// the park is still posted with the config's file.
func TestParkUsesTheConfigsDenyFileOverTheEnvironments(t *testing.T) {
	e, it, rec := fixture215(t)
	t.Setenv("PUBLIC_ARTIFACT_DENY_FILE", filepath.Join(t.TempDir(), "no-such-file"))
	if err := e.Park(it, "x"); err != nil {
		t.Fatalf("Park: %v", err)
	}
	if b, _ := os.ReadFile(rec); !bytes.Contains(b, []byte("comment o/r 7")) { //nolint:gosec // G304: as above
		t.Fatalf("want the comment posted; record:\n%s", b)
	}
}

// Review 1, raise the bar (K1): a deny file this process can't read is
// refused at the start, naming it.
func TestRunRefusesAnUnreadableDenyFile(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 000 file")
	}
	root := t.TempDir()
	clone := filepath.Join(root, "repo")
	for _, d := range []string{clone, filepath.Join(root, "scratch"), filepath.Join(root, "reports")} {
		if err := os.MkdirAll(d, 0o750); err != nil {
			t.Fatal(err)
		}
	}
	deny := filepath.Join(root, "deny.txt")
	if err := os.WriteFile(deny, []byte("x\n"), 0o000); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(root, "config")
	text := "FACTORY_REPOS=(\n  \"o/r|" + filepath.Join(root, "work") + "|" + clone + "\"\n)\n" +
		"PUBLIC_ARTIFACT_DENY_FILE=\"" + deny + "\"\n" +
		"FACTORY_SCRATCH_ROOT=\"" + filepath.Join(root, "scratch") + "\"\n" +
		"FACTORY_NOTES_REPO=\"" + filepath.Join(root, "notes") + "\"\n" +
		"FACTORY_REPORTS=\"" + filepath.Join(root, "reports") + "\"\n"
	if err := os.WriteFile(cfg, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	var out, errb bytes.Buffer
	code := Main([]string{"--phase", "Fixture", "--minutes", "5", "o/r"},
		CmdOpts{Clone: root, Fresh: fresh, Env: env215{"FACTORY_CONFIG": cfg}, NewEnv: func(e *Exec) Env { t.Fatal("the loop started"); return e }}, &out, &errb)
	if code != Refused || !strings.Contains(errb.String(), deny) {
		t.Fatalf("want exit %d naming %s, got %d: %s", Refused, deny, code, errb.String())
	}
}
