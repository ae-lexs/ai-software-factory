package main

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// TestMain runs main itself when a test starts this binary as the factory
// (FACTORY_MAIN_UNDER_TEST), so a test can check what main does before run.
func TestMain(m *testing.M) {
	if os.Getenv("FACTORY_MAIN_UNDER_TEST") == "1" {
		main()
	}
	os.Exit(m.Run())
}

// #192 review 1 F5: the prefix runs before every Bash and hook command of a
// child, and execs the shell; a signal it inherited as ignored stays ignored
// in the command, since main dispatches shell-prefix before it installs its
// signal handling (a handled signal is reset to its default at exec).
func TestShellPrefixKeepsIgnoredSignals(t *testing.T) {
	signal.Ignore(syscall.SIGINT)
	t.Cleanup(func() { signal.Reset(syscall.SIGINT) })
	cmd := exec.CommandContext(context.Background(), os.Args[0], "shell-prefix", "--record", t.TempDir(), "kill -INT $$; echo survived") //nolint:gosec // G204: the test binary as the factory
	cmd.Env = append(os.Environ(), "FACTORY_MAIN_UNDER_TEST=1", "SHELL=/bin/sh")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, err := cmd.Output()
	if string(out) != "survived\n" {
		t.Errorf("the command's ignored SIGINT was reset: output %q, %v", out, err)
	}
}

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

