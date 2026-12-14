package run

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/queue"
)

// fake is a scripted Env: each list is consumed in order, and every call is
// recorded in calls.
type fake struct {
	now      time.Time
	step     time.Duration // the clock moves this much per call
	mainRed  []bool        // per MainGreen call; missing = green
	q        queue.Result
	qErr     error
	budget   time.Duration
	sessions int
	claimErr map[string]error // by session
	relErr   error
	launches []Launch // per Execute call; missing = Launch{Session: <the session>}
	execErr  error
	touched  []string
	iters    []Next // per Iterate call, execute and review alike
	decides  []bool // per Decide call: fresh
	mergeErr error
	waitErr  []error // per WaitChecks call; missing = green
	calls    []string
	held     map[string]bool // claims not yet released
}

func (f *fake) rec(format string, a ...any) { f.calls = append(f.calls, fmt.Sprintf(format, a...)) }
func (f *fake) Now() time.Time {
	t := f.now
	f.now = f.now.Add(f.step)
	return t
}

func (f *fake) MainGreen() error {
	f.rec("main")
	red := len(f.mainRed) > 0 && f.mainRed[0]
	if len(f.mainRed) > 0 {
		f.mainRed = f.mainRed[1:]
	}
	if red {
		return errors.New("1 failed")
	}
	return nil
}
func (f *fake) Queue() (queue.Result, error) { f.rec("queue"); return f.q, f.qErr }
func (f *fake) Budget(string) time.Duration  { return f.budget }
func (f *fake) NewSession() (string, error) {
	f.sessions++
	return fmt.Sprintf("s%d", f.sessions), nil
}

func (f *fake) Claim(it Item, s string) error {
	f.rec("claim #%d %s", it.ID, s)
	if err := f.claimErr[s]; err != nil {
		return err
	}
	if f.held == nil {
		f.held = map[string]bool{}
	}
	f.held[s] = true
	return nil
}

func (f *fake) Release(it Item, s string) error {
	f.rec("release #%d %s", it.ID, s)
	delete(f.held, s)
	return f.relErr
}

func (f *fake) Prompt(it Item, s, cont string) (string, error) {
	f.rec("prompt #%d %s continues=%q", it.ID, s, cont)
	return "prompt-" + s, nil
}

func (f *fake) Execute(it Item, p, s string, resume bool) (Launch, error) {
	f.rec("execute #%d %s resume=%v", it.ID, s, resume)
	l := Launch{Session: s}
	if len(f.launches) > 0 {
		l, f.launches = f.launches[0], f.launches[1:]
		if l.Session == "" {
			l.Session = s
		}
	}
	return l, f.execErr
}
func (f *fake) Head(Item) (string, error)                    { return "h", nil }
func (f *fake) Gate(it Item, h string) error                 { f.rec("gate #%d", it.ID); return nil }
func (f *fake) ChecksTouched(Item, string) ([]string, error) { return f.touched, nil }
func (f *fake) Review(it Item, h, s string) (string, Launch, error) {
	f.rec("review #%d %s", it.ID, s)
	return "h2", Launch{Session: s}, nil
}

func (f *fake) Iterate(it Item, stage, h string) (Next, error) {
	if len(f.iters) == 0 {
		return "", errors.New("no scripted iteration")
	}
	n := f.iters[0]
	f.iters = f.iters[1:]
	f.rec("iterate #%d %s %s", it.ID, stage, n)
	return n, nil
}

func (f *fake) Decide(it Item, ex string) (bool, string, error) {
	fresh := true
	if len(f.decides) > 0 {
		fresh, f.decides = f.decides[0], f.decides[1:]
	}
	f.rec("decide #%d %s fresh=%v", it.ID, ex, fresh)
	return fresh, "scripted", nil
}

func (f *fake) Reopen(it Item, _ string) error { f.rec("reopen #%d", it.ID); return nil }
func (f *fake) Advance(it Item, to, _ string) error {
	f.rec("advance #%d %s", it.ID, to)
	return nil
}

func (f *fake) WaitChecks(it Item, _ string) error {
	f.rec("wait #%d", it.ID)
	if len(f.waitErr) > 0 {
		err := f.waitErr[0]
		f.waitErr = f.waitErr[1:]
		return err
	}
	return nil
}
func (f *fake) Merge(it Item, _, _ string) error { f.rec("merge #%d", it.ID); return f.mergeErr }
func (f *fake) Park(it Item, why string) error   { f.rec("park #%d: %s", it.ID, why); return nil }

func one(id int, stage string) queue.Result {
	return queue.Result{Queue: []queue.Entry{{ID: id, Path: fmt.Sprintf("m%d", id), Stage: stage}}}
}

func newFake() *fake {
	return &fake{now: time.Date(2026, 12, 13, 0, 0, 0, 0, time.UTC), budget: 10 * time.Minute}
}

