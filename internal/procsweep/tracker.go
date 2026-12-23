package procsweep

import (
	"context"
	"errors"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"
)

// leaderSlack is how much later than its record a live leader may have
// started and still be the recorder: ps's whole-second start times, plus a
// ps read that ends late on a loaded machine (review 1 F4). A pid can't be
// reused within it: that takes a full wrap of the pid space.
const leaderSlack = 5 * time.Second

// sys is what a Tracker reads and signals; the tests replace it.
type sys struct {
	list   func(context.Context) ([]proc, error)
	getsid func(int) (int, error)
	kill   func(int, syscall.Signal) error
	now    func() time.Time
}

func realSys() sys {
	return sys{list: list, getsid: getsid, kill: syscall.Kill, now: time.Now}
}

// span is a stretch of time in which a recorded session id was the child's
// session: from its record's time until the tracker saw no process in that
// session, or saw a live leader with that pid that started after the record
// (the pid reused). A session whose leader has exited goes on while a process
// is in it: a job left in the background can still fork (#209), and neither
// Linux nor macOS gives a new process the id of a session that has a member,
// so the id can't have come back. until is zero while the span is open.
type span struct{ from, until time.Time }

type track struct {
	rec   time.Time // the record's time the last span opened at
	spans []span
}

// Tracker follows the sessions the child's Bash records in dir over the
// whole attempt (review 1 F1). A session id is a pid, so once a session's
// last process has exited its id can come back as an unrelated session: one
// read at the end can't tell that session's processes from the child's. Watch
// reads the records and the process list every interval and closes a
// session's span when it sees the session empty or its id reused; Sweep
// signals a process only when its start time falls inside a span of its
// session.
//
// One case is taken for the child's and isn't: a session that empties and
// whose id goes, before the next read, to an unrelated session whose own
// leader has exited by then. Nothing listed tells it from a job that replaced
// all its processes in that time. Alexis accepted it
// (https://github.com/ae-lexs/ai-software-factory/issues/209#issuecomment-7998321871).
type Tracker struct {
	dir      string
	launched time.Time
	sys      sys
	mu       sync.Mutex
	sess     map[int]*track
	reads    int
	failed   int
	firstErr error
}

// NewTracker follows the sessions recorded in dir, for an attempt launched
// at launched.
func NewTracker(dir string, launched time.Time) *Tracker {
	return &Tracker{dir: dir, launched: launched, sys: realSys(), sess: map[int]*track{}}
}

// Watch reads the records and the process list every interval until ctx
// ends. A read that fails is counted and its first error kept (WatchErr); a
// read under way when ctx ends is dropped, not counted.
func (t *Tracker) Watch(ctx context.Context, every time.Duration) {
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		_, _, err := t.observe(ctx)
		if ctx.Err() != nil {
			return // stopped: a read the stop cut short is not a failed read
		}
		t.mu.Lock()
		t.reads++
		if err != nil {
			t.failed++
			if t.firstErr == nil {
				t.firstErr = err
			}
		}
		t.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
		}
	}
}

// WatchErr is nil when every read Watch made succeeded.
func (t *Tracker) WatchErr() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.failed == 0 {
		return nil
	}
	return fmt.Errorf("%d of %d reads of the child's sessions failed while it ran, so a pid reused in that time could be read as the child's; the first: %w", t.failed, t.reads, t.firstErr)
}

// Reads is how many reads Watch has counted.
func (t *Tracker) Reads() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.reads
}

// Seen is how many recorded sessions the tracker has followed.
func (t *Tracker) Seen() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.sess)
}

