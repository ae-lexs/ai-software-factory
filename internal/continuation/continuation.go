// Package continuation is execute rule 7 (b) inside `factory run` (factory#141
// D4, D5; #82 D3 c; Alexis, A1 a, 2026-12-10): after a review FAIL, does the
// executor continue in its own session, or does a new child take the next
// attempt? It reads only rows the coordinator writes (run (attempt), #138 D5;
// run (iteration), #139) and manifest.sh's stage rows, never a child's report.
//
//   - Decide (D5) is the coordinator's choice: fresh on any of the four
//     triggers, continue otherwise.
//   - Proven (D4) is the session check's: a same-session attempt that names
//     its previous prompt in **Continues:** passes only when the record shows
//     a review in another session in between and none of the triggers.
//
// Both err toward fresh: a row that can't be read is an error, and an open
// finding of kind other counts as a repeat (D5).
package continuation

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/iteration"
)

// Attempt is one coordinator launch: its run (attempt) start row and the end
// row after it ("" when the log has none yet).
type Attempt struct {
	Index   int // the start row's index in the rows
	When    time.Time
	Stage   string
	Session string
	Outcome string // exit:N or killed; "" when no end row follows
}

var (
	startRE = regexp.MustCompile(`^attempt_started=\S+ stage=(\S+) session=(\S+) `)
	endRE   = regexp.MustCompile(`^attempt_ended=\S+ outcome=(\S+)$`)
	specRE  = regexp.MustCompile(`^\S+ (→|⟲) spec$`)
	reopenE = regexp.MustCompile(`^\S+ ⟲ execute$`)
)

// Attempts pairs the run (attempt) start rows with the end row that follows
// each, before the next start. A run (attempt) row that is neither, or a
// start whose stage or session can't be read, is an error.
func Attempts(rows []clock.Row) ([]Attempt, error) {
	var out []Attempt
	for i, r := range rows {
		if r.Stage != clock.AttemptStage {
			continue
		}
		if m := startRE.FindStringSubmatch(r.Change); m != nil {
			out = append(out, Attempt{Index: i, When: r.When, Stage: m[1], Session: m[2]})
			continue
		}
		if m := endRE.FindStringSubmatch(r.Change); m != nil {
			if len(out) > 0 && out[len(out)-1].Outcome == "" {
				out[len(out)-1].Outcome = m[1]
			}
			continue
		}
		if strings.HasPrefix(r.Change, "attempt_started=") || strings.HasPrefix(r.Change, "attempt_ended=") {
			return nil, fmt.Errorf("the %s row at %s can't be read", clock.AttemptStage, r.When.Format(time.RFC3339))
		}
		// Other run (attempt) rows (a park, a lost release) carry no launch.
	}
	return out, nil
}

// lastIteration is the last run (iteration) row in rows, or false when none.
func lastIteration(rows []clock.Row) (iteration.Record, bool, error) {
	for i := len(rows) - 1; i >= 0; i-- {
		if rows[i].Stage != iteration.RowStage {
			continue
		}
		rec, err := iteration.ParseRecord(rows[i].Change)
		if err != nil {
			return rec, false, fmt.Errorf("the %s row at %s can't be read: %w", iteration.RowStage, rows[i].When.Format(time.RFC3339), err)
		}
		return rec, true, nil
	}
	return iteration.Record{}, false, nil
}

// repeatTrigger is trigger (i) or (iii) on the last iteration row, or "".
func repeatTrigger(rec iteration.Record) string {
	switch {
	case len(rec.Repeated) > 0:
		return fmt.Sprintf("(i) an open blocking finding repeats a kind an earlier review reported (repeated=%v)", rec.Repeated)
	case slices.Contains(rec.Kinds, "other"):
		return "(i) an open blocking finding has kind other, which counts as a repeat (D5)"
	case !rec.Moved:
		return "(iii) the last iteration did not move (moved=no)"
	}
	return ""
}

