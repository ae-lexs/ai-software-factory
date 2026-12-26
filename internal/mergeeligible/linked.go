package mergeeligible

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/iteration"
)

// GitHub's limits: its largest page, the most commits it lists for a pull
// request and the most files for a commit, over all pages. maxTimeline bounds
// an item's timeline, in pages.
const perPage, maxPRCommits, maxCommitFiles, maxTimeline = 100, 250, 3000, 50

// tally is what a pull request's commits say of its review rounds.
type tally struct {
	writes  int             // commits that write review.md
	added   map[string]bool // review files added
	attempt int             // the highest attempt its reviews state
}

// rounds is the most of the three. A review's attempt is the attempt on its
// pull request (schemas/review.schema.yaml), so a hand session that commits
// two rounds at once is counted by it; but factory run numbers reviews across
// the item, by its launches, so an attempt they explain says nothing of this
// pull request alone.
func (t tally) rounds(launches int) int {
	n := max(t.writes, len(t.added))
	if t.attempt > launches {
		n = max(n, t.attempt)
	}
	return n
}

// change is what a commit does to one of the item's review files.
type change struct{ commit, name, status, blob string }

// linkedRounds counts the review rounds of the pull request asked about, and
// of the item's other ones added up, whatever became of them: a revert or an
// overwrite of their review files on main doesn't lose them (factory#256). It
// reads the files of every commit GitHub keeps for each pull request, not a
// path's history, which leaves out commits on the far side of a merge. A
// commit on two pull requests counts once. launches is how many reviews
// factory run launched for the item. It says how many others there are.
func (q query) linkedRounds(sp clock.Split, launches int) (int, int, int, error) {
	prs, err := q.linked(sp)
	if err != nil {
		return 0, 0, 0, err
	}
	tallies := make([]tally, len(prs))
	merges := make([][]change, len(prs))
	seen, blobs := map[string]bool{}, map[string]bool{}
	for i, pr := range prs {
		tallies[i].added = map[string]bool{}
		commits, err := q.commitsOf(pr)
		if err != nil {
			return 0, 0, 0, fmt.Errorf("the commits of #%d: %w", pr, err)
		}
		if i == 0 && !slices.Contains(commits, q.sha) {
			return 0, 0, 0, fmt.Errorf("the commits of #%d don't hold its head", pr)
		}
		for _, sha := range commits {
			if seen[sha] {
				continue
			}
			seen[sha] = true
			merge, changes, err := q.reviewChanges(sha)
			if err != nil {
				return 0, 0, 0, fmt.Errorf("a commit of #%d: %w", pr, err)
			}
			if merge {
				merges[i] = append(merges[i], changes...)
				continue
			}
			for _, c := range changes {
				blobs[c.blob] = true
			}
			if err := q.count(&tallies[i], changes); err != nil {
				return 0, 0, 0, err
			}
		}
	}
	// A merge brings in main's review files, which another pull request's
	// commits wrote: it is a round only for a text none of them wrote.
	for i := range prs {
		for _, c := range merges[i] {
			if blobs[c.blob] {
				continue
			}
			if err := q.count(&tallies[i], []change{c}); err != nil {
				return 0, 0, 0, err
			}
		}
	}
	earlier := 0
	for _, t := range tallies[1:] {
		earlier += t.rounds(launches)
	}
	return tallies[0].rounds(launches), earlier, len(prs) - 1, nil
}

// count adds a commit's changes to t.
func (q query) count(t *tally, changes []change) error {
	for _, c := range changes {
		if c.status != "modified" && c.status != "changed" {
			t.added[c.name] = true
		}
		if c.name != "review.md" {
			continue
		}
		t.writes++
		b, err := q.o.Get("repos/" + q.repo + "/contents/docs/work/" + q.item + "/review.md?ref=" + c.commit)
		if err != nil {
			return err
		}
		n, err := iteration.ReviewAttempt(b)
		if err != nil {
			return fmt.Errorf("the review in commit %s: %w", c.commit, err)
		}
		t.attempt = max(t.attempt, n)
	}
	return nil
}

