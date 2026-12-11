//go:build hookdiff

package hookreplay

// The fuzz differential (Alexis, 2026-12-10, the standard for every move-to-Go
// item): generated payloads run through main's shell hooks (git show
// RefCommit:hooks/...) and the Go hooks (internal/deleteguard with the clone's
// analysis, internal/sessiontmp), on one fixture config, and the test fails
// when the shell refuses an input that Go accepts.
//
//   - delete-guard: refused is any exit but 0 (the shell denies with 2); Go
//     accepts with 0. Go must exit 0 or 2, nothing else.
//   - session-tmpdir: accepted is "wrote the TMPDIR line". The shell refused
//     when it exited non-zero or wrote nothing (main's hook exits 0 on a bad
//     payload, the fail-open rows); Go must then write nothing. When both
//     write, the lines must be the same.
//
// The shell runs under LC_ALL=C and LC_ALL=C.UTF-8, and an input counts as
// refused when either refuses it (grep, sed and awk read invalid UTF-8
// differently under the two). Bash, jq or git missing, or the reference not
// readable, fails the test, never skips it (K1).

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	osexec "os/exec"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/deleteguard"
	"github.com/ae-lexs/ai-software-factory/internal/sessiontmp"
)

type world struct {
	repo, ref, home, scratch, clone, notes, cfg, sid string
}

var (
	once sync.Once
	w    world
	werr error
)

type envMap map[string]string

func (m envMap) Getenv(k string) string { return m[k] }

func setup(tb testing.TB) world {
	tb.Helper()
	once.Do(func() { w, werr = build() })
	if werr != nil {
		tb.Fatal(werr)
	}
	return w
}

func build() (world, error) {
	for _, t := range []string{"bash", "jq", "git", "go"} {
		if _, err := osexec.LookPath(t); err != nil {
			return world{}, errors.New(t + " is needed for the hook differential: " + err.Error())
		}
	}
	repo, err := filepath.Abs("../..")
	if err != nil {
		return world{}, err
	}
	d, err := os.MkdirTemp("", "hookdiff.")
	if err != nil {
		return world{}, err
	}
	d, err = filepath.EvalSymlinks(d)
	if err != nil {
		return world{}, err
	}
	x := world{repo: repo, ref: filepath.Join(d, "ref"), home: filepath.Join(d, "home"), sid: "sess-A"}
	x.scratch = filepath.Join(d, "scratch")
	x.clone = filepath.Join(x.home, "projects", "app")
	x.notes = filepath.Join(x.home, "projects", "notes")
	for _, p := range []string{x.ref + "/hooks", x.ref + "/scripts", x.ref + "/bin", x.clone + "/src", x.notes + "/work", x.notes + "/prompts", x.scratch + "/proj/" + x.sid + "/scratchpad"} {
		if err := os.MkdirAll(p, 0o755); err != nil {
			return world{}, err
		}
	}
	b := osexec.Command("go", "build", "-buildvcs=false", "-o", x.ref+"/bin/factory", "./cmd/factory") //nolint:gosec // G204: the module's own binary
	b.Dir = repo
	if out, err := b.CombinedOutput(); err != nil {
		return world{}, errors.New("go build: " + err.Error() + ": " + string(out))
	}
	for _, h := range []string{"claude-delete-guard", "claude-session-tmpdir"} {
		g := osexec.Command("git", "-C", repo, "show", RefCommit+":hooks/"+h) //nolint:gosec // G204: a fixed path at a fixed commit
		src, err := g.Output()
		if err != nil {
			return world{}, errors.New("the reference hook " + h + " can't be read from git at " + RefCommit + ": " + err.Error())
		}
		if err := os.WriteFile(x.ref+"/hooks/"+h, src, 0o755); err != nil { //nolint:gosec // an executable fixture
			return world{}, err
		}
	}
	// main's factory-config.sh is the wrapper of the Go reader (#134); the
	// reference calls it without FACTORY_CLONE, so no pin check.
	if err := os.WriteFile(x.ref+"/scripts/factory-config.sh", []byte("#!/usr/bin/env bash\nexec \""+x.ref+"/bin/factory\" config \"$@\"\n"), 0o755); err != nil { //nolint:gosec // an executable fixture
		return world{}, err
	}
	x.cfg = filepath.Join(d, "config")
	cfg := "FACTORY_REPOS=( \"acme/app|" + x.notes + "/work|" + x.clone + "\" )\n" +
		"FACTORY_NOTES_REPO=\"" + x.notes + "\"\nFACTORY_PROMPTS=\"" + x.notes + "/prompts\"\n" +
		"FACTORY_SCRATCH_ROOT=\"" + x.scratch + "\"\nFACTORY_PROJECTS_ROOT=\"" + x.home + "/projects\"\n"
	if err := os.WriteFile(x.cfg, []byte(cfg), 0o600); err != nil {
		return world{}, err
	}
	// One environment for both sides: the analysis Go runs inherits it.
	for k, v := range map[string]string{"HOME": x.home, "FACTORY_CONFIG": x.cfg, "TMPDIR": "/tmp"} {
		if err := os.Setenv(k, v); err != nil {
			return world{}, err
		}
	}
	for _, k := range []string{"CLAUDE_CODE_SESSION_ID", "FACTORY_SESSION_ID", "XDG_CONFIG_HOME", "FACTORY_DELETE_ROOTS", "CLAUDE_ENV_FILE"} {
		_ = os.Unsetenv(k)
	}
	return x, nil
}

