package runattempt

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const givenID = "0a053566-dd41-4c8b-bf46-0c6bb88ac379"

func childArgsOf(t *testing.T, f *fx) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(f.childLog, "args"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(b), "\n"), "\n")
}

func argAfter(args []string, flag string) (string, bool) {
	for i := 0; i+1 < len(args); i++ {
		if args[i] == flag {
			return args[i+1], true
		}
	}
	return "", false
}

// --session-id U (factory#141 D3): the coordinator claimed for U before the
// launch, so the child runs as U, not a freshly picked id.
func TestSessionIDFlag(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t, append(f.args(), "--session-id", givenID)...); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	args := childArgsOf(t, f)
	if v, _ := argAfter(args, "--session-id"); v != givenID {
		t.Fatalf("child args %q: --session-id is not %s", args, givenID)
	}
	if childEnvOf(t, f)["FACTORY_SESSION_ID"] != givenID {
		t.Fatal("FACTORY_SESSION_ID is not the given id")
	}
}

// --resume U (D6): the child continues U's transcript; there is no
// --session-id, and the JSON's session_id must still be U.
func TestResumeFlag(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t, append(f.args(), "--resume", givenID)...); code != OK {
		t.Fatalf("exit %d; %s", code, errs)
	}
	args := childArgsOf(t, f)
	if v, _ := argAfter(args, "--resume"); v != givenID {
		t.Fatalf("child args %q: no --resume %s", args, givenID)
	}
	if _, ok := argAfter(args, "--session-id"); ok {
		t.Fatalf("child args %q: --session-id with --resume", args)
	}
	// A resume that reports another id is refused (exit 1), naming it.
	f = newFx(t)
	f.stub(t, `printf '{"session_id":"99999999-0000-4000-8000-000000000000","is_error":false}'`)
	code, _, errs := f.run(t, append(f.args(), "--resume", givenID)...)
	if code != 1 || !strings.Contains(errs, "session_id 99999999-0000-4000-8000-000000000000 is not "+givenID) {
		t.Fatalf("exit %d; %s", code, errs)
	}
}

func TestSessionFlagRefusals(t *testing.T) {
	for name, extra := range map[string][]string{
		"both":                 {"--session-id", givenID, "--resume", givenID},
		"not a uuid":           {"--session-id", "abc"},
		"resume not a uuid":    {"--resume", "../x"},
		"upper case":           {"--session-id", strings.ToUpper(givenID)},
		"session-id twice":     {"--session-id", givenID, "--session-id", givenID},
		"session-id, no value": {"--session-id"},
		"resume a review":      {"--resume", givenID, "--stage", "review", "--manifest", "m", "--run-started", "2026-12-13T00:00:00Z"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFx(t)
			if code, _, _ := f.run(t, append(f.args(), extra...)...); code != Usage {
				t.Fatalf("exit %d, want %d", code, Usage)
			}
			if _, err := os.Stat(filepath.Join(f.childLog, "args")); err == nil {
				t.Fatal("the child ran")
			}
		})
	}
}

// A review child is never resumable (D6).
func TestReviewChildNoPersistence(t *testing.T) {
	f := flags{stage: "review"}
	if a := childArgs(f, givenID, "s.json", []string{"Read"}); !strings.Contains(strings.Join(a, " "), "--no-session-persistence") {
		t.Fatalf("review args %q", a)
	}
	f = flags{stage: "execute"}
	if a := childArgs(f, givenID, "s.json", []string{"Read"}); strings.Contains(strings.Join(a, " "), "--no-session-persistence") {
		t.Fatalf("execute args %q", a)
	}
}
