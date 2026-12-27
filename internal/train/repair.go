package train

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// `factory train repair` (#271): the manifest's window, its copy and the note of
// a deploy agree again. It writes those three and nothing else. It never
// deploys, tears down, stops a process or removes the timer.

// Where the job keeps what never changes in its window, for when a file that
// shows it is damaged, or none does.
const (
	digestVar   = "FACTORY_TRAIN_DIGEST"
	commitVar   = "FACTORY_TRAIN_COMMIT"
	deadlineVar = "FACTORY_TRAIN_DEADLINE"
)

// fix is what a refusal about one of the three files says to run.
func fix(repo string) string {
	return "run `factory train repair " + repo + "`, which destroys nothing"
}

// unreadable is a manifest that can't be read, and what to run. A notification
// is cut at 200 characters, so that comes before the path.
func unreadable(repo string, err error) error {
	return fmt.Errorf("the environment manifest can't be read; %s: %w", fix(repo), err)
}

// found is what repair starts from.
type found struct {
	env    Environment
	envEr  error // the manifest can't be read
	kept   *Window
	copEr  error   // the copy can't be read
	notEr  error   // the note can't be read
	job    *Window // what the timer was armed with, nil with no timer
	loaded bool    // launchd has the job, not only its file
}

// repair is `factory train repair`, the lock held.
func (k *desk) repair(ctx context.Context) error {
	f, err := k.find(ctx)
	if err != nil {
		return err
	}
	// Two files that agree on a later window than the timer's are right: `open`
	// writes them before it arms the timer.
	var timer error
	armed := ""
	if f.job != nil {
		armed = f.job.ID
	}
	if f.job != nil && f.envEr == nil && f.kept != nil && f.kept.same(f.env.Window) && f.kept.ID > f.job.ID {
		_, timer = k.current(ctx, f.env, armed)
		f.job, armed = nil, ""
	}
	want, err := k.which(ctx, f)
	if err != nil {
		return err
	}
	if want != nil && timer == nil && (f.job == nil || !f.loaded) {
		timer = fmt.Errorf("%w: no timer is armed for the open window, so nothing tears it down by itself: `factory train close %s` tears down now", ErrRefused, k.repo.Name)
	}
	var wrong []string
	if f.envEr != nil || !want.equal(f.env.Window) {
		wrong = append(wrong, "the manifest's window")
	}
	badCopy := f.copEr != nil || !want.equal(f.kept)
	if badCopy {
		wrong = append(wrong, "its copy")
	}
	records := len(wrong) > 0
	// Everything that can refuse comes before the first write.
	after := f.env
	if f.envEr != nil {
		if _, after, err = k.compose(f.env.Path, want); err != nil {
			return damagedElsewhere(err)
		}
	}
	after.Window = want
	begun, err := k.unnoted(after, f)
	if err != nil {
		return err
	}
	if f.notEr != nil || begun != nil {
		wrong = append(wrong, "the note of its deploy")
	}
	if len(wrong) == 0 {
		k.say("nothing to repair: %s", shown(want, timer == nil))
		return timer
	}
	what := "Repaired: " + strings.Join(wrong, ", ") + "."
	lines := []string{k.line("%s Nothing was destroyed.", what)}
	if b, rerr := os.ReadFile(f.env.Path); rerr == nil && want != nil && !strings.Contains(string(b), "\n## Window "+want.ID) {
		lines = append([]string{"", "## Window " + want.ID, ""}, lines...)
	}
	if records {
		if _, _, err = k.compose(f.env.Path, want, lines...); err != nil {
			return damagedElsewhere(err)
		}
		if err = k.keep(f.env.Path, false); err != nil {
			return err
		}
		if badCopy {
			if err = k.keep(k.lastWindow(), true); err != nil {
				return err
			}
		}
		if err = k.save(&f.env, want, lines...); err != nil {
			return err
		}
	}
	if f.notEr != nil {
		if err = k.keep(k.notePath(), true); err != nil {
			return err
		}
	}
	if begun != nil {
		if err = k.note(*begun); err != nil {
			return err
		}
	}
	k.say("%s What was there is in %s, as *.damaged-*.", what, k.dir)
	e, err := k.read()
	if err == nil {
		_, err = k.current(ctx, e, armed)
	}
	if err != nil {
		return fmt.Errorf("still not right after the repair: %w", err)
	}
	k.say("%s", shown(want, timer == nil))
	if want == nil && f.loaded {
		k.say("the timer removes itself at its next tick, once nothing is left")
	}
	return timer
}

