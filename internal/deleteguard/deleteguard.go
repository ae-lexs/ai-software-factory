// Package deleteguard is `factory hook delete-guard` (factory#163, H-1 of
// #158): the deletion guard's entry, a Claude Code PreToolUse hook (#46).
// hooks/claude-delete-guard is the ADR-001 D2 wrapper that runs it and maps
// any exit but 0 and 2 to 2 (A1).
//
// Go reads the payload (internal/hookinput: the shared pre-parse check, then
// encoding/json) and the local config (internal/config, no eval), and runs the
// command analysis, still shell in H-1 (hooks/lib/delete-guard-analysis.sh),
// with the decoded values: the command on stdin, the rest in FACTORY_GUARD_*
// variables. The shell reads no JSON and no config (#158 D10). H-2 moves the
// analysis to Go.
package deleteguard

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/hookinput"
)

// Help is `factory hook delete-guard --help`.
const Help = `factory hook delete-guard (hooks/claude-delete-guard): the deletion guard, a
Claude Code PreToolUse hook. It denies a Bash command that deletes anything
outside the allowed roots, and git --no-verify (standards/hooks-and-checks.md).

Input: the PreToolUse payload on stdin (tool_name, tool_input.command, cwd,
session_id). The bytes go through the pre-parse check first (invalid UTF-8, and
a control character other than tab or newline, are refused), then are decoded
as one JSON object. A tool other than Bash is allowed untouched. For Bash, the
command analysis (hooks/lib/delete-guard-analysis.sh, in the clone named by
FACTORY_CLONE) runs with the decoded values; the roots come from the local
config, read as data.

Exit 0 allows; exit 2 denies, the reason on stderr, which Claude sees. Each bad
input has its own reason: "cannot read hook input", "empty hook input",
"hook input fails the pre-parse check", "hook input is not JSON",
"no tool_name in hook input", a NUL in a value, "hook input is refused" for
nesting of 256 levels or more or a lone surrogate escape (jq's limits). Any
exit of the analysis but 0 and 2 is a deny. The wrapper maps any exit of this
binary but 0, and 2 with a "delete-guard: denied: " line, to 2 with "run make
install": a missing binary, one stamped with another pin (3), and one older
than this subcommand (0.1.0 prints usage and exits 2, never reading the pin)
(factory#163, A1).
`

// Analysis is the shell analysis, relative to the factory clone.
const Analysis = "hooks/lib/delete-guard-analysis.sh"

func deny(stderr io.Writer, format string, a ...any) int {
	fmt.Fprintf(stderr, "delete-guard: denied: %s\n", fmt.Sprintf(format, a...))
	return 2
}

// Run is the hook: stdin is the payload, env the process environment. The
// analysis's own environment is this process's plus the FACTORY_GUARD_*
// values, which Run always sets, so none comes from the caller.
func Run(ctx context.Context, stdin io.Reader, env config.Env, stderr io.Writer) int {
	o, err := hookinput.Read(stdin)
	if err != nil {
		return refusal(stderr, err)
	}
	tool, _, err := o.String("tool_name")
	if err != nil {
		return refusal(stderr, err)
	}
	// The shell read tool_name through $(jq -r …), which drops NUL bytes: a
	// NUL in the name is refused, never compared (the #163 fuzz found
	// {"tool_name":"\u0000"} allowed by Go and denied by the shell).
	if strings.ContainsRune(tool, 0) {
		return deny(stderr, "hook input's tool_name holds a NUL byte")
	}
	// $( ) also dropped trailing newlines: "Bash\n" was Bash to the shell, and
	// "\n" no name at all (the #163 fuzz, run 3).
	tool = strings.TrimRight(tool, "\n")
	if tool == "" {
		return deny(stderr, "no tool_name in hook input")
	}
	if tool != "Bash" {
		return 0
	}
	in, _, err := o.Object("tool_input")
	if err != nil {
		return refusal(stderr, err)
	}
	cmd, _, err := in.String("command")
	if err != nil {
		return refusal(stderr, err)
	}
	cwd, _, err := o.String("cwd")
	if err != nil {
		return refusal(stderr, err)
	}
	sid, _, err := o.String("session_id")
	if err != nil {
		return refusal(stderr, err)
	}
	for _, v := range [][2]string{{"tool_input.command", cmd}, {"cwd", cwd}, {"session_id", sid}} {
		if strings.ContainsRune(v[1], 0) {
			return deny(stderr, "hook input's %s holds a NUL byte, which the shell can't hold; run the command without it", v[0])
		}
	}
	// As $(jq -r …) gave them to the shell: trailing newlines dropped.
	cwd, sid = strings.TrimRight(cwd, "\n"), strings.TrimRight(sid, "\n")
	clone := env.Getenv("FACTORY_CLONE")
	if clone == "" {
		return deny(stderr, "FACTORY_CLONE isn't set, so the guard's analysis can't be found; run the hook through hooks/claude-delete-guard (make install)")
	}
	script := strings.TrimSuffix(clone, "/") + "/" + Analysis
	if fi, serr := os.Stat(script); serr != nil || !fi.Mode().IsRegular() {
		return deny(stderr, "the guard's analysis %s can't be read; run make install in the factory clone", script)
	}
	c := exec.CommandContext(ctx, "bash", script) //nolint:gosec // the clone's own analysis file
	c.Stdin = strings.NewReader(cmd)
	c.Stdout = io.Discard
	c.Stderr = stderr
	c.Env = append(os.Environ(), guardEnv(env, cwd, sid)...)
	err = c.Run()
	if err == nil {
		return 0
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) && ee.ExitCode() == 2 {
		return 2
	}
	if errors.As(err, &ee) {
		return deny(stderr, "the guard's analysis failed (exit %d)", ee.ExitCode())
	}
	return deny(stderr, "the guard's analysis can't run (%v)", err)
}

