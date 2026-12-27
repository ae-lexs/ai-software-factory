package metrics

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/train"
)

// change is one merged pull request.
type change struct {
	number        int
	commit        string
	first, merged time.Time
}

// changes is every pull request merged to repo's main, oldest merge first. One
// page that can't be read refuses them all.
func changes(ctx context.Context, repo string, o Opts) ([]change, error) {
	var out []change
	bad := func(why string) ([]change, error) {
		return nil, fmt.Errorf("%w: GitHub's list of merged pull requests: %s", errRefused, why)
	}
	for cursor := ""; ; {
		b, err := o.Merged(ctx, repo, cursor)
		if err != nil {
			return bad(err.Error())
		}
		var a struct {
			Errors []any
			Data   struct {
				Repository *struct {
					PullRequests struct {
						PageInfo struct {
							HasNextPage *bool
							EndCursor   string
						}
						Nodes []struct {
							Number      int
							MergedAt    time.Time
							MergeCommit struct{ Oid string }
							Commits     struct {
								Nodes []struct {
									Commit struct{ AuthoredDate time.Time }
								}
							}
						}
					}
				}
			}
		}
		if err := json.Unmarshal(b, &a); err != nil {
			return bad(err.Error())
		}
		if len(a.Errors) > 0 || a.Data.Repository == nil || a.Data.Repository.PullRequests.PageInfo.HasNextPage == nil {
			return bad("an error, or not a whole page")
		}
		prs := a.Data.Repository.PullRequests
		for _, n := range prs.Nodes {
			if n.Number == 0 || n.MergedAt.IsZero() || n.MergeCommit.Oid == "" || len(n.Commits.Nodes) == 0 || n.Commits.Nodes[0].Commit.AuthoredDate.IsZero() {
				return bad(fmt.Sprintf("#%d has no merge, or no first commit", n.Number))
			}
			out = append(out, change{n.Number, n.MergeCommit.Oid, n.Commits.Nodes[0].Commit.AuthoredDate, n.MergedAt})
		}
		if !*prs.PageInfo.HasNextPage {
			slices.SortFunc(out, func(a, b change) int { return a.merged.Compare(b.merged) })
			return out, nil
		}
		if prs.PageInfo.EndCursor == "" || prs.PageInfo.EndCursor == cursor {
			return bad("a page with no next one")
		}
		cursor = prs.PageInfo.EndCursor
	}
}

// keys is the four keys of one repo, as numbers.
type keys struct {
	what             string      // what a deployment is
	deploys          []time.Time // the good ones
	lead             []time.Duration
	failed, attempts int
	restored         []time.Duration
	notRestored      int
	rate, restore    string   // as they are printed
	notes            []string // what isn't measured
}

func dora(ctx context.Context, r config.Repo, w work, p period, o Opts, out io.Writer) ([]string, error) {
	all, err := changes(ctx, r.Name, o)
	if err != nil {
		return nil, err
	}
	in := slices.DeleteFunc(slices.Clone(all), func(c change) bool { return !p.has(c.merged) })
	on, err := train.MainSince(ctx, r.Clone, p.from) // fetches, so a deployed commit is there
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRefused, err)
	}
	var k keys
	d, err := train.ReadDeclared(o.Clone, r.Name)
	trained := err == nil
	switch {
	case trained:
		k, err = byDeploy(ctx, r, d, all, p)
	case errors.Is(err, train.ErrNoTrain):
		k, err = byMerge(in), nil
	}
	if err != nil {
		return nil, fmt.Errorf("%w: %w", errRefused, err)
	}
	outside := 0
	for _, sha := range on {
		if !slices.ContainsFunc(in, func(c change) bool { return c.commit == sha }) {
			outside++
		}
	}
	if outside > 0 {
		k.notes = append(k.notes, fmt.Sprintf("Commits that reached main with no pull request, not measured: %d.", outside))
	}
	broke, restored, open, unmatched, bad := repaired(r.Name, w.repairs, all, p)
	if !trained {
		k.failed, k.attempts, k.restored, k.notRestored = broke, len(in), restored, open
	}
	// Only what an item says is known, so it is the least there is, and none
	// said isn't none failed.
	rate, restore := "none to measure", "none to measure"
	switch {
	case broke > 0:
		rate, restore = "at least "+percent(broke, len(in)), spread(restored, open)
	case len(in) > 0:
		rate, restore = unknown, unknown
	}
	k.rate, k.restore = percent(k.failed, k.attempts), spread(k.restored, k.notRestored)
	if !trained {
		k.rate, k.restore = rate, restore
	}
	k.print(out, r.Name, p)
	if trained {
		if broke > 0 {
			rate += "; time to repair: " + restore
		}
		fmt.Fprintf(out, "| Changes repaired after their merge | %s |\n", rate)
	}
	w.print(out)
	if unmatched > 0 {
		k.notes = append(k.notes, fmt.Sprintf("Finished repairs whose own pull request isn't one merged to main, so their time isn't known: %d. They count as not restored.", unmatched))
	}
	for _, n := range k.notes {
		fmt.Fprintf(out, "- %s\n", n)
	}
	if n := len(w.bad) + len(bad); n > 0 {
		fmt.Fprintf(out, "- "+leftOut+" The numbers above are without them.\n", n)
	}
	fmt.Fprintln(out)
	return bad, nil
}

