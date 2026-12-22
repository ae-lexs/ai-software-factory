package skills

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// clone writes a factory.yaml whose acme/app has the given standards: lines,
// and two skills, go and repo-standards.
func clone(t *testing.T, standards string) (file, dir string) {
	t.Helper()
	root := t.TempDir()
	dir = filepath.Join(root, "skills")
	for _, s := range []string{"go", "repo-standards", "empty"} {
		if err := os.MkdirAll(filepath.Join(dir, s), 0o750); err != nil {
			t.Fatal(err)
		}
		if s == "empty" {
			continue
		}
		if err := os.WriteFile(filepath.Join(dir, s, "SKILL.md"), []byte("# "+s+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	file = filepath.Join(root, "factory.yaml")
	body := "repos:\n  acme/other:\n    merge: pull-request\n  acme/app:\n    merge: pull-request\n" + standards
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return file, dir
}

func TestRead(t *testing.T) {
	block := func(v string) string { return "    standards:\n      commit: conventional\n      " + v + "\n" }
	for _, tc := range []struct {
		name, standards string
		repo            string // acme/app when empty
		want            []string
		err             error
		msg             string
	}{
		{name: "one skill", standards: block("skills: [go]"), want: []string{"go"}},
		{name: "two skills, in order", standards: block("skills: [repo-standards, go]   # why"), want: []string{"repo-standards", "go"}},
		{name: "a block list", standards: block("skills:\n        - go"), want: []string{"go"}},
		{name: "an unknown name", standards: block("skills: [go, nope]"), err: ErrUnknown, msg: `"nope"`},
		{name: "a skill folder with no SKILL.md", standards: block("skills: [empty]"), err: ErrUnknown, msg: `"empty"`},
		{name: "no value", standards: block("skills:"), err: ErrEmpty},
		{name: "null", standards: block("skills: ~"), err: ErrEmpty},
		{name: "an empty list", standards: block("skills: []"), err: ErrEmpty},
		{name: "an empty string", standards: block(`skills: ""`), err: ErrEmpty},
		{name: "a scalar", standards: block("skills: go"), err: ErrMalformed, msg: "not a list"},
		{name: "a mapping", standards: block("skills: {go: true}"), err: ErrMalformed, msg: "not a list"},
		{name: "a list in the list", standards: block("skills: [[go]]"), err: ErrMalformed, msg: "item 1"},
		{name: "a null item", standards: block("skills: [go, ~]"), err: ErrMalformed, msg: "item 2"},
		{name: "a number", standards: block("skills: [1]"), err: ErrMalformed, msg: "item 1"},
		{name: "a path", standards: block("skills: [../skills/go]"), err: ErrMalformed, msg: `"../skills/go"`},
		{name: "a newline in a name", standards: block(`skills: ["go\n"]`), err: ErrMalformed, msg: `"go\n"`},
		{name: "a name twice", standards: block("skills: [go, go]"), err: ErrMalformed, msg: "twice"},
		{name: "no skills key", standards: block("red_commit: no"), err: ErrMissing, msg: "no skills key"},
		{name: "the key twice", standards: block("skills: [go]\n      skills: [go]"), err: ErrUnreadable, msg: "already defined"},
		{name: "no standards block", standards: "", err: ErrMissing, msg: "no standards: block"},
		{name: "a repo that isn't listed", standards: block("skills: [go]"), repo: "acme/none", err: ErrMissing, msg: "not listed"},
		{name: "standards as a list", standards: "    standards: [go]\n", err: ErrUnreadable},
		{name: "not YAML", standards: "    standards: [\n", err: ErrUnreadable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, dir := clone(t, tc.standards)
			repo := tc.repo
			if repo == "" {
				repo = "acme/app"
			}
			got, err := Read(context.Background(), file, repo, dir)
			if tc.err == nil {
				if err != nil || !slices.Equal(got, tc.want) {
					t.Fatalf("got %q, %v; want %q", got, err, tc.want)
				}
				return
			}
			if !errors.Is(err, tc.err) || got != nil {
				t.Fatalf("got %q, %v; want %v", got, err, tc.err)
			}
			if !strings.Contains(err.Error(), tc.msg) {
				t.Fatalf("error %q lacks %q", err, tc.msg)
			}
		})
	}
}

func TestReadFile(t *testing.T) {
	_, dir := clone(t, "")
	if _, err := Read(context.Background(), filepath.Join(t.TempDir(), "factory.yaml"), "acme/app", dir); !errors.Is(err, ErrUnreadable) || !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a missing file: %v; want ErrUnreadable wrapping ErrNotExist", err)
	}
	empty := filepath.Join(t.TempDir(), "factory.yaml")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Read(context.Background(), empty, "acme/app", dir); !errors.Is(err, ErrUnreadable) {
		t.Errorf("an empty file: %v; want ErrUnreadable", err)
	}
}

func TestReadCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Read(ctx, "unused", "acme/app", "unused"); !errors.Is(err, context.Canceled) {
		t.Errorf("got %v; want context.Canceled", err)
	}
}
