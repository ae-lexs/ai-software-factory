// Package procsweep finds and stops the processes a run-attempt child's Bash
// started in sessions of their own (factory#192).
//
// Claude Code starts every Bash command, and every hook command, as the
// leader of a new session (probe of 2026-12-14 on macOS 26: ps stat Ss, pgid
// its own pid, parent the claude process). A process the command backgrounds
// keeps that session and is reparented to PID 1, so it is in neither the
// child's process group nor the child's session, and a group kill misses it.
// Another process's environment can't be read on macOS 26, so a marker
// variable can't find it either. What does work: Claude Code runs each such
// command through CLAUDE_CODE_SHELL_PREFIX, and the prefix process is the new
// session's leader. `factory shell-prefix --record DIR` writes its session id
// as DIR/<sid>, then execs the shell in the same process; Sweep signals every
// process whose session is a recorded one.
package procsweep

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"
)

// Help is the contract of `factory shell-prefix`.
const Help = `factory shell-prefix --record DIR COMMAND (factory#192)

The prefix a run-attempt child's Bash runs every command through
(CLAUDE_CODE_SHELL_PREFIX, which Claude Code also applies to hook commands).
It records its own session id as an empty file DIR/<sid> (an existing record
keeps its time), then replaces itself with $SHELL -c COMMAND (/bin/sh when
SHELL is unset), so COMMAND runs as the same process, the session's leader.
run-attempt's sweep then signals every process in a recorded session.

DIR must be an absolute path to a folder (not a symlink). Exit 2, with
COMMAND not run, on usage (exactly --record DIR COMMAND), a DIR that is not
such a folder, a SHELL that is not absolute, a record that can't be written,
or an exec that fails. Exit 2 also blocks the tool call when COMMAND is a
PreToolUse hook, so a prefix that can't record fails closed.
`

// Prefix is `factory shell-prefix`; it returns only on a refusal.
func Prefix(args []string, getenv func(string) string, stderr io.Writer) int {
	refuse := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(stderr, "shell-prefix: refused: "+format+"; the command was not run (factory#192)\n", a...)
		return 2
	}
	if len(args) != 3 || args[0] != "--record" {
		return refuse("usage: factory shell-prefix --record DIR COMMAND")
	}
	if err := Record(args[1]); err != nil {
		return refuse("%v", err)
	}
	sh := getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	if !filepath.IsAbs(sh) {
		return refuse("SHELL %q is not an absolute path", sh)
	}
	err := syscall.Exec(sh, []string{sh, "-c", args[2]}, os.Environ()) //nolint:gosec // G204: the child's own shell, running the child's own command, as Claude Code would
	return refuse("can't exec %s: %v", sh, err)
}

// Record writes the caller's session id as the empty file dir/<sid>. An
// existing record is kept as it is, with its time.
func Record(dir string) error {
	if dir == "" || !filepath.IsAbs(dir) {
		return fmt.Errorf("the record folder %q is not an absolute path", dir)
	}
	fi, err := os.Lstat(dir) //nolint:gosec // G703: the record folder run-attempt made, named in the prefix it set; only its own kind is accepted below
	if err != nil {
		return fmt.Errorf("the record folder: %w", err)
	}
	if !fi.IsDir() {
		return fmt.Errorf("the record folder %s is not a folder", dir)
	}
	sid, err := getsid(0)
	if err != nil {
		return fmt.Errorf("can't read this process's session: %w", err)
	}
	if sid <= 1 {
		return fmt.Errorf("this process's session id is %d", sid)
	}
	p := filepath.Join(dir, strconv.Itoa(sid))
	f, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|syscall.O_NOFOLLOW, 0o600) //nolint:gosec // G304: the record, in the folder run-attempt made
	if err != nil {
		return fmt.Errorf("can't write the record %s: %w", p, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("can't write the record %s: %w", p, err)
	}
	return nil
}

// slack covers ps's whole-second start times.
const slack = 2 * time.Second

