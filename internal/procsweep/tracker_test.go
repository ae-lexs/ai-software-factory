package procsweep

import (
	"context"
	"errors"
	"slices"
	"syscall"
	"testing"
	"time"
)

// fakeSys is a process table the test sets: pid -> (start, session).
type fakeSys struct {
	now    time.Time
	procs  map[int]fakeProc
	killed []int
	listOK bool
}

type fakeProc struct {
	start time.Time
	sid   int
}

const fakeOwn = 99

func newFake(now time.Time) *fakeSys {
	return &fakeSys{now: now, procs: map[int]fakeProc{}, listOK: true}
}

func (f *fakeSys) sys() sys {
	return sys{
		list: func(context.Context) ([]proc, error) {
			if !f.listOK {
				return nil, errors.New("ps failed")
			}
			var ps []proc
			for pid, p := range f.procs {
				ps = append(ps, proc{pid, p.start})
			}
			return ps, nil
		},
		getsid: func(pid int) (int, error) {
			if pid == 0 {
				return fakeOwn, nil
			}
			p, ok := f.procs[pid]
			if !ok {
				return 0, syscall.ESRCH
			}
			return p.sid, nil
		},
		kill: func(pid int, _ syscall.Signal) error { f.killed = append(f.killed, pid); return nil },
		now:  func() time.Time { return f.now },
	}
}

func fakeTracker(t *testing.T, launched time.Time, f *fakeSys) (*Tracker, string) {
	t.Helper()
	dir := t.TempDir()
	tr := NewTracker(dir, launched)
	tr.sys = f.sys()
	return tr, dir
}

func observe(t *testing.T, tr *Tracker) {
	t.Helper()
	if _, _, err := tr.observe(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func sweepKilled(t *testing.T, tr *Tracker, f *fakeSys) []int {
	t.Helper()
	if _, err := tr.Sweep(t.Context(), syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	slices.Sort(f.killed)
	return f.killed
}

// Review 1 F1: the child's session leader has exited, its pid comes back as
// the leader of an unrelated session, and that session backgrounds a process
// and exits before the end. One read at the end sees only a recorded session
// id; the tracker saw the leader gone and stops the child's span there.
func TestTrackerReusedAfterLeaderGone(t *testing.T) {
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(3 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	const sid, orphanPid, otherPid = 4242, 5000, 6000
	record(t, dir, sid, t0)
	f.procs[orphanPid] = fakeProc{t0.Add(time.Second), sid} // the child's, leader exited
	observe(t, tr)
	f.now = t0.Add(40 * time.Second)
	f.procs[otherPid] = fakeProc{t0.Add(30 * time.Second), sid} // the reused session's
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{orphanPid}) {
		t.Errorf("killed %v, want only the child's %d (not %d, of a session that reused the id)", got, orphanPid, otherPid)
	}
}

// A live leader that started after its record is a reused pid: the span
// ends at its start, and stays ended after that leader exits too.
func TestTrackerReusedLeaderThenGone(t *testing.T) {
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(21 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	const sid, orphanPid, otherPid = 4242, 5000, 6000
	record(t, dir, sid, t0)
	f.procs[orphanPid] = fakeProc{t0.Add(time.Second), sid}
	f.procs[sid] = fakeProc{t0.Add(20 * time.Second), sid} // the reused leader
	observe(t, tr)
	delete(f.procs, sid)
	f.procs[otherPid] = fakeProc{t0.Add(25 * time.Second), sid}
	f.now = t0.Add(40 * time.Second)
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{orphanPid}) {
		t.Errorf("killed %v, want only %d", got, orphanPid)
	}
}

// The child's own later command gets the same pid and records it again (its
// time refreshed, review 1 F4): a new span opens, and the gap between the
// two stays closed.
func TestTrackerRecordedAgain(t *testing.T) {
	t0 := time.Now().Add(-2 * time.Minute)
	f := newFake(t0.Add(2 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	const sid, first, other, second = 4242, 5000, 6000, 7000
	record(t, dir, sid, t0)
	f.procs[first] = fakeProc{t0.Add(time.Second), sid}
	observe(t, tr)
	f.procs[other] = fakeProc{t0.Add(30 * time.Second), sid}
	record(t, dir, sid, t0.Add(60*time.Second))
	f.procs[sid] = fakeProc{t0.Add(60 * time.Second), sid}
	f.procs[second] = fakeProc{t0.Add(61 * time.Second), sid}
	f.now = t0.Add(62 * time.Second)
	observe(t, tr)
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{sid, first, second}) {
		t.Errorf("killed %v, want %v (not %d, started between the spans)", got, []int{sid, first, second}, other)
	}
}

// A ps read that ends late dates the live leader a few seconds after its
// record: it is still the recorder (review 1 F4), not a reused pid.
func TestTrackerLateRead(t *testing.T) {
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(4 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	const sid, member = 4242, 5000
	record(t, dir, sid, t0)
	f.procs[sid] = fakeProc{t0.Add(3500 * time.Millisecond), sid}
	f.procs[member] = fakeProc{t0.Add(10 * time.Second), sid}
	observe(t, tr)
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{sid, member}) {
		t.Errorf("killed %v, want %v", got, []int{sid, member})
	}
}

// A failed read while the child runs is kept and reported (fail visible).
func TestTrackerWatchErr(t *testing.T) {
	f := newFake(time.Now())
	tr, _ := fakeTracker(t, time.Now(), f)
	watchOnce := func() {
		ctx, cancel := context.WithCancel(t.Context())
		done := make(chan struct{})
		before := tr.Reads()
		go func() { tr.Watch(ctx, time.Hour); close(done) }()
		for tr.Reads() == before {
			time.Sleep(time.Millisecond)
		}
		cancel()
		<-done
	}
	watchOnce()
	if tr.WatchErr() != nil {
		t.Fatalf("a read that worked is reported: %v", tr.WatchErr())
	}
	f.listOK = false
	watchOnce()
	if err := tr.WatchErr(); err == nil {
		t.Error("a failed read while the child ran is not reported")
	}
	// A read cut short by the stop is not a failure.
	stopped := newFake(time.Now())
	st, _ := fakeTracker(t, time.Now(), stopped)
	stopped.listOK = false
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	st.Watch(ctx, time.Hour)
	if err := st.WatchErr(); err != nil {
		t.Errorf("a read under way at the stop is reported: %v", err)
	}
}

// Seen counts the recorded sessions followed (review 1 F2's canary check).
func TestTrackerSeen(t *testing.T) {
	t0 := time.Now()
	f := newFake(t0)
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	observe(t, tr)
	if tr.Seen() != 0 {
		t.Fatalf("Seen %d with no record", tr.Seen())
	}
	record(t, dir, 4242, t0)
	observe(t, tr)
	if tr.Seen() != 1 {
		t.Errorf("Seen %d, want 1", tr.Seen())
	}
}
