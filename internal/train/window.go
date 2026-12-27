package train

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
)

// ErrRefused is a teardown, or an opening, that must not go on: nothing was
// destroyed and nothing deployed.
var ErrRefused = errors.New("refused")

// Runner runs one of a repo's own commands, with no shell, in dir and with
// exactly env. Output goes to log as it comes; stdout is also returned. The
// command's whole process group is stopped at limit, with ErrStopped.
//
// go-skill: G-TYPE-2: one implementation, and an interface all the same. The tests
// can't deploy to a cloud, load launchd jobs or wait three hours. So for Scheduler.
type Runner interface {
	Run(ctx context.Context, dir string, argv, env []string, limit time.Duration, log io.Writer, hold string) (string, error)
	// Stop ends a command that a dead process left running, by the file hold
	// it was started with, and says whether there was one.
	Stop(ctx context.Context, hold string) (bool, error)
}

var errReadBack = errors.New("the file was left as it was")

// ErrStopped is a command stopped at its limit.
var ErrStopped = errors.New("stopped at its limit")

// Job is one environment's teardown job.
type Job struct {
	Label string
	Argv  []string
	Env   map[string]string
	Log   string
}

// Scheduler keeps the teardown job: it runs Argv every five minutes, and at
// the next wake when the machine was asleep.
type Scheduler interface {
	Arm(ctx context.Context, j Job) error
	Armed(ctx context.Context, label string) bool
	// Loaded is the job as it was armed, and false when there is none.
	Loaded(ctx context.Context, label string) (Job, bool, error)
	// Disarm removes the job. It may end the calling process, which may be
	// the job itself, so it is always the last thing done.
	Disarm(ctx context.Context, label string) error
	// Awake keeps the machine from sleeping until this process ends.
	Awake(ctx context.Context)
}

const stamp = "2006-01-02T15:04:05Z"

// readLimit is one read of the inventory: a plan, or a dozen list calls.
const readLimit = 10 * time.Minute

// desk is one environment as a command works on it.
type desk struct {
	repo  config.Repo
	d     Declared
	dir   string // this environment's own folder, outside every clone
	o     Opts
	out   io.Writer
	vars  []string // the settings file's KEY=VALUE lines
	hash  string   // the settings file's, so a changed project is noticed
	file  string   // the settings file
	clean *strings.Replacer
	label string // the open window's, for the repo's commands
}

// tag is a window's label, as every resource of it carries it: its id, in the
// characters that both Google Cloud and Kubernetes take.
func tag(id string) string {
	return strings.ToLower(strings.NewReplacer("-", "", ":", "").Replace(id))
}

func newDesk(repo config.Repo, d Declared, o Opts, out io.Writer) (*desk, error) {
	k := &desk{repo: repo, d: d, o: o, out: out, dir: stateDir(repo, d, o.Env)}
	if len(d.Commands.Up) == 0 || len(d.Commands.Down) == 0 || len(d.Commands.Expected) == 0 || len(d.Commands.Live) == 0 ||
		len(d.Commands.Remaining) == 0 || d.LimitMinutes < 1 || d.UpMinutes < 1 || d.DownMinutes < 1 || d.UpMinutes >= d.LimitMinutes || d.CostPerHour <= 0 {
		return nil, fmt.Errorf("%w: deploys.yaml: %s needs its five commands, limit_minutes, up_minutes (shorter), down_minutes and cost_per_hour_usd to open a window", ErrNoTrain, repo.Name)
	}
	if err := os.MkdirAll(filepath.Join(k.dir, "logs"), 0o700); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrRefused, err)
	}
	return k, k.settings(filepath.Join(filepath.Dir(config.Path(o.Env)), "deploy", filepath.Base(k.dir)+".env"))
}

// stateDir is the environment's own folder on this machine.
func stateDir(repo config.Repo, d Declared, env config.Env) string {
	state := env.Getenv("XDG_STATE_HOME") // not the cache: people clear that
	if state == "" {
		state = filepath.Join(env.Getenv("HOME"), ".local", "state")
	}
	return filepath.Join(state, "ai-software-factory", "train", strings.ReplaceAll(strings.ToLower(repo.Name), "/", "__")+"."+d.Environment)
}

var settingRE = regexp.MustCompile(`^([A-Z][A-Z0-9_]*)=([A-Za-z0-9_./:-]+)$`)

