package sessioncheck

// The fuzz differential (Alexis, 2026-12-10, the standard for every move-to-Go
// item; #102 execute attempt 4): generated inputs run through main's shell
// reader (testdata/mainreader, scripts/session-check.sh at 9fe2c87) and the Go
// reader, in both modes, and the test fails when the shell refuses an input
// (any non-zero exit) that Go accepts (exit 0). Go refusing what the shell
// accepts is allowed: the move to Go may only refuse more.
//
// The shell runs under two locales, C.UTF-8 and C, and an input counts as
// refused when either refuses it: GNU grep and sed treat invalid UTF-8 as
// binary only under a UTF-8 locale, which is how BSD sed and awk on macOS
// refuse it (#102 review attempt 3 F1).
//
// Run: go test -run '^$' -fuzz '^FuzzPrevPrompt$' -fuzztime 10m ./internal/sessioncheck
// (and the same for FuzzAttempt). Plain go test runs the seeds.

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

const fuzzProbe = "fuzz-probe-0000"

var freshRE = regexp.MustCompile(`(?m)^session-check: fresh \(previous (.*), current .*\)$`)

// mainReader is the path of the frozen shell reader; the test fails, never
// skips, when it or bash is missing (K1).
func mainReader(tb testing.TB) string {
	tb.Helper()
	p, err := filepath.Abs("testdata/mainreader/session-check.bash")
	if err != nil {
		tb.Fatal(err)
	}
	if _, err := os.Stat(p); err != nil {
		tb.Fatalf("the reference shell reader is missing: %v", err)
	}
	if _, err := osexec.LookPath("bash"); err != nil {
		tb.Fatalf("bash is needed to run the reference shell reader: %v", err)
	}
	return p
}

// shellEnv is the environment without the session variables, with LC_ALL set.
func shellEnv(locale string) []string {
	var env []string
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		switch k {
		case "FACTORY_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "LC_ALL", "LANG", "LC_CTYPE":
			continue
		}
		env = append(env, kv)
	}
	return append(env, "LC_ALL="+locale)
}

// runShell runs the reference reader under locale; it returns the exit code
// and stdout.
func runShell(tb testing.TB, ref, locale string, args ...string) (int, string) {
	tb.Helper()
	cmd := osexec.Command("bash", append([]string{ref}, args...)...) //nolint:gosec // G204: the frozen reference reader, run on test inputs
	cmd.Env = shellEnv(locale)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = io.Discard
	err := cmd.Run()
	if err == nil {
		return 0, out.String()
	}
	var ee *osexec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode(), out.String()
	}
	tb.Fatalf("running the reference shell reader: %v", err)
	return -1, ""
}

var locales = []string{"C.UTF-8", "C"}

// shellRefuses reports whether the shell reader exits non-zero under any locale.
func shellRefuses(tb testing.TB, ref string, args ...string) bool {
	tb.Helper()
	for _, l := range locales {
		if code, _ := runShell(tb, ref, l, args...); code != 0 {
			return true
		}
	}
	return false
}

// sessions are the current-session ids to try for a prompt: a probe no prompt
// holds, the id the shell reads (under each locale) and the id Go reads.
func sessions(tb testing.TB, ref, promptPath string, content []byte) []string {
	tb.Helper()
	ids := []string{fuzzProbe}
	add := func(id string) {
		if id == "" || strings.ContainsRune(id, 0) {
			return
		}
		for _, x := range ids {
			if x == id {
				return
			}
		}
		ids = append(ids, id)
	}
	for _, l := range locales {
		if _, out := runShell(tb, ref, l, promptPath, fuzzProbe); out != "" {
			if m := freshRE.FindStringSubmatch(out); m != nil {
				add(m[1])
			}
		}
	}
	add(Field(string(content), "Ran in session", sessionPlaceholder))
	return ids
}

// decoySession is the session the S1 layout's decoy prompts ran in.
const decoySession = "dddd-decoy"

// decoyEntered is the manifest's last execute entered time as main reads it
// (the last "    entered: " under an execute entry, by line), so a decoy
// prompt is tied to the entry and only its folder tells it apart.
func decoyEntered(manifest []byte) string {
	last, inExec := "", false
	for _, l := range strings.Split(string(manifest), "\n") {
		switch {
		case strings.HasPrefix(l, "  - name: "):
			inExec = l == "  - name: execute"
		case inExec && strings.HasPrefix(l, "    entered: "):
			last = strings.TrimPrefix(l, "    entered: ")
		}
	}
	return last
}

func goCode(args ...string) int {
	return Run(context.Background(), args, mapEnv{}, io.Discard, io.Discard)
}

