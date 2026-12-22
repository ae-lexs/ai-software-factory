// Package mergeeligible is `factory merge-eligible` (factory#104): the one
// check an agent merge needs. It says whether a pull request may be merged by
// the agent, from GitHub's own answers about its head, and refuses on any
// answer it can't read (K1). The policy is stages/review.md, Agent merge.
package mergeeligible

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/iteration"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
)

// Help is the contract, printed by --help.
const Help = `usage: scripts/merge-eligible.sh OWNER/REPO#ITEM PR SHA

May the agent merge pull request PR of OWNER/REPO, whose head is SHA (40 hex
digits), for work item ITEM? factory run --agent-merge asks this right before
its merge and merges only on exit 0; a session that merges by hand asks it too
(factory#104). It reads, and never writes or merges.

Four conditions, each read from GitHub, one line each ("NAME<TAB>ok|REFUSED|
UNREADABLE<TAB>why"):
  pull-request     open, not a draft, into main, from a branch of OWNER/REPO,
                   and its head is SHA
  required-checks  every check that main requires (branch protection, and any
                   ruleset) ran on SHA and is green, and so is every other check
                   there: scripts/merge-checks.sh OWNER/REPO SHA, no --late. A
                   main with no required check is a refusal
  current          SHA has every commit of main
  review           SHA is a review commit: one parent, and it changes only
                   docs/work/ITEM/review.md and its review-<k>.md, review.md
                   among them, which is ITEM's and has a findings list. So a
                   review.md from an earlier pull request, or one with a commit
                   on top of it, doesn't count

Not judged here: what the review found (factory iteration in a run, the landing
condition in stages/review.md otherwise), and the pull request's text.
main can still move between this check and the merge; the head can't, since the
merge names it (--match-head-commit).

Exit 0: yes. Exit 1: a condition doesn't hold. Exit 2: usage, or an input that
is missing or can't be read. Exit 3: the binary isn't this clone's pin (run
make install). Every exit but 0 means no merge; the reasons are on stderr too.
`

// Opts are Run's reads; New gives the real ones.
type Opts struct {
	// Get is GitHub's answer to a GET of a REST path; review.md comes raw.
	Get func(path string) ([]byte, error)
	// Checks is merge-checks.sh's stdout, stderr and exit code for a commit.
	Checks func(repo, sha string) (string, string, int, error)
}

// New is the real reads: gh, and clone's merge-checks.sh.
func New(ctx context.Context, clone string) Opts {
	return Opts{
		Get: func(path string) ([]byte, error) {
			args := []string{"api", path}
			if strings.Contains(path, "/contents/") {
				args = append(args, "-H", "Accept: application/vnd.github.raw+json")
			}
			cmd := exec.Command("gh", args...) //nolint:gosec,noctx // G204: gh, arguments as words; netcall.Run holds ctx
			var out, errs bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errs
			if err := netcall.Run(ctx, cmd); err != nil {
				return nil, fmt.Errorf("gh api %s: %w: %s", path, err, strings.TrimSpace(errs.String()))
			}
			return out.Bytes(), nil
		},
		Checks: func(repo, sha string) (string, string, int, error) {
			cmd := exec.CommandContext(ctx, filepath.Join(clone, "scripts", "merge-checks.sh"), repo, sha) //nolint:gosec // G204: the clone's own script
			var out, errs bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errs
			err := cmd.Run()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return out.String(), errs.String(), ee.ExitCode(), nil
			}
			return out.String(), errs.String(), 0, err
		},
	}
}

