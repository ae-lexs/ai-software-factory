package mutationreport

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

// mutant is one change of one line.
type mutant struct {
	file          string
	line          int
	kind          string // gremlins' name of the change
	status        string
	before, after string // the line, when the output has it
}

// result is one run, as the section shows it.
type result struct {
	sha         string
	limit, took time.Duration
	nothing     bool   // no line of Go code added or changed
	notRun      string // why there is no result
	stopped     bool   // at the limit
	unreached   int    // stopped: mutants with no verdict yet; -1 when the output doesn't say
	mutants     []mutant
	read        []string // finished: the changed files gremlins saw
	left        []gap
}

// gap is a changed file that no mutant was made of.
type gap struct{ file, why string }

// gaps finds the changed files that no mutant was made of, so that no changed
// Go file goes unnamed (#238):
//   - the ones that aren't built, by the container's go list, however the run
//     ended;
//   - in a finished run, the built ones gremlins doesn't name. gremlins' own
//     walked isn't enough: it is true for a file it passes over because it
//     isn't built (#237 review 1 F2);
//   - in a finished run, the built ones it read with no mutant on a changed
//     line: none at all, or only ones outside the diff, which parseJSON drops.
//     That says nothing about the file's tests, and the reason says so.
//
// A stopped run names neither of the last two: a file may only be waiting for
// its turn.
func (r *result) gaps(changed, built []string) {
	for _, f := range changed {
		if !slices.Contains(built, "/src/"+f) {
			r.left = append(r.left, gap{f, "not built for linux, or not in the root module's packages"})
		}
	}
	if r.stopped {
		return
	}
	for _, f := range changed {
		if slices.Contains(built, "/src/"+f) && !slices.Contains(r.read, f) {
			r.left = append(r.left, gap{f, "gremlins didn't read it"})
		}
	}
	for _, f := range changed {
		if slices.Contains(built, "/src/"+f) && slices.Contains(r.read, f) && !r.mutated(f) {
			r.left = append(r.left, gap{f, nothingToChange})
		}
	}
}

// nothingToChange is the reason for a file gremlins read and made no mutant
// of: neither weak nor good tests, only no line it knows how to change.
const nothingToChange = "nothing on its changed lines that gremlins changes; this says nothing about its tests"

// mutated says whether a mutant of the run is in file f.
func (r *result) mutated(f string) bool {
	return slices.ContainsFunc(r.mutants, func(m mutant) bool { return m.file == f })
}

// gremlins' statuses. The rest (timed out, errored, flaky, ...) are mutants
// that got no verdict.
const (
	statusKilled     = "KILLED"
	statusLived      = "LIVED"
	statusUncovered  = "NOT COVERED"
	statusNotViable  = "NOT VIABLE"
	statusSkipped    = "SKIPPED"
	reasonNotInDiff  = "not_in_diff"
	supportedVersion = 1
)

var statuses = []string{statusKilled, statusLived, statusUncovered, statusNotViable, statusSkipped, "TIMED OUT", "RUN TIMED OUT", "ERRORED", "FLAKY"}

// parseJSON reads the report of a run that ended by itself. A status or shape
// it doesn't know is an error, never a mutant left out.
func parseJSON(b []byte) (result, error) {
	var d struct {
		SchemaVersion *int `json:"schema_version"`
		MutantsTotal  *int `json:"mutants_total"`
		Baseline      bool `json:"baseline_verified"`
		Files         []struct {
			Name      string `json:"file_name"`
			Mutations []struct {
				Type     string `json:"type"`
				Status   string `json:"status"`
				Reason   string `json:"reason"`
				Line     int    `json:"line"`
				Original string `json:"original"`
				Mutated  string `json:"mutated"`
			} `json:"mutations"`
		} `json:"files"`
		Diff *struct {
			Files []struct {
				Name   string `json:"file_name"`
				Walked *bool  `json:"walked"`
			} `json:"files"`
		} `json:"diff"`
	}
	if err := json.Unmarshal(b, &d); err != nil {
		return result{}, fmt.Errorf("gremlins' report can't be read: %w", err)
	}
	if d.SchemaVersion == nil || *d.SchemaVersion != supportedVersion || d.MutantsTotal == nil || d.Diff == nil {
		return result{}, errors.New("gremlins' report isn't in the shape of its pinned release")
	}
	var r result
	total := 0
	for _, f := range d.Files {
		for _, m := range f.Mutations {
			total++
			if !slices.Contains(statuses, m.Status) {
				return result{}, fmt.Errorf("gremlins' report has a status this doesn't know: %q", m.Status)
			}
			if m.Status == statusSkipped {
				if m.Reason == reasonNotInDiff {
					continue
				}
				m.Status += " (" + m.Reason + ")"
			}
			r.mutants = append(r.mutants, mutant{f.Name, m.Line, m.Type, m.Status, m.Original, m.Mutated})
		}
	}
	if total != *d.MutantsTotal {
		return result{}, fmt.Errorf("gremlins' report says %d mutants and lists %d", *d.MutantsTotal, total)
	}
	for _, f := range d.Diff.Files {
		if f.Walked == nil {
			return result{}, fmt.Errorf("gremlins' report doesn't say whether it read %s", f.Name)
		}
		if *f.Walked {
			r.read = append(r.read, f.Name)
		}
	}
	if len(r.mutants) > 0 && !d.Baseline {
		return result{}, errors.New("the tests weren't seen green without a mutant, so no verdict counts")
	}
	r.sort()
	return r, nil
}

var (
	verdictRE  = regexp.MustCompile(`^ *([A-Z][A-Z ]*[A-Z]) ([A-Z_]+) at (\S.*):(\d+):\d+ \[.*\]$`)
	progressRE = regexp.MustCompile(`^(\d+)/(\d+) · `)
)

