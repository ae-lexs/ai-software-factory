package runattempt

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	agentName  = "acme-bot"
	agentEmail = "12+acme-bot@users.noreply.github.com"
	// identityCfg is the two config keys the child's identity comes from.
	identityCfg = "FACTORY_AGENT_ACCOUNT=" + agentName + "\nFACTORY_COMMIT_IDENTITIES=\"" + agentEmail + " person@example.invalid\"\n"
)

// identity is identityCfg and the agent account's gh config folder (#296).
func (f *fx) identity() string {
	return identityCfg + "FACTORY_AGENT_GH_CONFIG_DIR=\"" + f.ghDir + "\"\n"
}

// factory#222: the child's git identity is the agent account's, from the local
// config, whatever the caller's environment and the machine's git config say.
// The stub child makes a real commit in its worktree.
func TestChildCommitsAsTheAgentAccount(t *testing.T) {
	f := newFx(t)
	person := "[user]\n\tname = person\n\temail = person@example.invalid\n"
	global := filepath.Join(f.dir, ".gitconfig") // HOME is f.dir
	write(t, global, person, 0o600)
	local := filepath.Join(f.clone, ".git", "config")
	before := readFile(t, local)
	for k, v := range map[string]string{
		"GIT_AUTHOR_NAME": "caller", "GIT_AUTHOR_EMAIL": "caller@example.invalid", "GIT_COMMITTER_NAME": "caller", "GIT_COMMITTER_EMAIL": "caller@example.invalid",
		"FACTORY_AGENT_ACCOUNT": "caller", "FACTORY_COMMIT_IDENTITIES": "caller@users.noreply.github.com",
	} {
		f.env[k] = v
	}
	f.stub(t, `git commit -q --allow-empty -m child >&2 || exit 7
printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s","num_turns":1}' "$sid"`)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	want := fmt.Sprintf("child %[1]s <%[2]s> %[1]s <%[2]s>", agentName, agentEmail)
	if got := tgit(t, f.workdir, "log", "-1", "--format=%s %an <%ae> %cn <%ce>"); got != want {
		t.Errorf("the child's commit is %q, want %q", got, want)
	}
	// No git config file is written, shared or per clone.
	if got := readFile(t, global); got != person {
		t.Errorf("the global git config changed: %q", got)
	}
	if got := readFile(t, local); got != before {
		t.Errorf("the clone's git config changed: %q, was %q", got, before)
	}
	if _, err := os.Stat(filepath.Join(f.clone, ".git", "worktrees", "wt", "config.worktree")); err == nil {
		t.Error("the worktree got a git config of its own")
	}
}

// A config that gives no single identity refuses before any launch, with the
// prompt as it was; the caller's environment never fills it in.
func TestNoAgentIdentityRefusesBeforeTheLaunch(t *testing.T) {
	for _, c := range []struct{ name, cfg, want string }{
		{"no account", "FACTORY_COMMIT_IDENTITIES=\"" + agentEmail + "\"\n", "FACTORY_AGENT_ACCOUNT"},
		{"no identities", "FACTORY_AGENT_ACCOUNT=" + agentName + "\n", "FACTORY_COMMIT_IDENTITIES"},
		{"only a person", "FACTORY_AGENT_ACCOUNT=" + agentName + "\nFACTORY_COMMIT_IDENTITIES=\"person@example.invalid\"\n", "FACTORY_COMMIT_IDENTITIES"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFx(t)
			f.env["FACTORY_AGENT_ACCOUNT"], f.env["FACTORY_COMMIT_IDENTITIES"] = agentName, agentEmail
			write(t, f.cfg, fmt.Sprintf("FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE=%q\nFACTORY_AGENT_GH_CONFIG_DIR=%q\n%s", f.deny, f.ghDir, c.cfg), 0o600)
			before := readFile(t, f.prompt)
			code, _, errs := f.run(t)
			if code != NotReady || !strings.Contains(errs, c.want) {
				t.Errorf("exit %d, stderr %q; want %d naming %s", code, errs, NotReady, c.want)
			}
			if f.childRan() {
				t.Error("the child ran")
			}
			if readFile(t, f.prompt) != before {
				t.Error("the prompt changed")
			}
		})
	}
}