func damagedElsewhere(err error) error {
	return fmt.Errorf("the manifest is damaged outside its window; take it back from git and run this again: %w", err)
}

// unnoted is the note to write: a deploy began and nothing that can be read says
// so. A damaged events file stops it only when the note is what needs repair.
func (k *desk) unnoted(e Environment, f found) (*deploying, error) {
	if e.Window == nil {
		return nil, nil //nolint:nilnil // no window, no deploy
	}
	if f.notEr == nil {
		if d, err := k.noted(); err != nil || d != nil && d.Window == e.Window.ID {
			return nil, err
		}
	}
	lost, err := k.lost(e)
	if err != nil && f.notEr == nil {
		k.say("whether the deploy is on record isn't known: %v", err)
		return nil, nil //nolint:nilnil // the window matters more
	}
	return lost, err
}

func shown(w *Window, armed bool) string {
	if w == nil {
		return "no window is open"
	}
	s := fmt.Sprintf("window %s is on record, %d resources", w.ID, len(w.Resources))
	if armed {
		s += ", torn down from " + w.Deadline
	}
	return s
}

// armedFor is what the timer's job says of its window, nil when there is no job,
// and whether launchd has it.
func (k *desk) armedFor(ctx context.Context) (*Window, bool, error) {
	label := k.jobLabel()
	bad := func(err error) (*Window, bool, error) {
		return nil, false, fmt.Errorf("%w: the timer's own file can't be read, so it can't say which window is open; remove the timer by hand (`launchctl bootout gui/$(id -u)/%s`, then delete %s.plist in ~/Library/LaunchAgents), then %s: %w", ErrRefused, label, label, fix(k.repo.Name), err)
	}
	j, there, err := k.o.Scheduler.Loaded(ctx, label)
	if err != nil {
		return bad(err)
	}
	if !there {
		return nil, false, nil
	}
	w := &Window{Deadline: j.Env[deadlineVar], Commit: j.Env[commitVar], Settings: j.Env[digestVar]}
	if i := slices.Index(j.Argv, "--window"); i >= 0 && i+1 < len(j.Argv) {
		w.ID = j.Argv[i+1]
	}
	w.Started = w.ID
	_, ierr := time.Parse(stamp, w.ID)
	_, derr := time.Parse(stamp, w.Deadline)
	if err = errors.Join(ierr, derr); err != nil {
		return bad(err)
	}
	if w.Commit == "" || w.Settings == "" {
		return bad(errHalf)
	}
	return w, k.o.Scheduler.Armed(ctx, label), nil
}

func (k *desk) find(ctx context.Context) (found, error) {
	f := found{}
	var err error
	if f.job, f.loaded, err = k.armedFor(ctx); err != nil {
		return f, err
	}
	f.env, f.envEr = ReadEnvironment(k.repo.Root, k.repo.Name, k.d.Environment)
	f.env.Path = environmentPath(k.repo.Root, k.d.Environment)
	f.kept, f.copEr = k.copied()
	_, f.notEr = k.noted()
	return f, nil
}

// which is the window that is open, or nil for none. What never changes in it
// comes from the timer's job; with no timer the two files have to agree on it.
func (k *desk) which(ctx context.Context, f found) (*Window, error) {
	shows := f.env.Window
	if f.envEr != nil {
		shows = nil
	}
	if f.job == nil {
		w, err := k.agreed(f, shows)
		if err != nil || w == nil {
			return nil, err
		}
		if w.Settings != k.hash {
			return nil, k.otherSettings()
		}
		return w, nil
	}
	if f.job.Settings != k.hash {
		return nil, k.otherSettings()
	}
	w := *f.job
	w.add(f.kept)
	w.add(shows)
	if len(w.Resources) > 0 {
		return &w, nil
	}
	// No file shows it: what is live and carries its label is what it made.
	byHand := func(err error) (*Window, error) {
		return nil, fmt.Errorf("no file shows the window %s, and what is there can't be told; put this right and run this again, or tear down by hand with the repo's own commands: %w", w.ID, err)
	}
	if err := k.stop(ctx); err != nil {
		return byHand(err)
	}
	if err := k.mine(ctx, &w); err != nil {
		return byHand(err)
	}
	live, foreign, err := k.live(ctx, &w)
	if err != nil {
		return byHand(err)
	}
	if w.Resources = missing(live, foreign); len(w.Resources) > 0 {
		w.Owner = "unknown"
		k.say("no file shows the window %s: its record is made again from the timer and from what is live with its label. Its owner and riders are lost.", w.ID)
		if len(foreign) > 0 {
			k.say("not this window's, so the teardown will refuse until they are moved out: %s", strings.Join(foreign, ", "))
		}
		return &w, nil
	}
	there, err := k.there(ctx)
	if err != nil {
		return byHand(err)
	}
	if len(there) > 0 {
		return nil, fmt.Errorf("%w: nothing shows which window made these, and they are there: %s; move them out, or tear down by hand, and run this again", ErrRefused, strings.Join(there, ", "))
	}
	return nil, nil //nolint:nilnil // nothing of the window is left
}

