package run

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

// Review 1 of #215 PR 2, F2: done-when 5 says the child never reads or
// writes the notes, and the execute overlay allowed Read, Edit and Write on
// any path. The run now launches execute with a copy of the overlay that
// denies Read and Edit on the notes repo and the factory clone, as given and
// resolved, as review-folder does for the reviewer. (The coordinator
// scratch can't be denied: the child's worktree is in it, and a deny rule
// beats an allow.)
func TestExecuteOverlayDeniesTheNotesAndTheClone(t *testing.T) {
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	e.NotesRepo = t.TempDir()
	p, err := e.executeOverlay(it)
	if err != nil {
		t.Fatal(err)
	}
	var o struct {
		Permissions struct {
			Allow       []string `json:"allow"`
			Deny        []string `json:"deny"`
			DefaultMode string   `json:"defaultMode"`
		} `json:"permissions"`
	}
	if err = json.Unmarshal([]byte(read(t, p)), &o); err != nil {
		t.Fatalf("%s: %v", p, err)
	}
	var base struct {
		Permissions struct {
			Allow []string `json:"allow"`
		} `json:"permissions"`
	}
	if err = json.Unmarshal([]byte(read(t, filepath.Join(e.Clone, "stages", "overlays", "execute.json"))), &base); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(o.Permissions.Allow, base.Permissions.Allow) || o.Permissions.DefaultMode != "dontAsk" {
		t.Errorf("allow %v mode %q, want the stage overlay's allow %v and dontAsk", o.Permissions.Allow, o.Permissions.DefaultMode, base.Permissions.Allow)
	}
	for _, root := range []string{e.NotesRepo, e.Clone} {
		for _, tool := range []string{"Read", "Edit"} {
			if r := tool + "(/" + root + "/**)"; !slices.Contains(o.Permissions.Deny, r) {
				t.Errorf("deny %v has no %s", o.Permissions.Deny, r)
			}
		}
	}
	// The work root, the prompts and the reports may be outside the notes repo
	// (docs/ADOPTING.md §6): each is denied too (#146, from #215's review 2 N3).
	e.DenyRoots = []string{t.TempDir(), t.TempDir(), ""}
	if p, err = e.executeOverlay(it); err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal([]byte(read(t, p)), &o); err != nil {
		t.Fatal(err)
	}
	for _, root := range e.DenyRoots[:2] {
		for _, tool := range []string{"Read", "Edit"} {
			if r := tool + "(/" + root + "/**)"; !slices.Contains(o.Permissions.Deny, r) {
				t.Errorf("deny %v has no %s", o.Permissions.Deny, r)
			}
		}
	}
	for _, r := range o.Permissions.Deny {
		if r == "Read(//**)" || r == "Read(/./**)" {
			t.Errorf("an unset root became the rule %s", r)
		}
	}
	e.DenyRoots = []string{"relative/work"}
	if _, err = e.executeOverlay(it); err == nil {
		t.Error("a relative root was accepted: its rule would deny nothing")
	}
	// With no notes repo the overlay can't be made: fail closed.
	e.NotesRepo = ""
	if _, err = e.executeOverlay(it); err == nil {
		t.Error("no notes repo, but the execute overlay was made")
	}
}

// Review 1 F7: reviewOut looped forever on an Lstat error other than
// not-exist.
func TestReviewOutRefusesAnUnreadableFolder(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root reads a mode-000 folder")
	}
	e, it, _ := fixture215b(t, "docs: add a line", br201)
	e.ReviewRoot = t.TempDir()
	d := filepath.Join(e.ReviewRoot, "7")
	if err := os.Mkdir(d, 0o000); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(d, 0o700) }) //nolint:gosec // G302: the test's own folder, back to readable for cleanup
	done := make(chan error, 1)
	go func() { _, err := e.reviewOut(it); done <- err }()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("reviewOut in an unreadable folder: no error")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("reviewOut did not return in 5s on an unreadable folder")
	}
}
