package continuation

import (
	"strings"
	"testing"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
)

var runStarted = time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC)

func rows(t *testing.T, lines ...string) []clock.Row {
	t.Helper()
	s := ""
	for _, l := range lines {
		s += l + "\n"
	}
	r, err := clock.Rows([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

const (
	execU  = "| 2026-12-13T01:00:00Z | run (attempt) | attempt_started=2026-12-13T01:00:00Z stage=execute session=u soft=x hard=y |"
	execW  = "| 2026-12-13T01:00:00Z | run (attempt) | attempt_started=2026-12-13T01:00:00Z stage=execute session=w soft=x hard=y |"
	execUB = "| 2026-12-12T23:00:00Z | run (attempt) | attempt_started=2026-12-12T23:00:00Z stage=execute session=u soft=x hard=y |"
	ended  = "| 2026-12-13T01:30:00Z | run (attempt) | attempt_ended=2026-12-13T01:30:00Z outcome=exit:0 |"
	review = "| 2026-12-13T01:32:00Z | run (attempt) | attempt_started=2026-12-13T01:32:00Z stage=review session=v soft=x hard=y |"
	revEnd = "| 2026-12-13T01:50:00Z | run (attempt) | attempt_ended=2026-12-13T01:50:00Z outcome=exit:0 |"
	iterOK = "| 2026-12-13T01:51:00Z | run (iteration) | k=1 stage=review head=aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa predicate=fail failing=[review:open-blocking] blocking=1 kinds=[test-gap] repeated=[] moved=yes streak=0 next=retry |"
	reopen = "| 2026-12-13T02:00:00Z | review ⟲ execute | finding |"
	toSpec = "| 2026-12-13T01:52:00Z | review ⟲ spec | scope |"
)

// D5: each trigger (i)-(iv) gives fresh; none gives continue.
func TestDecide(t *testing.T) {
	iter := func(from, to string) string { return strings.Replace(iterOK, from, to, 1) }
	cases := []struct {
		name  string
		lines []string
		fresh bool
		why   string
	}{
		{"no trigger: continue", []string{execU, ended, review, revEnd, iterOK, reopen}, false, "continue"},
		{"(i) a repeated kind", []string{execU, ended, review, revEnd, iter("repeated=[]", "repeated=[test-gap]"), reopen}, true, "(i)"},
		{"(i) kind other counts as a repeat", []string{execU, ended, review, revEnd, iter("kinds=[test-gap]", "kinds=[other]"), reopen}, true, "kind other"},
		{"(ii) back to spec since the attempt", []string{execU, ended, review, revEnd, iterOK, toSpec}, true, "(ii)"},
		{"(iii) did not move", []string{execU, ended, review, revEnd, iter("moved=yes streak=0", "moved=no streak=1"), reopen}, true, "(iii)"},
		{"(iv) another session ran the previous attempt", []string{execW, ended, review, revEnd, iterOK, reopen}, true, "(iv)"},
		{"(iv) the previous attempt was in an earlier run", []string{execUB, ended, review, revEnd, iterOK, reopen}, true, "(iv)"},
		{"(iv) first execute attempt in the run", []string{review, revEnd, iterOK}, true, "(iv)"},
		{"no iteration row since the attempt", []string{execU, ended, review, revEnd, reopen}, true, "no run (iteration) row"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fresh, why, err := Decide(rows(t, c.lines...), "u", runStarted)
			if err != nil || fresh != c.fresh || !strings.Contains(why, c.why) {
				t.Fatalf("fresh %v why %q err %v", fresh, why, err)
			}
		})
	}
	if _, _, err := Decide(rows(t, execU, "| 2026-12-13T01:51:00Z | run (iteration) | k=x |"), "u", runStarted); err == nil {
		t.Fatal("an unreadable iteration row: no error")
	}
	if _, _, err := Decide(rows(t, "| 2026-12-13T01:51:00Z | run (attempt) | attempt_started=x |"), "u", runStarted); err == nil {
		t.Fatal("an unreadable attempt row: no error")
	}
}

// Proven reads the window between the two entries only (review 1 F4): an
// executor row before the previous entry opened doesn't count, nor does a
// reopen after the attempt's own entry; a review logged before the
// executor's attempt doesn't count either.
func TestProvenWindow(t *testing.T) {
	early := "| 2026-12-13T00:30:00Z | run (attempt) | attempt_started=2026-12-13T00:30:00Z stage=execute session=u soft=x hard=y |"
	r := rows(t, early, ended, review, revEnd, iterOK, reopen)
	err := Proven(r, "u", time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 2, 0, 0, 0, time.UTC))
	if err == nil || !strings.Contains(err.Error(), "trigger iv") {
		t.Fatalf("an executor row before the window: %v", err)
	}
	if err := Proven(r, "u", time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 2, 0, 0, 0, time.UTC)); err != nil {
		t.Fatalf("the same rows with the window opened earlier: %v", err)
	}
	r = rows(t, review, revEnd, execU, ended, iterOK, reopen)
	if err := Proven(r, "u", time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 2, 0, 0, 0, time.UTC)); err == nil {
		t.Fatal("a review logged before the executor's attempt was accepted")
	}
	r = rows(t, execU, ended, review, revEnd, iterOK, reopen)
	if err := Proven(r, "u", time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 2, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	if err := Proven(r, "u", time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 1, 59, 0, 0, time.UTC)); err == nil {
		t.Fatal("a reopen after the attempt's entry was accepted")
	}
}

