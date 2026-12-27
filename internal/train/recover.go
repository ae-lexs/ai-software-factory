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

	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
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
	err := k.record(ctx, e, fmt.Sprintf("Deploy: %s, %s to %s.", d.Outcome, d.Began.Format(stamp), k.now().Format(stamp)))
	if err != nil && !errors.Is(err, errForeign) {
		return fmt.Errorf("only the expected resources are recorded; the next tick tries again: %w", err)
	}
	return errors.Join(err, os.Remove(k.notePath()))
}

var (
	// errForeign is something live that the window didn't make.
	errForeign  = errors.New("not this window's")
	errNoWindow = errors.New("it holds no window")
)

// current refuses a manifest that doesn't show the window that is open, which is
// the one in this environment's own copy, and a timer armed for another one. An
// earlier text of the manifest names the same resources and an earlier deadline.
// The copy comes back with the refusal, unless the refusal is about the copy.
func (k *desk) current(e Environment, armed string) (*Window, error) {
	p := k.lastWindow()
	var f struct {
		Window *Window `yaml:"window"`
	}
	b, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	if err == nil {
		if err = yamlio.Decode(b, &f); err == nil && f.Window == nil {
			err = errNoWindow
		}
		if err != nil {
			return nil, fmt.Errorf("%w: %s, the copy of the open window, can't be read: %w", ErrRefused, p, err)
		}
	}
	w, open := e.Window, f.Window
	switch {
	case armed != "" && w != nil && w.ID != armed:
		return open, fmt.Errorf("%w: this timer is armed for %s and the manifest shows %s, so it did nothing; the open window is in %s", ErrRefused, armed, w.ID, p)
	case armed != "" && open != nil && open.ID != armed:
		return nil, fmt.Errorf("%w: this timer is armed for %s and the open window is %s, so it did nothing; see %s", ErrRefused, armed, open.ID, p)
	case w == nil && open == nil:
		return nil, nil //nolint:nilnil // no window is open, and nothing says otherwise
	case w == nil:
		return open, fmt.Errorf("%w: the manifest shows no window and %s is open: put it back from %s, or run `factory train close` when nothing is live", ErrRefused, open.ID, p)
	case open == nil:
		return nil, fmt.Errorf("%w: the manifest shows the window %s and there is no copy of it, %s: an older text of the manifest looks like this", ErrRefused, w.ID, p)
	case w.ID != open.ID || w.Commit != open.Commit || w.Started != open.Started || w.Deadline != open.Deadline || w.Settings != open.Settings:
		return open, fmt.Errorf("%w: the manifest's window %s isn't the open one, %s: put it back from %s", ErrRefused, w.ID, open.ID, p)
	}
	return open, nil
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

// idle is a tick, or a close, with no window in the manifest. A manifest put back
// to an older text looks the same as a closed window, so the job goes only when
// nothing is there, in the project of kept, the window's own copy.
func (k *desk) idle(ctx context.Context, kept *Window) error {
	if kept != nil {
		if kept.Settings != k.hash {
			return k.otherSettings()
		}
		k.label = tag(kept.ID)
	}
	commit, err := git(ctx, k.checkout(), "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		if commit, err = git(ctx, k.repo.Clone, "rev-parse", "--verify", mainRef+"^{commit}"); err != nil {
			return fmt.Errorf("%w: %w", ErrRefused, err)
		}
	}
	if err = k.atCommit(ctx, strings.TrimSpace(commit)); err != nil {
		return err
	}
	live, _, err := k.live(ctx, nil)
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
	if err := os.Remove(k.lastWindow()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return k.o.Scheduler.Disarm(ctx, k.jobLabel())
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
