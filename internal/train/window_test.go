package train

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const secret = "very-secret-project"

// cloud is a stand-in for the repo's commands, the scheduler and the clock.
type cloud struct {
	*world
	at       time.Time
	calls    []string          // what ran, in order
	live     []string          // what exists
	made     string            // the window's label, as the deploy was given it
	labels   map[string]string // what carries another label, or "-" for none
	bare     bool              // the live list says nothing about labels
	projects []string          // what the live list names, PROJECT_ID when empty
	fail     map[string]bool   // a command that fails
	up       error
	creates  []string // what a deploy creates
	partial  int      // a failing down removes this many
	noName   bool     // the live list names no project
	left     string   // what remains, whatever is live
	armed    bool
	awake    bool
	armErr   error
	lost     bool // arming passes and the job isn't there
	job      Job
	jobErr   error // the job's own file can't be read
	unloaded bool  // the job's file is there and launchd doesn't have it
	notes    []string
	dir      string // where the last command ran
	head     string // what was checked out there
	limits   map[string]time.Duration
	orphan   string // a command of a dead session: what stopping it leaves live
	survives string // what a passing down leaves
	noLeft   bool   // the remaining list names no project
	notify   error
	ctx      context.Context //nolint:containedctx // the test's own, so it can cancel a run
	env      []string
	during   func(name string)
}

func newCloud(t *testing.T) *cloud {
	t.Helper()
	c := &cloud{world: newWorld(t), at: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), fail: map[string]bool{}, labels: map[string]string{}, limits: map[string]time.Duration{}, ctx: context.Background(), creates: []string{"tf/a", "tf/b"}}
	write(t, filepath.Join(c.factory, "deploys.yaml"), `deploys:
  - repo: o/app
    environment: dev
    paths: [cmd, go.mod]
    commands: {up: [do, up], down: [do, down], expected: [do, expected], live: [do, live], remaining: [do, remaining]}
    limit_minutes: 180
    up_minutes: 45
    down_minutes: 45
    cost_per_hour_usd: 0.5
  - {repo: o/none, environment: dev, paths: [cmd]}
`)
	write(t, filepath.Join(c.factory, "factory.yaml"), "x: 1\n")
	write(t, filepath.Join(c.base(), "bin"), "binary")
	c.settings("PROJECT_ID=" + secret + "\n")
	return c
}

func (c *cloud) base() string { return filepath.Dir(c.factory) }

func (c *cloud) settings(body string) {
	c.t.Helper()
	write(c.t, filepath.Join(c.base(), "deploy/o__app.dev.env"), "# x\n"+body)
}

func (c *cloud) Run(ctx context.Context, dir string, argv, env []string, limit time.Duration, log io.Writer, _ string) (string, error) {
	name := argv[len(argv)-1]
	c.calls = append(c.calls, name)
	c.dir, c.env = dir, env
	c.head = c.git(dir, "rev-parse", "HEAD") //nolint:contextcheck // a test helper
	c.limits[name] = limit
	if (name == "up" || name == "down") && !c.awake {
		c.t.Errorf("%s runs and the Mac may sleep", name)
	}
	if name == "up" {
		for _, kv := range env {
			if v, ok := strings.CutPrefix(kv, "DEPLOY_WINDOW="); ok {
				c.made = v
			}
		}
	}
	if c.during != nil {
		c.during(name)
	}
	if err := ctx.Err(); err != nil && name != "up" {
		return "", err
	}
	if c.fail[name] {
		if name == "down" {
			c.live = c.live[min(c.partial, len(c.live)):]
		}
		_, _ = io.WriteString(log, "boom in "+secret+"\n")
		return "", errors.New("exit status 1")
	}
	list := func(rs []string) (string, error) {
		out := "project\tPROJECT_ID\n"
		if len(c.projects) > 0 && name == "live" {
			out = "project\t" + strings.Join(c.projects, "\nproject\t") + "\n"
		}
		if c.noName || c.noLeft && name == "remaining" {
			out = ""
		}
		for _, r := range rs {
			out += "resource\t" + r
			if name == "live" && !c.bare {
				l, ok := c.labels[r]
				if !ok {
					l = c.made
				}
				out += "\t" + cmp.Or(l, "-")
			}
			out += "\n"
		}
		return out, nil
	}
	switch name {
	case "expected":
		return list(c.creates)
	case "live":
		return list(c.live)
	case "up":
		if limit != 45*time.Minute {
			c.t.Errorf("the deploy's limit is %s", limit)
		}
		c.live = append(slices.Clone(c.creates), "k8s/made-by-a-controller")
		c.at = c.at.Add(17 * time.Minute)
		return "", c.up
	case "down":
		c.live = nil
		if c.survives != "" {
			c.live = []string{c.survives}
		}
		c.at = c.at.Add(12 * time.Minute)
	case "remaining":
		return list(strings.Fields(c.left))
	}
	return "", nil
}

func (c *cloud) Stop(context.Context, string) (bool, error) {
	if c.orphan == "" {
		return false, nil
	}
	c.calls = append(c.calls, "stop")
	c.live, c.orphan = strings.Fields(c.orphan), ""
	return true, nil
}

func (c *cloud) Arm(_ context.Context, j Job) error {
	c.calls = append(c.calls, "arm")
	c.job, c.armed = j, c.armErr == nil && !c.lost
	return c.armErr
}
func (c *cloud) Awake(context.Context)              { c.awake = true }
func (c *cloud) Armed(context.Context, string) bool { return c.armed && !c.unloaded }
func (c *cloud) Loaded(context.Context, string) (Job, bool, error) {
	return c.job, c.armed, c.jobErr
}
func (c *cloud) Disarm(context.Context, string) error {
	c.calls = append(c.calls, "disarm")
	c.armed = false
	return nil
}

