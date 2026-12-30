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

// factory#222: the review commit the coordinator makes is the agent account's,
// whatever identity the coordinator's own environment holds (fixture201 sets
// t@example.invalid there).
func TestReviewCommitIsTheAgentAccounts(t *testing.T) {
	e, it, head, _ := fixture201(t)
	e.AgentName, e.AgentEmail = "acme-bot", "12+acme-bot@users.noreply.github.com"
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	want := "acme-bot <12+acme-bot@users.noreply.github.com> acme-bot <12+acme-bot@users.noreply.github.com>"
	if got := g(t, e.RepoDir, "log", "-1", "--format=%an <%ae> %cn <%ce>", nh); got != want {
		t.Errorf("the review commit is %q, want %q", got, want)
	}
}

// With no identity nothing is committed or pushed.
func TestReviewCommitNeedsAnIdentity(t *testing.T) {
	e, it, head, _ := fixture201(t)
	e.AgentName, e.AgentEmail = "", ""
	if _, err := e.commitReview(it, reviewFile(t), 1, head); err == nil || !strings.Contains(err.Error(), "agent account") {
		t.Fatalf("err = %v, want a refusal naming the agent account", err)
	}
	if tip := g(t, e.RepoDir, "ls-remote", "origin", "refs/heads/"+br201); !strings.HasPrefix(tip, head) {
		t.Errorf("origin's branch moved: %s, want %s", tip, head)
	}
}

// Review 1 F1, F3: factory run refuses a config that gives no identity before
// the loop starts, and the environment never fills it in.
func TestRunRefusesWithNoAgentIdentity(t *testing.T) {
	root := t.TempDir()
	for _, d := range []string{"repo", "scratch", "reports", "gh-agent"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	deny := filepath.Join(root, "deny.txt")
	if err := os.WriteFile(deny, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "factory.yaml"), []byte("owner: some-person\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	base := fmt.Sprintf("FACTORY_REPOS=(\n  \"o/r|%[1]s/work|%[1]s/repo\"\n)\nPUBLIC_ARTIFACT_DENY_FILE=%[1]s/deny.txt\nFACTORY_SCRATCH_ROOT=%[1]s/scratch\nFACTORY_NOTES_REPO=%[1]s/notes\nFACTORY_REPORTS=%[1]s/reports\n", root)
	id := map[string]string{"FACTORY_AGENT_ACCOUNT": "acme-bot", "FACTORY_COMMIT_IDENTITIES": "12+acme-bot@users.noreply.github.com", "FACTORY_AGENT_GH_CONFIG_DIR": filepath.Join(root, "gh-agent")}
	for _, missing := range []string{"FACTORY_AGENT_ACCOUNT", "FACTORY_COMMIT_IDENTITIES", "FACTORY_AGENT_GH_CONFIG_DIR", ""} {
		text := base
		for k, v := range id {
			if k != missing {
				text += k + "=" + v + "\n"
			}
		}
		cfg := filepath.Join(root, "config")
		if err := os.WriteFile(cfg, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		env := env215{"FACTORY_CONFIG": cfg}
		for k, v := range id {
			env[k] = v
		}
		var out, errb bytes.Buffer
		started := errors.New("the loop started")
		var got error
		func() {
			defer func() {
				if r := recover(); r != nil {
					got = r.(error)
				}
			}()
			code := Main([]string{"--phase", "Fixture", "--minutes", "5", "o/r"},
				CmdOpts{Clone: root, Fresh: fresh, Env: env, NewEnv: func(e *Exec) Env {
					if e.AgentName != "acme-bot" || e.AgentEmail != id["FACTORY_COMMIT_IDENTITIES"] {
						t.Errorf("the loop started as %q <%s>", e.AgentName, e.AgentEmail)
					}
					panic(started)
				}}, &out, &errb)
			if code != Refused || !strings.Contains(errb.String(), missing) {
				t.Errorf("no %s in the file: exit %d, %s", missing, code, errb.String())
			}
		}()
		if (got == started) != (missing == "") { //nolint:errorlint // the test's own value, recovered
			t.Errorf("no %q in the file: the loop started: %v", missing, got)
		}
	}
}
