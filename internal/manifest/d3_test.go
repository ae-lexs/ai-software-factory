//go:build manifestdiff

// The D3 comparison for `get` (ADR-001 D3; #145 spec Proposed 8, D4): every
// schema key of every real manifest under every work root in the local config,
// read by the shell `get` (scripts/manifest.sh at RefCommit, read from git,
// never a copy in the tree) and by Get; stdout and exit compared. Each
// difference falls in a class decided before the run (#145 spec D4, and the
// refusals of Proposed 1), or the test fails. It prints counts and key names
// only; a difference in no class also prints its manifest's path, for the
// local reader. Run it with make manifest-diff (needs bash, git and the local
// config).
package manifest

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	osexec "os/exec"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/ae-lexs/ai-software-factory/internal/config"
)

// RefCommit is main before factory#168: the last shell `get`.
const RefCommit = "4743dbc"

type osEnv struct{}

func (osEnv) Getenv(k string) string { return os.Getenv(k) }

// shellClone writes scripts/manifest.sh, the two libraries it sources and the
// schema, at RefCommit, into a folder, and returns it.
func shellClone(t *testing.T, repo string) string {
	t.Helper()
	dir := t.TempDir()
	for _, p := range []string{"scripts/manifest.sh", "scripts/lib/tmp.sh", "scripts/lib/gate-log.sh", "schemas/manifest.schema.yaml"} {
		b, err := osexec.Command("git", "-C", repo, "show", RefCommit+":"+p).Output() //nolint:gosec // G204: fixed paths at a fixed commit
		if err != nil {
			t.Fatalf("%s can't be read from git at %s: %v", p, RefCommit, err)
		}
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// class names the decided difference a pair falls in, or "" for none.
func class(key, shOut string, shRC int, goOut string, goErr error) string {
	if goErr != nil {
		msg := goErr.Error()
		switch {
		case shRC == 0 && shOut == "" && (strings.Contains(msg, " is empty") || strings.Contains(msg, "has no frontmatter")):
			return "D4(1) #110: empty or no frontmatter refused"
		case shRC == 0 && strings.Contains(msg, key+" is a mapping"):
			return "Proposed 1: a mapping value refused"
		}
		return ""
	}
	g, s := strings.TrimSuffix(goOut, "\n"), strings.TrimSuffix(shOut, "\n")
	switch {
	case (key == "artifacts" || key == "blocked_by") && strings.HasPrefix(g, "["):
		return "D4(4): a list in flow form"
	case s != "" && strings.Contains(g, " #") && strings.HasPrefix(g, strings.TrimSpace(s)):
		return "D4(2) E8: a value holding ' #' read whole"
	case strings.Contains(s, `\`):
		return "D4(5): a double-quoted escape decoded"
	}
	return ""
}

func TestD3Get(t *testing.T) {
	for _, tool := range []string{"bash", "git"} {
		if _, err := osexec.LookPath(tool); err != nil {
			t.Fatalf("%s is needed", tool)
		}
	}
	top, err := osexec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Fatal(err)
	}
	repo := strings.TrimSpace(string(top))
	old := shellClone(t, repo)
	cfg, err := config.Load(config.Path(osEnv{}), osEnv{})
	if err != nil {
		t.Fatalf("the local config: %v", err)
	}
	var manifests []string
	for _, r := range cfg.Repos {
		ms, gerr := filepath.Glob(filepath.Join(r.Root, "*", "manifest.md"))
		if gerr != nil {
			t.Fatal(gerr)
		}
		manifests = append(manifests, ms...)
	}
	if len(manifests) == 0 {
		t.Fatal("no manifest under any work root")
	}
	keySet, err := SchemaKeys(repo)
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var pairs, same int
	byClass := map[string]map[string]int{} // class -> key -> count
	files := map[string]map[string]bool{}  // class -> manifests
	var undecided []string
	for _, m := range manifests {
		for _, k := range keys {
			pairs++
			var out, errb bytes.Buffer
			cmd := osexec.Command("bash", filepath.Join(old, "scripts", "manifest.sh"), "get", m, k) //nolint:gosec // G204: the reference script on a real manifest
			cmd.Stdout, cmd.Stderr = &out, &errb
			shRC := 0
			if err := cmd.Run(); err != nil {
				var ee *osexec.ExitError
				if !errors.As(err, &ee) {
					t.Fatalf("shell get: %v", err)
				}
				shRC = ee.ExitCode()
			}
			goOut, goErr := Get(context.Background(), repo, m, k)
			goRC := 0
			if goErr != nil {
				goRC = Usage
			}
			if goRC == shRC && goOut == out.String() {
				same++
				continue
			}
			c := class(k, out.String(), shRC, goOut, goErr)
			if c == "" {
				undecided = append(undecided, fmt.Sprintf("%s %s: shell %d %q, go %d %q %v", m, k, shRC, out.String(), goRC, goOut, goErr))
				continue
			}
			if byClass[c] == nil {
				byClass[c], files[c] = map[string]int{}, map[string]bool{}
			}
			byClass[c][k]++
			files[c][m] = true
		}
	}
	t.Logf("D3 get: %d manifests, %d keys, %d pairs; %d the same; %d different in a decided class; %d undecided",
		len(manifests), len(keys), pairs, same, pairs-same-len(undecided), len(undecided))
	cs := make([]string, 0, len(byClass))
	for c := range byClass {
		cs = append(cs, c)
	}
	sort.Strings(cs)
	for _, c := range cs {
		n, ks := 0, make([]string, 0, len(byClass[c]))
		for k, v := range byClass[c] {
			n += v
			ks = append(ks, fmt.Sprintf("%s %d", k, v))
		}
		sort.Strings(ks)
		t.Logf("  %s: %d pairs in %d manifests (%s)", c, n, len(files[c]), strings.Join(ks, ", "))
	}
	for _, u := range undecided {
		t.Errorf("undecided: %s", u)
	}
}