const unknown = "not known: no item says that it repairs one of these"

func byMerge(in []change) keys {
	k := keys{what: "a merge to main"}
	for _, c := range in {
		k.deploys = append(k.deploys, c.merged)
		k.lead = append(k.lead, max(0, c.merged.Sub(c.first)))
	}
	return k
}

func byDeploy(ctx context.Context, r config.Repo, d train.Declared, all []change, p period) (keys, error) {
	k := keys{what: "a deploy to " + d.Environment}
	env, err := train.ReadEnvironment(r.Root, r.Name, d.Environment)
	if err != nil {
		return k, err
	}
	es, err := train.ReadEvents(env.Events, r.Name, d.Environment)
	if err != nil {
		return k, err
	}
	slices.SortStableFunc(es, func(a, b train.Event) int { return a.Finished.Compare(b.Finished) })
	prev := ""
	out := map[int]time.Time{} // when a change was first deployed; zero for one in the first deploy on record
	for i, e := range es {
		if e.Outcome == "success" {
			shas, err := train.Between(ctx, r.Clone, prev, e.Commit, d.Paths)
			if err != nil {
				return k, err
			}
			for _, c := range all {
				if _, seen := out[c.number]; seen || !slices.Contains(shas, c.commit) {
					continue
				}
				if prev == "" {
					out[c.number] = time.Time{}
					continue
				}
				out[c.number] = e.Finished
				if p.has(e.Finished) {
					k.lead = append(k.lead, max(0, e.Finished.Sub(c.first)))
				}
			}
			prev = e.Commit
		}
		if !p.has(e.Finished) {
			continue
		}
		k.attempts++
		if e.Outcome == "success" {
			k.deploys = append(k.deploys, e.Finished)
			continue
		}
		k.failed++
		if j := slices.IndexFunc(es[i:], func(n train.Event) bool { return n.Outcome == "success" }); j >= 0 {
			k.restored = append(k.restored, es[i+j].Finished.Sub(e.Finished))
		} else {
			k.notRestored++
		}
	}
	in, first, rest := 0, 0, 0
	for _, c := range all {
		if !p.has(c.merged) {
			continue
		}
		switch at, seen := out[c.number]; {
		case !seen:
			rest++
		case at.IsZero():
			first++
		default:
			in++
		}
	}
	k.notes = append(k.notes, fmt.Sprintf("Lead time is over the %d changes a deploy of the period took out first. Of the %d merged in the period, %d are among them; %d were in the first good deploy on record, so when they went out isn't known; %d touch nothing a deploy takes, or aren't deployed.", len(k.lead), in+first+rest, in, first, rest))
	return k, nil
}

// repaired is how many of the period's changes an item says it repairs, the
// time each took, those with a repair that hasn't merged, and the finished
// repairs among them. A repair of a pull request that never merged is a wrong
// record.
func repaired(repo string, rs []repair, all []change, p period) (broke int, took []time.Duration, open, unmatched int, bad []string) {
	merged := map[int]change{}
	for _, c := range all {
		merged[c.number] = c
	}
	last := map[int]time.Time{}
	waits := map[int]bool{}
	for _, r := range rs {
		c, ok := merged[r.of]
		if !ok {
			bad = append(bad, fmt.Sprintf("%s#%d: it repairs #%d, which isn't a pull request merged to main", repo, r.item, r.of))
			continue
		}
		by, done := merged[r.pr]
		if done && !by.merged.After(c.merged) {
			bad = append(bad, fmt.Sprintf("%s#%d: it repairs #%d, which merged after it", repo, r.item, r.of))
			continue
		}
		if !p.has(c.merged) {
			continue
		}
		waits[r.of] = waits[r.of] || !done
		if !done && r.finished {
			unmatched++
		}
		if done && by.merged.After(last[r.of]) {
			last[r.of] = by.merged
		}
	}
	for n, w := range waits {
		if w {
			open++
		} else {
			took = append(took, last[n].Sub(merged[n].merged))
		}
	}
	return len(waits), took, open, unmatched, bad
}