func has(t *testing.T, calls []string, want ...string) {
	t.Helper()
	i := 0
	for _, c := range calls {
		if i < len(want) && strings.HasPrefix(c, want[i]) {
			i++
		}
	}
	if i < len(want) {
		t.Fatalf("calls %q\nmissing, in order, from %q", calls, want[i:])
	}
}

// The test plan's loop row: execute, review FAIL, a continued execute, review
// PASS, parked with no --agent-merge; each claim released after its child.
func TestLoopContinueThenPark(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.iters = []Next{Done, Retry, Done, Done}
	f.decides = []bool{false}
	r := Run(f, Opts{Phase: "2", Minutes: 600})
	has(t, f.calls,
		"main", "queue",
		"claim #7 s1", `prompt #7 s1 continues=""`, "execute #7 s1 resume=false", "release #7 s1",
		"gate #7", "iterate #7 execute done",
		"claim #7 s2", "review #7 s2", "release #7 s2", "iterate #7 review retry", "reopen #7",
		"decide #7 s1 fresh=false",
		"claim #7 s1", `prompt #7 s1 continues="prompt-s1"`, "execute #7 s1 resume=true", "release #7 s1",
		"iterate #7 execute done", "claim #7 s3", "review #7 s3", "iterate #7 review done",
		"park #7: review PASS: Alexis merges")
	if len(f.held) != 0 {
		t.Fatalf("claims still held: %v", f.held)
	}
	if r.Stop != "the queue is empty" || len(r.Items) != 1 || r.Items[0].Result != "parked" || len(r.Items[0].Attempts) != 4 {
		t.Fatalf("report %+v", r)
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "merge") {
			t.Fatal("merged without --agent-merge")
		}
	}
}

// A fresh decision gets a new session and no Continues.
func TestLoopFreshAfterReview(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.iters = []Next{Done, Retry, Done, Done}
	f.decides = []bool{true}
	Run(f, Opts{Phase: "2", Minutes: 600})
	has(t, f.calls, "decide #7 s1 fresh=true", "claim #7 s3", `prompt #7 s3 continues=""`, "execute #7 s3 resume=false")
}

// next=stop parks the item, and the next item runs.
func TestLoopStopParksAndMovesOn(t *testing.T) {
	f := newFake()
	f.q = queue.Result{Queue: []queue.Entry{{ID: 7, Stage: "execute"}, {ID: 8, Stage: "review"}}}
	f.iters = []Next{Stop, Done}
	r := Run(f, Opts{Phase: "2", Minutes: 600, AgentMerge: true})
	has(t, f.calls, "iterate #7 execute stop", "park #7: execute: factory iteration says stop", "main", "claim #8 s2", "review #8 s2", "iterate #8 review done", "merge #8", "park #8: review PASS, squash merged")
	if r.Items[0].Result != "parked" || r.Items[1].Result != "merged" {
		t.Fatalf("results %q %q", r.Items[0].Result, r.Items[1].Result)
	}
}

// A refused claim skips the item: nothing launches for it.
func TestLoopClaimRefusedSkips(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.claimErr = map[string]error{"s1": errors.New("held by another session")}
	r := Run(f, Opts{Phase: "2", Minutes: 600})
	for _, c := range f.calls {
		if strings.HasPrefix(c, "execute") || strings.HasPrefix(c, "park") {
			t.Fatalf("a refused claim still ran: %q", f.calls)
		}
	}
	if r.Items[0].Result != "skipped" {
		t.Fatalf("result %q", r.Items[0].Result)
	}
}

// Stop-the-line (D9): origin/main red at preflight or between items; a
// child's session id other than U; a diff touching check configuration; a
// claim that can't be released. The run stops and the report says why.
func TestLoopStopTheLine(t *testing.T) {
	cases := []struct {
		name string
		set  func(*fake)
		want string
	}{
		{"main red at preflight", func(f *fake) { f.mainRed = []bool{true} }, "not green at preflight"},
		{"main red between items", func(f *fake) {
			f.q = queue.Result{Queue: []queue.Entry{{ID: 7, Stage: "execute"}, {ID: 8, Stage: "execute"}}}
			f.mainRed = []bool{false, true}
			f.iters = []Next{Stop}
		}, "not green between items"},
		{"child reports another session", func(f *fake) { f.launches = []Launch{{Session: "zz"}} }, "reported session zz, not s1"},
		{"diff touches workflows", func(f *fake) { f.touched = []string{".github/workflows/ci.yaml"} }, "touches check configuration"},
		{"release fails", func(f *fake) { f.relErr = errors.New("lost") }, "can't be released"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFake()
			f.q = one(7, "execute")
			f.iters = []Next{Done, Done}
			c.set(f)
			r := Run(f, Opts{Phase: "2", Minutes: 600})
			if !strings.Contains(r.Stop, c.want) || !strings.HasPrefix(r.Stop, "stop-the-line") {
				t.Fatalf("stop %q, want %q", r.Stop, c.want)
			}
			for _, call := range f.calls {
				if strings.HasPrefix(call, "#8") || strings.HasPrefix(call, "claim #8") {
					t.Fatalf("ran past the stop: %q", f.calls)
				}
			}
		})
	}
}

