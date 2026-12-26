package mergeeligible

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
)

// perPage is GitHub's largest page. maxPRCommits is the most commits GitHub
// lists for a pull request, over all pages; maxTimeline bounds an item's
// timeline, in pages.
const perPage, maxPRCommits, maxTimeline = 100, 250, 50

// earlierRounds counts the review rounds on the item's other pull requests,
// whatever became of them, so that a revert or an overwrite of their review
// files on main doesn't lose them (factory#256). It says how many it read.
func (q query) earlierRounds(sp clock.Split) (int, int, error) {
	prs, err := q.linked(sp)
	if err != nil {
		return 0, 0, err
	}
	rounds := 0
	for _, pr := range prs {
		n, err := q.roundsOn(pr)
		if err != nil {
			return 0, 0, fmt.Errorf("the rounds of #%d, linked to the item: %w", pr, err)
		}
		rounds += n
	}
	return rounds, len(prs), nil
}

// linked are the repo's pull requests that name the item, by its timeline on
// GitHub, but for the one asked about, which has to be among them: one that
// isn't linked wouldn't be counted when the next one is asked about. For a
// split item, those closed before its current planned PR opened are left out,
// as the attempt guard leaves out their execute entries.
func (q query) linked(sp clock.Split) ([]int, error) {
	var prs []int
	self := false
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
			if strconv.Itoa(*i.Number) == q.pr {
				self = true
				continue
			}
			if i.Closed != nil && i.Closed.Before(sp.Since) || slices.Contains(prs, *i.Number) {
				continue
			}
			prs = append(prs, *i.Number)
		}
		if len(*events) < perPage {
			break
		}
	}
	if !self {
		return nil, refuse("#%s isn't linked to #%s, so its rounds would be lost to the next pull request: name #%s in its description", q.pr, q.item, q.item)
	}
	return prs, nil
}

// roundsOn counts a pull request's review rounds from its commits, which
// GitHub keeps after a merge, a close or a revert: the commits that write the
// item's review.md or, when more, the review files they add (a hand session
// may commit several rounds at once, as #252 did). A commit that only deletes
// them, as a revert's does, is no round.
func (q query) roundsOn(pr int) (int, error) {
	own, err := q.commitsOf(pr)
	if err != nil || len(own) == 0 {
		return 0, err
	}
	var p struct{ Head struct{ SHA *string } }
	if err := q.read("pulls/"+strconv.Itoa(pr), &p); err != nil {
		return 0, err
	}
	if p.Head.SHA == nil || !slices.Contains(own, *p.Head.SHA) {
		return 0, missing("head among the pull request's commits")
	}
	var hist *[]struct{ SHA *string }
	if err := q.read(fmt.Sprintf("commits?sha=%s&path=docs/work/%s&per_page=%d", *p.Head.SHA, q.item, perPage), &hist); err != nil {
		return 0, err
	}
	if hist == nil {
		return 0, missing("list of the commits that change the item's files")
	}
	if len(*hist) >= perPage {
		return 0, fmt.Errorf("%d or more commits change the item's files; past %d they can't be counted", perPage, perPage-1)
	}
	writes := 0
	added := map[string]bool{}
	ok := regexp.MustCompile(`^docs/work/` + q.item + `/review(-[0-9]+)?\.md$`)
	for _, h := range *hist {
		if h.SHA == nil || !shaRE.MatchString(*h.SHA) {
			return 0, missing("sha for a commit that changes the item's files")
		}
		if !slices.Contains(own, *h.SHA) {
			continue
		}
		var c struct {
			SHA   *string
			Files *[]struct{ Filename, Status *string }
		}
		if err := q.read("commits/"+*h.SHA, &c); err != nil {
			return 0, err
		}
		if c.SHA == nil || *c.SHA != *h.SHA || c.Files == nil {
			return 0, missing("sha or files for commit " + *h.SHA)
		}
		if len(*c.Files) >= maxFiles {
			return 0, fmt.Errorf("commit %s has %d files listed; past %d they can't be counted", *h.SHA, len(*c.Files), maxFiles-1)
		}
		for _, f := range *c.Files {
			if f.Filename == nil || f.Status == nil {
				return 0, missing("name or status for a file of commit " + *h.SHA)
			}
			if !ok.MatchString(*f.Filename) || *f.Status == "removed" {
				continue
			}
			if *f.Filename == "docs/work/"+q.item+"/review.md" {
				writes++
			}
			if *f.Status != "modified" && *f.Status != "changed" {
				added[*f.Filename] = true
			}
		}
	}
	return max(writes, len(added)), nil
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
			return nil, errors.New("the pull request has as many commits as GitHub lists, or more, so they can't all be read")
		}
		if len(*commits) < perPage {
			return own, nil
		}
	}
}
