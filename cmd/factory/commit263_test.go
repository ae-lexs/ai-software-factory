package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// #263: `factory commit` prints the stamp, with no pin check, and `factory run`
// is wired to it: a matching pin doesn't let an unstamped binary start.
func TestCommitStamp(t *testing.T) {
	oldV, oldC := version, commit
	t.Cleanup(func() { version, commit = oldV, oldC })
	clone := t.TempDir()
	if err := os.WriteFile(filepath.Join(clone, "factory.yaml"), []byte("tooling:\n  factory:\n    version: 0.9.0\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	sha := strings.Repeat("a", 40)
	for _, c := range []struct {
		name, version, commit string
		args                  []string
		code                  int
		out, err              string
	}{
		{name: "commit prints the stamp, whatever the pin", version: "0.8.0", commit: sha, args: []string{"commit"}, out: sha + "\n"},
		{name: "run refuses an unstamped binary", version: "0.9.0", args: []string{"run", "--phase", "1", "--dry-run", "o/r"}, code: 3, err: "make install in " + clone},
	} {
		t.Run(c.name, func(t *testing.T) {
			version, commit = c.version, c.commit
			var out, errb bytes.Buffer
			code := run(context.Background(), c.args, mapEnv{"FACTORY_CLONE": clone}, nil, &out, &errb)
			if code != c.code || out.String() != c.out || !strings.Contains(errb.String(), c.err) {
				t.Errorf("exit %d, stdout %q, stderr %q", code, out.String(), errb.String())
			}
		})
	}
}
