package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// The skill-eval wall also hides factory run's folders: a kept clone of the
// factory in one holds the labels (#290).
func TestRunFolders(t *testing.T) {
	d := t.TempDir()
	for _, n := range []string{"run-1", "render-1", "other"} {
		if err := os.Mkdir(filepath.Join(d, n), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	cfg := filepath.Join(d, "config")
	if err := os.WriteFile(cfg, []byte("FACTORY_SCRATCH_ROOT="+d+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := runFolders(mapEnv{"FACTORY_CONFIG": cfg})
	if want := []string{filepath.Join(d, "render-1"), filepath.Join(d, "run-1")}; err != nil || !slices.Equal(got, want) {
		t.Errorf("got %q, %v; want %q", got, err, want)
	}
	if got, err = runFolders(mapEnv{"FACTORY_CONFIG": filepath.Join(d, "none")}); err != nil || len(got) != 0 {
		t.Errorf("no config: got %q, %v", got, err)
	}
	if err = os.WriteFile(cfg, []byte("FACTORY_SCRATCH_ROOT=/a\nFACTORY_SCRATCH_ROOT=/b\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err = runFolders(mapEnv{"FACTORY_CONFIG": cfg}); err == nil {
		t.Error("a refused config passed")
	}
}