// refusal is the deny for a refused input, one message per kind (#158 D2).
func refusal(stderr io.Writer, err error) int {
	var he *hookinput.Error
	if !errors.As(err, &he) {
		return deny(stderr, "cannot read hook input (%v)", err)
	}
	switch he.Kind {
	case hookinput.Unreadable:
		return deny(stderr, "cannot read hook input (%v)", err)
	case hookinput.Empty:
		return deny(stderr, "empty hook input")
	case hookinput.PreParse:
		return deny(stderr, "hook input fails the pre-parse check: %v", err)
	case hookinput.TooDeep, hookinput.LoneSurrogate:
		return deny(stderr, "hook input is refused: %v", err)
	default:
		return deny(stderr, "hook input is not JSON of the expected shape (%v)", err)
	}
}

// guardEnv is what the analysis reads: the payload's cwd and session id, and
// the config values the roots come from, or FACTORY_GUARD_CONFIG_DENY when
// the config can't give them. The config is read here even when the command
// deletes nothing; the analysis uses the values only when it needs roots, so
// an unreadable config denies only a delete, as before.
func guardEnv(env config.Env, cwd, sid string) []string {
	out := []string{"FACTORY_GUARD_CWD=" + cwd, "FACTORY_GUARD_SESSION_ID=" + sid}
	vals := map[string]string{}
	keys := []string{"PROMPTS", "REPORTS", "NOTES_REPO", "SCRATCH_ROOT", "PROJECTS_ROOT", "ROOTS", "CLONES", "DELETE_ROOTS"}
	denyMsg := roots(env, vals)
	for _, k := range keys {
		out = append(out, "FACTORY_GUARD_"+k+"="+vals[k])
	}
	return append(out, "FACTORY_GUARD_CONFIG_DENY="+denyMsg)
}

// roots fills vals from the config and returns "" or the deny reason, in the
// order and with the reasons the shell gave (env, roots, clones, delete-roots).
func roots(env config.Env, vals map[string]string) string {
	c, err := config.Load(config.Path(env), env)
	if err != nil {
		return "no readable local factory config, so no delete can be allowed (" + strings.TrimPrefix(err.Error(), "factory-config: ") + ")"
	}
	if !c.ReposSet {
		return "the local factory config's work roots can't be read, so no delete can be allowed (no FACTORY_REPOS line in " + c.Path + ")"
	}
	drs, err := config.DeleteRoots(c.Values["FACTORY_DELETE_ROOTS"], env.Getenv("HOME"), c.Path)
	if err != nil {
		return strings.TrimPrefix(err.Error(), "factory-config: ")
	}
	var rts, cls []string
	for _, r := range c.Repos {
		rts = append(rts, r.Root)
		cls = append(cls, r.Clone)
	}
	vals["PROMPTS"] = c.Values["FACTORY_PROMPTS"]
	vals["REPORTS"] = c.Values["FACTORY_REPORTS"]
	vals["NOTES_REPO"] = c.Values["FACTORY_NOTES_REPO"]
	vals["SCRATCH_ROOT"] = c.Values["FACTORY_SCRATCH_ROOT"]
	vals["PROJECTS_ROOT"] = c.Values["FACTORY_PROJECTS_ROOT"]
	vals["ROOTS"] = strings.Join(rts, "\n")
	vals["CLONES"] = strings.Join(cls, "\n")
	vals["DELETE_ROOTS"] = strings.Join(drs, "\n")
	return ""
}