// settings reads the environment's settings, KEY=VALUE lines read as data. The
// values name the cloud project, so they stay out of the manifest, the repo and
// every line this package prints. A command's own log has its raw output.
func (k *desk) settings(path string) error {
	if v := k.o.Env.Getenv("FACTORY_TRAIN_SETTINGS"); v != "" {
		path = v // the job's: the path open read, whatever config it runs under
	}
	k.file = path
	fi, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("%w: no settings for this environment: %w", ErrRefused, err)
	}
	if fi.Mode().Perm()&0o077 != 0 {
		return fmt.Errorf("%w: %s can be read by others (chmod 600)", ErrRefused, path)
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the environment's own settings file
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRefused, err)
	}
	var named [][2]string
	for i, l := range strings.Split(string(b), "\n") {
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		m := settingRE.FindStringSubmatch(l)
		if m == nil {
			return fmt.Errorf("%w: %s:%d is not KEY=VALUE", ErrRefused, path, i+1)
		}
		k.vars = append(k.vars, l)
		if len(m[2]) >= 4 && !strings.Contains(strings.ToLower(k.repo.Name), strings.ToLower(m[2])) {
			named = append(named, [2]string{m[2], m[1]})
		}
	}
	if len(k.vars) == 0 {
		return fmt.Errorf("%w: %s is empty", ErrRefused, path)
	}
	sum := sha256.Sum256(b)
	k.hash = hex.EncodeToString(sum[:8])
	// The longest first: one value can hold another.
	slices.SortStableFunc(named, func(a, b [2]string) int { return len(b[0]) - len(a[0]) })
	var pairs []string
	for _, n := range named {
		pairs = append(pairs, n[0], n[1])
	}
	k.clean = strings.NewReplacer(pairs...)
	return nil
}

// checkout is where the window's own commit is, to deploy and tear down with.
func (k *desk) checkout() string { return filepath.Join(k.dir, "checkout") }

// env is what a repo's command runs with: the same few variables from a
// session and from the job, so what works in one works in the other.
func (k *desk) env() []string {
	var out []string
	for _, n := range []string{"HOME", "PATH", "USER", "TMPDIR"} {
		if v := k.o.Env.Getenv(n); v != "" {
			out = append(out, n+"="+v)
		}
	}
	out = append(append(out, "LANG=en_US.UTF-8"), k.vars...)
	if k.label != "" {
		out = append(out, "DEPLOY_WINDOW="+k.label)
	}
	return out
}

func (k *desk) now() time.Time { return k.o.Now().UTC() }

// say prints a line, the settings' values replaced by their names.
func (k *desk) say(format string, a ...any) string {
	s := k.clean.Replace(fmt.Sprintf(format, a...))
	fmt.Fprintf(k.out, "%s  %s\n", k.now().Format(stamp), s)
	return s
}

// command runs one of the repo's commands in the checkout, its output in a log
// of its own. An error carries the output's last lines.
func (k *desk) command(ctx context.Context, name string, argv []string, limit time.Duration) (string, error) {
	p := filepath.Join(k.dir, "logs", k.now().Format("20060102T150405Z")+"-"+name+".log")
	f, err := os.OpenFile(p, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600) //nolint:gosec // G304: this environment's own folder
	if err != nil {
		return "", err
	}
	defer func() { _ = f.Close() }()
	t := &tail{}
	out, err := k.o.Runner.Run(ctx, k.checkout(), argv, k.env(), limit, io.MultiWriter(f, t), filepath.Join(k.dir, "running"))
	if err != nil {
		return out, fmt.Errorf("%s: %w: %s (log: %s)", strings.Join(argv, " "), err, k.clean.Replace(t.String()), p)
	}
	return out, nil
}

// tail keeps the end of what is written to it.
type tail struct{ b []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.b = append(t.b, p...)
	if len(t.b) > 4096 {
		t.b = t.b[len(t.b)-4096:]
	}
	return len(p), nil
}

func (t *tail) String() string {
	ls := strings.Split(strings.TrimSpace(string(t.b)), "\n")
	return strings.Join(strings.Fields(strings.Join(ls[max(0, len(ls)-3):], " ")), " ")
}