// continuationOnly reports whether the one difference between Go and the
// frozen shell reader is the one #188 decided (execute rule 7, Alexis
// 2026-12-11): Go accepts an attempt whose previous prompt ran in this
// session, as a continuation, and the shell refuses it, under every locale,
// with its same-session message for that prompt and for no other reason.
func continuationOnly(tb testing.TB, ref, prev string, args ...string) bool {
	tb.Helper()
	var out bytes.Buffer
	if Run(context.Background(), args, mapEnv{}, &out, io.Discard) != Fresh || !strings.HasPrefix(out.String(), "session-check: continuation (") {
		return false
	}
	for _, l := range locales {
		cmd := osexec.Command("bash", append([]string{ref}, args...)...) //nolint:gosec // G204: the frozen reference reader, run on test inputs
		cmd.Env = shellEnv(l)
		var errs bytes.Buffer
		cmd.Stdout, cmd.Stderr = io.Discard, &errs
		var ee *osexec.ExitError
		// The shell names the prompt through the --attempt path's own folder
		// spelling (layout 1), so only its name is compared.
		if err := cmd.Run(); !errors.As(err, &ee) || ee.ExitCode() != NotFresh {
			return false
		}
		msg := strings.TrimSpace(errs.String())
		if !strings.HasPrefix(msg, "session-check: FAILED. This is session "+args[len(args)-1]+", which ran the previous run (") ||
			!strings.HasSuffix(msg, "/"+filepath.Base(prev)+"). Start a fresh session.") || strings.Count(msg, "\n") != 0 {
			return false
		}
	}
	return true
}

// promptSeeds: every prompt shape from attempts 1-3 (#102 reviews 1-3, I5).
func promptSeeds() []string {
	seeds := []string{
		prompt("aaaa-1111", ""),
		prompt("aaaa-1111", e1),
		prompt("<session id>", e1),
		"**Ran in session:** `aaaa-1111`\n",
		"**Ran in session:** a subagent of `aaaa-1111`, given only the spec\n",
		"**Ran in session:** `bbbb-2222` (resumed after a checkpoint)\n",
		"**Previous:** `cccc-3333` · **Ran in session:** `bbbb-2222`, then `dddd-4444`\n",
		"**Ran in session:** `<session id>`\n",
		"**Ran in session:** not recorded\n",
		"**Ran in session:** `` x\n",
		"**Previous:** `none` · **Ran in session:** abc-123 · **Stage entered:** `2026-01-01T00:00:00Z`\n",
		"**Ran in session:** fx-session · **Stage entered:** `2026-01-01T00:00:00Z`\n",
		"**Ran in session:** `bbbb-2222` · **Stage entered:** `2026-01-01T00:00:00Z`\n",
		"**Ran in session:** `bbbb · **Stage entered:** x`\n",
		"**Ran in session:** none here\n**Ran in session:** `late`\n",
		"**Ran in session:** `aaaa-1111`\r\n",
		"hello world\n",
		"",
		// Review attempt 3 F1: p-nul-elsewhere, p-nul-in-line, p-badutf8-line,
		// p-badutf8-ent, fx/prev-nul.
		"\x00" + prompt("aaaa-1111", e1),
		"**Ran in session:** `aaaa-1111`\x00\n",
		"**Ran in session:** `aaaa-1111` \xff\n",
		"**Ran in session:** `aaaa-1111`\n**Stage entered:** `" + e1 + "\xff`\n",
		prompt("aaaa-1111", "") + "\x00",
	}
	for _, nt := range notText {
		seeds = append(seeds, prompt("aaaa-1111", e1)+nt.text, nt.text)
	}
	return seeds
}

// FuzzPrevPrompt is the PREVIOUS_PROMPT mode: session-check.sh PROMPT SESSION.
func FuzzPrevPrompt(f *testing.F) {
	ref := mainReader(f)
	for _, s := range promptSeeds() {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, content []byte) {
		p := filepath.Join(t.TempDir(), "prompt-execute-1.md")
		if err := os.WriteFile(p, content, 0o600); err != nil {
			t.Fatal(err)
		}
		for _, cur := range sessions(t, ref, p, content) {
			if goCode(p, cur) == Fresh && shellRefuses(t, ref, p, cur) {
				t.Fatalf("shell refuses, Go accepts: PREVIOUS_PROMPT mode, session %q, prompt %q", cur, content)
			}
		}
	})
}

