package train

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
)

// Help is `factory train --help`.
const Help = `factory train (scripts/train.sh): the deploy train of a repo with a paid
environment (factory#24).

Usage: scripts/train.sh pending OWNER/REPO

pending   what is merged and not deployed. It deploys nothing and changes no
          record; it fetches origin's main in the repo's clone. It prints:
            - the environment, its open window if there is one, and the next
              window's date, or "not scheduled";
            - the commits on main, after the last successful deploy, that touch
              the paths a deploy takes its code from, each with its items
              ("no item" when the subject names only its pull request);
            - the items whose manifest says live_check: owed.

A repo has a train when deploys.yaml names its environment and
those paths. The records are <work root>/../env/<environment>.md, the
environment manifest, and the deploy events file it names (standards/artifacts.md).

Exit 0: the lists are whole. Exit 1: the repo is not in the local config. Exit 2:
usage, no local config, or a repo with no train. Exit 3: a list can't be trusted,
and why: no successful deploy on record, a record or a manifest that is missing
or can't be read, a failed fetch, a deployed commit that isn't on main, or a
declared path that main doesn't have. What could be read is still printed.
`

// Opts is where a run reads from.
type Opts struct {
	Clone string // the factory clone
	Env   config.Env
}

// git runs git in dir, with no GIT_* variable of the caller's, and returns its
// stdout. A fetch ends at the limit every network call has (netcall).
func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // G204: git, arguments as words
	run := cmd.Run
	if netcall.Is("git", args) {
		cmd = exec.Command("git", args...) //nolint:gosec,noctx // G204: the same; netcall.Run ends it with ctx
		run = func() error { return netcall.Run(ctx, cmd) }
	}
	cmd.Dir = dir
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			cmd.Env = append(cmd.Env, kv)
		}
	}
	cmd.Env = append(cmd.Env, "GIT_TERMINAL_PROMPT=0")
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := run(); err != nil {
		return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errb.String()))
	}
	return out.String(), nil
}

// Run runs one subcommand and returns its exit code.
func Run(ctx context.Context, args []string, o Opts, stdout, stderr io.Writer) int {
	if len(args) != 2 || args[0] != "pending" {
		fmt.Fprintln(stderr, "train: usage: scripts/train.sh pending OWNER/REPO (--help)")
		return config.Usage
	}
	repo, err := locate(args[1], o.Env)
	if err == nil {
		var d Declared
		if d, err = ReadDeclared(o.Clone, repo.Name); err == nil {
			return pending(ctx, repo, d, stdout, stderr)
		}
	}
	return fail(stderr, err)
}

func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "train: %v\n", err)
	var ce *config.Error
	switch {
	case errors.As(err, &ce):
		return ce.Code
	case errors.Is(err, ErrNoTrain):
		return config.Usage
	}
	return config.Refused
}

// locate is repo's entry in the local config.
func locate(name string, env config.Env) (config.Repo, error) {
	c, err := config.Load(config.Path(env), env)
	if err != nil {
		return config.Repo{}, err
	}
	for _, r := range c.Repos {
		if strings.EqualFold(r.Name, name) {
			return r, nil
		}
	}
	return config.Repo{}, &config.Error{Code: config.NotConfigured, Msg: name + " is not in FACTORY_REPOS (" + c.Path + ")"}
}

// pending prints every list it can make. One it can't is named on stderr and
// makes the exit code 3; it never prints as an empty one.
func pending(ctx context.Context, repo config.Repo, d Declared, stdout, stderr io.Writer) int {
	code := config.OK
	refuse := func(err error) {
		fmt.Fprintf(stderr, "train: REFUSED %v\n", err)
		code = config.Refused
	}
	fmt.Fprintf(stdout, "%s, environment %s\n", repo.Name, d.Environment)
	env, envErr := ReadEnvironment(repo.Root, repo.Name, d.Environment)
	if envErr != nil {
		refuse(envErr)
	} else {
		if w := env.Window; w == nil {
			fmt.Fprintln(stdout, "window: none open")
		} else {
			fmt.Fprintf(stdout, "window: %s, open by %s at %s, torn down from %s\n", w.ID, w.Owner, w.Commit, w.Deadline)
		}
		next := "not scheduled"
		if env.NextWindow != nil {
			next = *env.NextWindow
		}
		fmt.Fprintf(stdout, "next window: %s\n", next)
		cs, last, err := undeployed(ctx, repo, d, env)
		if err != nil {
			refuse(err)
		} else {
			fmt.Fprintf(stdout, "\nmerged, not deployed: %d (since %s, deployed %s)\n", len(cs), last.Commit[:7], last.Finished.UTC().Format(time.RFC3339))
			for _, c := range cs {
				items := strings.Join(c.Items, " ")
				if items == "" {
					items = "no item"
				}
				fmt.Fprintf(stdout, "  %s  %s  %s\n", c.SHA[:7], items, c.Subject)
			}
		}
	}
	owed, unread, err := OwedChecks(repo.Root)
	if err != nil {
		refuse(err)
		return code
	}
	fmt.Fprintf(stdout, "\nlive checks owed: %d\n", len(owed))
	for _, l := range owed {
		fmt.Fprintf(stdout, "  %s\n", l)
	}
	for _, u := range unread {
		refuse(fmt.Errorf("%w: a manifest that can't be read may owe a check: %s", ErrRecords, u))
	}
	return code
}

func undeployed(ctx context.Context, repo config.Repo, d Declared, env Environment) ([]Commit, Event, error) {
	es, err := ReadEvents(env.Events, repo.Name, d.Environment)
	if err != nil {
		return nil, Event{}, err
	}
	last, ok := LastSuccess(es)
	if !ok {
		return nil, Event{}, fmt.Errorf("%w: %s has no successful deploy of %s to %s, so everything on main may be undeployed", ErrRecords, env.Events, repo.Name, d.Environment)
	}
	cs, err := NotDeployed(ctx, repo.Clone, last.Commit, d.Paths)
	return cs, last, err
}
