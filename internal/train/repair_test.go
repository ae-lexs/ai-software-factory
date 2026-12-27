package train

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

const (
	hint     = "run `factory train repair o/app`"
	windowID = "2026-03-01T10:00:00Z"
)

func (c *cloud) state(name string) string {
	return filepath.Join(c.base(), "state/ai-software-factory/train/o__app.dev", name)
}

func (c *cloud) read(path string) string {
	c.t.Helper()
	b, err := os.ReadFile(path) //nolint:gosec // G304: a test's own folder
	if err != nil {
		c.t.Fatal(err)
	}
	return string(b)
}

func (c *cloud) remove(path string) {
	c.t.Helper()
	if err := os.Remove(path); err != nil {
		c.t.Fatal(err)
	}
}

// path is the manifest's, which may be damaged.
func (c *cloud) path() string { return filepath.Join(c.root, "../env/dev.md") }

// kept is the damaged files that repair set aside, by the start of their names.
func (c *cloud) kept(name string) []string {
	c.t.Helper()
	got, err := filepath.Glob(c.state(name + ".damaged-*"))
	if err != nil {
		c.t.Fatal(err)
	}
	return got
}

// repairs runs repair, which may only read, and leaves the job and what is live
// as they were.
func (c *cloud) repairs(code int, has ...string) string {
	c.t.Helper()
	live, armed := slices.Clone(c.live), c.armed
	c.calls = nil
	got, out := c.train("repair", "o/app")
	if got != code {
		c.t.Fatalf("repair: exit %d, want %d:\n%s", got, code, out)
	}
	for _, h := range has {
		if !strings.Contains(out, h) {
			c.t.Errorf("repair doesn't say %q:\n%s", h, out)
		}
	}
	for _, x := range c.calls {
		if x != "live" && x != "remaining" {
			c.t.Errorf("repair ran %q", x)
		}
	}
	if !slices.Equal(live, c.live) || armed != c.armed {
		c.t.Errorf("repair changed what is live or the timer: %v, %v", c.live, c.armed)
	}
	if strings.Contains(out, secret) {
		c.t.Error("the project's id is shown")
	}
	c.calls, c.notes = nil, nil
	return out
}

// works is the proof that the record is right: status reads it, a tick before
// the deadline does nothing, and one after it tears everything down.
func (c *cloud) works() {
	c.t.Helper()
	c.expect(0, "", "window: "+windowID)(c.train("status", "o/app"))
	c.repairs(0, "nothing to repair")
	c.at = time.Date(2026, 3, 1, 12, 59, 59, 0, time.UTC)
	c.expect(0, "")(c.tick())
	c.at = c.at.Add(time.Second)
	c.expect(0, "live down live remaining disarm", "- 2026-03-01T13:12:00Z Closed.")(c.tick())
	if e, _ := c.manifest(); e.Window != nil || len(c.live) > 0 {
		c.t.Errorf("window %+v, live %v", e.Window, c.live)
	}
}

// damages is each way a file is damaged, and what does it to an open window.
func damages() map[string]func(c *cloud) {
	cut := func(s string) string { return s[:len(s)/2] }
	block := func(c *cloud, body string) {
		m := c.read(c.path())
		head, rest, _ := strings.Cut(m, "window:")
		_, after, _ := strings.Cut(rest, "next_window:")
		write(c.t, c.path(), head+body+"next_window:"+after)
	}
	return map[string]func(c *cloud){
		"the copy is cut":              func(c *cloud) { write(c.t, c.state("window.yaml"), cut(c.read(c.state("window.yaml")))) },
		"the copy is empty":            func(c *cloud) { write(c.t, c.state("window.yaml"), "") },
		"the copy holds no window":     func(c *cloud) { write(c.t, c.state("window.yaml"), "window: null\n") },
		"the copy isn't YAML":          func(c *cloud) { write(c.t, c.state("window.yaml"), "window: [\n") },
		"the copy is gone":             func(c *cloud) { c.remove(c.state("window.yaml")) },
		"the manifest shows no window": func(c *cloud) { block(c, "window: null\n") },
		"the manifest's window is cut": func(c *cloud) { block(c, "window:\n  id: \""+windowID+"\"\n") },
		"the manifest's window isn't YAML": func(c *cloud) {
			block(c, "window:\n  id: [\n")
		},
		"the manifest's window line is gone": func(c *cloud) { block(c, "") },
		"the manifest has another deadline": func(c *cloud) {
			write(c.t, c.path(), strings.Replace(c.read(c.path()), "13:00:00Z", "10:01:00Z", 1))
		},
		"the note is cut":   func(c *cloud) { write(c.t, c.state("deploying.json"), `{"window":"2026-`) },
		"the note is empty": func(c *cloud) { write(c.t, c.state("deploying.json"), "") },
		"the note names no window": func(c *cloud) {
			write(c.t, c.state("deploying.json"), `{"began":"2026-03-01T10:00:00Z"}`)
		},
	}
}