// observe reads the records, then the process list (a record is written by
// its leader, so a session the list doesn't hold had ended by then), and
// updates the spans. It returns the list and the records' own errors; err
// is a failed list, or a session that can't be read.
func (t *Tracker) observe(ctx context.Context) (ps []proc, recErrs []error, err error) {
	recs, recErrs := records(t.dir, t.launched)
	ps, live, now, err := t.look(ctx)
	if err != nil {
		return nil, recErrs, err
	}
	start := starts(nil, ps)
	if t.ending(recs, live) {
		// A process that forked and exited between the list and the read of
		// its session is in neither, and what it forked isn't listed yet: a
		// second look finds that one, so only a session empty twice ends. What
		// the first look saw still counts: a session it saw live, and a leader
		// it saw reused (review 1 F1 of #236).
		ps2, live2, _, err := t.look(ctx)
		if err != nil {
			return nil, recErrs, err
		}
		ps, start = ps2, starts(start, ps2)
		for sid := range live2 {
			live[sid] = true
		}
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.update(recs, start, live, now)
	return ps, recErrs, nil
}

// starts adds each process's start time to have; of a pid seen in both looks,
// the later one, which is the reused one's.
func starts(have map[int]time.Time, ps []proc) map[int]time.Time {
	if have == nil {
		have = make(map[int]time.Time, len(ps))
	}
	for _, p := range ps {
		if st, ok := have[p.pid]; !ok || p.start.After(st) {
			have[p.pid] = p.start
		}
	}
	return have
}

// look lists the processes and the sessions they are in, and gives the time
// the list was taken.
func (t *Tracker) look(ctx context.Context) ([]proc, map[int]bool, time.Time, error) {
	ps, err := t.sys.list(ctx)
	if err != nil {
		return nil, nil, time.Time{}, err
	}
	now := t.sys.now()
	live := map[int]bool{}
	for _, p := range ps {
		if p.pid <= 1 {
			continue // 0 would read as the caller's own session; neither is a child's
		}
		switch sid, err := t.sys.getsid(p.pid); {
		case err == nil:
			live[sid] = true
		case !errors.Is(err, syscall.ESRCH): // ESRCH: gone since the list
			return nil, nil, time.Time{}, fmt.Errorf("can't read the session of process %d: %w", p.pid, err)
		}
	}
	return ps, live, now, nil
}

// ending reports whether a recorded session is about to be read as ended: its
// span is open, or its record is new, and no process is in it.
func (t *Tracker) ending(recs map[int]time.Time, live map[int]bool) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for sid, mt := range recs {
		tr := t.sess[sid]
		if !live[sid] && (tr == nil || !mt.Equal(tr.rec) || tr.spans[len(tr.spans)-1].until.IsZero()) {
			return true
		}
	}
	return false
}

// update opens, keeps or ends each session's span. The caller holds mu.
func (t *Tracker) update(recs, start map[int]time.Time, live map[int]bool, now time.Time) {
	for sid, mt := range recs {
		tr := t.sess[sid]
		if tr == nil {
			tr = &track{}
			t.sess[sid] = tr
		}
		if !mt.Equal(tr.rec) {
			// A new record, or the child's own command recorded this id
			// again (the pid came back to the child): a new span. An open
			// span ends there, since its session ended before the pid came back.
			if n := len(tr.spans); n > 0 && tr.spans[n-1].until.IsZero() {
				tr.spans[n-1].until = mt
			}
			tr.rec = mt
			tr.spans = append(tr.spans, span{from: mt})
		}
		s := &tr.spans[len(tr.spans)-1]
		if !s.until.IsZero() {
			continue
		}
		switch st, alive := start[sid]; {
		case alive && st.After(s.from.Add(leaderSlack)):
			// The pid was reused: the child's processes started before it.
			s.until = st
		case !live[sid]:
			// The session's last process exited at or before now; a process ps
			// dates up to slack later started before it did.
			s.until = now.Add(slack)
		}
	}
}

// inSpan reports whether a process of session sid that started at start
// started while sid was the child's session.
func (t *Tracker) inSpan(sid int, start time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	tr := t.sess[sid]
	if tr == nil {
		return false
	}
	for _, s := range tr.spans {
		if !start.Before(s.from.Add(-slack)) && (s.until.IsZero() || start.Before(s.until)) {
			return true
		}
	}
	return false
}

// Sweep sends sig to every process whose session is recorded in the
// tracker's folder and that started inside one of that session's spans, and
// at or after the launch (less slack). It never signals its own pid or its
// own session. A record whose name is not a session id above 1, that is not
// a regular file or that is older than the launch is an error, and skipped.
// With SIGKILL it repeats the pass, up to three times, while a pass finds a
// process it hasn't signalled, so a fork during the sweep is caught. It
// returns how many processes it signalled; every record it could read is
// swept even when it returns an error.
//
// ctx bounds the ps calls; pass one that a cancel doesn't end
// (context.WithoutCancel), since a cancel is when the sweep is needed.
func (t *Tracker) Sweep(ctx context.Context, sig syscall.Signal) (int, error) {
	me := os.Getpid()
	own, err := t.sys.getsid(0)
	if err != nil {
		return 0, fmt.Errorf("can't read the sweep's own session: %w", err)
	}
	var errs []error
	done := map[int]bool{}
	passes := 1
	if sig == syscall.SIGKILL {
		passes = 3
	}
	for i := range passes {
		ps, recErrs, err := t.observe(ctx)
		if i == 0 {
			errs = append(errs, recErrs...)
		}
		if err != nil {
			return len(done), errors.Join(append(errs, err)...)
		}
		found := false
		for _, p := range ps {
			if p.pid == me || p.pid <= 1 || done[p.pid] || p.start.Before(t.launched.Add(-slack)) {
				continue
			}
			sid, err := t.sys.getsid(p.pid)
			if err != nil || sid == own || !t.inSpan(sid, p.start) {
				continue // gone since the list, not ours to read, or not the child's
			}
			done[p.pid], found = true, true
			if err := t.sys.kill(p.pid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
				errs = append(errs, fmt.Errorf("can't signal process %d of session %d: %w", p.pid, sid, err))
			}
		}
		if !found {
			break
		}
	}
	return len(done), errors.Join(errs...)
}
