// Package skills reads the skills a target repo's work loads: the `skills`
// key of its standards: block in factory.yaml (factory#149, A1). It decodes the
// file through internal/yamlio, the only package that imports the YAML library
// (ADR-001 D4). scripts/repo-standards.sh is its caller.
package skills

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Why a skills value is refused. Every error Read returns, but for a
// canceled context's, wraps one of them.
var (
	// ErrUnreadable: the file is missing or unreadable, isn't YAML, repeats a
	// key, or has another shape; or a skill's file can't be looked up.
	ErrUnreadable = errors.New("can't be read")
	// ErrMissing: the repo, its standards: block or the skills key isn't there.
	ErrMissing = errors.New("skills is not declared")
	// ErrEmpty: the key has no value, or an empty list.
	ErrEmpty = errors.New("skills is empty")
	// ErrMalformed: the value is not a list of distinct skill names.
	ErrMalformed = errors.New("skills is malformed")
	// ErrUnknown: a name has no skills/<name>/SKILL.md.
	ErrUnknown = errors.New("skills names an unknown skill")
)

// nameRE is the only shape a skill's name may take: a folder name, so never a
// path.
var nameRE = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type file struct {
	Repos map[string]struct {
		Standards map[string]any `yaml:"standards"`
	} `yaml:"repos"`
}

// Read returns the skills of repo (OWNER/REPO) in the factory.yaml at path, in
// order. Each name has a SKILL.md in its folder under dir.
func Read(ctx context.Context, path, repo, dir string) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the path is a factory.yaml, named by the caller on purpose
	if err != nil {
		return nil, fmt.Errorf("%s: %w: %w", path, ErrUnreadable, err)
	}
	var f file
	if err = yamlio.Decode(b, &f); err != nil {
		return nil, fmt.Errorf("%s: %w: %w", path, ErrUnreadable, err)
	}
	r, ok := f.Repos[repo]
	if !ok {
		return nil, fmt.Errorf("%s: %w: the repo is not listed in the repos: block", repo, ErrMissing)
	}
	if r.Standards == nil {
		return nil, fmt.Errorf("%s: %w: no standards: block (docs/design/STANDARDS.md)", repo, ErrMissing)
	}
	v, ok := r.Standards["skills"]
	if !ok {
		return nil, fmt.Errorf("%s: %w: standards: has no skills key; add one, for example skills: [go]", repo, ErrMissing)
	}
	names, err := list(v)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", repo, err)
	}
	for _, n := range names {
		if err = known(dir, n); err != nil {
			return nil, fmt.Errorf("%s: %w", repo, err)
		}
	}
	return names, nil
}

// list is the decoded value as a list of distinct skill names.
func list(v any) ([]string, error) {
	const want = "want a list of names, for example [go]"
	if v == nil || v == "" {
		return nil, fmt.Errorf("%w: %s", ErrEmpty, want)
	}
	items, ok := v.([]any)
	if !ok {
		return nil, fmt.Errorf("%w: it is not a list; %s", ErrMalformed, want)
	}
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: %s", ErrEmpty, want)
	}
	names := make([]string, 0, len(items))
	for i, it := range items {
		n, ok := it.(string)
		if !ok {
			return nil, fmt.Errorf("%w: item %d is not a name; %s", ErrMalformed, i+1, want)
		}
		if !nameRE.MatchString(n) {
			return nil, fmt.Errorf("%w: %q is not a skill's name (lower-case letters, digits and single hyphens)", ErrMalformed, n)
		}
		if slices.Contains(names, n) {
			return nil, fmt.Errorf("%w: %q is listed twice", ErrMalformed, n)
		}
		names = append(names, n)
	}
	return names, nil
}

// Valid reports whether name has the shape of a skill's name, so that it is a
// folder's name and never a path.
func Valid(name string) bool { return nameRE.MatchString(name) }

// known refuses a name with no SKILL.md under dir.
func known(dir, name string) error {
	p := filepath.Join(dir, name, "SKILL.md")
	st, err := os.Stat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("%w: no skill %q (skills/%s/SKILL.md)", ErrUnknown, name, name)
	case err != nil:
		return fmt.Errorf("%s: %w: %w", p, ErrUnreadable, err)
	case !st.Mode().IsRegular():
		return fmt.Errorf("%w: %q has a SKILL.md that is not a file", ErrUnknown, name)
	}
	return nil
}
