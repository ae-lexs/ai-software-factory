package config

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// factory#222: `factory config agent-identity` is the one identity the
// factory's agents commit as: FACTORY_AGENT_ACCOUNT and that account's GitHub
// noreply address in FACTORY_COMMIT_IDENTITIES. Anything but exactly one such
// address is a refusal (K1), never a guess and never a person's address.
func TestAgentIdentity(t *testing.T) {
	const person = "person@example.invalid"
	for _, c := range []struct {
		name, cfg string
		code      int
		out, errs string
	}{
		{"the noreply address with an id, among others", "FACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=\"" + person + " 12+acme-bot@users.noreply.github.com bot@example.invalid\"\n",
			OK, "name=acme-bot\nemail=12+acme-bot@users.noreply.github.com\n", ""},
		{"the noreply address with no id", "FACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=\"acme-bot@users.noreply.github.com\"\n",
			OK, "name=acme-bot\nemail=acme-bot@users.noreply.github.com\n", ""},
		{"case differs: matched, printed as listed", "FACTORY_AGENT_ACCOUNT=Acme-Bot\nFACTORY_COMMIT_IDENTITIES=\"12+acme-bot@Users.noreply.github.com\"\n",
			OK, "name=Acme-Bot\nemail=12+acme-bot@Users.noreply.github.com\n", ""},
		{"no account", "FACTORY_COMMIT_IDENTITIES=\"12+acme-bot@users.noreply.github.com\"\n", Refused, "", "FACTORY_AGENT_ACCOUNT"},
		{"an empty account", "FACTORY_AGENT_ACCOUNT=\"\"\nFACTORY_COMMIT_IDENTITIES=\"12+acme-bot@users.noreply.github.com\"\n", Refused, "", "FACTORY_AGENT_ACCOUNT"},
		{"an account that is no login", "FACTORY_AGENT_ACCOUNT=\"acme bot\"\nFACTORY_COMMIT_IDENTITIES=\"12+acme-bot@users.noreply.github.com\"\n", Refused, "", "not a GitHub login"},
		{"no identities", "FACTORY_AGENT_ACCOUNT=acme-bot\n", Refused, "", "FACTORY_COMMIT_IDENTITIES"},
		{"only a person's address", "FACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=\"" + person + "\"\n", Refused, "", "FACTORY_COMMIT_IDENTITIES"},
		{"another account's noreply address", "FACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=\"12+other-acme-bot@users.noreply.github.com 7+acme-bot2@users.noreply.github.com\"\n", Refused, "", "FACTORY_COMMIT_IDENTITIES"},
		{"two noreply addresses", "FACTORY_AGENT_ACCOUNT=acme-bot\nFACTORY_COMMIT_IDENTITIES=\"12+acme-bot@users.noreply.github.com acme-bot@users.noreply.github.com\"\n", Refused, "", "2 noreply addresses"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config")
			if err := os.WriteFile(p, []byte("FACTORY_REPOS=()\n"+c.cfg), 0o600); err != nil {
				t.Fatal(err)
			}
			var o, e bytes.Buffer
			code := Run([]string{"agent-identity"}, identityEnv{"FACTORY_CONFIG": p}, &o, &e)
			if code != c.code || o.String() != c.out || !strings.Contains(e.String(), c.errs) {
				t.Errorf("exit %d, stdout %q, stderr %q; want %d, %q, stderr holding %q", code, o.String(), e.String(), c.code, c.out, c.errs)
			}
			if c.code != OK && strings.Contains(e.String(), person) {
				t.Errorf("the refusal prints a person's address: %q", e.String())
			}
		})
	}
}

type identityEnv map[string]string

func (m identityEnv) Getenv(k string) string { return m[k] }

// Review 1 F1: Load fills a key the file leaves out from the environment; the
// agent's identity never is.
func TestAgentIdentityIsReadFromTheFileOnly(t *testing.T) {
	account, list := "FACTORY_AGENT_ACCOUNT=acme-bot\n", "FACTORY_COMMIT_IDENTITIES=\"12+acme-bot@users.noreply.github.com\"\n"
	for name, cfg := range map[string]string{"FACTORY_AGENT_ACCOUNT": list, "FACTORY_COMMIT_IDENTITIES": account} {
		t.Run(name, func(t *testing.T) {
			p := filepath.Join(t.TempDir(), "config")
			if err := os.WriteFile(p, []byte("FACTORY_REPOS=()\n"+cfg), 0o600); err != nil {
				t.Fatal(err)
			}
			var o, e bytes.Buffer
			env := identityEnv{"FACTORY_CONFIG": p, "FACTORY_AGENT_ACCOUNT": "acme-bot", "FACTORY_COMMIT_IDENTITIES": "12+acme-bot@users.noreply.github.com"}
			if code := Run([]string{"agent-identity"}, env, &o, &e); code != Refused || o.Len() != 0 || !strings.Contains(e.String(), name) {
				t.Errorf("only the environment has %s: exit %d, stdout %q, stderr %q", name, code, o.String(), e.String())
			}
		})
	}
}
