package runattempt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// --deny-file (factory#140 D2): the child's PUBLIC_ARTIFACT_DENY_FILE points
// at the review folder's copy, because a sandboxed reviewer can't read the
// notes repo that holds the original. The copy must hold the same bytes as
// the config's file; anything else is refused before the child runs.
func TestDenyFileFlag(t *testing.T) {
	f := newFx(t)
	orig, err := os.ReadFile(f.deny)
	if err != nil {
		t.Fatal(err)
	}
	cp := filepath.Join(t.TempDir(), "deny.txt")
	write(t, cp, string(orig), 0o600)
	if code, _, errs := f.run(t, append(f.args(), "--deny-file", cp)...); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	if got := childEnvOf(t, f)["PUBLIC_ARTIFACT_DENY_FILE"]; got != cp {
		t.Fatalf("child PUBLIC_ARTIFACT_DENY_FILE = %q, want the copy %q", got, cp)
	}
}

func TestDenyFileFlagRefusals(t *testing.T) {
	cases := []struct {
		name string
		prep func(t *testing.T, f *fx) []string
		code int
		msg  string
	}{
		{"different bytes", func(t *testing.T, f *fx) []string {
			p := filepath.Join(t.TempDir(), "deny.txt")
			write(t, p, "something-else\n", 0o600)
			return append(f.args(), "--deny-file", p)
		}, Usage, "differs from"},
		{"missing", func(t *testing.T, f *fx) []string {
			return append(f.args(), "--deny-file", filepath.Join(t.TempDir(), "nope"))
		}, Usage, "--deny-file"},
		{"a folder", func(t *testing.T, f *fx) []string { return append(f.args(), "--deny-file", t.TempDir()) }, Usage, "--deny-file"},
		{"given twice", func(t *testing.T, f *fx) []string {
			return append(f.args(), "--deny-file", f.deny, "--deny-file", f.deny)
		}, Usage, "usage"},
		{"empty value", func(t *testing.T, f *fx) []string { return append(f.args(), "--deny-file", "") }, Usage, "usage"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			code, _, errs := f.run(t, c.prep(t, f)...)
			if code != c.code || !strings.Contains(errs, c.msg) || f.childRan() {
				t.Fatalf("exit %d (want %d), child ran %v, stderr %q (want %q)", code, c.code, f.childRan(), errs, c.msg)
			}
		})
	}
}