// inventory runs one of the three commands that list resources: "project" lines
// and "resource" lines. Each must name the project, so that an empty list is an
// answer and not a failure. A resource of another project is an error, by name.
// The live list also says which window each resource belongs to (live).
func (k *desk) inventory(ctx context.Context, name string, argv []string) ([]string, error) {
	out, err := k.command(ctx, name, argv, readLimit)
	if err != nil {
		return nil, fmt.Errorf("%w: can't read what is %s: %w", ErrRefused, name, err)
	}
	var rs, others []string
	projects := 0
	for _, l := range strings.Split(strings.TrimSpace(k.clean.Replace(out)), "\n") {
		kind, id, ok := strings.Cut(l, "\t")
		switch {
		case ok && kind == "resource" && id != "":
			rs = append(rs, id)
		case ok && kind == "project" && id == "PROJECT_ID":
			projects++
		case ok && kind == "project":
			others = append(others, id)
		default:
			return nil, fmt.Errorf("%w: can't read what is %s: a line that is neither a project nor a resource: %q", ErrRefused, name, l)
		}
	}
	if len(others) > 0 {
		return nil, fmt.Errorf("%w: another project is involved: %s; remove it from this environment's configuration, or tear it down by hand", ErrRefused, strings.Join(others, ", "))
	}
	if projects != 1 {
		return nil, fmt.Errorf("%w: can't read what is %s: it names no project", ErrRefused, name)
	}
	slices.Sort(rs)
	return slices.Compact(rs), nil
}

// live is what is live now, and which of it w didn't make: it carries another
// window's label, or none. A list that doesn't say is an error.
func (k *desk) live(ctx context.Context, w *Window) (all, foreign []string, err error) {
	rows, err := k.inventory(ctx, "live", k.d.Commands.Live)
	if err != nil {
		return nil, nil, err
	}
	for _, r := range rows {
		id, label, _ := strings.Cut(r, "\t")
		if id == "" || label == "" || strings.Contains(label, "\t") {
			return nil, nil, fmt.Errorf("%w: can't read what is live: the list says no window for %s (none is \"-\")", ErrRefused, id)
		}
		all = append(all, id)
		if w != nil && label != tag(w.ID) {
			foreign = append(foreign, id)
		}
	}
	return slices.Compact(all), slices.Compact(foreign), nil
}

func missing(from, in []string) []string {
	var out []string
	for _, r := range from {
		if !slices.Contains(in, r) {
			out = append(out, r)
		}
	}
	return out
}

// read is the environment manifest now.
func (k *desk) read() (Environment, error) {
	e, err := ReadEnvironment(k.repo.Root, k.repo.Name, k.d.Environment)
	if err != nil {
		return e, unreadable(k.repo.Name, err)
	}
	return e, nil
}

