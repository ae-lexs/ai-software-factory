package train

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
)

// Help is `factory train --help`.
const Help = `factory train (scripts/train.sh): the deploy train of a repo with a paid
environment (factory#24).

Usage: scripts/train.sh pending OWNER/REPO
       scripts/train.sh open OWNER/REPO --rider N=DATA [--rider N=DATA ...]
       scripts/train.sh status | record | close | repair OWNER/REPO
       scripts/train.sh join OWNER/REPO N=DATA
       (the timer: tick OWNER/REPO --window ID)

pending   what is merged and not deployed. It deploys nothing and changes no
          record; it fetches origin's main in the repo's clone. It prints:
            - the environment, its open window if there is one, and the next
              window's date, or "not scheduled";
            - the commits on main, after the last successful deploy, that touch
              the paths a deploy takes its code from, each with its items
              ("no item" when the subject names only its pull request);
            - the items whose manifest says live_check: owed.

open      opens a window and deploys origin/main's tip. THIS COSTS MONEY. N is
          an item that rides it, DATA the test data it owns. It refuses when a
          window is open or anything is already live. In this order it records
          what the deploy is expected to create, arms the teardown, deploys,
          and records what is live and one deploy event. A deploy past
          up_minutes is stopped. After a failed one the window stays open and
          its teardown armed. The deploy gets the window's label in
          DEPLOY_WINDOW and puts it on all it creates.
status    who is using the environment, at which commit, and the time left.
          Exit 3 when a window is open and its teardown is not armed, or it is
          past its limit and still there, with the last refusal, or the
          manifest doesn't show the window that is open.
join      adds a rider to the open window.
record    adds what is live and carries the window's label to its record, and
          names it. Anything else live is named, not added, and is exit 3.
close     tears down now, with the same checks as the timer.
repair    for when a command says that the manifest's window, its copy
          (window.yaml) or the note of a deploy (deploying.json) can't be read,
          is missing, or isn't the open window. It makes the three agree and
          destroys nothing: no deploy, no teardown, no timer removed. The timer
          says which window is open, its commit, its deadline and its settings.
          Its owner, riders and resources come from the copy and the manifest;
          when neither shows it, from what is live with the window's label, and
          the owner and riders are lost. Before it lists what is live, a command
          that a dead session left running is stopped, as every tick does. When
          nothing shows a window and nothing is there, the record says none is
          open. It keeps each file it replaces in the environment's own folder,
          as NAME.damaged-TIME. What it can't know, it refuses, and it says what
          to do by hand. It exits 3 when no timer is armed for the open window.
tick      what the timer runs, every 5 minutes, and at the next wake when the
          Mac was asleep. It is armed with one window's id and stops when that
          isn't the open window. Before the deadline, limit_minutes after the
          start, it does nothing. After it, it lists what is live and destroys
          it only when all of it is in the window's record, carries the window's
          label and is in the same project; anything else is named, nothing is
          destroyed, and it tries again at the next tick. The window closes
          once the teardown passed, nothing is live and nothing billable is
          left. Then the timer removes itself. A command left running by a
          session that died is stopped first, and a deploy cut that way is
          recorded. A failed tick shows a notification.

A repo has a train when deploys.yaml names its environment and those paths, and
can open a window when it also has the commands and limits. The records are
<work root>/../env/<environment>.md, the environment manifest, and the deploy
events file it names (standards/artifacts.md). The settings, KEY=VALUE lines
that name the cloud project, are in deploy/<owner>__<repo>.<environment>.env
beside the local config, mode 600. In what this command prints and records, a
value of four characters or more is replaced by its KEY, unless it is part of
the repo's name; the raw output of each command, in logs/, may hold them. The timer is a launchd job of the user's (macOS). It works from
${XDG_STATE_HOME:-~/.local/state}/ai-software-factory/train/, with its own clone
of the repo, and its own copy of this binary, the config and the declaration; each command's
output is in logs/ there.

Exit 0: done, or the lists are whole. Exit 1: the repo is not in the local
config. Exit 2: usage, no local config, or a repo with no train. Exit 3: refused
or failed, and why. For pending: no successful deploy on record, a record or a
manifest that is missing or can't be read, a failed fetch, a deployed commit
that isn't on main, or a declared path that main doesn't have; what could be
read is still printed.
`

// Opts is where a run reads from.
type Opts struct {
	Clone string // the factory clone
	Env   config.Env

	// What a window needs.
	Binary    string // this binary, for the job's own copy
	Runner    Runner
	Scheduler Scheduler
	Now       func() time.Time
	Notify    func(context.Context, string) error
}

// gitLimit is for any git command: a hook that hangs would hold the teardown.
const gitLimit = 2 * time.Minute

// git runs git in dir, with no GIT_* variable of the caller's, and returns its
// stdout. A fetch ends at the limit every network call has (netcall).
func git(ctx context.Context, dir string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, gitLimit)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // G204: git, arguments as words
	run := cmd.Run
	if netcall.Is("git", args) {
		cmd = exec.Command("git", args...) //nolint:gosec,noctx // G204: the same; netcall.Run ends it with ctx
		run = func() error { return netcall.Run(ctx, cmd) }
	}
	cmd.Dir, cmd.WaitDelay = dir, 5*time.Second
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
	riders, armed, ok := parse(args)
	if !ok {
		fmt.Fprintln(stderr, "train: usage: scripts/train.sh pending|status|record|close|repair OWNER/REPO, open OWNER/REPO --rider N=DATA ..., join OWNER/REPO N=DATA (--help)")
		return config.Usage
	}
	repo, err := locate(args[1], o.Env)
	var d Declared
	if err == nil {
		d, err = ReadDeclared(o.Clone, repo.Name)
	}
	if err == nil {
		if args[0] == "pending" {
			return pending(ctx, repo, d, o, stdout, stderr)
		}
		err = window(ctx, args[0], armed, repo, d, riders, o, stdout)
	}
	if err == nil {
		return config.OK
	}
	if args[0] == "tick" { // nobody reads its output: whatever failed, tell someone
		if nerr := o.Notify(ctx, "Teardown of "+args[1]+": "+err.Error()); nerr != nil {
			fmt.Fprintf(stderr, "train: the notification failed too: %v\n", nerr)
		}
	}
	return fail(stderr, err)
}

