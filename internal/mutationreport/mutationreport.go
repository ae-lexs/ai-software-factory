// Package mutationreport is `factory mutation-report` (factory#83): the
// mutants of a merge's changed Go lines that the tests let through, as a
// section for the verify report. It reports and never judges: no threshold.
// What it must never do is read as clean when it didn't finish (K1).
package mutationreport

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// Image is where the mutants run: the Makefile's GO_IMAGE (a test holds
	// the two together).
	Image = "golang:1.26.11@sha256:dd1390438221f8eeb6ac8d2c298a22a55a7212a09d2e66bee100f6103e036d62"
	// Limit is the whole run's, from the download to the last mutant
	// (MVP-REQUIREMENTS Q7).
	Limit = 10 * time.Minute

	// After SIGTERM gremlins ends its test processes; then it is killed.
	killGrace = 20 * time.Second
	// The container gets this long past its own limit before it is killed.
	outerGrace = 60 * time.Second

	modVolume   = "factory-mutation-mod"
	buildVolume = "factory-mutation-build"
)

// Exit codes.
const (
	complete   = 0 // the report holds every mutant, or there was nothing to mutate
	usage      = 2
	incomplete = 3 // the section says what is missing: stopped at the limit, or not run
)

// Help is the contract, printed by --help.
const Help = `usage: scripts/mutation-report.sh [--repo DIR] [--limit SECONDS] SHA

The mutation report of one merge, for the verify report (factory#83). It
mutates the Go lines that commit SHA (40 hex digits) of the repo at DIR, or of
the one DIR is in (the current folder's, by default), added or changed against
its first parent, one small change at a time, and runs the tests that reach each. A mutant that no test
fails on survived: the tests don't check what that line does. The section goes
to stdout; the tool's own output goes to stderr.

There is no threshold: a surviving mutant never fails verify.

  --limit SECONDS  1 to 600 (the default): the whole run, download included. At
                   the limit the run stops and the section says so, with what
                   it had

The tool is gremlins, one release, its linux binary pinned by version and
SHA-256 in internal/mutationreport/tool.go. The archive is kept in
~/.cache/ai-software-factory/tools and checked before every use; an upgrade is
its own pull request.

Mutants run only in a container: the pinned Go image, no network, on a copy of
a scratch clone. Nothing else of this machine is mounted but the tool, the
folder its report goes to, and two Docker volumes that hold only this command's
module and build caches. The modules are downloaded first, by a container that
runs none of the repo's code.

Not mutated: test files, and changed files that aren't built for linux (another
system's, or behind a build tag) or aren't in a package of the module at the
repo's root. The section names each of those but the test files. A finished
section also names a changed file gremlins didn't read, and one it read whose
changed lines hold nothing it changes (that says nothing about its tests); a
stopped one doesn't, as such a file may only be waiting for its turn. A test that
fails in the container fails the run: "not run".

The containers get half the usual share of the CPU when others want it. They
have no memory or process limit.

Exit 0: finished, or nothing to mutate. Exit 3: the section is incomplete: it
was stopped, or not run, and says why; also when the binary isn't this clone's
pin (then nothing is on stdout). Exit 2: usage, or SHA isn't a commit with a
parent. None of them holds verify back.
`

// Opts are what Run needs from outside; New gives the real ones.
type Opts struct {
	// Git runs git in dir and returns its stdout.
	Git func(ctx context.Context, dir string, args ...string) (string, error)
	// Docker runs docker with its output on out and returns its exit code; an
	// error means it couldn't be started.
	Docker func(ctx context.Context, out io.Writer, args ...string) (int, error)
	// Tool writes the verified gremlins binary into dir and returns its path.
	Tool func(ctx context.Context, dir string) (string, error)
	// Now is the clock.
	Now func() time.Time
}

// New is the real git and docker, and the pinned release.
func New() Opts {
	return Opts{
		Git: func(ctx context.Context, dir string, args ...string) (string, error) {
			cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...) //nolint:gosec // G204: git, arguments as words
			var out, errs bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errs
			if err := cmd.Run(); err != nil {
				return "", fmt.Errorf("git %s: %w: %s", args[0], err, strings.TrimSpace(errs.String()))
			}
			return out.String(), nil
		},
		Docker: func(ctx context.Context, out io.Writer, args ...string) (int, error) {
			cmd := exec.CommandContext(ctx, "docker", args...) //nolint:gosec // G204: docker, arguments as words
			cmd.Stdout, cmd.Stderr = out, out
			err := cmd.Run()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return ee.ExitCode(), nil
			}
			return 0, err
		},
		Tool: func(ctx context.Context, dir string) (string, error) {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", err
			}
			return fetch(ctx, releases, runtime.GOARCH, filepath.Join(home, ".cache", "ai-software-factory", "tools"), dir)
		},
		Now: time.Now,
	}
}

