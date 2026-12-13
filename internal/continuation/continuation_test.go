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
