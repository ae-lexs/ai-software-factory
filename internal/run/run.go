// Package run is `factory run --phase N --minutes M` (factory#141, #82 D8):
// the serial loop over one phase's queue. It runs execute and review only
// (D1), each attempt as a coordinator child, parks at every human gate, and
// stops on an empty queue, a spent clock (D10) or a stop-the-line event (D9).
//
// The loop is pure: every outside action (the queue read, a claim, a launch,
// a check, a manifest or tracker write) goes through Env, so the order of
// steps is tested with a stub (spec test plan). Exec is the real Env.
//
// The order around a child (D7): the coordinator claims for the child's
// session before the launch (D3) and releases after it exits, runs the gate
// and the Docker checks itself, then `factory iteration`; it never reads a
// child's report. After a review FAIL, continuation.Decide (D5) picks a
// continued or a fresh executor.
package run

import (
	"errors"
	"fmt"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/queue"
)

// Next is factory iteration's verdict.
type Next string

// The verdicts factory iteration prints.
const (
	Done  Next = "done"
	Retry Next = "retry"
	Stop  Next = "stop"
)

// Item is one queued work item.
type Item struct {
	ID    int
	Path  string // the manifest
	Stage string // execute or review, from the manifest at queue time
}

// Launch is one child's result, from run-attempt.
type Launch struct {
	Session string // the session_id the child's JSON reported
	Exit    int    // run-attempt's exit code
}

// Env is every action the loop takes outside itself.
type Env interface {
	Now() time.Time
	// MainGreen reads origin/main's checks once (merge-checks.sh, no --wait);
	// an error is stop-the-line (D9).
	MainGreen() error
	// Queue is factory queue --phase N.
	Queue() (queue.Result, error)
	// Budget is the stage's clock_minutes plus run.grace_minutes (D10).
	Budget(stage string) time.Duration
	NewSession() (string, error)
	// Claim takes the item for session (claim.sh claim MANIFEST U); an error
	// is a refusal (someone else holds it). Release gives it back if session
	// still holds it; an error is stop-the-line.
	Claim(it Item, session string) error
	Release(it Item, session string) error
	// Prompt writes the attempt's compiled prompt for session; continues is
	// the prompt it continues ("" for a fresh child) and returns its path.
	Prompt(it Item, session, continues string) (string, error)
	// Execute launches the executor child (run-attempt --stage execute);
	// resume continues session's transcript (D6).
	Execute(it Item, prompt, session string, resume bool) (Launch, error)
	// Head is the item's branch head after a child.
	Head(it Item) (string, error)
	// Gate runs gate-check.sh on head (D7).
	Gate(it Item, head string) error
	// ChecksTouched lists the paths of the diff origin/main...head that touch
	// check configuration or delete a test file (D9; a heuristic).
	ChecksTouched(it Item, head string) ([]string, error)
	// Review builds the handed set, launches a new reviewer child in session
	// (no session persistence), and commits its review.md to the branch; it
	// returns the new head.
	Review(it Item, head, session string) (string, Launch, error)
	// Iterate is factory iteration --stage stage --head head.
	Iterate(it Item, stage, head string) (Next, error)
	// Decide is continuation.Decide over the manifest log (D5).
	Decide(it Item, executor string) (fresh bool, why string, err error)
	// Reopen is manifest.sh reopen MANIFEST execute REASON.
	Reopen(it Item, reason string) error
	// Advance is manifest.sh advance to the next stage (review after a
	// passing execute, verify after a merge), with head's evidence.
	Advance(it Item, to, head string) error
	// WaitChecks is execute's wait for head's checks (merge-checks.sh --wait,
	// at most 10 minutes, with stages.execute.late_checks as --late: those may
	// finish later, #207); an error is a check still pending or a read that
	// failed. The merge waits for the checks main requires itself (#289).
	WaitChecks(it Item, head string) error
	// Merge squash-merges the item's PR at head as the agent (D8), only when
	// head is the review commit on reviewed (#201).
	Merge(it Item, reviewed, head string) error
	// Park posts the decision on the issue, writes the log row and leaves
	// the item for Alexis.
	Park(it Item, why string) error
}

