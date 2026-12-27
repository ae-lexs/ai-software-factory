package train

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

// System is the real Runner and Scheduler.
type System struct {
	Home string
	// Grace is what a command gets between being told to stop and being killed:
	// two minutes when zero, so a deploy tool can finish its state file.
	Grace time.Duration
}

func (s System) grace() time.Duration {
	if s.Grace > 0 {
		return s.Grace
	}
	return 2 * time.Minute
}

// Run starts argv in its own process group, so its limit, or the end of ctx,
// stops every child it started too. The group holds a lock on the file hold,
// which has its id, so Stop can find it when this process is gone.
func (s System) Run(ctx context.Context, dir string, argv, env []string, limit time.Duration, log io.Writer, hold string) (string, error) {
	if _, err := s.Stop(ctx, hold); err != nil {
		return "", err
	}
	h, err := os.OpenFile(hold, os.O_CREATE|os.O_TRUNC|os.O_RDWR, 0o600) //nolint:gosec // G304: this environment's own folder
	if err != nil {
		return "", err
	}
	defer func() { _ = h.Close() }()
	if err = syscall.Flock(int(h.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		return "", fmt.Errorf("%s: %w", hold, err)
	}
	lctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	name := argv[0]
	if strings.Contains(name, "/") && !filepath.IsAbs(name) {
		name = filepath.Join(dir, name)
	}
	cmd := exec.CommandContext(lctx, name, argv[1:]...) //nolint:gosec // G204: the repo's own command from deploys.yaml, arguments as words
	cmd.Dir, cmd.Env = dir, env
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGTERM) }
	cmd.WaitDelay = s.grace()
	cmd.ExtraFiles = []*os.File{h}
	var out bytes.Buffer
	both := &locked{w: log}
	cmd.Stdout, cmd.Stderr = io.MultiWriter(&out, both), both
	if err = cmd.Start(); err != nil {
		return "", err
	}
	_, werr := h.WriteString(strconv.Itoa(cmd.Process.Pid))
	err = cmd.Wait()
	if errors.Is(err, exec.ErrWaitDelay) && lctx.Err() == nil {
		err = nil // it passed, and left a child behind that holds its output
	}
	if lctx.Err() != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if ctx.Err() == nil {
			return out.String(), fmt.Errorf("%w (%s)", ErrStopped, limit)
		}
	}
	return out.String(), errors.Join(err, werr)
}

// Stop ends the command that holds the file hold, if one still does: its
// process group is told to stop, and killed when it doesn't in time.
func (s System) Stop(ctx context.Context, hold string) (bool, error) {
	f, err := os.Open(hold) //nolint:gosec // G304: this environment's own folder
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) == nil {
		return false, nil // nobody is left
	}
	b, err := io.ReadAll(f)
	if err != nil {
		return false, err
	}
	group, err := strconv.Atoi(string(b))
	if err != nil || group < 2 {
		return false, fmt.Errorf("%w: a command is still running and its id isn't on record; find it with `lsof %s` and stop it", ErrRefused, hold)
	}
	// A killed process that nobody has collected still has its group, and no lock.
	alive := func() bool {
		return !errors.Is(syscall.Kill(-group, 0), syscall.ESRCH) && syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil
	}
	if !alive() { // a child in a group of its own has the file; it is no deploy
		return false, os.Remove(hold)
	}
	for _, step := range []struct {
		sig  syscall.Signal
		wait time.Duration
	}{{syscall.SIGTERM, s.grace()}, {syscall.SIGKILL, 10 * time.Second}} {
		_ = syscall.Kill(-group, step.sig)
		end := time.After(step.wait)
		tick := time.NewTicker(50 * time.Millisecond)
		for waiting := true; waiting; {
			select {
			case <-tick.C:
				waiting = alive()
			case <-end:
				waiting = false
			case <-ctx.Done():
				tick.Stop()
				return false, ctx.Err()
			}
		}
		tick.Stop()
		if !alive() {
			return true, os.Remove(hold)
		}
	}
	return false, fmt.Errorf("%w: process group %d is still running and can't be stopped", ErrRefused, group)
}

// locked lets a command's two streams, each copied by its own goroutine, share
// one log.
type locked struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *locked) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

func (s System) plist(label string) string {
	return filepath.Join(s.Home, "Library", "LaunchAgents", label+".plist")
}

func domain() string { return "gui/" + strconv.Itoa(os.Getuid()) }

