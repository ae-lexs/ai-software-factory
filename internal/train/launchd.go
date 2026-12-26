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
type System struct{ Home string }

// Run starts argv in its own process group, so its limit, or the end of ctx,
// stops every child it started too.
func (System) Run(ctx context.Context, dir string, argv, env []string, limit time.Duration, log io.Writer) (string, error) {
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
	cmd.WaitDelay = 30 * time.Second
	var out bytes.Buffer
	both := &locked{w: log}
	cmd.Stdout, cmd.Stderr = io.MultiWriter(&out, both), both
	err := cmd.Run()
	if lctx.Err() != nil && cmd.Process != nil {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		if ctx.Err() == nil {
			return out.String(), fmt.Errorf("%w (%s)", ErrStopped, limit)
		}
	}
	return out.String(), err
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
		go func() { _ = cmd.Wait() }()
	}
}

// Notify shows a desktop notification; the log has the same words.
func (System) Notify(ctx context.Context, text string) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	if len(text) > 200 {
		text = text[:200]
	}
	script := "on run a\ndisplay notification (item 1 of a) with title \"factory train\"\nend run"
	_ = exec.CommandContext(ctx, "/usr/bin/osascript", "-e", script, text).Run() //nolint:gosec // G204: the text is an argument, never script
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