// A survivor's diff line is this indent, then its sign: a line that is only
// context has a space there, whatever the code on it starts with.
const diffIndent = "         "

// parseText reads the output of a run stopped at the limit: gremlins writes no
// report then. Every mutant's verdict is a line of its own, a survivor's
// changed lines follow it, and a progress line every 30 s gives the number of
// mutants to run.
func parseText(s string) (result, error) {
	r := result{stopped: true, unreached: -1}
	toRun, ran, started := 0, 0, false
	for _, l := range strings.Split(s, "\n") {
		if m := progressRE.FindStringSubmatch(l); m != nil {
			toRun, _ = strconv.Atoi(m[2])
			started = true
			continue
		}
		if m := verdictRE.FindStringSubmatch(l); m != nil {
			if !slices.Contains(statuses, m[1]) {
				return result{}, fmt.Errorf("gremlins' output has a status this doesn't know: %q", m[1])
			}
			started = true
			if m[1] == statusSkipped { // not in the diff, or not reached
				continue
			}
			if m[1] != statusUncovered {
				ran++
			}
			n, err := strconv.Atoi(m[4])
			if err != nil {
				return result{}, err
			}
			r.mutants = append(r.mutants, mutant{file: m[3], line: n, kind: m[2], status: m[1]})
			continue
		}
		if t, ok := strings.CutPrefix(l, diffIndent); ok && t != "" && len(r.mutants) > 0 {
			last := &r.mutants[len(r.mutants)-1]
			if last.status == statusLived && t[0] == '-' {
				last.before = join(last.before, t[1:])
			} else if last.status == statusLived && t[0] == '+' {
				last.after = join(last.after, t[1:])
			}
		}
	}
	if !started {
		return result{}, errors.New("the limit passed while the tests ran without a mutant, so there is no result")
	}
	if toRun >= ran && toRun > 0 {
		r.unreached = toRun - ran
	}
	r.sort()
	return r, nil
}

func join(a, b string) string {
	if a == "" {
		return b
	}
	return a + "\n" + b
}

func (r *result) sort() {
	slices.SortStableFunc(r.mutants, func(a, b mutant) int {
		if c := strings.Compare(a.file, b.file); c != 0 {
			return c
		}
		return a.line - b.line
	})
}

func (r *result) with(keep func(string) bool) []mutant {
	var ms []mutant
	for _, m := range r.mutants {
		if keep(m.status) {
			ms = append(ms, m)
		}
	}
	return ms
}

func is(s string) func(string) bool { return func(t string) bool { return s == t } }

func judged(s string) bool {
	return s == statusKilled || s == statusLived || s == statusUncovered || s == statusNotViable
}

// section is the report as Markdown.
func (r *result) section() string {
	var b strings.Builder
	p := func(format string, a ...any) { fmt.Fprintf(&b, format+"\n", a...) }
	p("## Mutation report\n")
	p("gremlins v%s on `%s`: the Go lines it added or changed against its first parent. No threshold: a survivor doesn't fail verify.\n", Version, r.sha)
	switch {
	case r.notRun != "":
		p("**Not run**, after %d s. This says nothing about the tests. Why: %s", seconds(r.took), oneLine(r.notRun))
		return b.String()
	case r.nothing:
		p("**Nothing to mutate:** the commit adds or changes no line of Go code outside test files.")
		return b.String()
	}
	lived, uncovered := r.with(is(statusLived)), r.with(is(statusUncovered))
	none := r.with(func(s string) bool { return !judged(s) })
	if r.stopped {
		p("**Stopped at the %d s limit, so the lists below are incomplete.**", seconds(r.limit))
		if r.unreached >= 0 {
			p("%d mutants to run had no verdict yet. Lines no test runs may be missing too.", r.unreached)
		} else {
			p("How many mutants were left isn't known.")
		}
	} else {
		p("**Finished** in %d s (limit %d s).", seconds(r.took), seconds(r.limit))
	}
	p("\n| Mutants | Caught | Survived | On a line no test runs | Don't compile | No verdict |\n|---|---|---|---|---|---|")
	p("| %d | %d | %d | %d | %d | %d |", len(r.mutants), len(r.with(is(statusKilled))), len(lived), len(uncovered), len(r.with(is(statusNotViable))), len(none))
	if len(r.mutants) == 0 && !r.stopped {
		p("\nNo mutant could be made of the changed lines, so this says nothing about their tests.")
	}
	if len(lived) > 0 {
		p("\n### Survived: no test fails with this change")
		for _, m := range lived {
			p("\n`%s:%d` (%s)", m.file, m.line, m.kind)
			if m.before != "" || m.after != "" {
				fence := "```"
				for strings.Contains(m.before+m.after, fence) {
					fence += "`"
				}
				p("\n%sdiff\n%s%s%s", fence, prefix("-", m.before), prefix("+", m.after), fence)
			}
		}
	}
	list := func(title string, ms []mutant, status bool) {
		if len(ms) == 0 {
			return
		}
		p("\n### %s\n", title)
		for _, m := range ms {
			s := ""
			if status {
				s = ", " + strings.ToLower(m.status)
			}
			p("- `%s:%d` (%s%s)", m.file, m.line, m.kind, s)
		}
	}
	list("On a line no test runs", uncovered, false)
	list("No verdict", none, true)
	if len(r.left) > 0 {
		p("\n### Changed, not mutated\n")
		for _, g := range r.left {
			p("- `%s` (%s)", g.file, g.why)
		}
	}
	return b.String()
}

func prefix(sign, text string) string {
	if text == "" {
		return ""
	}
	return sign + strings.ReplaceAll(text, "\n", "\n"+sign) + "\n"
}

func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
