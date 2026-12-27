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
		err = put(k.notePath(), b, 0o600)
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return nil
}

// noted is the note, or nil when there is none.
func (k *desk) noted() (*deploying, error) {
	b, err := os.ReadFile(k.notePath())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil //nolint:nilnil // no deploy waits to be recorded
	}
	var d deploying
	if err == nil {
		err = json.Unmarshal(b, &d)
	}
	if err == nil && (d.Window == "" || d.Began.IsZero()) {
		err = errHalf
	}
	if err != nil {
		return nil, fmt.Errorf("%w: the note of a deploy can't be read; %s: %s: %w", ErrRecords, fix(k.repo.Name), k.notePath(), err)
	}
	return &d, nil
}

// lost is the note that should be there and isn't: a window is open, no deploy
// event has its id, and no note says that its deploy began. nil: none is.
func (k *desk) lost(e Environment) (*deploying, error) {
	es, err := ReadEvents(e.Events, k.repo.Name, k.d.Environment)
	if err != nil {
		return nil, err
	}
	if slices.ContainsFunc(es, func(v Event) bool { return v.Window == e.Window.ID }) {
		return nil, nil //nolint:nilnil // the deploy is on record
	}
	began, err := time.Parse(stamp, e.Window.Started)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return &deploying{Window: e.Window.ID, Began: began}, nil
}

// noteLost is an error when the note can't be read, and says so when it is
// missing: the next tick puts that right by itself.
func (k *desk) noteLost(e Environment) error {
	d, err := k.noted()
	if err != nil || e.Window == nil || d != nil && d.Window == e.Window.ID {
		return err
	}
	lost, err := k.lost(e)
	if err != nil {
		return err
	}
	if lost != nil {
		k.say("the deploy of window %s isn't on record and its note is missing: the next tick records it as stopped; or %s", e.Window.ID, fix(k.repo.Name))
	}
	return nil
}

// stop ends a command that a dead process left running.
func (k *desk) stop(ctx context.Context) error {
	stopped, err := k.o.Runner.Stop(ctx, filepath.Join(k.dir, "running"))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRefused, err)
	}
	if stopped {
		k.say("a command was still running and its session was gone: stopped")
	}
	return nil
}

// cmpID is a window's id, or one later than any when there is none.
func cmpID(w *Window) string {
	if w == nil {
		return "~"
	}
	return w.ID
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
	if rerr := os.Remove(k.notePath()); !errors.Is(rerr, os.ErrNotExist) {
		err = errors.Join(err, rerr)
	}
	return err
}

var (
	// errForeign is something live that the window didn't make.
	errForeign  = errors.New("not this window's")
	errNoWindow = errors.New("it holds no window")
	errHalf     = errors.New("part of it is missing")
)

// copied is the open window's own copy, or nil when there is none.
func (k *desk) copied() (*Window, error) {
	var f struct {
		Window *Window `yaml:"window"`
	}
	b, err := os.ReadFile(k.lastWindow())
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil //nolint:nilnil // no window is open, as far as the copy goes
	}
	if err == nil {
		err = yamlio.Decode(b, &f)
	}
	switch {
	case err != nil:
	case f.Window == nil:
		err = errNoWindow
	case f.Window.half():
		err = errHalf
	default:
		return f.Window, nil
	}
	return nil, fmt.Errorf("%w: the copy of the open window can't be read; %s: %s: %w", ErrRefused, fix(k.repo.Name), k.lastWindow(), err)
}

