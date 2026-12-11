// Package pin reads the version of `factory` a factory clone expects:
// tooling.factory.version in its factory.yaml (ADR-001 D5). It decodes the
// file through internal/yamlio, the only package that imports the YAML
// library (ADR-001 D4, enforced by depguard).
package pin

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// ErrUnreadable is returned when the pin can't be read: the file is missing or
// unreadable, isn't YAML, repeats a key, or holds no well-formed version.
var ErrUnreadable = errors.New("the pin can't be read")

// ErrMismatch is returned when the clone pins another version than the binary's.
var ErrMismatch = errors.New("the pin differs from this binary's version")

// versionRE is the only shape a pin may take: MAJOR.MINOR.PATCH.
var versionRE = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+$`)

type file struct {
	Tooling struct {
		Factory struct {
			Version string `yaml:"version"`
		} `yaml:"factory"`
	} `yaml:"tooling"`
}

// Read returns tooling.factory.version from the factory.yaml at path.
// Every failure wraps ErrUnreadable.
func Read(ctx context.Context, path string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the path is the clone's factory.yaml, named by the caller on purpose
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrUnreadable, err)
	}
	var f file
	// Unique keys are on by default in v4 (a repeated key is an error).
	if err := yamlio.Decode(b, &f); err != nil {
		return "", fmt.Errorf("%w: %s: %w", ErrUnreadable, path, err)
	}
	v := f.Tooling.Factory.Version
	if !versionRE.MatchString(v) {
		return "", fmt.Errorf("%w: %s: tooling.factory.version is %q, want MAJOR.MINOR.PATCH", ErrUnreadable, path, v)
	}
	return v, nil
}

// Check compares the pin in clone's factory.yaml with own, the binary's
// version. It returns nil when they match, and an error naming both
// otherwise: ErrUnreadable or ErrMismatch.
func Check(ctx context.Context, clone, own string) error {
	path := filepath.Join(clone, "factory.yaml")
	want, err := Read(ctx, path)
	if err != nil {
		return fmt.Errorf("%w; this binary is %s", err, own)
	}
	if want != own {
		return fmt.Errorf("%w: %s pins factory %s (tooling.factory.version), this binary is %s; run make install in %s", ErrMismatch, path, want, own, clone)
	}
	return nil
}
