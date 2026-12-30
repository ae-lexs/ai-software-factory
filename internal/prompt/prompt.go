// Package prompt is an attempt's compiled prompt (factory#215, PR 2): the
// coordinator renders it self-contained, and run-attempt checks it before
// every launch.
//
// Render writes everything the child needs into the prompt: the spec quoted
// from the issue, the branch, the commands the child may run, the steps, and
// the rule text inline. The child then needs nothing outside its worktree and
// its prompt: no manifest, no factory file, no vault path (B21 F1).
//
// Check is the pre-launch prompt check: it refuses a prompt with an empty
// section or a placeholder, one that names a path outside the child's roots,
// one that asks for a command outside the child's allow list, one whose spec
// names a skill the prompt doesn't carry (#222), and one whose spec sends the
// child to a URL, which it can't open (#218). Every other rule skips the
// quoted spec, the issue's own text, and a skill's quoted text, the factory's
// SKILL.md: data the child reads, not orders the coordinator gives.
package prompt

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/skills"
)

// Execute is what an execute prompt is rendered from.
type Execute struct {
	Frontmatter string // the stored prompt's frontmatter, both --- lines included
	Repo        string // OWNER/REPO
	Owner       string // the login the pull request is assigned to: factory.yaml's owner (#301)
	ID          int
	Title       string
	Issue       string // the issue's URL
	Spec        string // the issue body, as the run read it
	Branch      string
	Attempt     int      // this attempt's number: the launches so far, plus one
	Phase       string   // the run's phase
	PromptID    string   // <id>-execute-<n>
	Previous    string   // the previous prompt's file name, or none
	Continues   string   // the continued prompt (prompt-execute-<n>), or none
	Entered     string   // the execute entry's entered time (Stage entered)
	Created     string   // YYYY-MM-DD
	Commands    []string // the commands the child's allow list lets it run
	Rules       []string // the repo's rule files, relative to the worktree
	PRTemplate  string   // the repo's pull request template, relative to the worktree
	FactoryRef  string   // the factory commit the rule text is taken from
	// StopPaths are the paths whose change stops the run for Alexis (the
	// coordinator's D9 check): the child is told not to touch them.
	StopPaths []string
	// EarlierReview: the tree holds docs/work/<id>/review.md, and only then
	// does the prompt name it (review 1 F1: every path named is in the tree).
	EarlierReview bool
	Skills        []Skill // the factory skills that apply to the item (#222)
}

// Skill is one factory skill a prompt carries: Path when the child's tree
// holds it, else Text, the whole SKILL.md.
type Skill struct {
	Name     string
	Path     string
	Text     string
	FromSpec bool // only the spec names it: neither the repo nor a label lists it
}

// Review is what a review prompt is rendered from.
type Review struct {
	Frontmatter string
	Repo        string
	ID          int
	Title       string
	Attempt     int
	PromptID    string
	Previous    string
	Entered     string
	Created     string
	Folder      string   // the handed set; the child's workdir is its out/
	Parts       []string // the parts of the handed set that are there (spec.md, head/, ...)
	Lenses      bool     // head/standards/review-lenses.md is in the handed set
	FactoryRef  string
	Skills      []Skill // as Execute's; a Path is absolute, under Folder
}

const factoryURL = "https://github.com/ae-lexs/ai-software-factory/blob/"

func header(fm, pid, ref, stage, created, attempt, prev, entered, cont string) string {
	var b strings.Builder
	b.WriteString(strings.TrimRight(fm, "\n") + "\n\n")
	fmt.Fprintf(&b, "# Compiled prompt %s: %s, %s\n\n", pid, ref, stage)
	fmt.Fprintf(&b, "**Prompt id:** `%s` · **Work item:** %s · **Stage:** %s\n", pid, ref, stage)
	fmt.Fprintf(&b, "**Issued by:** factory run (the coordinator), %s · **Attempt:** %s\n", created, attempt)
	fmt.Fprintf(&b, "**Previous:** `%s` · **Ran in session:** `<session id>`\n", orNone(prev))
	fmt.Fprintf(&b, "**Stage entered:** `%s`\n", entered)
	if cont != "" || stage == "execute" {
		fmt.Fprintf(&b, "**Continues:** `%s`\n", orNone(cont))
	}
	return b.String()
}

func orNone(s string) string {
	if s == "" {
		return "none"
	}
	return s
}

