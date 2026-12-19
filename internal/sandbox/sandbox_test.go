package sandbox

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// roots is a fixture: every root a real folder under one temp folder, so
// each case changes one thing.
type roots struct {
	base string
	r    Roots
}

func newRoots(t *testing.T) *roots {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	mk := func(name string) string {
		p := filepath.Join(base, name)
		if err := os.MkdirAll(p, 0o750); err != nil {
			t.Fatal(err)
		}
		return p
	}
	return &roots{base: base, r: Roots{
		NotesRepo:    mk("notes"),
		Scratch:      mk("scratch"),
		Clone:        mk("clone"),
		Workdir:      mk("review/out"),
		ChildScratch: filepath.Join(mk("attempt"), "scratch"), // made by the launcher
		UserTemp:     mk("usertemp"),
		ClaudeTemp:   mk("claude-501"),
		Home:         mk("home"),
		AccountHome:  mk("account"),
	}}
}

// both is every spelling of each path, in order (the fixture's temp folder is
// under /tmp or /var, so each root has two).
func both(ps ...string) []string {
	var out []string
	for _, p := range ps {
		out = append(out, spellings(p)...)
	}
	return out
}

// sameSet reports whether got holds each path of want once and nothing else.
// The sandbox reads each list as a set, and the order of a path's two
// spellings follows which one exists: /tmp/claude is resolved to
// /private/tmp/claude first on a Mac where it exists, and kept as written on
// Linux (#192 attempt 3, the native macOS run).
func sameSet(got, want []string) bool {
	g, w := slices.Sorted(slices.Values(got)), slices.Sorted(slices.Values(want))
	return slices.Equal(g, w) && len(slices.Compact(slices.Clone(g))) == len(g)
}

func TestReviewerFragment(t *testing.T) {
	f := newRoots(t)
	b, err := ForRole("reviewer", f.r)
	if err != nil {
		t.Fatalf("ForRole: %v", err)
	}
	if !b.Enabled || !b.FailIfUnavailable || b.AllowUnsandboxedCommands {
		t.Errorf("strict keys: enabled %v failIfUnavailable %v allowUnsandboxedCommands %v", b.Enabled, b.FailIfUnavailable, b.AllowUnsandboxedCommands)
	}
	if b.ExcludedCommands == nil || len(b.ExcludedCommands) != 0 {
		t.Errorf("excludedCommands = %#v, want an empty list (D-B a)", b.ExcludedCommands)
	}
	if b.Network.AllowedDomains == nil || len(b.Network.AllowedDomains) != 0 {
		t.Errorf("allowedDomains = %#v, want an empty list (D3)", b.Network.AllowedDomains)
	}
	for _, c := range []struct {
		list string
		got  []string
		want []string
	}{
		{"denyRead", b.Filesystem.DenyRead, both(f.r.NotesRepo, f.r.Scratch, f.r.Clone)},
		{"allowWrite", b.Filesystem.AllowWrite, both(f.r.Workdir, f.r.ChildScratch)},
		// Attempt 2 (review 1 F1): Claude Code's other default write paths
		// (/tmp/claude, ~/.npm/_logs) are denied too, existing or not.
		{"denyWrite", b.Filesystem.DenyWrite, both(f.r.UserTemp, f.r.ClaudeTemp, "/tmp/claude", filepath.Join(f.r.Home, ".npm", "_logs"), f.r.NotesRepo, f.r.Scratch, f.r.Clone)},
	} {
		if !sameSet(c.got, c.want) {
			t.Errorf("%s = %q, want %q in any order, each once", c.list, c.got, c.want)
		}
		for _, p := range c.got {
			if !filepath.IsAbs(p) {
				t.Errorf("%s holds %q, not an absolute path", c.list, p)
			}
		}
	}
	// Empty lists are written as [], never null: Claude Code reads a null
	// list as "not set", which is not the same as "nothing allowed".
	js, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{`"excludedCommands":[]`, `"allowedDomains":[]`} {
		if !strings.Contains(string(js), k) {
			t.Errorf("JSON %s lacks %s", js, k)
		}
	}
}

