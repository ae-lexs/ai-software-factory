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
// and one that asks for a command outside the child's allow list. Every rule
// skips the quoted spec: it is the issue's own text, data the child reads, not
// an order the coordinator gives.
package prompt

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strings"
)

// Execute is what an execute prompt is rendered from.
type Execute struct {
	Frontmatter string // the stored prompt's frontmatter, both --- lines included
	Repo        string // OWNER/REPO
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
	_ = in
	return "" // red (#215): not rendered yet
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
	_ = in
	return "" // red (#215): not rendered yet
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
	Rule string // empty-section, placeholder, comment, path, command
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
}

var (
	headingRE   = regexp.MustCompile(`^#{1,6} `)
	emptyItemRE = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s*$`)
	markerRE    = regexp.MustCompile(`^\s*(?:[-*+]|[0-9]+[.)])\s+`)
	// A placeholder is <text> starting with a letter, not an autolink.
	placeRE = regexp.MustCompile(`<([A-Za-z][^<>\n]*)>`)
	spanRE  = regexp.MustCompile("`([^`\n]+)`")
	// An absolute path: "/" and a name, at the start or after a character
	// that is not part of a name, a path, a URL's scheme or a home path.
	absRE  = regexp.MustCompile("(?:^|[^A-Za-z0-9_./~:@-])(/[A-Za-z0-9._-]+(?:/[^\\s`'\"|,;)\\]}>]*)*)")
	homeRE = regexp.MustCompile("(?:^|[^A-Za-z0-9_./~:-])(~[A-Za-z0-9._-]*/[^\\s`'\"|,;)\\]}>]*)")
	// A command-shaped word: a name in lower case, or a path to one.
	cmdRE  = regexp.MustCompile(`^(?:\.{0,2}/)?(?:[A-Za-z0-9_.-]+/)*[a-z][a-z0-9_.+-]*$`)
	envRE  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*=`)
	bashRE = regexp.MustCompile(`^Bash(?:\((.*)\))?$`)
)

// Check is the pre-launch prompt check over the prompt's text. It returns
// every problem, in line order; none means the prompt may launch.
func Check(text string, o Opts) []Problem {
	_, _ = text, o
	return nil // red (#215): no check yet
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
	ws := strings.Fields(s)
	for len(ws) > 0 && envRE.MatchString(ws[0]) {
		ws = ws[1:]
	}
	if len(ws) < 2 || !cmdRE.MatchString(ws[0]) {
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
	_ = allow
	return nil // red (#215)
}
