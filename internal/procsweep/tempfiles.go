package procsweep

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// The shell's temp files in a sandboxed child (factory#146, planned PR 1).
//
// Claude Code 2.1.353 wraps a sandboxed Bash call as
//
//	… && export TMPDIR=<temp> && … && eval '<command>' < /dev/null && pwd -P >| <temp>/cwd-<id>
//
// with TMPDIR=<temp> and TMPPREFIX=<temp>/zsh in its environment, where <temp>
// is Claude Code's own /tmp/claude-<uid>. The sandbox denies that folder on
// purpose (#51), so a command that succeeded returned 1: the last write was
// denied, or the command's own temp file or here-document was. The prefix runs
// inside the sandbox, so it can't open anything; it points those writes at the
// attempt's own temp folder, which the sandbox already allows.

// tempFiles is where a child's shell may not write its temp files (denied) and
// where they go in its place (tmp).
type tempFiles struct{ tmp, denied string }

// parseTemp reads "--tmp DIR --denied DIR" off the front of args; with neither
// it returns nil.
func parseTemp(args []string) (*tempFiles, []string, error) {
	if len(args) == 0 || args[0] != "--tmp" {
		return nil, args, nil
	}
	if len(args) < 4 || args[2] != "--denied" {
		return nil, nil, fmt.Errorf("--tmp DIR and --denied DIR come together, in that order")
	}
	t := &tempFiles{tmp: args[1], denied: filepath.Clean(args[3])}
	if !filepath.IsAbs(t.denied) || t.denied == "/" {
		return nil, nil, fmt.Errorf("the denied folder %q is not an absolute path below /", args[3])
	}
	// Not whether it exists: it is the child's own TMPDIR, so the child may
	// have deleted it, and that must not stop every later command and hook.
	if !filepath.IsAbs(t.tmp) {
		return nil, nil, fmt.Errorf("the temp folder %q is not an absolute path", t.tmp)
	}
	return t, args[4:], nil
}

// spelling is the spelling of the denied folder p is, or is under, or "": as
// given, or through macOS's /private.
func (t *tempFiles) spelling(p string) string {
	for _, d := range t.spellings() {
		if p == d || strings.HasPrefix(p, d+"/") {
			return d
		}
	}
	return ""
}

func (t *tempFiles) spellings() []string {
	if s, ok := strings.CutPrefix(t.denied, "/private/"); ok {
		return []string{t.denied, "/" + s}
	}
	return []string{"/private" + t.denied, t.denied}
}

// isDenied reports whether p is the denied folder itself.
func (t *tempFiles) isDenied(p string) bool { return p != "" && t.spelling(p) == p }

// names reports whether s holds the denied folder's path, in either spelling.
func (t *tempFiles) names(s string) bool {
	return strings.Contains(s, t.denied) || strings.Contains(s, strings.TrimPrefix(t.denied, "/private"))
}

// The one shape of a Bash call's command line this code knows, as Claude Code
// 2.1.353 writes it: a set-up, "&& eval " and the command as one shell word,
// an optional " < /dev/null", and the last write, of the folder the command
// ended in. That write is joined by &&, so it runs only after a command that
// succeeded, and its own failure became the call's exit code. Quotes are
// balanced in the set-up and in the word, so text inside the command can't be
// taken for the wrapper.
const (
	quotedText = `'[^']*'|"(?:[^"\\]|\\.)*"|\\.`
	setUp      = `(?:` + quotedText + `|[^'"\\])*?`
	evalWord   = `(?:` + quotedText + "|[^\\s'\"\\\\`;&|<>()])+"
)

var (
	wrapped  = regexp.MustCompile(`(?s)^(` + setUp + `)(&& eval ` + evalWord + `(?: < /dev/null)?) && pwd -P >\| (/[^\s'"]*)/(cwd-[0-9A-Za-z]+)\s*$`)
	evalStep = regexp.MustCompile(`(?:^|[\s;&|({])eval\s`)
)

// apply returns env and cmd with the shell's temp files moved to t.tmp. It
// changes only the wrapper around the command, never the command.
//
// A line of the known shape whose last write is in the denied folder is
// rewritten, whatever TMPDIR is. Any other line that names the denied folder
// could give a false exit code, so it is an error and nothing is run (K1),
// unless it is a hook's command, which is left as it is: one with no eval,
// when TMPDIR is not the denied folder.
func (t *tempFiles) apply(env []string, cmd string) ([]string, string, error) {
	out, denied := t.moveEnv(env)
	m := wrapped.FindStringSubmatch(cmd)
	if m == nil || !t.isDenied(m[3]) {
		if t.names(cmd) && (denied || evalStep.MatchString(cmd)) {
			return nil, "", t.unknown()
		}
		return out, cmd, nil
	}
	head := m[1]
	for _, d := range t.spellings() {
		head = strings.ReplaceAll(head, "export TMPDIR="+d+" ", "export TMPDIR="+quote(t.tmp)+" ")
	}
	if t.names(head) {
		return nil, "", t.unknown()
	}
	// "|| :" so that no failure to write this file is the command's.
	return out, head + m[2] + " && { pwd -P >| " + quote(filepath.Join(t.tmp, m[4])) + " || :; }", nil
}

func (t *tempFiles) unknown() error {
	return fmt.Errorf("the command is wrapped in a way this version doesn't know, naming %s, which the sandbox denies, so its exit code could be false (factory#146)", t.denied)
}

// moveEnv returns env with a TMPDIR and TMPPREFIX in the denied folder moved
// to t.tmp, and whether TMPDIR was.
func (t *tempFiles) moveEnv(env []string) (out []string, denied bool) {
	out = make([]string, 0, len(env))
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		if s := t.spelling(v); s != "" && (k == "TMPDIR" || k == "TMPPREFIX") {
			denied = denied || k == "TMPDIR"
			kv = k + "=" + t.tmp + strings.TrimPrefix(v, s)
		}
		out = append(out, kv)
	}
	return out, denied
}

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
