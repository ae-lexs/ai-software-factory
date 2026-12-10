package config

import (
	"bytes"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

func run(t *testing.T, cfg string, env mapEnv, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	if env == nil {
		env = mapEnv{}
	}
	if _, ok := env["FACTORY_CONFIG"]; !ok {
		p := filepath.Join(t.TempDir(), "config")
		if err := os.WriteFile(p, []byte(cfg), 0o600); err != nil {
			t.Fatal(err)
		}
		env["FACTORY_CONFIG"] = p
	}
	var o, e bytes.Buffer
	code = Run(args, env, &o, &e)
	return code, o.String(), e.String()
}

func TestRunExitCodes(t *testing.T) {
	good := "FACTORY_REPOS=( \"acme/app|/notes/w|/src/app\" )\nPUBLIC_ARTIFACT_DENY_FILE=/d\n"
	dir := t.TempDir()
	notDir := filepath.Join(dir, "file")
	if err := os.WriteFile(notDir, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		name string
		cfg  string
		env  mapEnv
		args []string
		code int
		err  string
	}{
		{name: "locate a configured repo", cfg: good, args: []string{"locate", "acme/app#7"}, code: OK},
		{name: "locate is case-insensitive on the repo", cfg: good, args: []string{"locate", "ACME/App#7"}, code: OK},
		{name: "locate an unknown repo", cfg: good, args: []string{"locate", "acme/other#7"}, code: NotConfigured, err: "not in FACTORY_REPOS"},
		{name: "locate without a number", cfg: good, args: []string{"locate", "acme/app"}, code: Usage, err: "usage"},
		{name: "no subcommand", cfg: good, code: Usage, err: "usage"},
		{name: "an unknown subcommand", cfg: good, args: []string{"nope"}, code: Usage, err: "usage"},
		{name: "help needs no config", env: mapEnv{"FACTORY_CONFIG": filepath.Join(dir, "none")}, args: []string{"--help"}, code: OK},
		{name: "no config at the path", env: mapEnv{"FACTORY_CONFIG": filepath.Join(dir, "none")}, args: []string{"env"}, code: Usage, err: "no local config"},
		{name: "a directory as the config", env: mapEnv{"FACTORY_CONFIG": dir}, args: []string{"env"}, code: Refused, err: "not a regular file"},
		{name: "a config path under a file (exists, can't be read)", env: mapEnv{"FACTORY_CONFIG": filepath.Join(notDir, "config")}, args: []string{"env"}, code: Refused, err: "can't be read"},
		{name: "an empty config", cfg: "", args: []string{"roots"}, code: Refused, err: ":1: no key is set"},
		{name: "a command in the config", cfg: good + "touch /tmp/x\n", args: []string{"env"}, code: Refused, err: ":3:"},
		{name: "a substitution in a value", cfg: "FACTORY_PROMPTS=\"$(echo /x)\"\n", args: []string{"env"}, code: Refused, err: ":1:"},
		{name: "a repeated key", cfg: "FACTORY_PROMPTS=/a\nFACTORY_PROMPTS=/b\n", args: []string{"env"}, code: Refused, err: "first at line 1"},
		{name: "an unknown key", cfg: "FACTORY_PROMPT_DIR=/a\n", args: []string{"env"}, code: Refused, err: "FACTORY_PROMPT_DIR"},
		{name: "a malformed repo entry", cfg: "FACTORY_REPOS=( \"acme/app|relative|/src\" )\n", args: []string{"roots"}, code: Refused},
		{name: "a delete root of /", cfg: "FACTORY_REPOS=()\nFACTORY_DELETE_ROOTS=/\n", env: mapEnv{"HOME": dir}, args: []string{"delete-roots"}, code: Refused, err: "'/'"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, _, stderr := run(t, c.cfg, c.env, c.args...)
			if code != c.code {
				t.Fatalf("exit %d, want %d; stderr %q", code, c.code, stderr)
			}
			if c.err != "" && !strings.Contains(stderr, c.err) {
				t.Fatalf("stderr %q lacks %q", stderr, c.err)
			}
		})
	}
}

func TestRunOutput(t *testing.T) {
	cfg := "FACTORY_REPOS=( \"acme/app|/notes/My Vault/w|/src/app\" \"a/b|/w2|/c2\" )\nPUBLIC_ARTIFACT_DENY_FILE=\"/notes/deny list.txt\"\n"
	cases := []struct {
		name string
		env  mapEnv
		args []string
		want string
	}{
		{name: "locate", args: []string{"locate", "acme/app#7"}, want: "repo=acme/app\nnumber=7\nwork_dir=/notes/My\\ Vault/w/7\nmanifest=/notes/My\\ Vault/w/7/manifest.md\nclone=/src/app\n"},
		{name: "roots", args: []string{"roots"}, want: "/notes/My Vault/w\n/w2\n"},
		{name: "clones", args: []string{"clones"}, want: "/src/app\n/c2\n"},
		{name: "env, the environment fills a key the config leaves out", env: mapEnv{"FACTORY_PROMPTS": "/from-env"}, args: []string{"env"},
			want: "PUBLIC_ARTIFACT_DENY_FILE=/notes/deny\\ list.txt\nFACTORY_PROMPTS=/from-env\nFACTORY_REPORTS=''\nFACTORY_NOTES_REPO=''\nFACTORY_TRACKER_BUDGET=''\nFACTORY_SCRATCH_ROOT=''\nFACTORY_PROJECTS_ROOT=''\nFACTORY_DELETE_ROOTS=''\nFACTORY_HOME=''\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			code, stdout, stderr := run(t, cfg, c.env, c.args...)
			if code != OK || stdout != c.want {
				t.Fatalf("exit %d, stdout %q, stderr %q; want %q", code, stdout, stderr, c.want)
			}
		})
	}
}

