// Package sessioncheck is `factory session-check`, the fresh-session
// precondition behind scripts/session-check.sh (factory#102, ADR-001 D7 item
// 3). It keeps the script's contract (ADR-001 D2): the same arguments, the
// same messages on the same streams, and the exit codes 0 fresh, 1 not
// provably fresh, 2 usage or unreadable input; `factory` adds 3 for a refused
// pin (ADR-001 D5).
//
// Two reads differ from the shell script on purpose (factory#102):
//   - Q1, D2 (a): a field's value ends at the next **Label:** on its line, so a
//     field after an unbackticked Ran in session id is never read as the id;
//   - Q3: the manifest's frontmatter is decoded as YAML (ADR-001 D4), so an
//     execute entry with no entered reads as none, never an earlier entry's.
//
// The YAML reading is accepted only in the canonical form the shell read: a
// manifest whose execute entries the shell's line reading would read
// differently is refused with exit 2 (review attempt 2 I-1 a; ADR-001 D4
// v1.3). Every file is read through shconfig.CheckText, the config reader's
// pre-parse check, before any field is read (review attempt 3 F1 a).
package sessioncheck

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/continuation"
	"github.com/ae-lexs/ai-software-factory/internal/shconfig"
	"github.com/ae-lexs/ai-software-factory/internal/yamlio"
)

// Exit codes (scripts/session-check.sh's contract, ADR-001 D2).
const (
	Fresh    = 0
	NotFresh = 1
	Usage    = 2
)

// Env reads the environment (the caller passes os.Getenv's equivalent).
type Env interface {
	Getenv(key string) string
}

// Help is the contract scripts/session-check.sh documented, moved here by
// ADR-001 D2 (v1.1).
const Help = `factory session-check (scripts/session-check.sh): a run must not happen in the
session that ran the previous one (templates/compiled-prompt.md, Ran in session).

Usage: session-check.sh PREVIOUS_PROMPT [CURRENT_SESSION_ID]
       session-check.sh --attempt MANIFEST [CURRENT_SESSION_ID]
  PREVIOUS_PROMPT     the stored prompt of the previous run, or none for the
                      first run of a chain
  --attempt MANIFEST  at the start of an execute attempt (#41 D2), right after
                      its prompt is written: the attempt's prompt is the newest
                      prompt-execute-<n>.md in the manifest's folder (highest n,
                      read as a number). It must record this session, its Stage
                      entered must be the entered of the manifest's last execute
                      entry, and the prompt before it (the next lower number),
                      if there is one, must be text and record a session: this
                      one (a continuation: attempt 2 runs in the same session,
                      execute rule 7, #188) or another. A name
                      with no number, a non-regular file, a duplicate number or
                      no prompt refuses with a message.
                      Inside factory run (the newest prompt's **Continues:**
                      names a prompt, or this session has a run (attempt)
                      execute row in the manifest) a same-session previous
                      prompt passes only when Continues names it exactly, it
                      ran in this session, and the log between the two Stage
                      entered times holds: this session's run (attempt)
                      execute row; after it a review row from another session
                      that ended outcome=exit:0; a reopen to execute after
                      that; no row going to spec; and a last run (iteration)
                      row with repeated=[], no kind other and moved=yes
                      (execute rule 7 b, factory#141 D4). Continues on the
                      first prompt refuses. A log row that can't be read is
                      exit 2.
  CURRENT_SESSION_ID  defaults to $FACTORY_SESSION_ID, then $CLAUDE_CODE_SESSION_ID

The field (#41 D1 a; #102 D2 a): on the first line holding **Ran in session:**,
the value runs from the label to the next **Label:** on that line, or the
line's end; the id is the first backticked value in it. Prose before or after
the id is allowed. The placeholder <session id>, or no backticked value,
records no session. Stage entered is read the same way.

The manifest's frontmatter is decoded as YAML; an execute entry with no
entered reads as none (#102 Q3). Only the canonical form is read: each
execute entry is the line "  - name: execute" and its time a bare value on
its "    entered: " line; any other shape (a flow list, other indentation, a
quoted, tagged or anchored value) is refused with exit 2.

Every file is read as text first (#102 review attempt 3 F1): a NUL byte,
invalid UTF-8, or a control character other than tab and newline (a CR
included) anywhere in it is refused before any field is read, naming the
line and column: a prompt with exit 1, a manifest with exit 2.

Exit 0: different session (or no previous run; or, with --attempt, a
continuation). Exit 1: same session (without --attempt), the
previous prompt records no session or is not text, or (--attempt) the attempt's own prompt is
missing, ran in another session, or is not tied to the current execute entry,
or the prompts can't be listed. Exit 2: usage, an unreadable file, an
unreadable, empty, malformed, non-text or non-canonical manifest, no current session id, or a lone
help word (-h, --help, help: this text, exit 2). Exit 3 (factory): the clone's
pin differs from this binary's.
`

