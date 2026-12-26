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
	version, commit = "0.8.0", strings.Repeat("a", 40)
	var out, errb bytes.Buffer
	if code := run(context.Background(), []string{"commit"}, mapEnv{"FACTORY_CLONE": clone}, nil, &out, &errb); code != 0 || out.String() != commit+"\n" {
		t.Errorf("commit: exit %d, stdout %q, stderr %q", code, out.String(), errb.String())
	}
	version, commit = "0.9.0", ""
	out.Reset()
	errb.Reset()
	code := run(context.Background(), []string{"run", "--phase", "1", "--dry-run", "o/r"}, mapEnv{"FACTORY_CLONE": clone}, nil, &out, &errb)
	if code != 3 || !strings.Contains(errb.String(), "make install in "+clone) {
		t.Errorf("run with an unstamped binary: exit %d, stderr %q", code, errb.String())
	}
}