// bash5 is a bash of major version 5 or later, whose printf %q is the one
// Quote matches (bash 3.2 leaves a leading ~ unescaped; factory#134 review
// attempt 1 F2). make go runs the tests in the golang image, which has bash 5.
func bash5(t *testing.T) string {
	t.Helper()
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash on PATH")
	}
	out, err := exec.Command(bash, "-c", `echo "${BASH_VERSINFO[0]}"`).Output() //nolint:gosec // G204: a fixed command
	if err != nil {
		t.Fatalf("bash: %v", err)
	}
	if v := strings.TrimSpace(string(out)); v < "5" || len(v) != 1 {
		t.Skipf("bash %s on PATH; Quote is pinned to bash 5 (make go)", v)
	}
	return bash
}

// bashQuote runs bash's printf %q on each of ss in one process, in a UTF-8
// locale: in the C locale bash writes non-ASCII bytes as $'\ooo'. Each result
// is followed by a NUL, which no input holds.
func bashQuote(t *testing.T, bash string, ss []string) []string {
	t.Helper()
	cmd := exec.Command(bash, "-c", `for s in "$@"; do printf '%q\0' "$s"; done`, "_") //nolint:gosec // G204: the test runs bash on its own corpus
	cmd.Args = append(cmd.Args, ss...)
	cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("bash: %v", err)
	}
	got := strings.Split(string(out), "\x00")
	if len(got) != len(ss)+1 {
		t.Fatalf("bash printed %d results for %d inputs", len(got)-1, len(ss))
	}
	return got[:len(ss)]
}

// TestQuoteMatchesBash pins Quote against bash 5's printf %q on a fixed corpus,
// the ~ forms and control characters included.
func TestQuoteMatchesBash(t *testing.T) {
	bash := bash5(t)
	corpus := []string{"", "/plain/path", "/with space", "it's", `say "hi"`, "a$b", "a`b`", "back\\slash",
		"semi;colon", "amp&er", "pipe|x", "(paren)", "{brace}", "[bracket]", "glob*?", "hash#", "x=y", "comma,dot.",
		"/naïve/ünïcode", "日本", "plus+minus-", "at@percent%", "caret^", "excl!", "lt<gt>", "colon:a",
		"~", "~/x", "/p:~", "/a=~b", "x~y", "/a:~/b=~c", "~~", "#~", ":~", "=~", "a=b=~",
		"/a\nb", "\n", "/a\tb", "\r", "\x1b", "\x7f", "\x01", "a\nb'c\\d", "~\n", "\a\b\v\f",
		"\xff", "a\xc2\x85b", "\xc2\xa0x", "é\n"}
	want := bashQuote(t, bash, corpus)
	for i, s := range corpus {
		if got := Quote(s); got != want[i] {
			t.Errorf("Quote(%q) = %q, bash %q", s, got, want[i])
		}
	}
}

// TestQuotePropertyMatchesBash compares Quote with bash 5's printf %q on
// generated values over the characters that have broken it: newline and other
// control characters, ~ (and the : and = before which it is special), both
// quotes, $, backtick, backslash, space and #. The seed is fixed so a failure
// reproduces; each run checks 2000 values.
func TestQuotePropertyMatchesBash(t *testing.T) {
	bash := bash5(t)
	alphabet := []string{"\n", "~", "'", "\"", "$", "`", "\\", " ", "\t", "#", ":", "=", "/", "a", "Z", "\r", "\x1b", "\x7f", "\x01", "!", "*", "{", "é"}
	r := rand.New(rand.NewPCG(134, 1)) //nolint:gosec // G404: a reproducible test generator, not a secret
	var ss []string
	for range 2000 {
		var b strings.Builder
		for range r.IntN(12) {
			b.WriteString(alphabet[r.IntN(len(alphabet))])
		}
		ss = append(ss, b.String())
	}
	want := bashQuote(t, bash, ss)
	fails := 0
	for i, s := range ss {
		if got := Quote(s); got != want[i] {
			fails++
			if fails <= 10 {
				t.Errorf("Quote(%q) = %q, bash %q", s, got, want[i])
			}
		}
	}
	if fails > 0 {
		t.Errorf("%d of %d generated values differ", fails, len(ss))
	}
}

// TestLoadRefusesControlInEnv: a key the config leaves out is filled from the
// environment (D6); a control character there is refused like one in the
// file, so no newline reaches a root or an eval'd line (factory#134 review
// attempt 1 F1).
func TestLoadRefusesControlInEnv(t *testing.T) {
	for _, v := range []string{"/a\n/b", "/a\rb", "/a\x1bb", "/a\tb", "/a\x7fb"} {
		code, stdout, stderr := run(t, "FACTORY_REPOS=( \"a/b|/w|/c\" )\n", mapEnv{"FACTORY_SCRATCH_ROOT": v}, "env")
		if code != Refused || stdout != "" || !strings.Contains(stderr, "FACTORY_SCRATCH_ROOT") {
			t.Errorf("env with FACTORY_SCRATCH_ROOT=%q: exit %d, stdout %q, stderr %q; want 3 naming the key", v, code, stdout, stderr)
		}
	}
}