// quote is s as a Markdown block quote, one "> " per line.
func quote(s string) string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	if strings.TrimSpace(s) == "" {
		s = "(the issue has no body)"
	}
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		if l == "" {
			lines[i] = ">"
		} else {
			lines[i] = "> " + l
		}
	}
	return strings.Join(lines, "\n")
}

func ticks(xs []string) string {
	out := make([]string, len(xs))
	for i, x := range xs {
		out[i] = "`" + x + "`"
	}
	switch len(out) {
	case 0:
		return "none"
	case 1:
		return out[0]
	case 2:
		return out[0] + " and " + out[1]
	}
	return strings.Join(out[:len(out)-1], ", ") + " and " + out[len(out)-1]
}

// RenderExecute is the execute prompt, whole.
func RenderExecute(in Execute) string {
	ref := fmt.Sprintf("%s#%d", in.Repo, in.ID)
	var b strings.Builder
	b.WriteString(header(in.Frontmatter, in.PromptID, ref, "execute", in.Created, fmt.Sprint(in.Attempt), in.Previous, in.Entered, in.Continues))
	fmt.Fprintf(&b, `
## Goal

Execute attempt %d of %s, "%s", inside factory run (phase %s): implement the spec below, test first, on the branch `+"`%s`"+`, then stop. Commit the failing test first, then the change; push the branch; open its pull request if there is none. The coordinator does the rest. It ran the session checks before this launch. After you exit, it reads your commits and the pull request from git and GitHub, runs the gate and the checks, launches the review, and keeps the item's records. You never read or write those records.

## Where you work

- **Your tree:** the current folder, a checkout of %s at the commit this run started you on. Every file this prompt names is in it. Read and write nothing outside it.
- **Commands:** %s, each through Bash, one plain command per call: no pipes, no &&, no backticks or $( ) in it, and no multi-line arguments. The permission settings deny anything else without asking. If a step needs more, stop and say what.
- **Branch:** `+"`%s`"+`, from the item's record (the repo's branch standard). Commit on the current HEAD and push with `+"`git push origin HEAD:refs/heads/%s`"+`. Never force a push, and never push to main.
- **Repo rules:** %s.
- **Pull request:** write its body with the Write tool to `+"`pr-body.md`"+` at the top of your tree (never commit it), filling in every section of %s; the body links the red commit and quotes its failing output. Each list item, table row and paragraph in it needs an evidence link outside backticks (a full URL, #N or a commit SHA) or, in its place, (no link: the reason); the review doesn't start while one has neither. Then open it with `+"`gh pr create --base main --head %s --assignee %s --body-file pr-body.md --title`"+` and, in double quotes, a Conventional Commits title that ends in (#%d).
%s
## Spec

The issue, %s, as this run read it. It is the whole spec: stay inside it.

%s

## Skills

%s
## Standing rules

Inline from the factory's execute contract (limits 1, 2, 4, 5 and 8 of %sstages/execute.md) and its known failure classes (%sstandards/hooks-and-checks.md, K1-K5).

1. **Never weaken a check.** No skipping or deleting tests, loosening lint, editing CI configuration to make it pass, or adding secret-scanner allowlist entries. A change to %s or to the gate: line of factory.yaml, or a deleted test file, stops the run for Alexis after you exit, whatever the reason.
2. **Stay within the spec.** A change of scope or design is not yours to make: stop and say what the spec would need.
3. **Flaky versus broken.** A check that fails on infrastructure (a runner or network error) gets one re-run. Never patch code to work around infrastructure.
4. **Never disable a hook or a check, in any copy.** No hooks path pointed elsewhere, no no-verify flag, no skip variable, no stubbed check or hook. A test may stub the tool a check calls, never the check.
5. **Known failure classes.** Write the code, and its tests, so that:
   - **K1, fail closed.** A config, file, field or value that is missing, unreadable or not in the expected shape is a refusal with its own message, never "nothing to check". Test each: missing, unreadable, empty, unexpected.
   - **K2, make inherits MAKEFLAGS.** Code you write that runs make clears MAKEFLAGS, MFLAGS and GNUMAKEFLAGS first. Test it with MAKEFLAGS set to n and to i against a target that fails: both still fail.
   - **K3, a failed step stops what follows.** Check each step's status yourself, writes and moves included; don't rely on errexit. Test that nothing after a failing step ran.
   - **K4, check after the thing exists.** A check on an artifact runs right after the step that writes it.
   - **K5, dollar signs in values passed to make.** Pass data to make through the environment and read it in the recipe as a quoted shell variable, never as a make variable.
6. **Two execute attempts per item.** This is attempt %d. Report what failed, what you tried and what you suspect when you can't finish.
7. **Stop rather than work around.** A file this prompt names that is missing, a denied command, a check you can't run: stop and say what. A denial is never a reason to try another route.

## Steps

1. Read the spec above, the repo rules and the skills above. Output: nothing yet.
2. Red: write the test the spec's done-when asks for, run `+"`make test`"+`, and see it fail for the reason the spec predicts. Commit the test alone, with a Conventional Commits test subject that ends in (#%d). Output: the red commit.
3. Green: make the change, run `+"`make test`"+` until it passes, and commit it. Output: the green commit.
4. Checks: run, through make, every other check the repo rules name, and fix what fails inside the spec. Output: the checks pass here.
5. Push: `+"`git push origin HEAD:refs/heads/%s`"+`. Output: the branch on origin.
6. Pull request: if `+"`gh pr list --head %s`"+` lists none, open it as above. Output: its link.
7. Stop, and print a short status: the red and green commits, the pull request's link, and anything you could not do, and why.
`, in.Attempt, ref, in.Title, in.Phase, in.Branch,
		in.Repo, ticks(in.Commands), in.Branch, in.Branch, rules(in.Rules), prTemplate(in.PRTemplate), in.Branch, in.Owner, in.ID, earlier(in),
		in.Issue, quote(in.Spec), skillsText(in.Skills, "execute", "your tree"),
		factoryURL+in.FactoryRef+"/", factoryURL+in.FactoryRef+"/", stopPaths(in.StopPaths),
		in.Attempt, in.ID, in.Branch, in.Branch)
	return b.String()
}

