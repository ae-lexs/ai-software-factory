// Command factory is the factory's core tooling (ADR-001): wiring and exit
// codes only; each subcommand's logic is under internal/. Slice 1
// (factory#134): `factory config`, the reader behind scripts/factory-config.sh.
// factory#102: `factory session-check`, behind scripts/session-check.sh.
// factory#163: `factory hook session-tmpdir|delete-guard`, behind the two
// Claude Code hook wrappers in hooks/.
// factory#178: `factory preflight`, behind scripts/preflight.sh.
// factory#168: `factory manifest get`, behind scripts/manifest.sh get.
// factory#137: `factory run-attempt`, behind scripts/run-attempt.sh.
// factory#139: `factory iteration`, behind scripts/iteration.sh.
// factory#140: `factory review-folder`, behind scripts/review-folder.sh.
// factory#141: `factory queue`, behind scripts/queue.sh.
// factory#192: `factory shell-prefix`, the prefix run-attempt gives a child's Bash.
// factory#104: `factory merge-eligible`, behind scripts/merge-eligible.sh.
// factory#83: `factory mutation-report`, behind scripts/mutation-report.sh.
// factory#263: `factory commit`, the commit make install stamped.
// factory#266: `factory train`, behind scripts/train.sh.
// factory#12: `factory metrics`, behind scripts/metrics.sh.
// factory#294: `factory pr-body`, behind scripts/pr-body-check.sh.
// factory#149: `factory skills`, behind scripts/repo-standards.sh OWNER/REPO skills.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/appetite"
	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/deleteguard"
	"github.com/ae-lexs/ai-software-factory/internal/iteration"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/mergeeligible"
	"github.com/ae-lexs/ai-software-factory/internal/metrics"
	"github.com/ae-lexs/ai-software-factory/internal/mutationreport"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
	"github.com/ae-lexs/ai-software-factory/internal/pin"
	"github.com/ae-lexs/ai-software-factory/internal/prbody"
	"github.com/ae-lexs/ai-software-factory/internal/preflight"
	"github.com/ae-lexs/ai-software-factory/internal/procsweep"
	"github.com/ae-lexs/ai-software-factory/internal/queue"
	"github.com/ae-lexs/ai-software-factory/internal/reviewscope"
	runloop "github.com/ae-lexs/ai-software-factory/internal/run"
	"github.com/ae-lexs/ai-software-factory/internal/runattempt"
	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
	"github.com/ae-lexs/ai-software-factory/internal/sessiontmp"
	"github.com/ae-lexs/ai-software-factory/internal/skilleval"
	"github.com/ae-lexs/ai-software-factory/internal/skills"
	"github.com/ae-lexs/ai-software-factory/internal/stale"
	"github.com/ae-lexs/ai-software-factory/internal/train"
)

// version is stamped by `make install` (-ldflags "-X main.version=..."), from
// the pin it read from factory.yaml with `factory pin` (ADR-001 D5).
var version = "dev"

// commit is the git commit it was built from, stamped the same way
// (scripts/build-commit.sh; factory#263).
var commit = ""