// Every command that needs the damaged file says so and names the repair, early
// enough for a notification; none destroys anything.
func TestEveryCommandSaysHowToRepair(t *testing.T) {
	for name, damage := range damages() {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			c.opens()
			damage(c)
			live := slices.Clone(c.live)
			for _, args := range [][]string{{"status", "o/app"}, {"record", "o/app"}, {"close", "o/app"}, {"join", "o/app", "9=d"}, {"open", "o/app", "--rider", "9=d"}, {"pending", "o/app"}, c.job.Argv[2:]} {
				code, out := c.train(args...)
				if code != 3 || !strings.Contains(out, hint) {
					t.Errorf("%s: exit %d, without the repair:\n%s", args[0], code, out)
				}
				if args[0] == "tick" && (len(c.notes) != 1 || strings.Index(c.notes[0], hint) > 200-len(hint)-60) {
					t.Errorf("the notification is %q", c.notes)
				}
			}
			for _, x := range c.calls {
				if x != "live" && x != "remaining" {
					t.Errorf("ran %q", x)
				}
			}
			if !slices.Equal(live, c.live) || !c.armed {
				t.Errorf("live %v, armed %v", c.live, c.armed)
			}
		})
	}
}

func TestRepairThenTheTeardown(t *testing.T) {
	for name, damage := range damages() {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			c.opens()
			before, _ := c.manifest()
			damage(c)
			c.repairs(0, "Repaired: ", windowID)
			after, m := c.manifest()
			if !after.Window.equal(before.Window) {
				t.Errorf("the window is %+v, want %+v", after.Window, before.Window)
			}
			if n := strings.Count(m, "\n## Window "); n != 1 {
				t.Errorf("%d headings for one window:\n%s", n, m)
			}
			if strings.HasPrefix(name, "the note") {
				if len(c.kept("deploying.json")) != 1 {
					t.Error("the damaged note isn't kept")
				}
				if _, err := os.Stat(c.state("deploying.json")); err == nil {
					t.Error("a new note, and the deploy is on record")
				}
			} else {
				if len(c.kept("dev.md")) != 1 {
					t.Error("the manifest as it was isn't kept")
				}
				if strings.HasPrefix(name, "the copy") && name != "the copy is gone" && len(c.kept("window.yaml")) != 1 {
					t.Error("the damaged copy isn't kept")
				}
			}
			c.works()
		})
	}
}

