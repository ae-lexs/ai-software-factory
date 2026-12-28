package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #104: --agent-merge merges only when merge-eligible.sh says so, asked about
// the item's manifest (#253), the item, its pull request and the head. No
// script is a refusal too. --wait: it does the merge's waiting (#289).
func TestMergeNeedsMergeEligible(t *testing.T) {
	for name, c := range map[string]struct {
		stub   string
		merges bool
	}{
		"eligible":     {"exit 0", true},
		"refused":      {"echo 'merge-eligible: no: current: behind main' >&2; exit 1", false},
		"unreadable":   {"exit 2", false},
		"a stale pin":  {"exit 3", false},
		"not there":    {"", false},
		"another head": {`[ "$*" = "--wait --manifest $(cat "$0.manifest") o/r#7 9 $(cat "$0.head")" ]`, true},
	} {
		t.Run(name, func(t *testing.T) {
			e, it, head, rec := fixture201(t)
			nh, err := e.commitReview(it, reviewFile(t), 1, head)
			if err != nil {
				t.Fatal(err)
			}
			p := filepath.Join(e.Clone, "scripts", "merge-eligible.sh")
			if c.stub == "" {
				_ = os.Remove(p)
			} else if werr := os.WriteFile(p, []byte("#!/bin/sh\n"+c.stub+"\n"), 0o700); werr != nil { //nolint:gosec // G306: a test's own stub
				t.Fatal(werr)
			}
			if werr := os.WriteFile(p+".head", []byte(nh), 0o600); werr != nil {
				t.Fatal(werr)
			}
			if werr := os.WriteFile(p+".manifest", []byte(it.Path), 0o600); werr != nil {
				t.Fatal(werr)
			}
			err = e.Merge(it, head, nh)
			if (err == nil) != c.merges || ghMerged(t, rec) != c.merges {
				t.Fatalf("err %v, merged %v", err, ghMerged(t, rec))
			}
			if name == "refused" && !strings.Contains(err.Error(), "behind main") {
				t.Errorf("the reason is lost: %v", err)
			}
		})
	}
}
