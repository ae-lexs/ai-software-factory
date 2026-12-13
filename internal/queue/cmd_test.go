package queue

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type mapEnv map[string]string

func (m mapEnv) Getenv(k string) string { return m[k] }

// cliFixture: a config naming acme/factory with a work root holding #30.
func cliFixture(t *testing.T) (mapEnv, string) {
	t.Helper()
	d := t.TempDir()
	root := filepath.Join(d, "work")
	writeManifest(t, root, 30, "stage: execute\nowner: null\n")
	cfg := filepath.Join(d, "config")
	body := fmt.Sprintf("FACTORY_REPOS=(%q)\n", "acme/factory|"+root+"|"+d)
	if err := os.WriteFile(cfg, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return mapEnv{"FACTORY_CONFIG": cfg, "HOME": d}, root
}

func TestRunPhase(t *testing.T) {
	env, _ := cliFixture(t)
	tr := &stubTracker{fields: "30\t2\t30\t0\tOPEN\n16\t2\t31\t3\tOPEN\n61\t2\t\t0\tOPEN\n"}
	var out, errb bytes.Buffer
	if code := Run([]string{"--phase", "2", "acme/factory"}, Opts{Env: env, Tracker: tr}, &out, &errb); code != OK {
		t.Fatalf("exit %d: %s", code, errb.String())
	}
	want := "queue\n  #30 execute order=30\nskipped\n  #16 a parent (3 sub-issues); only leaf items run\nnot run\n  #61 no manifest (not started)\n"
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

// Each refusal of the CLI, with its exit code (fail-closed rows, DoD 5).
func TestRunRefusals(t *testing.T) {
	env, _ := cliFixture(t)
	cases := []struct {
		name string
		args []string
		env  mapEnv
		tr   *stubTracker
		code int
		frag string
	}{
		{"no args", nil, env, &stubTracker{}, Usage, "factory queue"},
		{"phase missing repo", []string{"--phase", "2"}, env, &stubTracker{}, Usage, "factory queue"},
		{"bad repo", []string{"--phase", "2", "acme"}, env, &stubTracker{}, Usage, "not OWNER/REPO"},
		{"empty phase", []string{"--phase", "", "acme/factory"}, env, &stubTracker{}, Usage, "not a phase name"},
		{"unknown flag", []string{"--all", "acme/factory"}, env, &stubTracker{}, Usage, "factory queue"},
		{"no config", []string{"--phase", "2", "acme/factory"}, mapEnv{"FACTORY_CONFIG": "/nonexistent/config"}, &stubTracker{}, Refused, "local config"},
		{"repo not configured", []string{"--phase", "2", "acme/other"}, env, &stubTracker{}, Refused, "FACTORY_REPOS"},
		{"queue-fields refused", []string{"--phase", "2", "acme/factory"}, env, &stubTracker{fieldsErr: errors.New("tracker-gh.sh queue-fields exit 2")}, Refused, "Project can't be read"},
		{"queue-fields deferred", []string{"--phase", "2", "acme/factory"}, env, &stubTracker{fieldsErr: fmt.Errorf("%w: x", ErrDeferred)}, Deferred, "deferred"},
		{"queue-fields malformed", []string{"--phase", "2", "acme/factory"}, env, &stubTracker{fields: "30\t2\n"}, Refused, "want 5"},
		{"leaf bad ref", []string{"--leaf", "acme/factory"}, env, &stubTracker{}, Usage, "OWNER/REPO#N"},
		{"leaf of a parent", []string{"--leaf", "acme/factory#16"}, env, &stubTracker{subs: map[int][]string{16: {"acme/factory#104"}}}, Refused, "run one of its children: #104"},
		{"leaf read refused", []string{"--leaf", "acme/factory#16"}, env, &stubTracker{subsErr: errors.New("exit 2")}, Refused, "can't tell"},
		{"leaf read deferred", []string{"--leaf", "acme/factory#16"}, env, &stubTracker{subsErr: fmt.Errorf("%w: x", ErrDeferred)}, Deferred, "deferred"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			var out, errb bytes.Buffer
			code := Run(c.args, Opts{Env: c.env, Tracker: c.tr}, &out, &errb)
			if code != c.code || !strings.Contains(errb.String(), c.frag) {
				t.Errorf("exit %d (want %d), stderr %q (want %q)", code, c.code, errb.String(), c.frag)
			}
			if code != OK && out.Len() != 0 {
				t.Errorf("a refusal printed to stdout: %q", out.String())
			}
		})
	}
	t.Run("work root missing", func(t *testing.T) {
		env2, root := cliFixture(t)
		if err := os.RemoveAll(root); err != nil {
			t.Fatal(err)
		}
		var out, errb bytes.Buffer
		if code := Run([]string{"--phase", "2", "acme/factory"}, Opts{Env: env2, Tracker: &stubTracker{fields: "30\t2\t30\t0\tOPEN\n"}}, &out, &errb); code != Refused {
			t.Errorf("exit %d, want %d: %s", code, Refused, errb.String())
		}
	})
	t.Run("a leaf", func(t *testing.T) {
		var out, errb bytes.Buffer
		if code := Run([]string{"--leaf", "acme/factory#141"}, Opts{Env: env, Tracker: &stubTracker{}}, &out, &errb); code != OK {
			t.Errorf("exit %d: %s", code, errb.String())
		}
	})
}
