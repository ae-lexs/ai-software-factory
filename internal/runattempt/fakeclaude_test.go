package runattempt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/procsweep"
)

// The fake child's command lines (factory#210). Claude Code 2.1.353 does not
// shell-parse CLAUDE_CODE_SHELL_PREFIX: in two live runs of 2026-12-19 every
// hook of a run-attempt child failed with exit 127 and
//
//	/bin/sh: '<snapshot>/bin/factory' shell-prefix: No such file or directory
//
// for the prefix `'<snapshot>/bin/factory' shell-prefix --record '<dir>'`: it
// took all the text before " --record", quotes and subcommand included, as
// the name of one executable. claudeLine builds that line. It is the tests'
// own copy, never the code under test's.

// claudeLine is the line Claude Code gives /bin/sh -c for cmd under prefix.
func claudeLine(prefix, cmd string) string {
	if prefix == "" {
		return cmd
	}
	bin, args := prefix, ""
	if i := strings.LastIndex(prefix, " -"); i > 0 {
		bin, args = prefix[:i], prefix[i:]
	}
	return quoted(bin) + args + " " + quoted(cmd)
}

func quoted(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }

// runLine runs cmd as Claude Code does: /bin/sh -c, the prefix from the
// environment, in a session of its own.
func runLine(cmd string, stdin []byte, stdout, stderr *os.File) int {
	c := exec.CommandContext(context.Background(), "/bin/sh", "-c", claudeLine(os.Getenv("CLAUDE_CODE_SHELL_PREFIX"), cmd)) //nolint:gosec // G204: the fake child's own command
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if stdin != nil {
		c.Stdin = bytes.NewReader(stdin)
	}
	c.Stdout, c.Stderr = stdout, stderr
	err := c.Run()
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	if err != nil {
		return 127
	}
	return 0
}

type fakeSettings struct {
	Hooks map[string][]struct {
		Matcher string `json:"matcher"`
		Hooks   []struct {
			Command string `json:"command"`
		} `json:"hooks"`
	} `json:"hooks"`
}