func (c *cloud) train(args ...string) (int, string) {
	c.t.Helper()
	var out bytes.Buffer
	c.awake = false
	env := mapEnv{"FACTORY_CONFIG": filepath.Join(c.base(), "config"), "XDG_STATE_HOME": filepath.Join(c.base(), "state"), "HOME": "/home/x", "PATH": "/bin", "FACTORY_SESSION_ID": "s-1", "GIT_DIR": "x"}
	if args[0] == "tick" {
		env["FACTORY_TRAIN_DIGEST"] = c.job.Env["FACTORY_TRAIN_DIGEST"]
	}
	code := Run(c.ctx, args, Opts{Clone: c.factory, Env: env, Binary: filepath.Join(c.base(), "bin"), Runner: c, Scheduler: c,
		Now: func() time.Time { return c.at }, Notify: func(_ context.Context, s string) error { c.notes = append(c.notes, s); return c.notify }}, &out, &out)
	return code, out.String()
}

// tick runs what the armed job runs.
func (c *cloud) tick() (int, string) {
	c.t.Helper()
	return c.train(c.job.Argv[2:]...)
}

// stray is something live that this window didn't make.
func (c *cloud) stray(id string) {
	c.live = append(c.live, id)
	c.labels[id] = "-"
}

func (c *cloud) manifest() (Environment, string) {
	c.t.Helper()
	e, err := ReadEnvironment(c.root, "o/app", "dev")
	if err != nil {
		c.t.Fatal(err)
	}
	b, err := os.ReadFile(e.Path)
	if err != nil {
		c.t.Fatal(err)
	}
	return e, string(b)
}

func (c *cloud) expect(code int, calls string, has ...string) func(int, string) {
	c.t.Helper()
	return func(got int, out string) {
		c.t.Helper()
		_, m := c.manifest()
		if got != code {
			c.t.Errorf("exit %d, want %d", got, code)
		}
		if g := strings.Join(c.calls, " "); g != calls {
			c.t.Errorf("ran %q, want %q", g, calls)
		}
		for _, h := range has {
			if !strings.Contains(out+m, h) {
				c.t.Errorf("neither the output nor the manifest has %q", h)
			}
		}
		if strings.Contains(out+m+strings.Join(c.notes, ""), secret) {
			c.t.Error("the project's id is shown")
		}
		if c.t.Failed() {
			c.t.Fatalf("output:\n%s\nmanifest:\n%s", out, m)
		}
		c.calls, c.notes = nil, nil
	}
}

const opened = "live expected arm up live"

// opens a window at 10:00, so its deadline is 13:00.
func (c *cloud) opens() {
	c.t.Helper()
	c.expect(0, opened, "deploy: success")(c.train("open", "o/app", "--rider", "7=two users"))
}

func TestOpenRecordsArmsThenDeploys(t *testing.T) {
	c := newCloud(t)
	tip := c.commit("cmd/b.go", "feat: b (#7) (#8)")
	atUp := ""
	c.during = func(name string) {
		if name == "up" {
			_, atUp = c.manifest()
			if !c.armed {
				t.Error("the deploy starts before the teardown is armed")
			}
		}
	}
	c.opens()
	if !strings.Contains(atUp, `deadline: "2026-03-01T13:00:00Z"`) || !strings.Contains(atUp, `- "tf/a"`) {
		t.Errorf("the window isn't on record when the deploy starts:\n%s", atUp)
	}
	e, _ := c.manifest()
	w := e.Window
	if w == nil || w.ID != "2026-03-01T10:00:00Z" || w.Owner != "s-1" || w.Commit != tip || len(w.Riders) != 1 || w.Riders[0] != (Rider{7, "two users"}) ||
		strings.Join(w.Resources, " ") != "k8s/made-by-a-controller tf/a tf/b" {
		t.Errorf("window %+v", w)
	}
	if got := c.git(c.dir, "rev-parse", "HEAD"); got != tip {
		t.Errorf("deployed from %s, want main's tip %s", got, tip)
	}
	if want := []string{"HOME=/home/x", "PATH=/bin", "LANG=en_US.UTF-8", "PROJECT_ID=" + secret, "DEPLOY_WINDOW=20260301t100000z"}; !slices.Equal(c.env, want) {
		t.Errorf("the command's environment is %q", c.env)
	}
	es, err := ReadEvents(e.Events, "o/app", "dev")
	if err != nil || len(es) != 2 {
		t.Fatalf("events %+v, %v", es, err)
	}
	if v := es[1]; v.Commit != tip || v.Previous != c.first || v.Outcome != "success" || v.Items != "#7" || v.Window != w.ID || v.Finished.Sub(v.Started) != 17*time.Minute {
		t.Errorf("event %+v", v)
	}
}

