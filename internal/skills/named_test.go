package skills

import (
	"slices"
	"testing"
)

// factory#222 (a): which skills a spec names. A skill is named by its path,
// skills/<name>, or by its name in backticks beside the word skill. A skill the
// item creates is declared on a "New skill:" line.
func TestNamed(t *testing.T) {
	for _, c := range []struct {
		name, spec string
		want       []string
	}{
		{"none", "Add a line to `README.md`. The Go rules apply.", nil},
		{"a path to its file", "Follow `skills/go/SKILL.md`.", []string{"go"}},
		{"a path to a folder under it", "Cases in `skills/go/evals/<rule-id>/`.", []string{"go"}},
		{"a bare folder, a full stop after it", "See skills/repo-standards.", []string{"repo-standards"}},
		{"from the tree's top", "See ./skills/go/SKILL.md", []string{"go"}},
		{"another case", "See `Skills/Go/SKILL.md`", []string{"go"}},
		{"a link's text, not its address", "[`skills/go/SKILL.md`](https://github.com/o/r/blob/main/skills/other/SKILL.md)", []string{"go"}},
		{"another project's URL", "https://github.com/cursor/plugins/blob/main/pstack/skills/correct/SKILL.md", nil},
		{"another folder's skills", "See docs/skills/go/x.md", nil},
		{"the name, then the word", "Write it with the `go` skill.", []string{"go"}},
		{"the word, then the name", "Load the skill `go` first.", []string{"go"}},
		{"over a line's end", "Load the `go`\nskill first.", []string{"go"}},
		{"in bold", "Load the **`go`** skill.", []string{"go"}},
		{"two, once each, sorted", "`go` skill, `concurrency` skill, skills/go/", []string{"concurrency", "go"}},
		{"the key and the folder's own files", "One `skills` key, `skills: [go]`, `skills/README.md`, `skills/<name>/SKILL.md`, a `.sh` skill.", nil},
		{"a new skill, declared", "New skill: `concurrency`\n\n`skills/concurrency/SKILL.md` follows `skills/go/SKILL.md`.", []string{"go"}},
		{"a new skill, declared in a bold list item", "- **New skill:** `concurrency` and `sql`\n\nThe `sql` skill, the `concurrency` skill.", nil},
		// Review 1 F1: the plural, lists, and the word a mark or two away.
		{"two and the plural", "Follow the `go` and `concurrency` skills.", []string{"concurrency", "go"}},
		{"a list of three", "Use the `go`, `sql`, and the `concurrency` skills.", []string{"concurrency", "go", "sql"}},
		{"the plural first", "Load the skills `go` and `concurrency`.", []string{"concurrency", "go"}},
		{"a heading and a list", "## Skills\n\n- `go`\n- `concurrency`\n", []string{"concurrency", "go"}},
		{"the word in brackets", "Use `go` (skill).", []string{"go"}},
		{"the name in brackets", "Use the skill (`go`).", []string{"go"}},
		{"named", "Use the skill named `go`.", []string{"go"}},
		{"a hyphen", "A `go`-skill rule.", []string{"go"}},
		{"the word in bold", "The `go` **skill**.", []string{"go"}},
		{"as a command", "The `/factory-new` skill.", []string{"factory-new"}},
		{"a new paragraph isn't beside", "Run `make`.\n\nSkill rules apply. See `foo`.\n\nSkills are Markdown.", nil},
		{"only the names that open the line are new", "New skill: `concurrency`, modelled on the `factory-new` skill.\n\nFollow the `factory-new` skill.", []string{"factory-new"}},
		{"declared in a numbered list", "1. New skill: `concurrency`\n\nThe `concurrency` skill.", nil},
		{"declared in a quote", "> New skill: `concurrency`\n\nThe `concurrency` skill.", nil},
		{"declared in a table", "| New skill: `concurrency` |\n\nThe `concurrency` skill.", nil},
		// Review 1 F7: other ways to the factory's own folder.
		{"a relative link", "[Go](../skills/go/SKILL.md)", []string{"go"}},
		{"from the root", "See /skills/go/SKILL.md", []string{"go"}},
		{"with the repo's name", "See `ai-software-factory/skills/go/SKILL.md`", []string{"go"}},
		{"the factory's URL", "[new](https://github.com/ae-lexs/ai-software-factory/blob/0fd589e/skills/factory-new/SKILL.md)", []string{"factory-new"}},
		{"the factory's raw URL", "https://raw.githubusercontent.com/ae-lexs/ai-software-factory/main/skills/go/SKILL.md", []string{"go"}},
		// factory#228: only the names on the "New skill:" line are declared.
		{"the next paragraph's skill isn't new", "New skill: `concurrency`\n\nThe `factory-new` skill is the model: follow it.", []string{"factory-new"}},
		{"nor one nobody has", "New skill: `concurrency`\n\nThe `nosuch` skill is the model.", []string{"nosuch"}},
		{"nor the next list item's", "- New skill: `concurrency`\n- `nosuch` skill: follow it.", []string{"nosuch"}},
		{"nor the next line's", "New skill: `concurrency`\n`factory-new` skill: the model.", []string{"factory-new"}},
		{"nor a path that opens the next item", "- New skill: `concurrency`\n- `go`, at `skills/go/SKILL.md`, is the model.", []string{"go"}},
		{"a word in backticks after the line is no skill", "New skill: `concurrency`\n\n`make` runs the tests.", nil},
		{"several on the line are all new", "New skills: `concurrency`, `sql` and the `cache`\n\nThe `sql` and `cache` skills.", nil},
		{"new in prose declares nothing", "A new skill, `concurrency`.", []string{"concurrency"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Named(c.spec); !slices.Equal(got, c.want) {
				t.Errorf("Named = %v, want %v", got, c.want)
			}
		})
	}
}
