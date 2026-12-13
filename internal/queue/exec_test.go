package queue

import (
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// fakeClone makes CLONE/scripts/tracker-gh.sh, a fixture that prints OUT and
// exits CODE for every call: Exec's seams read through it (review 1 F4 b).
func fakeClone(t *testing.T, out string, code int) string {
	t.Helper()
	d := t.TempDir()
	if err := os.MkdirAll(filepath.Join(d, "scripts"), 0o700); err != nil {
		t.Fatal(err)
	}
	// out is printf's format (fixtures hold no %), so \n in it is a newline.
	body := "#!/bin/sh\nprintf '" + out + "'\necho 'fixture stderr' >&2\nexit " + strconv.Itoa(code) + "\n"
	if err := os.WriteFile(filepath.Join(d, "scripts", "tracker-gh.sh"), []byte(body), 0o700); err != nil { //nolint:gosec // G306: a fixture script under t.TempDir must be executable
		t.Fatal(err)
	}
	return d
}

func TestExec(t *testing.T) {
	t.Run("issue-state trims the newline", func(t *testing.T) {
		st, err := Exec{fakeClone(t, `CLOSED\n`, 0)}.IssueState("acme/factory#3")
		if err != nil || st != "CLOSED" {
			t.Errorf("got %q, %v", st, err)
		}
	})
	t.Run("exit 4 is Deferred", func(t *testing.T) {
		_, err := Exec{fakeClone(t, ``, 4)}.QueueFields("acme/factory")
		if !errors.Is(err, ErrDeferred) {
			t.Errorf("exit 4: got %v, want ErrDeferred", err)
		}
	})
	t.Run("exit 2 is refused, not deferred", func(t *testing.T) {
		_, err := Exec{fakeClone(t, ``, 2)}.QueueFields("acme/factory")
		if err == nil || errors.Is(err, ErrDeferred) {
			t.Errorf("exit 2: got %v, want a refusal", err)
		}
	})
	t.Run("sub-issues lines", func(t *testing.T) {
		kids, err := Exec{fakeClone(t, `acme/factory#104\nacme/factory#24\n`, 0)}.SubIssues("acme/factory", 16)
		if err != nil || len(kids) != 2 || kids[1] != "acme/factory#24" {
			t.Errorf("got %v, %v", kids, err)
		}
	})
	t.Run("sub-issues of a leaf", func(t *testing.T) {
		kids, err := Exec{fakeClone(t, ``, 0)}.SubIssues("acme/factory", 141)
		if err != nil || len(kids) != 0 {
			t.Errorf("got %v, %v", kids, err)
		}
	})
	t.Run("sub-issues refuses a line that is not OWNER/REPO#N", func(t *testing.T) {
		if _, err := (Exec{fakeClone(t, `acme/factory#104\ngarbage\n`, 0)}).SubIssues("acme/factory", 16); err == nil {
			t.Error("a bad line: no refusal")
		}
	})
	t.Run("no script", func(t *testing.T) {
		if _, err := (Exec{t.TempDir()}).QueueFields("acme/factory"); err == nil || errors.Is(err, ErrDeferred) {
			t.Errorf("missing script: got %v", err)
		}
	})
}
