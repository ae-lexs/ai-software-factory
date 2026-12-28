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
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/iteration"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Help is the contract, printed by --help.
const Help = `usage: scripts/merge-eligible.sh [--wait] --manifest PATH OWNER/REPO#ITEM PR SHA

May the agent merge pull request PR of OWNER/REPO, whose head is SHA (40 hex
digits), for work item ITEM, whose manifest is PATH? factory run --agent-merge
asks this right before its merge and merges only on exit 0; a session that
merges by hand asks it too (factory#104). It reads, and never writes or merges.

Six conditions, read from GitHub and the manifest, one line each ("NAME<TAB>
ok|REFUSED|UNREADABLE<TAB>why"):
  pull-request     open, not a draft, into main, from a branch of OWNER/REPO,
                   and its head is SHA
  required-checks  every check that main requires (branch protection, and any
                   ruleset's required status checks) ran on SHA and is green,
                   and no other check there failed; one main doesn't require
                   may still be pending, unless an earlier attempt of it failed
                   (factory#289): scripts/merge-checks.sh
                   OWNER/REPO SHA --required-only, with a --require for each.
                   With --wait it polls for the required ones, at most 10
                   minutes, before it answers. A main
                   with no required check is a refusal, and so is a ruleset
                   that requires workflows, code scanning, code quality or
                   deployments, which this can't check. Names are compared,
                   not the app a required check is tied to: GitHub holds the
                   merge for that
  current          SHA has every commit of main
  review           SHA is a review commit: one parent, and it changes only
                   docs/work/ITEM/review.md and its review-<k>.md, review.md
                   among them. So a
                   review.md from an earlier pull request, or one with a commit
                   on top of it, doesn't count
  verdict          that review lets the merge happen (factory#231), by its
                   frontmatter's attempt, verdict, safety and findings: it is
                   a pass, or, from attempt 2 on, nothing critical is open
                   (the landing condition in stages/review.md; the item's
                   earlier review-<k>.md has to be there). A finding its
                   safety list names, one that is a safety finding in the
                   item's threat class, has to be fixed at any attempt. A
                   field that is missing, or that contradicts the findings,
                   can't be read
  rounds           the item's review rounds are within factory.yaml's
                   stages.execute.retry_budget, or the manifest's body holds
                   Alexis's override line for each round past it (factory#253):
                   Override: execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>
                   (a split item's: Override: PR <k> execute attempt <n>, ...).
                   The rounds are the higher of two independent records, so
                   one counts whether or not the session reopened execute:
                   - the manifest's execute entries, as the attempt guard
                     counts them;
                   - GitHub's: the rounds on every pull request of OWNER/REPO
                     linked to ITEM (named by its description or a comment, in
                     the issue's timeline), open, closed, merged or reverted,
                     added up (factory#256). On each, the most of: its
                     commits that write docs/work/ITEM/review.md; the review
                     files they add (review.md, review-<k>.md); and the
                     attempt its review.md states, which is the attempt on
                     that pull request. Reviews that factory run launched are
                     numbered across the item, so an attempt no higher than
                     the manifest's review launches is not read as the pull
                     request's. A commit on two pull requests counts once.
                   For an item that isn't split, the review files in the
                   head's tree and the head review's attempt count too, when
                   higher. A split item counts its current planned PR's rounds
                   only: not those of a pull request closed before it opened.
                   PR has to be linked to ITEM itself. A record that is
                   missing, a manifest of another item, or a pull request with
                   more commits or files than GitHub lists, can't be read.
                   Not seen: an earlier pull request that never named ITEM,
                   commits a force push took off its pull request, and two
                   rounds in one commit whose review states no higher attempt

Not judged here: whether the review is right, and the pull request's text.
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
	// Checks is merge-checks.sh's stdout, stderr and exit code for a commit,
	// with a --require for each name and --required-only; wait adds --wait.
	Checks func(repo, sha string, require []string, wait bool) (string, string, int, error)
	// ReadFile reads the manifest.
	ReadFile func(path string) ([]byte, error)
	// Budget is factory.yaml's stages.execute.retry_budget.
	Budget func() (int, error)
}

// New is the real reads: gh, and clone's merge-checks.sh.
func New(ctx context.Context, clone string) Opts {
	return Opts{
		Get: func(path string) ([]byte, error) {
			args := []string{"api", path}
			if strings.Contains(path, "/review.md?") { // a folder is listed as JSON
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
		Checks: func(repo, sha string, require []string, wait bool) (string, string, int, error) {
			args := []string{repo, sha, "--required-only"}
			if wait {
				args = append(args, "--wait")
			}
			for _, n := range require {
				args = append(args, "--require", n)
			}
			cmd := exec.CommandContext(ctx, filepath.Join(clone, "scripts", "merge-checks.sh"), args...) //nolint:gosec // G204: the clone's own script
			var out, errs bytes.Buffer
			cmd.Stdout, cmd.Stderr = &out, &errs
			err := cmd.Run()
			var ee *exec.ExitError
			if errors.As(err, &ee) {
				return out.String(), errs.String(), ee.ExitCode(), nil
			}
			return out.String(), errs.String(), 0, err
		},
		ReadFile: os.ReadFile,
		Budget: func() (int, error) {
			b, err := clock.ReadBudgets(filepath.Join(clone, "factory.yaml"))
			return b.RetryBudget, err
		},
	}
}

var (
	itemRE = regexp.MustCompile(`^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$`)
	numRE  = regexp.MustCompile(`^[1-9][0-9]*$`)
	shaRE  = regexp.MustCompile(`^[0-9a-f]{40}$`)
	// The name an earlier review of the item is kept under.
	earlierRE = regexp.MustCompile(`^review-[0-9]+\.md$`)
)

// refusal is a condition that was read and doesn't hold; any other error is
// an input that couldn't be read.
type refusal string

func (r refusal) Error() string { return string(r) }

func refuse(format string, a ...any) error { return refusal(fmt.Sprintf(format, a...)) }

type query struct {
	o                             Opts
	repo, item, pr, sha, manifest string
	wait                          bool
}

// Run is factory merge-eligible.
func Run(args []string, o Opts, stdout, stderr io.Writer) int {
	wait := len(args) > 0 && args[0] == "--wait"
	if wait {
		args = args[1:]
	}
	var m []string
	if len(args) == 5 && args[0] == "--manifest" && args[1] != "" {
		m = itemRE.FindStringSubmatch(args[2])
	}
	if m == nil || !numRE.MatchString(args[3]) || !shaRE.MatchString(args[4]) {
		fmt.Fprint(stderr, Help)
		return 2
	}
	q := query{o, m[1], m[2], args[3], args[4], args[1], wait}
	code := 0
	var why []string
	for _, c := range []struct {
		name string
		hold func() error
	}{{"pull-request", q.pullRequest}, {"required-checks", q.requiredChecks}, {"current", q.current}, {"review", q.review}, {"verdict", q.verdict}, {"rounds", q.rounds}} {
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
	case p.Head.Repo != nil && p.Head.Repo.Name == nil:
		return missing("name for the head's repo")
	case p.Head.Repo == nil || !strings.EqualFold(*p.Head.Repo.Name, q.repo):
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
				Contexts *[]*string
			} `json:"required_status_checks"`
		}
	}
	if err := q.read("branches/main", &b); err != nil {
		return nil, err
	}
	if b.Protected == nil {
		return nil, missing("protected for main")
	}
	var names []*string
	if *b.Protected {
		if b.Protection == nil || b.Protection.Checks == nil || b.Protection.Checks.Contexts == nil {
			return nil, missing("required status checks for main")
		}
		names = *b.Protection.Checks.Contexts
	}
	var rules *[]struct {
		Type       *string
		Parameters struct {
			Checks []struct{ Context *string } `json:"required_status_checks"`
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
		if r.Type == nil || *r.Type == "" {
			return nil, missing("type for a rule of main's rulesets")
		}
		switch *r.Type {
		case "required_status_checks":
		case "workflows", "code_scanning", "code_quality", "required_deployments":
			return nil, refuse("main's ruleset has a rule this can't check: %s", *r.Type)
		default:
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
	out := make([]string, len(names))
	for i, n := range names {
		if n == nil || *n == "" {
			return nil, missing("name for a check main requires")
		}
		out[i] = *n
	}
	return out, nil
}

func (q query) requiredChecks() error {
	names, err := q.required()
	if err != nil {
		return err
	}
	out, errs, code, err := q.o.Checks(q.repo, q.sha, names, q.wait)
	if err != nil {
		return fmt.Errorf("merge-checks.sh can't run: %w", err)
	}
	if code != 0 && code != 1 && code != 3 {
		return fmt.Errorf("merge-checks.sh exit %d: %s", code, errs)
	}
	if code != 0 {
		return refuse("not every check is green: %s", strings.Join(iteration.CIFailing(out), ", "))
	}
	// Exit 0 says every name in names is there and green. Its summary line has
	// to say so too: a script that printed nothing checked nothing.
	if !strings.Contains("\n"+out, "\nmerge-checks: "+q.repo+"@"+q.sha+": ") {
		return errors.New("merge-checks.sh exit 0 without its summary line")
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
		Parents *[]struct{ SHA *string }
		Files   *[]struct{ Filename, Status *string }
	}
	if err := q.read("commits/"+q.sha, &c); err != nil {
		return err
	}
	if c.SHA == nil || c.Parents == nil || c.Files == nil {
		return missing("sha, parents or files for the head")
	}
	path := "docs/work/" + q.item + "/review.md"
	for _, p := range *c.Parents {
		if p.SHA == nil || !shaRE.MatchString(*p.SHA) {
			return missing("sha for a parent of the head")
		}
	}
	if *c.SHA != q.sha {
		return refuse("GitHub answers for %s, not the head", *c.SHA)
	}
	if len(*c.Parents) != 1 {
		return refuse("the head isn't a review commit: it has %d parents", len(*c.Parents))
	}
	ok := regexp.MustCompile(`^docs/work/` + q.item + `/review(-[0-9]+)?\.md$`)
	found := false
	for _, f := range *c.Files {
		if f.Filename == nil || f.Status == nil {
			return missing("name or status for a file of the head")
		}
		if !ok.MatchString(*f.Filename) || (*f.Status != "added" && *f.Status != "modified") {
			return refuse("the head isn't a review commit: %s %s", *f.Status, *f.Filename)
		}
		found = found || *f.Filename == path
	}
	if !found {
		return refuse("the head doesn't write %s", path)
	}
	return nil
}

// verdict is whether the review on the head lets the merge happen: a pass, or
// the landing condition of stages/review.md from attempt 2 on (factory#231).
func (q query) verdict() error {
	dir := "contents/docs/work/" + q.item
	b, err := q.o.Get("repos/" + q.repo + "/" + dir + "/review.md?ref=" + q.sha)
	if err != nil {
		return err
	}
	v, err := iteration.ReviewVerdict(b, q.repo+"#"+q.item)
	if err != nil {
		return err
	}
	var open []string
	critical := false
	for _, f := range v.Findings {
		if f.Status != "fixed" && slices.Contains(v.Safety, f.ID) {
			return refuse("the review has a safety finding that isn't fixed: %s", f.ID)
		}
		if f.Status == "open" && f.Severity != "nice-to-have" {
			open = append(open, f.ID)
			critical = critical || f.Severity == "critical"
		}
	}
	switch {
	case v.Pass:
		return nil
	case critical:
		return refuse("the review failed with a critical finding open, among %s", strings.Join(open, ", "))
	case v.Attempt == 1:
		return refuse("the review failed at attempt 1: %s open", strings.Join(open, ", "))
	}
	return q.earlierReview(dir)
}

// earlierReview refuses when the head's tree holds no earlier review of the
// item: the landing condition starts at attempt 2.
func (q query) earlierReview(dir string) error {
	var files *[]struct{ Name, Type *string }
	if err := q.read(dir+"?ref="+q.sha, &files); err != nil {
		return err
	}
	if files == nil {
		return missing("list of the item's files")
	}
	found := false
	for _, f := range *files {
		if f.Name == nil || f.Type == nil {
			return missing("name or type for one of the item's files")
		}
		found = found || *f.Type == "file" && earlierRE.MatchString(*f.Name)
	}
	if !found {
		return refuse("the review failed and says it isn't the first, but no earlier review-<k>.md is beside it")
	}
	return nil
}

// Most commits and files GitHub lists in one compare answer (per_page=100;
// files: the REST compare docs' 300). A pull request past either can't be
// counted, so it is unreadable, never a pass.
const maxCommits, maxFiles = 100, 300

// rounds refuses a review round past the retry budget that has no override
// line of Alexis's in the manifest (factory#253). It counts them from two
// independent records and takes the higher: the manifest's execute entries, and
// GitHub's, the rounds on every pull request linked to the item (factory#256).
// So a hand session that never reopened execute is counted too.
func (q query) rounds() error {
	mb, err := q.o.ReadFile(q.manifest)
	if err != nil {
		return fmt.Errorf("the manifest can't be read: %w", err)
	}
	fm, err := manifest.Frontmatter(q.manifest, mb)
	if err != nil {
		return err
	}
	var head struct {
		ID   any `yaml:"id"`
		Repo any `yaml:"repo"`
	}
	if err = yamlio.Decode(fm, &head); err != nil {
		return fmt.Errorf("the manifest's frontmatter can't be read: %w", err)
	}
	if id, ok := head.ID.(int); !ok || strconv.Itoa(id) != q.item || head.Repo != q.repo {
		return fmt.Errorf("the manifest is for %v#%v, not %s#%s", head.Repo, head.ID, q.repo, q.item)
	}
	entries, sp, err := manifest.ExecuteEntries(q.manifest, mb)
	if err != nil {
		return fmt.Errorf("the manifest: %w", err)
	}
	budget, err := q.o.Budget()
	if err != nil {
		return err
	}
	byCommits, byFiles, err := q.reviewWrites()
	if err != nil {
		return err
	}
	b, err := q.o.Get("repos/" + q.repo + "/contents/docs/work/" + q.item + "/review.md?ref=" + q.sha)
	if err != nil {
		return err
	}
	v, err := iteration.ReviewVerdict(b, q.repo+"#"+q.item)
	if err != nil {
		return err
	}
	rows, err := clock.Rows(mb)
	if err != nil {
		return fmt.Errorf("the manifest: %w", err)
	}
	own, earlier, prs, err := q.linkedRounds(sp, clock.Attempts(rows, "review"))
	if err != nil {
		return err
	}
	// The head's tree and the review's own attempt count too (review 1 F1),
	// but not for a split item, whose budget is its current planned PR's
	// (clock.Split): the tree holds the earlier planned PRs' reviews, and
	// factory run numbers a review across the whole item (review 1 F2).
	inTree, attempt := 0, 0
	if sp.Planned == 0 {
		if inTree, err = q.reviewFiles(); err != nil {
			return err
		}
		attempt = v.Attempt
	}
	n := max(entries, max(byCommits, byFiles, own)+earlier, inTree, attempt)
	var lack []string
	for k := budget + 1; k <= n; k++ {
		if !sp.HasOverride(mb, k) {
			lack = append(lack, "'"+sp.OverrideLine(k)+"'")
		}
	}
	if len(lack) > 0 {
		how := fmt.Sprintf("%d execute entries in the manifest, %d commits write review.md, %d review files added, %d rounds by its commits, %d rounds on %d other pull requests linked to the item", entries, byCommits, byFiles, own, earlier, prs)
		if sp.Planned == 0 {
			how += fmt.Sprintf(", %d review files in the tree, the review says attempt %d", inTree, attempt)
		} else {
			how += fmt.Sprintf(", for PR %d of the split plan", sp.PR)
		}
		return refuse("%d review rounds (%s); retry_budget is %d, and the manifest lacks %s", n, how, budget, strings.Join(lack, ", "))
	}
	return nil
}

// reviewFiles counts the item's review files in the head's tree: review.md
// and each review-<k>.md.
func (q query) reviewFiles() (int, error) {
	var files *[]struct{ Name, Type *string }
	if err := q.read("contents/docs/work/"+q.item+"?ref="+q.sha, &files); err != nil {
		return 0, err
	}
	if files == nil {
		return 0, missing("list of the item's files")
	}
	n := 0
	for _, f := range *files {
		if f.Name == nil || f.Type == nil {
			return 0, missing("name or type for one of the item's files")
		}
		if *f.Type == "file" && (*f.Name == "review.md" || earlierRE.MatchString(*f.Name)) {
			n++
		}
	}
	return n, nil
}

// reviewWrites counts the pull request's commits that write the item's
// review.md, and the review files the pull request adds.
func (q query) reviewWrites() (int, int, error) {
	var c struct {
		Total   *int `json:"total_commits"`
		Commits *[]struct{ SHA *string }
		Files   *[]struct{ Filename, Status *string }
	}
	if err := q.read("compare/main..."+q.sha+"?per_page=100", &c); err != nil {
		return 0, 0, err
	}
	if c.Total == nil || c.Commits == nil || c.Files == nil {
		return 0, 0, missing("total_commits, commits or files for the comparison with main")
	}
	if *c.Total > len(*c.Commits) || len(*c.Commits) >= maxCommits || len(*c.Files) >= maxFiles {
		return 0, 0, fmt.Errorf("the pull request has %d commits and %d files listed (of %d commits); past %d commits or %d files its rounds can't be counted", len(*c.Commits), len(*c.Files), *c.Total, maxCommits-1, maxFiles-1)
	}
	own := map[string]bool{}
	for _, k := range *c.Commits {
		if k.SHA == nil || !shaRE.MatchString(*k.SHA) {
			return 0, 0, missing("sha for a commit of the pull request")
		}
		own[*k.SHA] = true
	}
	files := 0
	ok := regexp.MustCompile(`^docs/work/` + q.item + `/review(-[0-9]+)?\.md$`)
	for _, f := range *c.Files {
		if f.Filename == nil || f.Status == nil {
			return 0, 0, missing("name or status for a file of the pull request")
		}
		if ok.MatchString(*f.Filename) && slices.Contains([]string{"added", "renamed", "copied"}, *f.Status) {
			files++
		}
	}
	var hist *[]struct{ SHA *string }
	if err := q.read("commits?sha="+q.sha+"&path=docs/work/"+q.item+"/review.md&per_page=100", &hist); err != nil {
		return 0, 0, err
	}
	if hist == nil {
		return 0, 0, missing("list of the commits that write review.md")
	}
	if len(*hist) >= maxCommits {
		return 0, 0, fmt.Errorf("%d or more commits write review.md; past %d they can't be counted", maxCommits, maxCommits-1)
	}
	commits := 0
	for _, k := range *hist {
		if k.SHA == nil || !shaRE.MatchString(*k.SHA) {
			return 0, 0, missing("sha for a commit that writes review.md")
		}
		if own[*k.SHA] {
			commits++
		}
	}
	return commits, files, nil
}
