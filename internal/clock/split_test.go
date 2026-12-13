package clock

import (
	"strings"
	"testing"
)

const plan4 = "Split plan: 4 PRs, 2026-12-13, https://example.invalid/p\n"

func split(t *testing.T, body string) (Split, error) {
	t.Helper()
	rows, err := Rows([]byte(body))
	if err != nil {
		t.Fatal(err)
	}
	return ReadSplit([]byte(body), rows)
}

func TestReadSplit(t *testing.T) {
	mark := func(ts, text string) string { return "| " + ts + " | split (pr) | " + text + " |\n" }
	cases := []struct {
		name, body string
		pr, n      int
		err        string
	}{
		{"not split", "| 2026-12-13T00:00:00Z | execute | x |\n", 0, 0, ""},
		{"plan, no marker: PR 1 from the start", plan4, 1, 4, ""},
		{"markers in order", plan4 + mark("2026-12-13T00:00:00Z", "pr=1: a") + mark("2026-12-13T01:00:00Z", "pr=3: c"), 3, 4, ""},
		{"a bare marker", plan4 + mark("2026-12-13T00:00:00Z", "pr=2"), 2, 4, ""},
		{"beyond the plan", plan4 + mark("2026-12-13T00:00:00Z", "pr=5: e"), 0, 0, "beyond the plan"},
		{"out of order", plan4 + mark("2026-12-13T00:00:00Z", "pr=2") + mark("2026-12-13T01:00:00Z", "pr=1"), 0, 0, "in order"},
		{"a PR opened twice", plan4 + mark("2026-12-13T00:00:00Z", "pr=2") + mark("2026-12-13T01:00:00Z", "pr=2"), 0, 0, "in order"},
		{"marker with no plan", mark("2026-12-13T00:00:00Z", "pr=1"), 0, 0, "no 'Split plan:' line"},
		{"unreadable marker", plan4 + mark("2026-12-13T00:00:00Z", "PR 2"), 0, 0, "doesn't start 'pr=<k>'"},
		{"two plans", plan4 + plan4, 0, 0, "2 'Split plan:' lines"},
		{"plan with no link", "Split plan: 4 PRs, 2026-12-13\n", 0, 0, "is not 'Split plan:"},
		{"plan of 0 PRs", "Split plan: 0 PRs, 2026-12-13, https://x.invalid\n", 0, 0, "is not 'Split plan:"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			s, err := split(t, c.body)
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("err %v, want %q", err, c.err)
				}
				return
			}
			if err != nil || s.PR != c.pr || s.Planned != c.n {
				t.Fatalf("split %+v err %v", s, err)
			}
		})
	}
}

func TestSplitScopeAndOverride(t *testing.T) {
	body := plan4 + "Override: PR 3 execute attempt 3, Alexis 2026-12-13, https://x.invalid/o\n" +
		"| 2026-12-13T00:00:00Z | run (attempt) | attempt_started=2026-12-13T00:00:00Z stage=execute session=a soft=x hard=y |\n" +
		"| 2026-12-13T01:00:00Z | split (pr) | pr=3: c |\n" +
		"| 2026-12-13T02:00:00Z | run (attempt) | attempt_started=2026-12-13T02:00:00Z stage=execute session=b soft=x hard=y |\n"
	rows, _ := Rows([]byte(body))
	s, err := ReadSplit([]byte(body), rows)
	if err != nil {
		t.Fatal(err)
	}
	if n := Attempts(s.Scope(rows), "execute"); n != 1 {
		t.Fatalf("PR 3's attempts = %d, want 1", n)
	}
	if !s.HasOverride([]byte(body), 3) || s.HasOverride([]byte(body), 4) {
		t.Fatal("PR 3's override for attempt 3 only")
	}
	if HasOverride([]byte(body), 3) {
		t.Fatal("the item-level reader matched a PR override")
	}
	if !strings.Contains(s.OverrideLine(4), "PR 3 execute attempt 4") || s.What() != " of planned PR 3 of 4" {
		t.Fatalf("%q %q", s.OverrideLine(4), s.What())
	}
}

// Review 1 F3: the plan and override lines are read in the body only.
func TestSplitReadsTheBodyOnly(t *testing.T) {
	fm := "---\nid: 7\n" + plan4 + "Override: execute attempt 3, Alexis 2026-12-13, https://x.invalid/o\n---\n\n# Work item\n"
	s, err := split(t, fm)
	if err != nil || s.Planned != 0 {
		t.Fatalf("a plan line in the frontmatter was read: %+v %v", s, err)
	}
	if HasOverride([]byte(fm), 3) {
		t.Fatal("an override line in the frontmatter was read")
	}
	open := "---\nid: 7\n\nOverride: execute attempt 3, Alexis 2026-12-13, https://x.invalid/o\n"
	if HasOverride([]byte(open), 3) {
		t.Fatal("an unclosed frontmatter was read as a body")
	}
	if !HasOverride([]byte("---\nid: 7\n---\nOverride: execute attempt 3, Alexis 2026-12-13, https://x.invalid/o\n"), 3) {
		t.Fatal("the body's override line was not read")
	}
}

// Review 1 F2: run (attempt) counting includes the launch still open when the
// marker was written, as the manifest guard counts the open execute entry.
func TestSplitAttemptsOpenAtMarker(t *testing.T) {
	st := func(ts string) string {
		return "| " + ts + " | run (attempt) | attempt_started=" + ts + " stage=execute session=a soft=x hard=y |\n"
	}
	end := func(ts string) string {
		return "| " + ts + " | run (attempt) | attempt_ended=" + ts + " outcome=exit:0 |\n"
	}
	mk := "| 2026-12-13T01:00:00Z | split (pr) | pr=2 |\n"
	for _, c := range []struct {
		name, log string
		want      int
	}{
		{"ended before the marker", st("2026-12-13T00:00:00Z") + end("2026-12-13T00:30:00Z") + mk, 0},
		{"open at the marker", st("2026-12-13T00:00:00Z") + mk + end("2026-12-13T01:30:00Z"), 1},
		{"open, plus one after", st("2026-12-13T00:00:00Z") + mk + st("2026-12-13T02:00:00Z"), 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			body := plan4 + c.log
			rows, err := Rows([]byte(body))
			if err != nil {
				t.Fatal(err)
			}
			s, err := ReadSplit([]byte(body), rows)
			if err != nil {
				t.Fatal(err)
			}
			if n := s.Attempts(rows, "execute"); n != c.want {
				t.Fatalf("attempts %d, want %d", n, c.want)
			}
		})
	}
}
