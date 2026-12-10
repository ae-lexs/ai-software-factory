package config

import (
	"bytes"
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

// TestQuoteMatchesBash pins Quote against bash's printf %q on the strings the
// grammar admits, with bash in a UTF-8 locale: in the C locale bash writes
// non-ASCII bytes as $'\ooo', which evals to the same string.
func TestQuoteMatchesBash(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("no bash on PATH")
	}
	corpus := []string{"", "/plain/path", "/with space", "it's", `say "hi"`, "a$b", "a`b`", "back\\slash",
		"semi;colon", "amp&er", "pipe|x", "(paren)", "{brace}", "[bracket]", "glob*?", "hash#", "x=y", "comma,dot.",
		"/naïve/ünïcode", "日本", "plus+minus-", "at@percent%", "caret^", "excl!", "lt<gt>", "colon:a"}
	for _, s := range corpus {
		cmd := exec.Command(bash, "-c", `printf %q "$1"`, "_", s) //nolint:gosec // G204: the test runs bash on a fixed corpus
		cmd.Env = append(os.Environ(), "LC_ALL=C.UTF-8")
		out, err := cmd.Output()
		if err != nil {
			t.Fatalf("bash: %v", err)
		}
		if got := Quote(s); got != string(out) {
			t.Errorf("Quote(%q) = %q, bash %q", s, got, out)
		}
	}
}
