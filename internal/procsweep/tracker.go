package procsweep

import (
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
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
}

func realSys() sys {
	return sys{list: list, getsid: getsid, kill: syscall.Kill}
}

// span is a stretch of time in which a recorded session id was the child's
// session: from its record's time until the id was recorded again, or seen
// reused; until is zero while it is open. A process is the child's only if it
// started inside a span.
type span struct{ from, until time.Time }

type track struct {
	rec        time.Time // the record's time the last span opened at
	leaderGone bool      // a look at the processes didn't have the recorder
	spans      []span    // none once the session was seen empty
}

// open reports whether the session still goes on.
func (tr *track) open() bool {
	return len(tr.spans) > 0 && tr.spans[len(tr.spans)-1].until.IsZero()
}

// Tracker follows the sessions the child's Bash records in dir over the
// whole attempt (#192 review 1 F1). A session goes on after its leader exits,
// while any process is left in it (#209). A session id is a pid, and the
// kernel gives a pid out only when no process has it and no session has it as
// its id. So once a session is seen empty, nothing of the child's is left in
// it, and whatever has that id later is another's: its spans are dropped. When
// its pid is seen on a process that isn't the recorder, the session ended
// before that process started: the span ends slack before the start ps gives,
// which is at most a second late (#236 review 2). Watch reads the records and
// the processes every interval; Sweep signals a process only when its start
// falls inside a span of its session.
//
// Two cases are taken for the child's and aren't. In both, a session empties
// and its id goes to an unrelated session before the next read, and nothing
// listed tells the two apart. Alexis accepted both:
//   - the new leader has exited by that read, as if a job had replaced all its
//     processes (https://github.com/ae-lexs/ai-software-factory/issues/209#issuecomment-7998321871);
//   - the recorder wasn't seen gone, and the new leader started within
//     leaderSlack of the record
//     (https://github.com/ae-lexs/ai-software-factory/issues/209#issuecomment-7999293868).
type Tracker struct {
	dir      string
	launched time.Time
	sys      sys
	reading  sync.Mutex // one observe at a time: the order of the looks counts
	mu       sync.Mutex
	stopRead func() // cancels Watch's read under way
	sweeping int    // sweeps under way: Watch starts no read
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
// read under way when ctx ends or a sweep starts is dropped, not counted.
func (t *Tracker) Watch(ctx context.Context, every time.Duration) {
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		t.read(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
		}
	}
}

// read is one read of Watch's. A sweep cancels it, so a slow ps here can't
// hold the sweep up; the sweep reads for itself.
func (t *Tracker) read(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	t.mu.Lock()
	if t.sweeping > 0 {
		t.mu.Unlock()
		return
	}
	t.stopRead = cancel
	t.mu.Unlock()
	_, _, err := t.observe(ctx)
	if ctx.Err() != nil {
		return // stopped: a read the stop cut short is not a failed read
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.reads++
	if err != nil {
		t.failed++
		if t.firstErr == nil {
			t.firstErr = err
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

// observe reads the records, then the processes (a record is written by its
// leader, so a session no process is in had ended by then), and updates the
// sessions. It returns the processes and the records' own errors; err is a
// failed list, or a session that can't be read.
func (t *Tracker) observe(ctx context.Context) (ps []proc, recErrs []error, err error) {
	t.reading.Lock()
	defer t.reading.Unlock()
	recs, recErrs := records(t.dir, t.launched)
	first, err := t.look(ctx)
	if err != nil {
		return nil, recErrs, err
	}
	looks := []look{first}
	if t.ending(recs, first) {
		// A process that forked and exited between the list and the read of
		// its session is in neither, and what it forked isn't listed yet: a
		// second look finds that one, so only a session empty twice ends.
		second, err := t.look(ctx)
		if err != nil {
			return nil, recErrs, err
		}
		looks = append(looks, second)
	}
	t.mu.Lock()
	defer t.mu.Unlock()
	t.update(recs, looks)
	return looks[len(looks)-1].ps, recErrs, nil
}

// look is the processes at one time: the list, each one's start by pid, and
// the sessions that have a process.
type look struct {
	ps    []proc
	start map[int]time.Time
	live  map[int]bool
}

func (t *Tracker) look(ctx context.Context) (look, error) {
	ps, err := t.sys.list(ctx)
	if err != nil {
		return look{}, err
	}
	l := look{ps: ps, start: make(map[int]time.Time, len(ps)), live: map[int]bool{}}
	for _, p := range ps {
		l.start[p.pid] = p.start
		if p.pid <= 1 {
			continue // 0 would read as the caller's own session; neither is a child's
		}
		switch sid, err := t.sys.getsid(p.pid); {
		case err == nil:
			l.live[sid] = true
		case !errors.Is(err, syscall.ESRCH): // ESRCH: gone since the list
			return look{}, fmt.Errorf("can't read the session of process %d: %w", p.pid, err)
		}
	}
	return l, nil
}

// ending reports whether a recorded session is about to be read as empty: it
// is open, or its record is new, and no process is in it.
func (t *Tracker) ending(recs map[int]time.Time, l look) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	for sid, mt := range recs {
		tr := t.sess[sid]
		if !l.live[sid] && (tr == nil || !mt.Equal(tr.rec) || tr.open()) {
			return true
		}
	}
	return false
}

// update opens, keeps or ends each recorded session by the looks, in their
// order. The caller holds mu.
func (t *Tracker) update(recs map[int]time.Time, looks []look) {
	for sid, mt := range recs {
		tr := t.sess[sid]
		if tr == nil {
			tr = &track{}
			t.sess[sid] = tr
		}
		if !mt.Equal(tr.rec) {
			// A new record, or the child's own command recorded this id
			// again: a new span. An open one ends there.
			if tr.open() {
				tr.spans[len(tr.spans)-1].until = mt
			}
			tr.rec, tr.leaderGone = mt, false
			tr.spans = append(tr.spans, span{from: mt})
		}
		if !tr.open() {
			continue
		}
		if st, ok := tr.reused(sid, looks); ok {
			tr.spans[len(tr.spans)-1].until = st.Add(-slack)
		} else if !slices.ContainsFunc(looks, func(l look) bool { return l.live[sid] }) {
			tr.spans = nil
		}
	}
}

// reused is the start of a process that has the session's pid and isn't its
// recorder: the recorder was already gone, or this one started too long after
// the record.
func (tr *track) reused(sid int, looks []look) (time.Time, bool) {
	for _, l := range looks {
		st, alive := l.start[sid]
		if alive && (tr.leaderGone || st.After(tr.rec.Add(leaderSlack))) {
			return st, true
		}
		tr.leaderGone = !alive
	}
	return time.Time{}, false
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
	t.mu.Lock()
	t.sweeping++
	if t.stopRead != nil {
		t.stopRead()
	}
	t.mu.Unlock()
	defer func() {
		t.mu.Lock()
		t.sweeping--
		t.mu.Unlock()
	}()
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