// D10: no launch when the remaining time is below the stage budget.
func TestLoopClock(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.budget = 2 * time.Hour
	r := Run(f, Opts{Phase: "2", Minutes: 60})
	if !strings.Contains(r.Stop, "the run clock") {
		t.Fatalf("stop %q", r.Stop)
	}
	for _, c := range f.calls {
		if strings.HasPrefix(c, "claim") {
			t.Fatal("launched with no room on the clock")
		}
	}
}

// D6 fallback: a resumed child that reports another id is refused (parked),
// and every later retry in the run is fresh.
func TestLoopResumeFallback(t *testing.T) {
	f := newFake()
	f.q = queue.Result{Queue: []queue.Entry{{ID: 7, Stage: "execute"}, {ID: 8, Stage: "execute"}}}
	f.iters = []Next{Done, Retry /* #7 review */, Done, Retry /* #8 review */, Stop}
	f.decides = []bool{false, false}
	f.launches = []Launch{{}, {Session: "other"}, {}, {}}
	r := Run(f, Opts{Phase: "2", Minutes: 600})
	if r.FreshOnly == "" || r.Items[0].Result != "parked" {
		t.Fatalf("report %+v", r)
	}
	has(t, f.calls, "execute #7 s1 resume=true", "park #7: a resumed child", "decide #8 s3 fresh=false", `prompt #8 s5 continues=""`, "execute #8 s5 resume=false")
}

// D11: the report lists the items run, parked, skipped and not run, and the
// stop reason.
func TestReport(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.q.Skipped = []queue.Skip{{ID: 9, Reason: "held by a session"}}
	f.q.NotRun = []queue.Skip{{ID: 10, Reason: "at spec"}}
	f.iters = []Next{Stop}
	r := Run(f, Opts{Phase: "2", Minutes: 600})
	var b strings.Builder
	if err := r.Write(&b); err != nil {
		t.Fatal(err)
	}
	s := b.String()
	for _, want := range []string{"## Items run", "| #7 | execute | parked |", "## Parked", "- #7: execute: factory iteration says stop", "## Skipped", "- #9: held by a session", "## Not run by the loop", "- #10: at spec", "**Stopped:** the queue is empty", "## Changelog"} {
		if !strings.Contains(s, want) {
			t.Fatalf("report lacks %q:\n%s", want, s)
		}
	}
	if r.Name() != "2026-12-13-run-phase-2.md" {
		t.Fatalf("name %q", r.Name())
	}
}

// Review 1 F2 and F5: execute's checks finish before factory iteration; a
// passing execute advances the manifest to review; a review FAIL reopens it;
// an agent merge advances it to verify.
func TestLoopAdvancesTheManifest(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.iters = []Next{Done, Retry, Done, Done}
	f.decides = []bool{false}
	Run(f, Opts{Phase: "2", Minutes: 600, AgentMerge: true})
	has(t, f.calls,
		"gate #7", "wait #7", "iterate #7 execute done", "advance #7 review",
		"claim #7 s2", "review #7 s2", "iterate #7 review retry", "reopen #7",
		"execute #7 s1 resume=true", "gate #7", "wait #7", "iterate #7 execute done", "advance #7 review",
		"review #7 s3", "iterate #7 review done", "merge #7", "advance #7 verify", "park #7: review PASS, squash merged")
}

// Review 1 F5: checks still pending at the wait's cap park the item; no
// iteration is spent on a pending head.
func TestLoopPendingChecksPark(t *testing.T) {
	f := newFake()
	f.q = one(7, "execute")
	f.waitErr = []error{errors.New("still pending at 10 min")}
	f.iters = []Next{Done}
	r := Run(f, Opts{Phase: "2", Minutes: 600})
	for _, c := range f.calls {
		if strings.HasPrefix(c, "iterate") {
			t.Fatalf("iterated on a pending head: %q", f.calls)
		}
	}
	if r.Items[0].Result != "parked" || !strings.Contains(r.Items[0].Why, "pending") {
		t.Fatalf("outcome %+v", r.Items[0])
	}
}

// Review 1 F7: the park text is a decision table and carries the run's
// agent-merge flag (D8).
func TestParkCarriesTheTableAndFlag(t *testing.T) {
	s := parkText("2", "2026-12-13T00:00:00Z", true, "review PASS: Alexis merges")
	for _, w := range []string{"| Question | Options | Evidence | Recommendation | What changes if yes |", "agent_merge=yes", "review PASS: Alexis merges"} {
		if !strings.Contains(s, w) {
			t.Fatalf("park text lacks %q:\n%s", w, s)
		}
	}
}

// Review 1 F10: the next review name follows the highest existing number.
func TestNextReviewName(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"review.md", "review-1.md", "review-3.md", "review-pr196-2.md"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if got := nextReviewName(dir); got != "review-4.md" {
		t.Fatalf("next %q", got)
	}
}
