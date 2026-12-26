package run

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

// fresh is a binary that isn't stale, for the tests about something else.
func fresh() error { return nil }

// #263: the run refuses to start, dry run and render included, on a binary
// older than main's last Go change, and when nothing answers the question.
func TestRunRefusesAStaleBinary(t *testing.T) {
	why := "bin/factory is older: built from aaa, main's last Go change is bbb"
	for name, f := range map[string]func() error{why: func() error { return errors.New(why) }, "not checked": nil} {
		for _, a := range [][]string{
			{"--phase", "Fixture", "--minutes", "5", "o/r"},
			{"--phase", "Fixture", "--dry-run", "o/r"},
			{"--render", "7", "--manifest", "m", "--out", "o", "o/r"},
		} {
			var out, errb bytes.Buffer
			code := Main(a, CmdOpts{Clone: t.TempDir(), Env: env215{}, Fresh: f, NewEnv: func(e *Exec) Env { t.Error("the loop started"); return e }}, &out, &errb)
			if code != Refused || !strings.HasPrefix(errb.String(), "run: REFUSED ") || !strings.Contains(errb.String(), name) || out.Len() != 0 {
				t.Errorf("%v: exit %d, stdout %q, stderr %q; want %d and %q", a, code, out.String(), errb.String(), Refused, name)
			}
		}
	}
}
