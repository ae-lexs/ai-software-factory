package procsweep

import (
	"context"
	"math"
	"math/rand"
	"slices"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// These tests are about one thing: a session id that comes back as an
// unrelated session is never swept (#236 review 2). In each, the child's
// command left a job (5000) in session 4242 and its leader is gone.

const (
	jobSession = 4242
	job        = 5000
	stranger   = 6000 // a process of the unrelated session that reuses the id
)

func at(t0 time.Time, s float64) time.Time { return t0.Add(time.Duration(s * float64(time.Second))) }

// jobLeft has the job seen once, 1 s after the record.
func jobLeft(t *testing.T) (f *fakeSys, tr *Tracker, t0 time.Time, dir string) {
	t.Helper()
	t0 = time.Now().Add(-10 * time.Minute)
	f = newFake(at(t0, 1))
	tr, dir = fakeTracker(t, t0.Add(-10*time.Second), f)
	record(t, dir, jobSession, t0)
	f.procs[job] = fakeProc{at(t0, 0.5), jobSession}
	observe(t, tr)
	return f, tr, t0, dir
}

func TestTrackerReusedJustAfterItWasSeenEmpty(t *testing.T) {
	f, tr, t0, _ := jobLeft(t)
	delete(f.procs, job)
	f.now = at(t0, 101)
	observe(t, tr)
	f.procs[jobSession] = fakeProc{at(t0, 101.5), jobSession}
	f.procs[stranger] = fakeProc{at(t0, 101.6), jobSession}
	f.now = at(t0, 200)
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v of an unrelated session", got)
	}
}

func TestTrackerReusedLeaderDatedEarlierLater(t *testing.T) {
	f, tr, t0, _ := jobLeft(t)
	delete(f.procs, job)
	f.procs[jobSession] = fakeProc{at(t0, 100.1), jobSession}
	f.now = at(t0, 101) // its age reads 0 s: started at 101
	observe(t, tr)
	f.now = at(t0, 200.2) // its age reads 100 s: started at 100.2
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v of an unrelated session", got)
	}
}

func TestTrackerReusedLeaderDatedEarlierInTheSweep(t *testing.T) {
	const ends = 4300
	f, tr, t0, dir := jobLeft(t)
	record(t, dir, ends, t0)
	f.procs[ends] = fakeProc{t0, ends}
	observe(t, tr)
	delete(f.procs, job)
	delete(f.procs, ends) // causes the second look
	f.procs[jobSession] = fakeProc{at(t0, 100.05), jobSession}
	f.now = at(t0, 101)
	afterList(tr, 1, func() { f.now = at(t0, 101.1) })
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v of an unrelated session", got)
	}
}

// The leader was seen gone, so a live process with its pid is another
// session's, however soon after the record it started.
func TestTrackerReusedSoonAfterTheRecord(t *testing.T) {
	f, tr, t0, _ := jobLeft(t)
	delete(f.procs, job)
	f.procs[jobSession] = fakeProc{at(t0, 1.6), jobSession}
	f.now = at(t0, 2)
	observe(t, tr)
	f.procs[stranger] = fakeProc{at(t0, 150), jobSession}
	f.now = at(t0, 200)
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v of an unrelated session", got)
	}
}

// Random times of the job's end, the reuse and the new leader's exit, one read
// a second. Only the case Alexis accepted may be killed (Tracker's comment):
// no read saw the session empty, and none saw the new leader. The job, when it
// is still there, always is.
func TestTrackerReuseAtRandomTimes(t *testing.T) {
	r := rand.New(rand.NewSource(1)) //nolint:gosec // G404: a repeatable test
	accepted := 0
	for i := range 3000 {
		f, tr, t0, _ := jobLeft(t)
		end := 5 + 3*r.Float64()
		if i%2 == 0 {
			end = 1.1 + 3*r.Float64() // near the record
		}
		reuse := end + 0.01 + 4*r.Float64()
		leaves := reuse + 3*r.Float64()
		if i%3 == 0 {
			leaves = math.Inf(1)
		}
		world := func(x float64) {
			f.now = at(t0, x)
			clear(f.procs)
			if x < end {
				f.procs[job] = fakeProc{at(t0, 0.5), jobSession}
			}
			if x >= reuse && x < leaves {
				f.procs[jobSession] = fakeProc{at(t0, reuse), jobSession}
			}
			if x >= reuse+0.05 {
				f.procs[stranger] = fakeProc{at(t0, reuse+0.05), jobSession}
			}
		}
		told := false
		for x := 1 + r.Float64(); x < 16; x++ {
			world(x)
			observe(t, tr)
			told = told || (x >= end && x < reuse) || (x >= reuse && x < leaves)
		}
		world(16 + r.Float64())
		got := sweepKilled(t, tr, f)
		if len(got) != 0 && told {
			t.Fatalf("run %d: killed %v; job ended %.2f, id reused %.2f, its leader left %.2f", i, got, end, reuse, leaves)
		}
		if len(got) != 0 {
			accepted++
		}
	}
	t.Logf("the accepted case: %d of 3000 runs", accepted)

	f, tr, t0, _ := jobLeft(t)
	for x := 2.0; x < 16; x++ {
		f.now = at(t0, x)
		observe(t, tr)
	}
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{job}) {
		t.Errorf("killed %v, want the job", got)
	}
}