// The session died in its deploy and the note of it is damaged: the event is
// written, once, as for a note that can be read.
func TestRepairKeepsTheCutDeploysEvent(t *testing.T) {
	c := newCloud(t)
	c.during = func(name string) {
		if name == "up" {
			write(t, c.state("deploying.json"), "{")
			panic("killed")
		}
	}
	func() {
		defer func() { _ = recover() }()
		c.train("open", "o/app", "--rider", "7=d")
	}()
	c.during, c.live = nil, []string{"tf/a", "k8s/made-late"}
	c.repairs(0, "the note of its deploy")
	c.expect(0, "live", "as stopped", "Added to the record: k8s/made-late")(c.tick())
	e, _ := c.manifest()
	es, err := ReadEvents(e.Events, "o/app", "dev")
	if err != nil || len(es) != 2 || es[1].Outcome != "stopped" || es[1].Window != windowID || !es[1].Started.Equal(time.Date(2026, 3, 1, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("events %+v, %v", es, err)
	}
	c.works()
}

// Neither file shows the window: the timer says which one it is, and the label
// says what it made.
func TestRepairFromTheTimerAlone(t *testing.T) {
	lost := func(t *testing.T) *cloud {
		t.Helper()
		c := newCloud(t)
		_, before := c.manifest()
		c.opens()
		write(t, c.path(), before)
		write(t, c.state("window.yaml"), "")
		return c
	}
	t.Run("something is live", func(t *testing.T) {
		c := lost(t)
		tip := c.git(c.app, "rev-parse", "origin/main")
		c.repairs(0, "Its owner and riders are lost")
		e, _ := c.manifest()
		if w := e.Window; w == nil || w.Owner != "unknown" || len(w.Riders) != 0 || w.Commit != tip || w.Deadline != "2026-03-01T13:00:00Z" || strings.Join(w.Resources, " ") != "k8s/made-by-a-controller tf/a tf/b" {
			t.Errorf("window %+v", w)
		}
		c.works()
	})
	t.Run("with a stranger's resource", func(t *testing.T) {
		c := lost(t)
		c.stray("tf/theirs")
		c.repairs(0)
		if e, _ := c.manifest(); slices.Contains(e.Window.Resources, "tf/theirs") {
			t.Error("the stranger's resource is recorded as the window's")
		}
		c.at = c.at.Add(3 * time.Hour)
		c.expect(3, "live", "tf/theirs")(c.tick())
	})
	t.Run("nothing is there", func(t *testing.T) {
		c := lost(t)
		c.live = nil
		c.repairs(0, "no window is open", "the timer removes itself")
		c.expect(0, "", "window: none open")(c.train("status", "o/app"))
		c.expect(0, "live remaining disarm")(c.tick())
	})
	refuses := map[string]struct {
		spoil func(c *cloud)
		want  string
	}{
		"only a stranger's":          {func(c *cloud) { c.live = nil; c.stray("tf/theirs") }, "tf/theirs"},
		"something billable stays":   {func(c *cloud) { c.live, c.left = nil, "disk/x" }, "disk/x"},
		"live can't be read":         {func(c *cloud) { c.fail["live"] = true }, "boom in PROJECT_ID"},
		"other settings":             {func(c *cloud) { c.settings("PROJECT_ID=other\n") }, "the settings are not the ones"},
		"the job can't be read":      {func(c *cloud) { c.jobErr = errors.New("cut") }, "the timer's own file"},
		"the job names no window":    {func(c *cloud) { c.job.Argv = c.job.Argv[:4] }, "the timer's own file"},
		"the job has no digest":      {func(c *cloud) { delete(c.job.Env, "FACTORY_TRAIN_DIGEST") }, "doesn't say its settings"},
		"no timer":                   {func(c *cloud) { c.armed = false }, "nothing shows which window made these"},
		"the manifest can't be read": {func(c *cloud) { write(c.t, c.path(), "no frontmatter\n") }, "take it back from git"},
	}
	for name, x := range refuses {
		t.Run(name, func(t *testing.T) {
			c := lost(t)
			x.spoil(c)
			m, w := c.read(c.path()), c.read(c.state("window.yaml"))
			c.repairs(3, x.want)
			if c.read(c.path()) != m || c.read(c.state("window.yaml")) != w || len(c.kept("*")) != 0 {
				t.Error("a refused repair changed something")
			}
		})
	}
}

// The manifest is damaged outside its window: git has it, and repair says so.
func TestRepairRefusesAManifestDamagedElsewhere(t *testing.T) {
	for name, x := range map[string][2]string{
		"another project": {"project: o/app", "project: o/other"},
		"no events file":  {"events: ../metrics/deploys.csv", "events: \"\""},
		"no frontmatter":  {"---\ntype", "type"},
	} {
		t.Run(name, func(t *testing.T) {
			c := newCloud(t)
			c.opens()
			m := strings.Replace(c.read(c.path()), x[0], x[1], 1)
			write(t, c.path(), m)
			c.repairs(3, "from git")
			if c.read(c.path()) != m || len(c.kept("*")) != 0 {
				t.Error("a refused repair changed something")
			}
		})
	}
	t.Run("gone, and no timer or copy", func(t *testing.T) {
		c := newCloud(t)
		c.remove(c.path())
		c.repairs(3, "nothing says whether a window is open")
	})
}

func TestRepairOfARecordThatIsRight(t *testing.T) {
	c := newCloud(t)
	c.repairs(0, "nothing to repair: no window is open")
	c.opens()
	m := c.read(c.path())
	c.repairs(0, "nothing to repair: window "+windowID)
	if c.read(c.path()) != m || len(c.kept("*")) != 0 {
		t.Error("it changed something")
	}
	// Another window's timer: the files agree, so they stay, and close is named.
	c.job.Argv[len(c.job.Argv)-1] = "2026-02-01T10:00:00Z"
	c.repairs(3, "`factory train close o/app` tears down now")
	if c.read(c.path()) != m {
		t.Error("it changed the manifest")
	}
}

// An earlier window's text, whole, in place of the open one.
func TestRepairPutsTheOpenWindowBack(t *testing.T) {
	c := newCloud(t)
	c.opens()
	first, firstCopy := c.read(c.path()), c.read(c.state("window.yaml"))
	c.expect(0, "live down live remaining disarm")(c.train("close", "o/app"))
	c.at = time.Date(2026, 3, 1, 14, 0, 0, 0, time.UTC)
	c.opens()
	write(t, c.path(), first)
	c.repairs(0, "window 2026-03-01T14:00:00Z is on record")
	if e, _ := c.manifest(); e.Window == nil || e.Window.Deadline != "2026-03-01T17:00:00Z" {
		t.Errorf("window %+v", e.Window)
	}
	// Without the copy, and the manifest's text is of the first window: the
	// timer says it is the second.
	write(t, c.path(), first)
	c.remove(c.state("window.yaml"))
	c.repairs(0, "window 2026-03-01T14:00:00Z is on record")
	// The copy is the first window's too: the timer still says the second.
	second, _ := c.manifest()
	write(t, c.path(), strings.Replace(c.read(c.path()), "window:", "x:", 1))
	write(t, c.state("window.yaml"), firstCopy)
	c.repairs(0, "window 2026-03-01T14:00:00Z is on record", "Its owner and riders are lost")
	if e, _ := c.manifest(); e.Window == nil || !slices.Equal(e.Window.Resources, second.Window.Resources) {
		t.Errorf("window %+v", e.Window)
	}
	// Two repairs in one second keep both.
	write(t, c.path(), first)
	c.repairs(0)
	if n := len(c.kept("dev.md")); n != 4 {
		t.Errorf("%d kept manifests, want 4", n)
	}
}

// The tick with no window and no copy checks the job's own settings.
func TestTheJobKnowsItsSettings(t *testing.T) {
	c := newCloud(t)
	_, before := c.manifest()
	c.opens()
	write(t, c.path(), before)
	c.remove(c.state("window.yaml"))
	c.settings("PROJECT_ID=other\n")
	c.live = nil
	c.expect(3, "", "the settings are not the ones")(c.tick())
	if !c.armed {
		t.Error("the timer is gone")
	}
}

func TestTheEventsFileSaysHow(t *testing.T) {
	c := newCloud(t)
	c.events("x,o/app,dev,abc")
	code, out := c.train("pending", "o/app")
	if code != 3 || !strings.Contains(out, "put the row right in the file, or take the file back from git") {
		t.Errorf("exit %d:\n%s", code, out)
	}
}

// The job's file reads back as it was written, and a damaged one is an error,
// not a job that isn't there.
func TestLoadedReadsTheJob(t *testing.T) {
	home := t.TempDir()
	s := System{Home: home}
	want := Job{Label: "a&b", Argv: []string{"/x y/factory", "train", "tick", "o/app", "--window", windowID}, Env: map[string]string{"K": "<v>", "E": ""}, Log: "/l"}
	p := s.plist(want.Label)
	write(t, p, Plist(want))
	got, armed, err := s.Loaded(context.Background(), want.Label)
	if err != nil || !armed || got.Label != want.Label || !slices.Equal(got.Argv, want.Argv) || len(got.Env) != 2 || got.Env["K"] != "<v>" {
		t.Errorf("job %+v, %v, %v", got, armed, err)
	}
	write(t, p, Plist(want)[:400])
	if _, _, err = s.Loaded(context.Background(), want.Label); err == nil {
		t.Error("a cut file is read as a job")
	}
	write(t, p, "")
	if _, _, err = s.Loaded(context.Background(), want.Label); err == nil {
		t.Error("an empty file is read as a job")
	}
}
