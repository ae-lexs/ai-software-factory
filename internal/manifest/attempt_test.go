package manifest

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const attemptYAML = `stages:
  execute:
    retry_budget: 2
    clock_minutes: 90
    target_minutes: 30
  review:
    clock_minutes: 45
    target_minutes: 15
run:
  item_minutes: 240
  item_target_minutes: 90
  grace_minutes: 3
`

func entry(entered, left string) string {
	return "  - name: execute\n    entered: " + entered + "\n    left: " + left + "\n"
}

func attemptFx(t *testing.T, yaml, manifest string) (clone, path string) {
	t.Helper()
	clone = t.TempDir()
	if yaml != "" {
		if err := os.WriteFile(filepath.Join(clone, "factory.yaml"), []byte(yaml), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	path = filepath.Join(t.TempDir(), "manifest.md")
	if err := os.WriteFile(path, []byte(manifest), 0o600); err != nil {
		t.Fatal(err)
	}
	return clone, path
}

// The guard behind manifest.sh (the shell suite, manifest-rules.test.sh, runs
// it end to end): the entry open at a PR's marker counts for that PR, and
// every input it can't read refuses.
func TestAttempt(t *testing.T) {
	plan := "Split plan: 4 PRs, 2026-12-13, https://example.invalid/p\n"
	mark := func(ts string, k string) string { return "| " + ts + " | split (pr) | pr=" + k + " |\n" }
	two := "---\nid: 7\nstages:\n" + entry("2026-12-05T01:00:00Z", "2026-12-05T01:10:00Z") + entry("2026-12-05T02:00:00Z", "2026-12-05T02:10:00Z") + "---\n\n"
	cases := []struct {
		name, yaml, manifest string
		n                    int
		err                  string
	}{
		{"item: attempt 3 refused", attemptYAML, two, 3, "would open execute attempt 3;"},
		{"split: PR 2 opened after both entries: attempt 1", attemptYAML, two + plan + mark("2026-12-05T03:00:00Z", "2"), 1, ""},
		{"split: PR 2 opened while entry 2 was open: attempt 2", attemptYAML, two + plan + mark("2026-12-05T02:05:00Z", "2"), 2, ""},
		{"split: PR 2 opened while entry 1 was open: attempt 3 refused", attemptYAML, two + plan + mark("2026-12-05T01:05:00Z", "2"), 3, "of planned PR 2 of 4"},
		{"no factory.yaml", "", two, 0, "retry_budget"},
		{"an entered time that can't be read", attemptYAML, "---\nid: 7\nstages:\n" + entry("yesterday", "null") + "---\n\n" + plan + mark("2026-12-05T03:00:00Z", "1"), 0, "not an RFC 3339 time"},
		{"no frontmatter", attemptYAML, "# x\n", 0, "no frontmatter"},
		{"a log row that can't be read", attemptYAML, two + "| 2026-99-99T00:00:00Z | x | y |\n", 0, "line"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			clone, p := attemptFx(t, c.yaml, c.manifest)
			n, _, err := Attempt(clone, p)
			if c.err != "" {
				if err == nil || !strings.Contains(err.Error(), c.err) {
					t.Fatalf("n %d err %v, want %q", n, err, c.err)
				}
				return
			}
			if err != nil || n != c.n {
				t.Fatalf("n %d err %v, want %d", n, err, c.n)
			}
		})
	}
}

func TestAttemptRun(t *testing.T) {
	clone, p := attemptFx(t, attemptYAML, "---\nid: 7\nstages:\n"+entry("2026-12-05T01:00:00Z", "null")+"---\n")
	var out, errb bytes.Buffer
	if code := Run(context.Background(), []string{"attempt", p}, mapEnv{"FACTORY_CLONE": clone}, &out, &errb); code != OK || out.String() != "manifest: execute attempt 2\n" {
		t.Fatalf("exit %d out %q err %q", code, out.String(), errb.String())
	}
	out.Reset()
	if code := Run(context.Background(), []string{"attempt", "--help"}, mapEnv{}, &out, &errb); code != Usage || !strings.Contains(out.String(), "per planned PR") {
		t.Fatalf("help: exit %d", code)
	}
	for _, args := range [][]string{{"attempt"}, {"attempt", p, "x"}} {
		if code := Run(context.Background(), args, mapEnv{"FACTORY_CLONE": clone}, &out, &errb); code != Usage {
			t.Fatalf("%v: exit %d", args, code)
		}
	}
	if code := Run(context.Background(), []string{"attempt", p}, mapEnv{}, &out, &errb); code != Usage {
		t.Fatalf("no FACTORY_CLONE: exit %d", code)
	}
}

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }
