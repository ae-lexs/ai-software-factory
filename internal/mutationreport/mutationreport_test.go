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
	changed  string // git diff's answer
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
			switch {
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
				return 0, nil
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
	w := &world{took: 69 * time.Second, run: ended(t, 0, golden(t, "finished.json"))}
	code, out, _ := report(t, w)
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	wantAll(t, out, "**Finished** in 69 s (limit 600 s)", "| 31 | 29 | 2 | 0 | 0 | 0 |",
		"`internal/iteration/iteration.go:488` (INVERT_LOGICAL)\n\n```diff\n-\tif !ok || (word",
		"\n+\tif !ok && (word", "`internal/mergeeligible/mergeeligible.go:392`")
	for _, s := range []string{"SKIPPED", "No verdict\n", "No mutant could be made"} {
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
		"no verdict on any":           {&world{run: ended(t, 19, fin)}, "none got a verdict"},
		"no file for linux":           {&world{run: ended(t, 20, fin)}, "aren't built for linux"},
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
	wantAll(t, out, "**Nothing to mutate:**")

	const none = `{"schema_version":1,"mutants_total":0,"baseline_verified":false,"files":null,"diff":{"files":[{"file_name":"a.go","walked":true}]}}`
	code, out, _ = report(t, &world{run: ended(t, 0, none)})
	if code != 0 {
		t.Errorf("exit %d", code)
	}
	wantAll(t, out, "No mutant could be made", "says nothing about their tests")
}

// Everything that isn't a plain catch is named: a line no test runs, a mutant
// without a verdict, one the tool skipped, a file not built for linux.
func TestEveryGapIsNamed(t *testing.T) {
	const js = `{"schema_version":1,"mutants_total":5,"baseline_verified":true,"files":[{"file_name":"a.go","mutations":[
{"type":"A","status":"NOT COVERED","line":3},{"type":"B","status":"TIMED OUT","line":4},{"type":"C","status":"SKIPPED","reason":"excluded","line":5},
{"type":"D","status":"NOT VIABLE","line":6},{"type":"E","status":"SKIPPED","reason":"not_in_diff","line":7}]}],
"diff":{"files":[{"file_name":"a.go","walked":true},{"file_name":"a_darwin.go","walked":false},{"file_name":"a_test.go","walked":false}]}}`
	_, out, _ := report(t, &world{run: ended(t, 0, js)})
	wantAll(t, out, "| 4 | 0 | 0 | 1 | 1 | 2 |", "- `a.go:3` (A)", "- `a.go:4` (B, timed out)", "- `a.go:5` (C, skipped (excluded))", "not built for linux\n\n- `a_darwin.go`\n")
	if strings.Contains(out, "a.go:7") || strings.Contains(out, "a_test.go") {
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
	if !strings.HasSuffix(mod, Image+" go mod download") || !strings.Contains(mod, "/src:/src:ro") {
		t.Errorf("the download: %s", mod)
	}
	wantAll(t, run, "--rm ", "--network none ", "--platform linux/"+runtime.GOARCH+" ", modVolume+":/go/pkg/mod:ro ", "/src:/in:ro ", "/gremlins:/tool/gremlins:ro ",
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
