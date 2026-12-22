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
