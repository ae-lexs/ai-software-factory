package train

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

const mainRef = "refs/remotes/origin/main"

var errDirty = errors.New("a teardown runs only the deployed commit's own code")

// lock is held by the one command that may deploy, destroy or write the
// window. The system drops it when its process ends, however that happens.
func (k *desk) lock() (release func(), err error) {
	f, err := os.OpenFile(filepath.Join(k.dir, "lock"), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("%w: another factory train is working on this environment", ErrRefused)
	}
	return func() { _ = f.Close() }, nil
}

func (k *desk) label() string {
	return "com.github.ae-lexs.ai-software-factory.train." + strings.ReplaceAll(filepath.Base(k.dir), "__", ".")
}

// atCommit puts the checkout at commit: a worktree of the repo's clone.
func (k *desk) atCommit(ctx context.Context, commit string) error {
	dir := k.checkout()
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		if _, err := git(ctx, k.repo.Clone, "worktree", "prune"); err != nil {
			return fmt.Errorf("%w: %w", ErrRefused, err)
		}
		if _, err := git(ctx, k.repo.Clone, "worktree", "add", "--quiet", "--detach", dir, commit); err != nil {
			return fmt.Errorf("%w: %w", ErrRefused, err)
		}
		return nil
	}
	if out, err := git(ctx, dir, "status", "--porcelain"); err != nil || strings.TrimSpace(out) != "" {
		return fmt.Errorf("%w: the checkout %s has changes, or can't be read: %s %w", ErrRefused, dir, strings.TrimSpace(out), errors.Join(err, errDirty))
	}
	if _, err := git(ctx, dir, "checkout", "--quiet", "--detach", commit); err != nil {
		return fmt.Errorf("%w: %w", ErrRefused, err)
	}
	return nil
}

// job is the teardown job. It runs copies kept in the environment's own
// folder, so a pull that makes bin/factory stale, or a changed config, can't
// disarm it (#267).
func (k *desk) job() (Job, error) {
	bin := filepath.Join(k.dir, "bin", "factory")
	cfg := filepath.Join(k.dir, "config")
	for to, from := range map[string]string{
		bin: k.o.Binary, cfg: config.Path(k.o.Env),
		filepath.Join(k.dir, "factory.yaml"): filepath.Join(k.o.Clone, "factory.yaml"),
		filepath.Join(k.dir, "deploys.yaml"): filepath.Join(k.o.Clone, "deploys.yaml"),
	} {
		b, err := os.ReadFile(from) //nolint:gosec // G304: this binary, and the files it was given
		if err != nil {
			return Job{}, err
		}
		mode := os.FileMode(0o600)
		if to == bin {
			mode = 0o700
		}
		if err = os.MkdirAll(filepath.Dir(to), 0o700); err != nil {
			return Job{}, err
		}
		// Written beside it and moved: a running binary isn't written over.
		if err = os.WriteFile(to+".new", b, mode); err != nil { //nolint:gosec // G703: this environment's own folder
			return Job{}, err
		}
		if err = os.Rename(to+".new", to); err != nil {
			return Job{}, err
		}
	}
	return Job{
		Label: k.label(),
		Argv:  []string{bin, "train", "tick", k.repo.Name},
		Env: map[string]string{
			"HOME": k.o.Env.Getenv("HOME"), "PATH": k.o.Env.Getenv("PATH"), "USER": k.o.Env.Getenv("USER"),
			"XDG_CACHE_HOME": filepath.Dir(filepath.Dir(filepath.Dir(k.dir))),
			"FACTORY_CLONE":  k.dir, "FACTORY_CONFIG": cfg,
			"FACTORY_TRAIN_SETTINGS": filepath.Join(filepath.Dir(config.Path(k.o.Env)), "deploy", filepath.Base(k.dir)+".env"),
		},
		Log: filepath.Join(k.dir, "logs", "tick.log"),
	}, nil
}

