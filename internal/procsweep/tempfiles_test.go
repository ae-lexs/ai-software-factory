package procsweep

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// bashLine is the command line Claude Code 2.1.353 gives the shell prefix for
// a sandboxed Bash call, captured live (factory#146, planned PR 1): its set-up,
// the command as one quoted word, and the write of the folder it ended in.
// stdin is " < /dev/null", or "" when the command has its own redirect.
func bashLine(denied, word, stdin string) string {
	return "source /dev/null 2>/dev/null || true && export TMPDIR=" + denied +
		` && export X="${X:+${X} }'y'" && { \builtin shopt -u extglob || \builtin setopt NO_EQUALS; } >/dev/null 2>&1 || true && eval ` +
		word + stdin + " && pwd -P >| " + denied + "/cwd-1a2b"
}

const devNull = " < /dev/null"

func word(s string) string { return "'" + strings.ReplaceAll(s, "'", `'"'"'`) + "'" }

// bashCall runs the prefix as a sandboxed Bash call: TMPDIR and TMPPREFIX name
// the denied folder. Here that folder doesn't exist, so every write to it
// fails, for root too. As in Claude Code, the call leads a session of its own
// (in a container the test's own session can be 1, which the prefix refuses).
// It returns the exit code and the output.
func bashCall(t *testing.T, cmd, denied string, flags ...string) (int, string) {
	t.Helper()
	return bashCallIn(t, "/bin/sh", cmd, denied, flags...)
}

// bashCallIn is bashCall with another shell as $SHELL.
func bashCallIn(t *testing.T, shell, cmd, denied string, flags ...string) (int, string) {
	t.Helper()
	args := append(append([]string{"shell-prefix", "--record", t.TempDir()}, flags...), cmd)
	c := exec.CommandContext(context.Background(), self(t), args...) //nolint:gosec // G204: the test binary as the prefix
	c.Env = append(os.Environ(), "SHELL="+shell, "TMPDIR="+denied, "TMPPREFIX="+denied+"/zsh")
	c.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	out, err := c.CombinedOutput()
	var ee *exec.ExitError
	if err != nil && !errors.As(err, &ee) {
		t.Fatal(err)
	}
	return c.ProcessState.ExitCode(), string(out)
}

// The invariant: a command's exit code is its own, whatever happens to the
// shell's temp files.
func TestExitCodeIsTheCommands(t *testing.T) {
	denied := filepath.Join(t.TempDir(), "denied")
	for _, c := range []struct {
		name, word, stdin string
		code              int
		out               string
	}{
		{"true", "true", devNull, 0, ""},
		{"false", "false", devNull, 1, ""},
		{"another code", word("exit 3"), devNull, 3, ""},
		{"a temp file under TMPDIR", word(`echo x > "$TMPDIR/f" && cat "$TMPDIR/f"`), devNull, 0, "x\n"},
		{"its own redirect", word("cat < /dev/null"), "", 0, ""},
		{"a here-document", word("cat <<'E'\nit's here\nE"), "", 0, "it's here\n"},
		{"text that looks like the wrapper's", word("echo export TMPDIR=" + denied + " '&& pwd -P >| " + denied + "/cwd-zz'"), devNull, 0,
			"export TMPDIR=" + denied + " && pwd -P >| " + denied + "/cwd-zz\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			tmp := t.TempDir()
			code, out := bashCall(t, bashLine(denied, c.word, c.stdin), denied, "--tmp", tmp, "--denied", denied)
			if code != c.code || out != c.out {
				t.Errorf("exit %d, output %q; want %d, %q", code, out, c.code, c.out)
			}
		})
	}
	// The temp folder itself failing doesn't change the code either.
	t.Run("the temp folder can't take the file", func(t *testing.T) {
		tmp := t.TempDir()
		if err := os.Mkdir(filepath.Join(tmp, "cwd-1a2b"), 0o700); err != nil {
			t.Fatal(err)
		}
		if code, out := bashCall(t, bashLine(denied, "true", devNull), denied, "--tmp", tmp, "--denied", denied); code != 0 {
			t.Errorf("exit %d, output %q; want 0", code, out)
		}
	})
	// Both macOS spellings of a folder under /tmp are the denied folder.
	t.Run("the /private spelling", func(t *testing.T) {
		const d = "/tmp/factory-no-such-folder-146"
		if code, out := bashCall(t, bashLine("/private"+d, "true", devNull), "/private"+d, "--tmp", t.TempDir(), "--denied", d); code != 0 || out != "" {
			t.Errorf("exit %d, output %q; want 0", code, out)
		}
	})
}

