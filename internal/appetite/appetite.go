// Package appetite is `factory appetite`: what an item was given against what it
// took, and how well that forecast has held over every closed item (factory#11).
package appetite

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/manifest"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// size is one appetite and the hours it stands for: a day is a working day (D2).
type size struct {
	name string
	time time.Duration
}

var sizes = []size{{"half day", 4 * time.Hour}, {"1 day", 8 * time.Hour}, {"2 days", 16 * time.Hour}}

func sizeOf(name string) (size, bool) {
	i := slices.IndexFunc(sizes, func(s size) bool { return s.name == name })
	if i < 0 {
		return size{}, false
	}
	return sizes[i], true
}

// fits is the smallest appetite that holds d, "more" when none does.
func fits(d time.Duration) string {
	for _, s := range sizes {
		if d <= s.time {
			return s.name
		}
	}
	return "more"
}

// closings are the schema's closed_as values.
var closings = []string{"completed", "wont-do", "duplicate", "merged"}

var stages = []string{"context", "spec", "split", "execute", "review", "verify"}

// errManifest is a manifest whose record of time can't be trusted.
var errManifest = errors.New("the manifest can't be measured")

// Item is one work item's appetite and time.
type Item struct {
	ID       int
	Repo     string
	PR       string
	Appetite string // "" when none was set
	ClosedAs string // "" while it is open
	Claims   int
	Reopened int
	Actual   time.Duration            // held by a session, all stages
	Stage    map[string]time.Duration // the same, by stage
	Elapsed  time.Duration            // from the first claim to the close
	Rework   time.Duration            // held in a stage's second and later visits
	Closed   time.Time                // when its last stage was left; zero while it is open
}

type span struct{ from, to time.Time }

// entry is one item of the manifest's stages.
type entry struct {
	Name     string `yaml:"name"`
	Entered  string `yaml:"entered"`
	Left     string `yaml:"left"`
	Reopened string `yaml:"reopened"`
}

func (a span) overlap(b span) time.Duration {
	from, to := a.from, a.to
	if b.from.After(from) {
		from = b.from
	}
	if b.to.Before(to) {
		to = b.to
	}
	return max(0, to.Sub(from))
}

// Read measures the item whose manifest is at path, as of now when it is open.
func Read(path string, now time.Time) (Item, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: a manifest under the configured work root
	if err != nil {
		return Item{}, fmt.Errorf("%w: %w", errManifest, err)
	}
	it, err := measure(path, b, now)
	if err != nil {
		return it, fmt.Errorf("%w: %w", errManifest, err)
	}
	return it, nil
}