var shaRE = regexp.MustCompile(`^[0-9a-f]{40}$`)

// Run is factory mutation-report.
func Run(ctx context.Context, args []string, o Opts, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("mutation-report", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	repo := fs.String("repo", ".", "")
	secs := fs.Int("limit", int(Limit/time.Second), "")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 || !shaRE.MatchString(fs.Arg(0)) ||
		*secs < 1 || *secs > int(Limit/time.Second) {
		fmt.Fprint(stderr, Help)
		return usage
	}
	r := run{o: o, sha: fs.Arg(0), start: o.Now(), limit: time.Duration(*secs) * time.Second, log: stderr}
	// The top folder, and only that from here on: git diff names files, and a
	// path spec matches them, from the folder it runs in (#237 review 1 F1).
	top, err := o.Git(ctx, *repo, "rev-parse", "--show-toplevel")
	if err != nil {
		fmt.Fprintf(stderr, "mutation-report: %s isn't in a git repo's folder: %v\n", *repo, err)
		return usage
	}
	r.repo = strings.TrimSuffix(top, "\n")
	// ^1 is there only for a commit with a parent.
	if _, err = o.Git(ctx, r.repo, "rev-parse", "--verify", "--quiet", r.sha+"^1^{commit}"); err != nil {
		fmt.Fprintf(stderr, "mutation-report: %s isn't a commit with a parent in %s: %v\n", r.sha, r.repo, err)
		return usage
	}
	res, err := r.report(ctx)
	if err != nil {
		res = result{notRun: r.public(err.Error())}
	}
	res.sha, res.limit, res.took = r.sha, r.limit, o.Now().Sub(r.start)
	fmt.Fprint(stdout, res.section())
	if res.notRun != "" || res.stopped {
		return incomplete
	}
	return complete
}

type run struct {
	o         Opts
	repo, sha string
	start     time.Time
	limit     time.Duration
	log       io.Writer
	tmp       string // this run's scratch folder
}

// public is s without this machine's paths: the section goes into a public
// file.
func (r *run) public(s string) string {
	home, err := os.UserHomeDir()
	if err != nil {
		home = ""
	}
	for _, p := range [][2]string{{r.tmp, "SCRATCH"}, {r.repo, "REPO"}, {home, "~"}} {
		if p[0] != "" && p[0] != "/" {
			// A whole path name: /x/app isn't in /x/apple.
			s = regexp.MustCompile(regexp.QuoteMeta(p[0])+`([^\w.-]|$)`).ReplaceAllString(s, p[1]+"$1")
		}
	}
	return s
}

// left is what remains of the limit.
func (r *run) left() time.Duration { return r.limit - r.o.Now().Sub(r.start) }

// report runs the mutants. An error is a run that gave no result.
func (r *run) report(ctx context.Context) (result, error) {
	changed, err := r.changed(ctx)
	if err != nil {
		return result{}, err
	}
	if len(changed) == 0 {
		return result{nothing: true}, nil
	}

	tmp, err := os.MkdirTemp("", "mutation-report-")
	if err != nil {
		return result{}, err
	}
	defer os.RemoveAll(tmp)                                //nolint:errcheck // a temp folder of this run
	if tmp, err = filepath.EvalSymlinks(tmp); err != nil { // macOS: /var is a symlink, and docker mounts real paths
		return result{}, err
	}
	r.tmp = tmp
	setup, cancel := context.WithTimeout(ctx, r.left())
	defer cancel()
	tool, err := r.o.Tool(setup, tmp)
	if err != nil {
		return result{}, fmt.Errorf("the tool: %w", err)
	}
	src, out := filepath.Join(tmp, "src"), filepath.Join(tmp, "out")
	if err = os.Mkdir(out, 0o700); err != nil {
		return result{}, err
	}
	// An empty config: a .gremlins.yaml in the repo can't leave files out.
	config := filepath.Join(tmp, "gremlins.yaml")
	if err = os.WriteFile(config, nil, 0o600); err != nil {
		return result{}, err
	}
	if _, err = r.o.Git(setup, tmp, "clone", "--quiet", "--no-checkout", r.repo, src); err != nil {
		return result{}, err
	}
	// The clone has the branches; a merge commit no branch holds is fetched.
	if _, err = r.o.Git(setup, src, "fetch", "--quiet", "origin", r.sha); err != nil {
		return result{}, err
	}
	if _, err = r.o.Git(setup, src, "checkout", "--quiet", "--detach", r.sha); err != nil {
		return result{}, err
	}
	if _, err = os.Stat(filepath.Join(src, "go.mod")); err != nil {
		return result{}, errors.New("the repo has no go.mod at its root")
	}
	// gremlins reads git diff's text, which leaves out a file the repo's
	// .gitattributes marks -diff. This file comes before those.
	attrs := filepath.Join(src, ".git", "info", "attributes")
	if err = os.MkdirAll(filepath.Dir(attrs), 0o700); err != nil {
		return result{}, err
	}
	if err = os.WriteFile(attrs, []byte("*.go diff\n"), 0o600); err != nil {
		return result{}, err
	}

	var said bytes.Buffer
	log := io.MultiWriter(&said, r.log)
	// timeout(1) gets whole seconds. It ends the download even if this
	// command, or its kill, doesn't.
	left := max(r.left().Truncate(time.Second), time.Second)
	code, err := r.container(ctx, log, left+killGrace+outerGrace, "mod", []string{
		"-v", modVolume + ":/go/pkg/mod", "-v", src + ":/src:ro", "-w", "/src",
	}, "timeout", "-k", "20", strconv.Itoa(seconds(left)), "go", "mod", "download")
	if err != nil || code != 0 {
		return result{}, fmt.Errorf("the modules couldn't be downloaded: %s", because(code, err, said.String()))
	}
	if left = r.left().Truncate(time.Second); left < time.Second {
		return result{}, fmt.Errorf("the limit of %d s passed before the first mutant", seconds(r.limit))
	}

	said.Reset()
	began := r.o.Now()
	code, err = r.container(ctx, log, left+killGrace+outerGrace, "run", []string{
		"--network", "none",
		"-v", modVolume + ":/go/pkg/mod:ro", "-v", buildVolume + ":/root/.cache/go-build",
		"-v", tool + ":/tool/gremlins:ro", "-v", config + ":/tool/gremlins.yaml:ro",
		"-v", src + ":/in:ro", "-v", out + ":/out",
		"-e", "GOMAXPROCS=3", // leaves the machine some room
	}, "sh", "-c", script, "sh", strconv.Itoa(seconds(left)), r.sha)
	if err != nil {
		return result{}, fmt.Errorf("docker: %w", err)
	}
	var res result
	switch {
	case code == noVerdict:
		return result{}, errors.New("mutants ran, but none got a verdict: each one timed out, errored or didn't compile")
	case code == noFile:
		return result{}, errors.New("none of the commit's Go files is in the packages of the root module")
	case code == 0:
		b, rerr := os.ReadFile(filepath.Join(out, "report.json")) //nolint:gosec // G304: this run's own folder
		if rerr != nil {
			return result{}, fmt.Errorf("gremlins ended (exit %d) without its report: %w", code, rerr)
		}
		res, err = parseJSON(b)
		if err != nil {
			return result{}, err
		}
	case r.o.Now().Sub(began) >= left && (code == timedOut || code == killed):
		res, err = parseText(said.String())
		if err != nil {
			return result{}, err
		}
	default:
		return result{}, errors.New("the run failed: " + because(code, nil, said.String()))
	}
	b, err := os.ReadFile(filepath.Join(out, "built.txt")) //nolint:gosec // G304: this run's own folder
	if err != nil {
		return result{}, fmt.Errorf("the list of built files: %w", err)
	}
	res.gaps(changed, strings.Split(string(b), "\n"))
	return res, nil
}

// changed is the Go files, tests left out, that the commit added lines to or
// changed lines of. As gremlins' own git diff does, it follows renames, so a
// file that only moved isn't here; --text counts a file .gitattributes hides.
func (r *run) changed(ctx context.Context) ([]string, error) {
	out, err := r.o.Git(ctx, r.repo, "diff", "--numstat", "-z", "--find-renames", "--text", "--no-ext-diff", "--no-textconv", "--no-relative", r.sha+"^1", r.sha)
	if err != nil {
		return nil, err
	}
	var names []string
	fields := strings.Split(strings.TrimSuffix(out, "\x00"), "\x00")
	for i := 0; i < len(fields) && out != ""; i++ {
		// added, removed and the name; for a rename the name is empty, and the
		// old and the new one follow.
		f := strings.SplitN(fields[i], "\t", 3)
		if len(f) != 3 {
			return nil, fmt.Errorf("git diff --numstat gave a line this can't read: %q", fields[i])
		}
		name := f[2]
		if name == "" {
			if i += 2; i >= len(fields) {
				return nil, errors.New("git diff --numstat ended inside a rename")
			}
			name = fields[i]
		}
		if f[0] != "0" && strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			names = append(names, name)
		}
	}
	return names, nil
}

