package runattempt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// #212 Done when 1 and 2: run-attempt starts a child only when the deletion
// guard is in the child's effective settings (the user's and the overlay),
// under PreToolUse, with a matcher that covers Bash, and it blocks a planted
// delete. Anything else is exit 3 naming what is missing: no child, no launch
// row. GUARD in a settings text stands for the fixture guard's path.
func TestGuardRequired(t *testing.T) {
	group := func(matcher string) string { return `{"hooks":{"PreToolUse":[` + hookGroup(matcher, "GUARD") + `]}}` }
	const handlers = `"hooks":[{"type":"command","command":"GUARD"}]`
	for _, c := range []struct {
		name     string
		settings string // "" for no user settings file
		guard    string // the guard's script; "" keeps the working one
		want     []string
	}{
		{"no user settings file", "", "", []string{guardName, "PreToolUse", "settings.json", "make install-claude-hook"}},
		{"no hooks", `{"permissions":{}}`, "", []string{guardName, "PreToolUse"}},
		{"another hook only", `{"hooks":{"PreToolUse":[` + hookGroup("Bash", "true") + `]}}`, "", []string{guardName, "PreToolUse"}},
		{"the guard under PostToolUse", `{"hooks":{"PostToolUse":[` + hookGroup("Bash", "GUARD") + `]}}`, "", []string{guardName, "PostToolUse"}},
		{"a matcher in another case", group("bash"), "", []string{guardName, `matcher "bash"`, "Bash"}},
		{"a matcher for other tools", group("Edit|Write"), "", []string{guardName, `matcher "Edit|Write"`}},
		{"a longer tool name", group("BashOutput"), "", []string{guardName, `matcher "BashOutput"`}},
		{"a matcher of spaces", group(" "), "", []string{guardName, `matcher " "`}},
		{"a regular expression that never matches", group("^Bash !$"), "", []string{guardName, `matcher "^Bash !$"`, "regular expression"}},
		{"a matcher that is not text", `{"hooks":{"PreToolUse":[{"matcher":["Bash"],` + handlers + `}]}}`, "", []string{"PreToolUse", "matcher"}},
		{"a null matcher", `{"hooks":{"PreToolUse":[{"matcher":null,` + handlers + `}]}}`, "", []string{"PreToolUse", "matcher"}},
		{"a group key it doesn't know", `{"hooks":{"PreToolUse":[{"matcher":"Bash","if":"Bash(x)",` + handlers + `}]}}`, "", []string{"PreToolUse", `"if"`}},
		{"Hooks in another case", `{"Hooks":{"PreToolUse":[` + hookGroup("Bash", "GUARD") + `]}}`, "", []string{guardName, "PreToolUse"}},
		{"a group's Matcher in another case", `{"hooks":{"PreToolUse":[{"Matcher":"Bash",` + handlers + `}]}}`, "", []string{"PreToolUse", `"Matcher"`}},
		{"the guard exits 1, which doesn't block", group("Bash"), "#!/bin/sh\necho 'delete-guard: denied: /factory-prelaunch-canary' >&2\nexit 1\n", []string{guardName, "exit 1", "planted delete"}},
		{"the guard allows", group("Bash"), "#!/bin/sh\nexit 0\n", []string{guardName, "exit 0", "planted delete"}},
		// Review 1 F1: the child's hooks get the settings' env (live probe of
		// 2026-12-20), so this guard's first line finds no shell there.
		{"the settings' env breaks the guard", `{"env":{"PATH":"/factory-no-such-folder:$PATH"},"hooks":{"PreToolUse":[` + hookGroup("Bash", "GUARD") + `]}}`,
			"#!/usr/bin/env bash\necho 'delete-guard: denied: /factory-prelaunch-canary' >&2\nexit 2\n", []string{guardName, "exit 127", "planted delete"}},
		{"an env value that is not text", `{"env":{"PROBE":{"a":1}},"hooks":{"PreToolUse":[` + hookGroup("Bash", "GUARD") + `]}}`, "", []string{"env.PROBE", "not text"}},
		// Review 1 F3: live, each of these made Claude Code drop every hook of
		// the file, the guard next to it included.
		{"a null group", `{"hooks":{"PreToolUse":[null,` + hookGroup("Bash", "GUARD") + `]}}`, "", []string{"PreToolUse", "group"}},
		{"a group with no hooks", `{"hooks":{"PreToolUse":[{"matcher":"Write"},` + hookGroup("Bash", "GUARD") + `]}}`, "", []string{"PreToolUse", "hooks"}},
		{"a group whose hooks are null", `{"hooks":{"PreToolUse":[{"matcher":"Write","hooks":null},` + hookGroup("Bash", "GUARD") + `]}}`, "", []string{"PreToolUse", "hooks"}},
		{"a status message that is not text", `{"hooks":{"PreToolUse":[{"matcher":"Bash","hooks":[{"type":"command","command":"GUARD","statusMessage":5}]}]}}`, "", []string{"PreToolUse", "statusMessage"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, o, rec, m := clockFx(t, 90, 240, 3, time.Minute)
			p := filepath.Join(f.dir, ".claude", "settings.json")
			if c.settings == "" {
				if err := os.Remove(p); err != nil {
					t.Fatal(err)
				}
			} else {
				write(t, p, strings.ReplaceAll(c.settings, "GUARD", guardPath(f)), 0o600)
			}
			if c.guard != "" {
				write(t, guardPath(f), c.guard, 0o700)
			}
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

// The normal config launches, and so does each way of writing a matcher that
// Claude Code reads as covering Bash, in the user settings or the overlay.
func TestGuardAccepted(t *testing.T) {
	handlers := `"hooks":[{"type":"command","command":"GUARD"}]}`
	for _, c := range []struct{ name, group string }{
		{"as the installer writes it", `{"matcher":"Bash",` + handlers},
		{"no matcher", `{` + handlers},
		{"an empty matcher", `{"matcher":"",` + handlers},
		{"every tool", `{"matcher":"*",` + handlers},
		{"a list", `{"matcher":"Write|Bash",` + handlers},
		{"a list with a comma and spaces", `{"matcher":"Edit, Bash",` + handlers},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			hooks := `{"PreToolUse":[` + strings.ReplaceAll(c.group, "GUARD", guardPath(f)) + `]}`
			write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"hooks":`+hooks+`}`, 0o600)
			if code, _, errs := f.run(t); code != OK || !f.childRan() {
				t.Errorf("exit %d, child ran %v: %s", code, f.childRan(), errs)
			}
		})
	}
	t.Run("in the overlay only", func(t *testing.T) {
		f := newFx(t)
		write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{}`, 0o600)
		write(t, f.overlay, `{"permissions":{"allow":["Read"]},"hooks":{"PreToolUse":[`+hookGroup("Bash", guardPath(f))+`]}}`, 0o600)
		if code, _, errs := f.run(t); code != OK || !f.childRan() {
			t.Errorf("exit %d, child ran %v: %s", code, f.childRan(), errs)
		}
	})
	// A second guard entry that never matches doesn't hide one that does.
	t.Run("next to one that never matches", func(t *testing.T) {
		f := newFx(t)
		write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[`+hookGroup("bash", guardPath(f))+`,`+hookGroup("Bash", guardPath(f))+`]}}`, 0o600)
		if code, _, errs := f.run(t); code != OK {
			t.Errorf("exit %d: %s", code, errs)
		}
	})
}

// Review 1 F2: Claude Code runs a hook in the session's current folder, so a
// guard found only from the working folder is lost after a cd.
func TestGuardFoundFromAnyFolder(t *testing.T) {
	f := newFx(t)
	rel := filepath.Join("hooks", guardName)
	if err := os.MkdirAll(filepath.Join(f.workdir, "hooks"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(f.workdir, rel), guardScript, 0o700)
	write(t, filepath.Join(f.dir, ".claude", "settings.json"), `{"hooks":{"PreToolUse":[`+hookGroup("Bash", rel)+`]}}`, 0o600)
	code, _, errs := f.run(t)
	if code != NotReady || !strings.Contains(errs, rel) || !strings.Contains(errs, "planted delete") {
		t.Errorf("exit %d, want %d naming %s; stderr %q", code, NotReady, rel, errs)
	}
	if f.childRan() {
		t.Error("the child ran")
	}
}

// Claude Code drops every hook of a settings file it finds invalid, for any
// key (live: a cleanupPeriodDays that is text), without an error. The check
// can't know each such rule, so the attempt's own overlay carries the guard
// too, and the child has it whatever happens to the user's file.
func TestGuardCopiedIntoTheOverlay(t *testing.T) {
	f := newFx(t)
	userSettings(t, f, `"cleanupPeriodDays":"x","env":{"FOO":"bar"}`)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	hs, _, err := readSettings(filepath.Join(f.out, "overlay.json"))
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, h := range hs {
		if h.isGuard() && h.matcher == "Bash" && h.command == guardPath(f) {
			n++
		}
	}
	if n != 1 {
		t.Errorf("the overlay holds the guard %d times, want once: %+v", n, hs)
	}
}
