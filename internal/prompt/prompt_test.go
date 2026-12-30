package prompt

import (
	"flag"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// The execute overlay's allow list (stages/overlays/execute.json).
var executeAllow = []string{"Read", "Glob", "Grep", "Edit", "Write", "Bash(git *)", "Bash(make *)", "Bash(gh *)"}

const fm = "---\ntype: compiled-prompt\nschema_version: 1\nwork_item: ae-lexs/factory-fixture#2\ncreated: 2026-12-21\n---\n"

func fixtureItem() Execute {
	return Execute{
		Frontmatter: fm, Repo: "ae-lexs/factory-fixture", Owner: "some-person", ID: 2,
		Title:  "docs: add the second fixture line to the README",
		Issue:  "https://github.com/ae-lexs/factory-fixture/issues/2",
		Spec:   "Canary item.\n\n## Done when\n\n1. `README.md` has `- fixture 2: <the line>`.\n2. A test in `make test` fails first.\n\nSee /Users/someone/notes and `scripts/session-check.sh --attempt x`.",
		Branch: "docs/2-add-the-second-fixture-line-to-the", Attempt: 1, Phase: "Fixture",
		PromptID: "2-execute-1", Previous: "none", Continues: "none", Entered: "2026-12-21T03:05:25Z", Created: "2026-12-21",
		Commands: Commands(executeAllow), Rules: []string{"CONTRIBUTING.md"}, PRTemplate: ".github/pull_request_template.md",
		FactoryRef: "0123456789abcdef0123456789abcdef01234567",
		StopPaths:  []string{".github/workflows/", ".gitleaks*", "Makefile"},
	}
}

// Review 1 F1: the earlier-review line names docs/work/<id>/review.md only
// when the tree has it.
func TestEarlierReviewIsNamedOnlyWhenThere(t *testing.T) {
	in := fixtureItem()
	if got := RenderExecute(in); strings.Contains(got, "/review.md") {
		t.Errorf("no earlier review, but the prompt names one")
	}
	in.EarlierReview = true
	if got := RenderExecute(in); !strings.Contains(got, "`docs/work/2/review.md`") {
		t.Errorf("an earlier review in the tree, but the prompt doesn't name it")
	}
}

func factoryItem() Execute {
	in := fixtureItem()
	in.Frontmatter = strings.Replace(fm, "ae-lexs/factory-fixture#2", "ae-lexs/ai-software-factory#149", 1)
	in.Repo, in.ID = "ae-lexs/ai-software-factory", 149
	in.Title = "Go skill from the handbook: rules with pinned sources, citation test, adapter loading, review lens"
	in.Issue = "https://github.com/ae-lexs/ai-software-factory/issues/149"
	in.Spec = "## Problem\n\nThe Go rules live in a handbook.\n\n## Done when\n\n1. A skill with pinned sources."
	in.Branch, in.Attempt, in.Phase = "feat/149-go-skill-from-the-handbook-rules", 2, "3"
	in.PromptID, in.Previous, in.Continues = "149-execute-2", "prompt-execute-1.md", "prompt-execute-1"
	in.Rules, in.PRTemplate = []string{"CONTRIBUTING.md", "standards/README.md"}, "templates/pr.md"
	in.EarlierReview = true
	return in
}

func reviewItem() Review {
	return Review{
		Frontmatter: fm, Repo: "ae-lexs/factory-fixture", ID: 2,
		Title: "docs: add the second fixture line to the README", Attempt: 1,
		PromptID: "2-review-1", Previous: "none", Entered: "2026-12-21T03:40:00Z", Created: "2026-12-21",
		Folder: "/scratch/run-1/2/review-2-1", Parts: []string{"spec.md", "pr-body.md", "diff.patch", "head/", "earlier/", "checks/"},
		FactoryRef: "0123456789abcdef0123456789abcdef01234567",
	}
}

func golden(t *testing.T, name, got string) {
	t.Helper()
	p := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(p, []byte(got), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(p) //nolint:gosec // G304: the package's own golden file
	if err != nil {
		t.Fatalf("%v (run go test ./internal/prompt -update to write it)", err)
	}
	if got != string(want) {
		t.Errorf("%s differs from the render (go test -update rewrites it):\n--- got\n%s", name, got)
	}
}

// Golden files of the rendered prompt: a fixture item and a factory-repo
// item (#215 done-when 8). Each passes the prompt check for an execute child
// in its own worktree.
func TestRenderExecuteGolden(t *testing.T) {
	for name, in := range map[string]Execute{"execute-fixture.golden": fixtureItem(), "execute-factory.golden": factoryItem()} {
		t.Run(name, func(t *testing.T) {
			got := RenderExecute(in)
			golden(t, name, got)
			if ps := Check(got, Opts{Roots: []string{in.wt()}, Allow: executeAllow, Placeholder: "<session id>", Writes: []string{"pr-body.md"}, Exists: in.tree()}); len(ps) > 0 {
				t.Errorf("the rendered prompt fails the prompt check: %v", ps)
			}
			// The live check of 2026-12-21: an inline multi-line --body was
			// denied, and a Makefile change stopped the line (D9).
			for _, want := range []string{"`" + in.Branch + "`", "## Steps\n\n1. Read", "> ", "**Ran in session:** `<session id>`", "**Stage entered:** `" + in.Entered + "`",
				"--body-file pr-body.md", "one plain command per call", ".gitleaks*, Makefile or", "stops the run for Alexis"} {
				if !strings.Contains(got, want) {
					t.Errorf("the render has no %q", want)
				}
			}
			// Nothing the child can't read: no vault path, no factory file by path.
			for _, bad := range []string{"docs/work/" + strconv.Itoa(in.ID) + "/manifest.md", "context.md", "scripts/session-check.sh", "constellational"} {
				before, _, _ := strings.Cut(got, "## Spec")
				_, after, _ := strings.Cut(got, "## Standing rules")
				if strings.Contains(before+after, bad) {
					t.Errorf("the render names %q, which the child can't read", bad)
				}
			}
		})
	}
}

func TestRenderReviewGolden(t *testing.T) {
	in := reviewItem()
	got := RenderReview(in)
	golden(t, "review-fixture.golden", got)
	// A reviewer reads its handed set, the folder above its workdir out/.
	parts := map[string]bool{in.Folder + "/out": true}
	for _, p := range in.Parts {
		parts[filepath.Join(in.Folder, p)] = true
	}
	exists := func(p string) bool { return parts[filepath.Clean(p)] }
	if ps := Check(got, Opts{Roots: []string{in.Folder + "/out", in.Folder}, Allow: []string{"Read", "Grep", "Glob", "Bash", "Edit(out/**)"}, Placeholder: "<session id>", Writes: []string{"review.md"}, Exists: exists}); len(ps) > 0 {
		t.Errorf("the rendered review prompt fails the prompt check: %v", ps)
	}
}

const good = "---\ntype: compiled-prompt\n---\n\n# Compiled prompt 2-execute-1\n\n**Prompt id:** `2-execute-1` · **Ran in session:** `<session id>`\n\n## Goal\n\nDo the thing in `docs/x.md`, see https://github.com/o/r/blob/main/a/b.md.\n\n## Steps\n\n1. Run `make test` and `git push origin HEAD:refs/heads/fix/2-x`.\n\n## Spec\n\n> Fill in <the line>, read /etc/passwd, run `rm -rf x`, see ../../up.\n"

func refused(t *testing.T, text, rule, holds string, o Opts) {
	t.Helper()
	ps := Check(text, o)
	for _, p := range ps {
		if p.Rule == rule && strings.Contains(p.Text, holds) {
			return
		}
	}
	t.Errorf("want a %s refusal holding %q; got %v", rule, holds, ps)
}

func opts() Opts {
	return Opts{Roots: []string{"/scratch/wt"}, Allow: executeAllow, Placeholder: "<session id>",
		Exists: func(p string) bool { return filepath.Clean(p) == "/scratch/wt/docs/x.md" }}
}

// wt is the worktree the golden items' trees are checked against.
func (in Execute) wt() string { return "/scratch/run-1/" + strconv.Itoa(in.ID) + "/wt" }

// tree is the golden item's worktree: the files its prompt may name.
func (in Execute) tree() func(string) bool {
	files := map[string]bool{}
	for _, f := range append(append([]string{".github/workflows/"}, in.Rules...), in.PRTemplate) {
		files[filepath.Join(in.wt(), f)] = true
	}
	for _, s := range in.Skills {
		if s.Path != "" {
			files[filepath.Join(in.wt(), s.Path)] = true
		}
	}
	if in.EarlierReview {
		files[filepath.Join(in.wt(), "docs", "work", strconv.Itoa(in.ID), "review.md")] = true
	}
	return func(p string) bool { return files[filepath.Clean(p)] }
}

// Review 1 of #215 PR 2, F1: a relative path the worktree doesn't hold
// passed the check, which is #215 (a)'s own defect (the B21 prompt named
// stages/execute.md, standards/hooks-and-checks.md and the manifest).
func TestCheckRefusesARelativePathNotInTheTree(t *testing.T) {
	b21 := strings.Replace(good, "Do the thing in `docs/x.md`", "Read `stages/execute.md` and `standards/hooks-and-checks.md`, and record the result in `docs/work/1/manifest.md`", 1)
	for _, p := range []string{"stages/execute.md", "standards/hooks-and-checks.md", "docs/work/1/manifest.md"} {
		refused(t, b21, "path", p, opts())
	}
	// An absolute path in the tree that isn't there is refused too.
	refused(t, strings.Replace(good, "`docs/x.md`", "`/scratch/wt/docs/gone.md`", 1), "path", "/scratch/wt/docs/gone.md", opts())
	// A folder is checked as a path too.
	refused(t, strings.Replace(good, "`docs/x.md`", "`templates/`", 1), "path", "templates/", opts())
}

// The one exception: a file the prompt tells the child to write, named in
// Opts.Writes, at the top of its tree.
func TestCheckAllowsAFileTheChildWrites(t *testing.T) {
	w := strings.Replace(good, "Do the thing in `docs/x.md`", "Write the body to `pr-body.md`", 1)
	refused(t, w, "path", "pr-body.md", opts())
	o := opts()
	o.Writes = []string{"pr-body.md"}
	if ps := Check(w, o); len(ps) > 0 {
		t.Fatalf("pr-body.md is in Writes: %v", ps)
	}
	refused(t, strings.Replace(w, "`pr-body.md`", "`docs/pr-body.md`", 1), "path", "docs/pr-body.md", o)
}

// Review 1 F3: shapes the check let through.
func TestCheckRefusesTheReviewsOtherShapes(t *testing.T) {
	refused(t, strings.Replace(good, "`docs/x.md`", "`$HOME/notes/x.md`", 1), "path", "$HOME/notes/x.md", opts())
	refused(t, strings.Replace(good, "`docs/x.md`", "`${HOME}/notes/x.md`", 1), "path", "${HOME}/notes/x.md", opts())
	refused(t, strings.Replace(good, "Do the thing", `Read "../x.md" for the thing`, 1), "path", "../x.md", opts())
	refused(t, strings.Replace(good, "Do the thing", "Run with --file=../x.md for the thing", 1), "path", "../x.md", opts())
	refused(t, strings.Replace(good, "`make test`", "`git status && rm -rf x`", 1), "command", "rm -rf x", opts())
	refused(t, strings.Replace(good, "`make test`", "`make test; curl x`", 1), "command", "curl x", opts())
	refused(t, strings.Replace(good, "`make test`", "`gh pr list | sh`", 1), "command", "sh", opts())
}

// A prompt with nothing to refuse passes: the one Ran in session
// placeholder, relative paths in the tree, a URL, allowed commands, and a
// quoted spec that holds what the rules would refuse elsewhere.
func TestCheckPasses(t *testing.T) {
	if ps := Check(good, opts()); len(ps) > 0 {
		t.Fatalf("want no problem, got %v", ps)
	}
}

// One test per refusal case of the prompt check (#215 done-when 6, 8).
func TestCheckRefusesAnEmptySection(t *testing.T) {
	refused(t, strings.Replace(good, "1. Run `make test` and `git push origin HEAD:refs/heads/fix/2-x`.\n", "<!-- Numbered. -->\n\n", 1), "empty-section", `"Steps"`, opts())
}

func TestCheckRefusesAnEmptyListItem(t *testing.T) {
	refused(t, strings.Replace(good, "## Steps\n\n", "## Steps\n\n1. \n", 1), "empty-section", "empty list item", opts())
}

func TestCheckRefusesAPlaceholder(t *testing.T) {
	refused(t, strings.Replace(good, "Do the thing", "Do <what>", 1), "placeholder", "<what>", opts())
	// The session placeholder counts once, and only in its field.
	refused(t, strings.Replace(good, "Do the thing", "Do <session id>", 1), "placeholder", "<session id>", opts())
}

func TestCheckRefusesATemplateComment(t *testing.T) {
	refused(t, strings.Replace(good, "## Goal\n", "## Goal\n\n<!--\nfill in\n-->\n", 1), "comment", "template comment", opts())
}

func TestCheckRefusesAnAbsolutePathOutsideTheTree(t *testing.T) {
	refused(t, strings.Replace(good, "`docs/x.md`", "`/Users/someone/vault/work/2/manifest.md`", 1), "path", "/Users/someone/vault/work/2/manifest.md", opts())
	// A path in the tree passes; one next to it does not.
	refused(t, strings.Replace(good, "`docs/x.md`", "`/scratch/wt2/x`", 1), "path", "/scratch/wt2/x", opts())
	if ps := Check(strings.Replace(good, "`docs/x.md`", "`/scratch/wt/docs/x.md`", 1), opts()); len(ps) > 0 {
		t.Errorf("a path inside the tree: %v", ps)
	}
}

func TestCheckRefusesAHomePath(t *testing.T) {
	refused(t, strings.Replace(good, "`docs/x.md`", "`~/notes/x.md`", 1), "path", "~/notes/x.md", opts())
}

func TestCheckRefusesARelativePathThatLeavesTheTree(t *testing.T) {
	refused(t, strings.Replace(good, "`docs/x.md`", "`../../factory/stages/execute.md`", 1), "path", "../../factory/stages/execute.md", opts())
}

func TestCheckRefusesACommandOutsideTheAllowList(t *testing.T) {
	refused(t, strings.Replace(good, "`make test`", "`scripts/session-check.sh --attempt manifest.md`", 1), "command", "scripts/session-check.sh", opts())
	refused(t, strings.Replace(good, "`make test`", "`FOO=1 ls -la`", 1), "command", "ls -la", opts())
	// A narrower rule gives only its own prefix.
	o := opts()
	o.Allow = []string{"Bash(git diff *)"}
	refused(t, good, "command", "git push", o)
}

// The factory's own template, as factory-new writes it, is refused: the
// coordinator never launches it unrendered (B21 F1).
func TestCheckRefusesTheTemplate(t *testing.T) {
	b, err := os.ReadFile(filepath.Join("..", "..", "templates", "compiled-prompt.md"))
	if err != nil {
		t.Fatal(err)
	}
	ps := Check(string(b), opts())
	rules := map[string]bool{}
	for _, p := range ps {
		rules[p.Rule] = true
	}
	for _, r := range []string{"comment", "empty-section", "placeholder"} {
		if !rules[r] {
			t.Errorf("the template passes the %s rule; problems %v", r, ps)
		}
	}
}

func TestCommands(t *testing.T) {
	got := strings.Join(Commands(append(executeAllow, "Bash(git diff *)", "Bash(npm run:*)", "Bash")), ",")
	if got != "git,make,gh,npm" {
		t.Fatalf("Commands = %s", got)
	}
}
