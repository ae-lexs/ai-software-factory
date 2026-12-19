package runattempt

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// caseVariant returns p with its last element upper-cased.
func caseVariant(p string) string {
	return filepath.Join(filepath.Dir(p), strings.ToUpper(filepath.Base(p)))
}

// The workdir is refused when it is the clone, or any folder inside it, by
// file identity rather than path text (review 2 F1, attempt 3).
func TestWorkdirIdentity(t *testing.T) {
	cases := []struct {
		name    string
		workdir func(t *testing.T, f *fx) string
		refused bool
	}{
		{"case-variant path into the clone", func(t *testing.T, f *fx) string {
			t.Helper()
			v := filepath.Join(caseVariant(f.clone), "scripts")
			if _, err := os.Stat(v); err != nil {
				t.Skip("case-sensitive file system: the case variant does not exist here; scripts/tests/run-attempt.test.sh runs this case on macOS")
			}
			return v
		}, true},
		{"symlink into the clone", func(t *testing.T, f *fx) string {
			t.Helper()
			l := filepath.Join(f.dir, "link-to-scripts")
			if err := os.Symlink(filepath.Join(f.clone, "scripts"), l); err != nil {
				t.Fatal(err)
			}
			return l
		}, true},
		{"symlink to the clone itself", func(t *testing.T, f *fx) string {
			t.Helper()
			l := filepath.Join(f.dir, "link-to-clone")
			if err := os.Symlink(f.clone, l); err != nil {
				t.Fatal(err)
			}
			return l
		}, true},
		{"a path with ..", func(_ *testing.T, f *fx) string {
			return f.workdir + "/../clone/scripts" // raw text; parseFlags cleans it
		}, true},
		{"a sibling whose name starts with the clone's", func(t *testing.T, f *fx) string {
			t.Helper()
			s := f.clone + "-other"
			if err := os.MkdirAll(s, 0o750); err != nil {
				t.Fatal(err)
			}
			return s
		}, false},
		{"the item worktree", func(_ *testing.T, f *fx) string { return f.workdir }, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			w := c.workdir(t, f)
			code, _, errs := f.run(t, "--prompt", f.prompt, "--overlay", f.overlay, "--workdir", w, "--out", f.out)
			if c.refused {
				if code != Usage || !strings.Contains(errs, "is inside the factory clone") {
					t.Fatalf("exit %d stderr %q, want %d and 'is inside the factory clone'", code, errs, Usage)
				}
				if f.childRan() {
					t.Error("the child ran inside the clone")
				}
				return
			}
			if code != OK {
				t.Fatalf("exit %d stderr %q, want 0", code, errs)
			}
		})
	}
}

// insideClone is the identity check itself; it fails closed when the clone
// can't be read.
func TestInsideCloneUnreadableClone(t *testing.T) {
	d := t.TempDir()
	if _, err := insideClone(d, filepath.Join(d, "no-clone")); err == nil {
		t.Fatal("a clone that can't be read was not an error")
	}
}

// The internal refusals review 2 F4 listed, each failing closed with its own
// message, the child not run (or, for the result write, nothing recorded).
func TestInternalRefusals(t *testing.T) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name  string
		setup func(t *testing.T, f *fx) func() (string, error)
		code  int
		want  string
		ran   bool
	}{
		{"clone status can't be read", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			write(t, filepath.Join(f.clone, ".git", "index"), "not an index", 0o600)
			return nil
		}, NotReady, "can't read the clone's status", false},
		{"main can't be read (unborn)", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			fresh := filepath.Join(f.dir, "unborn")
			tgit(t, f.dir, "init", "-q", fresh)
			tgit(t, fresh, "remote", "add", "origin", f.origin)
			f.clone = fresh
			return nil
		}, NotReady, "can't read main and origin/main", false},
		{"bin/factory gone before the copy", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			return func() (string, error) {
				if err := os.Remove(filepath.Join(f.clone, "bin", "factory")); err != nil {
					t.Fatal(err)
				}
				return fixedID, nil
			}
		}, NotReady, "bin/factory", false},
		{"prompt can't be written", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			return func() (string, error) {
				if err := os.Remove(f.prompt); err != nil {
					t.Fatal(err)
				}
				if err := os.MkdirAll(filepath.Join(f.prompt, "x"), 0o750); err != nil {
					t.Fatal(err)
				}
				return fixedID, nil
			}
		}, Refused, "can't write the session id into the prompt", false},
		{"out folder moved away by the child", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			// The child moves the out folder away and leaves a file in its
			// place. That takes the session records with it, so the sweep
			// refuses before the result is written (#192); record's own
			// "can't write" is TestRecordCantWrite.
			f.stub(t, fmt.Sprintf(`mv %[1]q %[1]q.moved && printf x > %[1]q; printf '{"session_id":"%%s"}' "$sid"`, f.out))
			return nil
		}, NotReady, "the sweep of the sessions", true},
		{"no claude on PATH", func(t *testing.T, f *fx) func() (string, error) {
			t.Helper()
			bin := filepath.Join(f.dir, "only-git")
			if err := os.MkdirAll(bin, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(gitPath, filepath.Join(bin, "git")); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin)
			f.claude = ""
			return nil
		}, Refused, "no claude on PATH", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			newID := c.setup(t, f)
			if newID == nil {
				newID = func() (string, error) { return fixedID, nil }
			}
			var o, e bytes.Buffer
			code := Run(context.Background(), f.args(), Opts{Clone: f.clone, Env: f.env, Claude: f.claude, NewID: newID}, &o, &e)
			if code != c.code || !strings.Contains(e.String(), c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, e.String(), c.code, c.want)
			}
			if f.childRan() != c.ran {
				t.Errorf("child ran = %v, want %v", f.childRan(), c.ran)
			}
			if _, err := os.Stat(filepath.Join(f.out, "result.json")); err == nil {
				t.Error("a refused attempt recorded result.json")
			}
		})
	}
}

// The result can't be written where OUT is no longer a folder: refused.
func TestRecordCantWrite(t *testing.T) {
	out := filepath.Join(t.TempDir(), "out")
	if err := os.WriteFile(out, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	err := record(out, []byte(`{}`))
	var e *exitError
	if !errors.As(err, &e) || e.code != Refused || !strings.Contains(e.msg, "can't write") {
		t.Fatalf("record = %v, want a Refused \"can't write\"", err)
	}
}