const usageLine = "usage: session-check.sh PREVIOUS_PROMPT|none [CURRENT_SESSION_ID] | --attempt MANIFEST [CURRENT_SESSION_ID]\n"

// Placeholders the template leaves in an unfilled prompt.
const (
	sessionPlaceholder   = "<session id>"
	enteredPlaceholder   = "<stage entered>"
	continuesPlaceholder = "<continued prompt, or none>"
)

// ErrUnreadable is returned when a file can't be read as a regular file.
var ErrUnreadable = errors.New("cannot read")

// ErrNoFrontmatter is returned when a manifest doesn't open with ---.
var ErrNoFrontmatter = errors.New("no frontmatter")

// ErrNotCanonical is returned when a manifest's stages are not in the canonical
// form: the YAML reading and main's line reading disagree (#102 review attempt
// 2 I-1 a).
var ErrNotCanonical = errors.New("not in the canonical form")

// labelRE matches any **Label:** on a line: where a field's value ends (D2 a).
var labelRE = regexp.MustCompile(`\*\*[^*]+:\*\*`)

// IsHelp reports whether args ask for the help text.
func IsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help")
}

// Field returns a prompt's field from its content: on the first line holding
// **label:**, the text up to the next **Label:** on that line (or the line's
// end), and in it the first backticked value. It returns "" when there is no
// such line, no backticked value in the field, or the value is placeholder.
func Field(content, label, placeholder string) string {
	tag := "**" + label + ":**"
	for _, line := range strings.Split(content, "\n") {
		i := strings.Index(line, tag)
		if i < 0 {
			continue
		}
		after := line[i+len(tag):]
		if loc := labelRE.FindStringIndex(after); loc != nil {
			after = after[:loc[0]]
		}
		return backticked(after, placeholder)
	}
	return ""
}

// backticked returns the first backticked value in s: the text between its
// first backtick and the next one, "" when that is empty, missing or the
// placeholder (the shell's sed 's/^[^`]*`([^`]+)`.*$/\1/').
func backticked(s, placeholder string) string {
	open := strings.IndexByte(s, '`')
	if open < 0 {
		return ""
	}
	rest := s[open+1:]
	end := strings.IndexByte(rest, '`')
	if end <= 0 {
		return ""
	}
	if v := rest[:end]; v != placeholder {
		return v
	}
	return ""
}

// readRegular reads a regular file, or returns ErrUnreadable.
func readRegular(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("%w %s: %w", ErrUnreadable, path, err)
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("%w %s: not a regular file", ErrUnreadable, path)
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the path is the prompt or manifest the caller names
	if err != nil {
		return "", fmt.Errorf("%w %s: %w", ErrUnreadable, path, err)
	}
	return string(b), nil
}

// ErrNotText is returned when a file holds a NUL byte, invalid UTF-8 or a
// control character other than tab and newline (CR included).
var ErrNotText = errors.New("can't be read as text")

// readText reads a regular file and refuses it, before any field is read,
// when shconfig.CheckText (the config reader's pre-parse check) does: every
// prompt and manifest this check reads goes through it (#102 review attempt
// 3 F1 (a), closed as a class, Alexis 2026-12-10; K1: accept only the shapes
// you know). Main's shell reader refused a NUL byte (grep: "Binary file
// matches") and invalid UTF-8 (BSD sed: "illegal byte sequence"; awk:
// "multibyte conversion failure") only where its tools tripped on them;
// this refuses the class wherever it is in the file.
func readText(path string) (string, error) {
	s, err := readRegular(path)
	if err != nil {
		return "", err
	}
	if err := shconfig.CheckText(filepath.Base(path), []byte(s)); err != nil {
		return "", fmt.Errorf("%w: %w", ErrNotText, err)
	}
	return s, nil
}

// Prompt is one numbered compiled prompt in a work item's folder.
type Prompt struct {
	N    int
	Path string
}

