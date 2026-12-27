package metrics

import (
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/appetite"
	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/iteration"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// work is what a repo's work folders say about a period.
type work struct {
	built   []appetite.Item // finished in the period, with an execute stage
	repairs []repair        // on record, whenever they were made
	back    []sentBack
	reviews []review
	noList  int // reviews in the period from before the findings list
	odd     int // review files under a name that isn't a review's
	bad     []string
}

// repair is an item that says which merged pull request it repairs.
type repair struct{ item, pr, of int }

type sentBack struct {
	item          int
	stage, reason string
	at            time.Time
}

type review struct {
	item     int
	group    string // of a split item, which pull request
	order    int
	findings []iteration.Finding
	body     string
}

var numberRE = regexp.MustCompile(`^[1-9][0-9]*$`)

// readWork reads every item of r. An item that can't be read is named in bad.
func readWork(r config.Repo, p period) (work, error) {
	var w work
	ents, err := os.ReadDir(r.Root)
	if err != nil {
		return w, fmt.Errorf("%w: its work root can't be read: %w", errRefused, err)
	}
	for _, e := range ents {
		if !numberRE.MatchString(e.Name()) {
			continue
		}
		if err := w.item(r, e.Name(), p); err != nil {
			w.bad = append(w.bad, fmt.Sprintf("%s#%s: %v", r.Name, e.Name(), err))
		}
	}
	slices.SortStableFunc(w.back, func(a, b sentBack) int { return a.at.Compare(b.at) })
	return w, nil
}

func (w *work) item(r config.Repo, id string, p period) error {
	dir := filepath.Join(r.Root, id)
	path := filepath.Join(dir, "manifest.md")
	it, err := appetite.Read(path, p.to)
	if err != nil {
		return err
	}
	if !strings.EqualFold(it.Repo, r.Name) || strconv.Itoa(it.ID) != id {
		return fmt.Errorf("its manifest is %s#%d's", it.Repo, it.ID)
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: a manifest under the configured work root
	if err != nil {
		return err
	}
	fm, err := manifest.Frontmatter(path, b)
	if err != nil {
		return err
	}
	var m struct {
		Repairs string `yaml:"repairs"`
		Stages  []struct{ Name, Left, Reopened string }
	}
	if err = yamlio.Decode(fm, &m); err != nil {
		return err
	}
	if m.Repairs != "" && (it.ClosedAs == "" || it.ClosedAs == "completed") { // one that was dropped repairs nothing
		of, ok := strings.CutPrefix(strings.ToLower(m.Repairs), strings.ToLower(r.Name)+"#")
		if !ok || !numberRE.MatchString(of) {
			return fmt.Errorf("repairs %q is not a pull request of %s", m.Repairs, r.Name)
		}
		rep := repair{item: it.ID}
		if rep.of, err = strconv.Atoi(of); err != nil {
			return err
		}
		if n, ok := strings.CutPrefix(it.PR, "https://github.com/"+r.Name+"/pull/"); ok && numberRE.MatchString(n) {
			if rep.pr, err = strconv.Atoi(n); err != nil {
				return err
			}
		}
		w.repairs = append(w.repairs, rep)
	}
	built := false
	for _, s := range m.Stages {
		built = built || s.Name == "execute"
		if s.Reopened == "" || appetite.NextPR(s.Reopened) {
			continue
		}
		at, err := time.Parse(time.RFC3339, s.Left)
		if err != nil {
			return err
		}
		if p.has(at) {
			w.back = append(w.back, sentBack{it.ID, s.Name, s.Reopened, at})
		}
	}
	if built && it.ClosedAs == "completed" && p.has(it.Closed) {
		w.built = append(w.built, it)
	}
	return w.readReviews(r.Name, it.ID, dir, p)
}

// A split item's reviews are review-pr2-1.md or review-1a-1.md.
var reviewRE = regexp.MustCompile(`^review(?:-(pr[0-9]+|[0-9]+[a-z]))?(?:-([0-9]+))?\.md$`)

func (w *work) readReviews(repo string, id int, dir string, p period) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var out []review
	var errs []error
	for _, e := range ents {
		m := reviewRE.FindStringSubmatch(e.Name())
		if m == nil {
			if strings.HasPrefix(e.Name(), "review") && strings.HasSuffix(e.Name(), ".md") {
				w.odd++
			}
			continue
		}
		rv, state, err := readReview(filepath.Join(dir, e.Name()), fmt.Sprintf("%s#%d", repo, id), p)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", e.Name(), err))
			continue
		}
		if state == before {
			w.noList++
		}
		if state != listed {
			continue
		}
		rv.item, rv.group = id, m[1]
		if rv.order == 0 {
			rv.order = math.MaxInt // review.md with no attempt is the last one
			if m[2] != "" {
				if rv.order, err = strconv.Atoi(m[2]); err != nil {
					errs = append(errs, err)
				}
			}
		}
		// The last review is often kept twice, as review.md and by its number,
		// and one copy may be edited since.
		if !slices.ContainsFunc(out, rv.same) {
			out = append(out, rv)
		}
	}
	slices.SortStableFunc(out, func(a, b review) int {
		if c := strings.Compare(a.group, b.group); c != 0 {
			return c
		}
		return a.order - b.order
	})
	w.reviews = append(w.reviews, out...)
	return errors.Join(errs...)
}

// What a review file is to this period.
const (
	outside = iota // of another time
	before         // in it, with no findings list
	listed         // in it, with one
)

