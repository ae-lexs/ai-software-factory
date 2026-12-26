package train

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

const header = "id,repo,environment,commit,previous_commit,started,finished,outcome,items,window\n"

// world is one factory clone, one repo with an origin, and its records.
type world struct {
	t                          *testing.T
	factory, root, origin, app string
	first                      string // the deployed commit
}

func write(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil { //nolint:gosec // G703: a test's own folder
		t.Fatal(err)
	}
}

func (w *world) git(dir string, args ...string) string {
	w.t.Helper()
	args = append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)
	out, err := git(context.Background(), dir, args...)
	if err != nil {
		w.t.Fatal(err)
	}
	return strings.TrimSpace(out)
}

func (w *world) commit(path, subject string) string {
	w.t.Helper()
	write(w.t, filepath.Join(w.origin, path), subject)
	w.git(w.origin, "add", "-A")
	w.git(w.origin, "commit", "-q", "--no-verify", "-m", subject)
	return w.git(w.origin, "rev-parse", "HEAD")
}

func (w *world) events(rows ...string) {
	w.t.Helper()
	write(w.t, filepath.Join(w.root, "../metrics/deploys.csv"), header+strings.Join(rows, "\n")+"\n")
}

func (w *world) environment(window, next string) {
	w.t.Helper()
	write(w.t, filepath.Join(w.root, "../env/dev.md"), "---\ntype: environment\nschema_version: 1\nproject: o/app\nenvironment: dev\nevents: ../metrics/deploys.csv\nwindow: "+window+"\nnext_window: "+next+"\n---\n")
}

func (w *world) item(n, extra string) {
	w.t.Helper()
	write(w.t, filepath.Join(w.root, n, "manifest.md"), "---\nid: "+n+"\ntitle: \"Item "+n+"\"\n"+extra+"---\n")
}

func row(commit, finished, outcome string) string {
	return "x,o/app,dev," + commit + ",,2026-01-01T00:00:00Z," + finished + "," + outcome + ",#1,w"
}

// newWorld: one deployed commit, and nothing merged after it.
func newWorld(t *testing.T) *world {
	t.Helper()
	d := t.TempDir()
	w := &world{t: t, factory: filepath.Join(d, "factory"), root: filepath.Join(d, "notes/app/work"), origin: filepath.Join(d, "origin"), app: filepath.Join(d, "app")}
	write(t, filepath.Join(w.factory, "deploys.yaml"), "deploys:\n  - repo: o/app\n    environment: dev\n    paths: [cmd, go.mod]\n")
	write(t, filepath.Join(d, "config"), "FACTORY_REPOS=(\n  \"o/app|"+w.root+"|"+w.app+"\"\n  \"o/none|"+w.root+"|"+w.app+"\"\n)\n")
	w.git(d, "init", "-q", "-b", "main", w.origin)
	write(t, filepath.Join(w.origin, "go.mod"), "module x\n")
	w.first = w.commit("cmd/a.go", "feat: a (#1) (#2)")
	w.git(d, "clone", "-q", w.origin, w.app)
	w.events(row(w.first, "2026-01-02T00:00:00Z", "success"))
	w.environment("null", "null")
	w.item("1", "")
	return w
}

func (w *world) run(args ...string) (code int, stdout, stderr string) {
	w.t.Helper()
	var out, errb bytes.Buffer
	env := mapEnv{"FACTORY_CONFIG": filepath.Join(filepath.Dir(w.factory), "config")}
	code = Run(context.Background(), args, Opts{Clone: w.factory, Env: env}, &out, &errb)
	return code, out.String(), errb.String()
}

func (w *world) want(code int, stdout, stderr []string) {
	w.t.Helper()
	got, out, errs := w.run("pending", "o/app")
	if got != code {
		w.t.Errorf("exit %d, want %d", got, code)
	}
	for _, s := range stdout {
		if !strings.Contains(out, s) {
			w.t.Errorf("stdout lacks %q", s)
		}
	}
	for _, s := range stderr {
		if !strings.Contains(errs, s) {
			w.t.Errorf("stderr lacks %q", s)
		}
	}
	if len(stderr) == 0 && errs != "" {
		w.t.Errorf("stderr is not empty")
	}
	if w.t.Failed() {
		w.t.Logf("stdout:\n%s\nstderr:\n%s", out, errs)
	}
}

