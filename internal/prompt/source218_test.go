package prompt

import (
	"strings"
	"testing"
)

const handbook = "https://github.com/ae-lexs/go-senior-level-handbook"

// sourceProblems is a prompt whose spec holds s, in a tree that has
// third_party/handbook/, and what the source rule refuses in it.
func sourceProblems(s string) (string, []Problem) {
	in := rmpItem()
	in.Spec += "\n\n" + s
	text := RenderExecute(in)
	tree := in.tree()
	o := Opts{Roots: []string{in.wt()}, Allow: executeAllow, Placeholder: "<session id>", Writes: Writes}
	o.Exists = func(p string) bool {
		return strings.HasSuffix(strings.TrimSuffix(p, "/"), "third_party/handbook") || tree(p)
	}
	var ps []Problem
	for _, p := range Check(text, o) {
		if p.Rule == "source" {
			ps = append(ps, p)
		}
	}
	return text, ps
}

// factory#218 (c): a spec that sends the child to a URL is refused before the
// launch, by the URL and its line: the child has no web access.
func TestCheckRefusesASourceTheChildCantOpen(t *testing.T) {
	for name, s := range map[string]string{
		"#149's own line":   "- **Source:** the Go Senior-Level Handbook ([ae-lexs/go-senior-level-handbook](" + handbook + "), pinned at `010b9b9`). The skill is built from the handbook: its structure and rules are taken from it, not written from scratch (orchestrator, 2026-12-11).",
		"sources, plural":   "Sources: " + handbook,
		"read a link":       "1. Read [the handbook, v1.2](" + handbook + ") first.",
		"read an address":   "Read " + handbook + " before you start.",
		"in mid-sentence":   "Start the server, then open " + handbook + ".",
		"over a line":       "You must follow the rules in\n[the handbook](" + handbook + ").",
		"a list of sources": "**Sources:**\n\n- the plan, in this issue\n- " + handbook,
		"a copy not there":  "- Source: " + handbook + ", copied to `third_party/other/`",
	} {
		t.Run(name, func(t *testing.T) {
			text, ps := sourceProblems(s)
			if len(ps) != 1 {
				t.Fatalf("want one source refusal, got %v", ps)
			}
			if !strings.Contains(ps[0].Text, handbook+" ") {
				t.Errorf("the reason doesn't name the URL: %s", ps[0].Text)
			}
			if l := strings.Split(text, "\n")[ps[0].Line-1]; !strings.Contains(l, handbook) {
				t.Errorf("line %d isn't the URL's: %s", ps[0].Line, l)
			}
		})
	}
}

// A link that is only a reference passes, and so does a source whose copy is
// in the child's tree.
func TestCheckPassesALinkThatIsOnlyAReference(t *testing.T) {
	for name, s := range map[string]string{
		"a decision":               "Decided at [the gate](" + handbook + "/issues/79), quoted here.",
		"a decision table":         "| The design (D1-D8) | [#79 spec gate](" + handbook + ") | decided |",
		"a parent":                 "- Parent: " + handbook,
		"an adjective":             "- #69, the postmortem (open concern): " + handbook,
		"a follow-up":              "- #146 (follow-up, D-A a): " + handbook,
		"an instruction, cited":    "Read the config as decided (" + handbook + ").",
		"the next sentence":        "Read the config. Decided in [#79](" + handbook + ").",
		"after the list":           "Sources:\n- `third_party/handbook/`\n\nDecided at " + handbook,
		"a references section":     "## References\n\n- Source: " + handbook + "\n- Read [the handbook](" + handbook + ")",
		"a code fence":             "```\nSource: " + handbook + "\n```",
		"a file of the repo's own": "The title must follow [L378](https://github.com/ae-lexs/realtime-messaging-platform/blob/d4266a8/third_party/handbook#L378-L386).",
		"a source in the tree":     "- **Source:** the handbook ([repo](" + handbook + ")), copied to `third_party/handbook/`.",
		"a reading, with its copy": "Read [the handbook](" + handbook + "), at `third_party/handbook/`.",
	} {
		t.Run(name, func(t *testing.T) {
			if _, ps := sourceProblems(s); len(ps) > 0 {
				t.Errorf("refused: %v", ps)
			}
		})
	}
}