// ListPrompts lists dir's prompt-<stage>-<n>.md sorted by n read as a number,
// refusing as scripts/lib/prompts.sh does (#41 review attempt 2 N1): dir not a
// readable folder, a name with no number, a non-regular file, or two files
// for one number. The error's text is the message to print.
func ListPrompts(dir, stage string) ([]Prompt, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("prompts: %s is not a readable folder; can't list its prompts", dir)
	}
	prefix := "prompt-" + stage + "-"
	numRE := regexp.MustCompile(`^[0-9]{1,9}$`)
	var out []Prompt
	for _, e := range entries {
		name := e.Name()
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, ".md") || len(name) < len(prefix)+len(".md") {
			continue
		}
		b := strings.TrimSuffix(strings.TrimPrefix(name, prefix), ".md")
		if !numRE.MatchString(b) {
			return nil, fmt.Errorf("prompts: %s in %s is not a numbered prompt (prompt-%s-<n>.md); rename or move it", name, dir, stage)
		}
		p := dir + "/" + name // as the shell prints it: dirname, then the name
		st, err := os.Stat(p)
		if err != nil || !st.Mode().IsRegular() {
			return nil, fmt.Errorf("prompts: %s in %s is not a regular file; move it", name, dir)
		}
		n, err := strconv.Atoi(b)
		if err != nil {
			return nil, fmt.Errorf("prompts: %s in %s is not a numbered prompt (prompt-%s-<n>.md); rename or move it", name, dir, stage)
		}
		out = append(out, Prompt{N: n, Path: p})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].N < out[j].N })
	for i := 1; i < len(out); i++ {
		if out[i].N == out[i-1].N {
			return nil, fmt.Errorf("prompts: More than one prompt-%s file for number %d in %s; can't tell which is the newest", stage, out[i].N, dir)
		}
	}
	return out, nil
}

// manifest is the part of a manifest's frontmatter the check reads.
type manifest struct {
	Stages []struct {
		Name    string `yaml:"name"`
		Entered string `yaml:"entered"`
	} `yaml:"stages"`
}

// frontmatter returns the text between a manifest's opening --- line and the
// next --- line, or ErrNoFrontmatter.
func frontmatter(content string) (string, error) {
	lines := strings.Split(content, "\n")
	if len(lines) == 0 || lines[0] != "---" {
		return "", ErrNoFrontmatter
	}
	for i := 1; i < len(lines); i++ {
		if lines[i] == "---" {
			return strings.Join(lines[1:i], "\n"), nil
		}
	}
	return "", ErrNoFrontmatter
}

// executeEntries returns the number of execute entries in a manifest and the
// entered of the last one ("" when it has none: no carry-over, #102 Q3).
func executeEntries(content string) (count int, entered string, err error) {
	fm, err := frontmatter(content)
	if err != nil {
		return 0, "", err
	}
	var m manifest
	if err := yamlio.Decode([]byte(fm), &m); err != nil {
		return 0, "", fmt.Errorf("frontmatter is not valid YAML: %w", err)
	}
	for _, s := range m.Stages {
		if s.Name == "execute" {
			count++
			entered = s.Entered
		}
	}
	// #102 review attempt 2 I-1 (a), Alexis via the orchestrator, 2026-12-10:
	// accept only the canonical form factory-new and manifest.sh write (K1,
	// #107). The YAML reading must agree with the line reading main's shell
	// reader did; any shape where they differ (a flow list, other indentation,
	// a quoted, tagged or anchored value, a key out of order, a CR) is refused.
	lc, le := canonicalLines(fm)
	if lc != count || !sameEntered(le, entered) {
		return 0, "", ErrNotCanonical
	}
	return count, entered, nil
}

// canonicalLines reads a manifest's frontmatter the way main's shell reader
// did (scripts/session-check.sh before #102): an execute entry is the exact
// line "  - name: execute"; its entered is the second blank-separated field of
// the first "    entered: " line before the next "  - name: " line. Unlike
// main, the entered of an entry without one is "", never an earlier entry's
// (no carry-over, #102 Q3).
func canonicalLines(fm string) (count int, entered string) {
	in := false
	for _, line := range strings.Split(fm, "\n") {
		switch {
		case line == "  - name: execute":
			count++
			entered, in = "", true
		case strings.HasPrefix(line, "  - name: "):
			in = false
		case in && strings.HasPrefix(line, "    entered: "):
			f := strings.FieldsFunc(line, func(r rune) bool { return r == ' ' || r == '\t' })
			if len(f) > 1 {
				entered = f[1]
			}
			in = false
		}
	}
	return count, entered
}

