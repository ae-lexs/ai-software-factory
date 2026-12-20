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
