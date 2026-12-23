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
	"math"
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
const Help = `factory shell-prefix --record DIR [--tmp TMP --denied DENIED] COMMAND (factory#192)

The prefix a run-attempt child's Bash runs every command through
(CLAUDE_CODE_SHELL_PREFIX, which Claude Code also applies to hook commands),
by way of the wrapper run-attempt writes into the attempt's snapshot: Claude
Code runs the prefix as one executable path, so it can't be this command line
itself (factory#210).
It records its own session id as an empty file DIR/<sid>, its time now (an
existing record's time is refreshed), then replaces itself with $SHELL -c COMMAND (/bin/sh when
SHELL is unset), so COMMAND runs as the same process, the session's leader.
run-attempt follows each recorded session while the child runs (one read of
the records and the process list a second) and, at the end, signals a
process of a recorded session only if it started while that session was the
child's: from the record until no process was seen in it, or until its id was
seen reused (on a process that isn't the one that made the record). Two rare
reuses between two reads are taken for the child's: factory run-attempt --help.

--tmp and --denied (factory#146) are for a sandboxed child, whose own temp
folder DENIED (/tmp/claude-<uid>) the sandbox denies. Claude Code points
TMPDIR and TMPPREFIX there and ends each Bash call by writing the current
folder to DENIED/cwd-<id>, so a command that succeeded returned 1. With them,
those two variables and that last write go to TMP, and a failure of that write
is not the command's, so the exit code is the one the command gives in Claude
Code's wrapping outside a sandbox. (That wrapping makes zsh ignore set -e in
the command: join steps with &&.) What the child asked to run is never
changed, only the wrapping, and the sandbox is not widened: TMP is a folder it
already allows. The folder a cd ends in is not carried to the next call, as
before. One wrapping is known: a set-up, "&& eval " and the command as one
shell word, an optional " < /dev/null", and "&& pwd -P >| DENIED/cwd-<id>". Any
other COMMAND that names DENIED is refused, since its exit code could be false,
except a hook's, which runs as it is: one with no eval, when TMPDIR is not in
DENIED.

DIR must be an absolute path to a folder (not a symlink); TMP and DENIED
absolute paths (TMP may be gone: the child may delete it). Exit 2, with COMMAND
not run, on usage, a DIR that is not such a folder, a wrapping it doesn't
know, a SHELL that is not absolute, a record that can't be written,
or an exec that fails. Exit 2 also blocks the tool call when COMMAND is a
PreToolUse hook, so a prefix that can't record fails closed.
`

// Prefix is `factory shell-prefix`; it returns only on a refusal.
func Prefix(args []string, getenv func(string) string, stderr io.Writer) int {
	refuse := func(format string, a ...any) int {
		_, _ = fmt.Fprintf(stderr, "shell-prefix: refused: "+format+"; the command was not run (factory#192)\n", a...)
		return 2
	}
	if len(args) < 3 || args[0] != "--record" {
		return refuse("usage: factory shell-prefix --record DIR [--tmp TMP --denied DENIED] COMMAND")
	}
	temp, rest, err := parseTemp(args[2:])
	if err != nil {
		return refuse("%v", err)
	}
	if len(rest) != 1 {
		return refuse("usage: factory shell-prefix --record DIR [--tmp TMP --denied DENIED] COMMAND")
	}
	env, cmd := os.Environ(), rest[0]
	if temp != nil {
		if env, cmd, err = temp.apply(env, cmd); err != nil {
			return refuse("%v", err)
		}
	}
	if err = Record(args[1]); err != nil {
		return refuse("%v", err)
	}
	sh := getenv("SHELL")
	if sh == "" {
		sh = "/bin/sh"
	}
	if !filepath.IsAbs(sh) {
		return refuse("SHELL %q is not an absolute path", sh)
	}
	err = syscall.Exec(sh, []string{sh, "-c", cmd}, env) //nolint:gosec // G204: the child's own shell, running the child's own command, as Claude Code would
	return refuse("can't exec %s: %v", sh, err)
}

// Record writes the caller's session id as the empty file dir/<sid>, its
// time now; an existing record gets its time refreshed.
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
	// The record's time is this command's (review 1 F4): the tracker opens
	// a new span when a pid comes back to the child, and checks a live
	// leader against its own command's record.
	now := syscall.NsecToTimeval(time.Now().UnixNano())
	terr := syscall.Futimes(int(f.Fd()), []syscall.Timeval{now, now}) //nolint:gosec // G115: a file descriptor fits an int
	if err := errors.Join(terr, f.Close()); err != nil {
		return fmt.Errorf("can't write the record %s: %w", p, err)
	}
	return nil
}

