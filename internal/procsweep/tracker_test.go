package procsweep

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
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

// afterList runs f once, right after the nth process list from now on.
func afterList(tr *Tracker, n int, f func()) {
	list := tr.sys.list
	tr.sys.list = func(ctx context.Context) ([]proc, error) {
		ps, err := list(ctx)
		if n--; n == 0 {
			f()
		}
		return ps, err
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

// Review 1 F1: the child's session has ended, its id comes back as an
// unrelated session, and that session backgrounds a process and its leader
// exits before the end. One read at the end sees only a recorded session id;
// the tracker saw the session empty and stops the child's span there. The
// child's process exits first: neither Linux nor macOS gives out the id of a
// session that has a member (#209).
func TestTrackerReusedAfterLeaderGone(t *testing.T) {
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(3 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	const sid, orphanPid, otherPid = 4242, 5000, 6000
	record(t, dir, sid, t0)
	f.procs[orphanPid] = fakeProc{t0.Add(time.Second), sid} // the child's, leader exited
	observe(t, tr)
	delete(f.procs, orphanPid)
	f.now = t0.Add(5 * time.Second)
	observe(t, tr)
	f.now = t0.Add(40 * time.Second)
	f.procs[otherPid] = fakeProc{t0.Add(30 * time.Second), sid} // the reused session's
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v, want none (not %d, of a session that reused the id)", got, otherPid)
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
// two stays closed. The child's first process exits before the id comes back
// (#209, as in TestTrackerReusedAfterLeaderGone).
func TestTrackerRecordedAgain(t *testing.T) {
	t0 := time.Now().Add(-2 * time.Minute)
	f := newFake(t0.Add(2 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	const sid, first, other, second = 4242, 5000, 6000, 7000
	record(t, dir, sid, t0)
	f.procs[first] = fakeProc{t0.Add(time.Second), sid}
	observe(t, tr)
	delete(f.procs, first)
	f.now = t0.Add(5 * time.Second)
	observe(t, tr)
	f.procs[other] = fakeProc{t0.Add(30 * time.Second), sid}
	record(t, dir, sid, t0.Add(60*time.Second))
	f.procs[sid] = fakeProc{t0.Add(60 * time.Second), sid}
	f.procs[second] = fakeProc{t0.Add(61 * time.Second), sid}
	f.now = t0.Add(62 * time.Second)
	observe(t, tr)
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{sid, second}) {
		t.Errorf("killed %v, want %v (not %d, started between the spans)", got, []int{sid, second}, other)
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

// #209: a job left in the background forks its long-running process after its
// command's shell, the session's leader, has exited and been seen gone. That
// process is the child's, and the sweep stops it. The first read's clock is ten
// seconds slow, so the fork is far past a span that ended there, with no wait.
func TestTrackerLateFork(t *testing.T) {
	launched := time.Now().Add(-time.Minute)
	dir, files := t.TempDir(), t.TempDir()
	goFile, pidFile := filepath.Join(files, "go"), filepath.Join(files, "pid")
	sid := session(t, "(while [ ! -e "+goFile+" ]; do sleep 0.05; done; sleep 30 & echo $! > "+pidFile+".tmp; mv "+pidFile+".tmp "+pidFile+") >/dev/null 2>&1 </dev/null &")
	record(t, dir, sid, time.Now().Add(-10*time.Second))
	tr := NewTracker(dir, launched)
	tr.sys.now = func() time.Time { return time.Now().Add(-10 * time.Second) }
	observe(t, tr)
	tr.sys.now = time.Now
	if err := os.WriteFile(goFile, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	var pid int
	for end := time.Now().Add(20 * time.Second); pid == 0; time.Sleep(10 * time.Millisecond) {
		if b, err := os.ReadFile(pidFile); err == nil { //nolint:gosec // G304: the test's own file
			if pid, err = strconv.Atoi(strings.TrimSpace(string(b))); err != nil {
				t.Fatal(err)
			}
		} else if time.Now().After(end) {
			t.Fatal("the background job never forked")
		}
	}
	t.Cleanup(func() { _ = syscall.Kill(pid, syscall.SIGKILL) })
	if got, err := getsid(pid); err != nil || got != sid {
		t.Fatalf("the late process %d is in session %d (%v), want %d", pid, got, err, sid)
	}
	if n, err := tr.Sweep(t.Context(), syscall.SIGKILL); err != nil || n < 1 {
		t.Errorf("Sweep = %d, %v", n, err)
	}
	if !waitGone(pid, 10*time.Second) {
		t.Errorf("process %d, forked after its session's leader exited, outlived the sweep", pid)
	}
}

// #209: a process that forks and exits between the process list and the read
// of its session leaves the session looking empty while what it forked runs.
// The tracker looks again before it ends the span, and the sweep itself
// signals what the second look found.
func TestTrackerForkDuringRead(t *testing.T) {
	const sid, forker, forked, late = 4242, 5000, 5001, 5002
	setup := func(t *testing.T) (*fakeSys, *Tracker, time.Time) {
		t.Helper()
		t0 := time.Now().Add(-time.Minute)
		f := newFake(t0.Add(3 * time.Second))
		tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
		record(t, dir, sid, t0)
		f.procs[forker] = fakeProc{t0.Add(time.Second), sid}
		list := tr.sys.list
		tr.sys.list = func(ctx context.Context) ([]proc, error) {
			ps, err := list(ctx)
			if _, ok := f.procs[forker]; ok {
				delete(f.procs, forker)
				f.procs[forked] = fakeProc{t0.Add(3 * time.Second), sid}
			}
			return ps, err
		}
		return f, tr, t0
	}
	t.Run("while the child runs", func(t *testing.T) {
		f, tr, t0 := setup(t)
		observe(t, tr)
		f.now = t0.Add(40 * time.Second)
		f.procs[late] = fakeProc{t0.Add(30 * time.Second), sid}
		if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{forked, late}) {
			t.Errorf("killed %v, want %v", got, []int{forked, late})
		}
	})
	t.Run("in the sweep's own read", func(t *testing.T) {
		f, tr, _ := setup(t)
		if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{forked}) {
			t.Errorf("killed %v, want %v", got, []int{forked})
		}
	})
}

// The same for a session followed for a while, whose first process is gone.
func TestTrackerForkDuringALaterRead(t *testing.T) {
	const sid, forker, forked, late = 4242, 5000, 5001, 5002
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(2 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	record(t, dir, sid, t0)
	f.procs[forker] = fakeProc{t0.Add(time.Second), sid}
	observe(t, tr)
	f.now = t0.Add(20 * time.Second)
	afterList(tr, 1, func() {
		delete(f.procs, forker)
		f.procs[forked] = fakeProc{t0.Add(20 * time.Second), sid}
	})
	observe(t, tr)
	f.now = t0.Add(40 * time.Second)
	f.procs[late] = fakeProc{t0.Add(30 * time.Second), sid}
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{forked, late}) {
		t.Errorf("killed %v, want %v", got, []int{forked, late})
	}
}

// Review 1 F1 of #236: when another session's end causes the second look, an
// id seen reused in the first one stays reused, though its new leader is gone
// from the second.
func TestTrackerReuseSeenInTheFirstLook(t *testing.T) {
	const ends, sid, worker, late = 4300, 4242, 6000, 6001
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(2 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	record(t, dir, ends, t0)
	record(t, dir, sid, t0)
	f.procs[ends] = fakeProc{t0, ends}
	f.procs[sid] = fakeProc{t0, sid}
	observe(t, tr)
	delete(f.procs, ends)
	f.procs[sid] = fakeProc{t0.Add(20 * time.Second), sid} // an unrelated session's leader
	f.procs[worker] = fakeProc{t0.Add(20 * time.Second), sid}
	f.now = t0.Add(20 * time.Second)
	afterList(tr, 1, func() { delete(f.procs, sid) })
	observe(t, tr)
	f.now = t0.Add(40 * time.Second)
	f.procs[late] = fakeProc{t0.Add(30 * time.Second), sid}
	if got := sweepKilled(t, tr, f); len(got) != 0 {
		t.Errorf("killed %v of an unrelated session", got)
	}
}

// The same when the id is reused between the two looks, whether the first one
// saw the child's session empty or still saw its leader.
func TestTrackerReusedBetweenTheLooks(t *testing.T) {
	const ends, sid, late = 4300, 4242, 6001
	for name, emptied := range map[string]bool{"empty in the first": true, "its leader in the first": false} {
		t.Run(name, func(t *testing.T) {
			t0 := time.Now().Add(-time.Minute)
			f := newFake(t0.Add(2 * time.Second))
			tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
			record(t, dir, ends, t0)
			record(t, dir, sid, t0)
			f.procs[ends] = fakeProc{t0, ends}
			f.procs[sid] = fakeProc{t0, sid}
			observe(t, tr)
			delete(f.procs, ends)
			if emptied {
				delete(f.procs, sid)
			}
			f.now = t0.Add(20 * time.Second)
			afterList(tr, 1, func() { f.procs[sid] = fakeProc{t0.Add(20 * time.Second), sid} })
			observe(t, tr)
			delete(f.procs, sid)
			f.now = t0.Add(40 * time.Second)
			f.procs[late] = fakeProc{t0.Add(30 * time.Second), sid}
			if got := sweepKilled(t, tr, f); len(got) != 0 {
				t.Errorf("killed %v of an unrelated session", got)
			}
		})
	}
}

// Fail closed (K1): a second look that fails is a failed read, and the session
// is still followed.
func TestTrackerSecondLookFails(t *testing.T) {
	const sid, forked = 4242, 5001
	t0 := time.Now().Add(-time.Minute)
	f := newFake(t0.Add(2 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	record(t, dir, sid, t0)
	f.procs[sid] = fakeProc{t0, sid}
	observe(t, tr)
	delete(f.procs, sid)
	afterList(tr, 1, func() { f.listOK = false })
	if _, _, err := tr.observe(t.Context()); err == nil {
		t.Error("observe = nil, want the failed second look")
	}
	f.listOK = true
	f.now = t0.Add(20 * time.Second)
	f.procs[forked] = fakeProc{t0.Add(15 * time.Second), sid}
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{forked}) {
		t.Errorf("killed %v, want %v", got, []int{forked})
	}
}

// A live session recorded twice keeps what it started before the second
// record.
func TestTrackerRecordedTwiceWhileLive(t *testing.T) {
	const sid, first, second = 4242, 5000, 7000
	t0 := time.Now().Add(-2 * time.Minute)
	f := newFake(t0.Add(2 * time.Second))
	tr, dir := fakeTracker(t, t0.Add(-10*time.Second), f)
	record(t, dir, sid, t0)
	f.procs[sid] = fakeProc{t0, sid}
	f.procs[first] = fakeProc{t0.Add(time.Second), sid}
	observe(t, tr)
	record(t, dir, sid, t0.Add(60*time.Second))
	f.procs[second] = fakeProc{t0.Add(61 * time.Second), sid}
	f.now = t0.Add(62 * time.Second)
	observe(t, tr)
	if got := sweepKilled(t, tr, f); !slices.Equal(got, []int{sid, first, second}) {
		t.Errorf("killed %v, want %v", got, []int{sid, first, second})
	}
}

// Processes 0 and 1 are never asked for their session: getsid(0) is the
// caller's own.
func TestTrackerSkipsZeroAndOne(t *testing.T) {
	t0 := time.Now()
	f := newFake(t0)
	tr, _ := fakeTracker(t, t0, f)
	f.procs[0], f.procs[1] = fakeProc{t0, 0}, fakeProc{t0, 1}
	getsid := tr.sys.getsid
	tr.sys.getsid = func(pid int) (int, error) {
		if pid <= 1 {
			t.Errorf("getsid(%d)", pid)
		}
		return getsid(pid)
	}
	observe(t, tr)
}

// Fail closed (K1): a process whose session can't be read, for any reason but
// that it has gone, is a failed read, not an empty session.
func TestTrackerUnreadableSession(t *testing.T) {
	t0 := time.Now()
	f := newFake(t0)
	tr, _ := fakeTracker(t, t0, f)
	f.procs[5000] = fakeProc{t0, 5000}
	tr.sys.getsid = func(int) (int, error) { return 0, syscall.EPERM }
	if _, _, err := tr.observe(t.Context()); err == nil || !errors.Is(err, syscall.EPERM) {
		t.Errorf("observe = %v, want the failed read", err)
	}
}