const usage = `usage: factory version | factory commit | factory pin FACTORY_YAML | factory config <subcommand> | factory session-check ...
       factory hook session-tmpdir|delete-guard|clock | factory preflight | factory manifest get ...
       factory run-attempt ... | factory iteration ... | factory review-folder ... | factory queue ...
       factory run ... | factory shell-prefix --record DIR COMMAND
       factory skills FACTORY_YAML OWNER/REPO SKILLS_DIR | factory timeout COMMAND [ARG...]
       factory merge-eligible [--wait] --manifest PATH OWNER/REPO#ITEM PR SHA
       factory mutation-report [--repo DIR] [--limit SECONDS] SHA
       factory appetite item|report ...
       factory metrics dora|corrections ...
       factory train pending|open|status|join|record|close OWNER/REPO ...
       factory pr-body FILE

  factory version            print this binary's version (no pin check)
  factory commit             print the git commit this binary was built from (no pin check);
                             "-dirty" after it: with uncommitted Go changes
  factory pin FACTORY_YAML   print tooling.factory.version from that file (make install
                             stamps the binary with it); exit 3 if it can't be read
  factory config ...         the local config; factory config --help
  factory session-check ...  the fresh-session check; factory session-check --help
  factory hook NAME          a Claude Code hook, the payload on stdin; factory hook NAME --help
  factory preflight          is this session's setup ready for a run; factory preflight --help
  factory manifest get ...   one key of a manifest's frontmatter; factory manifest --help
  factory run-attempt ...    one attempt as one headless child; factory run-attempt --help
  factory iteration ...      one iteration's exit predicate and moved row; factory iteration --help
  factory review-folder ...  one review attempt's handed set and overlay; factory review-folder --help
  factory pr-body FILE       each claim in a pull request body has a link or a reason; factory
                             pr-body --help
  factory queue ...          the run queue for a phase, and the leaf check; factory queue --help
  factory run ...            the serial loop over a phase's queue; factory run --help
  factory shell-prefix ...   the prefix of a run-attempt child's Bash commands: records
                             the command's session, then runs it; factory shell-prefix --help
  factory merge-eligible ... may the agent merge this pull request; factory merge-eligible --help
  factory mutation-report ... the mutants of a merge its tests let through; factory
                             mutation-report --help
  factory train ...          what is merged and not deployed, and the windows of a paid
                             environment; factory train --help
  factory appetite ...       appetite against actual time, for one item or over every
                             closed one; factory appetite --help
  factory metrics ...        the four DORA keys, rework and gate precision, and the corrections
                             the work received; factory metrics --help
  factory timeout ...        one network command with a limit, for the scripts; factory timeout --help
  factory skill-eval ...     run a skill's evals, or check every skill's recorded result;
                             factory skill-eval --help
  factory skills ...         the skills in the repo's standards: block, one a line; exit 3
                             if the value is missing, empty or malformed, or a name has
                             no SKILLS_DIR/<name>/SKILL.md (scripts/repo-standards.sh)

With FACTORY_CLONE set (every wrapper in scripts/ sets it), every subcommand but
version, commit, pin, shell-prefix and timeout first reads $FACTORY_CLONE/factory.yaml and exits 3, naming both
versions, when its pin differs from this binary's or can't be read (ADR-001 D5).
preflight runs that check itself, as its fourth check, and needs FACTORY_CLONE;
preflight and run also refuse a binary older than main's last Go change, by commit (#263);
run-attempt, iteration, review-folder, queue, merge-eligible, mutation-report,
appetite, metrics and train need FACTORY_CLONE too.
`

type osEnv struct{}

func (osEnv) Getenv(k string) string { return os.Getenv(k) }