func TestPendingNothingWaits(t *testing.T) {
	newWorld(t).want(0, []string{"window: none open\nnext window: not scheduled\n", "merged, not deployed: 0 (since", "live checks owed: 0\n"}, nil)
}

// The clone hasn't fetched: the list still has what is on origin's main, in
// the declared paths only, newest first, each with its items.
func TestPendingLists(t *testing.T) {
	w := newWorld(t)
	write(t, filepath.Join(w.origin, "cmd/e.go"), "e")
	w.git(w.origin, "add", "-A")
	w.git(w.origin, "commit", "-q", "--no-verify", "--allow-empty-message", "-m", "")
	e := w.git(w.origin, "rev-parse", "HEAD")
	b := w.commit("cmd/b.go", "feat: b (#3) (#4)")
	docs := w.commit("docs/x.md", "docs: x (#5) (#6)")
	near := w.commit("cmd2/x.go", "feat: near (#7) (#8)")
	c := w.commit("go.mod", "chore: only its pull request (#9)")
	w.item("9", "live_check: owed\n")
	w.item("10", "live_check: done\n")
	w.environment("{id: \"2026-01-03T00:00:00Z\", owner: s-1, commit: abc, started: \"x\", deadline: \"2026-01-03T03:00:00Z\", settings: x, riders: [], resources: [r]}", "2026-02-01")
	w.want(0, []string{
		"window: 2026-01-03T00:00:00Z, open by s-1 at abc, torn down from 2026-01-03T03:00:00Z\nnext window: 2026-02-01\n",
		"merged, not deployed: 3 (since " + w.first[:7] + ", deployed 2026-01-02T00:00:00Z)\n  " + c[:7] + "  no item  chore: only its pull request (#9)\n  " + b[:7] + "  #3  feat: b (#3) (#4)\n  " + e[:7] + "  no item  \n",
		"live checks owed: 1\n  #9  Item 9\n",
	}, nil)
	_, out, _ := w.run("pending", "o/app")
	for _, no := range []string{docs[:7], near[:7]} {
		if strings.Contains(out, no) {
			t.Errorf("%s touches no declared path and is listed", no)
		}
	}
}

// The list starts at the last successful deploy, by the time it finished: not
// at a failed or stopped one, another environment's or repo's, or the file's
// last row.
func TestPendingStartsAtTheLastSuccess(t *testing.T) {
	w := newWorld(t)
	b := w.commit("cmd/b.go", "feat: b (#3) (#4)")
	c := w.commit("cmd/c.go", "feat: c (#5) (#6)")
	other := strings.Replace(row(c, "2026-01-09T00:00:00Z", "success"), ",dev,", ",prod,", 1)
	repo := strings.Replace(row(c, "2026-01-09T00:00:00Z", "success"), "o/app", "o/else", 1)
	w.events(row(b, "2026-01-05T00:00:00Z", "success"), row(w.first, "2026-01-02T00:00:00Z", "success"),
		row(c, "2026-01-06T00:00:00Z", "failed"), row(c, "2026-01-07T00:00:00Z", "stopped"), other, repo)
	w.want(0, []string{"merged, not deployed: 1 (since " + b[:7]}, nil)
}

