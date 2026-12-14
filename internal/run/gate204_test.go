package run

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #204: Exec.Gate asks scripts/manifest.sh needs-gate-log with the item's
// manifest first. Exit 1 (a pull-request repo with no gate targets: RMP, the
// fixture) runs no gate-check, since there are no targets and the evidence is
// CI; exit 0 runs it as before; anything else is an error and runs nothing (K1).
func TestGateOnlyWhereAGateLogIsNeeded(t *testing.T) {
	for _, c := range []struct {
		code    string
		runs    bool
		wantErr bool
	}{{"0", true, false}, {"1", false, false}, {"2", false, true}, {"127", false, true}} {
		t.Run("needs-gate-log exit "+c.code, func(t *testing.T) {
			clone, repo, work := t.TempDir(), t.TempDir(), t.TempDir()
			gateRec, needRec := filepath.Join(t.TempDir(), "gate"), filepath.Join(t.TempDir(), "need")
			if err := os.MkdirAll(filepath.Join(clone, "scripts"), 0o750); err != nil {
				t.Fatal(err)
			}
			gate := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + gateRec + "\n"
			need := "#!/bin/sh\nprintf '%s\\n' \"$@\" > " + needRec + "\necho 'needs-gate-log: said so' >&2\nexit " + c.code + "\n"
			for name, body := range map[string]string{"gate-check.sh": gate, "manifest.sh": need} {
				if err := os.WriteFile(filepath.Join(clone, "scripts", name), []byte(body), 0o700); err != nil { //nolint:gosec // G306, G703: a test's own stub script in its temp folder
					t.Fatal(err)
				}
			}
			m := filepath.Join(work, "manifest.md")
			err := (&Exec{Clone: clone, RepoDir: repo}).Gate(Item{ID: 7, Path: m}, "abc")
			if (err != nil) != c.wantErr {
				t.Fatalf("err %v, want an error: %v", err, c.wantErr)
			}
			if c.wantErr && !strings.Contains(err.Error(), "said so") {
				t.Fatalf("the error doesn't carry the script's output: %v", err)
			}
			if b, _ := os.ReadFile(needRec); string(b) != "needs-gate-log\n"+m+"\n" {
				t.Fatalf("needs-gate-log args %q", b)
			}
			_, statErr := os.Stat(gateRec)
			if ran := statErr == nil; ran != c.runs {
				t.Fatalf("gate-check ran: %v, want %v", ran, c.runs)
			}
		})
	}
}
