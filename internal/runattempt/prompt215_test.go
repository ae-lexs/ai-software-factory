package runattempt

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// #215 PR 2: right before every launch, whoever called it, run-attempt runs
// the prompt check and the session check, refuses (exit 3) a prompt that
// fails either, and keeps every pre-launch check's result in
// OUT/prelaunch.log. A refused launch is not an attempt.

// The factory's template, as factory-new writes it, handed to run-attempt
// directly: refused before any child, the prompt left as it was.
func TestUncheckedPromptRefused(t *testing.T) {
	f := newFx(t)
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "compiled-prompt.md"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, f.prompt, string(b), 0o600)
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, "the prompt check refused") || !strings.Contains(errs, "empty-section") || !strings.Contains(errs, "placeholder") {
		t.Fatalf("exit %d stderr %q, want %d and the prompt check's refusal", code, errs, NotReady)
	}
	if f.childRan() {
		t.Error("a child ran on an unchecked prompt")
	}
	if got := readFile(t, f.prompt); got != string(b) {
		t.Error("the refused prompt was changed")
	}
	log := readFile(t, filepath.Join(f.out, "prelaunch.log"))
	for _, want := range []string{"prefix: ", "deletion guard: ", "prompt check: ", "prelaunch: refused: "} {
		if !strings.Contains(log, want) {
			t.Errorf("the pre-launch log has no %q line:\n%s", want, log)
		}
	}
}

// One refusal per rule reaches run-attempt's exit: each names its problem.
func TestPromptCheckRefusalsAtLaunch(t *testing.T) {
	for name, c := range map[string]struct{ add, want string }{
		"empty section": {"\n## Steps\n\n", `"Steps" has nothing in it`},
		"placeholder":   {"\nWrite <the line>.\n", "<the line> is a placeholder"},
		"path outside":  {"\nRead `/etc/factory/stages/execute.md`.\n", "/etc/factory/stages/execute.md is outside the child's tree"},
		"command":       {"\nRun `scripts/session-check.sh --attempt x`.\n", "is not a command the child's allow list gives"},
		"source":        {"\n## Spec\n\n> **Source:** the handbook,\n> https://example.com/handbook\n", "https://example.com/handbook is a source the spec sends the child to"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			write(t, f.prompt, promptTmpl+c.add, 0o600)
			code, _, errs := f.run(t)
			if code != NotReady || !strings.Contains(errs, c.want) {
				t.Fatalf("exit %d stderr %q, want %d and %q", code, errs, NotReady, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
		})
	}
}

// A launch that passes keeps one line per check, in order, and the outcome.
func TestPrelaunchLogOnPass(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	log := readFile(t, filepath.Join(f.out, "prelaunch.log"))
	at := -1
	for _, want := range []string{"deletion guard: claude-delete-guard is in a PreToolUse group", "prefix: ", "hook: ", "denied the planted delete from /", "prompt check: ", "session check: session-check --attempt ", "prelaunch: passed; launching session " + fixedID} {
		i := strings.Index(log, want)
		if i < 0 || i < at {
			t.Fatalf("the pre-launch log has no %q after the line before it:\n%s", want, log)
		}
		at = i
	}
}

// The session check, run by the parent after the fill: a prompt not tied to
// the current execute entry is refused, the prompt is put back as it was,
// and no child starts.
func TestSessionCheckRefusalRestoresThePrompt(t *testing.T) {
	f := newFx(t)
	m := filepath.Join(filepath.Dir(f.prompt), "manifest.md")
	write(t, m, strings.Replace(readFile(t, m), "2026-12-12T00:00:00Z", "2026-12-13T00:00:00Z", 1), 0o600)
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, "the session check: session-check --attempt") {
		t.Fatalf("exit %d stderr %q, want %d and the session check's refusal", code, errs, NotReady)
	}
	if f.childRan() {
		t.Error("the child ran")
	}
	if got := readFile(t, f.prompt); got != promptTmpl {
		t.Errorf("the prompt was not put back:\n%s", got)
	}
	if log := readFile(t, filepath.Join(f.out, "prelaunch.log")); !strings.Contains(log, "session check: session-check --attempt") || !strings.Contains(log, "prelaunch: refused") {
		t.Errorf("the pre-launch log:\n%s", log)
	}
}

// A prompt that is not a stored prompt in its item's folder can't be placed
// for the session check: refused.
func TestSessionCheckNeedsAStoredPrompt(t *testing.T) {
	f := newFx(t)
	p := filepath.Join(filepath.Dir(f.prompt), "my-prompt.md")
	write(t, p, promptTmpl, 0o600)
	f.prompt = p
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, "is not a stored prompt") {
		t.Fatalf("exit %d stderr %q", code, errs)
	}
}

// A refused launch leaves the attempt count as it was: no launch row is
// written, so neither the next attempt's number nor the cap moves (the same
// rule as a queue cancellation).
func TestRefusedLaunchIsNotAnAttempt(t *testing.T) {
	for name, setup := range map[string]func(t *testing.T, f *fx){
		"prompt check": func(t *testing.T, f *fx) {
			t.Helper()
			write(t, f.prompt, promptTmpl+"\n## Steps\n\n1. \n", 0o600)
		},
		"session check": func(t *testing.T, f *fx) {
			t.Helper()
			m := filepath.Join(filepath.Dir(f.prompt), "manifest.md")
			write(t, m, strings.Replace(readFile(t, m), "entered: 2026-12-12T00:00:00Z", "entered: 2026-12-12T00:00:01Z", 1), 0o600)
		},
	} {
		t.Run(name, func(t *testing.T) {
			f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
			setup(t, f)
			code, errs := f.runOpts(t, o, clockArgs(f, m)...)
			if code != NotReady {
				t.Fatalf("exit %d, want %d: %s", code, NotReady, errs)
			}
			if slices.ContainsFunc(rec.rows, func(r string) bool { return strings.Contains(r, "attempt_started=") }) {
				t.Errorf("a refused launch wrote a launch row: %q", rec.rows)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
		})
	}
}