// The job runs a copy of the binary, the config and the declaration.
func TestTheJobNeedsNoClone(t *testing.T) {
	c := newCloud(t)
	c.opens()
	home := filepath.Join(c.base(), "state/ai-software-factory/train/o__app.dev")
	if got := strings.Join(c.job.Argv, " "); got != ""+home+"/bin/factory train tick o/app --window 2026-03-01T10:00:00Z" {
		t.Errorf("argv %q", got)
	}
	if c.job.Env["FACTORY_CLONE"] != home || c.job.Env["FACTORY_CONFIG"] != home+"/config" || c.job.Env["XDG_STATE_HOME"] != filepath.Join(c.base(), "state") {
		t.Errorf("env %v", c.job.Env)
	}
	for _, f := range []string{"bin/factory", "config", "factory.yaml", "deploys.yaml"} {
		if _, err := os.Stat(filepath.Join(home, f)); err != nil {
			t.Error(err)
		}
	}
	// The job's own environment, with both clones gone.
	for _, d := range []string{c.factory, c.app} {
		if err := os.RemoveAll(d); err != nil {
			t.Fatal(err)
		}
	}
	c.at = c.at.Add(3 * time.Hour)
	var out bytes.Buffer
	if code := Run(context.Background(), c.job.Argv[2:], Opts{Clone: c.job.Env["FACTORY_CLONE"], Env: mapEnv(c.job.Env), Runner: c, Scheduler: c,
		Now: func() time.Time { return c.at }, Notify: func(context.Context, string) error { return nil }}, &out, &out); code != 0 {
		t.Fatalf("exit %d: %s", code, out.String())
	}
	if e, _ := c.manifest(); e.Window != nil {
		t.Error("the window is still open")
	}
	p := Plist(Job{Label: "a&b", Argv: []string{"x"}, Env: map[string]string{"K": "<v>"}, Log: "/l"})
	if strings.Count(p, "<key>Minute</key>") != 12 || !strings.Contains(p, "StartCalendarInterval") || !strings.Contains(p, "a&amp;b") || !strings.Contains(p, "&lt;v&gt;") {
		t.Errorf("plist:\n%s", p)
	}
}

func TestOpenRefusals(t *testing.T) {
	for name, x := range map[string]struct {
		spoil func(c *cloud)
		calls string
		want  string
	}{
		"something is live":        {func(c *cloud) { c.live = []string{"tf/x"} }, "live", "already live, and no window records them: tf/x"},
		"live can't be read":       {func(c *cloud) { c.fail["live"] = true }, "live", "boom in PROJECT_ID"},
		"another project":          {func(c *cloud) { c.projects = []string{"PROJECT_ID", "other:prod"} }, "live", "another project is involved: other:prod"},
		"no project named":         {func(c *cloud) { c.noName, c.live = true, []string{"tf/x"} }, "live", "it names no project"},
		"expected can't be read":   {func(c *cloud) { c.fail["expected"] = true }, "live expected", "can't read what is expected"},
		"nothing expected":         {func(c *cloud) { c.creates = nil }, "live expected", "create nothing"},
		"the job can't be armed":   {func(c *cloud) { c.armErr = errors.New("no launchd") }, "live expected arm", "nothing was deployed: no launchd"},
		"the job isn't there":      {func(c *cloud) { c.lost = true }, "live expected arm", "nothing was deployed"},
		"no settings":              {func(c *cloud) { _ = os.Remove(filepath.Join(c.base(), "deploy/o__app.dev.env")) }, "", "no settings"},
		"settings others can read": {func(c *cloud) { _ = os.Chmod(filepath.Join(c.base(), "deploy/o__app.dev.env"), 0o644) }, "", "can be read by others"}, //nolint:gosec // G302: the case under test
		"settings not KEY=VALUE":   {func(c *cloud) { c.settings("PROJECT_ID=$(x)\n") }, "", "is not KEY=VALUE"},
		"events can't be read":     {func(c *cloud) { c.events("x") }, "", "deploys.csv"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			x.spoil(c)
			c.expect(3, x.calls, x.want)(c.train("open", "o/app", "--rider", "7=d"))
			if e, _ := c.manifest(); e.Window != nil {
				t.Error("a window is left open")
			}
		})
	}
	c := newCloud(t)
	c.opens()
	c.expect(3, "", "the window 2026-03-01T10:00:00Z is open, by s-1")(c.train("open", "o/app", "--rider", "8=d"))
}

// A deploy that fails, or is stopped at its limit, leaves the window open, its
// teardown armed, and one event.
func TestOpenADeployThatFails(t *testing.T) {
	for want, err := range map[string]error{"failed": errors.New("exit status 2"), "stopped": fmt.Errorf("%w (45m)", ErrStopped)} {
		t.Run(want, func(t *testing.T) {
			c := newCloud(t)
			c.up = err
			c.expect(3, opened, "deploy: "+want, "stays open")(c.train("open", "o/app", "--rider", "7=d"))
			e, _ := c.manifest()
			if e.Window == nil || !c.armed || len(e.Window.Resources) != 3 {
				t.Errorf("window %+v, armed %v", e.Window, c.armed)
			}
			es, rerr := ReadEvents(e.Events, "o/app", "dev")
			if rerr != nil || len(es) != 2 || es[1].Outcome != want {
				t.Errorf("events %+v, %v", es, rerr)
			}
			c.expect(0, "live down live remaining disarm", "on demand", "nothing billable left")(c.train("close", "o/app"))
		})
	}
}

// The limit is three hours after the start: not a second before.
func TestTickAtTheDeadline(t *testing.T) {
	c := newCloud(t)
	c.opens()
	for _, at := range []string{"2026-03-01T10:20:00Z", "2026-03-01T12:59:59Z"} {
		c.at, _ = time.Parse(time.RFC3339, at)
		c.expect(0, "")(c.tick())
	}
	c.at = time.Date(2026, 3, 1, 13, 0, 0, 0, time.UTC)
	c.expect(0, "live down live remaining disarm", "window: null", "by the timer", "Open 3h12m0s, about US$1.60")(c.tick())
	// A job that outlives its window removes itself.
	c.expect(0, "live remaining disarm")(c.tick())
}

// The Mac slept past the deadline: the first tick after the wake tears down.
func TestTickAfterSleep(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.at = c.at.Add(11 * time.Hour)
	c.expect(0, "live down live remaining disarm", "window: null")(c.tick())
}

