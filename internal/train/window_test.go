package train

import (
	"bytes"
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
	calls    []string        // what ran, in order
	live     []string        // what exists
	projects []string        // what the live list names, PROJECT_ID when empty
	fail     map[string]bool // a command that fails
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
	notes    []string
	dir      string // where the last command ran
	env      []string
	during   func(name string)
}

func newCloud(t *testing.T) *cloud {
	t.Helper()
	c := &cloud{world: newWorld(t), at: time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC), fail: map[string]bool{}, creates: []string{"tf/a", "tf/b"}}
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

func (c *cloud) Run(_ context.Context, dir string, argv, env []string, limit time.Duration, log io.Writer) (string, error) {
	name := argv[len(argv)-1]
	c.calls = append(c.calls, name)
	c.dir, c.env = dir, env
	if (name == "up" || name == "down") && !c.awake {
		c.t.Errorf("%s runs and the Mac may sleep", name)
	}
	if c.during != nil {
		c.during(name)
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
		if c.noName {
			out = ""
		}
		for _, r := range rs {
			out += "resource\t" + r + "\n"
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
		c.at = c.at.Add(12 * time.Minute)
	case "remaining":
		return c.left, nil
	}
	return "", nil
}

func (c *cloud) Arm(_ context.Context, j Job) error {
	c.calls = append(c.calls, "arm")
	c.job, c.armed = j, c.armErr == nil && !c.lost
	return c.armErr
}
func (c *cloud) Awake(context.Context)              { c.awake = true }
func (c *cloud) Armed(context.Context, string) bool { return c.armed }
func (c *cloud) Disarm(context.Context, string) error {
	c.calls = append(c.calls, "disarm")
	c.armed = false
	return nil
}

func (c *cloud) train(args ...string) (int, string) {
	c.t.Helper()
	var out bytes.Buffer
	c.awake = false
	env := mapEnv{"FACTORY_CONFIG": filepath.Join(c.base(), "config"), "XDG_CACHE_HOME": filepath.Join(c.base(), "cache"), "HOME": "/home/x", "PATH": "/bin", "FACTORY_SESSION_ID": "s-1", "GIT_DIR": "x"}
	code := Run(context.Background(), args, Opts{Clone: c.factory, Env: env, Binary: filepath.Join(c.base(), "bin"), Runner: c, Scheduler: c,
		Now: func() time.Time { return c.at }, Notify: func(_ context.Context, s string) { c.notes = append(c.notes, s) }}, &out, &out)
	return code, out.String()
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
	if want := []string{"HOME=/home/x", "PATH=/bin", "LANG=en_US.UTF-8", "PROJECT_ID=" + secret}; !slices.Equal(c.env, want) {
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
	home := filepath.Join(c.base(), "cache/ai-software-factory/train/o__app.dev")
	if got := strings.Join(c.job.Argv, " "); got != ""+home+"/bin/factory train tick o/app" {
		t.Errorf("argv %q", got)
	}
	if c.job.Env["FACTORY_CLONE"] != home || c.job.Env["FACTORY_CONFIG"] != home+"/config" || c.job.Env["XDG_CACHE_HOME"] != filepath.Join(c.base(), "cache") {
		t.Errorf("env %v", c.job.Env)
	}
	for _, f := range []string{"bin/factory", "config", "factory.yaml", "deploys.yaml"} {
		if _, err := os.Stat(filepath.Join(home, f)); err != nil {
			t.Error(err)
		}
	}
	// The job's own environment, with the clone gone.
	if err := os.RemoveAll(c.factory); err != nil {
		t.Fatal(err)
	}
	c.at = c.at.Add(3 * time.Hour)
	var out bytes.Buffer
	if code := Run(context.Background(), []string{"tick", "o/app"}, Opts{Clone: c.job.Env["FACTORY_CLONE"], Env: mapEnv(c.job.Env), Runner: c, Scheduler: c,
		Now: func() time.Time { return c.at }, Notify: func(context.Context, string) {}}, &out, &out); code != 0 {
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
			c.expect(0, "live down remaining disarm", "on demand", "nothing billable left")(c.train("close", "o/app"))
		})
	}
}

// The limit is three hours after the start: not a second before.
func TestTickAtTheDeadline(t *testing.T) {
	c := newCloud(t)
	c.opens()
	for _, at := range []string{"2026-03-01T10:20:00Z", "2026-03-01T12:59:59Z"} {
		c.at, _ = time.Parse(time.RFC3339, at)
		c.expect(0, "")(c.train("tick", "o/app"))
	}
	c.at = time.Date(2026, 3, 1, 13, 0, 0, 0, time.UTC)
	c.expect(0, "live down remaining disarm", "window: null", "by the timer", "Open 3h12m0s, about US$1.60")(c.train("tick", "o/app"))
	// A job that outlives its window removes itself.
	c.expect(0, "disarm")(c.train("tick", "o/app"))
}

