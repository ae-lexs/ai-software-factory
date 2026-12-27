package metrics

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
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
	dropped int // repairs whose item was closed without finishing
	noList  int // reviews in the period from before the findings list
	odd     int // review files under a name that isn't a review's
	sub     int // review files in a subfolder
	bad     []string
}

// repair is an item that says which merged pull request it repairs.
type repair struct {
	item, pr, of int
	finished     bool
}

const leftOut = "**Records that can't be read, so left out: %d.**"

type sentBack struct {
	item          int
	stage, reason string
	at            time.Time
}

type review struct {
	item     int
	groups   []string // which pull request its file name says, or "": one for each name it is kept under
	pr       int      // the pull request its Diff line names, or 0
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
	switch {
	case m.Repairs == "":
	case it.ClosedAs != "" && it.ClosedAs != "completed": // one that was dropped repairs nothing
		w.dropped++
	default:
		of, ok := strings.CutPrefix(strings.ToLower(m.Repairs), strings.ToLower(r.Name)+"#")
		if !ok || !numberRE.MatchString(of) {
			return fmt.Errorf("repairs %q is not a pull request of %s", m.Repairs, r.Name)
		}
		rep := repair{item: it.ID, finished: it.ClosedAs == "completed"}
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

// "PR for #N" and "the pull request for #N" name the issue, not the pull request.
var diffRE = regexp.MustCompile(`^(?:the )?(?:PR|pull request) \[?(?:#|https://github\.com/[^/\s]+/[^/\s]+/pull/)([1-9][0-9]*)`)

// anyReview is a file that looks like a review, whatever its exact name.
func anyReview(name string) bool {
	return strings.HasPrefix(name, "review") && strings.HasSuffix(name, ".md")
}

func (w *work) readReviews(repo string, id int, dir string, p period) error {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	var out []review
	var errs []error
	item := fmt.Sprintf("%s#%d", repo, id)
	// One that isn't read counts, unless its date says it is of another time.
	counts := func(path string) bool {
		_, state, err := readReview(path, item, p)
		return err != nil || state != outside
	}
	for _, e := range ents {
		path := filepath.Join(dir, e.Name())
		if e.IsDir() {
			errs = append(errs, filepath.WalkDir(path, func(path string, f fs.DirEntry, err error) error {
				if err == nil && !f.IsDir() && anyReview(f.Name()) && counts(path) {
					w.sub++
				}
				return err
			}))
			continue
		}
		m := reviewRE.FindStringSubmatch(e.Name())
		if m == nil {
			if anyReview(e.Name()) && counts(path) {
				w.odd++
			}
			continue
		}
		rv, state, err := readReview(path, item, p)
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
		rv.item, rv.groups = id, []string{m[1]}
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
		i := slices.IndexFunc(out, rv.same)
		if i < 0 {
			out = append(out, rv)
		} else if !slices.Contains(out[i].groups, m[1]) {
			out[i].groups = append(out[i].groups, m[1])
		}
	}
	slices.SortStableFunc(out, func(a, b review) int { return a.order - b.order })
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
	// The review's own Diff line is above its first section; below, a finding
	// may quote another's.
	head, _, _ := strings.Cut(rv.body, "\n## ")
	_, diff, _ := strings.Cut(head, "**Diff:** ")
	if m := diffRE.FindStringSubmatch(diff); m != nil {
		if rv.pr, err = strconv.Atoi(m[1]); err != nil {
			return rv, outside, fmt.Errorf("its pull request: %w", err)
		}
	}
	rv.order, err = iteration.ReviewAttempt(b)
	return rv, listed, err
}

// same reports whether o is another copy of r: the same text, or the same round
// of one pull request with the same findings.
func (r review) same(o review) bool {
	yes, _ := r.together(o)
	return o.body == r.body || yes && o.order == r.order && o.pr == r.pr && slices.EqualFunc(o.findings, r.findings, sameFinding)
}

// sharesName reports whether r and o have a file name of the same pull request;
// plain names, which say none, count when plain is set.
func (r review) sharesName(o review, plain bool) bool {
	return slices.ContainsFunc(r.groups, func(g string) bool { return (g != "" || plain) && slices.Contains(o.groups, g) })
}

// together reports whether r and o are rounds of one pull request, and whether
// that is known. The pull requests they name decide; their file names do where
// one of them names none.
func (r review) together(o review) (yes, sure bool) {
	if r.pr != 0 && o.pr != 0 {
		return r.pr == o.pr, true
	}
	return r.sharesName(o, true), r.sharesName(o, false)
}

// split is the pull request that r's file name says, or "".
func (r review) split() string {
	for _, g := range r.groups {
		if g != "" {
			return g
		}
	}
	return ""
}

// sameFinding is one finding in two reviews. The id alone doesn't say so, since
// reviews use the ids again (#278).
func sameFinding(a, b iteration.Finding) bool {
	return a.ID == b.ID && a.Severity == b.Severity && a.Kind == b.Kind
}

func blocks(f iteration.Finding) bool { return f.Severity != "nice-to-have" }

// next is the place of the review after the i-th, of the same item and pull
// request, or -1; and whether it is sure to be of the same one.
func (w work) next(i int) (at int, sure bool) {
	r := w.reviews[i]
	for j := i + 1; j < len(w.reviews) && w.reviews[j].item == r.item; j++ {
		if yes, sure := r.together(w.reviews[j]); yes {
			return j, sure
		}
	}
	return -1, false
}

// closes reports whether finding f of the i-th review is one that a review
// before it had, and that this one settles. In a pair that isn't sure, only one
// that was open there: stops counts such a pair.
func (w work) closes(i int, f iteration.Finding) bool {
	if f.Status == "open" {
		return false
	}
	for j := range i {
		at, sure := w.next(j)
		if at == i && slices.ContainsFunc(w.reviews[j].findings, func(g iteration.Finding) bool { return sameFinding(f, g) && (sure || g.Status == "open") }) {
			return true
		}
	}
	return false
}

// settled is what r says became of an earlier review's finding: fixed,
// deferred, or nothing. One that is open there too may be a new finding, so it
// says nothing.
func (r review) settled(was iteration.Finding) string {
	for _, f := range r.findings {
		if sameFinding(f, was) && f.Status != "open" {
			return f.Status
		}
	}
	return ""
}

// stops is what became of the reviews that stopped an item: how many the next
// review is known to have found a fix for, how many have no next one, and how
// many have one that may be of another pull request.
func (w work) stops() (all, fixed, last, unsure int) {
	for i, r := range w.reviews {
		if n, _ := iteration.Blocking(r.findings); n == 0 {
			continue
		}
		all++
		j, sure := w.next(i)
		if j < 0 {
			last++
			continue
		}
		next := w.reviews[j]
		if !sure {
			unsure++
		}
		if slices.ContainsFunc(r.findings, func(f iteration.Finding) bool {
			return blocks(f) && f.Status == "open" && next.settled(f) == "fixed"
		}) {
			fixed++
		}
	}
	return all, fixed, last, unsure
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

// unread is the reviews that hold nothing this can count, and those it can't
// be sure of.
func (w work) unread() string {
	s := fmt.Sprintf("Reviews with no findings list, not read: %d.", w.noList)
	if w.odd > 0 {
		s += fmt.Sprintf(" Review files with another name, not read: %d.", w.odd)
	}
	if w.sub > 0 {
		s += fmt.Sprintf(" Review files in a subfolder, not read: %d.", w.sub)
	}
	if _, _, _, unsure := w.stops(); unsure > 0 {
		s += fmt.Sprintf(" Review stops read with a later review where one of the two doesn't name its pull request, so it may be another's: %d.", unsure)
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
			if !blocks(f) || w.closes(i, f) {
				continue
			}
			status := f.Status
			if j, _ := w.next(i); j >= 0 && status == "open" {
				if status = w.reviews[j].settled(f); status == "" {
					status = "the next review doesn't say"
				}
			}
			id := f.ID
			if g := r.split(); g != "" {
				id = g + " " + id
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
	fmt.Fprintf(out, "\n%s\n", w.unread())
	if len(w.bad) > 0 {
		fmt.Fprintf(out, "\n"+leftOut+"\n", len(w.bad))
	}
	fmt.Fprintln(out)
}