// What can't be told is named, with exit 3, and never prints as an empty list.
func TestPendingRefusals(t *testing.T) {
	for name, c := range map[string]struct {
		spoil func(w *world)
		want  string
	}{
		"no event":             {func(w *world) { w.events() }, "no successful deploy"},
		"only a failed deploy": {func(w *world) { w.events(row(w.first, "2026-01-02T00:00:00Z", "failed")) }, "no successful deploy"},
		"no events file":       {func(w *world) { _ = os.Remove(filepath.Join(w.root, "../metrics/deploys.csv")) }, "deploys.csv"},
		"another header": {func(w *world) {
			write(w.t, filepath.Join(w.root, "../metrics/deploys.csv"), strings.Replace(header, "id,repo", "repo,id", 1))
		}, "its first line is not"},
		"a short row":             {func(w *world) { w.events(row(w.first, "2026-01-02T00:00:00Z", "success"), "x,y") }, "wrong number of fields"},
		"a row with no time":      {func(w *world) { w.events(row(w.first, "", "success")) }, "line 2: started and finished"},
		"an unknown outcome":      {func(w *world) { w.events(row(w.first, "2026-01-02T00:00:00Z", "ok")) }, `outcome "ok"`},
		"a short commit":          {func(w *world) { w.events(row("abc1234", "2026-01-02T00:00:00Z", "success")) }, "not a full commit id"},
		"a commit not on main":    {func(w *world) { w.events(row(strings.Repeat("a", 40), "2026-01-02T00:00:00Z", "success")) }, "is not on main"},
		"a failed fetch":          {func(w *world) { _ = os.RemoveAll(w.origin) }, "can't fetch main"},
		"no environment manifest": {func(w *world) { _ = os.Remove(filepath.Join(w.root, "../env/dev.md")) }, "dev.md"},
		"another environment's manifest": {func(w *world) {
			write(w.t, filepath.Join(w.root, "../env/dev.md"), "---\ntype: environment\nproject: o/app\nenvironment: prod\nevents: e\nwindow: null\nnext_window: null\n---\n")
		}, "not the environment dev"},
		"no window key": {func(w *world) {
			write(w.t, filepath.Join(w.root, "../env/dev.md"), "---\ntype: environment\nproject: o/app\nenvironment: dev\nevents: ../metrics/deploys.csv\nnext_window: null\n---\n")
		}, "no window key"},
		"no next_window key": {func(w *world) {
			write(w.t, filepath.Join(w.root, "../env/dev.md"), "---\ntype: environment\nproject: o/app\nenvironment: dev\nevents: ../metrics/deploys.csv\nwindow: null\n---\n")
		}, "no next_window key"},
		"a next window that isn't a date": {func(w *world) { w.environment("null", "soon") }, `next_window "soon" is not a date`},
		"an empty next window":            {func(w *world) { w.environment("null", `""`) }, "is not a date"},
		"a row with no repo": {func(w *world) {
			w.events(row(w.first, "2026-01-02T00:00:00Z", "success"), strings.Replace(row(w.first, "2026-01-03T00:00:00Z", "success"), "o/app", "", 1))
		}, `line 3: "" is not OWNER/REPO`},
		"a row with no environment": {func(w *world) {
			w.events(row(w.first, "2026-01-02T00:00:00Z", "success"), strings.Replace(row(w.first, "2026-01-03T00:00:00Z", "success"), ",dev,", ",,", 1))
		}, `line 3: "" is not an environment`},
		"a declared path that is not on main": {func(w *world) {
			w.git(w.origin, "mv", "cmd", "command")
			w.git(w.origin, "commit", "-q", "--no-verify", "-m", "chore: rename")
		}, "names cmd, which main doesn't have"},
		"a log that fails": {func(w *world) {
			b := w.commit("cmd/b.go", "feat: b (#3) (#4)")
			w.commit("cmd/c.go", "feat: c (#5) (#6)")
			w.git(w.app, "fetch", "-q", "origin")
			tree := w.git(w.app, "rev-parse", b+"^{tree}")
			if err := os.Remove(filepath.Join(w.app, ".git/objects", tree[:2], tree[2:])); err != nil {
				w.t.Fatal(err)
			}
		}, "can't list the commits after"},
		"half a window": {func(w *world) { w.environment("{id: x}", "null") }, "its window has no id"},
	} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.item("9", "live_check: owed\n")
			c.spoil(w)
			// The other list is still printed.
			w.want(3, []string{"live checks owed: 1\n  #9"}, []string{"train: REFUSED", c.want})
			if _, out, _ := w.run("pending", "o/app"); strings.Contains(out, "merged, not deployed") {
				t.Errorf("a list that can't be told is printed:\n%s", out)
			}
		})
	}
}

func TestPendingAnUnreadableManifestMayOweACheck(t *testing.T) {
	for name, extra := range map[string]string{"a wrong value": "live_check: maybe\n", "not YAML": "live_check: [\n", "null": "live_check: null\n", "blank": "live_check:\n"} {
		t.Run(name, func(t *testing.T) {
			w := newWorld(t)
			w.item("9", extra)
			w.item("11", "live_check: owed\n")
			w.want(3, []string{"merged, not deployed: 0", "live checks owed: 1\n  #11"}, []string{"may owe a check: #9: "})
		})
	}
}