func readReview(path, item string, p period) (review, int, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a review under the configured work root
	if err != nil {
		return review{}, outside, err
	}
	fm, err := manifest.Frontmatter(path, b)
	if err != nil {
		return review{}, outside, err
	}
	var r struct {
		Created  string `yaml:"created"`
		Findings *[]any `yaml:"findings"`
	}
	if err = yamlio.Decode(fm, &r); err != nil {
		return review{}, outside, err
	}
	day, err := time.Parse(time.DateOnly, r.Created)
	if err != nil {
		return review{}, outside, fmt.Errorf("its created date: %w", err)
	}
	// A date, not a time: the whole first day counts.
	if day.Before(p.from.Truncate(24*time.Hour)) || day.After(p.to.AddDate(0, 0, 1)) {
		return review{}, outside, nil
	}
	if r.Findings == nil {
		return review{}, before, nil
	}
	rv := review{body: string(b)}
	if rv.findings, err = iteration.ReviewFindings(b, item); err != nil {
		return rv, outside, err
	}
	rv.order, err = iteration.ReviewAttempt(b)
	return rv, listed, err
}

// same reports whether o is another copy of r.
func (r review) same(o review) bool {
	return o.group == r.group && o.order == r.order && slices.EqualFunc(o.findings, r.findings, func(a, b iteration.Finding) bool {
		return a.ID == b.ID && a.Severity == b.Severity && a.Kind == b.Kind
	})
}

func blocks(f iteration.Finding) bool { return f.Severity != "nice-to-have" }

// next is the review after the i-th, of the same item and pull request.
func (w work) next(i int) (review, bool) {
	if i+1 >= len(w.reviews) || w.reviews[i+1].item != w.reviews[i].item || w.reviews[i+1].group != w.reviews[i].group {
		return review{}, false
	}
	return w.reviews[i+1], true
}

// settled is what r says became of an earlier review's finding: fixed,
// deferred, or nothing. One that is open under the same id may be a new finding,
// since reviews use the ids again, so it says nothing.
func (r review) settled(id string) string {
	for _, f := range r.findings {
		if f.ID == id && f.Status != "open" {
			return f.Status
		}
	}
	return ""
}

// stops is what became of the reviews that stopped an item: how many the next
// review is known to have found a fix for, and how many have no next one.
func (w work) stops() (all, fixed, last int) {
	for i, r := range w.reviews {
		if n, _ := iteration.Blocking(r.findings); n == 0 {
			continue
		}
		all++
		next, ok := w.next(i)
		if !ok {
			last++
			continue
		}
		if slices.ContainsFunc(r.findings, func(f iteration.Finding) bool {
			return blocks(f) && f.Status == "open" && next.settled(f.ID) == "fixed"
		}) {
			fixed++
		}
	}
	return all, fixed, last
}

// said is a finding as its review's table has it, shortened.
func (r review) said(id string) string {
	for l := range strings.Lines(r.body) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(l), "|"), " | ")
		if strings.TrimSpace(cells[0]) != id || len(cells) < 3 {
			continue
		}
		long := slices.MaxFunc(cells, func(a, b string) int { return len(a) - len(b) })
		return shorten(strings.ReplaceAll(long, "**", ""))
	}
	return "(its text isn't in a table row of the review)"
}

func shorten(s string) string {
	r := []rune(strings.Join(strings.Fields(s), " "))
	if len(r) > 300 {
		return string(r[:300]) + "…"
	}
	return string(r)
}

// unread is the reviews that hold nothing this can count.
func (w work) unread() string {
	s := fmt.Sprintf("Reviews with no findings list, not read: %d.", w.noList)
	if w.odd > 0 {
		s += fmt.Sprintf(" Review files with another name, not read: %d.", w.odd)
	}
	return s
}

// corrections prints what the retrospective reads.
func (w work) corrections(out io.Writer, repo string, p period) {
	fmt.Fprintf(out, "## %s, corrections from %s to %s\n\n### Sent back: %d\n\n", repo, p.from.Format(time.DateOnly), p.to.Format(time.DateOnly), len(w.back))
	for _, b := range w.back {
		fmt.Fprintf(out, "- #%d, %s, %s: %s\n", b.item, b.stage, b.at.Format(time.DateOnly), shorten(b.reason))
	}
	type found struct {
		item             int
		id, status, text string
	}
	byKind := map[string][]found{}
	for i, r := range w.reviews {
		for _, f := range r.findings {
			if !blocks(f) {
				continue
			}
			// The review before had it, and this one says what became of it.
			if i > 0 && f.Status != "open" {
				if before, ok := w.next(i - 1); ok && before.item == r.item && slices.ContainsFunc(w.reviews[i-1].findings, func(g iteration.Finding) bool { return g.ID == f.ID }) {
					continue
				}
			}
			status := f.Status
			if next, ok := w.next(i); ok && status == "open" {
				if status = next.settled(f.ID); status == "" {
					status = "the next review doesn't say"
				}
			}
			id := f.ID
			if r.group != "" {
				id = r.group + " " + id
			}
			byKind[f.Kind] = append(byKind[f.Kind], found{r.item, id, status, r.said(f.ID)})
		}
	}
	for _, kind := range iteration.Kinds {
		fs := byKind[kind]
		if len(fs) == 0 {
			continue
		}
		items := map[int]bool{}
		for _, f := range fs {
			items[f.item] = true
		}
		fmt.Fprintf(out, "\n### %s: %d findings, %d items\n\n", kind, len(fs), len(items))
		for _, f := range fs {
			fmt.Fprintf(out, "- #%d %s, %s: %s\n", f.item, f.id, f.status, f.text)
		}
	}
	fmt.Fprintf(out, "\n%s\n\n", w.unread())
}