func (k keys) print(w io.Writer, repo string, p period) {
	fmt.Fprintf(w, "## %s, %s to %s (%d days)\n\nA deployment here is %s.\n\n| Measure | Value |\n|---|---|\n", repo, p.from.Format(time.DateOnly), p.to.Format(time.DateOnly), p.days, k.what)
	on := map[string]bool{}
	for _, t := range k.deploys {
		on[t.UTC().Format(time.DateOnly)] = true
	}
	fmt.Fprintf(w, "| Deployment frequency | %d, %.1f a week, on %d days |\n", len(k.deploys), float64(len(k.deploys))*7/float64(p.days), len(on))
	fmt.Fprintf(w, "| Lead time for changes | %s |\n", spread(k.lead, 0))
	fmt.Fprintf(w, "| Change failure rate | %s |\n| Time to restore | %s |\n", k.rate, k.restore)
}

func (w work) print(out io.Writer) {
	back := 0
	var held, again time.Duration
	unclaimed := 0
	for _, it := range w.built {
		if it.Reopened > 0 {
			back++
		}
		if it.Claims == 0 {
			unclaimed++
		}
		again += it.Rework
		for _, d := range it.Stage { // not Actual, which is cut to the minute
			held += d
		}
	}
	share := "not known"
	if held > 0 {
		share = fmt.Sprintf("%.0f%% of %.0f h held", 100*again.Hours()/held.Hours(), held.Hours())
	}
	fmt.Fprintf(out, "| Rework: finished items sent back | %s |\n| Rework: time in a stage's later visits | %s |\n", percent(back, len(w.built)), share)
	all, fixed, last, _ := w.stops()
	gate := "none to measure"
	switch {
	case fixed > 0:
		gate = "at least " + percent(fixed, all)
	case all > 0:
		gate = fmt.Sprintf("not known: no later review says so, over %d", all)
	}
	fmt.Fprintf(out, "| Gate precision: review stops known to have led to a fix | %s |\n\n", gate)
	fmt.Fprintf(out, "- Of the other review stops, %d have no later review, and %d have one that doesn't say a finding of theirs was fixed. %s\n", last, all-fixed-last, w.unread())
	fmt.Fprintf(out, "- A change counts as repaired only when an item's manifest says so (repairs:). Items that do, over all time: %d.\n", len(w.repairs))
	if w.dropped > 0 {
		fmt.Fprintf(out, "- Items that say so but were closed without finishing, so not counted: %d.\n", w.dropped)
	}
	if unclaimed > 0 {
		fmt.Fprintf(out, "- Finished items with no claim on record, so no time held: %d.\n", unclaimed)
	}
}

func percent(n, of int) string {
	if of == 0 {
		return "none to measure"
	}
	return fmt.Sprintf("%d of %d (%d%%)", n, of, (200*n+of)/(2*of))
}

// spread is the median, the 90th percentile (nearest rank) and the count.
func spread(ds []time.Duration, open int) string {
	var parts []string
	if n := len(ds); n > 0 {
		s := slices.Sorted(slices.Values(ds))
		parts = append(parts, fmt.Sprintf("median %s, 90th percentile %s, over %d", short((s[(n-1)/2]+s[n/2])/2), short(s[(9*n+9)/10-1]), n))
	}
	if open > 0 {
		parts = append(parts, fmt.Sprintf("not restored: %d", open))
	}
	if len(parts) == 0 {
		return "none to measure"
	}
	return strings.Join(parts, "; ")
}

func short(d time.Duration) string {
	m := int(d.Round(time.Minute) / time.Minute)
	switch {
	case m < 60:
		return fmt.Sprintf("%d min", m)
	case m < 48*60:
		return fmt.Sprintf("%d h %02d min", m/60, m%60)
	}
	return fmt.Sprintf("%.1f days", float64(m)/60/24)
}