// A folder of the work root that has no manifest, or that is a link, is an item too.
func TestPendingEveryItemFolder(t *testing.T) {
	w := newWorld(t)
	if err := os.MkdirAll(filepath.Join(w.root, "9"), 0o750); err != nil {
		t.Fatal(err)
	}
	w.item("../elsewhere/12", "live_check: owed\n")
	if err := os.Symlink("../elsewhere/12", filepath.Join(w.root, "12")); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(w.root, "README.md"), "not an item")
	w.want(3, []string{"live checks owed: 1\n  #12"}, []string{"may owe a check: #9: "})
	w = newWorld(t)
	if err := os.RemoveAll(w.root); err != nil {
		t.Fatal(err)
	}
	write(t, w.root, "a file")
	w.want(3, nil, []string{"the work root"})
	if _, out, _ := w.run("pending", "o/app"); strings.Contains(out, "live checks owed") {
		t.Errorf("an unreadable work root is printed as a list:\n%s", out)
	}
}

// A fetch that never answers ends at FACTORY_NET_TIMEOUT, as every network call does.
func TestPendingFetchHasALimit(t *testing.T) {
	w := newWorld(t)
	w.git(w.app, "config", "remote.origin.uploadpack", "sleep 60; git-upload-pack")
	t.Setenv("FACTORY_NET_TIMEOUT", "1")
	w.want(3, []string{"live checks owed: 0"}, []string{"can't fetch main", "git fetch", "in 1s"})
}

func TestUsageAndConfig(t *testing.T) {
	w := newWorld(t)
	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"pending"}, config.Usage, "usage"},
		{[]string{"open", "o/app"}, config.Usage, "usage"},
		{[]string{"pending", "o/else"}, config.NotConfigured, "not in FACTORY_REPOS"},
		{[]string{"pending", "o/none"}, config.Usage, "no deploy train"},
	} {
		if code, out, errs := w.run(c.args...); code != c.code || out != "" || !strings.Contains(errs, c.want) {
			t.Errorf("%v: exit %d, stdout %q, stderr %q; want %d, %q", c.args, code, out, errs, c.code, c.want)
		}
	}
}

func TestReadDeclared(t *testing.T) {
	for name, c := range map[string]struct {
		yaml string
		want error
	}{
		"no block":          {"stages: {}\n", ErrNoTrain},
		"no paths":          {"deploys:\n  - {repo: o/app, environment: dev}\n", ErrRecords},
		"no environment":    {"deploys:\n  - {repo: o/app, paths: [cmd]}\n", ErrRecords},
		"a path outside":    {"deploys:\n  - {repo: o/app, environment: dev, paths: [cmd/../..]}\n", ErrRecords},
		"an absolute path":  {"deploys:\n  - {repo: o/app, environment: dev, paths: [/etc]}\n", ErrRecords},
		"an environment ..": {"deploys:\n  - {repo: o/app, environment: ../x, paths: [cmd]}\n", ErrRecords},
		"not YAML":          {"deploys: [\n", ErrRecords},
		"two entries":       {"deploys:\n  - {repo: o/app, environment: dev, paths: [cmd]}\n  - {repo: O/App, environment: dev, paths: [api]}\n", ErrRecords},
	} {
		t.Run(name, func(t *testing.T) {
			d := t.TempDir()
			write(t, filepath.Join(d, "deploys.yaml"), c.yaml)
			if _, err := ReadDeclared(d, "o/app"); !errors.Is(err, c.want) {
				t.Fatalf("got %v, want %v", err, c.want)
			}
		})
	}
	// The factory's own file declares the pilot.
	d, err := ReadDeclared("../..", "ae-lexs/realtime-messaging-platform")
	if err != nil || d.Environment != "dev" || len(d.Paths) == 0 {
		t.Fatalf("deploys.yaml: %+v, %v", d, err)
	}
	// What its scripts/deploy.sh reads: the images' code and pins, the
	// infrastructure, the manifests, and the scripts it runs.
	for _, p := range []string{"go.mod", "go.sum", "cmd", "internal", "pkg", "proto", "docker", "docker-compose.yaml", "versions.env", "terraform", "k8s",
		"scripts/deploy.sh", "scripts/proto-gen.sh", "scripts/auth-keys.sh", "scripts/schema.sh", "scripts/lib"} {
		if !slices.Contains(d.Paths, p) {
			t.Errorf("deploys.yaml: the pilot's paths lack %s", p)
		}
	}
}
