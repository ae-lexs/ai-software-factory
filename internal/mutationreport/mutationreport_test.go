package mutationreport

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"
)

const sha = "1492375aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"

func golden(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// world fakes git, docker and the tool. The clock moves only when docker runs.
type world struct {
	now      time.Time
	changed  string // the Go files git says changed, each ended by a NUL
	built    string // the ones go list says are built, one a line; every changed one by default
	killCode int
	killSays string
	gitCalls []string
	noParent bool
	noModule bool
	toolErr  error
	modCode  int
	run      func(out io.Writer, dir string) int // the container with the mutants
	setup    time.Duration                       // the download's
	took     time.Duration                       // the mutants'
	hang     bool
	calls    [][]string
	allowed  []time.Duration // what each call's context had left
}

func (w *world) opts() Opts {
	return Opts{
		Now: func() time.Time { return w.now },
		Tool: func(_ context.Context, dir string) (string, error) {
			w.now = w.now.Add(w.setup)
			return filepath.Join(dir, "gremlins"), w.toolErr
		},
		Git: func(_ context.Context, _ string, args ...string) (string, error) {
			w.gitCalls = append(w.gitCalls, strings.Join(args, " "))
			switch {
			case args[0] == "diff" && slices.Contains(args, "--numstat"):
				var b strings.Builder
				for n := range strings.SplitSeq(strings.TrimSuffix(w.changed, "\x00"), "\x00") {
					b.WriteString("1\t0\t" + n + "\x00")
				}
				return b.String(), nil
			case args[0] == "rev-parse" && w.noParent && args[1] == "--verify":
				return "", errors.New("unknown revision")
			case args[0] == "rev-parse":
				return "/repo\n", nil
			case args[0] == "diff":
				return w.changed, nil
			case args[0] == "clone":
				src := args[len(args)-1]
				if err := os.Mkdir(src, 0o700); err != nil || w.noModule {
					return "", err
				}
				return "", os.WriteFile(filepath.Join(src, "go.mod"), []byte("module m\n"), 0o600)
			}
			return "", nil
		},
		Docker: func(ctx context.Context, out io.Writer, args ...string) (int, error) {
			w.calls = append(w.calls, args)
			until, _ := ctx.Deadline()
			w.allowed = append(w.allowed, time.Until(until))
			if args[0] == "kill" {
				_, err := io.WriteString(out, w.killSays)
				return w.killCode, err
			}
			if slices.Contains(args, "download") {
				_, err := io.WriteString(out, "go: no such host\n")
				return w.modCode, err
			}
			w.now = w.now.Add(w.took)
			if w.hang {
				<-ctx.Done()
				return -1, nil
			}
			for _, a := range args {
				if dir, ok := strings.CutSuffix(a, ":/out"); ok {
					built := w.built
					if built == "" {
						built = "/src/" + strings.ReplaceAll(strings.TrimSuffix(w.changed, "\x00"), "\x00", "\n/src/") + "\n"
					}
					if err := os.WriteFile(filepath.Join(dir, "built.txt"), []byte(built), 0o600); err != nil {
						return 125, err
					}
					return w.run(out, dir), nil
				}
			}
			return 125, nil
		},
	}
}

func ended(t *testing.T, code int, report string) func(io.Writer, string) int {
	t.Helper()
	return func(_ io.Writer, dir string) int {
		if report != "" {
			if err := os.WriteFile(filepath.Join(dir, "report.json"), []byte(report), 0o600); err != nil {
				t.Error(err)
			}
		}
		return code
	}
}

func said(code int, text string) func(io.Writer, string) int {
	return func(out io.Writer, _ string) int {
		_, _ = io.WriteString(out, text)
		return code
	}
}

func report(t *testing.T, w *world, args ...string) (int, string, string) {
	t.Helper()
	if w.now.IsZero() {
		w.now = time.Date(2026, 12, 23, 0, 0, 0, 0, time.UTC)
	}
	if w.changed == "" {
		w.changed = "a.go\x00"
	}
	var out, errs bytes.Buffer
	code := Run(t.Context(), append(args, sha), w.opts(), &out, &errs)
	return code, out.String(), errs.String()
}

func wantAll(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, s := range want {
		if !strings.Contains(got, s) {
			t.Errorf("no %q in:\n%s", s, got)
		}
	}
}

func TestFinished(t *testing.T) {
	// The three Go files #232 changed: gremlins read internal/prompt/prompt.go
	// and made no mutant of it (#238).
	w := &world{took: 69 * time.Second, run: ended(t, 0, golden(t, "finished.json")), changed: "internal/iteration/iteration.go\x00internal/mergeeligible/mergeeligible.go\x00internal/prompt/prompt.go\x00"}
	code, out, _ := report(t, w)
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	wantAll(t, out, "**Finished** in 69 s (limit 600 s)", "| 31 | 29 | 2 | 0 | 0 | 0 |",
		"`internal/iteration/iteration.go:488` (INVERT_LOGICAL)\n\n```diff\n-\tif !ok || (word",
		"\n+\tif !ok && (word", "`internal/mergeeligible/mergeeligible.go:392`",
		"\n### Changed, not mutated\n\n- `internal/prompt/prompt.go` (nothing on its changed lines that gremlins changes; this says nothing about its tests)\n")
	for _, s := range []string{"SKIPPED", "No verdict\n", "No mutant could be made", "iteration.go` (", "mergeeligible.go` ("} {
		if strings.Contains(out, s) {
			t.Errorf("%q in:\n%s", s, out)
		}
	}
}

func TestStoppedSaysSoAndListsWhatItHad(t *testing.T) {
	w := &world{took: 600 * time.Second, run: said(124, golden(t, "stopped.txt"))}
	code, out, _ := report(t, w)
	if code != 3 {
		t.Errorf("exit %d, want 3", code)
	}
	wantAll(t, out, "**Stopped at the 600 s limit, so the lists below are incomplete.**", "13 mutants to run had no verdict yet",
		"| 37 | 32 | 5 |", "`internal/netcall/netcall.go:42` (ARITHMETIC_BASE)\n\n```diff\n-\tstopGrace  = 1 * time.Second\n+\tstopGrace  = 1 / time.Second\n```")
	if strings.Contains(out, "Finished") {
		t.Error("a stopped run reads as finished")
	}
	// The container ends itself at its limit, and 20 s later at the latest:
	// killing it from outside before that would lose the result.
	if w.allowed[1] < 620*time.Second {
		t.Errorf("the container is killed after %s", w.allowed[1])
	}
	w = &world{took: 620 * time.Second, run: said(137, golden(t, "stopped.txt"))}
	_, out, _ = report(t, w)
	wantAll(t, out, "**Stopped at the 600 s limit")

	// What isn't built is known however the run ends.
	w = &world{took: 600 * time.Second, run: said(124, golden(t, "stopped.txt")), changed: "a.go\x00a_darwin.go\x00", built: "/src/a.go\n"}
	_, out, _ = report(t, w)
	wantAll(t, out, "- `a_darwin.go` (not built for linux")
}

// A finished run names a changed file that was built and read but got no
// mutant: none at all, or only ones outside the diff. A stopped run doesn't,
// since the file may only be waiting for its turn (#238).
func TestAFileWithNothingToMutateIsNamed(t *testing.T) {
	const js = `{"schema_version":1,"mutants_total":3,"baseline_verified":true,"files":[
{"file_name":"a.go","mutations":[{"type":"A","status":"KILLED","line":3}]},
{"file_name":"b.go","mutations":[{"type":"B","status":"SKIPPED","reason":"not_in_diff","line":9},{"type":"C","status":"SKIPPED","reason":"not_in_diff","line":10}]}],
"diff":{"files":[{"file_name":"a.go","walked":true},{"file_name":"b.go","walked":true},{"file_name":"c.go","walked":true}]}}`
	w := &world{run: ended(t, 0, js), changed: "a.go\x00b.go\x00c.go\x00"}
	code, out, _ := report(t, w)
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	wantAll(t, out, "**Finished**", "| 1 | 1 | 0 | 0 | 0 | 0 |",
		"\n### Changed, not mutated\n\n- `b.go` (nothing on its changed lines that gremlins changes; this says nothing about its tests)\n- `c.go` (nothing on its changed lines that gremlins changes; this says nothing about its tests)\n")
	if strings.Contains(out, "`a.go` (") {
		t.Errorf("named a file that has a mutant:\n%s", out)
	}

	// Stopped: the files it had no verdict on yet aren't named.
	w = &world{took: 600 * time.Second, run: said(124, golden(t, "stopped.txt")), changed: "internal/netcall/netcall.go\x00b.go\x00"}
	code, out, _ = report(t, w)
	if code != 3 {
		t.Errorf("stopped: exit %d, want 3", code)
	}
	if strings.Contains(out, "b.go") || strings.Contains(out, "Changed, not mutated") {
		t.Errorf("a stopped run names a file that may only be waiting:\n%s", out)
	}
}

// The container's limit is whole seconds: a run stopped at it, a fraction
// before what was left, is still stopped and keeps its result.
func TestStoppedAtARoundedLimit(t *testing.T) {
	w := &world{setup: 400 * time.Millisecond, took: 599 * time.Second, run: said(124, golden(t, "stopped.txt"))}
	_, out, _ := report(t, w)
	wantAll(t, out, "**Stopped at the 600 s limit")
	if run := w.calls[1]; run[len(run)-2] != "599" {
		t.Errorf("the container's limit is %s s, want 599", run[len(run)-2])
	}
}

// Each of these gives no result: the section has to say so, with the reason,
// and never a table a reader could take for a clean run.
func TestNotRun(t *testing.T) {
	fin := golden(t, "finished.json")
	for name, tc := range map[string]struct {
		w    *world
		want string
	}{
		"the tool is refused":         {&world{toolErr: errors.New("SHA-256 differs")}, "the tool: SHA-256 differs"},
		"no go.mod":                   {&world{noModule: true}, "no go.mod at its root"},
		"modules can't be downloaded": {&world{modCode: 1}, "exit 1: go: no such host"},
		"the tests fail":              {&world{run: said(1, "--- FAIL: TestX (0.00s)\nok a\nok b\nok c\nok d\nFAIL\nERROR: impossible to execute coverage\n")}, "exit 1: --- FAIL: TestX (0.00s)"},
		"no report":                   {&world{run: ended(t, 0, "")}, "without its report"},
		"a report cut short":          {&world{run: ended(t, 0, fin[:len(fin)/2])}, "can't be read"},
		"another schema":              {&world{run: ended(t, 0, strings.Replace(fin, `"schema_version": 1`, `"schema_version": 2`, 1))}, "shape of its pinned release"},
		"an unknown status":           {&world{run: ended(t, 0, strings.Replace(fin, `"LIVED"`, `"SURVIVED"`, 1))}, `"SURVIVED"`},
		"a total that differs":        {&world{run: ended(t, 0, strings.Replace(fin, `"mutants_total": 33`, `"mutants_total": 34`, 1))}, "says 34 mutants and lists 33"},
		"tests not seen green":        {&world{run: ended(t, 0, strings.Replace(fin, `"baseline_verified": true`, `"baseline_verified": false`, 1))}, "weren't seen green"},
		"no total":                    {&world{run: ended(t, 0, strings.Replace(fin, `"mutants_total": 33`, `"total": 33`, 1))}, "shape of its pinned release"},
		"no diff":                     {&world{run: ended(t, 0, strings.Replace(fin, `"diff": {`, `"other": {`, 1))}, "shape of its pinned release"},
		"no walked":                   {&world{run: ended(t, 0, strings.Replace(fin, `"walked": `, `"seen": `, 1))}, "doesn't say whether it read"},
		"no verdict on any":           {&world{run: ended(t, 19, fin)}, "none got a verdict"},
		"no file in the module":       {&world{run: ended(t, 20, fin)}, "none of the commit's Go files is in the packages of the root module"},
		"stopped before a mutant":     {&world{took: 600 * time.Second, run: said(124, "ok \tm\t1s\nERROR: run interrupted\n")}, "no result"},
		"killed early, out of memory": {&world{took: time.Second, run: said(137, golden(t, "stopped.txt"))}, "exit 137"},
		"failed at the limit":         {&world{took: 600 * time.Second, run: said(1, golden(t, "stopped.txt"))}, "exit 1"},
		"stopped, unknown status":     {&world{took: 600 * time.Second, run: said(124, strings.Replace(golden(t, "stopped.txt"), "        KILLED ", "        BEATEN ", 1))}, `"BEATEN"`},
	} {
		t.Run(name, func(t *testing.T) {
			code, out, _ := report(t, tc.w)
			if code != 3 {
				t.Errorf("exit %d, want 3", code)
			}
			wantAll(t, out, "**Not run**", "This says nothing about the tests", tc.want)
			if strings.Contains(out, "| Mutants |") {
				t.Errorf("a table with no result:\n%s", out)
			}
		})
	}
}

func TestNothingToMutate(t *testing.T) {
	w := &world{changed: "a_test.go\x00dir/b_test.go\x00"}
	code, out, _ := report(t, w)
	if code != 0 || len(w.calls) != 0 {
		t.Errorf("exit %d, %d docker calls", code, len(w.calls))
	}
	wantAll(t, out, "**Nothing to mutate:** the commit adds or changes no line of Go code outside test files.")

	const none = `{"schema_version":1,"mutants_total":0,"baseline_verified":false,"files":null,"diff":{"files":[{"file_name":"a.go","walked":true}]}}`
	code, out, _ = report(t, &world{run: ended(t, 0, none)})
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	wantAll(t, out, "No mutant could be made", "says nothing about their tests")
}

// Everything that isn't a plain catch is named: a line no test runs, a mutant
// without a verdict, one the tool skipped, a changed file with no mutant made.
// The file list is as gremlins v0.10.1 writes it: walked is true for a file it
// saw and left out because it isn't built (#237 review 1 F2).
func TestEveryGapIsNamed(t *testing.T) {
	const js = `{"schema_version":1,"mutants_total":8,"baseline_verified":true,"files":[{"file_name":"a.go","mutations":[
{"type":"A","status":"NOT COVERED","line":3},{"type":"B","status":"TIMED OUT","line":4},{"type":"C","status":"SKIPPED","reason":"excluded","line":5},
{"type":"D","status":"NOT VIABLE","line":6},{"type":"E","status":"SKIPPED","reason":"not_in_diff","line":7},
{"type":"F","status":"RUN TIMED OUT","line":8},{"type":"G","status":"ERRORED","line":9},{"type":"H","status":"FLAKY","line":10}]}],
"diff":{"files":[{"file_name":"a.go","walked":true},{"file_name":"a_darwin.go","walked":true},{"file_name":"nested/n.go","walked":false},{"file_name":"c.go","walked":false}]}}`
	w := &world{run: ended(t, 0, js), changed: "a.go\x00a_darwin.go\x00nested/n.go\x00b.go\x00c.go\x00", built: "/src/a.go\n/src/b.go\n/src/c.go\n/src/same.go\n"}
	_, out, _ := report(t, w)
	wantAll(t, out, "| 7 | 0 | 0 | 1 | 1 | 5 |", "- `a.go:3` (A)", "- `a.go:4` (B, timed out)", "- `a.go:5` (C, skipped (excluded))",
		"- `a.go:8` (F, run timed out)", "- `a.go:9` (G, errored)", "- `a.go:10` (H, flaky)",
		"\n### Changed, not mutated\n\n- `a_darwin.go` (not built for linux, or not in the root module's packages)\n- `nested/n.go` (not built for linux, or not in the root module's packages)\n- `b.go` (gremlins didn't read it)\n- `c.go` (gremlins didn't read it)\n")
	if strings.Contains(out, "a.go:7") || strings.Contains(out, "same.go") {
		t.Errorf("named what it shouldn't:\n%s", out)
	}
}

// A context line that starts with a sign isn't a changed line, and a fence in
// the code doesn't end the block.
func TestSurvivorsLines(t *testing.T) {
	const text = "         LIVED X at a.go:3:1 [a.go:f:X#1]\n" +
		"          - context\n         -\ta```b\n         +\tc\n          + context\n1/2 · 0m30s · killed 0\n"
	r, err := parseText(text)
	if err != nil {
		t.Fatal(err)
	}
	if m := r.mutants[0]; m.before != "\ta```b" || m.after != "\tc" || r.unreached != 1 {
		t.Errorf("got %+v, unreached %d", m, r.unreached)
	}
	wantAll(t, r.section(), "\n````diff\n-\ta```b\n+\tc\n````\n")
	if r, err = parseText("        KILLED X at a.go:3:1 [a.go:f:X#1]\n"); err != nil || r.unreached != -1 {
		t.Errorf("with no progress line: unreached %d, %v", r.unreached, err)
	}
	wantAll(t, r.section(), "How many mutants were left isn't known")
	if r, err = parseText("        KILLED X at a.go:3:1 [a.go:f:X#1]\n1/1 · 0m30s · killed 1\n"); err != nil || r.unreached != 0 {
		t.Errorf("all had a verdict: unreached %d, %v", r.unreached, err)
	}
	wantAll(t, r.section(), "0 mutants to run had no verdict yet")
}

func TestSectionOrderAndMissingLines(t *testing.T) {
	r := result{mutants: []mutant{{file: "b.go", line: 1, kind: "K", status: statusLived}, {file: "a.go", line: 9, kind: "K", status: statusLived}, {file: "a.go", line: 2, kind: "K", status: statusLived, after: "x"}}}
	r.sort()
	got := r.section()
	a2, a9, b1 := strings.Index(got, "`a.go:2`"), strings.Index(got, "`a.go:9`"), strings.Index(got, "`b.go:1`")
	if a2 < 0 || a9 < a2 || b1 < a9 {
		t.Errorf("not by file and line:\n%s", got)
	}
	if strings.Count(got, "```diff") != 1 {
		t.Errorf("want one diff, for the one survivor with a line:\n%s", got)
	}
}

// Mutated code runs without a network, with nothing mounted writable but this
// run's folder and the build cache; the container that has a network runs none
// of the repo's code.
func TestContainers(t *testing.T) {
	w := &world{run: ended(t, 0, golden(t, "finished.json"))}
	report(t, w, "--limit", "90")
	if len(w.calls) != 2 {
		t.Fatalf("%d docker calls", len(w.calls))
	}
	mod, run := strings.Join(w.calls[0], " "), strings.Join(w.calls[1], " ")
	if !strings.HasSuffix(mod, Image+" timeout -k 20 90 go mod download") || !strings.Contains(mod, "/src:/src:ro") {
		t.Errorf("the download: %s", mod)
	}
	wantAll(t, run, "--rm ", "--init ", "GOTOOLCHAIN=local ", "timeout -s TERM -k 20 ", "--network none ", "--platform linux/"+runtime.GOARCH+" ", modVolume+":/go/pkg/mod:ro ", "/src:/in:ro ", "/gremlins:/tool/gremlins:ro ",
		" "+Image+" sh -c ", " sh 90 "+sha, "--config /tool/gremlins.yaml", "--cross-package --coverpkg ./...")
	var writable []string
	for i, a := range w.calls[1] {
		if a == "-v" && !strings.HasSuffix(w.calls[1][i+1], ":ro") {
			writable = append(writable, w.calls[1][i+1])
		}
	}
	if len(writable) != 2 || writable[0] != buildVolume+":/root/.cache/go-build" || !strings.HasSuffix(writable[1], "/out:/out") {
		t.Errorf("writable mounts: %v", writable)
	}
	if w.allowed[0] < 165*time.Second { // its own 90 s, the kill's 20 s and a minute, less this test's time
		t.Errorf("the download is killed after %s", w.allowed[0])
	}
	if !slices.Contains(w.gitCalls, "fetch --quiet origin "+sha) {
		t.Errorf("a commit no branch holds isn't fetched: %q", w.gitCalls)
	}
	if strings.Contains(run, "docker.sock") || strings.Contains(run, "--privileged") {
		t.Error("the container can reach the host")
	}
}

// Stopping the docker client leaves its container running, so it is killed by
// its name.
func TestInterruptKillsTheContainer(t *testing.T) {
	w := &world{hang: true, changed: "a.go\x00", now: time.Now()}
	ctx, cancel := context.WithCancel(t.Context())
	o := w.opts()
	docker := o.Docker
	o.Docker = func(c context.Context, out io.Writer, args ...string) (int, error) {
		if strings.Contains(strings.Join(args, " "), "--network none") {
			cancel()
		}
		return docker(c, out, args...)
	}
	var out bytes.Buffer
	if code := Run(ctx, []string{sha}, o, &out, io.Discard); code != 3 {
		t.Errorf("exit %d, want 3", code)
	}
	last := w.calls[len(w.calls)-1]
	name := w.calls[1][slices.Index(w.calls[1], "--name")+1]
	if !slices.Equal(last, []string{"kill", name}) {
		t.Errorf("last docker call %v, want kill %s", last, name)
	}
	if left := w.allowed[len(w.allowed)-1]; left < 10*time.Second {
		t.Errorf("the kill has %s", left)
	}
	wantAll(t, out.String(), "**Not run**", "interrupted; the container was killed")
}

// A kill that failed isn't reported as done; a container that had ended by
// itself is no failure.
func TestKillThatFails(t *testing.T) {
	for says, want := range map[string]string{
		"Error response from daemon: permission denied\n":          "couldn't be killed: exit 1: Error response from daemon: permission denied",
		"Error response from daemon: No such container: x\n":       "interrupted; the container was killed",
		"Error response from daemon: container x is not running\n": "interrupted; the container was killed",
	} {
		w := &world{hang: true, changed: "a.go\x00", now: time.Now(), killCode: 1, killSays: says}
		ctx, cancel := context.WithCancel(t.Context())
		o := w.opts()
		docker := o.Docker
		o.Docker = func(c context.Context, out io.Writer, args ...string) (int, error) {
			if strings.Contains(strings.Join(args, " "), "--network none") {
				cancel()
			}
			return docker(c, out, args...)
		}
		var out bytes.Buffer
		if code := Run(ctx, []string{sha}, o, &out, io.Discard); code != 3 {
			t.Errorf("exit %d, want 3", code)
		}
		wantAll(t, out.String(), want)
	}
}

// With the real git: what counts as a changed Go line, from the repo's top
// folder and from one below it (#237 review 1 F1). The tool is refused, so a
// commit with something to mutate gets that far and no further.
func TestWhatCountsAsChanged(t *testing.T) {
	repo := t.TempDir()
	o := New()
	git := func(args ...string) string {
		t.Helper()
		out, err := o.Git(t.Context(), repo, append([]string{"-c", "user.name=fixture", "-c", "user.email=fixture@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		if err != nil {
			t.Fatal(err)
		}
		return strings.TrimSpace(out)
	}
	write := func(name, text string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(repo, name)), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(repo, name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() string {
		t.Helper()
		git("add", "-A")
		git("commit", "-q", "-m", "x")
		return git("rev-parse", "HEAD")
	}
	git("init", "-q")
	write("docs/notes.md", "x\n")
	write("a.go", "package m\n\nfunc A() int { return 1 }\n\nfunc B() int { return 2 }\n")
	write("quiet.go", "package m\n")
	write(".gitattributes", "quiet.go -diff\n")
	commit()
	const refused = "the tool: refused here"
	const nothing = "**Nothing to mutate:**"
	want := map[string]string{}
	write("a.go", "package m\n\nfunc A() int { return 3 }\n\nfunc B() int { return 2 }\n")
	want[commit()] = refused
	write("quiet.go", "package m\n\nfunc Q() int { return 1 }\n")
	want[commit()] = refused
	write("a.go", "package m\n\nfunc A() int { return 3 }\n")
	want[commit()] = nothing // lines only removed
	git("mv", "a.go", "b.go")
	want[commit()] = nothing // only renamed
	write("b_test.go", "package m\n")
	want[commit()] = nothing
	if err := os.Remove(filepath.Join(repo, "b.go")); err != nil {
		t.Fatal(err)
	}
	want[commit()] = nothing // only deleted

	o.Tool = func(context.Context, string) (string, error) { return "", errors.New("refused here") }
	for commit, w := range want {
		for _, dir := range []string{repo, filepath.Join(repo, "docs")} {
			var out bytes.Buffer
			Run(t.Context(), []string{"--repo", dir, commit}, o, &out, io.Discard)
			if !strings.Contains(out.String(), w) {
				t.Errorf("%s from %s: no %q in:\n%s", git("log", "-1", "--stat", "--format=", commit), filepath.Base(dir), w, out.String())
			}
		}
	}
}

// The section goes into a public file, so a reason holds no path of this
// machine.
func TestNoLocalPathInTheReason(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	_, out, _ := report(t, &world{toolErr: errors.New("open " + home + "/.cache/x: and /repo/y")})
	wantAll(t, out, "open ~/.cache/x: and REPO/y")
	_, out, _ = report(t, &world{run: ended(t, 0, "")})
	wantAll(t, out, "SCRATCH/out/report.json")
	if strings.Contains(out, os.TempDir()) {
		t.Errorf("a local path:\n%s", out)
	}
}

func TestUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"HEAD"}, {sha[:39]}, {sha, sha}, {"--limit", "0", sha}, {"--limit", "601", sha}, {"--limit", "x", sha}, {"--fast", sha}} {
		var out bytes.Buffer
		w := &world{}
		if code := Run(t.Context(), args, w.opts(), &out, io.Discard); code != 2 || out.Len() != 0 {
			t.Errorf("%v: exit %d, stdout %q", args, code, out.String())
		}
	}
	for _, n := range []string{"1", "600"} {
		if code, _, _ := report(t, &world{changed: "a_test.go\x00"}, "--limit", n); code != 0 {
			t.Errorf("--limit %s: exit %d", n, code)
		}
	}
	if code, out, errs := report(t, &world{noParent: true}); code != 2 || out != "" || !strings.Contains(errs, "isn't a commit with a parent") {
		t.Errorf("no such commit: exit %d, stdout %q, stderr %q", code, out, errs)
	}
}

func archive(t *testing.T, name, body string) []byte {
	t.Helper()
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	tw := tar.NewWriter(zw)
	for _, f := range [][2]string{{"README.md", "x"}, {name, body}} {
		if err := tw.WriteHeader(&tar.Header{Name: f[0], Typeflag: tar.TypeReg, Mode: 0o755, Size: int64(len(f[1]))}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.WriteString(tw, f[1]); err != nil {
			t.Fatal(err)
		}
	}
	if err := errors.Join(tw.Close(), zw.Close()); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestFetchUsesOnlyThePinnedArchive(t *testing.T) {
	good := archive(t, "gremlins", "the tool")
	serve, hits := good, 0
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, req *http.Request) {
		hits++
		if req.URL.Path != "/gremlins_"+Version+"_linux_arm64.tar.gz" {
			rw.WriteHeader(http.StatusNotFound)
			return
		}
		_, _ = rw.Write(serve)
	}))
	defer srv.Close()
	src := source{base: srv.URL + "/", sums: map[string]string{"arm64": sum(good), "amd64": sum(good)}}
	cache := filepath.Join(t.TempDir(), "tools")
	kept := filepath.Join(cache, "gremlins_"+Version+"_linux_arm64.tar.gz")
	get := func() error {
		t.Helper()
		dir := t.TempDir()
		p, err := fetch(t.Context(), src, "arm64", cache, dir)
		b, rerr := os.ReadFile(filepath.Join(dir, "gremlins"))
		if err == nil && (rerr != nil || string(b) != "the tool" || p != filepath.Join(dir, "gremlins")) {
			t.Errorf("got %q at %s, %v", b, p, rerr)
		}
		if err != nil && rerr == nil {
			t.Error("refused, and wrote the binary anyway")
		}
		return err
	}

	serve = archive(t, "gremlins", "another tool")
	if err := get(); err == nil || !strings.Contains(err.Error(), "not the pinned") {
		t.Errorf("another archive: %v", err)
	}
	if _, err := os.Stat(kept); err == nil {
		t.Error("the refused archive was kept")
	}
	serve = good
	if err := get(); err != nil {
		t.Fatal(err)
	}
	if err := get(); err != nil || hits != 2 {
		t.Errorf("from the cache: %v, %d downloads", err, hits)
	}
	if err := os.WriteFile(kept, archive(t, "gremlins", "changed later"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := get(); err != nil || hits != 3 {
		t.Errorf("a changed cache: %v, %d downloads", err, hits)
	}
	if _, err := fetch(t.Context(), src, "amd64", cache, t.TempDir()); err == nil || !strings.Contains(err.Error(), "404") {
		t.Errorf("a missing release: %v", err)
	}
	if _, err := fetch(t.Context(), src, "riscv64", cache, t.TempDir()); err == nil {
		t.Error("an architecture with no pin was fetched")
	}
}

func TestThePins(t *testing.T) {
	mk, err := os.ReadFile(filepath.Join("..", "..", "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mk), "\nGO_IMAGE := "+Image+"\n") {
		t.Errorf("Image isn't the Makefile's GO_IMAGE")
	}
	for _, arch := range []string{"amd64", "arm64"} {
		if len(releases.sums[arch]) != 64 {
			t.Errorf("no SHA-256 for %s", arch)
		}
	}
	if !strings.HasSuffix(releases.base, "/v"+Version+"/") {
		t.Errorf("the download isn't version %s: %s", Version, releases.base)
	}
}

// git's own format: a rename's old and new name follow its counts.
func TestChangedReadsRenames(t *testing.T) {
	for _, tc := range []struct {
		out, err string
		want     []string
	}{
		{"1\t0\tz.txt\x003\t1\t\x00old.go\x00new.go\x000\t2\tless.go\x002\t0\tx_test.go\x001\t1\tb.go\x00", "", []string{"new.go", "b.go"}},
		{"", "", nil},
		{"1\t0\ta.go\x001\t0\t\x00old.go\x00", "ended inside a rename", nil},
		{"1\t0\ta.go\x00what\x00", `can't read: "what"`, nil},
	} {
		r := run{o: Opts{Git: func(context.Context, string, ...string) (string, error) { return tc.out, nil }}}
		got, err := r.changed(t.Context())
		if !slices.Equal(got, tc.want) || (err == nil) != (tc.err == "") || (err != nil && !strings.Contains(err.Error(), tc.err)) {
			t.Errorf("%q: %q, %v", tc.out, got, err)
		}
	}
}

func TestPublicKeepsWhatIsNoPath(t *testing.T) {
	r := run{repo: "/", tmp: ""}
	if got := r.public("a / b: /x"); got != "a / b: /x" {
		t.Errorf("got %q", got)
	}
	r.repo = "/x/app"
	if got := r.public("/x/app: /x/app/a.go, /x/apple, /x/app"); got != "REPO: REPO/a.go, /x/apple, REPO" {
		t.Errorf("got %q", got)
	}
}