// sameEntered reports whether the line reading and the YAML reading of an
// entered agree. A YAML null (null, ~) decodes to "", as no entered does.
func sameEntered(line, yaml string) bool {
	if yaml == "" {
		return line == "" || line == "null" || line == "~"
	}
	return line == yaml
}

type checker struct {
	cur            string
	stdout, stderr io.Writer
}

// checkPrev is the check against a previous prompt: Fresh, NotFresh or Usage.
func (c checker) checkPrev(prev string) int { return c.checkPrevMode(prev, false) }

// checkPrevMode is checkPrev; with continuation (--attempt, #188) a previous
// execute prompt that ran in this session passes: attempt 2 runs in the same
// session (rule 7, Alexis 2026-12-11). It must still record a session and be
// text.
func (c checker) checkPrevMode(prev string, continuation bool) int {
	content, err := readText(prev)
	if errors.Is(err, ErrNotText) {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s %v, so a fresh session can't be proven.\n", prev, err)
		return NotFresh
	}
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: cannot read %s\n", prev)
		return Usage
	}
	recorded := Field(content, "Ran in session", sessionPlaceholder)
	if recorded == "" {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s records no session (no 'Ran in session' id), so a fresh session can't be proven.\n", prev)
		return NotFresh
	}
	if recorded == c.cur && continuation {
		fmt.Fprintf(c.stdout, "session-check: continuation (previous %s ran in this session; execute rule 7, #188)\n", recorded)
		return Fresh
	}
	if recorded == c.cur {
		fmt.Fprintf(c.stderr, "session-check: FAILED. This is session %s, which ran the previous run (%s). Start a fresh session.\n", c.cur, prev)
		return NotFresh
	}
	fmt.Fprintf(c.stdout, "session-check: fresh (previous %s, current %s)\n", recorded, c.cur)
	return Fresh
}

// Run is `factory session-check ARGS`; it returns the exit code.
func Run(ctx context.Context, args []string, env Env, stdout, stderr io.Writer) int {
	if IsHelp(args) {
		// #102 review N1, I5: the help text, with the usage code. Exit 0 is
		// "fresh", so a lone help word must never return it.
		fmt.Fprint(stdout, Help)
		return Usage
	}
	if err := ctx.Err(); err != nil {
		fmt.Fprintf(stderr, "session-check: %v\n", err)
		return Usage
	}
	attempt := false
	if len(args) >= 1 && args[0] == "--attempt" {
		attempt = true
		args = args[1:]
	}
	if len(args) < 1 || len(args) > 2 {
		fmt.Fprint(stderr, usageLine)
		return Usage
	}
	target := args[0]
	cur := ""
	if len(args) == 2 {
		cur = args[1]
	}
	if cur == "" {
		cur = env.Getenv("FACTORY_SESSION_ID")
	}
	if cur == "" {
		cur = env.Getenv("CLAUDE_CODE_SESSION_ID")
	}
	if cur == "" {
		fmt.Fprintln(stderr, "session-check: no current session id (pass it, or set FACTORY_SESSION_ID)")
		return Usage
	}
	c := checker{cur: cur, stdout: stdout, stderr: stderr}
	if !attempt {
		if target == "none" {
			fmt.Fprintf(stdout, "session-check: first run of the chain; current session %s\n", cur)
			return Fresh
		}
		return c.checkPrev(target)
	}
	return c.attempt(target)
}

// splitDirname splits p as POSIX dirname and basename do, by text alone:
// trailing slashes dropped, the folder cut at the last slash ("." when there
// is none, "/" at the root). It never cleans: "lnk/../m/x" gives "lnk/../m".
// A path ending in a slash, or with no name, is refused (ok false).
func splitDirname(p string) (dir, base string, ok bool) {
	if p == "" || strings.HasSuffix(p, "/") {
		return "", "", false
	}
	i := strings.LastIndexByte(p, '/')
	if i < 0 {
		return ".", p, true
	}
	dir = strings.TrimRight(p[:i], "/")
	if dir == "" {
		dir = "/"
	}
	return dir, p[i+1:], true
}