// attemptSeeds: every manifest shape from attempts 1-3 with prompts, plus the
// prompt shapes under a canonical manifest.
func attemptSeeds() [][3]string {
	canon := manifestWith(exec(e1))
	two := manifestWith(exec(e1), exec(e2))
	seeds := [][3]string{
		{canon, prompt("aaaa-1111", e1), ""},
		{two, prompt("bbbb-2222", e2), prompt("aaaa-1111", e1)},
		{two, prompt("aaaa-1111", e2), prompt("aaaa-1111", e1)},
		{two, prompt("bbbb-2222", e1), prompt("aaaa-1111", e1)},
		{manifestWith(exec(e1), "  - name: review\n    entered: "+e2+"\n", exec("")), prompt("aaaa-1111", e1), ""},
		{"hello world\n", prompt("aaaa-1111", e1), ""},
		{"---\nstages: [\n---\n", prompt("aaaa-1111", e1), ""},
		{"---\nstages:\n  - name: execute\n    entered: " + e1 + "\n    entered: " + e2 + "\n---\n", prompt("aaaa-1111", e1), ""},
		{manifestWith("  - name: review\n    entered: " + e1 + "\n"), prompt("aaaa-1111", e1), ""},
		{"", prompt("aaaa-1111", e1), ""},
		{"---\nstages:\n  - name: execute\n    entered: " + e1 + "\n", prompt("aaaa-1111", e1), ""}, // unterminated frontmatter (I5)
		{"---\nstages:\n  - name: execute\n    entered: " + e1 + "\r\n---\n", prompt("aaaa-1111", e1), ""},
	}
	for _, nc := range nonCanonical {
		seeds = append(seeds, [3]string{"---\ntype: manifest\nid: 7\nstage: execute\n" + nc.stages + "---\n\n# Work item\n", prompt("aaaa-1111", e1), ""})
	}
	for _, v := range []string{" # c", "", "    " + e1} {
		seeds = append(seeds, [3]string{"---\nstages:\n  - name: execute\n    entered: " + e1 + v + "\n---\n", prompt("aaaa-1111", e1), ""})
	}
	for _, v := range []string{"null", "~"} {
		seeds = append(seeds, [3]string{"---\nstages:\n  - name: execute\n    entered: " + v + "\n---\n", prompt("aaaa-1111", e1), ""})
	}
	for _, s := range promptSeeds() {
		seeds = append(seeds, [3]string{canon, s, ""}, [3]string{two, prompt("bbbb-2222", e2), s})
	}
	for _, nt := range notText {
		seeds = append(seeds, [3]string{canon + nt.text, prompt("aaaa-1111", e1), ""})
	}
	return seeds
}

// FuzzAttempt is the --attempt mode: a manifest, the newest prompt and,
// when not empty, the prompt before it.
func FuzzAttempt(f *testing.F) {
	ref := mainReader(f)
	for _, s := range attemptSeeds() {
		f.Add([]byte(s[0]), []byte(s[1]), []byte(s[2]), uint8(0))
	}
	// #102 re-check S1: every seed again in the symlink-then-.. layout.
	for _, s := range attemptSeeds() {
		f.Add([]byte(s[0]), []byte(s[1]), []byte(s[2]), uint8(1))
	}
	f.Fuzz(func(t *testing.T, manifest, own, prev []byte, layout uint8) {
		d := t.TempDir()
		folder, m := d, filepath.Join(d, "manifest.md")
		decoy := ""
		if layout%2 == 1 {
			// The S1 layout (#102 re-check, issuecomment-7611456934): lnk ->
			// deep/x, the path lnk/../m/manifest.md. The kernel opens
			// deep/m; ./m is a decoy folder, the same manifest and a newest
			// prompt that ran in decoySession, so reading the folder the
			// text names instead of the one the OS resolves is a
			// "shell refuses, Go accepts" for decoySession.
			folder = filepath.Join(d, "deep", "m")
			decoy = filepath.Join(d, "m")
			for _, dir := range []string{filepath.Join(d, "deep", "x"), folder, decoy} {
				if err := os.MkdirAll(dir, 0o750); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(filepath.Join("deep", "x"), filepath.Join(d, "lnk")); err != nil {
				t.Fatal(err)
			}
			m = d + "/lnk/../m/manifest.md"
		}
		n := 1
		if len(prev) > 0 {
			n = 2
		}
		files := map[string][]byte{
			filepath.Join(folder, "manifest.md"):                           manifest,
			filepath.Join(folder, "prompt-execute-"+strconv.Itoa(n)+".md"): own,
		}
		if len(prev) > 0 {
			files[filepath.Join(folder, "prompt-execute-1.md")] = prev
		}
		if decoy != "" {
			files[filepath.Join(decoy, "manifest.md")] = manifest
			files[filepath.Join(decoy, "prompt-execute-"+strconv.Itoa(n)+".md")] = []byte(prompt(decoySession, decoyEntered(manifest)))
			if n == 2 {
				files[filepath.Join(decoy, "prompt-execute-1.md")] = []byte(prompt("eeee-decoy-prev", ""))
			}
		}
		for p, c := range files {
			if err := os.WriteFile(p, c, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		ownPath := filepath.Join(folder, "prompt-execute-"+strconv.Itoa(n)+".md")
		ids := sessions(t, ref, ownPath, own)
		if decoy != "" {
			ids = append(ids, decoySession)
		}
		for _, cur := range ids {
			if goCode("--attempt", m, cur) == Fresh && shellRefuses(t, ref, "--attempt", m, cur) &&
				(len(prev) == 0 || !continuationOnly(t, ref, filepath.Join(folder, "prompt-execute-1.md"), "--attempt", m, cur)) {
				t.Fatalf("shell refuses, Go accepts: --attempt, layout %d, session %q, manifest %q, newest prompt %q, prompt before %q", layout%2, cur, manifest, own, prev)
			}
		}
	})
}