// open is `factory train open`. The teardown is armed before the deploy.
func (k *desk) open(ctx context.Context, riders []Rider) error {
	e, err := k.read()
	if err != nil {
		return err
	}
	if e.Window != nil {
		return fmt.Errorf("%w: the window %s is open, by %s", ErrRefused, e.Window.ID, e.Window.Owner)
	}
	if _, err = ReadEvents(e.Events, k.repo.Name, k.d.Environment); err != nil {
		return err // a deploy that couldn't be recorded isn't started
	}
	owner := k.o.Env.Getenv("FACTORY_SESSION_ID")
	if owner == "" {
		return fmt.Errorf("%w: FACTORY_SESSION_ID isn't set: a window has an owner", ErrRefused)
	}
	if _, err = git(ctx, k.repo.Clone, "fetch", "--quiet", "origin", "+refs/heads/main:"+mainRef); err != nil {
		return fmt.Errorf("%w: %w", ErrRefused, err)
	}
	out, err := git(ctx, k.repo.Clone, "rev-parse", "--verify", mainRef+"^{commit}")
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRefused, err)
	}
	commit := strings.TrimSpace(out)
	if err = k.atCommit(ctx, commit); err != nil {
		return err
	}
	live, err := k.inventory(ctx, "live", k.d.Commands.Live)
	if err != nil {
		return err
	}
	if len(live) > 0 {
		return fmt.Errorf("%w: %d resource(s) are already live, and no window records them: %s", ErrRefused, len(live), strings.Join(live, ", "))
	}
	want, err := k.inventory(ctx, "expected", k.d.Commands.Expected)
	if err != nil {
		return err
	}
	if len(want) == 0 {
		return fmt.Errorf("%w: the deploy is expected to create nothing", ErrRefused)
	}
	k.o.Scheduler.Awake(ctx)
	limit := time.Duration(k.d.LimitMinutes) * time.Minute
	start := k.now().Truncate(time.Second)
	w := &Window{ID: start.Format(stamp), Owner: owner, Commit: commit, Started: start.Format(stamp),
		Deadline: start.Add(limit).Format(stamp), Settings: k.hash, Riders: riders, Resources: want}
	k.say("window %s: %s at %s, torn down from %s; about US$%.2f if it runs to its limit", w.ID, k.d.Environment, commit[:7], w.Deadline, limit.Hours()*k.d.CostPerHour)
	if err = k.save(&e, w, "", "## Window "+w.ID, "",
		k.line("Opened by `%s` at `%s`, for %s. %d resources expected. Torn down from %s.", owner, commit[:7], items(riders), len(want), w.Deadline)); err != nil {
		return err
	}
	j, err := k.job()
	if err == nil {
		err = k.o.Scheduler.Arm(ctx, j)
	}
	if err == nil && !k.o.Scheduler.Armed(ctx, j.Label) {
		err = errors.New("the job isn't there after it was added")
	}
	if err != nil {
		err = fmt.Errorf("%w: the teardown can't be armed, so nothing was deployed: %w", ErrRefused, err)
		return errors.Join(err, k.save(&e, nil, k.line("Closed: the teardown could not be armed; nothing was deployed.")))
	}
	k.say("teardown armed (%s)", j.Label)
	began := k.now()
	_, upErr := k.command(ctx, "up", k.d.Commands.Up, time.Duration(k.d.UpMinutes)*time.Minute)
	outcome := "success"
	switch {
	case errors.Is(upErr, ErrStopped) || ctx.Err() != nil:
		outcome = "stopped"
	case upErr != nil:
		outcome = "failed"
	}
	// The rest is records of what is now there, so a signal doesn't cut it.
	ctx = context.WithoutCancel(ctx)
	evErr := k.event(e, w, began, outcome)
	k.say("deploy: %s", outcome)
	recErr := k.record(ctx, &e, fmt.Sprintf("Deploy: %s, %s to %s.", outcome, began.Format(stamp), k.now().Format(stamp)))
	if err := errors.Join(upErr, evErr, recErr); err != nil {
		return fmt.Errorf("the window stays open and its teardown armed; `factory train close` tears down now: %w", err)
	}
	return nil
}

func items(rs []Rider) string {
	var out []string
	for _, r := range rs {
		out = append(out, "#"+strconv.Itoa(r.Item))
	}
	return strings.Join(out, " ")
}

// line is one line of a window's history.
func (k *desk) line(format string, a ...any) string {
	return "- " + k.now().Format(stamp) + " " + k.clean.Replace(fmt.Sprintf(format, a...))
}

// record adds what is live to what the window records, and names it. Only an
// owner who looked at the names runs it by hand.
func (k *desk) record(ctx context.Context, e *Environment, note string) error {
	live, err := k.inventory(ctx, "live", k.d.Commands.Live)
	if err != nil {
		return errors.Join(err, k.save(e, e.Window, k.line("%s What is live could not be read: only the expected resources are recorded.", note)))
	}
	added := missing(live, e.Window.Resources)
	w := *e.Window
	w.Resources = slices.Concat(w.Resources, added)
	slices.Sort(w.Resources)
	names := ""
	if len(added) > 0 {
		names = " Added to the record: " + strings.Join(added, ", ") + "."
	}
	k.say("%d live, %d recorded.%s", len(live), len(w.Resources), names)
	return k.save(e, &w, k.line("%s %d live, %d recorded.%s", note, len(live), len(w.Resources), names))
}

