package appetite

import (
	"fmt"
	"io"
	"slices"
	"strings"
	"time"
)

func short(d time.Duration) string {
	m := int(d / time.Minute)
	if m < 60 {
		return fmt.Sprintf("%d min", m)
	}
	return fmt.Sprintf("%d h %02d min", m/60, m%60)
}

func percent(n, of int) string {
	if of == 0 {
		return "-"
	}
	return fmt.Sprintf("%d of %d (%d%%)", n, of, (200*n+of)/(2*of))
}

// comment is one item's result, for its issue and its pull request: numbers
// only, nothing from the manifest's own words.
func comment(w io.Writer, it Item) {
	s, sized := sizeOf(it.Appetite)
	switch {
	case !sized:
		fmt.Fprint(w, "**Appetite:** none was set.")
	default:
		fmt.Fprintf(w, "**Appetite:** %s (%.0f h).", s.name, s.time.Hours())
	}
	so, until := "", "the close"
	if it.ClosedAs == "" {
		so, until = " so far", "now"
	}
	if it.Claims == 0 {
		fmt.Fprintf(w, " **Actual:** not known, no session's claim is on record.\n")
		return
	}
	fmt.Fprintf(w, " **Actual%s:** %s", so, short(it.Actual))
	if sized {
		fmt.Fprintf(w, ", %.0f%% of it", 100*it.Actual.Hours()/s.time.Hours())
		// An open item's time still grows: only "more" is certain.
		if f := fits(it.Actual); f == "more" {
			fmt.Fprint(w, "; more than any appetite")
		} else if f != s.name && it.ClosedAs != "" {
			fmt.Fprintf(w, "; it fits in %s", f)
		}
	}
	fmt.Fprintf(w, ".\n\n| Stage | Time held |\n|---|---|\n")
	for _, st := range stages {
		if d, ok := it.Stage[st]; ok {
			fmt.Fprintf(w, "| %s | %s |\n", st, short(d))
		}
	}
	fmt.Fprintf(w, "\nActual is the time a session held the item, waits for checks and reviews inside a claim included. From the first claim to %s: %s. Sent back to an earlier stage: %s.\n", until, short(it.Elapsed), times(it.Reopened))
}

func times(n int) string {
	if n == 1 {
		return "1 time"
	}
	return fmt.Sprintf("%d times", n)
}

// result is every closed item, each in exactly one place.
type result struct {
	scored     []Item
	notBuilt   map[string]int // by closed_as
	noAppetite []Item
	noClaim    []Item
	bad        []string // can't be measured, open ones too
	open       int
}

func (r *result) add(it Item) {
	switch {
	case it.ClosedAs == "":
		r.open++
	case it.ClosedAs != "completed":
		r.notBuilt[it.ClosedAs]++
	case it.Appetite == "":
		r.noAppetite = append(r.noAppetite, it)
	case it.Claims == 0:
		r.noClaim = append(r.noClaim, it)
	default:
		r.scored = append(r.scored, it)
	}
}

func names(its []Item) string {
	var out []string
	for _, it := range its {
		out = append(out, fmt.Sprintf("%s#%d", it.Repo, it.ID))
	}
	return strings.Join(out, " ")
}

func median(ds []time.Duration) time.Duration {
	ds = slices.Sorted(slices.Values(ds))
	n := len(ds)
	return (ds[(n-1)/2] + ds[n/2]) / 2
}

// p90 is the value nine in ten are no more than (nearest rank).
func p90(ds []time.Duration) time.Duration {
	ds = slices.Sorted(slices.Values(ds))
	return ds[(9*len(ds)+9)/10-1]
}

func (r *result) print(w io.Writer) {
	built := 0
	for _, n := range r.notBuilt {
		built += n
	}
	closed := len(r.scored) + built + len(r.noAppetite) + len(r.noClaim)
	fmt.Fprintf(w, "Appetite against actual, over %d closed items\n\n", closed)
	fmt.Fprintf(w, "  %4d  scored\n", len(r.scored))
	fmt.Fprintf(w, "  %4d  not scored: closed without being built (wont-do %d, duplicate %d, merged into another %d)\n", built, r.notBuilt["wont-do"], r.notBuilt["duplicate"], r.notBuilt["merged"])
	fmt.Fprintf(w, "  %4d  not scored: no appetite was set  %s\n", len(r.noAppetite), names(r.noAppetite))
	fmt.Fprintf(w, "  %4d  not scored: no claim is on record  %s\n", len(r.noClaim), names(r.noClaim))
	fmt.Fprintf(w, "\nOpen items, not counted: %d. Manifests that can't be measured, not counted: %d.\n", r.open, len(r.bad))
	if len(r.scored) == 0 {
		return
	}
	within, hit := 0, 0
	for _, it := range r.scored {
		s, _ := sizeOf(it.Appetite)
		if it.Actual <= s.time {
			within++
		}
		if fits(it.Actual) == s.name {
			hit++
		}
	}
	fmt.Fprintf(w, "\nWithin the appetite: %s. The right size: %s.\n", percent(within, len(r.scored)), percent(hit, len(r.scored)))

	head := "Appetite\tItems\tMedian actual\t90th percentile\tWithin\tFits half day\tFits 1 day\tFits 2 days\tMore\tMedian elapsed"
	rows := [][]string{strings.Split(head, "\t")}
	group := func(name string, limit time.Duration, its []Item) {
		if len(its) == 0 {
			return
		}
		var act, ela []time.Duration
		n := map[string]int{}
		in := 0
		for _, it := range its {
			act, ela = append(act, it.Actual), append(ela, it.Elapsed)
			n[fits(it.Actual)]++
			if it.Actual <= limit {
				in++
			}
		}
		rows = append(rows, []string{name, fmt.Sprint(len(its)), short(median(act)), short(p90(act)), percent(in, len(its)),
			fmt.Sprint(n["half day"]), fmt.Sprint(n["1 day"]), fmt.Sprint(n["2 days"]), fmt.Sprint(n["more"]), short(median(ela))})
	}
	for _, s := range sizes {
		its := slices.DeleteFunc(slices.Clone(r.scored), func(it Item) bool { return it.Appetite != s.name })
		group(fmt.Sprintf("%s (%.0f h)", s.name, s.time.Hours()), s.time, its)
	}
	fmt.Fprintln(w)
	table(w, rows)

	rows = [][]string{{"Stage", "Items", "Median actual", "90th percentile", "Share of all time held"}}
	var all time.Duration
	for _, it := range r.scored {
		all += it.Actual
	}
	for _, st := range stages {
		var ds []time.Duration
		var sum time.Duration
		for _, it := range r.scored {
			if d, ok := it.Stage[st]; ok {
				ds = append(ds, d)
				sum += d
			}
		}
		if len(ds) == 0 {
			continue
		}
		share := "-"
		if all > 0 {
			share = fmt.Sprintf("%.0f%%", 100*sum.Hours()/all.Hours())
		}
		rows = append(rows, []string{st, fmt.Sprint(len(ds)), short(median(ds)), short(p90(ds)), share})
	}
	fmt.Fprintln(w)
	table(w, rows)
	fmt.Fprint(w, "\nActual is the time a session held the item, waits inside a claim included. Elapsed runs from the first claim to the close. The 90th percentile is an item's own value: the lowest that nine in ten don't pass.\n")
}

func table(w io.Writer, rows [][]string) {
	for i, r := range rows {
		fmt.Fprintf(w, "| %s |\n", strings.Join(r, " | "))
		if i == 0 {
			fmt.Fprintln(w, strings.Repeat("|---", len(r))+"|")
		}
	}
}