func main() {
	// shell-prefix execs the child's shell in this process: it runs before
	// the signal handling below is installed, so a signal the command
	// inherited as ignored stays ignored (a handled signal is reset to its
	// default at exec; #192 review 1 F5).
	if len(os.Args) > 1 && os.Args[1] == "shell-prefix" && !config.IsHelp(os.Args[2:]) {
		os.Exit(procsweep.Prefix(os.Args[2:], os.Getenv, os.Stderr))
	}
	// A signal cancels the context, so run-attempt stops its child's whole
	// process group instead of leaving it to run (factory#138 review 1 F3).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	code := run(ctx, os.Args[1:], osEnv{}, os.Stdin, os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, env config.Env, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return config.Usage
	}
	switch args[0] {
	case "version":
		fmt.Fprintln(stdout, version)
		return config.OK
	case "commit":
		// No pin check, as for version: it says what this binary is.
		fmt.Fprintln(stdout, commit)
		return config.OK
	case "pin":
		if len(args) != 2 {
			fmt.Fprint(stderr, usage)
			return config.Usage
		}
		v, err := pin.Read(ctx, args[1])
		if err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		fmt.Fprintln(stdout, v)
		return config.OK
	case "skills":
		// The pin first, as for config. repo-standards.sh maps every failure
		// to its own exit 1.
		if len(args) != 4 {
			fmt.Fprint(stderr, usage)
			return config.Usage
		}
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		names, err := skills.Read(ctx, args[1], args[2], args[3])
		if err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		for _, n := range names {
			fmt.Fprintln(stdout, n)
		}
		return config.OK
	case "config":
		// The pin check runs before the config is read, so a missing config
		// is still exit 2 only when the pin matches (ADR-001 D5).
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" && !config.IsHelp(args[1:]) {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return config.Run(args[1:], env, stdout, stderr)
	case "session-check":
		// Same order as config: the pin first, so exit 3 means only "refused
		// pin"; session-check's own codes are 0, 1 and 2 (ADR-001 D2, D5).
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" && !sessioncheck.IsHelp(args[1:]) {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return sessioncheck.Run(ctx, args[1:], env, stdout, stderr)
	case "hook":
		return hook(ctx, args[1:], env, stdin, stdout, stderr)
	case "preflight":
		// Preflight runs the pin check itself, as its step 4, so the checks
		// keep #178's order; its not-ready is the same exit 3 (ADR-001 D5).
		if preflight.IsHelp(args[1:]) {
			fmt.Fprint(stdout, preflight.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "preflight: usage: run it through scripts/preflight.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		return preflight.Run(ctx, args[1:], preflight.Opts{Clone: clone, Own: version, Commit: commit, Env: env, Runner: preflight.Exec{}}, stdout, stderr)
	case "manifest":
		// The pin first, as for config: exit 3 means only "refused pin";
		// manifest get's own codes are 0 and 2 (ADR-001 D2, D5; #145 spec D3).
		if manifest.IsHelp(args[1:]) {
			fmt.Fprint(stdout, manifest.Help)
			return config.OK
		}
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return manifest.Run(ctx, args[1:], env, stdout, stderr)
	case "run-attempt":
		// The pin first, as for config: exit 3 is also run-attempt's not
		// ready, so a refused pin reads as not ready (ADR-001 D5).
		if runattempt.IsHelp(args[1:]) {
			fmt.Fprint(stdout, runattempt.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "run-attempt: usage: run it through scripts/run-attempt.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return runattempt.Run(ctx, args[1:], runattempt.Opts{Clone: clone, Env: env}, stdout, stderr)
	case "iteration":
		// The pin first: exit 3 is also iteration's refusal, so a refused
		// pin reads as refused, with no row written (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, iteration.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "iteration: usage: run it through scripts/iteration.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return iteration.Run(args[1:], iteration.Opts{Clone: clone}, stdout, stderr)
	case "pr-body":
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" && !config.IsHelp(args[1:]) {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return prbody.Run(args[1:], stdin, stdout, stderr)
	case "review-folder":
		// The pin first: exit 3 is also review-folder's refusal (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, reviewscope.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "review-folder: usage: run it through scripts/review-folder.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return reviewscope.Run(args[1:], reviewscope.Opts{Clone: clone, Env: env}, stdout, stderr)
	case "queue":
		// The pin first: exit 3 is also queue's refusal (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, queue.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "queue: usage: run it through scripts/queue.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return queue.Run(args[1:], queue.Opts{Clone: clone, Env: env}, stdout, stderr)
	case "merge-eligible":
		// The pin first: exit 3 means only "refused pin" (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, mergeeligible.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "merge-eligible: usage: run it through scripts/merge-eligible.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return mergeeligible.Run(args[1:], mergeeligible.New(ctx, clone), stdout, stderr)
	case "mutation-report":
		// The pin first: a refused pin leaves stdout empty (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, mutationreport.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "mutation-report: usage: run it through scripts/mutation-report.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return mutationreport.Run(ctx, args[1:], mutationreport.New(), stdout, stderr)
	case "skill-eval":
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, skilleval.Help)
			return config.OK
		}
		if clone := env.Getenv("FACTORY_CLONE"); clone != "" {
			if err := pin.Check(ctx, clone, version); err != nil {
				fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
				return config.Refused
			}
		}
		return skillEval(ctx, args[1:], env, stdout, stderr)
	case "run":
		// The pin first: exit 3 is also run's refusal (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, runloop.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "run: usage: run it through scripts/run.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return runloop.Main(args[1:], runloop.CmdOpts{Clone: clone, Env: env, Fresh: func() error {
			return stale.FetchAndCheck(ctx, preflight.Exec{}, clone, commit)
		}}, stdout, stderr)
	case "appetite":
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, appetite.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "appetite: usage: run it through scripts/appetite.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return appetite.Run(args[1:], env, time.Now().UTC(), stdout, stderr)
	case "metrics":
		// The pin first: exit 3 is also metrics' refusal (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, metrics.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "metrics: usage: run it through scripts/metrics.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
		return metrics.Run(ctx, args[1:], metrics.Opts{Clone: clone, Env: env, Now: time.Now().UTC(), Merged: metrics.GitHub}, stdout, stderr)
	case "train":
		// The pin first: exit 3 is also train's refusal (ADR-001 D5).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, train.Help)
			return config.OK
		}
		clone := env.Getenv("FACTORY_CLONE")
		if clone == "" {
			fmt.Fprintln(stderr, "train: usage: run it through scripts/train.sh, which sets FACTORY_CLONE")
			return config.Usage
		}
		sys := train.System{Home: env.Getenv("HOME")}
		bin, err := os.Executable()
		if err == nil {
			err = pin.Check(ctx, clone, version)
		}
		if err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			if len(args) > 1 && args[1] == "tick" { // nobody reads its output
				if nerr := sys.Notify(ctx, "The teardown job can't run: "+err.Error()); nerr != nil {
					fmt.Fprintf(stderr, "train: the notification failed too: %v\n", nerr)
				}
			}
			return config.Refused
		}
		return train.Run(ctx, args[1:], train.Opts{Clone: clone, Env: env, Binary: bin, Runner: sys, Scheduler: sys, Now: time.Now, Notify: sys.Notify}, stdout, stderr)
	case "shell-prefix":
		// No pin check: the child's environment has no FACTORY_CLONE, and
		// this runs before every Bash and hook command of the child (#192).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, procsweep.Help)
			return config.OK
		}
		return procsweep.Prefix(args[1:], env.Getenv, stderr)
	case "timeout":
		// No pin check: the script that calls it has had its own, and it
		// reads nothing of the clone (#218).
		if config.IsHelp(args[1:]) {
			fmt.Fprint(stdout, netcall.Help)
			return config.OK
		}
		return netcall.Main(ctx, args[1:], stdin, stdout, stderr)
	case "-h", "--help", "help":
		fmt.Fprint(stdout, usage)
		return config.OK
	}
	fmt.Fprint(stderr, usage)
	return config.Usage
}