// resolveAttempt resolves the --attempt path's folder once through the OS and
// returns the manifest path and the prompt folder, both taken from that one
// resolution (#102 re-check S1, Alexis 2026-12-10, issuecomment-7611533516).
// filepath.Dir cleans ".." as text, while the kernel applies ".." after
// following a symlink: for lnk/../m/manifest.md with lnk -> deep/x the kernel
// opens deep/m/manifest.md, and main's dirname, which keeps the "..", lists
// the prompts in deep/m too. So the folder is never cleaned before the OS
// reads it: it is resolved with filepath.EvalSymlinks, which follows each
// symlink before applying the ".." after it. The last element is not resolved:
// a manifest that is itself a symlink is followed when it is opened, and its
// prompts come from the link's folder, as main's dirname gives them. A folder
// that doesn't resolve is unreadable (K1).
func resolveAttempt(target string) (manifestPath, dir string, err error) {
	d, base, ok := splitDirname(target)
	if !ok {
		return "", "", fmt.Errorf("%w %s: not a file path", ErrUnreadable, target)
	}
	rd, err := filepath.EvalSymlinks(d)
	if err != nil {
		return "", "", fmt.Errorf("%w %s: %w", ErrUnreadable, d, err)
	}
	if rd == "/" {
		return "/" + base, rd, nil
	}
	return rd + "/" + base, rd, nil
}

// attempt is --attempt MANIFEST.
func (c checker) attempt(target string) int {
	manifestPath, dir, err := resolveAttempt(target)
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: cannot read %s\n", target)
		return Usage
	}
	content, err := readText(manifestPath)
	if errors.Is(err, ErrNotText) {
		fmt.Fprintf(c.stderr, "session-check: %s %v; refused\n", target, err)
		return Usage
	}
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: cannot read %s\n", target)
		return Usage
	}
	if content == "" {
		fmt.Fprintf(c.stderr, "session-check: %s is empty; an attempt starts in execute\n", target)
		return Usage
	}
	n, entered, err := executeEntries(content)
	if err != nil {
		switch {
		case errors.Is(err, ErrNoFrontmatter):
			fmt.Fprintf(c.stderr, "session-check: %s has no execute entry; an attempt starts in execute\n", target)
		case errors.Is(err, ErrNotCanonical):
			fmt.Fprintf(c.stderr, "session-check: %s is not in the canonical form: its stages must be the block list factory-new and manifest.sh write (\"  - name: execute\" entries, a bare \"    entered: \" time); refused\n", target)
		default:
			fmt.Fprintf(c.stderr, "session-check: %s can't be read as a manifest: %v\n", target, err)
		}
		return Usage
	}
	if n < 1 {
		fmt.Fprintf(c.stderr, "session-check: %s has no execute entry; an attempt starts in execute\n", target)
		return Usage
	}
	list, err := ListPrompts(dir, "execute")
	if err != nil {
		fmt.Fprintln(c.stderr, err)
		fmt.Fprintf(c.stderr, "session-check: FAILED. The prompts in %s can't be read as prompt-execute-<n>.md (above); fix the folder, then run this check.\n", dir)
		return NotFresh
	}
	if entered == "" {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s's last execute entry has no entered time; can't tie a prompt to it.\n", target)
		return NotFresh
	}
	if len(list) == 0 {
		fmt.Fprintf(c.stderr, "session-check: FAILED. No compiled prompt in %s; write prompt-execute-1.md with scripts/factory-new.sh compiled-prompt, fill its Ran in session, then run this check.\n", dir)
		return NotFresh
	}
	own := list[len(list)-1]
	ownContent, err := readText(own.Path)
	if errors.Is(err, ErrNotText) {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s (the newest prompt) %v, so this attempt's session can't be proven.\n", own.Path, err)
		return NotFresh
	}
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: cannot read %s\n", own.Path)
		return Usage
	}
	mine := Field(ownContent, "Ran in session", sessionPlaceholder)
	if mine == "" {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s (the newest prompt) records no session; fill its Ran in session field with this session (%s), then run this check.\n", own.Path, c.cur)
		return NotFresh
	}
	if mine != c.cur {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s (the newest prompt) already ran in session %s; this attempt (session %s) needs a new compiled prompt (prompt-execute-%d.md, scripts/factory-new.sh compiled-prompt).\n", own.Path, mine, c.cur, own.N+1)
		return NotFresh
	}
	tied := Field(ownContent, "Stage entered", enteredPlaceholder)
	if tied != entered {
		shown := tied
		if shown == "" {
			shown = "none"
		}
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s (the newest prompt) has Stage entered '%s', but the current execute entry was entered %s; this attempt needs a new compiled prompt (prompt-execute-%d.md, scripts/factory-new.sh compiled-prompt, written after the execute entry opens).\n", own.Path, shown, entered, own.N+1)
		return NotFresh
	}
	cont := Field(ownContent, "Continues", continuesPlaceholder)
	if cont == "none" {
		cont = ""
	}
	if len(list) > 1 {
		return c.continuation(content, ownContent, list[len(list)-2], own, cont)
	}
	if cont != "" {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s (the newest prompt) says Continues: %s, but it is the first prompt of execute.\n", own.Path, cont)
		return NotFresh
	}
	fmt.Fprintf(c.stdout, "session-check: first prompt of execute, %s in session %s\n", filepath.Base(own.Path), c.cur)
	return Fresh
}