func measure(path string, b []byte, now time.Time) (Item, error) {
	fm, err := manifest.Frontmatter(path, b)
	if err != nil {
		return Item{}, err
	}
	var m struct {
		ID       int     `yaml:"id"`
		Repo     string  `yaml:"repo"`
		PR       string  `yaml:"pr"`
		Stage    string  `yaml:"stage"`
		Appetite string  `yaml:"appetite"`
		ClosedAs string  `yaml:"closed_as"`
		Stages   []entry `yaml:"stages"`
	}
	if err = yamlio.Decode(fm, &m); err != nil {
		return Item{}, err
	}
	it := Item{ID: m.ID, Repo: m.Repo, PR: m.PR, Appetite: m.Appetite, ClosedAs: m.ClosedAs, Stage: map[string]time.Duration{}}
	done := m.Stage == "done"
	if done != (m.ClosedAs != "") || m.ID == 0 || m.Repo == "" || len(m.Stages) == 0 {
		return it, errors.New("its id, repo, stages, or how it closed is missing")
	}
	if done && !slices.Contains(closings, m.ClosedAs) {
		return it, fmt.Errorf("closed_as %q isn't a way to close", m.ClosedAs)
	}
	if _, ok := sizeOf(m.Appetite); !ok && m.Appetite != "" {
		return it, fmt.Errorf("the appetite %q isn't one of the sizes", m.Appetite)
	}
	visits := make([]span, len(m.Stages))
	again := make([]bool, len(m.Stages)) // a later visit to its stage, for the same pull request
	seen := map[string]bool{}
	var end time.Time
	for i, s := range m.Stages {
		if !slices.Contains(stages, s.Name) {
			return it, fmt.Errorf("the stage %q isn't one", s.Name)
		}
		if visits[i].from, err = time.Parse(time.RFC3339, s.Entered); err != nil {
			return it, err
		}
		if i > 0 && visits[i].from.Before(visits[i-1].to) {
			return it, fmt.Errorf("the stage %s was entered before %s was left", s.Name, m.Stages[i-1].Name)
		}
		again[i], seen[s.Name] = seen[s.Name], true
		switch {
		case NextPR(s.Reopened):
			clear(seen)
		case s.Reopened != "":
			it.Reopened++
		}
		switch {
		case s.Left != "":
			if visits[i].to, err = time.Parse(time.RFC3339, s.Left); err != nil {
				return it, err
			}
		case done || i != len(m.Stages)-1:
			return it, fmt.Errorf("the stage %s was never left", s.Name)
		default:
			visits[i].to = now
		}
		if visits[i].to.Before(visits[i].from) {
			return it, fmt.Errorf("the stage %s was left before it was entered", s.Name)
		}
		end = visits[i].to
	}
	if done {
		it.Closed = end
	}
	holds, err := held(b, end)
	if err != nil {
		return it, err
	}
	it.Claims = len(holds)
	var all time.Duration
	for _, h := range holds {
		all += h.overlap(span{h.from, end})
		for i, v := range visits {
			d := h.overlap(v)
			it.Stage[m.Stages[i].Name] += d
			it.Actual += d
			if again[i] {
				it.Rework += d
			}
		}
	}
	if all != it.Actual {
		return it, fmt.Errorf("it was held for %s outside every stage", all-it.Actual)
	}
	// Whole minutes, as they are printed: the size and the time beside it agree.
	it.Actual = it.Actual.Truncate(time.Minute)
	if len(holds) > 0 {
		it.Elapsed = end.Sub(holds[0].from)
	}
	return it, nil
}

var nextRE = regexp.MustCompile(`^planned PR [0-9]`)

// NextPR reports whether a stage was reopened for a split item's next planned
// pull request, which isn't sending it back.
func NextPR(reason string) bool { return nextRE.MatchString(reason) }

// held is when a session held the item, by the rows claim.sh writes, up to end.
func held(b []byte, end time.Time) ([]span, error) {
	rows, err := clock.Rows(clock.Body(b))
	if err != nil {
		return nil, fmt.Errorf("below the frontmatter, %w", err)
	}
	var out []span
	var since, last time.Time
	for _, r := range rows {
		claimed := strings.HasPrefix(r.Change, "Claimed by session")
		released := strings.HasPrefix(r.Change, "Released by session") || strings.HasPrefix(r.Change, "Stale claim by ")
		switch {
		case claimed && !since.IsZero():
			return nil, fmt.Errorf("claimed at %s while it was already held", r.When.Format(time.RFC3339))
		case claimed && r.When.Before(last):
			return nil, fmt.Errorf("claimed at %s, before the last release", r.When.Format(time.RFC3339))
		case claimed:
			since = r.When
		case released && since.IsZero():
			return nil, fmt.Errorf("released at %s and nobody held it", r.When.Format(time.RFC3339))
		case released && r.When.Before(since):
			return nil, fmt.Errorf("released at %s, before it was claimed", r.When.Format(time.RFC3339))
		case released:
			out = append(out, span{since, r.When})
			since, last = time.Time{}, r.When
		}
	}
	if !since.IsZero() {
		out = append(out, span{since, end})
	}
	// What came after the close is bookkeeping.
	return slices.DeleteFunc(out, func(s span) bool { return !s.from.Before(end) }), nil
}
