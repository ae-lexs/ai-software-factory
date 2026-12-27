package runattempt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// factory#146, planned PR 1: in a sandboxed reviewer child a command's exit
// code is its own. The child runs each command as Claude Code 2.1.353 wraps a
// sandboxed Bash call: TMPDIR and TMPPREFIX set to its own temp folder, which
// the sandbox denies, and a last write there. The folder doesn't exist here,
// so each write fails, for root too.
func TestSandboxExitCodes(t *testing.T) {
	f, o := sandboxFx(t)
	denied := filepath.Join(f.dir, "claude-denied")
	o.ClaudeTemp = denied
	codes := filepath.Join(f.dir, "codes")
	call := func(name, cmd string) string {
		line := "source /dev/null 2>/dev/null || true && export TMPDIR=" + denied + " && eval " + quoted(cmd) + " < /dev/null && pwd -P >| " + denied + "/cwd-1a2b"
		return `TMPDIR=` + denied + ` TMPPREFIX=` + denied + `/zsh "$self" claude-bash "$log" "$settings" ` + quoted(line) + `; echo "` + name + ` $?" >> ` + codes + "\n"
	}
	f.stub(t, call("true", "true")+call("false", "false")+call("three", "exit 3")+call("tempfile", `echo x > "$TMPDIR/f"`)+
		call("where", `echo "$TMPDIR $TMPPREFIX" > `+filepath.Join(f.dir, "where"))+
		`printf '{"type":"result","subtype":"success","is_error":false,"session_id":"%s"}' "$sid"`)
	o.Claude = f.claude
	if code, errs := f.runOpts(t, o, append(f.args(), "--sandbox", "reviewer")...); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if got, want := readFile(t, codes), "true 0\nfalse 1\nthree 3\ntempfile 0\nwhere 0\n"; got != want {
		t.Errorf("exit codes\n%swant\n%s", got, want)
	}
	tmp := filepath.Join(f.out, "scratch", "tmp")
	if b, err := os.ReadFile(filepath.Join(f.dir, "where")); err != nil || string(b) != tmp+" "+tmp+"/zsh\n" { //nolint:gosec // G304: a test fixture path
		t.Errorf("the command's temp places: %q (%v), want %s", b, err, tmp)
	}
	// The fix is not a wider sandbox: the denied folder stays denied, and the
	// only write roots are the working folder and the attempt's scratch.
	var ov struct {
		Sandbox struct {
			Filesystem struct{ AllowWrite, DenyWrite []string }
		}
	}
	if err := json.Unmarshal([]byte(readFile(t, filepath.Join(f.out, "overlay.json"))), &ov); err != nil {
		t.Fatal(err)
	}
	fs := ov.Sandbox.Filesystem
	// Both macOS spellings of a folder are in the list, and the fixture is given
	// either one (TMPDIR under /private/tmp), so compare without /private (#146).
	plain := func(p string) string { return strings.TrimPrefix(p, "/private") }
	for _, p := range fs.AllowWrite {
		if plain(p) != plain(f.workdir) && plain(p) != plain(filepath.Join(f.out, "scratch")) {
			t.Errorf("allowWrite holds another root: %s", p)
		}
	}
	if len(fs.AllowWrite) == 0 || !slices.Contains(fs.DenyWrite, denied) {
		t.Errorf("allowWrite %q, denyWrite %q: want %s denied", fs.AllowWrite, fs.DenyWrite, denied)
	}
}

// Without --sandbox nothing is denied, and the prefix gets no temp flags.
func TestNoSandboxPrefixUnchanged(t *testing.T) {
	f := newFx(t)
	if code, _, errs := f.run(t); code != OK {
		t.Fatalf("exit %d: %s", code, errs)
	}
	if b := readFile(t, filepath.Join(f.out, "snapshot", "bin", "shell-prefix")); strings.Contains(b, "--tmp") || strings.Contains(b, "--denied") {
		t.Errorf("the prefix of an unsandboxed child names a temp folder:\n%s", b)
	}
}
