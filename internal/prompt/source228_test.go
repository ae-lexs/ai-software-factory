package prompt

import "testing"

// factory#228, from the last review of PR 227. U is the handbook's URL; the
// tree holds third_party/handbook/.
func TestCheckSeesASourceWhereverItsLineStands(t *testing.T) {
	for _, s := range []string{
		// Under another line of the paragraph or the item.
		"Parent: #12\nSource: U", "**Parent:** #12\n**Source:** U", "**Parent:** #12  \n**Source:** U", "Part of #12.\nSource: U",
		"Owner: a\nSource: U\nAppetite: 1 day", "- Write the skill\n  Source: U", "Write the Go skill\nRead U first.", "- Write the Go skill\n  Read U first.",
		"Intro text\nRead these first:\n- U", "Write the skill\nSources:\n- U", "<!-- a note -->\nSource: U", "<details>\nSource: U", "Title\n===\nSource: U",
		"Owner: a\nSource: the handbook,\n[x](U)",
		// A sentence of the same line.
		"Build it. Source: U", "**Goal.** Build it. **Source:** U", "Build it. Read these first:\n- U",
		// After a bold references label's own list.
		"**Related:**\n\n- #12\n\n**Work:**\n\nSource: U", "**Links**\n- #12\n\n**What to do**\n\nRead U", "**Related:**\n- #12\n\nSource: U",
		"**Related:**\n\nSource: U",
		// After a long fence that holds a short one.
		"````\n```\nx\n````\n\nSource: U", "~~~~\n~~~\nx\n~~~~\n\nSource: U",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}

// The folder the work goes in isn't the source's copy.
func TestCheckTakesOnlyACopyForTheCopy(t *testing.T) {
	for _, s := range []string{
		"Read U before you change anything in `third_party/handbook/`.", "Read U to write the skill in `third_party/handbook/`.",
		"Source: U, for the skill in `third_party/handbook/`.", "Source: U (the skill lives in `third_party/handbook/`).",
		"- **Source:** the handbook ([x](U), pinned at `010b9b9`), for a new skill under `third_party/handbook/`.",
		"Source: U, to put at `third_party/handbook/`", "Source: U, whose port lives in `third_party/handbook/`", "Source: U, used in `third_party/handbook/`",
		"In `third_party/handbook/`, copy what U says.", "Read `third_party/handbook/`, then copy U",
		// A copy that is still to be made, or isn't there.
		"Source: U, to be copied to `third_party/handbook/`.", "Source: U, not yet copied to `third_party/handbook/`.",
		"Source: U, copy it to `third_party/handbook/`.", "Source: U, copy to `third_party/handbook/`.", "Read U and put in `third_party/handbook/` a copy of it.",
		"Source: put in `third_party/handbook/` a copy of U",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}

// What passed before still does.
func TestCheckStillPassesReferencesAndCopies(t *testing.T) {
	for _, s := range []string{
		"Source: U, copied to `third_party/handbook/`.", "Source: U (vendored at `third_party/handbook/`)", "Source: U, vendored under `third_party/handbook/`",
		"Source: U; its text is short", "Source: U, a copy is in `third_party/handbook/`", "Source: U (copy: `third_party/handbook/`)", "Read U at `third_party/handbook/`.",
		"`third_party/handbook/` is a copy of U; read it.", "Source: `third_party/handbook/` (copied from U)", "Source: `third_party/handbook/`, a copy of [the handbook](U)",
		"Owner: a\nSource: U, copied to `third_party/handbook/`\nParent: U/issues/1",
		"Parent: U\nOwner: a", "Write the skill\nParent: U", "Build it. Decided in [#79](U).",
		"The server should\nopen U in the test.", "The CLI must parse the flag and\nfetch U with a limit.",
		"**Related:**\n\n- Source: U\n- Read U", "**Related:**\n- Source: the handbook,\n  U", "**Related:**\n- a\n\n  Source: U", "**Related:**\n\n- Source: U\n\n- Source: U",
		"````\n```\nSource: U\n```\n````", "```go\nSource: U\n```",
	} {
		want := 0
		if s == "Source: U; its text is short" {
			want = 1 // the control: the same line with no copy
		}
		if _, ps := sourceProblems(shape(s)); len(ps) != want {
			t.Errorf("%q: %v", s, ps)
		}
	}
}
