package run

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/prompt"
)

// #215 PR 2: the coordinator renders a self-contained prompt (B21 F1: the
// child had empty Steps, paths it couldn't read, a branch nowhere in sight,
// and session checks it had no permission to run).

const manifest215 = "---\nid: 7\nstage: execute\nstages:\n  - name: execute\n    entered: 2026-12-21T00:00:00Z\n---\n\n## Log\n\n| When (UTC) | Stage | Change |\n|---|---|---|\n| 2026-12-21T00:00:01Z | execute | Claimed by session `u`. |\n"

// fixture215b is an Exec over a real git repo (fixture201's) with stubs for
// the factory's scripts and gh: factory-new numbers prompt-<stage>-<n>.md as
// the real one does and writes its frontmatter and fields; manifest.sh reads
// and records keys in a key file; repo-standards.sh answers from the
// fixture's standards; gh answers the issue body and the pull request list.
// The manifest's branch is branch ("" for null).
func fixture215b(t *testing.T, title, branch string) (*Exec, Item, string) {
	t.Helper()
	e, it, _, rec := fixture201(t)
	work := filepath.Dir(it.Path)
	if err := os.WriteFile(it.Path, []byte(manifest215), 0o600); err != nil {
		t.Fatal(err)
	}
	keys := filepath.Join(work, "keys")
	kv := "title=" + title + "\nissue=https://github.com/o/r/issues/7\nbranch=" + branch + "\npr=null\n"
	if branch == "" {
		kv = strings.Replace(kv, "branch=\n", "branch=null\n", 1)
	}
	if err := os.WriteFile(keys, []byte(kv), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(e.Clone, "stages", "overlays"), 0o750); err != nil {
		t.Fatal(err)
	}
	overlay, err := os.ReadFile(filepath.Join("..", "..", "stages", "overlays", "execute.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(e.Clone, "stages", "overlays", "execute.json"), overlay, 0o600); err != nil { //nolint:gosec // G703: the test's own clone
		t.Fatal(err)
	}
	if err = os.CopyFS(filepath.Join(e.Clone, "skills"), os.DirFS(filepath.Join("..", "..", "skills"))); err != nil {
		t.Fatal(err)
	}
	g(t, e.Clone, "init", "-q", "-b", "main")
	commitFile(t, e.Clone, "factory.yaml", "owner: some-person\n")
	pushAside(t, e, "CONTRIBUTING.md")
	bin := filepath.Join(filepath.Dir(e.RepoDir), "bin")
	stubs := map[string]string{
		filepath.Join(e.Clone, "scripts", "factory-new.sh"): `#!/bin/sh
st=execute; for a in "$@"; do case "$a" in stage=*) st="${a#stage=}";; esac; done
n=$(ls ` + work + ` | sed -n "s/^prompt-$st-\([0-9]*\)\.md$/\1/p" | sort -n | tail -1); n=$(( ${n:-0} + 1 ))
p=` + work + `/prompt-$st-$n.md
printf -- '---\ntype: compiled-prompt\nschema_version: 1\nwork_item: o/r#7\ncreated: 2026-12-21\n---\n\n# Compiled prompt 7-%s-%s\n\n<!-- the template -->\n**Prompt id:** ` + "`7-%s-%s`" + ` · **Stage:** %s\n**Issued by:** <who>, 2026-12-21 · **Ran in session:** ` + "`<session id>`" + `\n**Stage entered:** ` + "`2026-12-21T00:00:00Z`" + `\n\n## Steps\n\n1. \n' "$st" "$n" "$st" "$n" "$st" > "$p"
echo "$p"
`,
		filepath.Join(e.Clone, "scripts", "manifest.sh"): `#!/bin/sh
K=` + keys + `
case "$1" in
get) v=$(sed -n "s/^$3=//p" "$K"); [ -n "$v" ] || exit 3; echo "$v";;
set) grep -v "^$3=" "$K" > "$K.n"; echo "$3=$4" >> "$K.n"; mv "$K.n" "$K"; echo "set $3 $4" >> ` + rec + `;;
log) echo "log $3 | $4" >> ` + rec + `;;
*) exit 0;;
esac
`,
		filepath.Join(e.Clone, "scripts", "repo-standards.sh"): `#!/bin/sh
case "$1 $2" in
"o/r sources") echo "[CONTRIBUTING.md, docs/missing.md]";;
"o/r pr_template") echo ".github/pull_request_template.md";;
"o/r skills") echo go;;
"branch-name o/r") echo "$4/$3-from-the-standard"; echo "branch-name $*" >> ` + rec + `;;
*) exit 2;;
esac
`,
		filepath.Join(bin, "gh"): `#!/bin/sh
echo gh "$@" >> ` + rec + `
case "$1 $2" in
'issue view') printf 'The spec.\n\n## Done when\n\n1. A <placeholder> in the spec is data.\n';;
'pr list') echo https://github.com/o/r/pull/42;;
'pr view') echo body;;
esac
`,
	}
	for p, s := range stubs {
		if err := os.WriteFile(p, []byte(s), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stubs
			t.Fatal(err)
		}
	}
	e.Phase, e.Reports = "Fixture", t.TempDir()
	return e, it, rec
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p) //nolint:gosec // G304: a test's own file
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// The rendered execute prompt passes the prompt check run-attempt runs: the
// child's tree is its only root, its commands are the overlay's. It names
// the branch, fills the Steps, quotes the spec, and names no file the child
// can't read: no manifest, no context packet, no factory script.
func TestPromptIsSelfContained(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	p, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	s := read(t, p)
	w := e.worktrees[it.ID]
	if w == "" {
		t.Fatal("the prompt step made no worktree")
	}
	if ps := prompt.Check(s, prompt.Opts{Roots: []string{w}, Allow: []string{"Bash(git *)", "Bash(make *)", "Bash(gh *)"}, Placeholder: "<session id>", Writes: prompt.Writes}); len(ps) > 0 {
		t.Fatalf("the prompt check refuses the rendered prompt: %v\n%s", ps, s)
	}
	for _, want := range []string{"`" + br201 + "`", "--body-file pr-body.md", "A change to .github/workflows/, .gitleaks*, Makefile or to the gate: line of factory.yaml", "## Steps\n\n1. Read", "> The spec.", "`CONTRIBUTING.md`", "**Prompt id:** `7-execute-1`", "**Stage entered:** `2026-12-21T00:00:00Z`", "**Ran in session:** `<session id>`", "work_item: o/r#7"} {
		if !strings.Contains(s, want) {
			t.Errorf("the prompt has no %q:\n%s", want, s)
		}
	}
	for _, bad := range []string{"manifest.md", "context.md", "session-check", "docs/missing.md", "<!--", e.Reports} {
		if strings.Contains(s, bad) {
			t.Errorf("the prompt names %q, which the child can't read", bad)
		}
	}
}

// A null branch is named by the repo's branch standard, from the title's
// type, and set in the manifest; a title with no type is refused.
func TestPromptNamesANullBranchFromTheStandard(t *testing.T) {
	e, it, rec := fixture215b(t, "docs: add a line", "")
	p, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	r := read(t, rec)
	if !strings.Contains(r, "branch-name o/r 7 docs docs: add a line") || !strings.Contains(r, "set branch docs/7-from-the-standard") {
		t.Fatalf("the branch standard was not asked, or the manifest not set; record:\n%s", r)
	}
	if !strings.Contains(read(t, p), "`docs/7-from-the-standard`") {
		t.Error("the prompt doesn't name the standard's branch")
	}
	e, it, _ = fixture215b(t, "Go skill from the handbook", "")
	if _, err := e.Prompt(it, "u", ""); err == nil || !strings.Contains(err.Error(), "names no Conventional Commits type") {
		t.Fatalf("a title with no type: %v", err)
	}
}

// Prompt numbers count launches: a newest prompt that no child ran (refused
// before its launch) is removed and its number used again; one a child ran
// is kept. The attempt the prompt names is the launches so far plus one.
func TestPromptNumbersCountLaunches(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	work := filepath.Dir(it.Path)
	p1, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	// run-attempt refused it: its Ran in session is still the placeholder.
	p2, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	if p2 != p1 || filepath.Base(p2) != "prompt-execute-1.md" {
		t.Fatalf("a refused launch used up a number: %s then %s", p1, p2)
	}
	if !strings.Contains(read(t, p2), "This is attempt 1.") {
		t.Error("the attempt number moved on a refused launch")
	}
	// A child ran it: the launch row is written and the session filled.
	if err = os.WriteFile(p2, []byte(strings.Replace(read(t, p2), "`<session id>`", "`11111111-2222-4333-8444-555555555555`", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	m := read(t, it.Path) + "| 2026-12-21T00:00:02Z | run (attempt) | attempt_started=2026-12-21T00:00:02Z stage=execute session=11111111-2222-4333-8444-555555555555 soft=2026-12-21T01:30:02Z hard=2026-12-21T01:33:02Z |\n"
	if err = os.WriteFile(it.Path, []byte(m), 0o600); err != nil {
		t.Fatal(err)
	}
	p3, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(p3) != "prompt-execute-2.md" {
		t.Fatalf("after a launch the next prompt is %s", p3)
	}
	s := read(t, p3)
	if !strings.Contains(s, "This is attempt 2.") || !strings.Contains(s, "**Previous:** `prompt-execute-1.md`") {
		t.Errorf("attempt 2's prompt:\n%s", s)
	}
	if _, err := os.Stat(filepath.Join(work, "prompt-execute-1.md")); err != nil {
		t.Error("a prompt a child ran was removed")
	}
}

// Continues names the continued prompt as prompt-execute-<n>, the form
// session-check reads (review 141d-1 F3; this replaces TestFill, whose
// function the render replaced).
func TestPromptKeepsTheStoredFields(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	p1, err := e.Prompt(it, "u", "")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(p1, []byte(strings.Replace(read(t, p1), "`<session id>`", "`u-ran`", 1)), 0o600); err != nil {
		t.Fatal(err)
	}
	p2, err := e.Prompt(it, "u", p1)
	if err != nil {
		t.Fatal(err)
	}
	s := read(t, p2)
	for _, want := range []string{"**Continues:** `prompt-execute-1`", "**Previous:** `prompt-execute-1.md`", "---\ntype: compiled-prompt\nschema_version: 1\nwork_item: o/r#7\ncreated: 2026-12-21\n---\n"} {
		if !strings.Contains(s, want) {
			t.Errorf("the prompt has no %q:\n%s", want, s)
		}
	}
}

// After the child, the parent records the manifest from git and GitHub: a
// null pr is set from the open pull request whose head is the branch, and a
// run (record) row holds the head and the commits since main.
func TestHeadRecordsThePullRequestAndCommits(t *testing.T) {
	e, it, rec := fixture215b(t, "docs: add a line", br201)
	head, err := e.Head(it)
	if err != nil {
		t.Fatal(err)
	}
	r := read(t, rec)
	if !strings.Contains(r, "gh pr list -R o/r --head "+br201) || !strings.Contains(r, "set pr https://github.com/o/r/pull/42") {
		t.Fatalf("the pr was not read and set; record:\n%s", r)
	}
	if !regexp.MustCompile(`log run \(record\) \| head=` + head + ` pr=https://github.com/o/r/pull/42 commits since main=[0-9a-f]{7}`).MatchString(r) {
		t.Fatalf("no run (record) row; record:\n%s", r)
	}
}

// The dry render (#215 done-when 9): the prompt the run would hand the
// child, from a manifest anywhere, checked as run-attempt checks it; it
// writes no stored prompt.
func TestRenderDry(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	out := filepath.Join(t.TempDir(), "prompt.md")
	ps, err := e.RenderDry(it.ID, it.Path, out)
	if err != nil || len(ps) > 0 {
		t.Fatalf("RenderDry: %v %v", err, ps)
	}
	if s := read(t, out); !strings.Contains(s, "**Prompt id:** `7-execute-1`") || !strings.Contains(s, "**Stage entered:** `2026-12-21T00:00:00Z`") {
		t.Errorf("the dry render:\n%s", s)
	}
	if ents, _ := os.ReadDir(filepath.Dir(it.Path)); strings.Contains(strings.Join(func() []string {
		var n []string
		for _, d := range ents {
			n = append(n, d.Name())
		}
		return n
	}(), " "), "prompt-execute") {
		t.Error("the dry render wrote a stored prompt")
	}
}

func TestRenderArgs(t *testing.T) {
	for _, a := range [][]string{
		{"--render", "7", "o/r"},
		{"--render", "7", "--manifest", "m", "o/r"},
		{"--render", "x", "--manifest", "m", "--out", "o", "o/r"},
		{"--render", "7", "--manifest", "m", "--out", "o", "--minutes", "5", "o/r"},
	} {
		if _, err := parse(a); err == nil {
			t.Errorf("parse %q: no error", a)
		}
	}
	r, err := parse([]string{"--render", "7", "--manifest", "m", "--out", "o", "o/r"})
	if err != nil || r.render != 7 || r.manifest != "m" || r.out != "o" || r.repo != "o/r" {
		t.Fatalf("parse: %+v %v", r, err)
	}
}
