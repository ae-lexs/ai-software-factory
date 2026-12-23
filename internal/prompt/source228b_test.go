package prompt

import "testing"

// factory#228, review 1 of PR 229, F1: what is right after the list of a bold
// references label isn't in it.
func TestCheckEndsABoldLabelsListWhereItEnds(t *testing.T) {
	for _, s := range []string{
		"**Related:**\n- #12\n## Work\nSource: U", "**Related:**\n- #12\n## Work\n- Source: U", "**Related:**\n- #12\n## Work\n\n- Source: U",
		"**Related:**\n\n- #12\n### Work\n- Read U first.", "**Changelog**\n- x\n# Work\n- Read U",
		"**Related:**\n- #12\n**Work:**\n- Source: U", "**Related:**\n- #12\n**Work:**\n\n- Source: U", "**Related:**\n- #12\n**What to do**\nRead U",
		"**Related:**\n- #12\n**What to do**\n1. Read U", "**Related:**\n\n- #12\n**Solution**\n\n1. Read U",
		"**Related:**\n- #12\n**Source:** U", "**Related:**\n- #12\nSource: U", "**Related:**\n- #12\nRead U first.",
		"**Related:**\n- #12\n| Source | U |", "**Related:**\n- #12\n| Skill | Source: U |", "**Related:**\n- #12\n```\nx\n```\n- Read U", "**Related:**\n- #12\n```\nx\n```\nSource: U", "**Related:**\n- #12\n\n1. Read U",
		"**Related:**\n- #12\n---\n- Read U", "**Related:**\n- #12\n<details>\n- Read U",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
	for _, s := range []string{
		"**Related:**\n- Source: U\n- Read U\n\n- Read U", "**Related:**\n- the handbook,\nU", "**Related:**\n1. Read U\n\n2. Read U",
		"**Related:**\n- a\n  ```\n  x\n  ```\n  Source: U", "**Related:**\n- #12\n**Links:**\n- Read U",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 0 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}

// F2: a folder where a copy is still to be made, or is missing, isn't the copy.
func TestCheckRefusesACopyStillToBeMade(t *testing.T) {
	const p = "`third_party/handbook/`"
	for _, s := range []string{
		"Read U to make a copy in " + p, "Source: U, make a copy in " + p, "Source: U (make a local copy at " + p + ")", "Source: U, create a copy under " + p,
		"Source: U, put a copy in " + p, "Source: U, add the copy at " + p, "Source: U, the item adds a copy at " + p, "Download U, keep a copy in " + p,
		"Source: U, needs a copy in " + p, "Source: U, still to get a copy in " + p, "Source: U, without a copy in " + p, "Source: U, cannot find a copy in " + p,
		"Source: U, once copied to " + p, "Read U when copied to " + p, "Source: U, want it copied to " + p,
		"Source: " + p + ": a copy of U is missing", "Source: U, a copy in " + p + " is missing", "Source: U, a copy in " + p + " must be made",
		"Source: U, which must be read, copied to " + p, "Clone U at " + p, "Download U at " + p, "Copy U at " + p, "Source: create " + p + ", a copy of U",
		"Source: " + p + ", not a copy of U", "Source: " + p + ", a copy of what must be read U", "Source: " + p + " is a copy of the template, read U",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}

// F3: a sentence that does say where the copy is.
func TestCheckTakesACopyInOrdinaryWords(t *testing.T) {
	const p = "`third_party/handbook/`"
	for _, s := range []string{
		"Source: U, copied into the repo at " + p, "Source: U, vendored in the repo at " + p, "Source: U, a copy is in the repo at " + p, "Source: U, a copy in the repo, " + p,
		"Source: U, copied in this repo under " + p, "Source: U (copy in the tree: " + p + ")", "Source: U (in the tree at " + p + ")", "Source: U, now at " + p,
		"Source: U, a full copy is at " + p, "Source: U, a pinned copy is in " + p, "Source: U, whose copy is " + p, "Source: U, with a copy in " + p,
		"Source: U, copied verbatim to " + p, "Source: U, copied (v1.2) to " + p, "Source: U, copied to the folder " + p, "Source: U, copied as " + p,
		"Source: U, mirrored in " + p, "Source: U, checked in at " + p, "Source: U, vendored with its license at " + p, "Source: U - a copy is in " + p,
		"Source: " + p + ", a verbatim copy of U", "Source: " + p + ", the repo's copy of U", "Source: " + p + " - a copy of U",
		"Source: " + p + ", copied verbatim from U", "Source: " + p + ", copied on 2026-12-01 from U",
		"Source: U\nCopy at " + p, "Source: U\nCopy in the repo: " + p, "Copy the rules of U, vendored at " + p + ", into the skill",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 0 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}

// F4: which labels end what a Source label on a later line covers. One that
// opens the block covers all of it, as before (review 2, N1).
func TestCheckEndsASourceLabelAtACitationsLabel(t *testing.T) {
	for _, l := range []string{"Issue", "PR", "Epic", "Context", "Discussion", "Tracked in", "Depends on", "Blocks", "Parent issue", "Related issues", "Follow-up of", "Owner (team)"} {
		if _, ps := sourceProblems(shape("Size: small\nSource: the brief\n" + l + ": U")); len(ps) != 0 {
			t.Errorf("%s: %v", l, ps)
		}
	}
	for _, s := range []string{"Source: the handbook\nReference implementation: U", "Source: the handbook\nRelated work: port U", "Source: the handbook\nChapter 3: U"} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
	for _, s := range []string{"Owner: a\nRead access for the bot: U", "Owner: a\nOpen design question: U"} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 0 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}