// A hook's command, whose TMPDIR is not the denied folder, is left alone.
func TestOtherCommandsUnchanged(t *testing.T) {
	denied, own := filepath.Join(t.TempDir(), "denied"), t.TempDir()
	code, out := bashCall(t, "echo $TMPDIR "+denied, own, "--tmp", t.TempDir(), "--denied", denied)
	if code != 0 || out != own+" "+denied+"\n" {
		t.Errorf("exit %d, output %q", code, out)
	}
}

// A wrapper of another shape that still names the denied folder could give a
// false code, so the command is not run (K1): exit 2, saying so.
func TestUnknownWrapperRefused(t *testing.T) {
	denied := filepath.Join(t.TempDir(), "denied")
	ran := filepath.Join(t.TempDir(), "ran")
	for _, c := range []struct{ name, cmd string }{
		{"another tail", "eval 'touch " + ran + "' < /dev/null; pwd > " + denied + "/cwd-1a2b"},
		{"a quoted tail", "true && eval 'touch " + ran + "' < /dev/null && pwd -P >| '" + denied + "/cwd-1a2b'"},
		{"another file name", "true && eval 'touch " + ran + "' < /dev/null && pwd -P >| " + denied + "/folder"},
		{"another set-up", "export TMP=" + denied + " && eval 'touch " + ran + "' < /dev/null && pwd -P >| " + denied + "/cwd-1a2b"},
		// Review 1 F1, shapes c to g: each of these was run.
		{"another redirect of the command", "true && eval 'touch " + ran + "' > " + denied + "/out && pwd -P >| " + denied + "/cwd-1a2b"},
		{"another step after the command", "true && eval 'touch " + ran + "' < /dev/null && env > " + denied + "/env && pwd -P >| " + denied + "/cwd-1a2b"},
		{"another tail, then a newline", "true && eval 'touch " + ran + "' < /dev/null && pwd > " + denied + "/cwd-1a2b\n"},
		{"a semicolon before eval", "true; eval 'touch " + ran + "; echo export TMPDIR=" + denied + " x' < /dev/null && pwd -P >| " + denied + "/cwd-1a2b"},
		{"eval only in the command's text", "true; eval 'touch " + ran + "; echo export TMPDIR=" + denied + " && eval x' < /dev/null && pwd -P >| " + denied + "/cwd-1a2b"},
		{"two words after eval", "true && eval 'touch' " + ran + " < /dev/null && pwd -P >| " + denied + "/cwd-1a2b"},
	} {
		t.Run(c.name, func(t *testing.T) {
			code, out := bashCall(t, c.cmd, denied, "--tmp", t.TempDir(), "--denied", denied)
			if code != 2 || !strings.Contains(out, "shell-prefix: refused") || !strings.Contains(out, denied) {
				t.Errorf("exit %d, output %q; want a refusal naming %s", code, out, denied)
			}
			if _, err := os.Stat(ran); err == nil {
				t.Error("the command ran")
			}
		})
	}
}