// Opts is one run.
type Opts struct {
	Phase      string
	Minutes    int
	AgentMerge bool
}

// Outcome is what the loop did with one item.
type Outcome struct {
	Item     Item
	Result   string // parked, merged, skipped
	Why      string
	Attempts []string // one line per child, in order
}

// Report is the run's record (D11).
type Report struct {
	Phase      string
	Started    time.Time
	Ended      time.Time
	AgentMerge bool
	Items      []Outcome
	Skipped    []queue.Skip
	NotRun     []queue.Skip
	Stop       string // why the run stopped
	FreshOnly  string // set when the D6 fallback turned continuation off
}

// errQueue opens the stop reason when the queue can't be read.
const errQueue = "the queue can't be read"

// stopError is a stop-the-line event (D9) or the clock (D10): the run ends.
type stopError struct{ why string }

func (e stopError) Error() string { return e.why }

func stopf(format string, a ...any) error { return stopError{fmt.Sprintf(format, a...)} }

// errParked ends an item that d9 parked: the run goes on to the next one.
var errParked = errors.New("the item is parked")

type loop struct {
	env       Env
	o         Opts
	deadline  time.Time
	rep       *Report
	freshOnly bool
}

// Run runs the loop and returns its report. The report is always returned,
// with Stop set; an error is only one the report couldn't record.
func Run(env Env, o Opts) Report {
	start := env.Now()
	rep := Report{Phase: o.Phase, Started: start, AgentMerge: o.AgentMerge}
	l := &loop{env: env, o: o, deadline: start.Add(time.Duration(o.Minutes) * time.Minute), rep: &rep}
	rep.Stop = l.run()
	rep.Ended = env.Now()
	return rep
}

func (l *loop) run() string {
	if err := l.env.MainGreen(); err != nil {
		return fmt.Sprintf("stop-the-line: origin/main is not green at preflight: %v", err)
	}
	q, err := l.env.Queue()
	if err != nil {
		return fmt.Sprintf("%s: %v", errQueue, err)
	}
	l.rep.Skipped, l.rep.NotRun = q.Skipped, q.NotRun
	for i, e := range q.Queue {
		if i > 0 {
			if err := l.env.MainGreen(); err != nil {
				return fmt.Sprintf("stop-the-line: origin/main is not green between items: %v", err)
			}
		}
		out, err := l.item(Item{ID: e.ID, Path: e.Path, Stage: e.Stage})
		l.rep.Items = append(l.rep.Items, out)
		var s stopError
		if errors.As(err, &s) {
			return s.why
		}
	}
	return "the queue is empty"
}

// room refuses a launch that can't finish inside the run (D10).
func (l *loop) room(stage string) error {
	left := l.deadline.Sub(l.env.Now())
	if b := l.env.Budget(stage); left < b {
		return stopf("the run clock: %s left, below the %s stage budget plus grace (%s)", left.Round(time.Second), stage, b)
	}
	return nil
}

// park ends the item at a human gate.
func (l *loop) park(out *Outcome, why string) error {
	out.Result, out.Why = "parked", why
	if err := l.env.Park(out.Item, why); err != nil {
		return stopf("stop-the-line: #%d can't be parked (%v)", out.Item.ID, err)
	}
	return nil
}

// d9 is the stop-the-line check on head's diff (D9). Nil means only that the
// diff was read and is clean. A diff that can't be read parks the item and is
// errParked, never park's nil: the item would go on to the merge (#246).
func (l *loop) d9(out *Outcome, head string) error {
	paths, err := l.env.ChecksTouched(out.Item, head)
	if err != nil {
		if perr := l.park(out, fmt.Sprintf("the diff can't be read: %v", err)); perr != nil {
			return perr
		}
		return errParked
	}
	if len(paths) > 0 {
		out.Result, out.Why = "stopped", fmt.Sprintf("the diff touches check configuration or deletes a test: %q", paths)
		return stopf("stop-the-line: #%d's diff touches check configuration or deletes a test (rule 1, for Alexis): %q", out.Item.ID, paths)
	}
	return nil
}