// linked are the repo's pull requests that name the item, by its timeline on
// GitHub: the one asked about first, which has to be among them, as one that
// isn't linked wouldn't be counted when the next one is asked about. For a
// split item, those closed before its current planned PR opened are left out,
// as the attempt guard leaves out their execute entries.
func (q query) linked(sp clock.Split) ([]int, error) {
	self, err := strconv.Atoi(q.pr)
	if err != nil {
		return nil, err
	}
	prs := []int{self}
	found := false
	for page := 1; ; page++ {
		if page > maxTimeline {
			return nil, fmt.Errorf("the item's timeline has more than %d pages", maxTimeline)
		}
		var events *[]struct {
			Event  *string
			Source *struct {
				Issue *struct {
					Number *int
					Closed *time.Time `json:"closed_at"`
					PR     *struct{}  `json:"pull_request"`
					Repo   *struct {
						Name *string `json:"full_name"`
					} `json:"repository"`
				}
			}
		}
		if err := q.read(fmt.Sprintf("issues/%s/timeline?per_page=%d&page=%d", q.item, perPage, page), &events); err != nil {
			return nil, err
		}
		if events == nil {
			return nil, missing("timeline for the item")
		}
		for _, e := range *events {
			if e.Event == nil {
				return nil, missing("name for an event of the item's timeline")
			}
			if *e.Event != "cross-referenced" {
				continue
			}
			if e.Source == nil || e.Source.Issue == nil || e.Source.Issue.Number == nil || e.Source.Issue.Repo == nil || e.Source.Issue.Repo.Name == nil {
				return nil, missing("source for a reference to the item")
			}
			i := e.Source.Issue
			if i.PR == nil || *i.Repo.Name != q.repo {
				continue
			}
			found = found || *i.Number == self
			if i.Closed != nil && i.Closed.Before(sp.Since) || slices.Contains(prs, *i.Number) {
				continue
			}
			prs = append(prs, *i.Number)
		}
		if len(*events) < perPage {
			break
		}
	}
	if !found {
		return nil, refuse("#%s isn't linked to #%s, so its rounds would be lost to the next pull request: name #%s in its description", q.pr, q.item, q.item)
	}
	return prs, nil
}

// commitsOf are a pull request's commits, as GitHub lists them.
func (q query) commitsOf(pr int) ([]string, error) {
	var own []string
	for page := 1; ; page++ {
		var commits *[]struct{ SHA *string }
		if err := q.read(fmt.Sprintf("pulls/%d/commits?per_page=%d&page=%d", pr, perPage, page), &commits); err != nil {
			return nil, err
		}
		if commits == nil {
			return nil, missing("list of the pull request's commits")
		}
		for _, c := range *commits {
			if c.SHA == nil || !shaRE.MatchString(*c.SHA) {
				return nil, missing("sha for a commit of the pull request")
			}
			own = append(own, *c.SHA)
		}
		if len(own) >= maxPRCommits {
			return nil, errors.New("there are as many as GitHub lists, or more, so they can't all be read")
		}
		if len(*commits) < perPage {
			return own, nil
		}
	}
}

// reviewChanges are what a commit writes of the item's review files, one it
// deletes left out, and whether the commit is a merge.
func (q query) reviewChanges(sha string) (bool, []change, error) {
	re := regexp.MustCompile(`^docs/work/` + q.item + `/(review(?:-[0-9]+)?\.md)$`)
	var out []change
	for page := 1; ; page++ {
		var c struct {
			SHA     *string
			Parents *[]struct{ SHA *string }
			Files   *[]struct{ Filename, Status, SHA *string }
		}
		if err := q.read(fmt.Sprintf("commits/%s?per_page=%d&page=%d", sha, perPage, page), &c); err != nil {
			return false, nil, err
		}
		if c.SHA == nil || *c.SHA != sha || c.Parents == nil || c.Files == nil {
			return false, nil, missing("sha, parents or files for commit " + sha)
		}
		for _, f := range *c.Files {
			if f.Filename == nil || f.Status == nil {
				return false, nil, missing("name or status for a file of commit " + sha)
			}
			m := re.FindStringSubmatch(*f.Filename)
			if m == nil || *f.Status == "removed" {
				continue
			}
			if f.SHA == nil || *f.SHA == "" {
				return false, nil, missing("sha for a review file of commit " + sha)
			}
			out = append(out, change{sha, m[1], *f.Status, *f.SHA})
		}
		if page*perPage >= maxCommitFiles {
			return false, nil, fmt.Errorf("commit %s has as many files as GitHub lists, or more, so they can't all be read", sha)
		}
		if len(*c.Files) < perPage {
			return len(*c.Parents) > 1, out, nil
		}
	}
}