// slack covers ps's whole-second start times.
const slack = 2 * time.Second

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
	return parsePS(out, now)
}

// parsePS reads ps's "pid etime" lines, taken at now. A line it can't read
// refuses the whole list, and the error names the line and why (fail closed,
// K1): one age misread could keep or end the wrong session.
func parsePS(out []byte, now time.Time) ([]proc, error) {
	var ps []proc
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Fields(l)
		if len(f) != 2 {
			return nil, fmt.Errorf("can't read the ps line %q: want a pid and an elapsed time", l)
		}
		pid, perr := strconv.Atoi(f[0])
		if perr != nil || pid < 0 {
			return nil, fmt.Errorf("can't read the ps line %q: pid %q is not a process id", l, f[0])
		}
		el, eerr := parseEtime(f[1])
		if eerr != nil {
			return nil, fmt.Errorf("can't read the ps line %q: %w", l, eerr)
		}
		ps = append(ps, proc{pid, now.Add(-el)})
	}
	sort.Slice(ps, func(i, j int) bool { return ps[i].pid < ps[j].pid })
	return ps, nil
}

// etimeRE is ps's elapsed time: mm:ss, hh:mm:ss or dd-hh:mm:ss, each part
// at most six digits, so its seconds can't overflow an int64. Six digits of
// days can still be more than a time.Duration holds: parseEtime refuses that.
var etimeRE = regexp.MustCompile(`^(?:([0-9]{1,6})-)?(?:([0-9]{1,6}):)?([0-9]{1,6}):([0-9]{2})$`)

// procpsStartedDuringRead is the elapsed time procps-ng 4.0.4 (the go image's
// ps) prints for a process that started after ps took its own time: its age
// comes out negative and is printed as this one value, on amd64 and arm64
// alike (#192: CI run 50523048087; reproduced while forking, 3 of 3000
// listings, always this value). Only this exact value is read; any other day
// count past six digits is still refused.
const procpsStartedDuringRead = "441077234-00:18:40"

// maxAge is the longest time.Duration in whole seconds: 106751-23:47:16.
const maxAge = int64(math.MaxInt64 / time.Second)

// parseEtime reads ps's elapsed time in every form macOS and Linux (procps)
// print:
//   - mm:ss, with no hour field. macOS prints one hour as 60:00 (one process
//     was seen going 59:59, 60:00, 01:00:01, #192), so the minutes are not
//     bounded here; the seconds are;
//   - hh:mm:ss, minutes and seconds 0-59, any hours;
//   - dd-hh:mm:ss, hours 0-23 too.
//
// One more value is read: procpsStartedDuringRead, procps-ng's placeholder for
// a process that started after ps took its time, read as age 0 (it had just
// started, so a sweep sees it as the new process it is).
//
// Anything else is an error that names the raw value: days without an hour
// field, a part out of its range, a sign, a space or any other text; and an age
// past maxAge, which would wrap to a negative one (#209).
func parseEtime(s string) (time.Duration, error) {
	if s == procpsStartedDuringRead {
		return 0, nil
	}
	m := etimeRE.FindStringSubmatch(s)
	if m == nil {
		return 0, fmt.Errorf("elapsed time %q is not mm:ss, hh:mm:ss or dd-hh:mm:ss", s)
	}
	n := func(x string) int {
		v, _ := strconv.Atoi(x) // the pattern admits 1-6 digits; an absent part is "", read as 0
		return v
	}
	hasDays, hasHours := m[1] != "", m[2] != ""
	d, h, mi, sec := n(m[1]), n(m[2]), n(m[3]), n(m[4])
	switch {
	case hasDays && !hasHours:
		return 0, fmt.Errorf("elapsed time %q has days but no hours", s)
	case sec > 59:
		return 0, fmt.Errorf("elapsed time %q: seconds %d are out of range", s, sec)
	case hasHours && mi > 59:
		return 0, fmt.Errorf("elapsed time %q: minutes %d are out of range with an hour field", s, mi)
	case hasDays && h > 23:
		return 0, fmt.Errorf("elapsed time %q: hours %d are out of range with a day field", s, h)
	}
	age := int64(d)*86400 + int64(h)*3600 + int64(mi)*60 + int64(sec)
	if age > maxAge {
		return 0, fmt.Errorf("elapsed time %q is longer than any age that can be read (%d seconds)", s, maxAge)
	}
	return time.Duration(age) * time.Second, nil
}
