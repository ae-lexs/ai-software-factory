// Package netcall runs one network command (gh, or a git command that talks to
// a remote) with a limit (factory#218 (b)). The command runs in its own process
// group; at the limit the whole group is killed, and the error names the call
// and the limit. The Go code uses Run; the scripts use `factory timeout`.
package netcall

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

const (
	// LimitVar overrides Limit, in whole seconds, 1 to Max.
	LimitVar = "FACTORY_NET_TIMEOUT"
	// Limit is one network call's.
	Limit = 120 * time.Second
	// Max is the longest LimitVar may set: an override can't turn the limit off.
	Max = 600 * time.Second
	// PushLimit is a git push's, never shorter by LimitVar: the repo's pre-push
	// hook runs inside it, and in a factory repo that is all of make ci-local.
	PushLimit = 30 * time.Minute
	// Expired is `factory timeout`'s exit code at the limit, as timeout(1)'s.
	Expired = 124
)

// ErrExpired is a call that gave no answer within its limit.
var ErrExpired = errors.New("no answer")

// Help is the contract, printed by factory timeout --help.
const Help = `usage: factory timeout COMMAND [ARG...]

Runs one network command (gh ..., git fetch ...) with a limit, for the scripts
(factory#218; macOS has no timeout command). The command gets this process's
stdin, stdout and stderr, and its exit code is passed on.

The limit is 120 s, or FACTORY_NET_TIMEOUT, whole seconds from 1 to 600; any
other value is refused, and nothing runs. A git push has 30 minutes instead:
the pre-push hook runs inside it.

At the limit the command and every process in its group are killed, and one
line on stderr names the call and the limit: "factory timeout: gh api graphql:
no answer in 120s; stopped. ...". A signal that stops this process stops the
command's group too.

Exit: the command's own (128 plus the signal's number when a signal ended it);
124 at the limit; 2 usage or a refused FACTORY_NET_TIMEOUT; 127 when the
command can't be started.
`

var (
	gitNetwork = []string{"fetch", "push", "pull", "clone", "ls-remote"}
	ghGroups   = []string{"api", "pr", "issue", "repo", "run", "project", "auth"}
)

// Is reports whether a command talks to the network: every gh command, and
// git's remote ones. git's own -C DIR is skipped.
func Is(name string, args []string) bool {
	switch filepath.Base(name) {
	case "gh":
		return true
	case "git":
		return slices.Contains(gitNetwork, sub(args))
	}
	return false
}

func sub(args []string) string {
	for len(args) > 1 && args[0] == "-C" {
		args = args[2:]
	}
	if len(args) == 0 {
		return ""
	}
	return args[0]
}

// Name is the call as a reason names it: git and its subcommand, or gh, its
// group and the word after it. Never the other arguments: a query or a body
// can be long.
func Name(name string, args []string) string {
	base := filepath.Base(name)
	if base == "gh" && len(args) > 1 && slices.Contains(ghGroups, args[0]) && !strings.HasPrefix(args[1], "-") {
		return base + " " + args[0] + " " + args[1]
	}
	return strings.TrimSpace(base + " " + sub(args))
}

// For is the limit of a call, by the override in LimitVar.
func For(name string, args []string, override string) (time.Duration, error) {
	limit := Limit
	if override != "" {
		n, err := strconv.Atoi(override)
		if err != nil || n < 1 || n > int(Max/time.Second) {
			return 0, fmt.Errorf("%s is %q: a network call's limit is whole seconds, 1 to %d", LimitVar, override, int(Max/time.Second))
		}
		limit = time.Duration(n) * time.Second
	}
	if filepath.Base(name) == "git" && sub(args) == "push" {
		limit = PushLimit
	}
	return limit, nil
}

// Run runs cmd, built with exec.Command and not started, with its call's limit.
// At the limit it kills cmd's process group and returns an error that wraps
// ErrExpired; when ctx ends first, it kills the group and returns ctx's error.
// Otherwise the error is cmd.Wait's.
func Run(ctx context.Context, cmd *exec.Cmd) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	err := bounded(ctx.Done(), cmd)
	if errors.Is(err, errStopped) {
		return fmt.Errorf("%w: %w", err, ctx.Err())
	}
	return err
}

// Bounded is Run for a caller that has no context: only the limit ends cmd.
func Bounded(cmd *exec.Cmd) error { return bounded(nil, cmd) }

var errStopped = errors.New("stopped")

func bounded(stop <-chan struct{}, cmd *exec.Cmd) error {
	args := cmd.Args[1:]
	limit, err := For(cmd.Path, args, os.Getenv(LimitVar))
	if err != nil {
		return err
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.WaitDelay = time.Second // what the command left behind can't hold the pipes
	if err = cmd.Start(); err != nil {
		return err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	t := time.NewTimer(limit)
	defer t.Stop()
	select {
	case err = <-done:
		if errors.Is(err, exec.ErrWaitDelay) { // it exited 0
			return nil
		}
		return err
	case <-t.C:
		err = fmt.Errorf("%s: %w in %s; stopped. If it was a write, whether it took effect isn't known", Name(cmd.Path, args), ErrExpired, short(limit))
	case <-stop:
		err = fmt.Errorf("%s: %w", Name(cmd.Path, args), errStopped)
	}
	_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) // the group; ESRCH: it just ended
	_ = <-done                                          // reaped; its own error is the kill
	return err
}

// short is a limit in seconds, as FACTORY_NET_TIMEOUT gives it.
func short(d time.Duration) string { return strconv.Itoa(int(d/time.Second)) + "s" }

// Main is `factory timeout`.
func Main(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 || strings.HasPrefix(args[0], "-") {
		fmt.Fprint(stderr, Help)
		return config.Usage
	}
	if _, err := For(args[0], args[1:], os.Getenv(LimitVar)); err != nil {
		fmt.Fprintf(stderr, "factory timeout: REFUSED %v\n", err)
		return config.Usage
	}
	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec,noctx // G204: the calling script's own command; Run ends it with ctx
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	err := Run(ctx, cmd)
	var ee *exec.ExitError
	switch {
	case err == nil:
		return config.OK
	case errors.Is(err, ErrExpired):
		fmt.Fprintf(stderr, "factory timeout: %v\n", err)
		return Expired
	case errors.As(err, &ee):
		if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
			return 128 + int(ws.Signal())
		}
		return ee.ExitCode()
	case ctx.Err() != nil:
		fmt.Fprintf(stderr, "factory timeout: %v\n", err)
		return 128 + int(syscall.SIGTERM)
	}
	fmt.Fprintf(stderr, "factory timeout: %v\n", err)
	return 127
}
