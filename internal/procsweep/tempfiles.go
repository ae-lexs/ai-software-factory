package procsweep

import (
	"fmt"
	"os"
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
	if fi, err := os.Stat(t.tmp); !filepath.IsAbs(t.tmp) || err != nil || !fi.IsDir() { //nolint:gosec // G703: the temp folder run-attempt made, named in the wrapper it wrote
		return nil, nil, fmt.Errorf("the temp folder %q is not an absolute path to a folder", t.tmp)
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

func (t *tempFiles) names(s string) bool {
	return strings.Contains(s, t.denied) || strings.Contains(s, strings.TrimPrefix(t.denied, "/private"))
}

// cwdTail is the wrapper's last step: the folder the command ended in, written
// to a file. Joined by &&, it runs only after a command that succeeded, and
// its own failure became the call's exit code.
var cwdTail = regexp.MustCompile(` && pwd -P >\| (/[^\s'"]*)/(cwd-[0-9A-Za-z]+)\s*$`)

// apply returns env and cmd with the shell's temp files moved to t.tmp. It
// changes only the wrapper around the command, never the command. A command
// whose TMPDIR is not the denied folder (a hook's) is left as it is. A wrapper
// that still names the denied folder afterwards is one this code doesn't know:
// it could give a false exit code, so it is an error and nothing is run (K1).
func (t *tempFiles) apply(env []string, cmd string) ([]string, string, error) {
	d := ""
	out := make([]string, 0, len(env))
	for _, kv := range env {
		k, v, _ := strings.Cut(kv, "=")
		if s := t.spelling(v); s != "" && (k == "TMPDIR" || k == "TMPPREFIX") {
			if k == "TMPDIR" {
				d = s
			}
			kv = k + "=" + t.tmp + strings.TrimPrefix(v, s)
		}
		out = append(out, kv)
	}
	if d == "" {
		return env, cmd, nil
	}
	body, tail := cmd, ""
	if m := cwdTail.FindStringSubmatchIndex(cmd); m != nil && t.spelling(cmd[m[2]:m[3]]) == cmd[m[2]:m[3]] {
		body = cmd[:m[0]]
		// "|| :" so that no failure to write this file is the command's.
		tail = " && { pwd -P >| " + quote(filepath.Join(t.tmp, cmd[m[4]:m[5]])) + " || :; }"
	}
	// The set-up is what comes before the command, which is eval's one word.
	head, rest := body, ""
	if i := strings.Index(body, "&& eval "); i >= 0 {
		head, rest = body[:i], body[i:]
	}
	head = strings.Replace(head, "export TMPDIR="+d+" ", "export TMPDIR="+quote(t.tmp)+" ", 1)
	if t.names(head) || (tail == "" && t.names(lastLine(rest))) {
		return nil, "", fmt.Errorf("the command is wrapped in a way this version doesn't know, naming %s, which the sandbox denies, so its exit code could be false (factory#146)", d)
	}
	return out, head + rest + tail, nil
}

func lastLine(s string) string { return s[strings.LastIndexByte(s, '\n')+1:] }

func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
