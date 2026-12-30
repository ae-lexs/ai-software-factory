package run

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// owner is factory.yaml's owner: the GitHub login of the person every pull
// request a child opens is assigned to (factory#301). A key that is missing,
// empty, not a string or not a login is an error, never a default (K1).
func owner(clone string) (string, error) {
	p := filepath.Join(clone, "factory.yaml")
	b, err := os.ReadFile(p) //nolint:gosec // G304: the clone's factory.yaml
	if err != nil {
		return "", fmt.Errorf("the owner can't be read: %w", err)
	}
	var f struct {
		Owner any `yaml:"owner"`
	}
	if err = yamlio.Decode(b, &f); err != nil {
		return "", fmt.Errorf("the owner can't be read from %s: %w", p, err)
	}
	s, ok := f.Owner.(string)
	switch {
	case f.Owner == nil || ok && s == "":
		return "", fmt.Errorf("%s has no owner: the GitHub login pull requests are assigned to", p)
	case !ok:
		return "", fmt.Errorf("%s: owner is %v, not a GitHub login written as a string", p, f.Owner)
	case !config.IsLogin(s):
		return "", fmt.Errorf("%s: owner is %q, not a GitHub login", p, s)
	}
	return s, nil
}

// checkOwner refuses an owner that can't be read, or that is the agent
// account: the assignee is the person who answers for the work.
func checkOwner(clone, agent string) error {
	o, err := owner(clone)
	if err != nil {
		return err
	}
	if strings.EqualFold(o, agent) {
		return fmt.Errorf("factory.yaml's owner is %s, the agent account; name the person who owns the work", o)
	}
	return nil
}
