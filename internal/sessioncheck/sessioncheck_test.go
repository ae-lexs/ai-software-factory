package sessioncheck

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

func TestField(t *testing.T) {
	const ph = "<session id>"
	cases := []struct {
		name, content, want string
	}{
		{name: "bare backticked id", content: "**Ran in session:** `aaaa-1111`\n", want: "aaaa-1111"},
		{name: "prose before the id (#41 D1)", content: "**Ran in session:** a subagent of `aaaa-1111`, given only the spec\n", want: "aaaa-1111"},
		{name: "prose after the id", content: "**Ran in session:** `bbbb-2222` (resumed after a checkpoint)\n", want: "bbbb-2222"},
		{name: "two ids: the first after the label", content: "**Previous:** `cccc-3333` · **Ran in session:** `bbbb-2222`, then `dddd-4444`\n", want: "bbbb-2222"},
		{name: "placeholder records none", content: "**Ran in session:** `<session id>`\n", want: ""},
		{name: "no backticked value", content: "**Ran in session:** not recorded\n", want: ""},
		{name: "no field", content: "# Prompt\n\nx\n", want: ""},
		{name: "empty backticks", content: "**Ran in session:** `` x\n", want: ""},
		{name: "Q1 E1: field after an unbackticked id is not read", content: "**Previous:** `none` · **Ran in session:** abc-123 · **Stage entered:** `2026-01-01T00:00:00Z`\n", want: ""},
		{name: "Q1 E2: same, this session's id unbackticked", content: "**Ran in session:** fx-session · **Stage entered:** `2026-01-01T00:00:00Z`\n", want: ""},
		{name: "D2 a: backticked id before the next field", content: "**Ran in session:** `bbbb-2222` · **Stage entered:** `2026-01-01T00:00:00Z`\n", want: "bbbb-2222"},
		{name: "D2 a: a backtick pair across the next label", content: "**Ran in session:** `bbbb · **Stage entered:** x`\n", want: ""},
		{name: "first line with the label only", content: "**Ran in session:** none here\n**Ran in session:** `late`\n", want: ""},
		{name: "CRLF line: id read, CR outside the backticks", content: "**Ran in session:** `aaaa-1111`\r\n", want: "aaaa-1111"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Field(c.content, "Ran in session", ph); got != c.want {
				t.Fatalf("Field = %q, want %q", got, c.want)
			}
		})
	}
	if got := Field("**Ran in session:** `x` · **Stage entered:** `2026-12-05T01:00:00Z`\n", "Stage entered", "<stage entered>"); got != "2026-12-05T01:00:00Z" {
		t.Fatalf("Stage entered = %q", got)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func prompt(session, entered string) string {
	s := "# Fixture\n\n**Prompt id:** `p-1` · **Stage:** execute\n**Ran in session:** `" + session + "`\n"
	if entered != "" {
		s += "**Stage entered:** `" + entered + "`\n"
	}
	return s + "\n## Goal\n\nx\n"
}

func manifestWith(entries ...string) string {
	s := "---\ntype: manifest\nschema_version: 1\nid: 7\nstage: execute\nstages:\n"
	for _, e := range entries {
		s += e
	}
	return s + "---\n\n# Work item\n"
}

func exec(entered string) string {
	if entered == "" {
		return "  - name: execute\n    left: null\n"
	}
	return "  - name: execute\n    entered: " + entered + "\n    left: null\n    gate_evidence: null\n"
}

const e1, e2 = "2026-12-05T01:00:00Z", "2026-12-05T02:00:00Z"

// #102 review attempt 2 I-1 (a), Alexis via the orchestrator, 2026-12-10:
// --attempt reads only the canonical form factory-new and manifest.sh write
// (K1, #107). Every shape main's line reader refuses and a YAML reading
// alone would accept is refused with exit 2, the newest prompt in this
// session (so exit 0 would be the fail-open). FuzzAttempt seeds from it.
var nonCanonical = []struct{ name, stages string }{
	{"flow-list stages", "stages: [{name: execute, entered: " + e1 + "}]\n"},
	{"entries indented 4 spaces", "stages:\n    - name: execute\n      entered: " + e1 + "\n"},
	{"quoted name", "stages:\n  - name: \"execute\"\n    entered: " + e1 + "\n"},
	{"single-quoted name", "stages:\n  - name: 'execute'\n    entered: " + e1 + "\n"},
	{"entries indented 0 spaces", "stages:\n- name: execute\n  entered: " + e1 + "\n"},
	{"flow-map entry", "stages:\n  - {name: execute, entered: " + e1 + "}\n"},
	{"name not the first key", "stages:\n  - entered: " + e1 + "\n    name: execute\n"},
	{"comment after the name", "stages:\n  - name: execute # c\n    entered: " + e1 + "\n"},
	{"trailing space after the name", "stages:\n  - name: execute \n    entered: " + e1 + "\n"},
	{"tab after name:", "stages:\n  - name:\texecute\n    entered: " + e1 + "\n"},
	{"tagged name", "stages:\n  - name: !!str execute\n    entered: " + e1 + "\n"},
	{"quoted name key", "stages:\n  - \"name\": execute\n    entered: " + e1 + "\n"},
	{"explicit name key", "stages:\n  - ? name\n    : execute\n    entered: " + e1 + "\n"},
	{"anchored entry", "stages:\n  - &i\n    name: execute\n    entered: " + e1 + "\n"},
	{"anchored name key", "stages:\n  - &i name: execute\n    entered: " + e1 + "\n"},
	{"tagged entry", "stages:\n  - !!map\n    name: execute\n    entered: " + e1 + "\n"},
	{"entry as an alias", "base: &b\n  name: execute\n  entered: " + e1 + "\nstages:\n  - *b\n"},
	{"entry through a merge key", "base: &b\n  name: execute\n  entered: " + e1 + "\nstages:\n  - <<: *b\n"},
	{"double-quoted entered (I5 row 8)", "stages:\n  - name: execute\n    entered: \"" + e1 + "\"\n"},
	{"single-quoted entered (I5 row 8)", "stages:\n  - name: execute\n    entered: '" + e1 + "'\n"},
	{"tagged entered", "stages:\n  - name: execute\n    entered: !!str " + e1 + "\n"},
	{"block-scalar entered", "stages:\n  - name: execute\n    entered: |\n      " + e1 + "\n"},
	{"tab after entered:", "stages:\n  - name: execute\n    entered:\t" + e1 + "\n"},
	{"quoted entered key", "stages:\n  - name: execute\n    \"entered\": " + e1 + "\n"},
	{"entered over two lines", "stages:\n  - name: execute\n    entered: " + e1 + "\n      more\n"},
	{"a second, quoted execute entry", "stages:\n  - name: execute\n    entered: " + e2 + "\n  - name: \"execute\"\n    entered: " + e1 + "\n"},
	{"an execute entry outside stages", "stages:\n  - name: execute\n    entered: " + e1 + "\nother:\n  - name: execute\n    entered: " + e2 + "\n"},
}

// #102 review attempt 3 F1 (a), closed as a class (Alexis, 2026-12-10): every
// file the check reads goes through shconfig.CheckText, the config reader's
// pre-parse check, before any field is read. A prompt that is not text is
// refused with exit 1, as main refuses it (grep: "Binary file matches"; BSD
// sed: "illegal byte sequence"); a manifest with exit 2, as main refuses
// invalid UTF-8 in one (awk: "multibyte conversion failure"). Each shape is
// refused where main accepted it too (NUL or a control character in a
// manifest, CR anywhere): the class, not only the instances main happened to
// refuse.
var notText = []struct{ name, text string }{
	{"a NUL byte elsewhere", "# Fixture\x00\n"},
	{"a NUL byte on the id line", "**Ran in session:** `aaaa-1111`\x00\n"},
	{"invalid UTF-8 on the id line", "**Ran in session:** `aaaa-1111` \xff\n"},
	{"invalid UTF-8 in the id", "**Ran in session:** `aaaa-1111\xff`\n"},
	{"invalid UTF-8 elsewhere", "# Fixture \xc3\n"},
	{"a C0 control character", "# Fixture \x01\n"},
	{"DEL", "# Fixture \x7f\n"},
	{"a CR (CRLF line ends)", "# Fixture\r\n"},
}

func TestRun(t *testing.T) {
	d := t.TempDir()
	write(t, d+"/same.md", prompt("aaaa-1111", ""))
	write(t, d+"/q1.md", "**Ran in session:** fx-session · **Stage entered:** `2026-01-01T00:00:00Z`\n")
	// --attempt fixtures.
	write(t, d+"/a1/manifest.md", manifestWith(exec(e1)))
	write(t, d+"/a1/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/a2/manifest.md", manifestWith(exec(e1)))
	write(t, d+"/a3/manifest.md", manifestWith(exec(e1), exec(e2)))
	write(t, d+"/a3/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/a3/prompt-execute-2.md", prompt("bbbb-2222", e2))
	// #188: attempt 2 in the session that ran attempt 1 (rule 7, Alexis 2026-12-11).
	write(t, d+"/cont/manifest.md", manifestWith(exec(e1), exec(e2)))
	write(t, d+"/cont/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/cont/prompt-execute-2.md", prompt("aaaa-1111", e2))
	// #188: the prompt before records no session: still refused.
	write(t, d+"/nosess/manifest.md", manifestWith(exec(e1), exec(e2)))
	write(t, d+"/nosess/prompt-execute-1.md", prompt("", e1))
	write(t, d+"/nosess/prompt-execute-2.md", prompt("aaaa-1111", e2))
	write(t, d+"/num/manifest.md", manifestWith(exec(e1)))
	write(t, d+"/num/prompt-execute-2.md", prompt("aaaa-1111", e1))
	write(t, d+"/num/prompt-execute-10.md", prompt("cccc-3333", e1))
	write(t, d+"/q3/manifest.md", manifestWith(exec(e1), "  - name: review\n    entered: "+e2+"\n", exec("")))
	write(t, d+"/q3/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/nofm/manifest.md", "hello world\n")
	write(t, d+"/nofm/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/bad/manifest.md", "---\nstages: [\n---\n")
	write(t, d+"/dupkey/manifest.md", "---\nstages:\n  - name: execute\n    entered: "+e1+"\n    entered: "+e2+"\n---\n")
	write(t, d+"/review/manifest.md", manifestWith("  - name: review\n    entered: "+e1+"\n"))
	write(t, d+"/notes/manifest.md", manifestWith(exec(e1)))
	write(t, d+"/notes/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/notes/prompt-execute-notes.md", "x\n")
	write(t, d+"/dup/manifest.md", manifestWith(exec(e1)))
	write(t, d+"/dup/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, d+"/dup/prompt-execute-01.md", prompt("aaaa-1111", e1))
	write(t, d+"/empty/manifest.md", "")
	write(t, d+"/hello.md", "hello world\n")
	write(t, d+"/tied/manifest.md", manifestWith(exec(e1), exec(e2)))
	write(t, d+"/tied/prompt-execute-1.md", prompt("aaaa-1111", e1))

	// #102 review attempt 2 I-1 (a), Alexis via the orchestrator, 2026-12-10:
	// --attempt reads only the canonical form factory-new and manifest.sh write
	// (K1, #107). Every shape main's line reader refuses and a YAML reading
	// alone would accept is refused with exit 2, the newest prompt in this
	// session (so exit 0 would be the fail-open).
	for i, nc := range nonCanonical {
		dir := d + "/nc" + strconv.Itoa(i)
		write(t, dir+"/manifest.md", "---\ntype: manifest\nid: 7\nstage: execute\n"+nc.stages+"---\n\n# Work item\n")
		write(t, dir+"/prompt-execute-1.md", prompt("aaaa-1111", e1))
	}

	cases := []struct {
		name string
		env  mapEnv
		args []string
		code int
		out  string
	}{
		{name: "first run of a chain", args: []string{"none", "s-1"}, code: 0, out: "first run of the chain"},
		{name: "same session", args: []string{d + "/same.md", "aaaa-1111"}, code: 1, out: "which ran the previous run"},
		{name: "other session", args: []string{d + "/same.md", "zzzz"}, code: 0, out: "fresh (previous aaaa-1111, current zzzz)"},
		{name: "Q1 E2: this session, field after an unbackticked id", args: []string{d + "/q1.md", "fx-session"}, code: 1, out: "records no session"},
		{name: "session id from FACTORY_SESSION_ID", env: mapEnv{"FACTORY_SESSION_ID": "aaaa-1111"}, args: []string{d + "/same.md"}, code: 1},
		{name: "session id from CLAUDE_CODE_SESSION_ID", env: mapEnv{"CLAUDE_CODE_SESSION_ID": "aaaa-1111"}, args: []string{d + "/same.md"}, code: 1},
		{name: "empty argument falls back to the environment", env: mapEnv{"FACTORY_SESSION_ID": "aaaa-1111"}, args: []string{d + "/same.md", ""}, code: 1},
		{name: "no session id", args: []string{d + "/same.md"}, code: 2, out: "no current session id"},
		{name: "unreadable prompt", args: []string{d + "/nope.md", "s"}, code: 2, out: "cannot read"},
		{name: "a folder as the prompt", args: []string{d + "/a1", "s"}, code: 2, out: "cannot read"},
		{name: "no arguments", code: 2, out: "usage"},
		{name: "too many arguments", args: []string{"a", "b", "c"}, code: 2, out: "usage"},
		{name: "--attempt alone", args: []string{"--attempt"}, code: 2, out: "usage"},
		// #102 review N1, I5: help prints the help but exits 2 (usage), never 0,
		// the "fresh" code: a lone help word is not proof of a fresh session.
		{name: "--help", args: []string{"--help"}, code: 2, out: "factory session-check"},
		{name: "-h", args: []string{"-h"}, code: 2, out: "factory session-check"},
		{name: "help", args: []string{"help"}, code: 2, out: "factory session-check"},
		{name: "attempt: first prompt, this session", args: []string{"--attempt", d + "/a1/manifest.md", "aaaa-1111"}, code: 0, out: "first prompt of execute, prompt-execute-1.md"},
		{name: "attempt: prompt ran in another session", args: []string{"--attempt", d + "/a1/manifest.md", "bbbb-2222"}, code: 1, out: "prompt-execute-2.md"},
		{name: "attempt: no prompt", args: []string{"--attempt", d + "/a2/manifest.md", "aaaa-1111"}, code: 1, out: "No compiled prompt"},
		{name: "attempt: second prompt, other session than the first", args: []string{"--attempt", d + "/a3/manifest.md", "bbbb-2222"}, code: 0, out: "fresh (previous aaaa-1111"},
		{name: "attempt: second prompt, same session as the first (#188 continuation)", args: []string{"--attempt", d + "/cont/manifest.md", "aaaa-1111"}, code: 0, out: "continuation (previous aaaa-1111"},
		{name: "attempt: own prompt from another session, continuation or not", args: []string{"--attempt", d + "/cont/manifest.md", "bbbb-2222"}, code: 1, out: "prompt-execute-3.md"},
		{name: "attempt: prompt before records no session (#188 keeps it)", args: []string{"--attempt", d + "/nosess/manifest.md", "aaaa-1111"}, code: 1, out: "records no session"},
		{name: "attempt: 10 is newer than 2", args: []string{"--attempt", d + "/num/manifest.md", "cccc-3333"}, code: 0},
		{name: "Q3 E7: no entered on the last execute entry", args: []string{"--attempt", d + "/q3/manifest.md", "aaaa-1111"}, code: 1, out: "no entered time"},
		{name: "attempt: no frontmatter", args: []string{"--attempt", d + "/nofm/manifest.md", "aaaa-1111"}, code: 2, out: "has no execute entry"},
		{name: "attempt: frontmatter not YAML", args: []string{"--attempt", d + "/bad/manifest.md", "aaaa-1111"}, code: 2, out: "can't be read as a manifest"},
		{name: "attempt: repeated key refused", args: []string{"--attempt", d + "/dupkey/manifest.md", "aaaa-1111"}, code: 2, out: "can't be read as a manifest"},
		{name: "attempt: no execute entry", args: []string{"--attempt", d + "/review/manifest.md", "aaaa-1111"}, code: 2, out: "has no execute entry"},
		{name: "attempt: empty manifest (#101 row 30)", args: []string{"--attempt", d + "/empty/manifest.md", "aaaa-1111"}, code: 2, out: "manifest.md is empty"},
		{name: "a prompt with no field (#101 row 24)", args: []string{d + "/hello.md", "fx-session"}, code: 1, out: "records no session"},
		{name: "attempt: unreadable manifest", args: []string{"--attempt", d + "/nope/manifest.md", "aaaa-1111"}, code: 2, out: "cannot read"},
		{name: "attempt: unnumbered prompt name", args: []string{"--attempt", d + "/notes/manifest.md", "aaaa-1111"}, code: 1, out: "prompt-execute-notes.md"},
		{name: "attempt: duplicate numbers", args: []string{"--attempt", d + "/dup/manifest.md", "aaaa-1111"}, code: 1, out: "More than one"},
		{name: "attempt: newest prompt tied to an earlier entry", args: []string{"--attempt", d + "/tied/manifest.md", "aaaa-1111"}, code: 1, out: "Stage entered"},
	}
	for i, nc := range nonCanonical {
		cases = append(cases, struct {
			name string
			env  mapEnv
			args []string
			code int
			out  string
		}{name: "I-1 refused, same as main: " + nc.name, args: []string{"--attempt", d + "/nc" + strconv.Itoa(i) + "/manifest.md", "aaaa-1111"}, code: 2, out: "not in the canonical form"})
	}
	type runCase = struct {
		name string
		env  mapEnv
		args []string
		code int
		out  string
	}
	for i, nt := range notText {
		dir := d + "/nt" + strconv.Itoa(i)
		write(t, dir+"/prev.md", prompt("aaaa-1111", "")+nt.text)
		write(t, dir+"/own/manifest.md", manifestWith(exec(e1)))
		write(t, dir+"/own/prompt-execute-1.md", prompt("aaaa-1111", e1)+nt.text)
		write(t, dir+"/before/manifest.md", manifestWith(exec(e1), exec(e2)))
		write(t, dir+"/before/prompt-execute-1.md", prompt("aaaa-1111", e1)+nt.text)
		write(t, dir+"/before/prompt-execute-2.md", prompt("bbbb-2222", e2))
		write(t, dir+"/man/manifest.md", manifestWith(exec(e1))+nt.text)
		write(t, dir+"/man/prompt-execute-1.md", prompt("aaaa-1111", e1))
		cases = append(cases,
			runCase{name: "F1 previous prompt not text, other session: " + nt.name, args: []string{dir + "/prev.md", "zzzz"}, code: 1, out: "can't be read as text"},
			runCase{name: "F1 attempt, own prompt not text: " + nt.name, args: []string{"--attempt", dir + "/own/manifest.md", "aaaa-1111"}, code: 1, out: "can't be read as text"},
			runCase{name: "F1 attempt, prompt before not text: " + nt.name, args: []string{"--attempt", dir + "/before/manifest.md", "bbbb-2222"}, code: 1, out: "can't be read as text"},
			runCase{name: "F1 attempt, manifest not text: " + nt.name, args: []string{"--attempt", dir + "/man/manifest.md", "aaaa-1111"}, code: 2, out: "can't be read as text"},
		)
	}
	// The CR shape I-1 refused as non-canonical is now refused before parsing.
	write(t, d+"/crman/manifest.md", "---\ntype: manifest\nid: 7\nstage: execute\nstages:\n  - name: execute\n    entered: "+e1+"\r\n---\n\n# Work item\n")
	write(t, d+"/crman/prompt-execute-1.md", prompt("aaaa-1111", e1))
	cases = append(cases, runCase{name: "I-1 CR after entered, refused before parsing", args: []string{"--attempt", d + "/crman/manifest.md", "aaaa-1111"}, code: 2, out: "can't be read as text"})
	// Variants main's line reader reads the same way as YAML: unchanged.
	same := []struct {
		name, stages string
		code         int
		out          string
	}{
		{"comment after entered", "stages:\n  - name: execute\n    entered: " + e1 + " # c\n", 0, "first prompt of execute"},
		{"spaces before the entered value", "stages:\n  - name: execute\n    entered:    " + e1 + "\n", 0, "first prompt of execute"},
		{"entered: null (I5 row 4)", "stages:\n  - name: execute\n    entered: null\n", 1, "no entered time"},
		{"entered: ~ (I5 row 5)", "stages:\n  - name: execute\n    entered: ~\n", 1, "no entered time"},
	}
	for i, s := range same {
		dir := d + "/same" + strconv.Itoa(i)
		write(t, dir+"/manifest.md", "---\ntype: manifest\nid: 7\nstage: execute\n"+s.stages+"---\n\n# Work item\n")
		write(t, dir+"/prompt-execute-1.md", prompt("aaaa-1111", e1))
		cases = append(cases, struct {
			name string
			env  mapEnv
			args []string
			code int
			out  string
		}{name: "read as main reads it: " + s.name, args: []string{"--attempt", dir + "/manifest.md", "aaaa-1111"}, code: s.code, out: s.out})
	}
	// #102 re-check S1 (Alexis, 2026-12-10, issuecomment-7611533516): a
	// symlink followed by .. in the --attempt path. The kernel resolves
	// lnk/../m through lnk's target (deep/x/.. = deep), so main reads the
	// manifest and lists the prompts in deep/m; cleaning .. as text first
	// would list them in ./m. Each folder's newest prompt ran in its own
	// session, so reading the wrong folder flips both results.
	s1 := d + "/s1"
	write(t, s1+"/deep/x/keep", "")
	write(t, s1+"/deep/m/manifest.md", manifestWith(exec(e1)))
	write(t, s1+"/deep/m/prompt-execute-1.md", prompt("aaaa-1111", e1))
	write(t, s1+"/m/manifest.md", manifestWith(exec(e1)))
	write(t, s1+"/m/prompt-execute-1.md", prompt("bbbb-2222", e1))
	if err := os.Symlink("deep/x", s1+"/lnk"); err != nil {
		t.Fatal(err)
	}
	// The manifest itself a symlink: the kernel follows it to read it, and
	// main's dirname keeps the link's folder for the prompts (s1/m here).
	if err := os.Symlink("../deep/m/manifest.md", s1+"/m/linked.md"); err != nil {
		t.Fatal(err)
	}
	// A folder that doesn't resolve: refused as unreadable, exit 2 (K1).
	if err := os.Symlink("nowhere", s1+"/dangling"); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name, path, session string
		code                int
	}{
		{"S1 symlink then ..: the resolved folder's session", s1 + "/lnk/../m/manifest.md", "aaaa-1111", 0},
		{"S1 symlink then ..: the textual folder's session refused", s1 + "/lnk/../m/manifest.md", "bbbb-2222", 1},
		{"S1 control: the resolved path itself", s1 + "/deep/m/manifest.md", "aaaa-1111", 0},
		{"S1 control: the resolved path, other session refused", s1 + "/deep/m/manifest.md", "bbbb-2222", 1},
		{"S1 manifest a symlink: prompts from the link's folder", s1 + "/m/linked.md", "bbbb-2222", 0},
		{"S1 manifest a symlink: the target folder's session refused", s1 + "/m/linked.md", "aaaa-1111", 1},
		{"S1 dangling folder symlink then ..", s1 + "/dangling/../m/manifest.md", "bbbb-2222", 2},
	} {
		cases = append(cases, struct {
			name string
			env  mapEnv
			args []string
			code int
			out  string
		}{name: c.name, args: []string{"--attempt", c.path, c.session}, code: c.code})
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env := c.env
			if env == nil {
				env = mapEnv{}
			}
			var o, e bytes.Buffer
			code := Run(context.Background(), c.args, env, &o, &e)
			if code != c.code {
				t.Fatalf("exit %d, want %d; stdout %q stderr %q", code, c.code, o.String(), e.String())
			}
			if c.out != "" && !strings.Contains(o.String()+e.String(), c.out) {
				t.Fatalf("output %q lacks %q", o.String()+e.String(), c.out)
			}
		})
	}
}