func earlier(in Execute) string {
	if !in.EarlierReview {
		return ""
	}
	return fmt.Sprintf("- **An earlier review:** `docs/work/%d/review.md` in your tree; its open findings (the findings list in its frontmatter, status open) are part of this attempt's work.\n", in.ID)
}

func stopPaths(ps []string) string {
	if len(ps) == 0 {
		return "the repo's check configuration"
	}
	// Plain text, not backticks: these are paths not to change, which the
	// tree need not hold, and the check holds every backticked path to the
	// tree (review 1 F1).
	return strings.Join(ps, ", ")
}

func rules(rs []string) string {
	if len(rs) == 0 {
		return "the repo names none; follow the spec"
	}
	return ticks(rs) + ", read before step 2"
}

func prTemplate(p string) string {
	if p == "" {
		return "the spec's done-when, one section per item"
	}
	return "`" + p + "`"
}

// RenderReview is the review prompt, whole.
func RenderReview(in Review) string {
	ref := fmt.Sprintf("%s#%d", in.Repo, in.ID)
	var b strings.Builder
	b.WriteString(header(in.Frontmatter, in.PromptID, ref, "review", in.Created, fmt.Sprint(in.Attempt), in.Previous, in.Entered, ""))
	parts := map[string]string{
		"spec.md":    "the spec, the issue's text",
		"pr-body.md": "the pull request's body",
		"diff.patch": "the change, main...head",
		"head/":      "the tree at the head, no git history",
		"earlier/":   "this item's earlier reviews",
		"checks/":    "the checks the coordinator ran: the gate log when the repo has one, and the pull request body's link check",
	}
	var hand []string
	for _, p := range in.Parts {
		hand = append(hand, fmt.Sprintf("- `%s`: %s.", filepath.Join(in.Folder, p)+suffix(p), parts[p]))
	}
	lens := "The diff is checked against the spec, the pull request body against the diff, and the red commit against the green one."
	if in.Lenses {
		lens = "Apply every lens in `" + filepath.Join(in.Folder, "head", "standards", "review-lenses.md") + "` to the diff; a hit is a finding at the lens's severity. " + lens
	}
	fmt.Fprintf(&b, `
## Goal

Review attempt %d of %s, "%s", inside factory run: review the change in the handed set against its spec, write `+"`review.md`"+` in the current folder, and stop. Read nothing outside the handed set.

## The handed set

The coordinator built it in %s, the folder above the current one:

%s

## What review.md holds

It opens with this frontmatter, exactly, but for the verdict (one word), the safety list (`+"`[]`"+` for none) and one findings entry per finding:

`+"```"+`
---
type: review
schema_version: 1
work_item: %s
created: %s
attempt: %d
verdict: pass|fail
safety: [ids]
findings: []
---
`+"```"+`

- A finding is written in the list as `+"`{id: F1, severity: important, kind: test-gap, status: open}`"+`: exactly those four keys, one word each.
- Severity: critical (wrong or unsafe), important (a spec promise not kept, a weakened check, a document left out of date), or nice-to-have. Critical and important block the merge.
- Kind: one of fail-open, injection, claim-without-proof, docs-code-mismatch, test-gap, scope-drift, other.
- Status: open, fixed (on this head), or deferred (under a written rule). A critical finding is never deferred. A review with no findings keeps the empty list.
- Verdict: pass when no critical or important finding is open, else fail; the same as the verdict you end with.
- Safety: the ids of the safety findings, as in `+"`[F1, F3]`"+`. A finding is safety only if it can lose data, leak a secret or credential, change repos or infrastructure destructively, or get around a protective guard, and only if it is in the item's threat class where the spec names one (mistakes: honest agents, not crafted input). An id stays in the list when its finding is fixed.

Then these sections, in order: the spec's done-when, one row per item with its evidence and whether it is met; red first (the red commit, its failing output, and whether it comes before the change); claims in the pull request body checked against the diff; findings, one table row per list entry (number, severity, kind, finding, evidence); read scope (only the handed set, or each other source and why); and the verdict, PASS when no critical or important finding is open, else FAIL.

## Skills

%s
## Standing rules

From the factory's review contract (%sstages/review.md), inline:

1. **Fresh context.** You see only the handed set. Every result cites a path in it, a commit, or a check.
2. **The spec decides.** %s
3. **Every instance, in this one pass.** A kind of finding found in several places lists each place.
4. **Raise the bar separately.** Improvements beyond the spec are noted after the findings and never block.

## Steps

1. Read the spec, the pull request body, the diff, the checks and the skills above. Output: nothing yet.
2. Check each done-when item, the red commit and each claim of the body against the diff and the head's tree. Output: the rows and findings.
3. Write `+"`review.md`"+` in the current folder as above. Output: the file.
4. Stop, and print the verdict and the number of open findings by severity.
`, in.Attempt, ref, in.Title, in.Folder, strings.Join(hand, "\n"), ref, in.Created, in.Attempt, skillsText(in.Skills, "review", "the handed set"), factoryURL+in.FactoryRef+"/", lens)
	return b.String()
}

