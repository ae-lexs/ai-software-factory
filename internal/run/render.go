package run

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/prompt"
	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
	"github.com/ae-lexs/ai-software-factory/internal/skills"
)

// The prompt step (factory#215, PR 2): the coordinator renders each child's
// prompt self-contained (internal/prompt), from the manifest, the issue, the
// repo's standards and the stage rules. factory-new still writes the stored
// prompt, for its number, its frontmatter and its Stage entered; the run then
// replaces everything after the frontmatter. run-attempt checks the result
// before the launch.

// getOpt is a manifest key, "" when it is null or empty.
func (e *Exec) getOpt(it Item, key string) (string, error) {
	out, err := must(e.Clone, e.script("manifest.sh"), "get", it.Path, key)
	if err != nil {
		return "", err
	}
	if v := strings.TrimSpace(out); v != "null" {
		return v, nil
	}
	return "", nil
}

var typeRE = regexp.MustCompile(`^([a-z]+)(?:\([^)]*\))?!?: `)

// branch is the manifest's branch; when it is null, the repo's branch
// standard names one (repo-standards.sh branch-name, its type read from the
// title), and the manifest records it. A title with no Conventional Commits
// type is a refusal: the standard can't name the branch.
func (e *Exec) branch(it Item) (string, error) {
	br, err := e.getOpt(it, "branch")
	if err != nil || br != "" {
		return br, err
	}
	title, err := e.get(it, "title")
	if err != nil {
		return "", err
	}
	m := typeRE.FindStringSubmatch(title)
	if m == nil {
		return "", fmt.Errorf("the manifest of #%d has no branch, and its title %q names no Conventional Commits type, so the repo's branch standard can't name one", it.ID, title)
	}
	out, err := must(e.Clone, e.script("repo-standards.sh"), "branch-name", e.Repo, strconv.Itoa(it.ID), m[1], title)
	if err != nil {
		return "", err
	}
	br = strings.TrimSpace(out)
	if br == "" {
		return "", fmt.Errorf("repo-standards.sh branch-name printed no branch for #%d", it.ID)
	}
	if _, err = must(e.Clone, e.script("manifest.sh"), "set", it.Path, "branch", br); err != nil {
		return "", err
	}
	return br, nil
}

// standard is one key of the repo's standards (repo-standards.sh).
func (e *Exec) standard(key string) (string, error) {
	out, err := must(e.Clone, e.script("repo-standards.sh"), e.Repo, key)
	return strings.TrimSpace(out), err
}

// inTree keeps the paths that are files in the working copy w.
func inTree(w string, paths []string) []string {
	var out []string
	for _, p := range paths {
		p = strings.TrimSpace(p)
		if p == "" || filepath.IsAbs(p) || strings.Contains(p, "..") {
			continue
		}
		if fi, err := os.Stat(filepath.Join(w, p)); err == nil && fi.Mode().IsRegular() { //nolint:gosec // G703: a relative path with no .., looked up in the child's own clone
			out = append(out, p)
		}
	}
	return out
}