// Both macOS spellings of a temp folder are written (revision 1 D2): the
// sandbox is given /tmp/... and /private/tmp/..., whichever the root was.
func TestSpellings(t *testing.T) {
	for _, c := range []struct {
		in   string
		want []string
	}{
		{"/private/tmp/claude-501", []string{"/private/tmp/claude-501", "/tmp/claude-501"}},
		{"/tmp/claude-501", []string{"/tmp/claude-501", "/private/tmp/claude-501"}},
		{"/private/var/folders/x/T", []string{"/private/var/folders/x/T", "/var/folders/x/T"}},
		{"/var/folders/x/T", []string{"/var/folders/x/T", "/private/var/folders/x/T"}},
		{"/private/tmpfoo", []string{"/private/tmpfoo"}},
		{"/Users/a/notes", []string{"/Users/a/notes"}},
	} {
		if got := spellings(c.in); !slices.Equal(got, c.want) {
			t.Errorf("spellings(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// Every refusal is exit 3 (not ready) and names the root (fail-closed table,
// factory#101 convention, rows on #101).
func TestRefusals(t *testing.T) {
	for _, c := range []struct {
		name string
		role string
		mod  func(f *roots)
		want string
	}{
		{"unknown role", "builder", nil, `unknown role "builder"`},
		{"empty role", "", nil, `unknown role ""`},
		{"notes repo not set", "reviewer", func(f *roots) { f.r.NotesRepo = "" }, "the notes repo (FACTORY_NOTES_REPO) is not set"},
		{"scratch not set", "reviewer", func(f *roots) { f.r.Scratch = "" }, "the coordinator scratch (FACTORY_SCRATCH_ROOT) is not set"},
		{"clone not set", "reviewer", func(f *roots) { f.r.Clone = "" }, "the factory clone is not set"},
		{"workdir not set", "reviewer", func(f *roots) { f.r.Workdir = "" }, "the working folder is not set"},
		{"child scratch not set", "reviewer", func(f *roots) { f.r.ChildScratch = "" }, "the child's scratch is not set"},
		{"user temp not set", "reviewer", func(f *roots) { f.r.UserTemp = "" }, "the per-user temp folder is not set"},
		{"claude temp not set", "reviewer", func(f *roots) { f.r.ClaudeTemp = "" }, "Claude Code's sandbox temp folder is not set"},
		{"claude temp relative", "reviewer", func(f *roots) { f.r.ClaudeTemp = "tmp/claude-501" }, "is not an absolute path"},
		{"root on the Data volume spelling", "reviewer", func(f *roots) { f.r.NotesRepo = "/System/Volumes/Data/Users/a/notes" }, "spelling, which the sandbox does not match"},
		{"write root on the Data volume spelling", "reviewer", func(f *roots) { f.r.Workdir = "/System/Volumes/Data/Users/a/out" }, "spelling, which the sandbox does not match"},
		{"root is the account's home", "reviewer", func(f *roots) { f.r.Clone = f.r.AccountHome }, "is / or the home folder"},
		{"account home not set", "reviewer", func(f *roots) { f.r.AccountHome = "" }, "the account's home folder is not set"},
		{"home not set", "reviewer", func(f *roots) { f.r.Home = "" }, "the home folder is not set"},
		{"relative root", "reviewer", func(f *roots) { f.r.NotesRepo = "notes" }, "is not an absolute path"},
		{"missing root", "reviewer", func(f *roots) { f.r.Clone = filepath.Join(f.base, "nope") }, "can't be resolved"},
		{"root is a file", "reviewer", func(f *roots) {
			p := filepath.Join(f.base, "file")
			if err := os.WriteFile(p, nil, 0o600); err != nil {
				panic(err)
			}
			f.r.Scratch = p
		}, "is not a folder"},
		{"root is /", "reviewer", func(f *roots) { f.r.NotesRepo = "/" }, "is / or the home folder"},
		{"root is home", "reviewer", func(f *roots) { f.r.Clone = f.r.Home }, "is / or the home folder"},
		{"root is home by another spelling", "reviewer", func(f *roots) { f.r.Clone = f.r.Home + "/." }, "is / or the home folder"},
		{"write root is /", "reviewer", func(f *roots) { f.r.Workdir = "/" }, "is / or the home folder"},
		{"workdir under the notes repo", "reviewer", func(f *roots) { f.r.Workdir = f.r.NotesRepo }, "overlaps the denied root"},
		{"workdir inside the clone", "reviewer", func(f *roots) {
			p := filepath.Join(f.r.Clone, "sub")
			if err := os.MkdirAll(p, 0o750); err != nil {
				panic(err)
			}
			f.r.Workdir = p
		}, "overlaps the denied root"},
		{"child scratch under the coordinator scratch", "reviewer", func(f *roots) { f.r.ChildScratch = filepath.Join(f.r.Scratch, "child") }, "overlaps the denied root"},
		{"child scratch under Claude Code's temp", "reviewer", func(f *roots) { f.r.ChildScratch = filepath.Join(f.r.ClaudeTemp, "child") }, "overlaps the denied root"},
		{"workdir under the user temp", "reviewer", func(f *roots) {
			p := filepath.Join(f.r.UserTemp, "w")
			if err := os.MkdirAll(p, 0o750); err != nil {
				panic(err)
			}
			f.r.Workdir = p
		}, "overlaps the denied root"},
		{"write root holds a denied root", "reviewer", func(f *roots) { f.r.Workdir = f.base }, "overlaps the denied root"},
		{"workdir through a symlink into the notes repo", "reviewer", func(f *roots) {
			p := filepath.Join(f.base, "link")
			if err := os.Symlink(f.r.NotesRepo, p); err != nil {
				panic(err)
			}
			f.r.Workdir = p
		}, "overlaps the denied root"},
		{"child scratch parent missing", "reviewer", func(f *roots) { f.r.ChildScratch = filepath.Join(f.base, "nope", "scratch") }, "can't be resolved"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newRoots(t)
			if c.mod != nil {
				c.mod(f)
			}
			_, err := ForRole(c.role, f.r)
			var e *Error
			if !errors.As(err, &e) {
				t.Fatalf("err = %v, want a refusal", err)
			}
			if !strings.Contains(e.Error(), c.want) {
				t.Errorf("err = %q, want it to name %q", e.Error(), c.want)
			}
		})
	}
}

// A case-variant spelling of a denied root is the same folder on a
// case-insensitive file system, and must still be refused (#137 review 2 F1).
func TestCaseVariantOverlap(t *testing.T) {
	f := newRoots(t)
	up := filepath.Join(filepath.Dir(f.r.NotesRepo), "NOTES")
	if _, err := os.Stat(up); err != nil {
		t.Skip("case-sensitive file system")
	}
	f.r.Workdir = up
	if _, err := ForRole("reviewer", f.r); err == nil {
		t.Fatal("a case-variant spelling of the notes repo was accepted as a write root")
	}
}

// Attempt 2 (review 1 F6): the deny-only temp folders may not exist yet
// (Claude Code makes /tmp/claude-<uid> on its first run).
func TestMissingClaudeTempAccepted(t *testing.T) {
	f := newRoots(t)
	f.r.ClaudeTemp = filepath.Join(f.base, "not-yet")
	b, err := ForRole("reviewer", f.r)
	if err != nil {
		t.Fatalf("a missing Claude Code temp folder was refused: %v", err)
	}
	if !slices.Contains(b.Filesystem.DenyWrite, f.r.ClaudeTemp) {
		t.Errorf("denyWrite %q lacks %s", b.Filesystem.DenyWrite, f.r.ClaudeTemp)
	}
}
