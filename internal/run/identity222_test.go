package run

import (
	"strings"
	"testing"
)

// factory#222: the review commit the coordinator makes is the agent account's,
// whatever identity the coordinator's own environment holds (fixture201 sets
// t@example.invalid there).
func TestReviewCommitIsTheAgentAccounts(t *testing.T) {
	e, it, head, _ := fixture201(t)
	e.AgentName, e.AgentEmail = "acme-bot", "12+acme-bot@users.noreply.github.com"
	nh, err := e.commitReview(it, reviewFile(t), 1, head)
	if err != nil {
		t.Fatal(err)
	}
	want := "acme-bot <12+acme-bot@users.noreply.github.com> acme-bot <12+acme-bot@users.noreply.github.com>"
	if got := g(t, e.RepoDir, "log", "-1", "--format=%an <%ae> %cn <%ce>", nh); got != want {
		t.Errorf("the review commit is %q, want %q", got, want)
	}
}

// With no identity nothing is committed or pushed.
func TestReviewCommitNeedsAnIdentity(t *testing.T) {
	e, it, head, _ := fixture201(t)
	e.AgentName, e.AgentEmail = "", ""
	if _, err := e.commitReview(it, reviewFile(t), 1, head); err == nil || !strings.Contains(err.Error(), "agent account") {
		t.Fatalf("err = %v, want a refusal naming the agent account", err)
	}
	if tip := g(t, e.RepoDir, "ls-remote", "origin", "refs/heads/"+br201); !strings.HasPrefix(tip, head) {
		t.Errorf("origin's branch moved: %s, want %s", tip, head)
	}
}
