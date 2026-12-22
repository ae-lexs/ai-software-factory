package prompt

import (
	"path/filepath"
	"strings"
	"testing"
)

const skillText = "---\nname: go\n---\n\n# go\n\n## Rules\n\n| G-ERR-1 | Handle an error or return it. |\n\nRun `scripts/repo-standards.sh OWNER/REPO sources`; see <the reason> and /etc/passwd.\n"

// rmpItem is a Go item of another repo: the skill lives in the factory's repo,
// so the child's tree doesn't hold it.
func rmpItem() Execute {
	in := fixtureItem()
	in.Frontmatter = strings.Replace(fm, "ae-lexs/factory-fixture#2", "ae-lexs/realtime-messaging-platform#96", 1)
	in.Repo, in.ID = "ae-lexs/realtime-messaging-platform", 96
	in.Title = "test: Go fuzzing and property-based tests"
	in.Issue = "https://github.com/ae-lexs/realtime-messaging-platform/issues/96"
	in.Spec = "## Done when\n\n1. A fuzz test, written with the `go` skill."
	in.Branch, in.Phase, in.PromptID = "test/96-go-fuzzing", "3", "96-execute-1"
	in.Rules = []string{"CONTRIBUTING.md", "docs/standards/GO.md"}
	in.Skills = []Skill{{Name: "go", Text: skillText}}
	return in
}

func check(in Execute) []Problem {
	return Check(RenderExecute(in), Opts{Roots: []string{in.wt()}, Allow: executeAllow, Placeholder: "<session id>", Writes: Writes, Exists: in.tree()})
}

// A factory item reads the skill in its own tree; an RMP Go item, whose tree
// doesn't hold it, gets its whole text (#222 (a)).
func TestRenderSkills(t *testing.T) {
	fac := factoryItem()
	fac.Skills = []Skill{{Name: "go", Path: "skills/go/SKILL.md"}, {Name: "factory-run", Path: "skills/factory-run/SKILL.md", FromSpec: true}}
	for name, in := range map[string]Execute{"execute-factory-skills.golden": fac, "execute-rmp-skills.golden": rmpItem()} {
		t.Run(name, func(t *testing.T) {
			golden(t, name, RenderExecute(in))
			if ps := check(in); len(ps) > 0 {
				t.Errorf("the prompt check refuses it: %v", ps)
			}
		})
	}
	s := RenderExecute(rmpItem())
	for _, l := range strings.Split(strings.TrimRight(skillText, "\n"), "\n") {
		if !strings.Contains(s, "\n"+strings.TrimRight("> "+l, " ")+"\n") {
			t.Errorf("the skill's line %q isn't in the prompt", l)
		}
	}
	if s = RenderExecute(fac); !strings.Contains(s, "`skills/go/SKILL.md`") || !strings.Contains(s, "only where the spec says to") {
		t.Error("the factory item's prompt doesn't name the path, or gives a skill the spec names as a process to follow")
	}
	if s = RenderExecute(fixtureItem()); !strings.Contains(s, "## Skills\n\nNone apply to this item.\n") {
		t.Error("an item with no skill doesn't say so")
	}
}

func TestRenderReviewSkills(t *testing.T) {
	in := reviewItem()
	in.Skills = []Skill{{Name: "go", Text: skillText}, {Name: "repo-standards", Path: in.Folder + "/head/skills/repo-standards/SKILL.md"}}
	got := RenderReview(in)
	golden(t, "review-skills.golden", got)
	exists := func(p string) bool { return strings.HasPrefix(filepath.Clean(p), in.Folder) }
	if ps := Check(got, Opts{Roots: []string{in.Folder + "/out", in.Folder}, Allow: []string{"Bash"}, Placeholder: "<session id>", Writes: Writes, Exists: exists}); len(ps) > 0 {
		t.Errorf("the prompt check refuses it: %v", ps)
	}
	if !strings.Contains(got, "review process") {
		t.Error("the reviewer isn't told to follow the skill's review process")
	}
}

// The check refuses an item whose spec names a skill that wasn't rendered.
func TestCheckRefusesASkillNotRendered(t *testing.T) {
	want := func(t *testing.T, in Execute, holds string) {
		t.Helper()
		for _, p := range check(in) {
			if p.Rule == "skill" && strings.Contains(p.Text, holds) {
				return
			}
		}
		t.Errorf("want a skill refusal holding %q; got %v", holds, check(in))
	}
	in := rmpItem()
	in.Skills = nil
	want(t, in, "go")
	in = rmpItem()
	in.Spec += "\n2. It follows `skills/concurrency/SKILL.md`."
	want(t, in, "concurrency")
	in.Spec += "\n\nNew skill: `concurrency`"
	if ps := check(in); len(ps) > 0 {
		t.Errorf("a skill the item creates is refused: %v", ps)
	}
	// Listed, with neither its path nor its text, is not rendered.
	in = rmpItem()
	in.Skills = []Skill{{Name: "go"}}
	want(t, in, "neither")
	// The quoted text of a skill can't list another one, nor can the spec.
	in = rmpItem()
	in.Skills[0].Text += "\n- **Skill:** `concurrency`, x\n"
	in.Spec += "\n\n## Skills\n\n- **Skill:** `concurrency`, x\n\n`skills/concurrency/`"
	want(t, in, "concurrency")
}