// Anything that isn't surely this window's: nothing is destroyed, it is named,
// someone is told, and the window and its job stay.
func TestTickDestroysOnlyWhatIsRecorded(t *testing.T) {
	for name, x := range map[string]struct {
		spoil func(c *cloud)
		calls string
		want  string
	}{
		"a resource nobody recorded": {func(c *cloud) { c.live = append(c.live, "tf/late") }, "live", "doesn't record tf/late"},
		"recorded, with no label":    {func(c *cloud) { c.labels["tf/a"] = "-" }, "live", "don't carry its label: tf/a"},
		"another window's label":     {func(c *cloud) { c.labels["tf/a"] = "20260201t100000z" }, "live", "don't carry its label: tf/a"},
		"neither, and both named":    {func(c *cloud) { c.stray("x/db"); c.labels["tf/a"] = "-" }, "live", "doesn't record x/db; these don't carry its label: tf/a, x/db"},
		"a list with no labels":      {func(c *cloud) { c.bare = true }, "live", "the list says no window for"},
		"another project's resource": {func(c *cloud) { c.projects = []string{"PROJECT_ID", "other:prod"} }, "live", "other:prod"},
		"live can't be read":         {func(c *cloud) { c.fail["live"] = true }, "live", "can't read what is live"},
		"other settings":             {func(c *cloud) { c.settings("PROJECT_ID=some-other-project\n") }, "", "may be another project"},
		"a changed checkout":         {func(c *cloud) { write(c.t, filepath.Join(c.dir, "cmd/a.go"), "changed") }, "", "has changes"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			c.opens()
			x.spoil(c)
			c.at = c.at.Add(3 * time.Hour)
			code, out := c.tick()
			if len(c.notes) != 1 || !strings.Contains(c.notes[0], x.want) {
				t.Errorf("notified %q", c.notes)
			}
			c.expect(3, x.calls, x.want)(code, out)
			if e, _ := c.manifest(); e.Window == nil || !c.armed {
				t.Error("the window or its job is gone")
			}
			if len(c.live) == 0 {
				t.Error("something was destroyed")
			}
		})
	}
}

// Once an owner has looked, record adds what was refused.
func TestRecordThenClose(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.live = append(c.live, "k8s/late")
	c.expect(3, "live", "doesn't record k8s/late")(c.train("close", "o/app"))
	c.expect(0, "live", "Added to the record: k8s/late")(c.train("record", "o/app"))
	// What this window didn't make is never added, so it is never destroyed.
	c.stray("x/db")
	c.expect(3, "live", "not added", "don't carry its label: x/db")(c.train("record", "o/app"))
	if e, _ := c.manifest(); slices.Contains(e.Window.Resources, "x/db") {
		t.Error("someone else's resource is in the record")
	}
	c.live = c.live[:len(c.live)-1]
	c.expect(0, "live down live remaining disarm")(c.train("close", "o/app"))
}

// A teardown that dies partway is finished by a later tick; the window closes
// only when nothing billable is left.
func TestTickRetries(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.at = c.at.Add(3 * time.Hour)
	c.fail["down"], c.partial = true, 2
	c.expect(3, "live down", "Teardown failed", "boom in PROJECT_ID")(c.tick())
	c.fail["down"], c.left = false, "gcp/disk/x"
	c.expect(3, "live down live remaining", "still there after the teardown: gcp/disk/x")(c.tick())
	c.fail["remaining"], c.left = true, ""
	c.expect(3, "live remaining", "can't read what is remaining")(c.tick())
	c.fail["remaining"] = false
	c.expect(0, "live remaining disarm", "window: null")(c.tick())
}

// The records are written before the job is removed: that can end this process.
func TestTheJobIsRemovedLast(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.at = c.at.Add(3 * time.Hour)
	code, out := c.tick()
	if c.calls[len(c.calls)-1] != "disarm" {
		t.Fatalf("exit %d, ran %v: %s", code, c.calls, out)
	}
}

func TestOneAtATime(t *testing.T) {
	c := newCloud(t)
	inner, said := -1, ""
	c.during = func(name string) {
		if name == "up" {
			c.during = nil
			before := slices.Clone(c.calls)
			inner, said = c.tick()
			c.calls = before
		}
	}
	c.opens()
	if inner != 0 || said != "" || len(c.notes) != 0 {
		t.Errorf("a tick during the deploy: exit %d, %s, notified %q", inner, said, c.notes)
	}
	c.during = func(name string) {
		if name == "live" {
			c.during = nil
			inner, said = c.train("record", "o/app")
		}
	}
	c.train("record", "o/app")
	if inner != 3 || !strings.Contains(said, "another factory train") {
		t.Errorf("a second command: exit %d, %s", inner, said)
	}
}

func TestStatusAndJoin(t *testing.T) {
	c := newCloud(t)
	c.expect(0, "", "window: none open")(c.train("status", "o/app"))
	c.expect(3, "", "no window is open")(c.train("join", "o/app", "9=d"))
	c.expect(3, "", "no window is open")(c.train("close", "o/app"))
	c.opens()
	c.expect(0, "", "#9 joined. Its data: chat c-9")(c.train("join", "o/app", "9=chat c-9"))
	c.expect(3, "", "already rides")(c.train("join", "o/app", "9=again"))
	c.expect(0, "", "#7  two users", "#9  chat c-9", "torn down from 2026-03-01T13:00:00Z, in 2h43m0s")(c.train("status", "o/app"))
	c.at = c.at.Add(2*time.Hour + 20*time.Minute)
	c.expect(0, "", "WARNING")(c.train("status", "o/app"))
	c.at = c.at.Add(time.Hour)
	c.expect(3, "", "PAST its limit", "no tick has said why")(c.train("status", "o/app"))
	c.fail["live"] = true
	c.expect(3, "live", "can't read what is live")(c.tick())
	c.expect(3, "", "the last tick: 2026-03-01T13:37:00Z", "can't read what is live")(c.train("status", "o/app"))
	c.at = c.at.Add(-time.Hour)
	c.expect(0, "", "WARNING")(c.train("status", "o/app"))
	c.armed = false
	c.expect(3, "", "NOT armed")(c.train("status", "o/app"))
	c.armed = true
	if err := os.Remove(c.job.Argv[0]); err != nil {
		t.Fatal(err)
	}
	c.expect(3, "", "its files are gone")(c.train("status", "o/app"))
}