// A read of Watch's whose ps hangs doesn't hold the sweep up, and isn't a
// failed read.
func TestTrackerSweepDoesNotWaitForAWatchRead(t *testing.T) {
	f, tr, t0, _ := jobLeft(t)
	f.now = at(t0, 100)
	ctx, cancel := context.WithCancel(t.Context())
	hung, list := make(chan struct{}), tr.sys.list
	first := true
	tr.sys.list = func(c context.Context) ([]proc, error) {
		if !first {
			return list(c)
		}
		first = false
		close(hung)
		select {
		case <-c.Done():
			return nil, c.Err()
		case <-time.After(5 * time.Second):
			return nil, context.DeadlineExceeded
		}
	}
	watched := make(chan struct{})
	go func() { defer close(watched); tr.Watch(ctx, time.Hour) }()
	<-hung
	began := time.Now()
	n, err := tr.Sweep(t.Context(), syscall.SIGTERM)
	took := time.Since(began)
	cancel()
	<-watched
	if n != 1 || err != nil || took > 3*time.Second {
		t.Errorf("Sweep = %d, %v after %v, want the job at once", n, err, took)
	}
	if err := tr.WatchErr(); err != nil {
		t.Errorf("WatchErr = %v", err)
	}
}

// While a sweep is under way Watch starts no read, which would hold it up; after
// it, Watch reads again.
func TestTrackerNoWatchReadDuringASweep(t *testing.T) {
	_, tr, _, _ := jobLeft(t)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	afterList(tr, 1, func() {
		done := make(chan struct{})
		go func() { defer close(done); tr.read(ctx) }()
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			t.Error("a read of Watch's waits for the sweep")
		}
	})
	if n, err := tr.Sweep(t.Context(), syscall.SIGTERM); n != 1 || err != nil {
		t.Errorf("Sweep = %d, %v", n, err)
	}
	if tr.Reads() != 0 {
		t.Errorf("%d reads during the sweep, want 0", tr.Reads())
	}
	tr.read(ctx)
	if tr.Reads() != 1 {
		t.Errorf("%d reads after the sweep, want 1", tr.Reads())
	}
}

// Reads don't overlap: the rule needs the looks in their order.
func TestTrackerReadsTakeTurns(t *testing.T) {
	_, tr, _, _ := jobLeft(t)
	var under, overlaps atomic.Int32
	list := tr.sys.list
	tr.sys.list = func(ctx context.Context) ([]proc, error) {
		if under.Add(1) > 1 {
			overlaps.Add(1)
		}
		defer under.Add(-1)
		time.Sleep(50 * time.Millisecond)
		return list(ctx)
	}
	errs := make(chan error)
	for range 2 {
		go func() { _, _, err := tr.observe(t.Context()); errs <- err }()
	}
	for range 2 {
		if err := <-errs; err != nil {
			t.Error(err)
		}
	}
	if overlaps.Load() != 0 {
		t.Error("two reads ran at once")
	}
}

// A session recorded twice while it is live has two spans; a reuse ends both.
func TestTrackerRecordedTwiceThenReused(t *testing.T) {
	f, tr, t0, dir := jobLeft(t)
	record(t, dir, jobSession, at(t0, 20))
	f.now = at(t0, 21)
	observe(t, tr)
	f.now = at(t0, 22)
	observe(t, tr)
	delete(f.procs, job)
	f.procs[jobSession] = fakeProc{at(t0, 100), jobSession}
	f.procs[stranger] = fakeProc{at(t0, 100), jobSession}
	f.now = at(t0, 101)
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v of an unrelated session", got)
	}
}