func launchctl(ctx context.Context, args ...string) error {
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	out, err := exec.CommandContext(ctx, "/bin/launchctl", args...).CombinedOutput() //nolint:gosec // G204: launchctl, arguments as words
	if err != nil {
		return fmt.Errorf("launchctl %s: %w: %s", args[0], err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Arm writes the job's property list and loads it.
func (s System) Arm(ctx context.Context, j Job) error {
	p := s.plist(j.Label)
	if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
		return err
	}
	if err := os.WriteFile(p, []byte(Plist(j)), 0o600); err != nil {
		return err
	}
	if s.Armed(ctx, j.Label) {
		if err := launchctl(ctx, "bootout", domain()+"/"+j.Label); err != nil {
			return err
		}
	}
	return launchctl(ctx, "bootstrap", domain(), p)
}

// Armed asks launchd itself, not the file.
func (System) Armed(ctx context.Context, label string) bool {
	return launchctl(ctx, "print", domain()+"/"+label) == nil
}

// Loaded reads the file Arm wrote. launchctl can print a loaded job, in a form
// that Apple says is no interface.
func (s System) Loaded(ctx context.Context, label string) (Job, bool, error) {
	p := s.plist(label)
	b, err := os.ReadFile(p) //nolint:gosec // G304: the job's own file
	if errors.Is(err, os.ErrNotExist) {
		if s.Armed(ctx, label) {
			return Job{}, false, fmt.Errorf("the job %s is loaded and its file is gone: %w", label, err)
		}
		return Job{}, false, nil
	}
	if err != nil {
		return Job{}, false, err
	}
	j, err := readPlist(b)
	if err != nil {
		return Job{}, false, fmt.Errorf("%s: %w", p, err)
	}
	return j, true, nil
}

// readPlist reads back the words and the environment that Plist wrote.
func readPlist(b []byte) (Job, error) {
	j := Job{Env: map[string]string{}}
	d := xml.NewDecoder(bytes.NewReader(b))
	section, name := "", ""
	for {
		t, err := d.Token()
		if errors.Is(err, io.EOF) {
			if j.Label == "" || len(j.Argv) == 0 {
				return Job{}, errHalf
			}
			return j, nil
		}
		if err != nil {
			return Job{}, err
		}
		s, ok := t.(xml.StartElement)
		if !ok || s.Name.Local != "key" && s.Name.Local != "string" {
			continue
		}
		var text string
		if err = d.DecodeElement(&text, &s); err != nil {
			return Job{}, err
		}
		switch {
		case s.Name.Local == "key" && slices.Contains([]string{"Label", "ProgramArguments", "EnvironmentVariables", "StartCalendarInterval"}, text):
			section = text
		case s.Name.Local == "key":
			name = text
		case section == "Label":
			j.Label = text
		case section == "ProgramArguments":
			j.Argv = append(j.Argv, text)
		case section == "EnvironmentVariables":
			j.Env[name] = text
		}
	}
}

// Disarm removes the file first, so the job can't come back at the next login
// when unloading it ends this process. Unloading its own job sends this process
// a signal, which must not cut launchctl short or read as a failure.
func (s System) Disarm(ctx context.Context, label string) error {
	ctx = context.WithoutCancel(ctx)
	if err := os.Remove(s.plist(label)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if !s.Armed(ctx, label) {
		return nil
	}
	if err := launchctl(ctx, "bootout", domain()+"/"+label); err != nil && s.Armed(ctx, label) {
		return err
	}
	return nil
}

// Awake holds the Mac awake for this process's life: a deploy or a teardown
// takes about fifteen minutes, and a background wake lasts under one. -s works on
// mains power only. When it can't, the work goes on: the clock, not this, is
// what the teardown depends on.
func (System) Awake(ctx context.Context) {
	cmd := exec.CommandContext(ctx, "/usr/bin/caffeinate", "-i", "-s", "-w", strconv.Itoa(os.Getpid())) //nolint:gosec // G204: this process's own id
	if cmd.Start() == nil {
		go func() { _ = cmd.Wait() }() // go-skill: G-CONC-1: caffeinate ends when this process does, and nothing waits for it
	}
}

// Notify shows a desktop notification.
func (System) Notify(ctx context.Context, text string) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if len(text) > 200 {
		text = text[:200]
	}
	script := "on run a\ndisplay notification (item 1 of a) with title \"factory train\"\nend run"
	return exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, text).Run() //nolint:gosec // G204: the text is an argument, never script
}

// Plist is the job as launchd reads it. A calendar job, not an interval one:
// launchd runs a calendar job missed in sleep at the next wake.
func Plist(j Job) string {
	esc := func(s string) string {
		var b strings.Builder
		_ = xml.EscapeText(&b, []byte(s))
		return b.String()
	}
	var b strings.Builder
	b.WriteString(xml.Header + `<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">` + "\n<plist version=\"1.0\">\n<dict>\n")
	fmt.Fprintf(&b, "  <key>Label</key><string>%s</string>\n  <key>ProgramArguments</key>\n  <array>\n", esc(j.Label))
	for _, a := range j.Argv {
		fmt.Fprintf(&b, "    <string>%s</string>\n", esc(a))
	}
	b.WriteString("  </array>\n  <key>EnvironmentVariables</key>\n  <dict>\n")
	var names []string
	for n := range j.Env {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		fmt.Fprintf(&b, "    <key>%s</key><string>%s</string>\n", esc(n), esc(j.Env[n]))
	}
	b.WriteString("  </dict>\n  <key>StartCalendarInterval</key>\n  <array>\n")
	for m := 0; m < 60; m += 5 {
		fmt.Fprintf(&b, "    <dict><key>Minute</key><integer>%d</integer></dict>\n", m)
	}
	fmt.Fprintf(&b, "  </array>\n  <key>StandardOutPath</key><string>%s</string>\n  <key>StandardErrorPath</key><string>%s</string>\n</dict>\n</plist>\n", esc(j.Log), esc(j.Log))
	return b.String()
}