// teardown is what the job runs at every tick and `close` runs on demand.
// Before the deadline a tick does nothing. After it, or on demand, it destroys
// what is live only when every bit of it is in the window's record.
func (k *desk) teardown(ctx context.Context, onDemand bool) error {
	e, err := k.read()
	if err != nil {
		return err
	}
	w := e.Window
	if w == nil {
		if onDemand {
			return fmt.Errorf("%w: no window is open", ErrRefused)
		}
		return k.o.Scheduler.Disarm(ctx, k.label())
	}
	deadline, err := time.Parse(stamp, w.Deadline)
	if err != nil {
		return fmt.Errorf("%w: the window's deadline %q is not a time", ErrRecords, w.Deadline)
	}
	started, err := time.Parse(stamp, w.Started)
	if err != nil {
		return fmt.Errorf("%w: the window's start %q is not a time", ErrRecords, w.Started)
	}
	if !onDemand && k.now().Before(deadline) {
		return nil
	}
	began := k.now()
	k.say("teardown of window %s", w.ID)
	k.o.Scheduler.Awake(ctx)
	if w.Settings != k.hash {
		return fmt.Errorf("%w: the settings are not the ones the window was opened with, so this may be another project", ErrRefused)
	}
	if err = k.atCommit(ctx, w.Commit); err != nil {
		return err
	}
	live, err := k.inventory(ctx, "live", k.d.Commands.Live)
	if err != nil {
		return err
	}
	if odd := missing(live, w.Resources); len(odd) > 0 {
		return fmt.Errorf("%w: nothing was destroyed: the window doesn't record %s (`factory train record` adds them once you know what they are)", ErrRefused, strings.Join(odd, ", "))
	}
	if len(live) > 0 {
		k.say("%d live, all recorded; tearing down", len(live))
		if err = k.save(&e, w, k.line("Teardown begins (%s): %d live, all in the record.", why(onDemand), len(live))); err != nil {
			return err
		}
		if _, err = k.command(ctx, "down", k.d.Commands.Down, time.Duration(k.d.DownMinutes)*time.Minute); err != nil {
			return errors.Join(err, k.save(&e, w, k.line("Teardown failed; it is tried again at the next tick.")))
		}
	}
	left, err := k.command(ctx, "remaining", k.d.Commands.Remaining, readLimit)
	if err != nil {
		return fmt.Errorf("can't tell whether anything is left, so the window stays open: %w", err)
	}
	if s := strings.Fields(strings.ReplaceAll(left, "resource\t", "")); len(s) > 0 {
		return fmt.Errorf("the window stays open: still there after the teardown: %s", k.clean.Replace(strings.Join(s, ", ")))
	}
	end := k.now()
	cost := end.Sub(started).Hours() * k.d.CostPerHour
	k.say("window %s closed: open %s, about US$%.2f", w.ID, end.Sub(started).Round(time.Second), cost)
	if err := k.save(&e, nil, k.line("Closed. Teardown %s to %s (%s); nothing billable left. Open %s, about US$%.2f at US$%.2f an hour.",
		began.Format(stamp), end.Format(stamp), why(onDemand), end.Sub(started).Round(time.Second), cost, k.d.CostPerHour)); err != nil {
		return err
	}
	return k.o.Scheduler.Disarm(ctx, k.label())
}

func why(onDemand bool) string {
	if onDemand {
		return "on demand"
	}
	return "by the timer"
}

// status prints the open window. An open window with no job is an error.
func (k *desk) status(ctx context.Context, stdout io.Writer) error {
	e, err := k.read()
	if err != nil {
		return err
	}
	w := e.Window
	if w == nil {
		fmt.Fprintln(stdout, "window: none open")
		return nil
	}
	fmt.Fprintf(stdout, "window: %s, open by %s at %s, %d resources recorded\n", w.ID, w.Owner, w.Commit[:7], len(w.Resources))
	for _, r := range w.Riders {
		fmt.Fprintf(stdout, "  #%d  %s\n", r.Item, r.Data)
	}
	if d, err := time.Parse(stamp, w.Deadline); err == nil {
		left := d.Sub(k.now()).Round(time.Minute)
		switch {
		case left <= 0:
			fmt.Fprintf(stdout, "PAST its limit since %s\n", w.Deadline)
		case left <= 30*time.Minute:
			fmt.Fprintf(stdout, "WARNING: torn down from %s, in %s\n", w.Deadline, left)
		default:
			fmt.Fprintf(stdout, "torn down from %s, in %s\n", w.Deadline, left)
		}
	}
	if !k.o.Scheduler.Armed(ctx, k.label()) {
		return fmt.Errorf("%w: the window is open and its teardown is NOT armed: close it", ErrRefused)
	}
	return nil
}

// join adds a rider to the open window.
func (k *desk) join(r Rider) error {
	e, err := k.read()
	if err != nil {
		return err
	}
	if e.Window == nil {
		return fmt.Errorf("%w: no window is open", ErrRefused)
	}
	if slices.ContainsFunc(e.Window.Riders, func(x Rider) bool { return x.Item == r.Item }) {
		return fmt.Errorf("%w: #%d already rides this window", ErrRefused, r.Item)
	}
	w := *e.Window
	w.Riders = append(slices.Clone(w.Riders), r)
	return k.save(&e, &w, k.line("#%d joined. Its data: %s", r.Item, r.Data))
}