// Decide is D5: fresh (with the trigger that forces it) or continue
// executor's session for the item's next execute attempt in the run that
// started at runStarted.
func Decide(rows []clock.Row, executor string, runStarted time.Time) (fresh bool, why string, err error) {
	atts, err := Attempts(rows)
	if err != nil {
		return true, "", err
	}
	var last *Attempt
	for i := range atts {
		a := &atts[i]
		if a.Stage == "execute" && !a.When.Before(runStarted) {
			last = a
		}
	}
	if last == nil || last.Session != executor {
		return true, "(iv) the executor's session did not run this item's previous execute attempt in this run", nil
	}
	for _, r := range rows[last.Index+1:] {
		if specRE.MatchString(r.Stage) {
			return true, "(ii) the item went back to spec since the executor's last attempt", nil
		}
	}
	rec, ok, err := lastIteration(rows[last.Index+1:])
	if err != nil {
		return true, "", err
	}
	// The record Proven needs (D4): a review in another session, ended
	// exit:0, after the executor's attempt (PR 3 review 2 F2). Without it the
	// retry is not "after a review FAIL" (rule 7 b): fresh.
	reviewed := false
	for _, a := range atts {
		if a.Index > last.Index && a.Stage == "review" && a.Session != executor && a.Outcome == "exit:0" {
			reviewed = true
		}
	}
	if !reviewed {
		return true, "no review in another session ended exit:0 since the executor's last attempt", nil
	}
	if !ok {
		return true, "no run (iteration) row since the executor's last attempt", nil
	}
	if why := repeatTrigger(rec); why != "" {
		return true, why, nil
	}
	return false, "continue: a review in another session failed, and no trigger (i)-(iv) holds", nil
}

// windowEnd is where Proven's window ends: the current attempt's own launch
// row (the first run (attempt) execute start for executor at or after
// ownEntered, written by the coordinator before the child runs
// session-check), else ownEntered. manifest.sh reopen reads the clock for the
// new entry, rewrites the file, then reads it again for its log row, so the
// reopen row can fall a second after ownEntered (PR 3 review 2 F1).
func windowEnd(rows []clock.Row, executor string, ownEntered time.Time) (time.Time, error) {
	atts, err := Attempts(rows)
	if err != nil {
		return ownEntered, err
	}
	for _, a := range atts {
		if a.Stage == "execute" && a.Session == executor && !a.When.Before(ownEntered) {
			return a.When, nil
		}
	}
	return ownEntered, nil
}

// Proven is D4: the record that lets session executor run the attempt whose
// execute entry opened at ownEntered as a continuation of the attempt whose
// entry opened at prevEntered. Between the two (inclusive; the window ends at
// the current attempt's launch row when there is one, windowEnd), in log order:
//   - a run (attempt) execute start row for executor (the previous attempt was
//     this coordinator child: trigger iv);
//   - after it, a run (attempt) review start row whose session is not
//     executor, ended with outcome exit:0;
//   - after that, a reopen to execute ("<stage> ⟲ execute");
//   - no row going to spec (trigger ii);
//   - a last run (iteration) row with repeated=[], no kind other, moved=yes
//     (triggers i and iii).
//
// It returns nil when all hold, otherwise the first that doesn't.
func Proven(rows []clock.Row, executor string, prevEntered, ownEntered time.Time) error {
	end, err := windowEnd(rows, executor, ownEntered)
	if err != nil {
		return err
	}
	var win []clock.Row
	for _, r := range rows {
		if !r.When.Before(prevEntered) && !r.When.After(end) {
			win = append(win, r)
		}
	}
	atts, err := Attempts(win)
	if err != nil {
		return err
	}
	exec := -1
	for _, a := range atts {
		if a.Stage == "execute" && a.Session == executor {
			exec = a.Index
			break
		}
	}
	if exec < 0 {
		return fmt.Errorf("no run (attempt) row shows session %s ran the previous execute attempt as a coordinator child (trigger iv)", executor)
	}
	rev := -1
	var revWhy string
	for _, a := range atts {
		if a.Index <= exec || a.Stage != "review" {
			continue
		}
		switch {
		case a.Session == executor:
			revWhy = fmt.Sprintf("the review at %s ran in the executor's own session %s", a.When.Format(time.RFC3339), executor)
		case a.Outcome != "exit:0":
			revWhy = fmt.Sprintf("the review at %s in session %s ended %q, not exit:0", a.When.Format(time.RFC3339), a.Session, a.Outcome)
		default:
			rev = a.Index
		}
		if rev >= 0 {
			break
		}
	}
	if rev < 0 {
		if revWhy == "" {
			revWhy = "no run (attempt) review row from another session after the previous execute attempt"
		}
		return fmt.Errorf("%s", revWhy)
	}
	reopened := false
	for _, r := range win[rev+1:] {
		if reopenE.MatchString(r.Stage) {
			reopened = true
		}
	}
	if !reopened {
		return fmt.Errorf("no reopen to execute after the review")
	}
	for _, r := range win {
		if specRE.MatchString(r.Stage) {
			return fmt.Errorf("the item went back to spec at %s (trigger ii)", r.When.Format(time.RFC3339))
		}
	}
	rec, ok, err := lastIteration(win)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("no run (iteration) row between the two attempts")
	}
	if why := repeatTrigger(rec); why != "" {
		return fmt.Errorf("trigger %s", why)
	}
	return nil
}
