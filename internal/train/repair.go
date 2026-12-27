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

// digestVar is where the job keeps the digest of the settings its window was
// opened with, for when no file shows that window any more.
const digestVar = "FACTORY_TRAIN_DIGEST"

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
	env   Environment
	envEr error // the manifest can't be read
	kept  *Window
	copEr error  // the copy can't be read
	notEr error  // the note can't be read
	id    string // the window the timer is armed for, "" with no timer
	hash  string // the settings digest it was armed with
}

// repair is `factory train repair`, the lock held.
func (k *desk) repair(ctx context.Context) error {
	f, err := k.find(ctx)
	if err != nil {
		return err
	}
	// Two files that agree against the timer are right about the window.
	var astray error
	if agreed := f.envEr == nil && f.copEr == nil && f.kept != nil && f.kept.same(f.env.Window); agreed && f.id != "" && f.id != f.kept.ID {
		_, astray = k.current(f.env, f.id)
		f.id, f.hash = "", ""
	}
	want, err := k.which(ctx, f)
	if err != nil {
		return err
	}
	var wrong []string
	if f.envEr != nil || (want == nil) != (f.env.Window == nil) || want != nil && !want.same(f.env.Window) {
		wrong = append(wrong, "the manifest's window")
	}
	badCopy := f.copEr != nil || (want == nil) != (f.kept == nil) || want != nil && !want.same(f.kept)
	if badCopy {
		wrong = append(wrong, "its copy")
	}
	records := len(wrong) > 0
	if f.notEr != nil {
		wrong = append(wrong, "the note of its deploy")
	}
	if len(wrong) == 0 {
		k.say("nothing to repair: %s", shown(want))
		return astray
	}
	what := "Repaired: " + strings.Join(wrong, ", ") + "."
	lines := []string{k.line("%s Nothing was destroyed.", what)}
	if b, rerr := os.ReadFile(f.env.Path); rerr == nil && want != nil && !strings.Contains(string(b), "\n## Window "+want.ID) {
		lines = append([]string{"", "## Window " + want.ID, ""}, lines...)
	}
	// Everything that can refuse comes before the first write.
	_, after, err := k.compose(f.env.Path, want, lines...)
	if err != nil {
		return fmt.Errorf("the manifest is damaged outside its window; take it back from git and run this again: %w", err)
	}
	begun := false
	if f.notEr != nil && want != nil {
		es, rerr := ReadEvents(after.Events, k.repo.Name, k.d.Environment)
		if rerr != nil {
			return rerr
		}
		begun = !slices.ContainsFunc(es, func(v Event) bool { return v.Window == want.ID })
	}
	if records {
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
	if begun {
		began, perr := time.Parse(stamp, want.Started)
		if perr != nil {
			return fmt.Errorf("%w: %w", ErrRecords, perr)
		}
		if err = k.note(deploying{Window: want.ID, Began: began}); err != nil {
			return err
		}
	}
	k.say("%s What was there is in %s, as *.damaged-*.", what, k.dir)
	e, err := k.read()
	if err == nil {
		_, err = k.current(e, f.id)
	}
	if err != nil {
		return fmt.Errorf("still not right after the repair: %w", err)
	}
	k.say("%s", shown(want))
	switch {
	case want == nil && f.id != "":
		k.say("the timer removes itself at its next tick, once nothing is left")
	case want != nil && f.id == "":
		k.say("no timer is armed for it: `factory train close %s` tears down now", k.repo.Name)
	}
	return astray
}

func shown(w *Window) string {
	if w == nil {
		return "no window is open"
	}
	return fmt.Sprintf("window %s is on record, %d resources, torn down from %s", w.ID, len(w.Resources), w.Deadline)
}

func (k *desk) find(ctx context.Context) (found, error) {
	f := found{}
	j, armed, err := k.o.Scheduler.Loaded(ctx, k.jobLabel())
	if err != nil {
		return f, fmt.Errorf("%w: the timer's own file can't be read, so nothing says which window is open: %w", ErrRefused, err)
	}
	if armed {
		f.hash = j.Env[digestVar]
		if i := slices.Index(j.Argv, "--window"); i >= 0 && i+1 < len(j.Argv) {
			f.id = j.Argv[i+1]
		}
		if _, err = time.Parse(stamp, f.id); err != nil {
			return f, fmt.Errorf("%w: the timer's own file names no window: %w", ErrRefused, err)
		}
	}
	f.env, f.envEr = ReadEnvironment(k.repo.Root, k.repo.Name, k.d.Environment)
	f.env.Path = environmentPath(k.repo.Root, k.d.Environment)
	f.kept, f.copEr = k.copied()
	_, f.notEr = k.noted()
	return f, nil
}

// which is the window that is open, or nil for none: the one the timer was armed
// for, from the first source that shows it.
func (k *desk) which(ctx context.Context, f found) (*Window, error) {
	is := func(w *Window) bool { return w != nil && (f.id == "" || w.ID == f.id) }
	if is(f.kept) {
		return f.kept, nil
	}
	var seen *Window // what the manifest shows of it
	if f.envEr == nil && is(f.env.Window) {
		seen = f.env.Window
	}
	if f.id == "" && seen == nil {
		if f.envEr != nil {
			return nil, fmt.Errorf("%w: the manifest can't be read, there is no whole copy of its window and no timer is armed, so nothing says whether a window is open; take the manifest back from git and run this again: %w", ErrRefused, f.envEr)
		}
		return nil, k.nothing(ctx, "")
	}
	w := &Window{Owner: "unknown"}
	if seen != nil {
		*w = *seen
	}
	// An older text of the manifest can differ in all of these.
	w.ID = cmp.Or(f.id, w.ID)
	start, err := time.Parse(stamp, w.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: the manifest's window %q isn't named by its start, and there is no whole copy; take the manifest back from git and run this again", ErrRefused, w.ID)
	}
	w.Started, w.Deadline = w.ID, start.Add(time.Duration(k.d.LimitMinutes)*time.Minute).Format(stamp)
	if f.id != "" {
		if w.Settings = cmp.Or(f.hash, w.Settings); w.Settings == "" {
			return nil, fmt.Errorf("%w: no file shows the window %s and its timer doesn't say its settings; take the manifest back from git and run this again", ErrRefused, w.ID)
		}
		head, herr := git(ctx, k.checkout(), "rev-parse", "--verify", "HEAD^{commit}")
		if herr != nil && w.Commit == "" {
			return nil, fmt.Errorf("%w: nothing says which commit the window %s deployed: %w", ErrRefused, w.ID, herr)
		}
		w.Commit = cmp.Or(strings.TrimSpace(head), w.Commit)
	}
	if seen != nil {
		return w, nil
	}
	// No file shows it: what is live and carries its label is what it made.
	if err = k.mine(ctx, w); err != nil {
		return nil, err
	}
	live, foreign, err := k.live(ctx, w)
	if err != nil {
		return nil, err
	}
	w.Resources = missing(live, foreign)
	switch {
	case len(w.Resources) > 0:
		k.say("no file shows the window %s: its record is made again from the timer and from what is live with its label. Its owner and riders are lost.", w.ID)
		return w, nil
	case len(foreign) > 0:
		return nil, fmt.Errorf("%w: no file shows the window %s and nothing live carries its label, but these are there: %s; move them out, or tear down by hand, and run this again", ErrRefused, w.ID, strings.Join(foreign, ", "))
	}
	return nil, k.nothing(ctx, w.Settings)
}

// nothing is an error when something is there while no window is known. settings
// is the digest of the project to look in, when it is known.
func (k *desk) nothing(ctx context.Context, settings string) error {
	if settings != "" && settings != k.hash {
		return k.otherSettings()
	}
	there, err := k.there(ctx)
	if err != nil {
		return err
	}
	if len(there) > 0 {
		return fmt.Errorf("%w: nothing says which window is open and these are there: %s; tear down by hand and run this again", ErrRefused, strings.Join(there, ", "))
	}
	return nil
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