// continuation is --attempt's check of the previous prompt (factory#141 D4,
// rule 7 b). An attempt inside `factory run` (its prompt names the previous
// one in **Continues:**, or the previous attempt ran as a coordinator child in
// this session, a run (attempt) execute row with this session) continues only
// on the coordinator's record (continuation.Proven); every other same-session
// case there is refused. A hand session keeps rule 7 (a): the previous prompt
// may have run in this session (#188).
func (c checker) continuation(manifest, ownContent string, prev, own Prompt, cont string) int {
	rows, err := clock.Rows([]byte(manifest))
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: the manifest's log can't be read: %v; refused\n", err)
		return Usage
	}
	atts, err := continuation.Attempts(rows)
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: the manifest's log can't be read: %v; refused\n", err)
		return Usage
	}
	// A fresh child (the previous prompt ran in another session) is the plain
	// rule 6 case, even though run-attempt has already written its own
	// run (attempt) row (review 1 F1). Only a same-session previous prompt can
	// be a coordinator continuation.
	prevSession := ""
	if pc, perr := readText(prev.Path); perr == nil {
		prevSession = Field(pc, "Ran in session", sessionPlaceholder)
	}
	child := false
	for _, a := range atts {
		if a.Stage == "execute" && a.Session == c.cur {
			child = true
		}
	}
	if cont == "" && (!child || prevSession != c.cur) {
		return c.checkPrevMode(prev.Path, true)
	}
	want := strings.TrimSuffix(filepath.Base(prev.Path), ".md")
	if cont == "" {
		fmt.Fprintf(c.stderr, "session-check: FAILED. Session %s ran an execute attempt of this item as a factory run child, and %s has no Continues field; inside factory run a continuation names its previous prompt (Continues: %s) and needs the coordinator's record (execute rule 7 b, factory#141 D4).\n", c.cur, own.Path, want)
		return NotFresh
	}
	if cont != want {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s says Continues: %s, but the previous prompt is %s.\n", own.Path, cont, want)
		return NotFresh
	}
	prevContent, err := readText(prev.Path)
	if err != nil {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s (the previous prompt) can't be read as text (%v), so the continuation can't be proven.\n", prev.Path, err)
		return NotFresh
	}
	if ran := Field(prevContent, "Ran in session", sessionPlaceholder); ran != c.cur {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s says Continues: %s, but that prompt ran in session %q, not this one (%s); a continuation is the same session.\n", own.Path, cont, ran, c.cur)
		return NotFresh
	}
	pe, perr := time.Parse(time.RFC3339, Field(prevContent, "Stage entered", enteredPlaceholder))
	oe, oerr := time.Parse(time.RFC3339, Field(ownContent, "Stage entered", enteredPlaceholder))
	if perr != nil || oerr != nil {
		fmt.Fprintf(c.stderr, "session-check: FAILED. The Stage entered of %s or %s is not an RFC 3339 time, so the window between the attempts can't be read.\n", prev.Path, own.Path)
		return NotFresh
	}
	if err := continuation.Proven(rows, c.cur, pe, oe); err != nil {
		fmt.Fprintf(c.stderr, "session-check: FAILED. %s can't continue %s in session %s: %v (execute rule 7 b, factory#141 D4).\n", own.Path, cont, c.cur, err)
		return NotFresh
	}
	fmt.Fprintf(c.stdout, "session-check: continuation (%s continues %s in session %s; the coordinator's record shows a review in another session between them; execute rule 7 b)\n", filepath.Base(own.Path), cont, c.cur)
	return Fresh
}