// agreed is the window that the copy and the manifest show, when no timer can
// say which of them is right.
func (k *desk) agreed(f found, shows *Window) (*Window, error) {
	const git = "take the manifest back from git and run this again"
	w := cmp.Or(f.kept, shows)
	switch {
	case f.kept != nil && shows != nil && f.kept.ID < shows.ID:
		return nil, fmt.Errorf("%w: the copy shows an earlier window than the manifest, and no timer is armed; if %s is closed, delete %s and run this again", ErrRefused, f.kept.ID, k.lastWindow())
	case f.kept != nil && shows != nil && f.kept.ID == shows.ID && !f.kept.same(shows):
		return nil, fmt.Errorf("%w: the copy and the manifest show the window %s with another commit, deadline, start or settings, and no timer is armed to say which is right; put the wrong one right (the manifest is in git, the copy is %s) and run this again", ErrRefused, shows.ID, k.lastWindow())
	case w == nil && f.envEr != nil:
		return nil, fmt.Errorf("%w: the manifest can't be read, no whole copy shows its window and no timer is armed, so nothing says whether a window is open; %s: %w", ErrRefused, git, f.envEr)
	case w == nil && f.copEr != nil:
		return nil, fmt.Errorf("%w: the manifest shows no window, the copy can't be read and no timer is armed, so nothing says which window it was, or in which project; look at what is live with the repo's own commands, tear it down by hand, then delete %s: %w", ErrRefused, k.lastWindow(), f.copEr)
	case w == nil:
		return nil, nil //nolint:nilnil // no window is open
	}
	_, ierr := time.Parse(stamp, w.ID)
	_, derr := time.Parse(stamp, w.Deadline)
	if err := errors.Join(ierr, derr); err != nil || w.Started != w.ID {
		return nil, fmt.Errorf("%w: the window on record has a time that isn't its own, and no timer is armed to say it; %s", ErrRefused, git)
	}
	both := *w
	both.add(shows)
	return &both, nil
}

// add takes from x, when it is the same window, what w lacks of its owner, its
// riders and its resources.
func (w *Window) add(x *Window) {
	if x == nil || x.ID != w.ID {
		return
	}
	w.Owner = cmp.Or(w.Owner, x.Owner)
	w.Resources = append(slices.Clone(w.Resources), missing(x.Resources, w.Resources)...)
	w.Riders = slices.Clone(w.Riders)
	for _, r := range x.Riders {
		if !slices.ContainsFunc(w.Riders, func(o Rider) bool { return o.Item == r.Item }) {
			w.Riders = append(w.Riders, r)
		}
	}
}

// keep puts what is at path beside the environment's other files, under a name
// of its own: moved, or copied when the file is written again in place.
func (k *desk) keep(path string, move bool) error {
	if _, err := os.Lstat(path); errors.Is(err, os.ErrNotExist) {
		return nil
	}
	base := filepath.Join(k.dir, filepath.Base(path)+".damaged-"+k.now().Format("20060102T150405Z"))
	to := base
	for i := 2; ; i++ {
		if _, err := os.Lstat(to); errors.Is(err, os.ErrNotExist) {
			break
		}
		to = fmt.Sprintf("%s-%d", base, i)
	}
	if move {
		if err := os.Rename(path, to); err != nil {
			return fmt.Errorf("%w: %w", ErrRecords, err)
		}
		return nil
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the environment manifest
	if err == nil {
		err = os.WriteFile(to, b, 0o600) //nolint:gosec // G703: this environment's own folder
	}
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return nil
}

// put writes a file whole or not at all.
func put(path string, b []byte, mode os.FileMode) error {
	tmp := path + ".new"
	if err := os.WriteFile(tmp, b, mode); err != nil { //nolint:gosec // G703: the train's own files
		return err
	}
	return os.Rename(tmp, path)
}
