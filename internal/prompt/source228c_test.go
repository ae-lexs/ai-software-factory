package prompt

import "testing"

// factory#228, review 2 of PR 229, N1: every text here is refused by the check
// before that PR, so a rule that sees more must refuse it too.
func TestCheckRefusesWhatItRefusedBefore(t *testing.T) {
	for _, s := range []string{
		// The source on one line, its address on the next.
		"Source: the Go handbook\nLink: U", "Source: the Go handbook\nLinks: U", "Source: the Go handbook\nLink (pinned): U",
		"Source: the Go handbook\nReference: U", "Source: the Go handbook\nSee also: U", "- **Source:** the Go handbook\n  **Link:** U",
		"**Source:** the Go handbook\n**Link:** U", "> Source: the Go handbook\n> Link: U", "Source:\nLink: U", "Sources:\nLinks: U",
		"Source: the Go handbook, v1.2\nOwner: b\nLink: U", "Source: the Go handbook. Link: U", "Source: the Go handbook. See also: U",
		// Any other label under a block that a Source label opens.
		"Source: the spike\nPR: U", "Source: the spike\nIssue: U", "Source: the design\nDecision: U", "Source: the thread\nContext: U",
		"Source: the thread\nDiscussion: U", "Source: the plan\nEpic: U", "Source: the plan\nRelated: U", "Source: the plan\nPart of: U",
		"Source: the brief. Parent: U",
		// A reading instruction whose object is on the next line.
		"Read the Go handbook:\nLink: U", "Read the Go handbook:\nIssue: U", "Read the rules,\nContext: U",
		// Words that name what to read.
		"Read design questions in U first.", "Read design question 3 in U.", "Read access: U", "Open design question: U",
		// Not a word for a copy before.
		"Source: `third_party/handbook/` (mirrored from U)",
	} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
	// A label on a later line, which nothing saw before: its address may follow it.
	for _, s := range []string{"Parent: #12\nSource: the Go handbook\nLink: U", "Parent: #12\nSource: the Go handbook\nSee also: U"} {
		if _, ps := sourceProblems(shape(s)); len(ps) != 1 {
			t.Errorf("%q: %v", s, ps)
		}
	}
}