// parkText is the park comment: the decision table (the skill's format) and
// the run's agent-merge flag (D8).
func parkText(phase, started string, agentMerge bool, why string) string {
	flag := "no"
	if agentMerge {
		flag = "yes"
	}
	return fmt.Sprintf("Parked by `factory run --phase %s` (run started %s, agent_merge=%s).\n\n"+
		"| Question | Options | Evidence | Recommendation | What changes if yes |\n|---|---|---|---|---|\n"+
		"| How does this item go on? factory run stopped it at a human gate: %s | (a) act on the gate (approve, merge, override, or fix by hand); (b) leave it parked | the manifest log's run (attempt), run (iteration) and run (park) rows; the run report | (a) | the next factory run queues it again from its manifest's stage |\n",
		phase, started, flag, cell(why))
}

// child claims for session, runs f, then releases; a release that fails is
// stop-the-line (D9), whatever f returned.
func (l *loop) child(it Item, session string, f func() error) (claimed bool, err error) {
	if err := l.env.Claim(it, session); err != nil {
		return false, err
	}
	ferr := f()
	if rerr := l.env.Release(it, session); rerr != nil {
		return true, stopf("stop-the-line: the claim of #%d for %s can't be released (%v)", it.ID, session, rerr)
	}
	return true, ferr
}

