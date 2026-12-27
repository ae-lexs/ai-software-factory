package train

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// What a later command does about a process that died, a manifest that was put
// back, and a teardown that was refused.

// deploying is the note that a deploy began, kept until it is recorded. When
// `open` dies, the next tick finishes the recording from it.
type deploying struct {
	Window  string    `json:"window"`
	Began   time.Time `json:"began"`
	Outcome string    `json:"outcome"` // empty while it runs
}

func (k *desk) notePath() string { return filepath.Join(k.dir, "deploying.json") }

func (k *desk) note(d deploying) error {
	b, err := json.Marshal(d)
	if err == nil {
		err = os.WriteFile(k.notePath(), b, 0o600)
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return nil
}

// finish writes the deploy's event and what is live, then drops the note. It
// can be run again after it failed partway.
func (k *desk) finish(ctx context.Context, e *Environment, d deploying) error {
	if err := k.event(*e, e.Window, d.Began, d.Outcome); err != nil {
		return err
	}
	if err := k.record(ctx, e, fmt.Sprintf("Deploy: %s, %s to %s.", d.Outcome, d.Began.Format(stamp), k.now().Format(stamp))); err != nil {
		return fmt.Errorf("only the expected resources are recorded; the next tick tries again: %w", err)
	}
	return os.Remove(k.notePath())
}

// settle stops a command that a dead process left running, before anything
// reads what is live: a deploy still under way would make resources after the
// window closed. Then it records the deploy that was cut.
func (k *desk) settle(ctx context.Context, e *Environment) error {
	stopped, err := k.o.Runner.Stop(ctx, filepath.Join(k.dir, "running"))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRefused, err)
	}
	if stopped {
		k.say("a command was still running and its session was gone: stopped")
	}
	b, err := os.ReadFile(k.notePath())
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	var d deploying
	if err == nil {
		err = json.Unmarshal(b, &d)
	}
	if err != nil {
		return fmt.Errorf("%w: %s: %w; remove it once `factory train record` has recorded what is live", ErrRecords, k.notePath(), err)
	}
	if e.Window == nil || e.Window.ID != d.Window {
		return nil
	}
	if d.Outcome == "" {
		d.Outcome = "stopped"
	}
	k.o.Scheduler.Awake(ctx)
	if err = k.mine(ctx, e.Window); err != nil {
		return err
	}
	if err = k.finish(ctx, e, d); err != nil {
		return err
	}
	text := fmt.Sprintf("The session that opened the %s window of %s ended before its deploy was recorded. It is recorded now, as %s, and torn down from %s.", k.d.Environment, k.repo.Name, d.Outcome, e.Window.Deadline)
	k.say("%s", text)
	if err := k.o.Notify(ctx, text); err != nil {
		k.say("the notification failed: %v", err)
	}
	return nil
}

// idle is a tick with no window on record. A manifest put back to an older text
// looks the same as a closed window, so the job goes only when nothing is there.
func (k *desk) idle(ctx context.Context) error {
	commit, err := git(ctx, k.checkout(), "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		if commit, err = git(ctx, k.repo.Clone, "rev-parse", "--verify", mainRef+"^{commit}"); err != nil {
			return fmt.Errorf("%w: %w", ErrRefused, err)
		}
	}
	if err = k.atCommit(ctx, strings.TrimSpace(commit)); err != nil {
		return err
	}
	live, err := k.inventory(ctx, "live", k.d.Commands.Live)
	if err != nil {
		return err
	}
	left, err := k.inventory(ctx, "remaining", k.d.Commands.Remaining)
	if err != nil {
		return err
	}
	if there := both(live, left); len(there) > 0 {
		return fmt.Errorf("%w: the manifest shows no window and these are there, so the timer stays: %s; put the window back from %s, or tear down by hand", ErrRefused, strings.Join(there, ", "), k.lastWindow())
	}
	_ = os.Remove(k.notePath())
	return k.o.Scheduler.Disarm(ctx, k.label())
}

// both is the names in either list, once each.
func both(a, b []string) []string {
	out := slices.Concat(a, b)
	slices.Sort(out)
	return slices.Compact(out)
}

func (k *desk) refusalPath() string { return filepath.Join(k.dir, "refusal") }

// remember keeps a tick's failure for status, and drops it after a good one.
func (k *desk) remember(err error) error {
	if err == nil {
		if rerr := os.Remove(k.refusalPath()); !errors.Is(rerr, os.ErrNotExist) {
			return rerr
		}
		return nil
	}
	return os.WriteFile(k.refusalPath(), []byte(k.now().Format(stamp)+" "+err.Error()), 0o600)
}

// overdue is an error when the window is past its limit and nobody is at work.
func (k *desk) overdue(deadline time.Time) error {
	b, rerr := os.ReadFile(k.refusalPath())
	release, err := k.lock()
	if errors.Is(err, errBusy) {
		return nil
	}
	if err != nil {
		return err
	}
	release()
	if rerr == nil {
		return fmt.Errorf("%w: the environment is still there; the last tick: %s", ErrRefused, b)
	}
	if k.now().Sub(deadline) > 10*time.Minute {
		return fmt.Errorf("%w: the environment is still there, and no tick has said why: is the job running? See %s", ErrRefused, filepath.Join(k.dir, "logs", "tick.log"))
	}
	return nil
}

// jobFiles is whether what the job runs is still on disk.
func (k *desk) jobFiles() bool {
	for _, f := range []string{"bin/factory", "config", "factory.yaml", "deploys.yaml"} {
		if _, err := os.Stat(filepath.Join(k.dir, f)); err != nil {
			return false
		}
	}
	return true
}

// masked is an error whose text has no setting's value.
type masked struct {
	error
	text string
}

func (m masked) Error() string { return m.text }
func (m masked) Unwrap() error { return m.error }

func (k *desk) mask(err error) error {
	if err == nil {
		return nil
	}
	return masked{err, k.clean.Replace(err.Error())}
}