// Review 1 F1, shapes a and b: the wrapper counts whatever TMPDIR is in the
// environment, since it exports its own and names the folder itself.
func TestWrapperReadWhateverTMPDIR(t *testing.T) {
	denied, own := filepath.Join(t.TempDir(), "denied"), t.TempDir()
	for _, c := range []struct {
		name, cmd string
		code      int
	}{
		{"it exports the denied folder", bashLine(denied, word(`echo x > "$TMPDIR/f"`), devNull), 0},
		{"only the last write names it", "true && eval true < /dev/null && pwd -P >| " + denied + "/cwd-1a2b", 0},
		{"the command fails", "true && eval false < /dev/null && pwd -P >| " + denied + "/cwd-1a2b", 1},
		{"another tail", "true && eval true < /dev/null && pwd > " + denied + "/cwd-1a2b", 2},
	} {
		t.Run(c.name, func(t *testing.T) {
			if code, out := bashCall(t, c.cmd, own, "--tmp", t.TempDir(), "--denied", denied); code != c.code {
				t.Errorf("exit %d, output %q; want %d", code, out, c.code)
			}
		})
	}
}

// The last write is moved only from the denied folder: any other is left as
// it is (review 1 F4 b).
func TestLastWriteElsewhereUnchanged(t *testing.T) {
	denied, other, tmp := filepath.Join(t.TempDir(), "denied"), t.TempDir(), t.TempDir()
	if code, out := bashCall(t, "true && eval true < /dev/null && pwd -P >| "+other+"/cwd-1a2b", other, "--tmp", tmp, "--denied", denied); code != 0 {
		t.Fatalf("exit %d, output %q", code, out)
	}
	if _, err := os.Stat(filepath.Join(other, "cwd-1a2b")); err != nil {
		t.Errorf("the last write was moved: %v", err)
	}
}

// Review 1 F4 a and c: a temp folder whose path the shell would split, in
// each shell a child may have. zsh is the live one; CI's Linux has none.
func TestTempFolderPathQuoted(t *testing.T) {
	denied := filepath.Join(t.TempDir(), "denied")
	tmp := filepath.Join(t.TempDir(), "it's a folder")
	if err := os.Mkdir(tmp, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, sh := range []string{"/bin/sh", "/bin/bash", "/bin/zsh"} {
		t.Run(filepath.Base(sh), func(t *testing.T) {
			if _, err := os.Stat(sh); err != nil {
				t.Skipf("no %s here", sh)
			}
			for w, want := range map[string]int{`echo x > "$TMPDIR/f"`: 0, "cat <<'E'\nit's\nE": 0, "exit 3": 3, "false": 1} {
				if code, out := bashCallIn(t, sh, bashLine(denied, word(w), devNull), denied, "--tmp", tmp, "--denied", denied); code != want {
					t.Errorf("%q: exit %d, output %q; want %d", w, code, out, want)
				}
			}
			if _, err := os.Stat(filepath.Join(tmp, "cwd-1a2b")); err != nil {
				t.Errorf("the last write is not in the temp folder: %v", err)
			}
		})
	}
}

// Review 1 F3: the folder is the child's own TMPDIR, so the child may delete
// it. Commands and hooks still run, with their own exit codes.
func TestTempFolderGone(t *testing.T) {
	denied, gone := filepath.Join(t.TempDir(), "denied"), filepath.Join(t.TempDir(), "gone")
	if code, out := bashCall(t, bashLine(denied, "true", devNull), denied, "--tmp", gone, "--denied", denied); code != 0 {
		t.Errorf("a command: exit %d, output %q; want 0", code, out)
	}
	if code, out := bashCall(t, "exit 2", t.TempDir(), "--tmp", gone, "--denied", denied); code != 2 || out != "" {
		t.Errorf("a hook: exit %d, output %q; want its own 2", code, out)
	}
}

func TestTempFlagsRefused(t *testing.T) {
	ok := t.TempDir()
	for _, flags := range [][]string{
		{"--tmp", ok}, {"--denied", "/x"}, {"--tmp", "rel", "--denied", "/x"}, {"--tmp", ok, "--denied", "rel"},
		{"--tmp", ok, "--denied", "/"}, {"--denied", "/x", "--tmp", ok},
	} {
		if code, out := bashCall(t, "true", ok, flags...); code != 2 || !strings.Contains(out, "shell-prefix: refused") {
			t.Errorf("%q: exit %d, output %q; want a refusal", flags, code, out)
		}
	}
}
