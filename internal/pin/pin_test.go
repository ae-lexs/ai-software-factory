package pin

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func write(t *testing.T, body string) string {
	t.Helper()
	d := t.TempDir()
	if err := os.WriteFile(filepath.Join(d, "factory.yaml"), []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestRead(t *testing.T) {
	cases := []struct {
		name, body, want string
		err              error
		msg              string
	}{
		{name: "the pin", body: "stages: {}\ntooling:\n  factory:\n    version: 0.1.0\n", want: "0.1.0"},
		{name: "other keys are ignored", body: "repos:\n  a/b:\n    merge: direct-push\ntooling:\n  factory:\n    version: 10.20.30\n", want: "10.20.30"},
		{name: "no tooling key", body: "stages: {}\n", err: ErrUnreadable, msg: `version is ""`},
		{name: "an empty version", body: "tooling:\n  factory:\n    version: \"\"\n", err: ErrUnreadable, msg: `version is ""`},
		{name: "a version with a prefix", body: "tooling:\n  factory:\n    version: v0.1.0\n", err: ErrUnreadable, msg: "MAJOR.MINOR.PATCH"},
		{name: "a version with a newline", body: "tooling:\n  factory:\n    version: \"0.1.0\\n\"\n", err: ErrUnreadable, msg: "MAJOR.MINOR.PATCH"},
		{name: "a repeated key", body: "tooling:\n  factory:\n    version: 0.1.0\n    version: 0.2.0\n", err: ErrUnreadable, msg: "already defined"},
		{name: "not YAML", body: "tooling: [\n", err: ErrUnreadable},
		{name: "the wrong shape", body: "tooling:\n  factory: 0.1.0\n", err: ErrUnreadable},
		{name: "an empty file", body: "", err: ErrUnreadable},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Read(context.Background(), filepath.Join(write(t, c.body), "factory.yaml"))
			if c.err == nil {
				if err != nil || got != c.want {
					t.Fatalf("got %q, %v; want %q", got, err, c.want)
				}
				return
			}
			if !errors.Is(err, c.err) {
				t.Fatalf("got %q, %v; want %v", got, err, c.err)
			}
			if c.msg != "" && !strings.Contains(err.Error(), c.msg) {
				t.Fatalf("error %q lacks %q", err, c.msg)
			}
		})
	}
}

func TestReadMissingFile(t *testing.T) {
	_, err := Read(context.Background(), filepath.Join(t.TempDir(), "factory.yaml"))
	if !errors.Is(err, ErrUnreadable) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("got %v; want ErrUnreadable wrapping ErrNotExist", err)
	}
}

func TestCheck(t *testing.T) {
	d := write(t, "tooling:\n  factory:\n    version: 0.2.0\n")
	if err := Check(context.Background(), d, "0.2.0"); err != nil {
		t.Fatalf("match: %v", err)
	}
	err := Check(context.Background(), d, "0.1.0")
	if !errors.Is(err, ErrMismatch) {
		t.Fatalf("mismatch: got %v", err)
	}
	for _, s := range []string{"0.2.0", "0.1.0"} {
		if !strings.Contains(err.Error(), s) {
			t.Fatalf("mismatch error %q doesn't name %s", err, s)
		}
	}
	err = Check(context.Background(), t.TempDir(), "0.1.0")
	if !errors.Is(err, ErrUnreadable) || !strings.Contains(err.Error(), "0.1.0") {
		t.Fatalf("unreadable: got %v; want ErrUnreadable naming the binary's version", err)
	}
}

func TestReadCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Read(ctx, "unused"); !errors.Is(err, context.Canceled) {
		t.Fatalf("got %v; want context.Canceled", err)
	}
}