// runHooks runs the event's hooks of the user settings and of --settings, and
// logs "<event>\t<exit>\t<command>" to log/hooks. It reports whether a hook
// denied the call: exit 2 only. Any other code lets the call through, as in
// Claude Code ("A hook gave no usable answer, so it didn't check this action").
func runHooks(log, settings, event, cmd string) bool {
	denied := false
	in := map[string]any{"session_id": os.Getenv("FACTORY_SESSION_ID"), "cwd": log, "hook_event_name": event}
	if event == "PreToolUse" {
		in["tool_name"], in["tool_input"] = "Bash", map[string]any{"command": cmd}
	}
	payload, _ := json.Marshal(in)
	lf, err := os.OpenFile(filepath.Join(log, "hooks"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600) //nolint:gosec // G304: the fixture's log
	if err != nil {
		return true
	}
	defer func() { _ = lf.Close() }()
	for _, p := range []string{filepath.Join(os.Getenv("HOME"), ".claude", "settings.json"), settings} {
		b, err := os.ReadFile(p) //nolint:gosec // G304,G703: the fixture's settings
		if err != nil {
			continue
		}
		var s fakeSettings
		if json.Unmarshal(b, &s) != nil {
			continue
		}
		for _, m := range s.Hooks[event] {
			if m.Matcher != "" && m.Matcher != "*" && m.Matcher != "Bash" {
				continue
			}
			for _, h := range m.Hooks {
				rc := runLine(h.Command, payload, nil, os.Stderr)
				_, _ = fmt.Fprintf(lf, "%s\t%d\t%s\n", event, rc, h.Command)
				denied = denied || rc == 2
			}
		}
	}
	return denied
}

// helperMain runs the test binary as one of the programs the fixtures need;
// ok is false when args ask for none of them, so the tests run.
func helperMain(args []string) (code int, ok bool) {
	if len(args) < 2 {
		return 0, false
	}
	switch args[0] {
	case "shell-prefix": // bin/factory shell-prefix
		return procsweep.Prefix(args[1:], os.Getenv, os.Stderr), true
	case "hook": // bin/factory hook clock, at the fixtures' fixed time
		return clock.Hook(args[2:], os.Stdin, t0, os.Stderr), true
	case "claude-hooks": // LOG SETTINGS EVENT
		runHooks(args[1], args[2], args[3], "")
		return 0, true
	case "claude-bash": // LOG SETTINGS COMMAND: the Bash tool
		if runHooks(args[1], args[2], "PreToolUse", args[3]) {
			return 0, true // denied: the command is not run, the child goes on
		}
		return runLine(args[3], nil, os.Stdout, os.Stderr), true
	}
	return 0, false
}

// bashLine is a stub line that runs cmd as Claude Code's Bash tool does: the
// PreToolUse hooks first, then the command, each through the prefix.
func bashLine(cmd string) string {
	return `"$self" claude-bash "$log" "$settings" ` + quoted(cmd)
}

// hookExits is each hook the fake child ran: "<event> <exit>" by command.
func hookExits(t *testing.T, f *fx) map[string]string {
	t.Helper()
	out := map[string]string{}
	for _, l := range strings.Split(strings.TrimSpace(readFile(t, filepath.Join(f.childLog, "hooks"))), "\n") {
		p := strings.SplitN(l, "\t", 3)
		if len(p) != 3 {
			t.Fatalf("hook log line %q", l)
		}
		out[p[2]] = p[0] + " " + p[1]
	}
	return out
}

// The fake child fails as the live child did: #206's prefix, run by the fake
// child, is exit 127 naming the quoted binary and the subcommand as one file.
func TestFakeChildFailsAsLive3Did(t *testing.T) {
	prefix := "'" + testPrefix(t) + "' shell-prefix --record '" + t.TempDir() + "'"
	c := exec.CommandContext(t.Context(), "/bin/sh", "-c", claudeLine(prefix, "true")) //nolint:gosec // G204: the fake child's line
	out, err := c.CombinedOutput()
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 127 || !strings.Contains(string(out), "'"+testPrefix(t)+"' shell-prefix: ") {
		t.Errorf("got %v %q, want exit 127 naming the quoted binary and shell-prefix as one file", err, out)
	}
}

// guardScript is a stand-in for hooks/claude-delete-guard: it denies a
// command that holds "rm -rf", naming the command, and allows the rest.
const guardScript = `#!/bin/sh
in="$(cat)"
case "$in" in *"rm -rf"*) echo "delete-guard: denied: $in" >&2; exit 2;; esac
exit 0
`

// guardPath is the fixture's deletion guard.
func guardPath(f *fx) string { return filepath.Join(f.dir, "hooks", guardName) }

// hookGroup is one hook group as the guard's installer writes it.
func hookGroup(matcher, cmd string) string {
	return `{"matcher":"` + matcher + `","hooks":[{"type":"command","command":"` + cmd + `"}]}`
}

// userSettings writes the normal user settings: the deletion guard under
// PreToolUse on Bash (factory#212), plus extra, more top-level members.
func userSettings(t *testing.T, f *fx, extra string) {
	t.Helper()
	write(t, guardPath(f), guardScript, 0o700)
	if extra != "" {
		extra = "," + extra
	}
	write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[`+hookGroup("Bash", guardPath(f))+`]}`+extra+"}\n", 0o600)
}

// userHook writes user settings with the PreToolUse hook name on Bash, next
// to the deletion guard unless it is the guard itself.
func userHook(t *testing.T, f *fx, name, script string) string {
	t.Helper()
	userSettings(t, f, "")
	p := filepath.Join(f.dir, "hooks", name)
	groups := hookGroup("Bash", p)
	if name == guardName {
		if err := os.Remove(p); err != nil {
			t.Fatal(err)
		}
	} else {
		groups = hookGroup("Bash", guardPath(f)) + "," + groups
	}
	if script != "" {
		write(t, p, script, 0o700)
	}
	write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[`+groups+`]}}`, 0o600)
	return p
}

// #210 Done when 1, 2 and 4: in a child that calls them as Claude Code does,
// the deletion guard blocks a planted delete, and the canary and the clock
// hook give usable answers.
func TestHooksAnswerInTheChild(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	guard := userHook(t, f, "claude-delete-guard", guardScript)
	ran := filepath.Join(f.dir, "planted-ran")
	f.stub(t, bashLine("echo rm -rf planted > "+ran)+`
`+bashLine("true")+`
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"`)
	code, errs := f.runOpts(t, o, clockArgs(f, m)...)
	if _, err := os.Stat(ran); err == nil {
		t.Errorf("the guard failed open: the planted command ran")
	}
	if code != OK {
		t.Errorf("exit %d: %s", code, errs)
	}
	got := hookExits(t, f)
	if len(got) != 3 {
		t.Errorf("hooks run: %v, want the canary, the guard and the clock", got)
	}
	for cmd, ev := range got {
		want := "PreToolUse 0"
		if cmd == "true" {
			want = "SessionStart 0"
		}
		if ev != want {
			t.Errorf("the last answer of %s: %s, want %s", cmd, ev, want)
		}
	}
	if _, ok := got[guard]; !ok {
		t.Errorf("the guard did not run: %v", got)
	}
}