// compose is the manifest at path with the window w (nil: none open) and lines
// added to the history, and that text as it reads back.
func (k *desk) compose(path string, w *Window, lines ...string) (string, Environment, error) {
	bad := func(err error) (string, Environment, error) {
		return "", Environment{}, fmt.Errorf("%w: %w", ErrRecords, err)
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the environment manifest
	if err != nil {
		return bad(err)
	}
	fm, err := manifest.Frontmatter(path, b)
	if err != nil {
		return bad(err)
	}
	var head []string
	skip, has := false, false
	for _, l := range strings.Split(strings.TrimRight(string(fm), "\n"), "\n") {
		if strings.HasPrefix(l, "window:") {
			head, skip, has = append(head, w.render()...), true, true
			continue
		}
		if skip && (strings.HasPrefix(l, " ") || strings.HasPrefix(l, "-") || l == "") {
			continue
		}
		head, skip = append(head, l), false
	}
	if !has {
		head = append(head, w.render()...)
	}
	body := strings.TrimRight(string(b)[len("---\n")+len(fm)+len("---\n"):], "\n")
	if len(lines) > 0 {
		add := strings.Join(lines, "\n")
		if i := closing(body); i >= 0 {
			body = strings.TrimRight(body[:i], "\n") + "\n" + add + "\n\n" + body[i:]
		} else {
			body += "\n" + add
		}
	}
	text := "---\n" + strings.Join(head, "\n") + "\n---\n" + body + "\n"
	back, err := parseEnvironment(path, []byte(text), k.repo.Name, k.d.Environment)
	if err != nil || !back.Window.equal(w) {
		return "", back, fmt.Errorf("%w: the window doesn't read back from %s as written: %w", ErrRecords, path, errors.Join(err, errReadBack))
	}
	return text, back, nil
}

// save writes the window (nil: none open) and appends lines to the history.
func (k *desk) save(e *Environment, w *Window, lines ...string) error {
	text, _, err := k.compose(e.Path, w, lines...)
	if err != nil {
		return err
	}
	mode := os.FileMode(0o600)
	if fi, serr := os.Stat(e.Path); serr == nil {
		mode = fi.Mode().Perm()
	}
	if w != nil { // the copy the manifest is compared with (current)
		if err := put(k.lastWindow(), []byte(strings.Join(w.render(), "\n")+"\n"), 0o600); err != nil {
			return fmt.Errorf("%w: %w", ErrRecords, err)
		}
	}
	if err := put(e.Path, []byte(text), mode); err != nil {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	e.Window = w
	if w == nil {
		return k.dropCopy()
	}
	return nil
}

// dropCopy removes the open window's copy, once no window is open.
func (k *desk) dropCopy() error {
	if err := os.Remove(k.lastWindow()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return nil
}

func (k *desk) lastWindow() string { return filepath.Join(k.dir, "window.yaml") }

var closingRE = regexp.MustCompile(`(?m)^## (?:References|Changelog)[ \t]*$`)

// closing is where the note's own last sections start, or -1.
func closing(body string) int {
	if m := closingRE.FindStringIndex(body); m != nil {
		return m[0]
	}
	return -1
}

func (w *Window) render() []string {
	if w == nil {
		return []string{"window: null"}
	}
	q := strconv.Quote
	ls := []string{"window:", "  id: " + q(w.ID), "  owner: " + q(w.Owner), "  commit: " + q(w.Commit), "  started: " + q(w.Started),
		"  deadline: " + q(w.Deadline), "  settings: " + q(w.Settings)}
	ls = append(ls, "  riders:")
	for _, r := range w.Riders {
		ls = append(ls, fmt.Sprintf("    - {item: %d, data: %s}", r.Item, q(r.Data)))
	}
	ls = append(ls, "  resources:")
	for _, r := range w.Resources {
		ls = append(ls, "    - "+q(r))
	}
	return ls
}

// half is a window with a part missing that every open one has.
func (w *Window) half() bool {
	return w.ID == "" || w.Owner == "" || w.Commit == "" || w.Deadline == "" || w.Started == "" || w.Settings == "" || len(w.Resources) == 0
}

// same is whether both are one window: what stays as it is while it is open.
func (w *Window) same(x *Window) bool {
	return w != nil && x != nil && w.ID == x.ID && w.Commit == x.Commit && w.Started == x.Started && w.Deadline == x.Deadline && w.Settings == x.Settings
}

func (w *Window) equal(x *Window) bool {
	if w == nil || x == nil {
		return w == nil && x == nil
	}
	return w.ID == x.ID && w.Owner == x.Owner && w.Commit == x.Commit && w.Started == x.Started && w.Deadline == x.Deadline &&
		w.Settings == x.Settings && slices.Equal(w.Riders, x.Riders) && slices.Equal(w.Resources, x.Resources)
}

// event appends one deploy attempt to the events file, once for a window.
func (k *desk) event(e Environment, w *Window, started time.Time, outcome string) error {
	es, err := ReadEvents(e.Events, k.repo.Name, k.d.Environment)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(es, func(v Event) bool { return v.Window == w.ID }) {
		return nil
	}
	prev := ""
	if last, ok := LastSuccess(es); ok {
		prev = last.Commit
	}
	var items []string
	for _, r := range w.Riders {
		items = append(items, "#"+strconv.Itoa(r.Item))
	}
	f, err := os.OpenFile(e.Events, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	if b, rerr := os.ReadFile(e.Events); rerr == nil && len(b) > 0 && b[len(b)-1] != '\n' {
		_, _ = f.WriteString("\n") // a hand edit left the last row open
	}
	c := csv.NewWriter(f)
	err = c.Write([]string{started.Format(stamp), k.repo.Name, k.d.Environment, w.Commit, prev, started.Format(stamp), k.now().Format(stamp), outcome, strings.Join(items, " "), w.ID})
	c.Flush()
	if err = errors.Join(err, c.Error(), f.Close()); err != nil {
		return fmt.Errorf("%w: %w", ErrRecords, err)
	}
	return nil
}