// Exit codes of the container: gremlins' own 19 and 20 (nothing judged), and
// timeout(1)'s at the limit.
const (
	noVerdict = 19
	noFile    = 20
	timedOut  = 124
	killed    = 137
)

// The mutants run on a copy inside the container, so whatever a mutant writes
// or deletes is the container's. go list names the files that are built: gremlins
// passes over the others without a word. --cross-package and --coverpkg count
// the tests of other packages. All of it is under the limit.
const script = `set -e
cp -R /in /src && cd /src
git config --global --add safe.directory '*'
exec timeout -s TERM -k 20 "$1" sh -c 'set -e
go list -f "{{\$d := .Dir}}{{range .GoFiles}}{{\$d}}/{{.}}
{{end}}{{range .CgoFiles}}{{\$d}}/{{.}}
{{end}}" ./... >/out/built.txt
exec /tool/gremlins unleash --config /tool/gremlins.yaml \
  --diff "$1^1" --workers 3 --cross-package --coverpkg ./... \
  --output-diff-statuses l --output /out/report.json ./...' sh "$2"`

// container runs one container of the pinned image, and kills it by name when
// limit passes or ctx ends: stopping the docker client leaves it running.
func (r *run) container(ctx context.Context, log io.Writer, limit time.Duration, name string, opts []string, command ...string) (int, error) {
	name = fmt.Sprintf("factory-mutation-%s-%d-%d", name, os.Getpid(), r.start.UnixNano())
	args := append([]string{"run", "--rm", "--init", "--name", name, "--platform", "linux/" + runtime.GOARCH,
		"--cpu-shares", "512", // half the usual weight, only when others want the CPU
		"-e", "GOTOOLCHAIN=local", "-e", "GOFLAGS=-buildvcs=false"}, opts...)
	args = append(append(args, Image), command...)
	bounded, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	code, err := r.o.Docker(bounded, log, args...)
	if bounded.Err() != nil {
		clean, done := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer done()
		var why bytes.Buffer
		kcode, kerr := r.o.Docker(clean, &why, "kill", name)
		// It may have ended by itself in between.
		gone := strings.Contains(why.String(), "No such container") || strings.Contains(why.String(), "is not running")
		if kerr != nil || (kcode != 0 && !gone) {
			return code, fmt.Errorf("the container %s couldn't be killed: %s", name, because(kcode, kerr, why.String()))
		}
		if ctx.Err() != nil {
			return code, errors.New("interrupted; the container was killed")
		}
		return code, fmt.Errorf("no end within %d s; killed", seconds(limit))
	}
	return code, err
}

// because is why a command gave no result: the tests that failed, if it names
// any, or its last lines.
func because(code int, err error, said string) string {
	if err != nil {
		return err.Error()
	}
	var failed, last []string
	for _, l := range strings.Split(said, "\n") {
		if l = strings.TrimSpace(l); l == "" {
			continue
		}
		last = append(last, l)
		if strings.HasPrefix(l, "--- FAIL: ") {
			failed = append(failed, l)
		}
	}
	if len(failed) > 0 {
		last = failed
	}
	return fmt.Sprintf("exit %d: %s", code, strings.Join(last[max(0, len(last)-5):], " / "))
}

func seconds(d time.Duration) int { return int(d / time.Second) }
