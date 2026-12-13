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
	// Merge squash-merges the item's PR at head as the agent (D8).
	Merge(it Item, head string) error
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


type loop struct {
	env       Env
	o         Opts
	deadline  time.Time
	rep       *Report
	freshOnly bool
}

// Run runs the loop and returns its report (red stub).
func Run(env Env, o Opts) Report { return Report{} }
