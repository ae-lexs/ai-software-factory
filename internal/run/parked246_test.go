package run

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/queue"
)

// #246 (#244 C1): an item the loop parked is finished for the run. d9 parked
// an item whose diff can't be read and returned nil, so the item went on to
// the gate, the review and, with --agent-merge, the merge.

// failAt is the fake with one step of item 7 that fails.
type failAt struct {
	*fake
	step string
}

var errStep = errors.New("scripted failure")

func (f failAt) fails(it Item, step string) error {
	if it.ID == 7 && f.step == step {
		return errStep
	}
	return nil
}

func (f failAt) ChecksTouched(it Item, h string) ([]string, error) {
	if err := f.fails(it, "diff"); err != nil {
		return nil, err
	}
	return f.fake.ChecksTouched(it, h)
}

func (f failAt) Head(it Item) (string, error) {
	if err := f.fails(it, "head"); err != nil {
		return "", err
	}
	return f.fake.Head(it)
}

func (f failAt) Review(it Item, h, s string) (string, Launch, error) {
	if err := f.fails(it, "review"); err != nil {
		return h, Launch{}, err
	}
	return f.fake.Review(it, h, s)
}

func (f failAt) Decide(it Item, ex string) (bool, string, error) {
	if err := f.fails(it, "decide"); err != nil {
		return true, "", err
	}
	return f.fake.Decide(it, ex)
}

func (f failAt) Reopen(it Item, why string) error {
	if err := f.fails(it, "reopen"); err != nil {
		return err
	}
	return f.fake.Reopen(it, why)
}

func (f failAt) Advance(it Item, to, h string) error {
	if err := f.fails(it, "advance "+to); err != nil {
		return err
	}
	return f.fake.Advance(it, to, h)
}

// parkIsLast fails unless #7 was parked and nothing was done with it after
// that: no gate, claim, review, merge or manifest move.
func parkIsLast(t *testing.T, calls []string) {
	t.Helper()
	at := slices.IndexFunc(calls, func(c string) bool { return strings.HasPrefix(c, "park #7") })
	if at < 0 {
		t.Fatalf("#7 was not parked: %q", calls)
	}
	for _, c := range calls[at+1:] {
		if strings.Contains(c, "#7") {
			t.Fatalf("#7 went on after its park, with %q: %q", c, calls)
		}
	}
}

// A diff that can't be read parks the item, after execute and at review, and
// ends it there. The next item still runs, and merges.
func TestUnreadableDiffNeverMerges(t *testing.T) {
	for _, stage := range []string{"execute", "review"} {
		t.Run(stage, func(t *testing.T) {
			f := newFake()
			f.q = queue.Result{Queue: []queue.Entry{{ID: 7, Stage: stage}, {ID: 8, Stage: "review"}}}
			f.iters = []Next{Done, Done, Done}
			r := Run(failAt{f, "diff"}, Opts{Phase: "2", Minutes: 600, AgentMerge: true})
			parkIsLast(t, f.calls)
			if r.Stop != "the queue is empty" || len(r.Items) != 2 {
				t.Fatalf("stop %q, items %+v; want both items run", r.Stop, r.Items)
			}
			if got := r.Items[0]; got.Result != "parked" || !strings.Contains(got.Why, "the diff can't be read") {
				t.Fatalf("#7 is %q (%s), want parked on the diff", got.Result, got.Why)
			}
			if r.Items[1].Result != "merged" {
				t.Fatalf("#8 is %q, want merged", r.Items[1].Result)
			}
		})
	}
}

// Every other way the loop parks an item before a merge ends it too.
func TestParkIsTheItemsLastStep(t *testing.T) {
	for _, c := range []struct {
		name, stage, step string
		set               func(*fake)
	}{
		{name: "execute launch", stage: "execute", set: func(f *fake) { f.execErr = errStep }},
		{name: "resumed child with another session", stage: "execute", set: func(f *fake) {
			f.iters = []Next{Done, Retry, Done, Done}
			f.decides = []bool{false}
			f.launches = []Launch{{}, {Session: "other"}}
		}},
		{name: "head after execute", stage: "execute", step: "head"},
		{name: "head at review", stage: "review", step: "head"},
		{name: "pending checks", stage: "execute", set: func(f *fake) { f.waitErr = []error{errStep} }},
		{name: "execute iteration", stage: "execute", set: func(f *fake) { f.iters = nil }},
		{name: "execute stop", stage: "execute", set: func(f *fake) { f.iters = []Next{Stop, Done, Done} }},
		{name: "advance to review", stage: "execute", step: "advance review"},
		{name: "review launch", stage: "review", step: "review"},
		{name: "review iteration", stage: "review", set: func(f *fake) { f.iters = nil }},
		{name: "review stop", stage: "review", set: func(f *fake) { f.iters = []Next{Stop, Done, Done} }},
		{name: "reopen", stage: "review", step: "reopen", set: func(f *fake) { f.iters = []Next{Retry, Done, Done} }},
		{name: "continuation record", stage: "execute", step: "decide", set: func(f *fake) { f.iters = []Next{Done, Retry, Done, Done} }},
		{name: "refused merge", stage: "review", set: func(f *fake) { f.mergeErr = errStep }},
		{name: "unknown stage", stage: "spec"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake()
			f.q = one(7, c.stage)
			f.iters = []Next{Done, Done, Done}
			if c.set != nil {
				c.set(f)
			}
			r := Run(failAt{f, c.step}, Opts{Phase: "2", Minutes: 600, AgentMerge: true})
			parkIsLast(t, f.calls)
			if len(r.Items) != 1 || r.Items[0].Result != "parked" {
				t.Fatalf("items %+v, want #7 parked", r.Items)
			}
		})
	}
}