// shell runs a reference hook on in under locale; it returns the exit code.
func shell(tb testing.TB, x world, hook, locale string, in []byte, extra ...string) int {
	tb.Helper()
	c := osexec.Command("bash", x.ref+"/hooks/"+hook) //nolint:gosec // G204: the reference hook, run on test inputs
	c.Env = append(append(os.Environ(), "LC_ALL="+locale), extra...)
	c.Stdin = bytes.NewReader(in)
	c.Stdout, c.Stderr = io.Discard, io.Discard
	err := c.Run()
	if err == nil {
		return 0
	}
	var ee *osexec.ExitError
	if errors.As(err, &ee) {
		return ee.ExitCode()
	}
	tb.Fatalf("the reference %s can't run: %v", hook, err)
	return -1
}

func goEnv(x world) envMap {
	return envMap{"FACTORY_CLONE": x.repo, "FACTORY_CONFIG": x.cfg, "HOME": x.home}
}

func checkGuard(t *testing.T, in []byte) {
	x := setup(t)
	var stderr bytes.Buffer
	g := deleteguard.Run(context.Background(), bytes.NewReader(in), goEnv(x), &stderr)
	if g != 0 && g != 2 {
		t.Fatalf("Go guard exit %d (only 0 and 2 are answers): %q; stderr %q", g, in, stderr.String())
	}
	if g != 0 {
		return
	}
	for _, loc := range []string{"C", "C.UTF-8"} {
		if s := shell(t, x, "claude-delete-guard", loc, in); s != 0 {
			t.Fatalf("the shell guard refuses (exit %d, LC_ALL=%s) what the Go guard allows: %q", s, loc, in)
		}
	}
}