// The Mac slept past the deadline: the first tick after the wake tears down.
func TestTickAfterSleep(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.at = c.at.Add(11 * time.Hour)
	c.expect(0, "live down remaining disarm", "window: null")(c.train("tick", "o/app"))
}

// Anything that isn't surely this window's: nothing is destroyed, it is named,
// someone is told, and the window and its job stay.
func TestTickDestroysOnlyWhatIsRecorded(t *testing.T) {
	for name, x := range map[string]struct {
		spoil func(c *cloud)
		calls string
		want  string
	}{
		"a resource nobody recorded": {func(c *cloud) { c.live = append(c.live, "tf/someone-elses") }, "live", "doesn't record tf/someone-elses"},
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
			code, out := c.train("tick", "o/app")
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
	c.expect(0, "live down remaining disarm")(c.train("close", "o/app"))
}

// A teardown that dies partway is finished by a later tick; the window closes
// only when nothing billable is left.
func TestTickRetries(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.at = c.at.Add(3 * time.Hour)
	c.fail["down"], c.partial = true, 2
	c.expect(3, "live down", "Teardown failed", "boom in PROJECT_ID")(c.train("tick", "o/app"))
	c.fail["down"], c.left = false, "resource\tgcp/disk/x\n"
	c.expect(3, "live down remaining", "still there after the teardown: gcp/disk/x")(c.train("tick", "o/app"))
	c.fail["remaining"], c.left = true, ""
	c.expect(3, "live remaining", "can't tell whether anything is left")(c.train("tick", "o/app"))
	c.fail["remaining"] = false
	c.expect(0, "live remaining disarm", "window: null")(c.train("tick", "o/app"))
}

// The records are written before the job is removed: that can end this process.
func TestTheJobIsRemovedLast(t *testing.T) {
	c := newCloud(t)
	c.opens()
	c.at = c.at.Add(3 * time.Hour)
	code, out := c.train("tick", "o/app")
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
			inner, said = c.train("tick", "o/app")
			c.calls = before
		}
	}
	c.opens()
	if inner != 3 || !strings.Contains(said, "another factory train") {
		t.Errorf("a tick during the deploy: exit %d, %s", inner, said)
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
	c.expect(0, "", "PAST its limit")(c.train("status", "o/app"))
	c.armed = false
	c.expect(3, "", "NOT armed")(c.train("status", "o/app"))
}

// The history grows above the note's own last sections, and is never rewritten.
func TestTheHistoryIsAppended(t *testing.T) {
	c := newCloud(t)
	e, m := c.manifest()
	write(t, e.Path, m+"\n# App\n\n## Window 1\n\nold\n\n## References\n\n- r\n")
	c.opens()
	c.expect(0, "live down remaining disarm")(c.train("close", "o/app"))
	_, m = c.manifest()
	old, window, refs := strings.Index(m, "## Window 1\n\nold\n"), strings.Index(m, "## Window 2026-03-01T10:00:00Z"), strings.Index(m, "\n## References\n\n- r\n")
	if old < 0 || window < old || refs < window || strings.Count(m, "- 2026-03-01T") != 4 {
		t.Errorf("manifest:\n%s", m)
	}
}

func TestWindowUsage(t *testing.T) {
	c := newCloud(t)
	for _, args := range [][]string{{"open", "o/app"}, {"open", "o/app", "--rider", "x"}, {"open", "o/app", "--rider", "7="}, {"open", "o/app", "--rider", "7=a", "--rider", "7=b"},
		{"open", "o/app", "7=a", "--rider"}, {"join", "o/app"}, {"close", "o/app", "now"}, {"tick"}, {"open", "o/none", "--rider", "7=a"}, {"close", "o/none"}} {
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
	out, err := System{}.Run(context.Background(), d, []string{"s/x", "a $(b)"}, []string{"K=v", "PATH=/bin:/usr/bin"}, time.Minute, &log)
	if err != nil || !strings.HasPrefix(out, "a $(b)|v|") || !strings.Contains(log.String(), "err") || strings.Contains(out, "err") {
		t.Errorf("out %q, log %q, %v", out, log.String(), err)
	}
	mark := filepath.Join(d, "late")
	begin := time.Now()
	_, err = System{}.Run(context.Background(), d, []string{"/bin/sh", "-c", "(sleep 5; echo x > '" + mark + "') & wait"}, []string{"PATH=/bin:/usr/bin"}, 200*time.Millisecond, io.Discard)
	if !errors.Is(err, ErrStopped) || time.Since(begin) > 5*time.Second {
		t.Errorf("a command past its limit: %v after %s", err, time.Since(begin))
	}
	time.Sleep(6*time.Second - time.Since(begin))
	if _, err := os.Stat(mark); err == nil {
		t.Error("a child outlived the limit")
	}
}
