// Package sessiontmp is `factory hook session-tmpdir` (factory#163, H-1 of
// #158): the Claude Code SessionStart hook that points TMPDIR at the
// session's own scratch directory (#51), formerly the whole of
// hooks/claude-session-tmpdir. hooks/claude-session-tmpdir is now the ADR-001
// D2 wrapper that runs it and maps any exit but 0 and 1 to 1.
//
// It keeps the shell hook's output, one line `export TMPDIR=<dir>` (the dir
// quoted as bash's printf %q quotes it) appended to CLAUDE_ENV_FILE, once, and
// adds `export TMPPREFIX=<dir>/zsh`, where zsh writes its here-documents (#290),
// where <dir> is <session>/scratchpad/tmp and <session> is the existing
// FACTORY_SCRATCH_ROOT/*/<session_id>/, else FACTORY_SCRATCH_ROOT/<cwd with
// every byte outside [A-Za-z0-9-] as ->/<session_id>/. The folder is created.
//
// Exit codes (#158 D1): see Help.
package sessiontmp

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/hookinput"
)

// Help is `factory hook session-tmpdir --help`.
const Help = `factory hook session-tmpdir (hooks/claude-session-tmpdir): the Claude Code
SessionStart hook that points TMPDIR at the session's own scratch directory.

Input: the SessionStart payload on stdin (session_id, cwd, source). The bytes go
through the pre-parse check first (invalid UTF-8, and a control character other
than tab or newline, are refused), then are decoded as one JSON object.
Output: the lines "export TMPDIR=<dir>" and "export TMPPREFIX=<dir>/zsh" (where
zsh writes here-documents), each appended once to CLAUDE_ENV_FILE, where <dir> is <session>/scratchpad/tmp and <session> is FACTORY_SCRATCH_ROOT/*/<id>/
if it exists, else FACTORY_SCRATCH_ROOT/<cwd, every byte outside [A-Za-z0-9-]
as ->/<id>/. The folder is created.

Exit 0: written, or not set up here (no CLAUDE_ENV_FILE, no local config, no
scratch root, no cwd and no existing session folder, a folder it can't create).
Exit 1 (Claude Code reports it; the session still starts): stdin can't be read,
is empty, fails the pre-parse check, nests 256 levels or more, holds a lone
surrogate escape, isn't one JSON object of the expected shape, or has no plain
session id; the config is present but refused; the env
file can't be read or written. The wrapper maps any other exit to 1 with "run make
install": a missing binary, one stamped with another pin (3), and one older
than this subcommand (0.1.0: usage, exit 2) (factory#163, A1).
`

const name = "claude-session-tmpdir"

var plain = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)

// Run is the hook: stdin is the payload, env the process environment.
func Run(stdin io.Reader, env config.Env, stderr io.Writer) int {
	msg := func(code int, format string, a ...any) int {
		fmt.Fprintf(stderr, "%s: %s; TMPDIR not changed\n", name, fmt.Sprintf(format, a...))
		return code
	}
	o, err := hookinput.Read(stdin)
	if err == nil {
		_, _, err = o.String("session_id")
	}
	if err == nil {
		_, _, err = o.String("cwd")
	}
	if err != nil {
		var he *hookinput.Error
		if !errors.As(err, &he) {
			return msg(1, "can't read the payload on stdin (%v)", err)
		}
		switch he.Kind {
		case hookinput.Unreadable:
			return msg(1, "can't read the payload on stdin (%v)", err)
		case hookinput.Empty:
			return msg(1, "the payload is empty")
		case hookinput.PreParse:
			return msg(1, "the payload fails the pre-parse check: %v", err)
		case hookinput.TooDeep, hookinput.LoneSurrogate:
			return msg(1, "the payload is refused: %v", err)
		default:
			return msg(1, "the payload isn't JSON of the expected shape (%v)", err)
		}
	}
	sid, _, _ := o.String("session_id")
	cwd, _, _ := o.String("cwd")
	if strings.ContainsRune(sid, 0) || strings.ContainsRune(cwd, 0) {
		return msg(1, "the payload's session id or cwd holds a NUL byte")
	}
	// As $(jq -r …) gave it to the shell: trailing newlines dropped.
	cwd = strings.TrimRight(cwd, "\n")
	if !plain.MatchString(sid) {
		return msg(1, "the payload's session id isn't a plain name")
	}
	envFile := env.Getenv("CLAUDE_ENV_FILE")
	if envFile == "" {
		return msg(0, "CLAUDE_ENV_FILE isn't set")
	}
	c, err := config.Load(config.Path(env), env)
	if err != nil {
		var ce *config.Error
		if errors.As(err, &ce) && ce.Code == config.Usage {
			return msg(0, "no local factory config")
		}
		return msg(1, "REFUSED. The local config can't be read: %v", err)
	}
	root := c.Values["FACTORY_SCRATCH_ROOT"]
	if root == "" || !isDir(root) {
		return msg(0, "FACTORY_SCRATCH_ROOT isn't set or isn't a folder")
	}
	root = strings.TrimSuffix(root, "/")
	session := existing(root, sid)
	if session == "" {
		if cwd == "" {
			return msg(0, "no cwd in the payload and no existing session folder")
		}
		session = root + "/" + slug(cwd) + "/" + sid
	}
	dir := session + "/scratchpad/tmp"
	if err = os.MkdirAll(dir, 0o755); err != nil {
		return msg(0, "can't create %s", dir)
	}
	for _, line := range []string{"export TMPDIR=" + config.Quote(dir), "export TMPPREFIX=" + config.Quote(dir+"/zsh")} {
		has, err := hasLine(envFile, line)
		if err != nil {
			return msg(1, "can't read CLAUDE_ENV_FILE %s (%v)", envFile, err)
		}
		if has {
			continue
		}
		if err := appendLine(envFile, line); err != nil {
			return msg(1, "can't write CLAUDE_ENV_FILE %s (%v)", envFile, err)
		}
	}
	return 0
}

// existing is the first FACTORY_SCRATCH_ROOT/*/<sid> folder, in name order,
// as bash's glob finds it (dot folders skipped), or "".
func existing(root, sid string) string {
	es, err := os.ReadDir(root)
	if err != nil {
		return ""
	}
	for _, e := range es {
		if strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if d := root + "/" + e.Name() + "/" + sid; isDir(d) {
			return d
		}
	}
	return ""
}

// slug maps every byte outside [A-Za-z0-9-] to '-' (LC_ALL=C tr -c).
func slug(s string) string {
	b := []byte(s)
	for i, c := range b {
		if (c < 'A' || c > 'Z') && (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '-' {
			b[i] = '-'
		}
	}
	return string(b)
}

func isDir(p string) bool {
	fi, err := os.Stat(p)
	return err == nil && fi.IsDir()
}

// hasLine reports whether path holds line as a whole line (grep -x -F). A
// missing file holds nothing.
func hasLine(path, line string) (bool, error) {
	f, err := os.Open(path) //nolint:gosec // the env file Claude Code names
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer func() { _ = f.Close() }()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 16*1024*1024)
	for sc.Scan() {
		if sc.Text() == line {
			return true, nil
		}
	}
	return false, sc.Err()
}

func appendLine(path, line string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o644) //nolint:gosec // the env file Claude Code names
	if err != nil {
		return err
	}
	if _, err := io.WriteString(f, line+"\n"); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}
