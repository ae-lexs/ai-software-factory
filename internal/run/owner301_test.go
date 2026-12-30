package run

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// factory#301: the pull request a child opens is assigned to the person who
// owns the work, factory.yaml's owner. gh's own word for "me" is the agent
// account since #296.
func TestPromptAssignsTheOwner(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	put301(t, filepath.Join(e.Clone, "factory.yaml"), "owner: some-person   # a comment\n")
	p, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	s := read(t, p)
	if !strings.Contains(s, "gh pr create --base main --head "+br201+" --assignee some-person --body-file pr-body.md") {
		t.Errorf("the prompt doesn't assign the owner:\n%s", s)
	}
	if strings.Contains(s, "@"+"me") {
		t.Error("the prompt still assigns the account the child is logged in as")
	}
}

// Without a usable owner the run refuses before the loop starts, so before
// anything is claimed (K1), and so does a render.
func TestRunRefusesWithNoOwner(t *testing.T) {
	for name, c := range map[string]struct{ yaml, why string }{
		"no owner key":         {"x: 1\n", "owner"},
		"an empty owner":       {"owner:\n", "owner"},
		"an empty string":      {"owner: \"\"\n", "owner"},
		"gh's word for me":     {"owner: \"@" + "me\"\n", "not a GitHub login"},
		"a flag":               {"owner: \"--web\"\n", "not a GitHub login"},
		"two words":            {"owner: a b\n", "not a GitHub login"},
		"a list":               {"owner: [some-person]\n", "owner"},
		"a number":             {"owner: 12\n", "owner"},
		"not YAML":             {"owner: [\n", "factory.yaml"},
		"the agent account":    {"owner: Acme-Bot\n", "agent account"},
		"no factory.yaml":      {"", "factory.yaml"},
		"a person: it starts":  {"owner: some-person\n", ""},
		"a comment: it starts": {"owner: some-person # who\n", ""},
	} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			for _, d := range []string{"repo", "scratch", "reports", "gh-agent"} {
				if err := os.MkdirAll(filepath.Join(root, d), 0o750); err != nil {
					t.Fatal(err)
				}
			}
			put301(t, filepath.Join(root, "deny.txt"), "x\n")
			if c.yaml != "" {
				put301(t, filepath.Join(root, "factory.yaml"), c.yaml)
			}
			cfg := filepath.Join(root, "config")
			put301(t, cfg, fmt.Sprintf("FACTORY_REPOS=(\n  \"o/r|%[1]s/work|%[1]s/repo\"\n)\nPUBLIC_ARTIFACT_DENY_FILE=%[1]s/deny.txt\nFACTORY_SCRATCH_ROOT=%[1]s/scratch\nFACTORY_NOTES_REPO=%[1]s/notes\nFACTORY_REPORTS=%[1]s/reports\nFACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=12+acme-bot@users.noreply.github.com\nFACTORY_AGENT_GH_CONFIG_DIR=%[1]s/gh-agent\n", root))
			var out, errb bytes.Buffer
			started := errors.New("the loop started")
			var got error
			code := -1
			func() {
				defer func() {
					if r := recover(); r != nil {
						got = r.(error)
					}
				}()
				code = Main([]string{"--phase", "Fixture", "--minutes", "5", "o/r"},
					CmdOpts{Clone: root, Fresh: fresh, Env: env215{"FACTORY_CONFIG": cfg}, NewEnv: func(*Exec) Env { panic(started) }}, &out, &errb)
			}()
			if c.why == "" {
				if got != started { //nolint:errorlint // the test's own value, recovered
					t.Fatalf("the loop didn't start: exit %d, %s", code, errb.String())
				}
				return
			}
			if got != nil || code != Refused || !strings.Contains(errb.String(), c.why) {
				t.Errorf("exit %d, started %v, %q; want a refusal naming %q", code, got, errb.String(), c.why)
			}
		})
	}
}

func put301(t *testing.T, p, s string) {
	t.Helper()
	if err := os.WriteFile(p, []byte(s), 0o600); err != nil {
		t.Fatal(err)
	}
}
