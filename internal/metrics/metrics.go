// Package metrics is `factory metrics`: how a repo delivers (the four DORA
// keys, rework and gate precision), and the corrections its work received, the
// retrospective's input (factory#12). It only reads: the manifests, the
// reviews, the deploy events, and the pull requests merged on GitHub.
package metrics

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
)

// Help is `factory metrics --help`.
const Help = `usage: scripts/metrics.sh dora [--days N] [OWNER/REPO...]
       scripts/metrics.sh corrections [--days N] [OWNER/REPO...]

Over the last N days (28), for the repos named or every configured one, each on
its own: the numbers of two repos are never added up. Both only read.

dora         the four keys (https://dora.dev/guides/dora-metrics-four-keys/):
  Deployment frequency   A repo with a deploy train (deploys.yaml): its
                         successful deploys, from the deploy events file. Any
                         other: its pull requests merged to main, since what is
                         on main is what is in use.
  Lead time for changes  From a pull request's first commit to its deployment:
                         the first deploy on record that holds it and takes code
                         from the paths it touches, or else its merge.
  Change failure rate    A train: the deploys that failed or were stopped. Any
                         other: the merged changes that an item says it repairs.
                         Only what an item says is known, so it is "at least",
                         and "not known" when none says so, never 0%.
  Time to restore        A train: from a failed deploy's end to the next good
                         one's. Any other: from the change's merge to the merge
                         of the last pull request that repairs it.
             and the factory's own:
  Rework                 Items finished (closed as completed, with an execute
                         stage) that were sent back to an earlier stage, and
                         the share of the time held that went to a stage's
                         second or later visit. A stage reopened for a split
                         item's next pull request isn't sent back: its reason
                         starts "planned PR <k>". An attempt made without
                         reopening the stage isn't seen.
  Gate precision         Review stops (a critical or important finding open)
                         whose next review says that one was fixed. It shows
                         that the stop led to a change, not that the reviewer
                         was right. Reviews use the ids again, so a finding is
                         the same one only when its id, severity and kind match,
                         and one still open there isn't read as "not fixed":
                         the number is "at least". Reviews are review.md,
                         review-<k>.md and review-<pr>-<k>.md in the item's
                         folder, <pr> as pr2 or 1a. The next review is the next
                         one of the same pull request: the one that both name in
                         their header ("**Diff:** PR #N"). Where one names none,
                         the <pr> of the file name decides, and with no <pr>
                         either it may be another's: such stops are counted.
             An item says what it repairs in its manifest: repairs: OWNER/REPO#PR,
             the merged pull request that didn't work, or broke something, once
             on main. A gap that its review found and left open is not one.
corrections  why each item was sent back, and each critical or important finding,
             by kind, with what the next review says of it. One still open
             there is listed again, so count items. It quotes the notes, so
             it is not for a public page. skills/retrospective reads it.

What can't be measured is counted under each table, and what can't be read too;
its name is on stderr only.

Exit 0: done. 1: a record can't be read (named; the rest is printed). 2: usage.
3: refused: the config, a work root, GitHub, the deploy records, or the pin.
`

// Opts is where a run reads from.
type Opts struct {
	Clone string // the factory clone
	Env   config.Env
	Now   time.Time
	// Merged is GitHub's answer for one page of repo's merged pull requests.
	Merged func(ctx context.Context, repo, cursor string) ([]byte, error)
}

const query = `query($o:String!,$n:String!,$c:String){repository(owner:$o,name:$n){pullRequests(states:MERGED,baseRefName:"main",first:100,after:$c){pageInfo{hasNextPage endCursor} nodes{number mergedAt mergeCommit{oid} commits(first:1){nodes{commit{authoredDate}}}}}}}`

// GitHub reads one page through gh.
func GitHub(ctx context.Context, repo, cursor string) ([]byte, error) {
	owner, name, _ := strings.Cut(repo, "/")
	args := []string{"api", "graphql", "-f", "query=" + query, "-f", "o=" + owner, "-f", "n=" + name}
	if cursor != "" {
		args = append(args, "-f", "c="+cursor)
	}
	cmd := exec.Command("gh", args...) //nolint:gosec,noctx // G204: gh, arguments as words; netcall.Run holds ctx
	var out, errs bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errs
	if err := netcall.Run(ctx, cmd); err != nil {
		return nil, fmt.Errorf("gh api graphql: %w: %s", err, strings.TrimSpace(errs.String()))
	}
	return out.Bytes(), nil
}

// errRefused is an input without which no number could be trusted.
var errRefused = errors.New("REFUSED")

// period is what a run covers.
type period struct {
	from, to time.Time
	days     int
}

func (p period) has(t time.Time) bool { return !t.Before(p.from) && !t.After(p.to) }

// Run is `factory metrics`.
func Run(ctx context.Context, args []string, o Opts, stdout, stderr io.Writer) int {
	days := 28
	var names []string
	usage := len(args) == 0 || (args[0] != "dora" && args[0] != "corrections")
	for i := 1; i < len(args) && !usage; i++ {
		switch {
		case args[i] == "--days" && i+1 < len(args):
			i++
			n, err := strconv.Atoi(args[i])
			days, usage = n, err != nil || n < 1 || n > 3650
		case strings.HasPrefix(args[i], "-"):
			usage = true
		default:
			names = append(names, args[i])
		}
	}
	if usage {
		fmt.Fprint(stderr, Help)
		return config.Usage
	}
	repos, err := configured(o.Env, names)
	if err != nil {
		fmt.Fprintf(stderr, "metrics: %v\n", err)
		return config.Refused
	}
	p := period{o.Now.AddDate(0, 0, -days), o.Now, days}
	code := config.OK
	for _, r := range repos {
		var bad []string
		rec, err := readWork(r, p)
		if err == nil {
			bad = rec.bad
			if args[0] == "dora" {
				var more []string
				more, err = dora(ctx, r, rec, p, o, stdout)
				bad = append(bad, more...)
			} else {
				rec.corrections(stdout, r.Name, p)
			}
		}
		for _, b := range bad {
			fmt.Fprintf(stderr, "metrics: can't be read, so left out: %s\n", b)
			code = max(code, 1)
		}
		if err != nil {
			fmt.Fprintf(stderr, "metrics: %s: %v\n", r.Name, err)
			code = config.Refused
		}
	}
	return code
}

func configured(env config.Env, names []string) ([]config.Repo, error) {
	c, err := config.Load(config.Path(env), env)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRefused, err)
	}
	if len(c.Repos) == 0 {
		return nil, fmt.Errorf("%w: no repo is configured", errRefused)
	}
	if len(names) == 0 {
		return c.Repos, nil
	}
	var out []config.Repo
	for _, n := range names {
		i := slices.IndexFunc(c.Repos, func(r config.Repo) bool { return strings.EqualFold(r.Name, n) })
		if i < 0 {
			return nil, fmt.Errorf("%w: %s isn't in FACTORY_REPOS", errRefused, n)
		}
		if !slices.Contains(out, c.Repos[i]) {
			out = append(out, c.Repos[i])
		}
	}
	return out, nil
}