func TestRunPinCheck(t *testing.T) {
	clone := t.TempDir()
	if err := os.WriteFile(filepath.Join(clone, "factory.yaml"), []byte("tooling:\n  factory:\n    version: 0.9.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	none := filepath.Join(t.TempDir(), "none")
	old := version
	t.Cleanup(func() { version = old })
	cases := []struct {
		name, own string
		env       mapEnv
		args      []string
		code      int
		err       string
	}{
		{name: "pin matches: a missing config is still 2", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone, "FACTORY_CONFIG": none}, args: []string{"config", "env"}, code: 2, err: "no local config"},
		{name: "pin differs: 3 before the config is read, naming both", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone, "FACTORY_CONFIG": none}, args: []string{"config", "env"}, code: 3, err: "pins factory 0.9.0 (tooling.factory.version), this binary is 0.8.0"},
		{name: "pin unreadable: 3, naming the binary's version", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": t.TempDir(), "FACTORY_CONFIG": none}, args: []string{"config", "env"}, code: 3, err: "this binary is 0.9.0"},
		{name: "no FACTORY_CLONE: no pin check", own: "dev", env: mapEnv{"FACTORY_CONFIG": none}, args: []string{"config", "env"}, code: 2, err: "no local config"},
		{name: "config --help needs no pin", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"config", "--help"}, code: 0},
		{name: "version needs no pin", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"version"}, code: 0},
		{name: "pin prints the version", own: "dev", env: mapEnv{}, args: []string{"pin", filepath.Join(clone, "factory.yaml")}, code: 0},
		{name: "pin on a missing file: 3", own: "dev", env: mapEnv{}, args: []string{"pin", none}, code: 3, err: "REFUSED"},
		{name: "session-check, pin differs: 3 before the check runs", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"session-check", "none", "s-1"}, code: 3, err: "pins factory 0.9.0"},
		{name: "train without FACTORY_CLONE: usage (#266)", own: "0.9.0", env: mapEnv{}, args: []string{"train", "pending", "o/r"}, code: 2, err: "scripts/train.sh"},
		{name: "train, pin differs: 3 before the config is read (#266)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone, "FACTORY_CONFIG": none}, args: []string{"train", "pending", "o/r"}, code: 3, err: "pins factory 0.9.0"},
		{name: "train --help needs no pin (#266)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"train", "--help"}, code: 0},
		{name: "preflight without FACTORY_CLONE: usage (#178)", own: "0.9.0", env: mapEnv{}, args: []string{"preflight"}, code: 2, err: "scripts/preflight.sh"},
		{name: "preflight --help needs no clone (#178)", own: "0.8.0", env: mapEnv{}, args: []string{"preflight", "--help"}, code: 0},
		{name: "preflight, no config: 3, not ready (#178)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone, "FACTORY_CONFIG": none}, args: []string{"preflight"}, code: 3, err: "preflight: not ready: "},
		{name: "session-check, pin matches: its own result", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"session-check", "none", "s-1"}, code: 0},
		{name: "session-check --help needs no pin (help exits 2, not 3; #102 N1)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"session-check", "--help"}, code: 2},
		{name: "session-check, unreadable prompt: 2", own: "dev", env: mapEnv{}, args: []string{"session-check", none, "s-1"}, code: 2, err: "cannot read"},
		{name: "hook clock, pin differs: 2 (deny), never 3, which would let the call through (#138)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"hook", "clock", "--deadline", "2026-12-12T12:00:00Z", "--manifest", "/m", "--factory-home", "/h"}, code: 2, err: "clock: denied"},
		{name: "hook clock, no flags: 2 (#138)", own: "dev", env: mapEnv{}, args: []string{"hook", "clock"}, code: 2, err: "clock: denied"},
		{name: "hook clock --help: 0 (#138)", own: "dev", env: mapEnv{}, args: []string{"hook", "clock", "--help"}, code: 0},
		{name: "manifest, pin differs: 3 before the manifest is read (#168)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"manifest", "get", none, "stage"}, code: 3, err: "pins factory 0.9.0"},
		{name: "manifest, pin unreadable: 3 (#168)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": t.TempDir()}, args: []string{"manifest", "get", none, "stage"}, code: 3, err: "this binary is 0.9.0"},
		{name: "manifest, pin matches: its own refusal (#168)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"manifest", "get", none, "stage"}, code: 2, err: "manifest: cannot read"},
		{name: "manifest without FACTORY_CLONE: usage (#168)", own: "dev", env: mapEnv{}, args: []string{"manifest", "get", none, "stage"}, code: 2, err: "scripts/manifest.sh"},
		{name: "manifest --help needs no pin (#168)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"manifest", "--help"}, code: 0},
		{name: "run-attempt without FACTORY_CLONE: usage (#137)", own: "dev", env: mapEnv{}, args: []string{"run-attempt"}, code: 2, err: "scripts/run-attempt.sh"},
		{name: "run-attempt, pin differs: 3 before any input is read (#137)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"run-attempt", "--prompt", none}, code: 3, err: "pins factory 0.9.0"},
		{name: "run-attempt --help needs no clone (#137)", own: "0.8.0", env: mapEnv{}, args: []string{"run-attempt", "--help"}, code: 0},
		{name: "run-attempt, pin matches: its own usage (#137)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"run-attempt", "--prompt", none}, code: 2, err: "run-attempt: usage"},
		{name: "iteration without FACTORY_CLONE: usage (#139)", own: "dev", env: mapEnv{}, args: []string{"iteration"}, code: 2, err: "scripts/iteration.sh"},
		{name: "iteration --help needs no clone (#139)", own: "0.8.0", env: mapEnv{}, args: []string{"iteration", "--help"}, code: 0},
		{name: "iteration, pin differs: 3 before any input is read (#139)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"iteration", none}, code: 3, err: "pins factory 0.9.0"},
		{name: "iteration, pin matches: its own usage (#139)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"iteration", none}, code: 2, err: "iteration: "},
		{name: "pr-body without FACTORY_CLONE: its own usage (#294)", own: "dev", env: mapEnv{}, args: []string{"pr-body"}, code: 2, err: "pr-body: usage"},
		{name: "pr-body --help needs no clone (#294)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"pr-body", "--help"}, code: 0},
		{name: "pr-body, pin differs: 3 before any input is read (#294)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"pr-body", none}, code: 3, err: "pins factory 0.9.0"},
		{name: "pr-body, pin matches: its own refusal (#294)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"pr-body", none}, code: 2, err: "can't read"},
		{name: "review-folder without FACTORY_CLONE: usage (#140)", own: "dev", env: mapEnv{}, args: []string{"review-folder"}, code: 2, err: "scripts/review-folder.sh"},
		{name: "review-folder --help needs no clone (#140)", own: "0.8.0", env: mapEnv{}, args: []string{"review-folder", "--help"}, code: 0},
		{name: "review-folder, pin differs: 3 before any input is read (#140)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"review-folder", none}, code: 3, err: "pins factory 0.9.0"},
		{name: "review-folder, pin matches: its own usage (#140)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"review-folder", none}, code: 2, err: "review-folder: "},
		{name: "skills, pin differs: 3 before the file is read (#149)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"skills", none, "acme/app", clone}, code: 3, err: "pins factory 0.9.0"},
		{name: "skills, unreadable file: 3 (#149)", own: "0.9.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"skills", none, "acme/app", clone}, code: 3, err: "REFUSED"},
		{name: "skills, an argument missing: usage (#149)", own: "dev", env: mapEnv{}, args: []string{"skills", none, "acme/app"}, code: 2, err: "usage"},
		{name: "no arguments: usage", own: "dev", env: mapEnv{}, code: 2, err: "usage"},
		{name: "an unknown subcommand: usage", own: "dev", env: mapEnv{}, args: []string{"nope"}, code: 2, err: "usage"},
		{name: "hook pin differs: 3 before the payload is read (#163)", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"hook", "delete-guard"}, code: 3, err: "this binary is 0.8.0"},
		{name: "hook session-tmpdir pin differs: 3", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"hook", "session-tmpdir"}, code: 3, err: "REFUSED"},
		{name: "hook --help needs no pin", own: "0.8.0", env: mapEnv{"FACTORY_CLONE": clone}, args: []string{"hook", "delete-guard", "--help"}, code: 0},
		{name: "hook with no name: usage", own: "dev", env: mapEnv{}, args: []string{"hook"}, code: 2, err: "usage"},
		{name: "hook with an unknown name: usage", own: "dev", env: mapEnv{}, args: []string{"hook", "nope"}, code: 2, err: "usage"},
		{name: "hook with an extra argument: usage", own: "dev", env: mapEnv{}, args: []string{"hook", "delete-guard", "x"}, code: 2, err: "usage"},
		{name: "hook delete-guard, empty stdin: denied (2)", own: "dev", env: mapEnv{}, args: []string{"hook", "delete-guard"}, code: 2, err: "denied: empty hook input"},
		{name: "hook session-tmpdir, empty stdin: 1", own: "dev", env: mapEnv{}, args: []string{"hook", "session-tmpdir"}, code: 1, err: "payload is empty"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			version = c.own
			var o, e bytes.Buffer
			code := run(context.Background(), c.args, c.env, strings.NewReader(""), &o, &e)
			if code != c.code {
				t.Fatalf("exit %d, want %d; stderr %q", code, c.code, e.String())
			}
			if c.err != "" && !strings.Contains(e.String(), c.err) {
				t.Fatalf("stderr %q lacks %q", e.String(), c.err)
			}
		})
	}
}