// The history grows above the note's own last sections, and is never rewritten.
func TestTheHistoryIsAppended(t *testing.T) {
	c := newCloud(t)
	e, m := c.manifest()
	write(t, e.Path, m+"\n# App\n\n## Window 1\n\nold\n\n## References\n\n- r\n")
	c.opens()
	c.expect(0, "live down live remaining disarm")(c.train("close", "o/app"))
	_, m = c.manifest()
	old, window, refs := strings.Index(m, "## Window 1\n\nold\n"), strings.Index(m, "## Window 2026-03-01T10:00:00Z"), strings.Index(m, "\n## References\n\n- r\n")
	if old < 0 || window < old || refs < window || strings.Count(m, "- 2026-03-01T") != 4 {
		t.Errorf("manifest:\n%s", m)
	}
}

func TestWindowUsage(t *testing.T) {
	c := newCloud(t)
	for _, args := range [][]string{{"open", "o/app"}, {"open", "o/app", "--rider", "x"}, {"open", "o/app", "--rider", "7="}, {"open", "o/app", "--rider", "7=a", "--rider", "7=b"},
		{"open", "o/app", "7=a", "--rider"}, {"join", "o/app"}, {"close", "o/app", "now"}, {"tick"}, {"tick", "o/app"}, {"tick", "o/app", "--window"}, {"tick", "o/app", "--window", "x"}, {"close", "o/app", "--window", "2026-03-01T10:00:00Z"}, {"open", "o/none", "--rider", "7=a"}, {"close", "o/none"}} {
		if code, out := c.train(args...); code != 2 || len(c.calls) != 0 {
			t.Errorf("%v: exit %d, ran %v: %s", args, code, c.calls, out)
		}
	}
}

// The real runner: words with no shell, a relative command from dir, and the
// whole process group stopped at the limit.
func TestSystemRun(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "s/x"), "#!/bin/sh\necho \"$1|$K|$(pwd)\"; echo err >&2\n")
	if err := os.Chmod(filepath.Join(d, "s/x"), 0o700); err != nil { //nolint:gosec // G302: a script this test runs
		t.Fatal(err)
	}
	var log bytes.Buffer
	out, err := System{}.Run(context.Background(), d, []string{"s/x", "a $(b)"}, []string{"K=v", "PATH=/bin:/usr/bin"}, time.Minute, &log, filepath.Join(d, "hold"))
	if err != nil || !strings.HasPrefix(out, "a $(b)|v|") || !strings.Contains(log.String(), "err") || strings.Contains(out, "err") {
		t.Errorf("out %q, log %q, %v", out, log.String(), err)
	}
	mark := filepath.Join(d, "late")
	begin := time.Now()
	_, err = System{}.Run(context.Background(), d, []string{"/bin/sh", "-c", "(sleep 5; echo x > '" + mark + "') & wait"}, []string{"PATH=/bin:/usr/bin"}, 200*time.Millisecond, io.Discard, filepath.Join(d, "hold"))
	if !errors.Is(err, ErrStopped) || time.Since(begin) > 5*time.Second {
		t.Errorf("a command past its limit: %v after %s", err, time.Since(begin))
	}
	time.Sleep(6*time.Second - time.Since(begin)) // go-skill: G-TEST-2: that a child did not outlive its limit shows only after its time
	if _, err := os.Stat(mark); err == nil {
		t.Error("a child outlived the limit")
	}
}

// The session died during the deploy. The next tick, long before the deadline,
// stops what is still running, records the deploy and what it made, and tells
// someone; the timer can then tear all of it down.
func TestTheSessionDiesDuringTheDeploy(t *testing.T) {
	for name, x := range map[string]struct{ orphan, first string }{
		"the deploy still runs": {"tf/a k8s/made-late", "stop live"},
		"the deploy had ended":  {"", "live"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			c.during = func(name string) {
				if name == "up" {
					panic("killed")
				}
			}
			func() {
				defer func() { _ = recover() }()
				c.train("open", "o/app", "--rider", "7=d")
			}()
			c.during, c.calls = nil, nil
			c.orphan, c.live = x.orphan, []string{"tf/a", "k8s/made-late"}
			c.at = c.at.Add(5 * time.Minute)
			code, out := c.tick()
			if len(c.notes) != 1 || !strings.Contains(c.notes[0], "ended before its deploy was recorded") {
				t.Errorf("notified %q", c.notes)
			}
			c.expect(0, x.first, "Deploy: stopped", "Added to the record: k8s/made-late")(code, out)
			e, _ := c.manifest()
			if es, err := ReadEvents(e.Events, "o/app", "dev"); err != nil || len(es) != 2 || es[1].Outcome != "stopped" {
				t.Errorf("events %+v, %v", es, err)
			}
			c.expect(0, "")(c.tick())
			c.at = c.at.Add(3 * time.Hour)
			c.expect(0, "live down live remaining disarm")(c.tick())
		})
	}
}

// `close` never reads what is live while an earlier command still runs.
func TestCloseStopsWhatStillRuns(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.orphan = "tf/a"
	c.expect(0, "stop live down live remaining disarm")(c.train("close", "o/app"))
}

