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
			want: "PUBLIC_ARTIFACT_DENY_FILE=/notes/deny\\ list.txt\nFACTORY_PROMPTS=/from-env\nFACTORY_REPORTS=''\nFACTORY_NOTES_REPO=''\nFACTORY_TRACKER_BUDGET=''\nFACTORY_SCRATCH_ROOT=''\nFACTORY_PROJECTS_ROOT=''\nFACTORY_DELETE_ROOTS=''\nFACTORY_AGENT_ACCOUNT=''\nFACTORY_AGENT_GH_CONFIG_DIR=''\nFACTORY_COMMIT_IDENTITIES=''\nFACTORY_HOME=''\n"},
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

// TestQuotePropertyMatchesBash checks the reader's promise over generated
// values drawn from all of Unicode (factory#134 review attempt 2 F1): each
// value, put in the config as a double-quoted value and given through the
// environment, is either refused with exit 3 or printed by env as bash 5's
// printf %q prints it, byte for byte. Half the characters come from all code
// points (U+0001 to U+10FFFF, surrogates included as invalid UTF-8 bytes) and
// half from the characters that have broken Quote before (newline and other
// control characters, ~ and the : and = before which it is special, both
// quotes, $, backtick, backslash, space, #), so both outcomes are exercised.
// The seed is fixed so a failure reproduces; each run checks 3000 values.
func TestQuotePropertyMatchesBash(t *testing.T) {
	bash := bash5(t)
	special := []string{"\n", "~", "'", "\"", "$", "`", "\\", " ", "\t", "#", ":", "=", "/", "a", "Z", "\r", "\x1b", "\x7f", "\x01", "!", "*", "{", "é"}
	r := rand.New(rand.NewPCG(134, 2)) //nolint:gosec // G404: a reproducible test generator, not a secret
	var ss []string
	for range 3000 {
		var b strings.Builder
		for range r.IntN(12) {
			if r.IntN(2) == 0 {
				b.WriteString(special[r.IntN(len(special))])
				continue
			}
			c := 1 + r.Int32N(0x10FFFF) // a rune; no NUL: no argv or environment value holds one
			if c >= 0xD800 && c <= 0xDFFF {
				// A surrogate has no UTF-8 form: write the 3 bytes Go would
				// refuse to encode, an invalid sequence.
				d := int(c - 0xD800)
				b.WriteByte(0xED)
				b.WriteByte(contBytes[32+d>>6]) // 0xA0-0xBF
				b.WriteByte(contBytes[d&0x3F])  // 0x80-0xBF
				continue
			}
			b.WriteRune(c)
		}
		ss = append(ss, b.String())
	}
	want := bashQuote(t, bash, ss)
	fails, accepted := 0, 0
	check := func(how, s, want string, code int, stdout, stderr string) {
		switch {
		case code == Refused && stdout == "":
		case code == OK && stdout == "FACTORY_HOME="+want+"\n":
			accepted++
		default:
			fails++
			if fails <= 10 {
				t.Errorf("%s %q: exit %d, stdout %q, stderr %q; want exit 3, or FACTORY_HOME=%s", how, s, code, stdout, stderr, want)
			}
		}
	}
	for i, s := range ss {
		// In the file the value sits inside double quotes, so a value holding
		// a " would be read as another value (`"a"""` is a): that value goes
		// through the environment only, which carries it unchanged.
		if !strings.Contains(s, "\"") {
			code, stdout, stderr := run(t, "FACTORY_REPOS=()\nFACTORY_HOME=\""+s+"\"\n", nil, "env")
			check("config", s, want[i], code, lastLine(stdout), stderr)
		}
		code, stdout, stderr := run(t, "FACTORY_REPOS=()\n", mapEnv{"FACTORY_HOME": s}, "env")
		check("environment", s, want[i], code, lastLine(stdout), stderr)
	}
	if fails > 0 {
		t.Errorf("%d checks neither refused nor matched bash", fails)
	}
	t.Logf("%d values generated over all of Unicode: %d checks accepted and quoted as bash 5, the rest refused with exit 3", len(ss), accepted)
	if accepted == 0 {
		t.Errorf("no generated value was accepted: the property checked only refusals")
	}
}

// contBytes holds the 64 UTF-8 continuation bytes, 0x80 to 0xBF, in order.
const contBytes = "\x80\x81\x82\x83\x84\x85\x86\x87\x88\x89\x8a\x8b\x8c\x8d\x8e\x8f\x90\x91\x92\x93\x94\x95\x96\x97\x98\x99\x9a\x9b\x9c\x9d\x9e\x9f\xa0\xa1\xa2\xa3\xa4\xa5\xa6\xa7\xa8\xa9\xaa\xab\xac\xad\xae\xaf\xb0\xb1\xb2\xb3\xb4\xb5\xb6\xb7\xb8\xb9\xba\xbb\xbc\xbd\xbe\xbf"

// lastLine is env's last line (FACTORY_HOME is printed last, factory#114 D7),
// with its newline, or "" when env printed nothing.
func lastLine(s string) string {
	if s == "" {
		return ""
	}
	i := strings.LastIndex(strings.TrimSuffix(s, "\n"), "\n")
	return s[i+1:]
}

// TestLoadRefusesNonASCIIInEnv: a value from the environment holds only
// printable ASCII, like one in the file; any other character exits 3 naming
// the key and the character's position (factory#134 review attempt 2 F1).
func TestLoadRefusesNonASCIIInEnv(t *testing.T) {
	for _, c := range []struct{ v, msg string }{
		{"/a\u2028b", "character 3 (U+2028)"},
		{"/a\ufdd0", "character 3 (U+FDD0)"},
		{"/a\U000E0041", "character 3 (U+E0041)"},
		{"/caf\u00e9", "character 5 (U+00E9)"},
		// factory#134 review attempt 3 F1: C0, DEL, C1 and invalid UTF-8 from
		// the environment name the character's position too.
		{"/a\u0085b", "character 3 (U+0085 (a control character))"},
		{"/a\x1bb", "character 3 (U+001B (a control character))"},
		{"/a\x7fb", "character 3 (U+007F (a control character))"},
		{"/a\nb", "character 3 (U+000A (a control character))"},
		{"/a\xffb", "character 3 (the byte 0xFF (not valid UTF-8))"},
		{"/a\x85b", "character 3 (the byte 0x85 (not valid UTF-8))"},
		{"/a\ufffdb", "character 3 (U+FFFD)"},
	} {
		code, stdout, stderr := run(t, "FACTORY_REPOS=( \"a/b|/w|/c\" )\n", mapEnv{"FACTORY_SCRATCH_ROOT": c.v}, "env")
		if code != Refused || stdout != "" || !strings.Contains(stderr, "FACTORY_SCRATCH_ROOT") || !strings.Contains(stderr, c.msg) {
			t.Errorf("env with FACTORY_SCRATCH_ROOT=%q: exit %d, stdout %q, stderr %q; want 3 naming the key and %q", c.v, code, stdout, stderr, c.msg)
		}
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
