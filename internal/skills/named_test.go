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
		{"new in prose declares nothing", "A new skill, `concurrency`.", []string{"concurrency"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := Named(c.spec); !slices.Equal(got, c.want) {
				t.Errorf("Named = %v, want %v", got, c.want)
			}
		})
	}
}
