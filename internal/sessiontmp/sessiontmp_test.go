package sessiontmp

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

// fixture: a config with a scratch root, and an env file.
func fixture(t *testing.T) (mapEnv, string, string) {
	t.Helper()
	d := t.TempDir()
	sr := filepath.Join(d, "scratch")
	if err := os.MkdirAll(sr, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := filepath.Join(d, "config")
	if err := os.WriteFile(cfg, []byte("FACTORY_REPOS=()\nFACTORY_SCRATCH_ROOT=\""+sr+"\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	ef := filepath.Join(d, "env")
	if err := os.WriteFile(ef, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	return mapEnv{"FACTORY_CONFIG": cfg, "CLAUDE_ENV_FILE": ef, "HOME": d}, sr, ef
}

// The fail-closed rows (factory#101 rows 131-133) and #158 D1: a bad payload
// is exit 1 with its own message, and nothing is written.
func TestBadPayload(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name string
		in   func() io.Reader
		want *regexp.Regexp
	}{
		{"row 131 stdin can't be read", func() io.Reader { f, _ := os.Open(dir); return f }, regexp.MustCompile(`claude-session-tmpdir: .*payload`)},
		{"row 132 empty", func() io.Reader { return strings.NewReader("") }, regexp.MustCompile(`payload .*empty`)},
		{"row 133 not JSON", func() io.Reader { return strings.NewReader("garbage\n") }, regexp.MustCompile(`isn't JSON`)},
		{"blank only", func() io.Reader { return strings.NewReader(" \n") }, regexp.MustCompile(`payload .*empty`)},
		{"two values", func() io.Reader { return strings.NewReader(`{"session_id":"s"} {}`) }, regexp.MustCompile(`isn't JSON`)},
		{"wrong type", func() io.Reader { return strings.NewReader(`{"session_id":5}`) }, regexp.MustCompile(`isn't JSON`)},
		{"key in another case (#163 fuzz)", func() io.Reader { return strings.NewReader(`{"Session_ID":"s-1","cwd":"/x"}`) }, regexp.MustCompile(`session id`)},
		{"no session id", func() io.Reader { return strings.NewReader(`{"cwd":"/x"}`) }, regexp.MustCompile(`session id`)},
		{"session id with a path", func() io.Reader { return strings.NewReader(`{"session_id":"../../etc","cwd":"/x"}`) }, regexp.MustCompile(`session id`)},
		{"NUL in the cwd", func() io.Reader { return strings.NewReader(`{"session_id":"s-1","cwd":"/x\u0000y"}`) }, regexp.MustCompile(`NUL`)},
		{"pre-parse: control character", func() io.Reader { return strings.NewReader("{\"session_id\":\"s\"}\x01") }, regexp.MustCompile(`control character`)},
		// Review attempt 1 F1 (#163): jq refused these, so the shell wrote nothing.
		{"a field nested 256 levels", func() io.Reader {
			return strings.NewReader(`{"session_id":"s-1","cwd":"/x","x":` + strings.Repeat("[", 255) + strings.Repeat("]", 255) + `}`)
		}, regexp.MustCompile(`payload .*nesting`)},
		{"a lone surrogate in the cwd", func() io.Reader { return strings.NewReader(`{"session_id":"s-1","cwd":"/x\ud800"}`) }, regexp.MustCompile(`payload .*surrogate`)},
		{"a lone surrogate in another field", func() io.Reader { return strings.NewReader(`{"session_id":"s-1","cwd":"/x","y":"\udfff"}`) }, regexp.MustCompile(`payload .*surrogate`)},
		{"pre-parse: invalid UTF-8", func() io.Reader { return strings.NewReader("{\"session_id\":\"s\",\"cwd\":\"\xff\"}") }, regexp.MustCompile(`UTF-8`)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			env, _, ef := fixture(t)
			var stderr bytes.Buffer
			if got := Run(c.in(), env, &stderr); got != 1 {
				t.Fatalf("exit %d, want 1; stderr %q", got, stderr.String())
			}
			if !c.want.MatchString(stderr.String()) {
				t.Fatalf("stderr %q does not match %s", stderr.String(), c.want)
			}
			if b, _ := os.ReadFile(ef); len(b) != 0 {
				t.Fatalf("env file written: %q", b)
			}
		})
	}
}

// "Not set up" stays exit 0 (#158 D1): no CLAUDE_ENV_FILE, no config.
func TestNotSetUp(t *testing.T) {
	env, _, _ := fixture(t)
	delete(env, "CLAUDE_ENV_FILE")
	if got := Run(strings.NewReader(`{"session_id":"s-1","cwd":"/x"}`), env, io.Discard); got != 0 {
		t.Fatalf("no CLAUDE_ENV_FILE: exit %d, want 0", got)
	}
	env, _, ef := fixture(t)
	env["FACTORY_CONFIG"] = filepath.Join(t.TempDir(), "missing")
	if got := Run(strings.NewReader(`{"session_id":"s-1","cwd":"/x"}`), env, io.Discard); got != 0 {
		t.Fatalf("no config: exit %d, want 0", got)
	}
	if b, _ := os.ReadFile(ef); len(b) != 0 {
		t.Fatalf("env file written: %q", b)
	}
}

// A refused config is exit 1 (factory#134 Q4).
func TestRefusedConfig(t *testing.T) {
	env, _, _ := fixture(t)
	if err := os.WriteFile(env["FACTORY_CONFIG"], []byte("FACTORY_SCRATCH_ROOT=/a\nFACTORY_SCRATCH_ROOT=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	if got := Run(strings.NewReader(`{"session_id":"s-1","cwd":"/x"}`), env, &stderr); got != 1 || !strings.Contains(stderr.String(), "set twice") {
		t.Fatalf("exit %d, stderr %q; want 1 naming the refusal", got, stderr.String())
	}
}

// The line, the derived folder and the existing folder, as the shell wrote them.
func TestWritesLine(t *testing.T) {
	env, sr, ef := fixture(t)
	if got := Run(strings.NewReader(`{"session_id":"sess-2","cwd":"/Users/someone/my_proj"}`), env, io.Discard); got != 0 {
		t.Fatalf("exit %d", got)
	}
	dir := sr + "/-Users-someone-my-proj/sess-2/scratchpad/tmp"
	want := "export TMPDIR=" + dir + "\nexport TMPPREFIX=" + dir + "/zsh\n" // zsh's here-documents (#290)
	if b, _ := os.ReadFile(ef); string(b) != want {
		t.Fatalf("env file %q, want %q", b, want)
	}
	if fi, err := os.Stat(filepath.Join(sr, "-Users-someone-my-proj/sess-2/scratchpad/tmp")); err != nil || !fi.IsDir() {
		t.Fatalf("tmp folder not created: %v", err)
	}
	// A cwd with trailing newlines reads as the shell read it, $(jq -r …).
	if got := Run(strings.NewReader(`{"session_id":"sess-2","cwd":"/Users/someone/my_proj\n\n"}`), env, io.Discard); got != 0 {
		t.Fatalf("trailing newline: exit %d", got)
	}
	if b, _ := os.ReadFile(ef); string(b) != want {
		t.Fatalf("trailing newline: env file %q, want %q", b, want)
	}
	// Run again: still one line.
	Run(strings.NewReader(`{"session_id":"sess-2","cwd":"/Users/someone/my_proj"}`), env, io.Discard)
	if b, _ := os.ReadFile(ef); string(b) != want {
		t.Fatalf("second run: env file %q", b)
	}
	// An existing session folder is reused whatever the cwd.
	if err := os.MkdirAll(filepath.Join(sr, "-proj-a/sess-1/scratchpad"), 0o755); err != nil {
		t.Fatal(err)
	}
	Run(strings.NewReader(`{"session_id":"sess-1","cwd":"/elsewhere"}`), env, io.Discard)
	if b, _ := os.ReadFile(ef); !strings.Contains(string(b), "export TMPDIR="+sr+"/-proj-a/sess-1/scratchpad/tmp\n") {
		t.Fatalf("existing folder not reused: %q", b)
	}
}