// skillEval is factory skill-eval check|run (factory#84): exit 0 pass, 1 fail,
// 2 usage or evals that can't be read, 3 a run that didn't start (#242).
func skillEval(ctx context.Context, args []string, env config.Env, stdout, stderr io.Writer) int {
	usage := func() int {
		fmt.Fprint(stderr, "skill-eval: usage: factory skill-eval check [--root DIR] | run SKILL_DIR [--without-skill] [--limit SECONDS] [--jobs N] -- AGENT...\n")
		return config.Usage
	}
	if len(args) == 0 {
		return usage()
	}
	switch args[0] {
	case "check":
		root := "skills"
		switch {
		case len(args) == 3 && args[1] == "--root":
			root = args[2]
		case len(args) != 1:
			return usage()
		}
		if err := skilleval.Check(root); err != nil {
			fmt.Fprintf(stderr, "skill-eval: FAIL\n%v\n", err)
			return 1
		}
		none, err := skilleval.NotEvaluated(root)
		if err != nil {
			fmt.Fprintf(stderr, "skill-eval: FAIL\n%v\n", err)
			return 1
		}
		fmt.Fprintln(stdout, "skill-eval: every skill passes")
		if len(none) > 0 {
			fmt.Fprintf(stdout, "not evaluated (evals/NONE): %s\n", strings.Join(none, ", "))
		}
		return config.OK
	case "run":
		if len(args) < 2 || strings.HasPrefix(args[1], "-") {
			return usage()
		}
		dir := args[1]
		fs := flag.NewFlagSet("skill-eval run", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		without := fs.Bool("without-skill", false, "")
		limit := fs.Int("limit", 300, "")
		jobs := fs.Int("jobs", 4, "")
		if err := fs.Parse(args[2:]); err != nil || *limit < 1 || *jobs < 1 || fs.NArg() == 0 || len(args) < 3 || args[len(args)-fs.NArg()-1] != "--" {
			return usage()
		}
		hide, err := runFolders(env)
		if err != nil {
			fmt.Fprintf(stderr, "skill-eval: factory run's folders can't be found to hide them: %v\n", err)
			return config.Refused
		}
		o := skilleval.Opts{Agent: fs.Args(), Hide: hide, Without: *without, Limit: time.Duration(*limit) * time.Second, Jobs: *jobs, Now: time.Now}
		r, err := skilleval.Run(ctx, dir, o, stdout)
		if err != nil {
			fmt.Fprintf(stderr, "skill-eval: %v\n", err)
			if errors.Is(err, skilleval.ErrWall) {
				return config.Refused
			}
			return config.Usage
		}
		if !r.Pass {
			return 1
		}
		return config.OK
	}
	return usage()
}

// runFolders are factory run's folders in FACTORY_SCRATCH_ROOT: a clone of the
// factory in one holds the skill labels (#290). None without a local config.
func runFolders(env config.Env) ([]string, error) {
	c, err := config.Load(config.Path(env), env)
	if err != nil {
		var ce *config.Error
		if errors.As(err, &ce) && ce.Code == config.Usage {
			return nil, nil
		}
		return nil, err
	}
	root := c.Values["FACTORY_SCRATCH_ROOT"]
	if root == "" {
		return nil, nil
	}
	es, err := os.ReadDir(root)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range es {
		if e.IsDir() && (strings.HasPrefix(e.Name(), "run-") || strings.HasPrefix(e.Name(), "render-")) {
			out = append(out, filepath.Join(root, e.Name()))
		}
	}
	return out, nil
}

// hook runs one Claude Code hook. Its exit codes are the hook's (0 and 2 for
// delete-guard, 0 and 1 for session-tmpdir); usage (2) and a pin mismatch (3)
// are mapped by the hook's wrapper to the hook's fail-closed code (A1). The
// guard's wrapper keeps an exit 2 as a deny only with a "delete-guard: denied: "
// line, so usage, from this binary or one without `hook`, says make install.
func hook(ctx context.Context, args []string, env config.Env, stdin io.Reader, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == "clock" {
		return hookClock(ctx, args[1:], env, stdin, stdout, stderr)
	}
	if len(args) == 0 || len(args) > 2 || (len(args) == 2 && !config.IsHelp(args[1:])) {
		fmt.Fprint(stderr, usage)
		return config.Usage
	}
	help := map[string]string{"session-tmpdir": sessiontmp.Help, "delete-guard": deleteguard.Help}[args[0]]
	if help == "" {
		fmt.Fprint(stderr, usage)
		return config.Usage
	}
	if len(args) == 2 {
		fmt.Fprint(stdout, help)
		return config.OK
	}
	if clone := env.Getenv("FACTORY_CLONE"); clone != "" {
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "factory: REFUSED %v\n", err)
			return config.Refused
		}
	}
	if args[0] == "session-tmpdir" {
		return sessiontmp.Run(stdin, env, stderr)
	}
	return deleteguard.Run(ctx, stdin, env, stderr)
}

// hookClock is `factory hook clock` (#138 D1, D2). A PreToolUse hook lets
// the call through on any exit but 2, so every failure here, a refused pin
// included, is 2: the hook fails closed.
func hookClock(ctx context.Context, args []string, env config.Env, stdin io.Reader, stdout, stderr io.Writer) int {
	if config.IsHelp(args) {
		fmt.Fprint(stdout, clock.HookHelp)
		return config.OK
	}
	if clone := env.Getenv("FACTORY_CLONE"); clone != "" {
		if err := pin.Check(ctx, clone, version); err != nil {
			fmt.Fprintf(stderr, "clock: denied: %v; the hook fails closed\n", err)
			return 2
		}
	}
	return clock.Hook(args, stdin, time.Now(), stderr)
}