func (l *loop) item(it Item) (Outcome, error) {
	out := Outcome{Item: it}
	stage, executor, prompt, head := it.Stage, "", "", ""
	for {
		switch stage {
		case "execute":
			if err := l.room("execute"); err != nil {
				out.Result, out.Why = "stopped", err.Error()
				return out, err
			}
			fresh, why := true, "(iv) the first execute attempt of the item in this run"
			if executor != "" {
				var err error
				if fresh, why, err = l.env.Decide(it, executor); err != nil {
					return out, l.park(&out, fmt.Sprintf("the continuation record can't be read: %v", err))
				}
				if !fresh && l.freshOnly {
					fresh, why = true, "the D6 fallback: a resumed child reported another session id earlier in this run"
				}
			}
			session, continues := executor, prompt
			if fresh {
				var err error
				if session, err = l.env.NewSession(); err != nil {
					return out, stopf("stop-the-line: no session id: %v", err)
				}
				continues = ""
			}
			var ln Launch
			claimed, err := l.child(it, session, func() error {
				p, err := l.env.Prompt(it, session, continues)
				if err != nil {
					return fmt.Errorf("the prompt can't be written: %w", err)
				}
				prompt = p
				ln, err = l.env.Execute(it, p, session, !fresh)
				return err
			})
			var s stopError
			switch {
			case errors.As(err, &s):
				return out, err
			case !claimed:
				out.Result, out.Why = "skipped", fmt.Sprintf("the claim was refused: %v", err)
				return out, nil
			case err != nil:
				return out, l.park(&out, fmt.Sprintf("execute launch: %v", err))
			}
			out.Attempts = append(out.Attempts, fmt.Sprintf("execute session=%s fresh=%v (%s) exit=%d", session, fresh, why, ln.Exit))
			if ln.Session != "" && ln.Session != session {
				if !fresh {
					// D6 fallback: the resume changed the id. Refused, and
					// every later retry in this run is fresh.
					l.freshOnly = true
					l.rep.FreshOnly = fmt.Sprintf("#%d: a resumed child reported session %s, not %s", it.ID, ln.Session, session)
					return out, l.park(&out, "a resumed child reported another session id (D6); continuation is off for the rest of the run")
				}
				return out, stopf("stop-the-line: #%d's child reported session %s, not %s", it.ID, ln.Session, session)
			}
			executor = session
			if head, err = l.env.Head(it); err != nil {
				return out, l.park(&out, fmt.Sprintf("the branch head can't be read: %v", err))
			}
			if derr := l.d9(&out, head); derr != nil {
				return out, derr
			}
			// The gate's log is the iteration's gate-pass input; a failing
			// gate is the iteration's to judge.
			_ = l.env.Gate(it, head)
			// factory iteration only once the head's checks have finished
			// (review 1 F5): a pending check would spend an attempt.
			if werr := l.env.WaitChecks(it, head); werr != nil {
				return out, l.park(&out, fmt.Sprintf("the head's checks are still pending or can't be read: %v", werr))
			}
			next, err := l.env.Iterate(it, "execute", head)
			if err != nil {
				return out, l.park(&out, fmt.Sprintf("factory iteration (execute): %v", err))
			}
			switch next {
			case Done:
				if err := l.env.Advance(it, "review", head); err != nil {
					return out, l.park(&out, fmt.Sprintf("execute passed, but the manifest can't be advanced to review: %v", err))
				}
				stage = "review"
			case Retry:
			default:
				return out, l.park(&out, "execute: factory iteration says stop (the attempt cap, or two iterations that did not move)")
			}
		case "review":
			if err := l.room("review"); err != nil {
				out.Result, out.Why = "stopped", err.Error()
				return out, err
			}
			if head == "" {
				h, herr := l.env.Head(it)
				if herr != nil {
					return out, l.park(&out, fmt.Sprintf("the branch head can't be read: %v", herr))
				}
				head = h
			}
			// D9 before the review and any merge (review 1 F4): an item
			// queued at review never passed the check after execute.
			if err := l.d9(&out, head); err != nil {
				return out, err
			}
			reviewer, err := l.env.NewSession()
			if err != nil {
				return out, stopf("stop-the-line: no session id: %v", err)
			}
			var ln Launch
			reviewed := head
			claimed, err := l.child(it, reviewer, func() error {
				var rerr error
				head, ln, rerr = l.env.Review(it, head, reviewer)
				return rerr
			})
			var s stopError
			switch {
			case errors.As(err, &s):
				return out, err
			case !claimed:
				out.Result, out.Why = "skipped", fmt.Sprintf("the claim was refused: %v", err)
				return out, nil
			case err != nil:
				return out, l.park(&out, fmt.Sprintf("review: %v", err))
			}
			out.Attempts = append(out.Attempts, fmt.Sprintf("review session=%s exit=%d", reviewer, ln.Exit))
			if ln.Session != "" && ln.Session != reviewer {
				return out, stopf("stop-the-line: #%d's reviewer reported session %s, not %s", it.ID, ln.Session, reviewer)
			}
			next, err := l.env.Iterate(it, "review", head)
			if err != nil {
				return out, l.park(&out, fmt.Sprintf("factory iteration (review): %v", err))
			}
			switch next {
			case Done:
				if !l.o.AgentMerge {
					return out, l.park(&out, "review PASS: Alexis merges (the run has no --agent-merge)")
				}
				if err := l.env.Merge(it, reviewed, head); err != nil {
					return out, l.park(&out, fmt.Sprintf("review PASS, but the merge failed or its rules don't hold: %v", err))
				}
				if err := l.env.Advance(it, "verify", head); err != nil {
					return out, l.park(&out, fmt.Sprintf("merged, but the manifest can't be advanced to verify: %v", err))
				}
				if err := l.park(&out, "review PASS, squash merged by the agent (--agent-merge); left at verify"); err != nil {
					return out, err
				}
				out.Result = "merged"
				return out, nil
			case Retry:
				if err := l.env.Reopen(it, "review FAIL in factory run"); err != nil {
					return out, l.park(&out, fmt.Sprintf("the reopen to execute failed: %v", err))
				}
				stage = "execute"
			default:
				return out, l.park(&out, "review: factory iteration says stop (the attempt cap, or two iterations that did not move)")
			}
		default:
			return out, l.park(&out, fmt.Sprintf("stage %q is not one the loop runs", stage))
		}
	}
}