var riderRE = regexp.MustCompile(`^([1-9][0-9]{0,8})=(.*[^ ].*)$`)

// parse checks the words, and reads the riders of open and join, and the window
// that tick was armed for.
func parse(args []string) (riders []Rider, armed string, ok bool) {
	if len(args) == 4 && args[0] == "tick" && args[2] == "--window" {
		_, err := time.Parse(stamp, args[3])
		return nil, args[3], err == nil
	}
	riders, ok = parseRiders(args)
	return riders, "", ok
}

func parseRiders(args []string) ([]Rider, bool) {
	if len(args) < 2 {
		return nil, false
	}
	var words []string
	switch rest := args[2:]; args[0] {
	case "pending", "status", "record", "close", "repair":
		return nil, len(rest) == 0
	case "join":
		if len(rest) != 1 {
			return nil, false
		}
		words = rest
	case "open":
		if len(rest) == 0 || len(rest)%2 != 0 {
			return nil, false
		}
		for i := 0; i < len(rest); i += 2 {
			if rest[i] != "--rider" {
				return nil, false
			}
			words = append(words, rest[i+1])
		}
	default:
		return nil, false
	}
	var out []Rider
	for _, s := range words {
		m := riderRE.FindStringSubmatch(s)
		if m == nil || strings.ContainsAny(s, "\r\n") {
			return nil, false
		}
		n, err := strconv.Atoi(m[1])
		if err != nil || slices.ContainsFunc(out, func(r Rider) bool { return r.Item == n }) {
			return nil, false
		}
		out = append(out, Rider{n, m[2]})
	}
	return out, true
}

// window runs a command on the environment, one at a time. No error leaves here
// with a setting's value in it.
func window(ctx context.Context, name, armed string, repo config.Repo, d Declared, riders []Rider, o Opts, stdout io.Writer) error {
	k, err := newDesk(repo, d, o, stdout)
	if err != nil {
		return err
	}
	if name == "status" {
		return k.mask(k.status(ctx, stdout))
	}
	release, err := k.lock()
	if name == "tick" && errors.Is(err, errBusy) {
		return nil // a deploy or a teardown is at work, and each has a limit
	}
	if err != nil {
		return err
	}
	defer release()
	err = k.mask(k.locked(ctx, name, armed, riders))
	if name == "tick" {
		err = errors.Join(err, k.remember(err))
	}
	return err
}

// locked runs one command that changes something, the lock held. armed is the
// window the timer was armed for, and empty for a command by hand.
func (k *desk) locked(ctx context.Context, name, armed string, riders []Rider) error {
	if name == "repair" || name == "record" || name == "close" {
		// The window's own declaration, not what the clone has by now.
		if d, derr := ReadDeclared(k.dir, k.repo.Name); derr == nil {
			k.d = d
		} else if _, serr := os.Lstat(filepath.Join(k.dir, "deploys.yaml")); serr == nil {
			k.say("the window's own deploys.yaml can't be read, so the clone's commands are used: %v", derr)
		}
	}
	if name == "repair" {
		return k.repair(ctx)
	}
	e, err := k.read()
	if err != nil {
		return err
	}
	// Before anything else: what follows writes to this window, or destroys it.
	// With none in the manifest and a copy kept, tick and close go to idle.
	kept, err := k.current(ctx, e, armed)
	if err != nil && (kept == nil || e.Window != nil || name != "tick" && name != "close") {
		return err
	}
	if name == "join" {
		if err = k.noteLost(e); err != nil {
			return err
		}
		return k.join(e, riders[0])
	}
	if err = k.settle(ctx, &e); err != nil {
		return err
	}
	switch {
	case name == "open":
		return k.open(ctx, e, riders)
	case e.Window == nil && (name == "tick" || kept != nil):
		return k.idle(ctx, kept)
	case e.Window == nil:
		return fmt.Errorf("%w: no window is open", ErrRefused)
	case name == "record":
		if err = k.mine(ctx, e.Window); err != nil {
			return err
		}
		return k.record(ctx, &e, "Recorded by hand.")
	}
	return k.teardown(ctx, e, name == "close")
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
func pending(ctx context.Context, repo config.Repo, d Declared, o Opts, stdout, stderr io.Writer) int {
	code := config.OK
	refuse := func(err error) {
		fmt.Fprintf(stderr, "train: REFUSED %v\n", err)
		code = config.Refused
	}
	fmt.Fprintf(stdout, "%s, environment %s\n", repo.Name, d.Environment)
	env, envErr := ReadEnvironment(repo.Root, repo.Name, d.Environment)
	if envErr != nil {
		refuse(unreadable(repo.Name, envErr))
	} else {
		// Only the machine that opened the window has a copy to compare with.
		var werr error
		k := &desk{repo: repo, d: d, o: o, out: stdout, clean: strings.NewReplacer(), dir: stateDir(repo, d, o.Env)}
		if _, serr := os.Stat(k.dir); serr == nil {
			if _, werr = k.current(ctx, env, ""); werr == nil {
				werr = k.noteLost(env)
			}
		}
		if w := env.Window; werr != nil {
			fmt.Fprintln(stdout, "window: not known")
			refuse(werr)
		} else if w == nil {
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