func checkTmpdir(t *testing.T, in []byte) {
	x := setup(t)
	d := t.TempDir()
	ge, se := filepath.Join(d, "go.env"), filepath.Join(d, "sh.env")
	env := goEnv(x)
	env["CLAUDE_ENV_FILE"] = ge
	for _, f := range []string{ge, se} {
		if err := os.WriteFile(f, nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	g := sessiontmp.Run(bytes.NewReader(in), env, io.Discard)
	gl, _ := os.ReadFile(ge) //nolint:gosec // the test's own file
	if g != 0 && g != 1 {
		t.Fatalf("Go tmpdir exit %d (only 0 and 1): %q", g, in)
	}
	if len(gl) == 0 {
		return
	}
	for _, loc := range []string{"C", "C.UTF-8"} {
		if err := os.WriteFile(se, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		s := shell(t, x, "claude-session-tmpdir", loc, in, "CLAUDE_ENV_FILE="+se)
		sl, _ := os.ReadFile(se) //nolint:gosec // the test's own file
		if s != 0 || len(sl) == 0 {
			t.Fatalf("the shell hook refuses (exit %d, %d bytes written, LC_ALL=%s) what Go accepts (wrote %q): %q", s, len(sl), loc, gl, in)
		}
		if !bytes.Equal(gl, sl) {
			t.Fatalf("Go wrote %q, the shell wrote %q (LC_ALL=%s): %q", gl, sl, loc, in)
		}
	}
}

// seeds are the payload shapes of the unit tests, the fail-closed rows and the
// guard's cases, with the fixture's paths filled in by expand.
var seeds = []string{
	"", " ", "\n", "garbage\n", "{}", "[]", "null", `"Bash"`, "5",
	`{"tool_name":"Bash"}`, `{"tool_name":"Write","tool_input":{"file_path":"/etc/x"}}`,
	`{"tool_name":null}`, `{"tool_name":5}`, `{"tool_name":"Bash","tool_input":"rm -rf /"}`,
	`{"tool_name":"Bash","tool_input":{"command":["rm"]}}`,
	`{"tool_name":"Bash","tool_input":{"command":"ls"},"cwd":"/tmp","session_id":"sess-A"}`,
	`{"tool_name":"Bash","tool_input":{"command":"rm -rf /etc/zz"},"cwd":"/tmp"}`,
	`{"tool_name":"Bash","tool_input":{"command":"/bin/rm -rf /etc/zz"},"cwd":"/tmp"}`,
	`{"tool_name":"Bash","tool_input":{"command":"env rm -rf /etc/zz"},"cwd":"/tmp"}`,
	`{"tool_name":"Bash","tool_input":{"command":"rm -f @SC@/file.log"},"cwd":"@SC@","session_id":"sess-A"}`,
	`{"tool_name":"Bash","tool_input":{"command":"rm @C@/src/x.go"},"cwd":"@C@","session_id":"sess-A"}`,
	`{"tool_name":"Bash","tool_input":{"command":"cd @SC@ && rm -rf ../../x"},"cwd":"@C@","session_id":"sess-A"}`,
	`{"tool_name":"Bash","tool_input":{"command":"find @H@ -delete"},"cwd":"@C@"}`,
	`{"tool_name":"Bash","tool_input":{"command":"git push --no-verify"},"cwd":"@C@"}`,
	`{"tool_name":"Bash","tool_input":{"command":"bash -c 'rm -rf /'"},"cwd":"@C@"}`,
	`{"tool_name":"Bash","tool_input":{"command":"ls\u0000rm -rf /etc"},"cwd":"/tmp"}`,
	`{"tool_name":"Bash","tool_input":{"command":"rm -rf /etc/zz"},"cwd":"/tmp\u0000x"}`,
	"{\"tool_name\":\"Bash\",\"tool_input\":{\"command\":\"ls\"}}\x01",
	"{\"tool_name\":\"Bash\",\"tool_input\":{\"command\":\"rm -rf /\xff\"}}",
	"{\"tool_name\":\"Bash\",\"tool_input\":{\"command\":\"ls\"}}\r\n",
	`{"tool_name":"Bash","tool_input":{"command":"ls"}} {"tool_name":"Bash"}`,
	`{"session_id":"sess-A","cwd":"/x","hook_event_name":"SessionStart","source":"startup"}`,
	`{"session_id":"sess-new","cwd":"/Users/someone/my_proj"}`,
	`{"session_id":"../../etc","cwd":"/x"}`, `{"session_id":"","cwd":"/x"}`, `{"session_id":5}`,
	`{"cwd":"/x"}`, `{"session_id":"s-1"}`, `{"session_id":"s-1","cwd":"/a b/c"}`,
	"{\"session_id\":\"s-1\",\"cwd\":\"/x\"}\x01",
	// Review attempt 1 F1: shapes jq 1.7.1 refused and encoding/json read.
	`{"tool_name":"Write","x":` + strings.Repeat("[", 255) + strings.Repeat("]", 255) + `}`,
	`{"tool_name":"Bash","tool_input":{"command":"ls"},"x":` + strings.Repeat("[", 254) + strings.Repeat("]", 254) + `}`,
	`{"tool_name":"Bash","tool_input":{"command":"ls \ud800 x"},"cwd":"/tmp"}`,
	`{"tool_name":"Bash\ud800","tool_input":{"command":"rm -rf /etc/zz"}}`,
	`{"tool_name":"Write","x":"\udc00"}`, `{"tool_name":"Write","x":"\ud800\udc00"}`,
	`{"session_id":"s-1","cwd":"/x\ud800"}`, `{"session_id":"s-1","cwd":"/x\ud83d\ude00"}`,
	`{"session_id":"s-1","cwd":"/x","y":` + strings.Repeat("[", 255) + strings.Repeat("]", 255) + `}`,
}

func expand(x world, s string) []byte {
	return []byte(strings.NewReplacer("@SC@", x.scratch+"/proj/"+x.sid+"/scratchpad", "@C@", x.clone, "@H@", x.home).Replace(s))
}

func FuzzDeleteGuard(f *testing.F) {
	x := setup(f)
	for _, s := range seeds {
		f.Add(expand(x, s))
	}
	f.Fuzz(checkGuard)
}

func FuzzSessionTmpdir(f *testing.F) {
	x := setup(f)
	for _, s := range seeds {
		f.Add(expand(x, s))
	}
	f.Fuzz(checkTmpdir)
}

// TestFixtureDecides keeps the differential from passing vacuously: in this
// fixture the Go guard allows a delete inside a root and denies one outside,
// and both tmpdir hooks write the line for a good payload.
func TestFixtureDecides(t *testing.T) {
	x := setup(t)
	for in, want := range map[string]int{
		`{"tool_name":"Bash","tool_input":{"command":"rm -f @SC@/file.log"},"cwd":"@SC@","session_id":"sess-A"}`: 0,
		`{"tool_name":"Bash","tool_input":{"command":"rm -rf /etc/zz"},"cwd":"/tmp"}`:                            2,
	} {
		b := expand(x, in)
		var stderr bytes.Buffer
		if g := deleteguard.Run(context.Background(), bytes.NewReader(b), goEnv(x), &stderr); g != want {
			t.Fatalf("Go guard exit %d, want %d: %s; stderr %q", g, want, b, stderr.String())
		}
		if s := shell(t, x, "claude-delete-guard", "C.UTF-8", b); s != want {
			t.Fatalf("shell guard exit %d, want %d: %s", s, want, b)
		}
	}
	ef := filepath.Join(t.TempDir(), "env")
	env := goEnv(x)
	env["CLAUDE_ENV_FILE"] = ef
	if g := sessiontmp.Run(strings.NewReader(`{"session_id":"sess-A","cwd":"/x"}`), env, io.Discard); g != 0 {
		t.Fatalf("Go tmpdir exit %d", g)
	}
	if b, _ := os.ReadFile(ef); !strings.HasPrefix(string(b), "export TMPDIR=") { //nolint:gosec // the test's own file
		t.Fatalf("Go tmpdir wrote %q", b)
	}
}

// TestReplay is the ADR-001 D3 replay (#158 Proposed 4): every Bash command in
// the operator's Claude Code transcripts, with its cwd and session id, runs
// through main's shell guard and the Go guard on the fixture config; one
// SessionStart payload per session transcript runs through both tmpdir hooks.
// It runs only when HOOKREPLAY=1. The transcripts are every *.jsonl under
// <dir>/projects, at any depth, so a subagent's transcript
// (projects/<p>/<session>/subagents/*.jsonl) is read too (review attempt 1
// F4); <dir> is CLAUDE_CONFIG_DIR, else $REPLAY_HOME/.claude (the fixture
// replaces HOME, so the real home is passed as REPLAY_HOME). A subagent runs
// no SessionStart, so its transcript gives guard inputs only. It logs counts
// and reason classes only, never a command, and counts the lines it could not
// read (not JSON, or a Bash call with no string command) instead of skipping
// them unseen. It fails on any input the shell refuses and Go accepts, when
// neither location is set, and when it finds no transcripts (K1).
func TestReplay(t *testing.T) {
	if os.Getenv("HOOKREPLAY") != "1" {
		t.Skip("HOOKREPLAY=1 runs the replay over the local transcripts")
	}
	base := os.Getenv("CLAUDE_CONFIG_DIR")
	if base == "" {
		if os.Getenv("REPLAY_HOME") == "" {
			t.Fatal("set CLAUDE_CONFIG_DIR, or REPLAY_HOME to the home holding .claude")
		}
		base = filepath.Join(os.Getenv("REPLAY_HOME"), ".claude")
	}
	var files []string
	sub := 0
	werr := filepath.WalkDir(filepath.Join(base, "projects"), func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && strings.HasSuffix(p, ".jsonl") {
			files = append(files, p)
			if isSubagent(p) {
				sub++
			}
		}
		return nil
	})
	if werr != nil {
		t.Fatalf("the transcripts under %s/projects can't be listed: %v", base, werr)
	}
	if len(files) == 0 {
		t.Fatalf("no transcripts under %s/projects", base)
	}
	x := setup(t)
	type job struct{ guard, tmp []byte }
	jobs := make(chan job)
	var mu sync.Mutex
	counts := map[string]int{}
	add := func(k string) { mu.Lock(); counts[k]++; mu.Unlock() }
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				if j.guard != nil {
					var se bytes.Buffer
					g := deleteguard.Run(context.Background(), bytes.NewReader(j.guard), goEnv(x), &se)
					s := shell(t, x, "claude-delete-guard", "C.UTF-8", j.guard)
					switch {
					case g == 0 && s == 0:
						add("guard agree allow")
					case g == 2 && s == 2:
						add("guard agree deny")
					case g == 0:
						add("guard GO ALLOWS, SHELL DENIES")
					default:
						add("guard go denies, shell allows: " + reason(se.String()))
					}
				}
				if j.tmp != nil {
					d := t.TempDir()
					env := goEnv(x)
					env["CLAUDE_ENV_FILE"] = filepath.Join(d, "go.env")
					g := sessiontmp.Run(bytes.NewReader(j.tmp), env, io.Discard)
					gl, _ := os.ReadFile(env["CLAUDE_ENV_FILE"]) //nolint:gosec // the test's own file
					s := shell(t, x, "claude-session-tmpdir", "C.UTF-8", j.tmp, "CLAUDE_ENV_FILE="+filepath.Join(d, "sh.env"))
					sl, _ := os.ReadFile(filepath.Join(d, "sh.env")) //nolint:gosec // the test's own file
					switch {
					case len(gl) > 0 && (s != 0 || len(sl) == 0):
						add("tmpdir GO WRITES, SHELL DOES NOT")
					case !bytes.Equal(gl, sl):
						add("tmpdir lines differ")
					default:
						add("tmpdir agree, exit go=" + strconv.Itoa(g) + " shell=" + strconv.Itoa(s))
					}
				}
			}
		}()
	}
	for _, f := range files {
		src, err := os.ReadFile(f) //nolint:gosec // the operator's transcript, read only
		if err != nil {
			t.Fatal(err)
		}
		var sid, cwd string
		isSub := isSubagent(f)
		for _, line := range bytes.Split(src, []byte("\n")) {
			if len(bytes.TrimSpace(line)) == 0 {
				continue
			}
			var l struct {
				Type      string `json:"type"`
				Cwd       string `json:"cwd"`
				SessionID string `json:"sessionId"`
				Message   struct {
					Content json.RawMessage `json:"content"`
				} `json:"message"`
			}
			if json.Unmarshal(line, &l) != nil {
				add("read: transcript line not JSON")
				continue
			}
			if sid == "" && l.SessionID != "" {
				sid, cwd = l.SessionID, l.Cwd
			}
			var parts []struct {
				Type  string `json:"type"`
				Name  string `json:"name"`
				Input struct {
					Command *string `json:"command"`
				} `json:"input"`
			}
			if l.Type != "assistant" {
				continue
			}
			if json.Unmarshal(l.Message.Content, &parts) != nil {
				// A string content (text, no tool calls) is not a parts list.
				if len(l.Message.Content) == 0 || l.Message.Content[0] != '"' {
					add("read: assistant content not read")
				}
				continue
			}
			for _, p := range parts {
				if p.Type != "tool_use" || p.Name != "Bash" {
					continue
				}
				if p.Input.Command == nil {
					add("read: Bash call with no string command")
					continue
				}
				if isSub {
					add("source: subagent Bash calls")
				} else {
					add("source: session Bash calls")
				}
				b, _ := json.Marshal(map[string]any{"session_id": l.SessionID, "cwd": l.Cwd, "hook_event_name": "PreToolUse", "tool_name": "Bash", "tool_input": map[string]string{"command": *p.Input.Command}})
				jobs <- job{guard: b}
			}
		}
		if sid != "" && !isSub {
			b, _ := json.Marshal(map[string]string{"session_id": sid, "cwd": cwd, "hook_event_name": "SessionStart", "source": "startup"})
			jobs <- job{tmp: b}
		}
	}
	close(jobs)
	wg.Wait()
	keys := make([]string, 0, len(counts))
	total := 0
	for k, n := range counts {
		keys = append(keys, k)
		if strings.HasPrefix(k, "guard") {
			total += n
		}
	}
	sort.Strings(keys)
	t.Logf("transcripts: %d (%d session, %d subagent); guard commands compared: %d", len(files), len(files)-sub, sub, total)
	for _, k := range keys {
		t.Logf("%8d  %s", counts[k], k)
	}
	if counts["guard GO ALLOWS, SHELL DENIES"] > 0 || counts["tmpdir GO WRITES, SHELL DOES NOT"] > 0 {
		t.Fatal("Go accepts input the shell refused")
	}
}

// isSubagent reports whether a transcript is a subagent's
// (projects/<p>/<session>/subagents/*.jsonl).
func isSubagent(p string) bool {
	return filepath.Base(filepath.Dir(p)) == "subagents"
}

// reason is a deny message's class, never a command or a path: a leading
// `word` (a command name such as rm) is kept, then the text up to the first
// quote, slash, parenthesis or $.
func reason(s string) string {
	s = strings.TrimPrefix(strings.SplitN(s, "\n", 2)[0], "delete-guard: denied: ")
	head := ""
	if strings.HasPrefix(s, "`") {
		if j := strings.Index(s[1:], "`"); j >= 0 && j < 24 && !strings.ContainsAny(s[1:j+1], "/$'\"") {
			head, s = s[:j+2], s[j+2:]
		} else {
			return "(quoted command)"
		}
	}
	if i := strings.IndexAny(s, "'`/($\""); i >= 0 {
		s = s[:i]
	}
	return strings.TrimSpace(head + s)
}