var (
	itemRE = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$`)
	numRE  = regexp.MustCompile(`^[1-9][0-9]*$`)
	shaRE  = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

// refusal is a condition that was read and doesn't hold; any other error is
// an input that couldn't be read.
type refusal string

func (r refusal) Error() string { return string(r) }

func refuse(format string, a ...any) error { return refusal(fmt.Sprintf(format, a...)) }

type query struct {
	o                   Opts
	repo, item, pr, sha string
}

// Run is factory merge-eligible.
func Run(args []string, o Opts, stdout, stderr io.Writer) int {
	var m []string
	if len(args) == 3 {
		m = itemRE.FindStringSubmatch(args[0])
	}
	if m == nil || !numRE.MatchString(args[1]) || !shaRE.MatchString(args[2]) {
		fmt.Fprint(stderr, Help)
		return 2
	}
	q := query{o, m[1], m[2], args[1], args[2]}
	code := 0
	var why []string
	for _, c := range []struct {
		name string
		hold func() error
	}{{"pull-request", q.pullRequest}, {"required-checks", q.requiredChecks}, {"current", q.current}, {"review", q.review}} {
		err := c.hold()
		if err == nil {
			fmt.Fprintf(stdout, "%s\tok\t-\n", c.name)
			continue
		}
		verdict := "UNREADABLE"
		var r refusal
		if errors.As(err, &r) {
			verdict, code = "REFUSED", max(code, 1)
		} else {
			code = 2
		}
		text := strings.Join(strings.Fields(err.Error()), " ")
		fmt.Fprintf(stdout, "%s\t%s\t%s\n", c.name, verdict, text)
		why = append(why, c.name+": "+text)
	}
	if code != 0 {
		fmt.Fprintf(stdout, "merge-eligible: no: %s#%s@%s\n", q.repo, q.pr, q.sha)
		fmt.Fprintf(stderr, "merge-eligible: no: %s\n", strings.Join(why, "; "))
		return code
	}
	fmt.Fprintf(stdout, "merge-eligible: yes: %s#%s@%s\n", q.repo, q.pr, q.sha)
	return 0
}

// read decodes GitHub's answer to path into v. The caller's fields are
// pointers, so that an absent one is told from its zero value.
func (q query) read(path string, v any) error {
	path = "repos/" + q.repo + "/" + path
	b, err := q.o.Get(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, v); err != nil {
		return fmt.Errorf("the answer to %s can't be read: %w", path, err)
	}
	return nil
}

func missing(what string) error { return fmt.Errorf("GitHub's answer has no %s", what) }

func (q query) pullRequest() error {
	var p struct {
		State *string
		Draft *bool
		Base  struct{ Ref *string }
		Head  struct {
			SHA  *string
			Repo *struct {
				Name *string `json:"full_name"`
			}
		}
	}
	if err := q.read("pulls/"+q.pr, &p); err != nil {
		return err
	}
	switch {
	case p.State == nil || p.Draft == nil || p.Base.Ref == nil || p.Head.SHA == nil:
		return missing("state, draft, base or head")
	case *p.State != "open":
		return refuse("#%s is %s", q.pr, *p.State)
	case *p.Draft:
		return refuse("#%s is a draft", q.pr)
	case *p.Base.Ref != "main":
		return refuse("#%s goes into %s, not main", q.pr, *p.Base.Ref)
	case *p.Head.SHA != q.sha:
		return refuse("the head of #%s is %s, not %s", q.pr, *p.Head.SHA, q.sha)
	case p.Head.Repo == nil || p.Head.Repo.Name == nil || !strings.EqualFold(*p.Head.Repo.Name, q.repo):
		return refuse("#%s comes from another repo", q.pr)
	}
	return nil
}

// required are the checks main requires, by branch protection or a ruleset.
func (q query) required() ([]string, error) {
	var b struct {
		Protected  *bool
		Protection *struct {
			Checks *struct {
				Contexts *[]string
			} `json:"required_status_checks"`
		}
	}
	if err := q.read("branches/main", &b); err != nil {
		return nil, err
	}
	if b.Protected == nil {
		return nil, missing("protected for main")
	}
	var names []string
	if *b.Protected {
		if b.Protection == nil || b.Protection.Checks == nil || b.Protection.Checks.Contexts == nil {
			return nil, missing("required status checks for main")
		}
		names = *b.Protection.Checks.Contexts
	}
	var rules *[]struct {
		Type       string
		Parameters struct {
			Checks []struct{ Context string } `json:"required_status_checks"`
		}
	}
	const page = 100
	if err := q.read(fmt.Sprintf("rules/branches/main?per_page=%d", page), &rules); err != nil {
		return nil, err
	}
	if rules == nil || len(*rules) >= page {
		return nil, errors.New("main's rulesets can't be read whole")
	}
	for _, r := range *rules {
		if r.Type != "required_status_checks" {
			continue
		}
		if len(r.Parameters.Checks) == 0 {
			return nil, missing("checks in a ruleset that requires them")
		}
		for _, c := range r.Parameters.Checks {
			names = append(names, c.Context)
		}
	}
	if len(names) == 0 {
		return nil, refuse("main requires no check")
	}
	return names, nil
}

func (q query) requiredChecks() error {
	names, err := q.required()
	if err != nil {
		return err
	}
	out, errs, code, err := q.o.Checks(q.repo, q.sha)
	if err != nil {
		return fmt.Errorf("merge-checks.sh can't run: %w", err)
	}
	if code != 0 && code != 1 && code != 3 {
		return fmt.Errorf("merge-checks.sh exit %d: %s", code, errs)
	}
	if code != 0 {
		return refuse("not every check is green: %s", strings.Join(iteration.CIFailing(out), ", "))
	}
	green := map[string]bool{}
	for _, l := range strings.Split(out, "\n") {
		if f := strings.Split(l, "\t"); len(f) == 4 && f[1] == "passed" {
			name, _, _ := strings.Cut(f[0], " (suite ")
			green[name] = true
		}
	}
	var never []string
	for _, n := range names {
		if !green[n] {
			never = append(never, n)
		}
	}
	if len(never) > 0 {
		return refuse("required, but not green on the head: %s", strings.Join(never, ", "))
	}
	return nil
}

func (q query) current() error {
	var c struct {
		Status *string
		Behind *int `json:"behind_by"`
	}
	if err := q.read("compare/main..."+q.sha, &c); err != nil {
		return err
	}
	if c.Status == nil || c.Behind == nil {
		return missing("status or behind_by for the comparison with main")
	}
	if *c.Status != "ahead" || *c.Behind != 0 {
		return refuse("the head is %s, %d commits behind main", *c.Status, *c.Behind)
	}
	return nil
}

func (q query) review() error {
	var c struct {
		SHA     *string
		Parents *[]struct{ SHA string }
		Files   *[]struct{ Filename, Status string }
	}
	if err := q.read("commits/"+q.sha, &c); err != nil {
		return err
	}
	if c.SHA == nil || c.Parents == nil || c.Files == nil {
		return missing("sha, parents or files for the head")
	}
	path := "docs/work/" + q.item + "/review.md"
	if *c.SHA != q.sha || len(*c.Parents) != 1 {
		return refuse("the head isn't a review commit: it has %d parents", len(*c.Parents))
	}
	ok := regexp.MustCompile(`^docs/work/` + q.item + `/review(-[0-9]+)?\.md$`)
	found := false
	for _, f := range *c.Files {
		if !ok.MatchString(f.Filename) || (f.Status != "added" && f.Status != "modified") {
			return refuse("the head isn't a review commit: %s %s", f.Status, f.Filename)
		}
		found = found || f.Filename == path
	}
	if !found {
		return refuse("the head doesn't write %s", path)
	}
	b, err := q.o.Get("repos/" + q.repo + "/contents/" + path + "?ref=" + q.sha)
	if err != nil {
		return err
	}
	_, err = iteration.ReviewFindings(b, q.repo+"#"+q.item)
	return err
}