// Sweep sends sig to every process whose session is recorded in dir and that
// started at or after launched (less slack). It never signals its own pid,
// its own session, or a session whose live leader started after its record
// (the session id is a pid, reused). A record whose name is not a session id
// above 1, that is not a regular file or that is older than the launch is an
// error, and skipped. With SIGKILL it repeats the pass, up to three times,
// while a pass finds a process it hasn't signalled, so a fork during the
// sweep is caught. It returns how many processes it signalled; every record
// it could read is swept even when it returns an error.
//
// ctx bounds the ps calls; pass one that a cancel doesn't end
// (context.WithoutCancel), since a cancel is when the sweep is needed.
func Sweep(ctx context.Context, dir string, launched time.Time, sig syscall.Signal) (int, error) {
	recs, errs := records(dir, launched)
	if len(recs) == 0 {
		return 0, errors.Join(errs...)
	}
	me := os.Getpid()
	own, err := getsid(0)
	if err != nil {
		return 0, errors.Join(append(errs, fmt.Errorf("can't read the sweep's own session: %w", err))...)
	}
	delete(recs, own)
	done := map[int]bool{}
	passes := 1
	if sig == syscall.SIGKILL {
		passes = 3
	}
	for range passes {
		ps, err := list(ctx)
		if err != nil {
			return len(done), errors.Join(append(errs, err)...)
		}
		reused(recs, ps)
		found := false
		for _, p := range ps {
			if p.pid == me || p.pid <= 1 || done[p.pid] || p.start.Before(launched.Add(-slack)) {
				continue
			}
			sid, err := getsid(p.pid)
			if err != nil || sid == own {
				continue // gone since the list, or not ours to read
			}
			if _, ok := recs[sid]; !ok {
				continue
			}
			done[p.pid], found = true, true
			if err := syscall.Kill(p.pid, sig); err != nil && !errors.Is(err, syscall.ESRCH) {
				errs = append(errs, fmt.Errorf("can't signal process %d of session %d: %w", p.pid, sid, err))
			}
		}
		if !found {
			break
		}
	}
	return len(done), errors.Join(errs...)
}

var sidRE = regexp.MustCompile(`^[1-9][0-9]{0,9}$`)

// records reads dir: each valid record's session id and time.
func records(dir string, launched time.Time) (map[int]time.Time, []error) {
	fi, err := os.Lstat(dir)
	if err != nil {
		return nil, []error{fmt.Errorf("the record folder: %w", err)}
	}
	if !fi.IsDir() {
		return nil, []error{fmt.Errorf("the record folder %s is not a folder", dir)}
	}
	es, err := os.ReadDir(dir)
	if err != nil {
		return nil, []error{fmt.Errorf("the record folder: %w", err)}
	}
	recs := map[int]time.Time{}
	var errs []error
	for _, e := range es {
		n := e.Name()
		sid, aerr := strconv.Atoi(n)
		if !sidRE.MatchString(n) || aerr != nil || sid <= 1 {
			errs = append(errs, fmt.Errorf("the record %q in %s is not a session id above 1", n, dir))
			continue
		}
		info, ierr := e.Info()
		if ierr != nil || !info.Mode().IsRegular() {
			errs = append(errs, fmt.Errorf("the record %q in %s is not a regular file", n, dir))
			continue
		}
		if info.ModTime().Before(launched.Add(-slack)) {
			errs = append(errs, fmt.Errorf("the record %q in %s is older than the launch", n, dir))
			continue
		}
		recs[sid] = info.ModTime()
	}
	return recs, errs
}

// reused drops each recorded session whose leader is alive and started after
// its record: the pid was reused, and that session is not the child's.
func reused(recs map[int]time.Time, ps []proc) {
	for _, p := range ps {
		if t, ok := recs[p.pid]; ok && p.start.After(t.Add(slack)) {
			delete(recs, p.pid)
		}
	}
}

type proc struct {
	pid   int
	start time.Time
}

// list is every process, with its start time from ps's elapsed time: the
// same ps columns on macOS and Linux, so the Linux CI tests the code macOS
// runs.
func list(ctx context.Context) ([]proc, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "ps", "-A", "-o", "pid=", "-o", "etime=")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, err := cmd.Output()
	now := time.Now()
	if err != nil {
		return nil, fmt.Errorf("can't list the processes (ps): %w", err)
	}
	var ps []proc
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			return nil, fmt.Errorf("can't read the ps line %q", l)
		}
		pid, perr := strconv.Atoi(f[0])
		el, eerr := parseEtime(f[1])
		if perr != nil || pid < 0 || eerr != nil {
			return nil, fmt.Errorf("can't read the ps line %q", l)
		}
		ps = append(ps, proc{pid, now.Add(-el)})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].pid < ps[j].pid })
	return ps, nil
}

var etimeRE = regexp.MustCompile(`^(?:(?:([0-9]+)-)?([0-9]{1,2}):)?([0-9]{1,2}):([0-9]{2})$`)

// parseEtime reads ps's etime, [[dd-]hh:]mm:ss.
func parseEtime(s string) (time.Duration, error) {
	m := etimeRE.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("etime %q is not [[dd-]hh:]mm:ss", s)
	}
	n := func(x string) int {
		if x == "" {
			return 0
		}
		v, _ := strconv.Atoi(x)
		return v
	}
	if strings.Contains(s, "-") && strings.Count(s, ":") != 2 {
		return 0, fmt.Errorf("etime %q: days without hours", s)
	}
	d, h, mi, sec := n(m[1]), n(m[2]), n(m[3]), n(m[4])
	if h > 23 && m[1] != "" || mi > 59 || sec > 59 {
		return 0, fmt.Errorf("etime %q is out of range", s)
	}
	return time.Duration(d)*24*time.Hour + time.Duration(h)*time.Hour + time.Duration(mi)*time.Minute + time.Duration(sec)*time.Second, nil
}