// Another repo's file, or one of its own that the tree lacks, isn't there to read.
func TestCheckRefusesAFileTheTreeLacks(t *testing.T) {
	for _, u := range []string{
		"https://github.com/ae-lexs/other/blob/main/third_party/handbook",
		"https://github.com/ae-lexs/realtime-messaging-platform/blob/main/third_party/other.md",
		"https://github.com/ae-lexs/realtime-messaging-platform/blob/main",
	} {
		if _, ps := sourceProblems("Read [it](" + u + ") first."); len(ps) != 1 {
			t.Errorf("%s: %v", u, ps)
		}
	}
}

// Review 1 of PR 227: the shapes people write, U being the handbook's URL.
const own = "https://github.com/ae-lexs/realtime-messaging-platform/"

func shape(s string) string { return strings.ReplaceAll(s, "U", handbook) }

// F2, F3: these send the child to U, however they are written.
func TestCheckSeesASourceInPlainWords(t *testing.T) {
	for _, s := range []string{
		"Before coding, read U.", "Always read U.", "Also read U.", "Carefully read U.", "You can read U.", "You need to read U.",
		"The child must read U.", "Start by reading U.", "Read: U", "**Read:** U", "- [ ] Read [x](U).", "Note: read U.",
		"Read the v1.2 handbook at U.", "Read the handbook v1.2: [x](U)", "Read the handbook (U) before you start.",
		"Clone the repo and read U.", "Read these first:\n\n- U", "- Read:\n  - U",
		"- [ ] Source: U", "**Source (pinned):** U", "_Source:_ U", "| Source | U |", "> Source: U",
		"- **Source:** the handbook,\n  [x](U)", "Sources:\nU", "Sources:\n- the handbook,\n  U", "Source: " + strings.Replace(handbook, "https", "HTTPS", 1),
		"Source: U. The new skill goes in `third_party/handbook/`.", "Read U, then change `third_party/handbook/`.",
		"Read `third_party/handbook/` and U.", "Read [a](" + own + "blob/main/third_party/handbook) and [b](U).",
		"## Reference implementation\n\nRead [x](U) and port it.", "## Links to read first\n\n- Source: U", "## Related work to port\n\nSource: U",
		"```inline```\n\nSource: U",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
	if _, ps := sourceProblems(shape("Read [a](U/a) and [b](U/b).")); len(ps) != 2 {
		t.Errorf("two links, each is named: %v", ps)
	}
}

// F1, F5: these cite U, or the tree holds it.
func TestCheckPassesACitationInPlainWords(t *testing.T) {
	for _, s := range []string{
		"- Read the config\n- Parent: U", "- Read the config\n- Decided in [#79](U)", "Read the config\n\nParent: U",
		"Open questions: [#79](U)", "**Open questions:** U", "- Open concern: U", "Open issue: U", "Open since 2026-12-01: U", "- Follow up: U",
		"Open findings from the review of #93 ([review.md](U)).",
		"Fetch timeout, seen in [x](U)", "Read errors fail closed, as in U", "Copy changes only, per [#12](U)", "Clone creation is covered by [#12](U)",
		"A push and a fetch both hung, see U", "Read the config, as decided in U", "Read the config as [decided](U).", "Follow the naming decided in [#79](U).",
		"Push the branch, then open a PR like U.", "The CLI should fetch U with a limit.", "The server must open U in the test.", "It must follow a redirect to U.",
		"The CLI should parse the flag and fetch U.",
		"Read [it](" + own + "blob/main/third_party/handbook?plain=1#L3).", "Read [it](" + own + "tree/main/third_party/handbook).",
		"Read [it](" + strings.Replace(own, "ae-lexs", "AE-Lexs", 1) + "blob/main/third_party/handbook).",
		"## References\n\n### Books\n\n- Source: U", "## 7. References\n\n- Source: U", "## See also\n\n- Source: U", "**References**\n\n- Source: U",
		"~~~\nSource: U\n~~~", "- Source: U,\n  copied to `third_party/handbook/`", "Read `third_party/handbook/`, a copy of U.",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) > 0 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}