// PR 3 review 2 F1: manifest.sh reopen reads the clock for the new entry,
// rewrites the file, then reads it again for the log row, so the reopen row
// can be a second later than the entry the new prompt names. The window then
// ends at the current attempt's own launch row (the coordinator writes it
// before the child runs session-check), so a real continuation still passes.
func TestProvenReopenRowAfterEntry(t *testing.T) {
	late := "| 2026-12-13T02:00:01Z | review ⟲ execute | finding |"
	launch := "| 2026-12-13T02:00:05Z | run (attempt) | attempt_started=2026-12-13T02:00:05Z stage=execute session=u soft=x hard=y |"
	prev, own := time.Date(2026, 12, 13, 1, 0, 0, 0, time.UTC), time.Date(2026, 12, 13, 2, 0, 0, 0, time.UTC)
	if err := Proven(rows(t, execU, ended, review, revEnd, iterOK, late, launch), "u", prev, own); err != nil {
		t.Fatalf("a reopen row 1 s after the entry, before the attempt's launch: %v", err)
	}
	// Without the attempt's own launch row the window still ends at the entry.
	if err := Proven(rows(t, execU, ended, review, revEnd, iterOK, late), "u", prev, own); err == nil {
		t.Fatal("a reopen after the entry, with no launch row, was accepted")
	}
	// Another session's launch row does not end the window.
	other := strings.Replace(launch, "session=u", "session=w", 1)
	if err := Proven(rows(t, execU, ended, review, revEnd, iterOK, late, other), "u", prev, own); err == nil {
		t.Fatal("another session's launch row extended the window")
	}
}

// PR 3 review 2 F2: Decide continues only when a review ran in another
// session after the executor's attempt and ended exit:0, the record Proven
// needs; an execute-stage retry (no review in between) is fresh.
func TestDecideNeedsAReview(t *testing.T) {
	execIter := strings.Replace(strings.Replace(iterOK, "stage=review", "stage=execute", 1), "01:51:00Z", "01:31:00Z", 1)
	cases := []struct {
		name  string
		lines []string
	}{
		{"no review after the attempt", []string{execU, ended, execIter}},
		{"the review ran in the executor's session", []string{execU, ended, strings.Replace(review, "session=v", "session=u", 1), revEnd, iterOK, reopen}},
		{"the review was killed", []string{execU, ended, review, strings.Replace(revEnd, "exit:0", "killed", 1), iterOK, reopen}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fresh, why, err := Decide(rows(t, c.lines...), "u", runStarted)
			if err != nil || !fresh || !strings.Contains(why, "no review") {
				t.Fatalf("fresh %v why %q err %v", fresh, why, err)
			}
		})
	}
}