// skillsText is the Skills section: one item per skill, with its path in where
// (the child's tree, or the handed set), or its whole text quoted under it.
func skillsText(ss []Skill, stage, where string) string {
	if len(ss) == 0 {
		return "None apply to this item.\n"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "The factory's skills that apply to this item. Read each one before you start, and follow its %s process. The repo's own rules win where they differ. A script, file or command a skill names that isn't in %s, or that your permissions don't give, isn't yours to run or open: this prompt's other sections take its place, and a link to a source is a citation.\n\n", stage, where)
	for _, s := range ss {
		how := ""
		if s.FromSpec {
			how = " The spec names it: follow it only where the spec says to."
		}
		switch {
		case s.Path != "":
			fmt.Fprintf(&b, "- **Skill:** `%s`, in `%s`.%s\n", s.Name, s.Path, how)
		case strings.TrimSpace(s.Text) != "":
			fmt.Fprintf(&b, "- **Skill:** `%s`, its whole text here.%s\n\n%s\n\n", s.Name, how, quote(s.Text))
		default: // Check refuses it
			fmt.Fprintf(&b, "- **Skill:** `%s`.%s\n", s.Name, how)
		}
	}
	return strings.TrimRight(b.String(), "\n") + "\n"
}

func suffix(p string) string {
	if strings.HasSuffix(p, "/") {
		return "/"
	}
	return ""
}

// Problem is one thing the check refuses.
type Problem struct {
	Line int
	Rule string // empty-section, placeholder, comment, path, command, skill, source
	Text string
}

func (p Problem) String() string { return fmt.Sprintf("line %d: %s: %s", p.Line, p.Rule, p.Text) }