// What is live couldn't be read after the deploy: the next tick records it.
func TestTheRecordIsFinishedLater(t *testing.T) {
	c := newCloud(t)
	c.during = func(name string) { c.fail["live"] = name == "up" || c.fail["live"] }
	c.expect(3, opened, "only the expected resources are recorded")(c.train("open", "o/app", "--rider", "7=d"))
	c.during = nil
	c.expect(3, "live", "can't read what is live")(c.tick())
	c.fail["live"] = false
	c.expect(0, "live", "Deploy: success", "Added to the record: k8s/made-by-a-controller")(c.tick())
	c.at = time.Date(2026, 3, 1, 13, 1, 0, 0, time.UTC)
	c.expect(0, "", "PAST its limit")(c.train("status", "o/app")) // that refusal is over
	e, _ := c.manifest()
	if es, err := ReadEvents(e.Events, "o/app", "dev"); err != nil || len(es) != 2 || es[1].Outcome != "success" {
		t.Errorf("events %+v, %v", es, err)
	}
}

// A manifest put back to an older text must not disarm the teardown.
func TestNoWindowAndSomethingLive(t *testing.T) {
	c := newCloud(t)
	e, before := c.manifest()
	c.opens()
	_, during := c.manifest()
	write(t, e.Path, before)
	code, out := c.tick()
	if len(c.notes) != 1 || !c.armed {
		t.Errorf("notified %q, armed %v", c.notes, c.armed)
	}
	c.expect(3, "live remaining", "the manifest shows no window", "tf/a")(code, out)
	copied, err := os.ReadFile(filepath.Join(c.base(), "state/ai-software-factory/train/o__app.dev/window.yaml"))
	if err != nil || !strings.Contains(during, string(copied)) {
		t.Errorf("the copy isn't the window: %v\n%s", err, copied)
	}
	c.live, c.left = []string{"tf/a"}, "gcp/disk/x tf/a"
	c.expect(3, "live remaining", "stays: gcp/disk/x, tf/a;")(c.tick())
	c.live, c.left = nil, "gcp/disk/x"
	c.expect(3, "live remaining", "gcp/disk/x")(c.tick())
	c.left = ""
	c.expect(0, "live remaining disarm")(c.tick())
}

// The teardown's exit code isn't proof, and neither is an empty answer.
func TestAWindowClosesOnlyWhenProvenEmpty(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.survives = "tf/a"
	c.expect(3, "live down live remaining", "still there after the teardown: tf/a")(c.train("close", "o/app"))
	c.survives, c.noLeft = "", true
	c.expect(3, "live down live remaining", "what is remaining: ")(c.train("close", "o/app"))
	if e, _ := c.manifest(); e.Window == nil || !c.armed {
		t.Error("the window or its job is gone")
	}
}

// Whatever fails in a tick, someone is told; and when that fails, the log says so.
func TestEveryFailedTickIsTold(t *testing.T) {
	for name, spoil := range map[string]func(c *cloud){
		"no config":      func(c *cloud) { _ = os.Remove(filepath.Join(c.base(), "config")) },
		"no declaration": func(c *cloud) { _ = os.Remove(filepath.Join(c.factory, "deploys.yaml")) },
		"no settings":    func(c *cloud) { _ = os.Remove(filepath.Join(c.base(), "deploy/o__app.dev.env")) },
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			c.opens()
			spoil(c)
			c.notify = errors.New("no desktop")
			code, out := c.tick()
			if code == 0 || len(c.notes) != 1 || !strings.Contains(out, "the notification failed too: no desktop") {
				t.Errorf("exit %d, notified %q: %s", code, c.notes, out)
			}
		})
	}
}

// Every setting's value is replaced, in names of resources too.
func TestNoSettingIsShown(t *testing.T) {
	c := newCloud(t)
	c.settings("PROJECT_ID=" + secret + "\nSTATE_BUCKET=" + secret + "-tf\nZONE=app\n")
	c.creates = []string{"gs/" + secret + "-tf", "tf/" + secret}
	c.expect(0, opened, "gs/STATE_BUCKET", "tf/PROJECT_ID", "two in PROJECT_ID")(c.train("open", "o/app", "--rider", "7=two in "+secret))
	c.live = append(c.live, "x/"+secret)
	c.at = c.at.Add(3 * time.Hour)
	c.expect(3, "live", "doesn't record x/PROJECT_ID")(c.tick())
	c.expect(3, "", "x/PROJECT_ID")(c.train("status", "o/app"))
}