// current refuses a manifest that doesn't show the window that is open, which is
// the one in this environment's own copy, and a timer armed for another one. An
// earlier text of the manifest names the same resources and an earlier deadline.
// The copy comes back with the refusal, unless the refusal is about the copy.
func (k *desk) current(ctx context.Context, e Environment, armed string) (*Window, error) {
	p, repair := k.lastWindow(), fix(k.repo.Name)
	open, err := k.copied()
	if err != nil {
		return nil, err
	}
	w := e.Window
	switch {
	case armed > cmpID(w) && w.same(open):
		return open, fmt.Errorf("%w: the manifest and the copy show an earlier window; %s: this timer is armed for %s and they show %s, so it did nothing; see %s", ErrRefused, repair, armed, w.ID, p)
	case armed != "" && w != nil && w.ID != armed && w.same(open):
		return open, fmt.Errorf("%w: this timer is another window's, so it did nothing; `factory train close %s` tears down now and removes it: it is armed for %s and the open window is %s; see %s", ErrRefused, k.repo.Name, armed, open.ID, p)
	case armed != "" && w != nil && w.ID != armed:
		return open, fmt.Errorf("%w: the manifest shows another window; %s: this timer is armed for %s and the manifest shows %s, so it did nothing; the open window is in %s", ErrRefused, repair, armed, w.ID, p)
	case armed != "" && open != nil && open.ID != armed:
		return nil, fmt.Errorf("%w: this timer is another window's; %s: it is armed for %s and the open window is %s, so it did nothing; see %s", ErrRefused, repair, armed, open.ID, p)
	case w == nil && open == nil:
		if armed != "" {
			return nil, nil //nolint:nilnil // idle looks at what is there
		}
		j, _, jerr := k.armedFor(ctx)
		if jerr != nil {
			return nil, jerr
		}
		if j != nil {
			return nil, fmt.Errorf("%w: no file shows the window that the timer is armed for; %s: it is %s; when nothing of it is left, the timer removes itself at its next tick", ErrRefused, repair, j.ID)
		}
		return nil, nil //nolint:nilnil // no window is open, and nothing says otherwise
	case w == nil:
		return open, fmt.Errorf("%w: the manifest shows no window; %s, or `factory train close` when nothing is live: %s is open, by %s", ErrRefused, repair, open.ID, p)
	case open == nil:
		return nil, fmt.Errorf("%w: the manifest's window has no copy; %s: an older text of the manifest looks like this: %s, and no %s", ErrRefused, repair, w.ID, p)
	case !w.same(open):
		return open, fmt.Errorf("%w: the manifest's window isn't the open one; %s: it shows %s, and %s is open, by %s", ErrRefused, repair, w.ID, open.ID, p)
	}
	return open, nil
}

// settle stops a command that a dead process left running, before anything
// reads what is live: a deploy still under way would make resources after the
// window closed. Then it records the deploy that was cut.
func (k *desk) settle(ctx context.Context, e *Environment) error {
	if err := k.stop(ctx); err != nil {
		return err
	}
	noted, err := k.noted()
	if err != nil || e.Window == nil {
		return err
	}
	if noted == nil || noted.Window != e.Window.ID {
		lost, lerr := k.lost(*e)
		if lerr != nil { // a teardown doesn't wait for the events file
			k.say("whether the deploy is on record isn't known: %v", lerr)
			return nil
		}
		if lost == nil {
			return nil
		}
		if err = k.note(*lost); err != nil { // kept until it is all recorded
			return err
		}
		noted = lost
	}
	d := *noted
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
	if d := k.o.Env.Getenv(digestVar); kept == nil && d != "" && d != k.hash {
		return k.otherSettings() // no copy, and the job knows better
	}
	there, err := k.there(ctx)
	if err != nil {
		return err
	}
	if len(there) > 0 {
		return fmt.Errorf("%w: the manifest shows no window and these are there; %s, or tear down by hand; the timer stays: %s; the copy, if there is one, is %s", ErrRefused, fix(k.repo.Name), strings.Join(there, ", "), k.lastWindow())
	}
	_ = os.Remove(k.notePath())
	if err := k.dropCopy(); err != nil {
		return err
	}
	return k.o.Scheduler.Disarm(ctx, k.jobLabel())
}

// there is what is live or billable, with no window to compare it with.
func (k *desk) there(ctx context.Context) ([]string, error) {
	commit, err := git(ctx, k.checkout(), "rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		if commit, err = git(ctx, k.repo.Clone, "rev-parse", "--verify", mainRef+"^{commit}"); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrRefused, err)
		}
	}
	if err = k.atCommit(ctx, strings.TrimSpace(commit)); err != nil {
		return nil, err
	}
	live, _, err := k.live(ctx, nil)
	if err != nil {
		return nil, err
	}
	left, err := k.inventory(ctx, "remaining", k.d.Commands.Remaining)
	if err != nil {
		return nil, err
	}
	return both(live, left), nil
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