// allow is the overlay's permissions.allow list.
func allow(path string) ([]string, error) {
	b, err := os.ReadFile(path) //nolint:gosec // G304: the factory's own stage overlay
	if err != nil {
		return nil, err
	}
	var o struct {
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	if err := json.Unmarshal(b, &o); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return o.Permissions.Allow, nil
}

// attemptNumber is the execute attempt about to launch: the launches so far
// (run (attempt) rows; for a split item, its current planned PR's), plus one.
// A refused launch writes no launch row, so it doesn't count.
func attemptNumber(manifest string) (int, error) {
	b, err := os.ReadFile(manifest) //nolint:gosec // G304: the item's manifest
	if err != nil {
		return 0, err
	}
	rows, err := clock.Rows(b)
	if err != nil {
		return 0, err
	}
	sp, err := clock.ReadSplit(b, rows)
	if err != nil {
		return 0, err
	}
	return sp.Attempts(rows, "execute") + 1, nil
}

// skillLabel is the prefix of an issue label that adds a skill to the item.
const skillLabel = "skill:"

// skillsFor is the skills that apply to the item (#222): those the repo lists
// (its standards' skills, chosen by its language), then those its labels add
// (skill:<name>), then those its spec names (skills.Named), each once. read
// gives a skill's text, and its path when the child reads it there in its own
// files; fs.ErrNotExist when there is none for this child. That is an error,
// but for a skill only the spec names: those are returned as missing.
func (e *Exec) skillsFor(it Item, spec string, read func(name string) (path, text string, err error)) (ss []prompt.Skill, missing []string, err error) {
	out, err := e.standard("skills")
	if err != nil {
		return nil, nil, err
	}
	names := strings.Fields(out)
	if len(names) == 0 {
		return nil, nil, fmt.Errorf("%s: its standards list no skills (repo-standards.sh %s skills)", e.Repo, e.Repo)
	}
	labels, err := must(e.RepoDir, "gh", "issue", "view", strconv.Itoa(it.ID), "-R", e.Repo, "--json", "labels", "-q", ".labels[].name")
	if err != nil {
		return nil, nil, fmt.Errorf("the issue's labels can't be read: %w", err)
	}
	for _, l := range strings.Split(labels, "\n") {
		if n, ok := strings.CutPrefix(strings.TrimSpace(l), skillLabel); ok {
			names = append(names, strings.TrimSpace(n))
		}
	}
	asked := len(names)
	names = append(names, skills.Named(spec)...)
	seen := map[string]bool{}
	for i, n := range names {
		if seen[n] {
			continue
		}
		seen[n] = true
		if !skills.Valid(n) {
			return nil, nil, fmt.Errorf("%q is not a skill's name", n)
		}
		s := prompt.Skill{Name: n, FromSpec: i >= asked}
		path, text, rerr := read(n)
		switch {
		case errors.Is(rerr, fs.ErrNotExist) && s.FromSpec:
			missing = append(missing, n)
			continue
		case rerr != nil:
			return nil, nil, fmt.Errorf("the skill %s can't be read: %w", n, rerr)
		case strings.TrimSpace(text) == "":
			return nil, nil, fmt.Errorf("the skill %s is empty (skills/%s/SKILL.md)", n, n)
		case path != "":
			s.Path = path
		default:
			s.Text = text
		}
		ss = append(ss, s)
	}
	return ss, missing, nil
}

// mainSkill is the target repo's own skill, as its origin/main has it.
func (e *Exec) mainSkill(name string) (string, error) {
	p := "skills/" + name + "/SKILL.md"
	out, err := must(e.RepoDir, "git", "ls-tree", "--name-only", "origin/main", "--", p)
	if err != nil {
		return "", err
	}
	if strings.TrimSpace(out) == "" {
		return "", fmt.Errorf("%s: %w", p, fs.ErrNotExist)
	}
	return must(e.RepoDir, "git", "show", "origin/main:"+p)
}

// skill is the factory's own copy of a skill.
func (e *Exec) skill(name string) string {
	return filepath.Join(e.Clone, "skills", name, "SKILL.md")
}

// executeInputs is everything but the stored prompt's own fields.
func (e *Exec) executeInputs(it Item) (prompt.Execute, error) {
	var in prompt.Execute
	title, err := e.get(it, "title")
	if err != nil {
		return in, err
	}
	issue, err := e.get(it, "issue")
	if err != nil {
		return in, err
	}
	br, err := e.branch(it)
	if err != nil {
		return in, err
	}
	spec, err := must(e.RepoDir, "gh", "issue", "view", strconv.Itoa(it.ID), "-R", e.Repo, "--json", "body", "-q", ".body")
	if err != nil {
		return in, fmt.Errorf("the issue can't be read: %w", err)
	}
	n, err := attemptNumber(it.Path)
	if err != nil {
		return in, fmt.Errorf("the manifest's attempts can't be read: %w", err)
	}
	w, err := e.worktree(it)
	if err != nil {
		return in, err
	}
	src, err := e.standard("sources")
	if err != nil {
		return in, err
	}
	tpl, err := e.standard("pr_template")
	if err != nil {
		return in, err
	}
	al, err := allow(filepath.Join(e.Clone, "stages", "overlays", "execute.json"))
	if err != nil {
		return in, err
	}
	own, err := owner(e.Clone)
	if err != nil {
		return in, err
	}
	ref, err := must(e.Clone, "git", "rev-parse", "HEAD")
	if err != nil {
		return in, err
	}
	// A skill the child's tree holds is read there: in the factory's own repo,
	// and in a repo that has one of its own. A missing one is left out, and the
	// prompt check refuses the prompt, naming it: the prompt quotes the spec.
	ss, _, err := e.skillsFor(it, spec, func(n string) (string, string, error) {
		path := strings.Join(inTree(w, []string{"skills/" + n + "/SKILL.md"}), "")
		file := e.skill(n)
		if path != "" {
			file = filepath.Join(w, path)
		}
		b, rerr := os.ReadFile(file) //nolint:gosec // G304: the child's own clone, or the factory's skill
		return path, string(b), rerr
	})
	if err != nil {
		return in, err
	}
	pr := ""
	if t := inTree(w, []string{tpl}); len(t) == 1 {
		pr = t[0]
	}
	return prompt.Execute{
		Repo: e.Repo, Owner: own, ID: it.ID, Title: title, Issue: issue, Spec: spec, Branch: br, Attempt: n, Phase: e.Phase,
		Commands: prompt.Commands(al), Rules: inTree(w, strings.Split(strings.Trim(src, "[]"), ",")), PRTemplate: pr,
		FactoryRef: strings.TrimSpace(ref), StopPaths: stopNames(), Skills: ss,
		EarlierReview: len(inTree(w, []string{"docs/work/" + strconv.Itoa(it.ID) + "/review.md"})) > 0,
	}, nil
}

// stopNames are D9's paths (checkPaths) as the child is told them; the
// prompt adds the gate: line of factory.yaml.
func stopNames() []string {
	out := make([]string, 0, len(checkPaths))
	for _, p := range checkPaths {
		if p == ".gitleaks" {
			p = ".gitleaks*"
		}
		out = append(out, p)
	}
	return out
}

// stored is what factory-new wrote of a prompt: its path and the fields the
// render keeps.
type stored struct {
	path, frontmatter, id, entered, created, previous, continues string
}

var (
	promptIDRE = regexp.MustCompile("\\*\\*Prompt id:\\*\\* `([^`]+)`")
	createdRE  = regexp.MustCompile(`(?m)^created: ([0-9]{4}-[0-9]{2}-[0-9]{2})$`)
)

// unlaunched reports whether the prompt at p is one this coordinator wrote
// and no child ever ran: its Ran in session is still the placeholder.
func unlaunched(p string) bool {
	b, err := os.ReadFile(p) //nolint:gosec // G304: a prompt in the item's folder
	if err != nil {
		return false
	}
	s := string(b)
	return strings.Contains(s, "**Issued by:** factory run (the coordinator)") &&
		strings.Contains(s, "**Ran in session:** `<session id>`") &&
		sessioncheck.Field(s, "Ran in session", "<session id>") == ""
}

// store writes the next stored prompt of stage with factory-new and reads its
// fields. A newest prompt that was refused before its launch is removed
// first, so its number is used again: prompt numbers count launches (#215).
func (e *Exec) store(it Item, stage, continues string) (stored, error) {
	dir := filepath.Dir(it.Path)
	before, err := prompts(dir, stage)
	if err != nil {
		return stored{}, err
	}
	if len(before) > 0 && unlaunched(filepath.Join(dir, before[len(before)-1])) {
		if rerr := os.Remove(filepath.Join(dir, before[len(before)-1])); rerr != nil {
			return stored{}, rerr
		}
		before = before[:len(before)-1]
	}
	out, err := must(e.Clone, e.script("factory-new.sh"), "compiled-prompt", fmt.Sprintf("%s#%d", e.Repo, it.ID), "stage="+stage)
	if err != nil {
		return stored{}, err
	}
	st := stored{path: strings.TrimSpace(out), previous: "none", continues: "none"}
	if len(before) > 0 {
		st.previous = before[len(before)-1]
	}
	// Continues names the prompt as prompt-execute-<n>, the form
	// session-check reads (review 1 F3).
	if continues != "" {
		st.continues = strings.TrimSuffix(filepath.Base(continues), ".md")
	}
	b, err := os.ReadFile(st.path)
	if err != nil {
		return stored{}, err
	}
	s := string(b)
	end := strings.Index(s[min(len(s), 4):], "\n---\n")
	if !strings.HasPrefix(s, "---\n") || end < 0 {
		return stored{}, fmt.Errorf("%s: factory-new wrote no frontmatter", st.path)
	}
	st.frontmatter = s[:4+end+5]
	m, c := promptIDRE.FindStringSubmatch(s), createdRE.FindStringSubmatch(st.frontmatter)
	st.entered = sessioncheck.Field(s, "Stage entered", "<stage entered>")
	if m == nil || c == nil || st.entered == "" {
		return stored{}, fmt.Errorf("%s: factory-new wrote no prompt id, created date or Stage entered", st.path)
	}
	st.id, st.created = m[1], c[1]
	return st, nil
}

func writePrompt(path, text string) error {
	return os.WriteFile(path, []byte(text), 0o600) //nolint:gosec // G703: the prompt factory-new wrote
}

// Prompt is the executor's compiled prompt, rendered self-contained.
func (e *Exec) Prompt(it Item, _, continues string) (string, error) {
	in, err := e.executeInputs(it)
	if err != nil {
		return "", err
	}
	st, err := e.store(it, "execute", continues)
	if err != nil {
		return "", err
	}
	in.Frontmatter, in.PromptID, in.Previous, in.Continues, in.Entered, in.Created = st.frontmatter, st.id, st.previous, st.continues, st.entered, st.created
	return st.path, writePrompt(st.path, prompt.RenderExecute(in))
}

// reviewPrompt is the reviewer's compiled prompt for the handed set folder.
func (e *Exec) reviewPrompt(it Item, n int, folder string) (string, error) {
	title, err := e.get(it, "title")
	if err != nil {
		return "", err
	}
	ref, err := must(e.Clone, "git", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	spec, err := os.ReadFile(filepath.Join(folder, "spec.md")) //nolint:gosec // G304: the handed set factory review-folder just built
	if err != nil {
		return "", fmt.Errorf("the handed spec can't be read: %w", err)
	}
	// The factory's skill, by the head's path only when that copy is the same;
	// one the factory doesn't have is the repo's own, as its main has it. So a
	// change to a skill isn't reviewed by its own new text. A review prompt
	// quotes no spec for the prompt check, so a missing one stops here.
	ss, missing, err := e.skillsFor(it, string(spec), func(n string) (string, string, error) {
		ours, oerr := os.ReadFile(e.skill(n))
		if errors.Is(oerr, fs.ErrNotExist) {
			text, merr := e.mainSkill(n)
			return "", text, merr
		}
		if oerr != nil {
			return "", "", oerr
		}
		p := filepath.Join(folder, "head", "skills", n, "SKILL.md")
		theirs, terr := os.ReadFile(p) //nolint:gosec // G304: the handed set factory review-folder just built
		if terr != nil && !errors.Is(terr, fs.ErrNotExist) {
			return "", "", terr
		}
		if terr != nil || !bytes.Equal(theirs, ours) {
			p = ""
		}
		return p, string(ours), nil
	})
	if err != nil {
		return "", err
	}
	if len(missing) > 0 {
		return "", fmt.Errorf("the spec names a skill that neither the factory nor %s's main has: %s; if the item creates it, the issue says so on a line \"New skill: `NAME`\"; if it names no skill, reword the issue", e.Repo, strings.Join(missing, ", "))
	}
	st, err := e.store(it, "review", "")
	if err != nil {
		return "", err
	}
	var parts []string
	for _, p := range []string{"spec.md", "pr-body.md", "diff.patch", "head/", "earlier/", "checks/"} {
		if _, serr := os.Stat(filepath.Join(folder, p)); serr == nil { //nolint:gosec // G703: the handed set factory review-folder just built
			parts = append(parts, p)
		}
	}
	_, lerr := os.Stat(filepath.Join(folder, "head", "standards", "review-lenses.md")) //nolint:gosec // G703: as above
	in := prompt.Review{
		Frontmatter: st.frontmatter, Repo: e.Repo, ID: it.ID, Title: title, Attempt: n, PromptID: st.id,
		Previous: st.previous, Entered: st.entered, Created: st.created, Folder: folder, Parts: parts,
		Lenses: lerr == nil, FactoryRef: strings.TrimSpace(ref), Skills: ss,
	}
	return st.path, writePrompt(st.path, prompt.RenderReview(in))
}

// record is the parent's record after a child (#215 done-when 5): the
// child never writes the manifest, so the coordinator sets its pr from
// GitHub (an open pull request whose head is the branch) when it is null, and
// logs the head and the commits since main from git.
func (e *Exec) record(it Item, br, head string) error {
	pr, err := e.getOpt(it, "pr")
	if err != nil {
		return err
	}
	if pr == "" {
		out, lerr := must(e.RepoDir, "gh", "pr", "list", "-R", e.Repo, "--head", br, "--state", "open", "--json", "url", "-q", ".[0].url // empty")
		if lerr != nil {
			return fmt.Errorf("the pull request can't be read: %w", lerr)
		}
		if pr = strings.TrimSpace(out); pr != "" {
			if _, serr := must(e.Clone, e.script("manifest.sh"), "set", it.Path, "pr", pr); serr != nil {
				return serr
			}
		}
	}
	commits, err := must(e.RepoDir, "git", "log", "--format=%h", "origin/main.."+head)
	if err != nil {
		return err
	}
	cs := strings.Join(strings.Fields(commits), ",")
	if pr == "" {
		pr = "none"
	}
	if cs == "" {
		cs = "none"
	}
	_, err = must(e.Clone, e.script("manifest.sh"), "log", it.Path, "run (record)", fmt.Sprintf("head=%s pr=%s commits since main=%s", head, pr, cs))
	return err
}

// RenderDry renders item n's execute prompt from the manifest at path into
// out, in a clone of its own, and runs the prompt check on it against
// that clone and the execute overlay, as run-attempt would; it launches
// nothing and writes no stored prompt (#215 done-when 9). It returns the
// check's problems.
func (e *Exec) RenderDry(n int, manifest, out string) ([]prompt.Problem, error) {
	it := Item{ID: n, Path: manifest, Stage: "execute"}
	in, err := e.executeInputs(it)
	if err != nil {
		return nil, err
	}
	b, err := os.ReadFile(manifest) //nolint:gosec // G304: the manifest named on the command line
	if err != nil {
		return nil, err
	}
	in.Entered = lastExecuteEntered(string(b))
	if in.Entered == "" {
		return nil, errors.New("the manifest has no execute entry with an entered time")
	}
	now := time.Now().UTC().Format("2006-01-02")
	in.Frontmatter = fmt.Sprintf("---\ntype: compiled-prompt\nschema_version: 1\nwork_item: %s#%d\ncreated: %s\n---\n", e.Repo, n, now)
	in.PromptID, in.Previous, in.Continues, in.Created = fmt.Sprintf("%d-execute-%d", n, in.Attempt), "none", "none", now
	text := prompt.RenderExecute(in)
	if err = os.WriteFile(out, []byte(text), 0o600); err != nil { //nolint:gosec // G703: the caller's output path
		return nil, err
	}
	al, err := allow(filepath.Join(e.Clone, "stages", "overlays", "execute.json"))
	if err != nil {
		return nil, err
	}
	return prompt.Check(text, prompt.Opts{Roots: []string{e.worktrees[n]}, Allow: al, Placeholder: "<session id>", Writes: prompt.Writes}), nil
}

var enteredRE = regexp.MustCompile(`(?m)^  - name: execute\n    entered: ([0-9TZ:-]+)$`)

func lastExecuteEntered(s string) string {
	m := enteredRE.FindAllStringSubmatch(s, -1)
	if len(m) == 0 {
		return ""
	}
	return m[len(m)-1][1]
}