// main moved on, and the clone's declaration changed: the teardown is still the
// window's own.
func TestTheTeardownIsTheWindowsOwn(t *testing.T) {
	c := newCloud(t)
	c.opens()
	at := c.head
	c.commit("cmd/c.go", "feat: c (#9)")
	c.git(c.app, "fetch", "--quiet", "origin")
	c.git(c.dir, "fetch", "--quiet", c.app, mainRef)
	c.git(c.dir, "checkout", "--quiet", "--detach", "FETCH_HEAD")
	b, err := os.ReadFile(filepath.Join(c.factory, "deploys.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(c.factory, "deploys.yaml"), strings.Replace(string(b), "[do, down]", "[do, other]", 1))
	c.expect(0, "live down live remaining disarm")(c.train("close", "o/app"))
	if c.head != at {
		t.Errorf("torn down from %s, deployed from %s", c.head, at)
	}
	if c.limits["down"] != 45*time.Minute || c.limits["live"] != readLimit || c.limits["remaining"] != readLimit {
		t.Errorf("limits %v", c.limits)
	}
}

// A signal during the deploy doesn't cut its records.
func TestASignalDuringTheDeploy(t *testing.T) {
	c := newCloud(t)
	ctx, cancel := context.WithCancel(context.Background())
	c.ctx = ctx
	c.during = func(name string) {
		if name == "up" {
			cancel()
			c.up = errors.New("signal: terminated")
		}
	}
	c.expect(3, opened, "Deploy: stopped", "3 recorded")(c.train("open", "o/app", "--rider", "7=d"))
}

// A hand-edited events file whose last row is open, and the manifest's mode.
func TestTheRecordsStayReadable(t *testing.T) {
	c := newCloud(t)
	e, _ := c.manifest()
	b, err := os.ReadFile(e.Events)
	if err != nil {
		t.Fatal(err)
	}
	write(t, e.Events, strings.TrimRight(string(b), "\n"))
	if err = os.Chmod(e.Path, 0o644); err != nil { //nolint:gosec // G302: the case under test
		t.Fatal(err)
	}
	c.opens()
	if es, err := ReadEvents(e.Events, "o/app", "dev"); err != nil || len(es) != 2 {
		t.Errorf("events %+v, %v", es, err)
	}
	if fi, err := os.Stat(e.Path); err != nil || fi.Mode().Perm() != 0o644 {
		t.Errorf("mode %v, %v", fi.Mode(), err)
	}
}

// The real runner: a command whose starter is gone is found and stopped, even
// one that ignores the first signal; and nothing is stopped when none runs.
func TestSystemStop(t *testing.T) {
	d := t.TempDir()
	hold, mark := filepath.Join(d, "hold"), filepath.Join(d, "late")
	s := System{Grace: 300 * time.Millisecond}
	if ok, err := s.Stop(context.Background(), hold); ok || err != nil {
		t.Fatalf("no command yet: %v, %v", ok, err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_, _ = s.Run(context.Background(), d, []string{"/bin/sh", "-c", "trap '' TERM; echo > up; sleep 3; echo > '" + mark + "'"}, []string{"PATH=/bin:/usr/bin"}, time.Minute, io.Discard, hold)
	}()
	for i := 0; i < 200; i++ {
		if b, err := os.ReadFile(hold); err == nil && len(b) > 0 {
			if _, err := os.Stat(filepath.Join(d, "up")); err == nil {
				break
			}
		}
		time.Sleep(20 * time.Millisecond) // go-skill: G-TEST-2: another process's start
	}
	if ok, err := s.Stop(context.Background(), hold); !ok || err != nil {
		t.Errorf("a running command: %v, %v", ok, err)
	}
	<-done
	if _, err := os.Stat(mark); err == nil {
		t.Error("it wasn't stopped")
	}
	if ok, err := s.Stop(context.Background(), hold); ok || err != nil {
		t.Errorf("nothing runs any more: %v, %v", ok, err)
	}
	// It passes, and a child it left behind is no failure; the next command starts.
	if out, err := s.Run(context.Background(), d, []string{"/bin/sh", "-c", "sleep 20 & echo ok"}, []string{"PATH=/bin:/usr/bin"}, time.Minute, io.Discard, hold); err != nil || out != "ok\n" {
		t.Errorf("a child left behind: %q, %v", out, err)
	}
	if out, err := s.Run(context.Background(), d, []string{"/bin/echo", "next"}, nil, time.Minute, io.Discard, hold); err != nil || out != "next\n" {
		t.Errorf("the next command: %q, %v", out, err)
	}
}

// Review 2, P1. The session died in its deploy and the first tick came 14 hours
// later: what somebody else made meanwhile isn't the window's.
func TestADeadSessionsRecordTakesOnlyItsOwn(t *testing.T) {
	c := newCloud(t)
	c.during = func(name string) {
		if name == "up" {
			panic("killed")
		}
	}
	func() {
		defer func() { _ = recover() }()
		c.train("open", "o/app", "--rider", "7=d")
	}()
	c.during, c.calls = nil, nil
	c.live = []string{"tf/a", "k8s/made-late"}
	c.stray("someone-elses/db")
	c.at = c.at.Add(14 * time.Hour)
	for range 2 {
		code, out := c.tick()
		if len(c.notes) != 1 || !strings.Contains(c.notes[0], "don't carry its label: someone-elses/db") {
			t.Errorf("notified %q", c.notes)
		}
		c.expect(3, "live", "Added to the record: k8s/made-late.")(code, out)
	}
	e, _ := c.manifest()
	if e.Window == nil || !c.armed || slices.Contains(e.Window.Resources, "someone-elses/db") {
		t.Errorf("window %+v, armed %v", e.Window, c.armed)
	}
	if es, err := ReadEvents(e.Events, "o/app", "dev"); err != nil || len(es) != 2 || es[1].Outcome != "stopped" {
		t.Errorf("events %+v, %v", es, err)
	}
	c.live = c.live[:2]
	c.expect(0, "live down live remaining disarm")(c.tick())
}

// A deploy that leaves something without the label says so while a session is
// there to fix it.
func TestADeployThatDoesntLabel(t *testing.T) {
	c := newCloud(t)
	c.labels["tf/b"] = "-"
	c.expect(3, opened, "deploy: success", "don't carry its label: tf/b")(c.train("open", "o/app", "--rider", "7=d"))
	if e, _ := c.manifest(); e.Window == nil || !c.armed {
		t.Error("the window or its job is gone")
	}
	c.expect(0, "")(c.tick())
}

// Before a window there is no label to give.
func TestTheLabelIsTheWindows(t *testing.T) {
	c := newCloud(t)
	seen := map[string]string{}
	c.during = func(name string) {
		v := ""
		for _, kv := range c.env {
			if x, ok := strings.CutPrefix(kv, "DEPLOY_WINDOW="); ok {
				v = x
			}
		}
		if _, ok := seen[name]; !ok {
			seen[name] = v
		}
	}
	c.opens()
	c.expect(0, "live down live remaining disarm")(c.train("close", "o/app"))
	for name, want := range map[string]string{"live": "", "expected": "", "up": "20260301t100000z", "down": "20260301t100000z", "remaining": "20260301t100000z"} {
		if seen[name] != want {
			t.Errorf("%s ran with the label %q, want %q", name, seen[name], want)
		}
	}
}

// Review 2, P2. The timer was armed for one window, and acts on no other.
func TestTheTimerActsOnlyOnItsOwnWindow(t *testing.T) {
	copyOf := func(c *cloud) string {
		b, err := os.ReadFile(filepath.Join(c.base(), "state/ai-software-factory/train/o__app.dev/window.yaml"))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	// second is a window opened at 14:00, after another one closed, and the
	// text the manifest had while the first was open.
	second := func(t *testing.T) (c *cloud, path, first string) {
		t.Helper()
		c = newCloud(t)
		c.opens()
		e, first := c.manifest()
		c.expect(0, "live down live remaining disarm")(c.train("close", "o/app"))
		c.at = time.Date(2026, 3, 1, 14, 0, 0, 0, time.UTC)
		c.opens()
		return c, e.Path, first
	}
	refused := func(t *testing.T, c *cloud, want string, args ...string) {
		t.Helper()
		kept := copyOf(c)
		code, out := c.train(args...)
		if args[0] == "tick" && (len(c.notes) != 1 || !strings.Contains(c.notes[0], want)) {
			t.Errorf("notified %q", c.notes)
		}
		c.expect(3, "", want)(code, out)
		if !c.armed || len(c.live) == 0 || copyOf(c) != kept {
			t.Errorf("%v: armed %v, live %v, the copy changed: %v", args, c.armed, c.live, copyOf(c) != kept)
		}
	}
	t.Run("an earlier window's text", func(t *testing.T) {
		c, path, first := second(t)
		write(t, path, first)
		refused(t, c, "armed for 2026-03-01T14:00:00Z", c.job.Argv[2:]...)
		for _, args := range [][]string{{"close", "o/app"}, {"record", "o/app"}, {"join", "o/app", "9=d"}, {"open", "o/app", "--rider", "9=d"}, {"status", "o/app"}} {
			refused(t, c, "window.yaml", args...)
		}
	})
	t.Run("another window is current", func(t *testing.T) {
		c, _, _ := second(t)
		refused(t, c, "armed for 2026-03-01T10:00:00Z", "tick", "o/app", "--window", "2026-03-01T10:00:00Z")
	})
	t.Run("this window, one field changed", func(t *testing.T) {
		c, path, _ := second(t)
		e, m := c.manifest()
		for _, x := range [][2]string{
			{`deadline: "2026-03-01T17:00:00Z"`, `deadline: "2026-03-01T14:01:00Z"`},
			{`started: "2026-03-01T14:00:00Z"`, `started: "2026-03-01T10:00:00Z"`},
			{`commit: "` + e.Window.Commit, `commit: "` + strings.Repeat("0", 40)},
			{`settings: "` + e.Window.Settings, `settings: "0000000000000000`},
		} {
			write(t, path, strings.Replace(m, x[0], x[1], 1))
			refused(t, c, "isn't the open one", c.job.Argv[2:]...)
		}
	})
	t.Run("no window, and the open one is another", func(t *testing.T) {
		c, path, _ := second(t)
		_, m := c.manifest()
		head, rest, _ := strings.Cut(m, "window:")
		_, after, _ := strings.Cut(rest, "next_window:")
		write(t, path, head+"window: null\nnext_window:"+after)
		refused(t, c, "the open window is 2026-03-01T14:00:00Z", "tick", "o/app", "--window", "2026-03-01T10:00:00Z")
	})
	t.Run("no window, and other settings", func(t *testing.T) {
		c := newCloud(t)
		e, before := c.manifest()
		c.opens()
		write(t, e.Path, before)
		refused(t, c, "window.yaml", "open", "o/app", "--rider", "9=d")
		refused(t, c, "window.yaml", "status", "o/app")
		c.settings("PROJECT_ID=some-other-project\n")
		refused(t, c, "the settings are not the ones", c.job.Argv[2:]...)
	})
	t.Run("the copy is gone or can't be read", func(t *testing.T) {
		c := newCloud(t)
		c.opens()
		p := filepath.Join(c.base(), "state/ai-software-factory/train/o__app.dev/window.yaml")
		for _, body := range []string{"", "window: null\n", "window: [\n"} {
			write(t, p, body)
			refused(t, c, "the copy of the open window can't be read", c.job.Argv[2:]...)
		}
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
		c.expect(3, "", "window.yaml")(c.tick())
	})
}

// open died after it kept the window's copy and before the manifest had it:
// nothing was deployed, and close clears it.
func TestCloseClearsACopyWithNothingLive(t *testing.T) {
	c := newCloud(t)
	e, before := c.manifest()
	c.opens()
	write(t, e.Path, before)
	c.expect(3, "live remaining", "these are there")(c.train("close", "o/app"))
	if !slices.Contains(c.env, "DEPLOY_WINDOW=20260301t100000z") {
		t.Errorf("the lists ran with %q", c.env)
	}
	c.live = nil
	c.expect(0, "live remaining disarm")(c.train("close", "o/app"))
	c.expect(3, "", "no window is open")(c.train("close", "o/app"))
	c.at = c.at.Add(time.Hour)
	c.opens()
}

// An opening that ended before its deploy leaves nothing that stops the next one.
func TestOpenAgainAfterTheJobCouldNotBeArmed(t *testing.T) {
	c := newCloud(t)
	c.armErr = errors.New("no launchd")
	c.expect(3, "live expected arm", "nothing was deployed")(c.train("open", "o/app", "--rider", "7=d"))
	c.expect(0, "", "window: none open")(c.train("status", "o/app"))
	c.armErr = nil
	c.opens()
}
