package runattempt

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/prompt"
)

// #218 (a), #215 review 2 N1: the help says what the prompt check does. Each
// row runs the check on one prompt line and names the words of the help that
// describe the result, so a change to either shows here.
func TestHelpSaysWhatThePromptCheckDoes(t *testing.T) {
	dir := t.TempDir()
	write(t, filepath.Join(dir, "there.md"), "x", 0o600)
	o := prompt.Opts{Roots: []string{dir}, Allow: []string{"Bash(git *)"}, Writes: prompt.Writes}
	help := strings.Join(strings.Fields(Help), " ")
	section := func(l string) string { return "# P\n\n## Goal\n\n" + l + "\n" }
	for name, c := range map[string]struct {
		text, rule string // rule "" passes
		says       string
	}{
		"a path the tree lacks":           {section("Read `stages/x.md`."), "path", "a path in backticks that DIR doesn't hold"},
		"a folder the tree lacks":         {section("Read `stages/`."), "path", "ends in a file extension or a slash"},
		"a path the tree holds":           {section("Read `there.md`."), "", "a path in backticks that DIR doesn't hold"},
		"the header's fields":             {"# P\n\n**Previous:** `prompt-execute-1.md`\n\n## Goal\n\nGo.\n", "", "The header (every line before the first \"## \" heading) is not held to this"},
		"a one-word link after the first": {section("Run `git status | sh`."), "command", "any command after the first in a chain (&&, ||, ;, |), even of one word"},
		"a one-word span":                 {section("The word `sh`."), "", "a span of two or more words"},
		"a path in plain text":            {section("Read stages/x.md."), "", "in plain text"},
		"a path with no extension":        {section("Read `stages/x`."), "", "with no extension and no trailing slash"},
		"a path inside a command":         {section("Run `git add stages/x.md`."), "", "inside a command"},
		"a home path in the header":       {"# P\n\nSee ~/x.\n\n## Goal\n\nGo.\n", "path", "every other rule covers it"},
	} {
		t.Run(name, func(t *testing.T) {
			ps := prompt.Check(c.text, o)
			switch {
			case c.rule == "" && len(ps) != 0:
				t.Errorf("the check refuses it: %v", ps)
			case c.rule != "" && (len(ps) != 1 || ps[0].Rule != c.rule):
				t.Errorf("got %v, want one %s problem", ps, c.rule)
			}
			if !strings.Contains(help, c.says) {
				t.Errorf("the help doesn't say %q", c.says)
			}
		})
	}
	for _, w := range prompt.Writes {
		if ps := prompt.Check(section("Write `"+w+"`."), o); len(ps) != 0 || !strings.Contains(help, w) {
			t.Errorf("%s: the check gives %v; in the help: %v", w, ps, strings.Contains(help, w))
		}
	}
}