// Opts is what the check knows of the child.
type Opts struct {
	Roots []string // the folders the child may read: its workdir first
	Allow []string // the overlay's permissions.allow rules
	// Placeholder is the one placeholder allowed, brackets included, once, in
	// the Ran in session field before run-attempt fills it: <session id>.
	Placeholder string
	// Writes are the files the prompt tells the child to write, relative to
	// its workdir (pr-body.md, review.md): the only paths named that need
	// not exist yet.
	Writes []string
	// Exists reports whether an absolute path exists; nil is os.Stat. Every
	// path-shaped name the prompt's sections hold in backticks must exist in
	// the child's tree; the header, heading lines and the quoted spec aren't
	// held to it.
	Exists func(string) bool
}

var (
	headingRE   = regexp.MustCompile(`^#{1,6} `)
	emptyItemRE = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s*$`)
	skillRE     = regexp.MustCompile("^- \\*\\*Skill:\\*\\* `([a-z0-9-]+)`")
	issueRE     = regexp.MustCompile(`^The issue, https://github\.com/([^/\s]+/[^/\s]+)/issues/[0-9]+`)
	markerRE    = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s+`)
	// A placeholder is <text> starting with a letter, not an autolink.
	placeRE = regexp.MustCompile(`<([A-Za-z][^<>\n]*)>`)
	spanRE  = regexp.MustCompile("`([^`\n]+)`")
	// An absolute path: "/" and a name, at the start or after a character
	// that is not part of a name, a path, a URL's scheme or a home path.
	absRE  = regexp.MustCompile("(?:^|[^A-Za-z0-9_./~:@-])(/[A-Za-z0-9._-]+(?:/[^\\s`'\"|,;)\\]}>]*)*)")
	homeRE = regexp.MustCompile("(?:^|[^A-Za-z0-9_./~:-])(~[A-Za-z0-9._-]*/[^\\s`'\"|,;)\\]}>]*)")
	// $HOME/... and ${HOME}/... (review 1 F3).
	homeVarRE = regexp.MustCompile(`(\$\{?HOME\}?/[^\s` + "`" + `'"|,;)\]}>]*)`)
	// A path-shaped span: no space, and a file name with an extension, or a
	// folder (a trailing slash).
	pathSpanRE = regexp.MustCompile(`^/?(?:[^\s/*]+/)*(?:[^\s/*]*[A-Za-z0-9_-]\.[A-Za-z][A-Za-z0-9]{0,7}|[^\s/*]+/)$`)
	chainRE    = regexp.MustCompile(`\s*(?:&&|\|\||;|\|)\s*`)
	// A command-shaped word: a name in lower case, or a path to one.
	cmdRE  = regexp.MustCompile(`^(?:\.{0,2}/)?(?:[A-Za-z0-9_.-]+/)*[a-z][a-z0-9_.+-]*$`)
	envRE  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	bashRE = regexp.MustCompile(`^Bash(?:\((.*)\))?$`)
)

// Writes are the files the rendered prompts tell a child to write, relative
// to its workdir: the execute child's PR body and the reviewer's review.
var Writes = []string{"pr-body.md", "review.md"}

// Check is the pre-launch prompt check over the prompt's text. It returns
// every problem, in line order; none means the prompt may launch.
func Check(text string, o Opts) []Problem {
	lines := strings.Split(text, "\n")
	var ps []Problem
	add := func(i int, rule, format string, a ...any) {
		ps = append(ps, Problem{i + 1, rule, fmt.Sprintf(format, a...)})
	}
	// The frontmatter is factory-new's, checked by artifact-check.
	start := 0
	if len(lines) > 0 && lines[0] == "---" {
		for i := 1; i < len(lines); i++ {
			if lines[i] == "---" {
				start = i + 1
				break
			}
		}
	}
	section, sectionAt, content := "", -1, false
	closeSection := func() {
		if sectionAt >= 0 && !content {
			add(sectionAt, "empty-section", "the section %q has nothing in it", section)
		}
	}
	// The skills listed in the Skills section, by the line each is on; given
	// are those whose path or text is there too. The spec is unquoted into
	// spec, for the names in it.
	var spec strings.Builder
	specRepo := ""      // the issue's repo, from the line above the quoted spec
	var specLines []int // the prompt line of each line in spec
	specAt, listed, given, cur := 0, map[string]int{}, map[string]bool{}, ""
	inComment, inFence, placeholderSeen := false, false, false
	for i := start; i < len(lines); i++ {
		l := lines[i]
		if strings.HasPrefix(l, "```") {
			inFence = !inFence
			content = true
			continue
		}
		if !inFence && headingRE.MatchString(l) {
			if strings.HasPrefix(l, "## ") {
				closeSection()
				section, sectionAt, content = strings.TrimSpace(l[3:]), i, false
			}
			continue
		}
		// The quoted spec is the issue's own text, and a quoted skill is the
		// factory's SKILL.md: data, not an order.
		if (section == "Spec" || section == "Skills") && (l == ">" || strings.HasPrefix(l, "> ")) {
			content = true
			switch text := strings.TrimPrefix(strings.TrimPrefix(l, ">"), " "); {
			case section == "Spec":
				specAt = sectionAt
				spec.WriteString(text + "\n")
				specLines = append(specLines, i)
			case cur != "" && strings.TrimSpace(text) != "":
				given[cur] = true
			}
			continue
		}
		if m := issueRE.FindStringSubmatch(l); section == "Spec" && m != nil && specRepo == "" {
			specRepo = m[1]
		}
		if m := skillRE.FindStringSubmatch(l); section == "Skills" && m != nil {
			cur = m[1]
			listed[cur] = i
			if strings.Contains(l, "skills/"+cur+"/SKILL.md`") {
				given[cur] = true
			}
		}
		if inComment || strings.Contains(l, "<!--") {
			rest := l
			if !inComment {
				add(i, "comment", "a template comment is left in the prompt")
				rest = l[strings.Index(l, "<!--")+len("<!--"):]
			}
			inComment = !strings.Contains(rest, "-->")
			continue
		}
		if emptyItemRE.MatchString(l) {
			add(i, "empty-section", "an empty list item")
			continue
		}
		if t := strings.TrimSpace(markerRE.ReplaceAllString(l, "")); t != "" {
			content = true
		}
		for _, m := range placeRE.FindAllStringSubmatch(l, -1) {
			if strings.HasPrefix(m[1], "http://") || strings.HasPrefix(m[1], "https://") {
				continue
			}
			if o.Placeholder != "" && m[0] == o.Placeholder && strings.Contains(l, "**Ran in session:**") && !placeholderSeen {
				placeholderSeen = true
				continue
			}
			add(i, "placeholder", "%s is a placeholder", m[0])
		}
		for _, m := range absRE.FindAllStringSubmatch(l, -1) {
			if !inside(m[1], o.Roots) {
				add(i, "path", "%s is outside the child's tree (%s)", m[1], strings.Join(o.Roots, ", "))
			}
		}
		for _, m := range homeRE.FindAllStringSubmatch(l, -1) {
			add(i, "path", "%s is a home path, outside the child's tree", m[1])
		}
		for _, m := range homeVarRE.FindAllStringSubmatch(l, -1) {
			add(i, "path", "%s is a home path, outside the child's tree", m[1])
		}
		// Every path named in backticks is in the tree (review 1 F1), but
		// for the header's own fields and the files the child is told to write.
		if section != "" {
			for _, m := range spanRE.FindAllStringSubmatch(l, -1) {
				if why := missing(m[1], o); why != "" {
					add(i, "path", "%s", why)
				}
			}
		}
		for _, w := range strings.FieldsFunc(l, func(r rune) bool {
			return r == ' ' || r == '\t' || r == '`' || r == '(' || r == ')' || r == '"' || r == '\'' || r == '='
		}) {
			if w == ".." || strings.HasPrefix(w, "../") || strings.Contains(w, "/../") || strings.HasSuffix(w, "/..") {
				if len(o.Roots) == 0 || !inside(filepath.Join(o.Roots[0], w), o.Roots) {
					add(i, "path", "%s leaves the child's tree", w)
				}
			}
		}
		for _, m := range spanRE.FindAllStringSubmatch(l, -1) {
			if why := command(m[1], o.Allow); why != "" {
				add(i, "command", "%s", why)
			}
		}
	}
	closeSection()
	for _, n := range slices.Sorted(maps.Keys(listed)) {
		if !given[n] {
			add(listed[n], "skill", "the skill %s is listed with neither its path nor its text", n)
		}
	}
	for _, n := range skills.Named(spec.String()) {
		if _, ok := listed[n]; !ok {
			add(specAt, "skill", "the spec names the skill %s, which this prompt doesn't carry: the factory has no skills/%s/SKILL.md, and neither has the child's tree; if the item creates it, the issue says so on a line \"New skill: `%s`\"; if it means no skill of the factory's, reword the issue", n, n, n)
		}
	}
	for _, s := range sources(spec.String(), specRepo, o) {
		add(specLines[s.line], "source", "%s is a source the spec sends the child to, and the child can't open a URL: put a copy in the repo and say so in the same sentence (URL, copied to `path/`), or, if it is only a reference, put it under a References heading", s.url)
	}
	slices.SortStableFunc(ps, func(a, b Problem) int { return a.Line - b.Line })
	return ps
}

// exists is Exists, or a stat.
func (o Opts) exists(p string) bool {
	if o.Exists != nil {
		return o.Exists(p)
	}
	_, err := os.Stat(p) //nolint:gosec // G703: a stat, to refuse a path the child's tree lacks
	return err == nil
}

// missing is why the backticked span s names a path the child's tree
// doesn't hold, or "": s is path-shaped, not a URL, and neither exists
// (relative to the workdir, Roots[0]) nor is one of Writes.
func missing(s string, o Opts) string {
	if strings.Contains(s, "://") || !pathSpanRE.MatchString(s) {
		return ""
	}
	if slices.Contains(o.Writes, s) {
		return ""
	}
	if len(o.Roots) == 0 {
		return fmt.Sprintf("%s is named, and the child has no tree", s)
	}
	p := s
	if !filepath.IsAbs(p) {
		p = filepath.Join(o.Roots[0], p)
	}
	if o.exists(p) {
		return ""
	}
	return fmt.Sprintf("%s is not in the child's tree (%s)", s, o.Roots[0])
}

// inside reports whether the absolute path p is one of roots or under one.
func inside(p string, roots []string) bool {
	p = filepath.Clean(p)
	for _, r := range roots {
		r = filepath.Clean(r)
		if p == r || strings.HasPrefix(p, r+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

// command is why the backticked span s asks for a command the allow list
// doesn't give, or "": a span of two or more words whose first word (after
// any VAR=value) is command-shaped.
func command(s string, allow []string) string {
	// A chain is checked link by link, and every link after the first is a
	// command however short (review 1 F3: git status && rm -rf x).
	if segs := chainRE.Split(strings.TrimSpace(s), -1); len(segs) > 1 {
		for k, seg := range segs {
			if why := link(seg, allow, k > 0); why != "" {
				return why
			}
		}
		return ""
	}
	return link(s, allow, false)
}

func link(s string, allow []string, always bool) string {
	ws := strings.Fields(s)
	for len(ws) > 0 && envRE.MatchString(ws[0]) {
		ws = ws[1:]
	}
	if len(ws) == 0 || (len(ws) < 2 && !always) || !cmdRE.MatchString(ws[0]) {
		return ""
	}
	line := strings.Join(ws, " ")
	for _, a := range allow {
		m := bashRE.FindStringSubmatch(a)
		if m == nil {
			continue
		}
		spec := m[1]
		switch {
		case !strings.Contains(a, "("), spec == "*", spec == "":
			return ""
		case strings.HasSuffix(spec, " *"):
			if p := strings.TrimSuffix(spec, " *"); line == p || strings.HasPrefix(line, p+" ") {
				return ""
			}
		case strings.HasSuffix(spec, ":*"):
			if p := strings.TrimSuffix(spec, ":*"); line == p || strings.HasPrefix(line, p+" ") {
				return ""
			}
		case line == spec:
			return ""
		}
	}
	return fmt.Sprintf("`%s` is not a command the child's allow list gives (%s)", s, strings.Join(allow, ", "))
}

// Commands lists the command names the allow list's Bash rules give, in
// order: Bash(git *) gives git.
func Commands(allow []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, a := range allow {
		m := bashRE.FindStringSubmatch(a)
		if m == nil || m[1] == "" {
			continue
		}
		w := strings.Fields(strings.TrimSuffix(strings.TrimSuffix(m[1], ":*"), " *"))
		if len(w) == 0 || seen[w[0]] {
			continue
		}
		seen[w[0]] = true
		out = append(out, w[0])
	}
	return out
}
