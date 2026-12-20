package runattempt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// #210 Done when 3: before any child, run-attempt runs the prefix and each
// hook once as Claude Code would. One that can't run, or gives another answer
// than its canary's, is a refusal (exit 3) naming the command: no child, no
// launch row, the prompt not filled.
func TestPrelaunchRefuses(t *testing.T) {
	settings := func(body string) func(*testing.T, *fx) {
		return func(t *testing.T, f *fx) {
			t.Helper()
			write(t, filepath.Join(f.dir, ".claude", "settings.json"), body, 0o600)
		}
	}
	guard := func(name, script string) func(*testing.T, *fx) {
		return func(t *testing.T, f *fx) { t.Helper(); userHook(t, f, name, script) }
	}
	bin := func(first string) func(*testing.T, *fx) {
		return func(t *testing.T, f *fx) { t.Helper(); f.factoryBin(t, first) }
	}
	for _, c := range []struct {
		name  string
		setup func(*testing.T, *fx)
		want  []string
	}{
		{"the prefix can't run", bin(`[ "$1" = shell-prefix ] && exit 127`), []string{"bin/shell-prefix", "exit 127"}},
		{"the prefix runs nothing", bin(`[ "$1" = shell-prefix ] && set -- "$1" "$2" "$3" true`), []string{"bin/shell-prefix", "did not run the command"}},
		{"the prefix records nothing", bin(`[ "$1" = shell-prefix ] && exec /bin/sh -c "$4"`), []string{"bin/shell-prefix", "left no record"}},
		{"the clock hook denies before the deadline", bin(`[ "$1" = hook ] && { echo "clock: denied: no" >&2; exit 2; }`), []string{"bin/clock-hook", "exit 2"}},
		{"the clock hook can't run", bin(`[ "$1" = hook ] && exit 127`), []string{"bin/clock-hook", "exit 2"}},
		{"the clock hook allows everything", bin(`[ "$1" = hook ] && exit 0`), []string{"bin/clock-hook", "unreadable"}},
		{"a hook's file is missing", guard("other", ""), []string{"hooks/other", "exit 127"}},
		{"a hook exits 1", guard("other", "#!/bin/sh\nexit 1\n"), []string{"hooks/other", "exit 1"}},
		{"the deletion guard is missing", guard("claude-delete-guard", ""), []string{"claude-delete-guard", "exit 127"}},
		{"the deletion guard allows a planted delete", guard("claude-delete-guard", "#!/bin/sh\nexit 0\n"), []string{"claude-delete-guard", "planted delete"}},
		{"the deletion guard denies for another reason", guard("claude-delete-guard", "#!/bin/sh\necho 'delete-guard: denied: run make install' >&2\nexit 2\n"), []string{"claude-delete-guard", "planted delete"}},
		{"a hook is too slow", func(t *testing.T, f *fx) {
			t.Helper()
			settings(`{"hooks":{"PreToolUse":[`+hookGroup("Bash", guardPath(f))+`,{"hooks":[{"type":"command","command":"sleep 30","timeout":1}]}]}}`)(t, f)
		}, []string{"sleep 30", "1s"}},
		{"a hook kind it can't run", settings(`{"hooks":{"PreToolUse":[{"hooks":[{"type":"prompt","prompt":"x"}]}]}}`), []string{"settings.json", "PreToolUse"}},
		{"a hook key it doesn't know", settings(`{"hooks":{"PreToolUse":[{"hooks":[{"type":"command","command":"true","args":["x"]}]}]}}`), []string{"settings.json", "args"}},
		{"hooks not an object", settings(`{"hooks":[]}`), []string{"settings.json", "hooks"}},
		{"hooks switched off", settings(`{"disableAllHooks":true}`), []string{"settings.json", "disableAllHooks"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
			c.setup(t, f)
			code, errs := f.runOpts(t, o, clockArgs(f, m)...)
			if code != NotReady {
				t.Errorf("exit %d, want %d; stderr %q", code, NotReady, errs)
			}
			for _, w := range append(c.want, "pre-launch check") {
				if !strings.Contains(errs, w) {
					t.Errorf("stderr %q does not name %q", errs, w)
				}
			}
			if f.childRan() {
				t.Error("the child ran")
			}
			if len(rec.rows) != 0 {
				t.Errorf("rows = %q, want none: a refused launch is not an attempt", rec.rows)
			}
			if readFile(t, f.prompt) != promptTmpl {
				t.Error("refused after the prompt was filled")
			}
		})
	}
}

// The check's own records are removed: an accepted child's records are its
// own, so a child with none is still refused (TestNoRecordRefused), and the
// deletion guard and the prefix pass when they answer as expected.
func TestPrelaunchLeavesNoRecord(t *testing.T) {
	f := newFx(t)
	userHook(t, f, "claude-delete-guard", guardScript)
	f.noCanary = true
	seen := filepath.Join(f.dir, "records-at-launch")
	f.stub(t, `ls `+filepath.Join(f.out, "sessions")+` > `+seen)
	if code, _, errs := f.run(t); code == OK {
		t.Fatalf("exit 0, want a refusal (no result); %s", errs)
	}
	if b := readFile(t, seen); b != "" {
		t.Errorf("records at the child's launch: %q, want none", b)
	}
}

// A prefix path Claude Code would split (at " -") is refused before anything
// is written.
func TestPrefixPathClaudeWouldSplit(t *testing.T) {
	f := newFx(t)
	f.out = filepath.Join(f.dir, "a -b")
	if err := os.MkdirAll(f.out, 0o750); err != nil {
		t.Fatal(err)
	}
	code, _, errs := f.run(t)
	if code != Usage || !strings.Contains(errs, `" -"`) || f.childRan() {
		t.Fatalf("exit %d, child ran %v; stderr %q", code, f.childRan(), errs)
	}
	if es, err := os.ReadDir(f.out); err != nil || len(es) != 0 {
		t.Errorf("OUT holds %v (%v), want nothing", es, err)
	}
}

// A folder with a space in its name works: the hook command is one shell word.
func TestOutWithASpace(t *testing.T) {
	f, o, _, m := clockFx(t, 90, 240, 3, time.Minute)
	f.out = filepath.Join(f.dir, "a b")
	if err := os.MkdirAll(f.out, 0o750); err != nil {
		t.Fatal(err)
	}
	f.stub(t, bashLine("true")+`
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"`)
	if code, errs := f.runOpts(t, o, clockArgs(f, m)...); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	for cmd, ev := range hookExits(t, f) {
		if !strings.HasSuffix(ev, " 0") {
			t.Errorf("%s: %s", cmd, ev)
		}
	}
}
