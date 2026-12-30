// Package runattempt is `factory run-attempt` (factory#137, S1 of #82): it
// launches one attempt as one headless child, `claude -p`, in a fresh session
// whose id the coordinator picks (#82 D1, D2), from a clone level with
// origin/main and a read-only snapshot of it (D4), under an overlay with an
// explicit tool allowlist where prompts are denied, never answered (D10).
//
// The order is fixed: every input is checked before the clone, the clone
// before anything is written, and the prompt is filled only once the snapshot
// exists, so a refusal before the launch leaves the prompt as it was.
package runattempt

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/ae-lexs/ai-software-factory/internal/clock"
	"github.com/ae-lexs/ai-software-factory/internal/config"
	"github.com/ae-lexs/ai-software-factory/internal/netcall"
	"github.com/ae-lexs/ai-software-factory/internal/preflight"
	"github.com/ae-lexs/ai-software-factory/internal/procsweep"
	"github.com/ae-lexs/ai-software-factory/internal/sandbox"
	"github.com/ae-lexs/ai-software-factory/internal/scratchclone"
	"github.com/ae-lexs/ai-software-factory/internal/sessioncheck"
	"github.com/ae-lexs/ai-software-factory/internal/shconfig"
)

// Exit codes: 0 accepted, 1 the child's result refused (not recorded), 2 usage
// or a bad input, 3 not ready (the clone, the config, the deny file).
const (
	OK       = 0
	Refused  = 1
	Usage    = 2
	NotReady = 3
)

// Help is the contract of scripts/run-attempt.sh and `factory run-attempt`.
const Help = `factory run-attempt (scripts/run-attempt.sh): run one attempt as one headless
child in a fresh session (factory#137, #82 D1, D2, D4, D10).

Usage: run-attempt.sh --prompt FILE --overlay FILE --workdir DIR --out DIR
         [--stage execute|review --manifest FILE --run-started TIME]
         [--sandbox ROLE] [--deny-file FILE] [--session-id U | --resume U]
       run-attempt.sh --help
  --prompt FILE    the stored compiled prompt; exactly one **Ran in session:**
                   line, whose value is the placeholder ` + "`<session id>`" + ` alone
  --overlay FILE   the stage's settings overlay (stages/overlays/<stage>.json):
                   a JSON object, no duplicate key, top-level keys only
                   permissions, hooks, sandbox, model; permissions.allow a
                   non-empty list of rules; no permissions.ask; defaultMode
                   absent or dontAsk
  --workdir DIR    the child's own working copy (not the clone, nor inside it)
  --out DIR        the attempt's folder: gets snapshot/, sessions/,
                   prelaunch.log and, if accepted, result.json; refused if it
                   already holds any
  --deny-file FILE the child's PUBLIC_ARTIFACT_DENY_FILE: a copy the child can
                   read (factory#140: a review folder's deny.txt, since a
                   sandboxed reviewer can't read the notes repo). Refused
                   (exit 2) unless it holds the configured file's exact bytes
  --session-id U   run the child as session U (a version 4 UUID, lower case)
                   in place of a freshly picked id: factory run claims the
                   item for U before the launch (factory#141 D3)
  --resume U       continue U's transcript (claude -p --resume U, no
                   --session-id; #141 D6); the JSON's session_id must still
                   be U. Not with --session-id, nor with --stage review
                   A --stage review child always gets --no-session-persistence
  --sandbox ROLE   run every Bash command of the child in Claude Code's OS
                   sandbox (factory#51); ROLE is reviewer. The launcher adds
                   the sandbox block to a copy of the overlay, OUT/overlay.json,
                   and passes that copy: Bash can't read or write the notes
                   repo, the coordinator scratch or the clone
                   (FACTORY_NOTES_REPO and FACTORY_SCRATCH_ROOT, from the
                   config file only), can't write the per-user temp folder or
                   Claude Code's own default write paths (/tmp/claude-<uid>,
                   /tmp/claude, ~/.npm/_logs), and may write only DIR
                   (always writable in the sandbox, so for a reviewer DIR is
                   its out/) and OUT/scratch, whose tmp/ is the child's
                   TMPDIR. No network, no excluded command,
                   failIfUnavailable, allowUnsandboxedCommands false. User
                   settings are never written. Refused (exit 2) when the
                   overlay has its own sandbox block (null included),
                   permissions.additionalDirectories, or an Edit, Write,
                   MultiEdit or NotebookEdit allow rule whose path is not
                   inside DIR; when OUT and DIR overlap; or when OUT holds
                   scratch or overlay.json. Refused (exit 3) when the user
                   settings (~/.claude/settings.json, which the child loads)
                   can't be read or hold any of those, or a sandbox block;
                   and, naming the root, for an
                   unknown role, a root that is unset, relative, missing, not a
                   folder, / or home ($HOME or the account's), spelled through
                   /System/Volumes/Data, and a write root that is, holds or
                   sits in a denied one
  --help           print this text (also -h and help), alone
OUT/overlay.json, written for every attempt, is one file: the stage overlay,
plus the sandbox block (--sandbox), plus the clock hook (the clock), plus a
SessionStart hook that runs true, the canary (factory#192, below).
Every hook command it writes is one executable path (factory#210).
The clock (factory#138; the three flags come together or not at all):
  --stage S        execute or review: picks stages.S.clock_minutes
  --manifest FILE  the item's manifest: its log rows give the item's first
                   claim and the attempts so far; run (attempt) rows go there
  --run-started T  when this run started, RFC 3339 in UTC (…Z); the item's
                   clock starts at its first "Claimed by session" row at or
                   after T (D3)
With the clock, run-attempt reads stages.S.clock_minutes, run.item_minutes,
run.grace_minutes and stages.execute.retry_budget from the clone's
factory.yaml (each a positive integer, else exit 3) and computes
  soft = min(launch + clock_minutes, item start + item_minutes)
  hard = soft + grace_minutes
It refuses (exit 3, no child) a third or later execute attempt without
Alexis's override line (for a split item, a third attempt of its current
planned PR: the attempts after its "split (pr)" row, factory manifest attempt
--help, #141), a split plan it can't read, and an attempt whose soft deadline has already passed
(it logs a park row). It adds to OUT/overlay.json a
PreToolUse hook, the snapshot's bin/clock-hook (a wrapper that runs
` + "`factory hook clock --deadline SOFT`" + `), that denies every tool
call after SOFT except releasing the claim and writing a checkpoint; and it
runs the child in its own process group, which gets SIGTERM at HARD and
SIGKILL 10 s later, as does every process in a session the child's Bash
started (below). It logs run (attempt) rows when the attempt starts and
ends (outcome exit:N or killed, from its own clock); after a kill or an end
past SOFT it releases the claim if the child holds it, and at the item limit
it logs a park row. A killed attempt is exit 1, and counts toward
retry_budget. A launch row that can't be written stops the attempt before
the child (exit 3); an end, release or park row that can't be written leaves
the attempt unrecorded (exit 3). When the child exits, anything still in its
process group is stopped. A signal to run-attempt stops the group too.
The sessions (factory#192, with or without the clock): Claude Code starts
every Bash and hook command as the leader of a new session, outside the
child's group, and a process it backgrounds stays in that session after the
command ends. The child gets CLAUDE_CODE_SHELL_PREFIX, the path of the
snapshot's bin/shell-prefix and nothing else, because Claude Code runs the
prefix as one executable and does not shell-parse it (factory#210). That
wrapper runs ` + "`bin/factory shell-prefix --record REC`" + `, which records each command's session
as REC/<sid> before it runs the command (REC is OUT/sessions, or
OUT/scratch/sessions with --sandbox, a fresh 0700 folder; a record's time is
its latest command's). A session id is a pid, so once a session's leader has
exited the id can come back as an unrelated session: from the launch on,
run-attempt reads the records and the process list once a second, and a
recorded session is the child's from its record until its leader was seen
gone, or seen reused (alive, and started more than 5 s after its record). When
the child exits, and at HARD and HARD + 10 s with the clock, it signals every
process of a recorded session that started after the launch and while that
session was the child's: never its own session. A sweep that fails (a record
that is not a session id above 1, not a regular file, or older than the
launch; the folder gone; ps unreadable, then or in a read while the child
ran) refuses the attempt, exit 3, nothing recorded; the end row keeps the
child's own outcome. So does a child that exits 0 having left no record: the
SessionStart canary runs through the prefix in every session, so no record
means the prefix was not in effect and the child's Bash went unfollowed. User settings whose env sets CLAUDE_CODE_SHELL_PREFIX, or that
can't be read, are refused (exit 3) before anything is written. A process
that leaves its session (setsid) is not found.
With --sandbox the prefix also keeps the shell's own temp files out of
/tmp/claude-<uid>, which the sandbox denies (factory#146): TMPDIR, TMPPREFIX
and the write that ends each Bash call go to OUT/scratch/tmp, so a command's
exit code is its own (true 0, false 1). The sandbox is no wider for it. See
factory shell-prefix --help.
The pre-launch check (factory#210): before the prompt is filled, the launch
row written or any child started, run-attempt runs the prefix, then every hook
of the user settings (~/.claude/settings.json) and of OUT/overlay.json, once
(the clock hook twice, the guard three times), as Claude Code would: /bin/sh -c
with the prefix path and the command as two quoted words, in a new session,
with the child's folder and environment, the user settings' env included, and a
canary input. Expected: the prefix runs a command and
records its session; the clock hook allows a call now and denies an unreadable
one; the deletion guard (claude-delete-guard) denies a planted delete, naming
its target (the delete is only text in the input, never run); any other hook
exits 0 or 2. First it requires the deletion guard itself (factory#212): in one
of those two files, under PreToolUse, with a matcher that covers Bash (none,
"", "*", or Bash by name, alone or in a list split at | or ,). A guard that is
missing, under another event only, or under another matcher only, a regular
expression included, which is not evaluated, is exit 3 naming what is missing,
with no child. The guard must also give its deny when run from another folder
(a hook runs wherever the child's last cd left it, so its path must be
absolute) and without the settings' env. A guard found in the user settings is
copied into OUT/overlay.json: Claude Code drops every hook of a settings file
that holds one value it finds invalid, without an error, and the copy is in a
file of its own. Then the gh account (factory#296): the login gh api user gives, run the same way,
must be FACTORY_AGENT_ACCOUNT; run again without the settings' env when
they set one. Any other answer, none, or no gh is exit 3 naming what it got.
It doesn't see a gh alias or function of the shell profile, which the child's
Bash would use. It asks gh alone: a git push is the same account only where git's credential
helper for github.com is gh. Anything else unexpected is exit 3 too, naming the command: a
hook group that is null, has no hooks list, a key other than matcher and hooks,
or a matcher that is not text; an env value or a statusMessage that is not
text; a hook that can't run, takes longer than its timeout (60 s when it sets none),
is not a command hook, or has a key other than type, command, timeout and
statusMessage; settings it can't read; disableAllHooks. So a user hook runs
more times per attempt than the child runs it. Not covered: another user hook
that such an invalid value drops (only the guard is copied); hooks of plugins
and managed settings; and the sandbox, which the check runs outside of. OUT's
path can't hold " -", where Claude Code splits the prefix (exit 2).
The prompt check and the session check (factory#215), after the pre-launch
check and before the launch row, whoever called run-attempt: the prompt
check (internal/prompt) refuses, exit 3 naming each problem, a prompt with
  - an empty section or list item, or a template comment;
  - a skill its spec names that its Skills section doesn't list, or lists with
    neither a path nor the text (factory#222). A spec names a skill by path,
    skills/NAME (in the factory's own URLs too), or by names in backticks, one
    or a list, beside the word skill or skills; the names in backticks that
    open a line "New skill:" are ones the item creates;
  - a URL its spec sends the child to, which it can't open (factory#218): any
    in a paragraph, list item or table row labelled Source or Sources, or that
    is the object of a reading instruction to the reader ("Read [x](URL)",
    "then open URL"), or in the list right under a bare one of either. Any
    other link is a reference and passes. So does one under a heading that
    only lists references (References, Links, Related, See also, Changelog) or
    in a code fence, one whose copy in the tree the same sentence names (URL,
    copied to PATH in backticks), and one to a file of the item's repo that
    the tree holds;
  - a placeholder (<text>, other than the one Ran in session placeholder);
  - an absolute path outside the child's roots (DIR; with --sandbox reviewer
    also DIR's parent, the handed set), a relative path that leaves them, or a
    home path (from ~, ~name, $HOME or ${HOME});
  - a path in backticks that DIR doesn't hold (or an absolute one that doesn't
    exist), where a path is a name with no space that ends in a file extension
    or a slash. The files the prompt tells a child to write, pr-body.md and
    review.md, need not exist. The header (every line before the first "## "
    heading) is not held to this, since it names the previous prompt; every
    other rule covers it, but for its title line (a heading, below);
  - a command in backticks that no Bash allow rule of the overlay gives: a
    span of two or more words, or any command after the first in a chain
    (&&, ||, ;, |), even of one word. Only a span or link whose first word is
    a lower-case name, or a path to one, counts (after any NAME=value).
Not checked: the frontmatter; a heading line outside a code fence; a code
fence's opening and closing lines; and a quoted spec (the "> " lines of the
## Spec section), which is the issue's own text, but for the skills it names
and the URLs it sends the child to. Not seen, among others: a
missing path written in plain text, one with no extension and no trailing
slash, or one inside a command; a command outside backticks; and a source
named with another verb (use, see, implement), by a [text][1] link, or in a
sentence with another subject.
Then run-attempt writes U into the prompt and runs factory session-check:
for prompt-execute-<n>.md, --attempt MANIFEST U, MANIFEST the
prompt folder's manifest.md (--manifest must name that file); for
prompt-review-<n>.md, the next lower review prompt (or none) and U. A prompt
of any other name is refused. A session check that fails puts the prompt back
as it was, exit 3. Neither refusal writes a launch row, so a refused launch is
not an attempt: the cap and the next attempt's number don't move.
OUT/prelaunch.log keeps every check's line, the prefix, each hook, the
deletion guard, the prompt check and the session check, and the outcome last
(refused, or passed with U); a log that can't be written is exit 3.
Targets (target_minutes, run.item_target_minutes) are not
enforced: they are flow.csv's over_target columns.

Steps: check the inputs; read PUBLIC_ARTIFACT_DENY_FILE from the local config
file only (never the caller's environment) and check it is a readable regular
file; check the clone is on main, clean, level
with origin/main after a fetch (limit 120 s, or FACTORY_NET_TIMEOUT; #218),
and has bin/factory; make a clone (git clone
--local, never a worktree; #290) of main at OUT/snapshot, less .git and skill-labels, with the clone's bin/factory and the attempt's two
wrappers, read-only; pick a session id U; run the pre-launch check and the
prompt check; write U into the prompt; run the session check; run, in DIR, with the prompt on stdin:
  claude -p --session-id U (--resume U to continue) --output-format json --settings OVERLAY
    --permission-mode dontAsk --permission-prompts none
    --setting-sources user --strict-mcp-config --tools TOOLS
where TOOLS are the tools the allow rules name (Bash for Bash(git *)), so a
tool with no rule is not available to the child at all; dontAsk alone lets
Bash run a command Claude Code treats as read-only, such as echo, with no
rule. A rule is Tool or Tool(specifier), Tool a built-in tool's name.
The child's environment holds only HOME PATH USER LOGNAME SHELL LANG LC_ALL
TERM TMPDIR (when set; OUT/scratch/tmp with --sandbox), FACTORY_HOME (the snapshot), FACTORY_CONFIG,
PUBLIC_ARTIFACT_DENY_FILE, FACTORY_SESSION_ID (U), CLAUDE_CODE_SHELL_PREFIX, and
GIT_AUTHOR_NAME, GIT_AUTHOR_EMAIL, GIT_COMMITTER_NAME and GIT_COMMITTER_EMAIL:
the agent account's identity (factory#222; factory config agent-identity), read
from the config file only, so git in the child uses neither the caller's
identity nor the machine's. No git config file is written. A config that gives
no single identity is exit 3 before the clone is read. And GH_CONFIG_DIR, the
agent account's gh config folder (factory#296), from the config file's
FACTORY_AGENT_GH_CONFIG_DIR only, never the caller's: exit 3 when it is unset
or no folder. A child that sets
another identity itself is not stopped here: gate-check.sh and merge-checks.sh
refuse its commits. Never --bare, never bypassPermissions.

Exit 0: accepted; the child's JSON is written to OUT/result.json. Exit 1: no
session id could be picked; the prompt could not be filled; the child could
not start, exited non-zero, printed no or unreadable JSON (one object, no
duplicate key), a session_id other than U, or is_error true; or result.json
appeared during the attempt; nothing is recorded. Exit 2: usage or a bad
input. Exit 3: not ready (the clone, a failed fetch, the config, the deny
file, the snapshot, the user settings, the pre-launch check, the prompt check,
the session check, the session sweep), or (factory) the
clone's pin differs from this binary's.
`

// IsHelp reports whether args ask for the help text.
func IsHelp(args []string) bool {
	return len(args) == 1 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help")
}

// Opts is what one run reads.
type Opts struct {
	Clone  string                 // the factory clone (FACTORY_CLONE, set by the wrapper)
	Env    config.Env             // the process environment
	Claude string                 // the claude binary; "" looks claude up on PATH
	NewID  func() (string, error) // the session id; nil is a random UUID v4
	// The clock (#138); each nil or zero is the real one.
	Now       func() time.Time                             // the coordinator's clock
	Minute    time.Duration                                // one budget minute (tests shorten it)
	KillGrace time.Duration                                // SIGTERM to SIGKILL (D4: 10 s)
	HardAfter func(time.Duration) <-chan time.Time         // the hard deadline's timer; nil is a real timer (tests fire it on an event)
	Log       func(manifest, stage, text string) error     // appends a log row: scripts/manifest.sh log
	Release   func(manifest, session string) (bool, error) // releases session's claim, if it holds one: scripts/claim.sh
	// --sandbox (#51); each "" is the real one.
	UserTemp    string // the per-user temp folder; "" asks getconf (macOS) or takes /tmp
	ClaudeTemp  string // Claude Code's sandbox temp folder; "" is /tmp/claude-<uid>
	AccountHome string // the account's home folder; "" reads the user database
	// The shell prefix (#192); "" is the snapshot's bin/factory.
	PrefixBin string
}

const denyKey = "PUBLIC_ARTIFACT_DENY_FILE"

// fileOnly are the config keys read from the config file alone, never filled
// from the caller's environment.
var fileOnly = map[string]bool{denyKey: true, "FACTORY_NOTES_REPO": true, "FACTORY_SCRATCH_ROOT": true}

// withoutKeys is an environment that hides some variables.
type withoutKeys struct {
	config.Env
	keys map[string]bool
}

func (w withoutKeys) Getenv(k string) string {
	if w.keys[k] {
		return ""
	}
	return w.Env.Getenv(k)
}

type exitError struct {
	code int
	msg  string
}

func (e *exitError) Error() string { return e.msg }

func fail(code int, format string, a ...any) error {
	return &exitError{code, fmt.Sprintf(format, a...)}
}

var errUsage = &exitError{Usage, "usage"}

const usageLine = "run-attempt: usage: run-attempt.sh --prompt FILE --overlay FILE --workdir DIR --out DIR; run-attempt.sh --help"

// Run is the subcommand: one line on stdout when accepted, one on stderr
// otherwise; it returns the exit code.
func Run(ctx context.Context, args []string, o Opts, stdout, stderr io.Writer) int {
	id, out, err := run(ctx, args, o)
	if err == nil {
		_, _ = fmt.Fprintf(stdout, "run-attempt: accepted session %s; result %s\n", id, filepath.Join(out, "result.json"))
		return OK
	}
	if errors.Is(err, errUsage) {
		_, _ = fmt.Fprintln(stderr, usageLine)
		return Usage
	}
	var e *exitError
	if !errors.As(err, &e) {
		e = &exitError{Refused, err.Error()}
	}
	word := "refused"
	if e.code == NotReady {
		word = "not ready"
	}
	_, _ = fmt.Fprintf(stderr, "run-attempt: %s: %s\n", word, strings.ReplaceAll(e.msg, "\n", " "))
	return e.code
}

type flags struct {
	prompt, overlay, workdir, out, sandbox, stage, manifest, runStarted, denyFile string
	sessionID, resume                                                             string // factory#141 D3, D6: at most one
}

// uuidRE is the form --session-id takes (a version 4 UUID, lower case).
var uuidRE = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

// clockOn reports whether the clock flags were given (all three or none).
func (f flags) clockOn() bool { return f.stage != "" }

// table is every flag parseFlags accepts, and the field each value goes to:
// parseFlags refuses any other, so Flags reads the parser's own list.
func (f *flags) table() map[string]*string {
	return map[string]*string{"--prompt": &f.prompt, "--overlay": &f.overlay, "--workdir": &f.workdir, "--out": &f.out,
		"--sandbox": &f.sandbox, "--stage": &f.stage, "--manifest": &f.manifest, "--run-started": &f.runStarted,
		"--deny-file": &f.denyFile, "--session-id": &f.sessionID, "--resume": &f.resume}
}

// Flags lists the flags run-attempt accepts, sorted (the help's test, #218).
func Flags() []string { return slices.Sorted(maps.Keys(new(flags).table())) }

// parseFlags reads the four required path flags, the optional --sandbox ROLE
// (#51), and the clock's three (#138), which come all together or not at all;
// each at most once, none empty.
func parseFlags(args []string) (flags, error) {
	var f flags
	dst := f.table()
	seen := map[string]bool{}
	for i := 0; i < len(args); i += 2 {
		p, ok := dst[args[i]]
		if !ok || seen[args[i]] || i+1 >= len(args) || args[i+1] == "" {
			return f, errUsage
		}
		seen[args[i]] = true
		if args[i] == "--sandbox" || args[i] == "--stage" || args[i] == "--run-started" || args[i] == "--session-id" || args[i] == "--resume" {
			*p = args[i+1]
			continue
		}
		abs, err := filepath.Abs(args[i+1])
		if err != nil {
			return f, errUsage
		}
		*p = abs
	}
	for _, k := range []string{"--prompt", "--overlay", "--workdir", "--out"} {
		if !seen[k] {
			return f, errUsage
		}
	}
	n := 0
	for _, k := range []string{"--stage", "--manifest", "--run-started"} {
		if seen[k] {
			n++
		}
	}
	if n != 0 && n != 3 {
		return f, errUsage
	}
	// --session-id U (the coordinator claimed for U, #141 D3) and --resume U
	// (continue U's transcript, D6) exclude each other; each is a UUID.
	if f.sessionID != "" && f.resume != "" {
		return f, errUsage
	}
	// A review child is never resumed (#141 D6; PR 4 review 1 F11).
	if f.resume != "" && f.stage == "review" {
		return f, errUsage
	}
	for _, v := range []string{f.sessionID, f.resume} {
		if v != "" && !uuidRE.MatchString(v) {
			return f, errUsage
		}
	}
	return f, nil
}

func run(ctx context.Context, args []string, o Opts) (id, out string, err error) {
	f, err := parseFlags(args)
	if err != nil {
		return "", "", err
	}
	if err = checkDirs(f, o.Clone); err != nil {
		return "", "", err
	}
	prompt, err := checkPrompt(f.prompt)
	if err != nil {
		return "", "", err
	}
	tools, err := checkOverlay(f.overlay)
	if err != nil {
		return "", "", fail(Usage, "%v", err)
	}
	if err = userPrefix(o.Env.Getenv("HOME")); err != nil {
		return "", "", err
	}
	var top map[string]json.RawMessage
	if f.sandbox != "" {
		if top, err = overlayWithoutSandbox(f.overlay); err != nil {
			return "", "", err
		}
		if err = sandboxScope(f, top, o.Env.Getenv("HOME")); err != nil {
			return "", "", err
		}
	}
	// The deny file and the sandbox roots are the config file's own values:
	// config.Load would take a key the file leaves out from the environment,
	// and a caller's stale value must not reach the child (review 1 F2).
	cfg, err := config.Load(config.Path(o.Env), withoutKeys{o.Env, fileOnly})
	if err != nil {
		return "", "", fail(NotReady, "the local config: %v", err)
	}
	if cfg.Values[denyKey] == "" {
		return "", "", fail(NotReady, "%s is not set in the local config %s (the environment's value is not used)", denyKey, cfg.Path)
	}
	if err = preflight.CheckDenyFile(cfg); err != nil {
		return "", "", fail(NotReady, "%s", strings.TrimPrefix(err.Error(), preflight.ErrNotReady.Error()+": "))
	}
	// What the child commits as (#222). Checked here, before the clone or any
	// write: with no identity in its environment, git in the child would take
	// the machine's, a person's.
	agent, email, err := cfg.AgentIdentity()
	if err != nil {
		return "", "", fail(NotReady, "%v", err)
	}
	// Whose GitHub account the child acts as (#296): with no GH_CONFIG_DIR its
	// gh, and git's pushes through gh's credential helper, would be the
	// machine's own login, a person's.
	ghDir, err := cfg.AgentGHConfigDir()
	if err != nil {
		return "", "", fail(NotReady, "%v", err)
	}
	deny := cfg.Values[denyKey]
	if f.denyFile != "" {
		if err = sameBytes(f.denyFile, deny); err != nil {
			return "", "", fail(Usage, "--deny-file %s: %v", f.denyFile, err)
		}
		deny = f.denyFile
	}
	ghLimit, err := netcall.For("gh", nil, o.Env.Getenv(netcall.LimitVar))
	if err != nil {
		return "", "", fail(NotReady, "%v", err)
	}
	var sandboxed []byte
	if f.sandbox != "" {
		if sandboxed, err = sandboxOverlay(f, o, cfg, top); err != nil {
			return "", "", err
		}
	}
	var ck *attemptClock
	if f.clockOn() {
		if ck, err = prepareClock(f, o); err != nil {
			return "", "", err
		}
	}
	sha, err := checkClone(ctx, o.Clone)
	if err != nil {
		return "", "", err
	}
	newID := o.NewID
	if newID == nil {
		newID = uuid4
	}
	switch {
	case f.sessionID != "":
		id = f.sessionID
	case f.resume != "":
		id = f.resume
	default:
		id, err = newID()
	}
	if err != nil {
		return "", "", fail(Refused, "can't pick a session id: %v", err)
	}
	snap := filepath.Join(f.out, "snapshot")
	var soft *time.Time
	if ck != nil {
		soft = &ck.d.Soft
	}
	wraps, err := wrappers(f, o, snap, soft)
	if err != nil {
		return "", "", err
	}
	if err = snapshot(ctx, o.Clone, sha, snap, wraps); err != nil {
		return "", "", err
	}
	set := map[string]string{
		"FACTORY_HOME": snap, "FACTORY_CONFIG": cfg.Path,
		"PUBLIC_ARTIFACT_DENY_FILE": deny, "FACTORY_SESSION_ID": id,
		"GIT_AUTHOR_NAME": agent, "GIT_AUTHOR_EMAIL": email, "GIT_COMMITTER_NAME": agent, "GIT_COMMITTER_EMAIL": email,
		"GH_CONFIG_DIR": ghDir,
	}
	if f.sandbox != "" {
		if set["TMPDIR"], err = makeScratch(f.out); err != nil {
			return "", "", err
		}
	}
	rec, err := shellPrefix(f, snap, set)
	if err != nil {
		return "", "", err
	}
	env := childEnv(o.Env, set)
	if ck != nil {
		// Found before the launch row, so a PATH mistake isn't counted as an
		// attempt (review 1 F7).
		if o.Claude == "" {
			p, lerr := exec.LookPath("claude")
			if lerr != nil {
				return "", "", fail(Refused, "can't start the child: no claude on PATH: %v", lerr)
			}
			o.Claude = p
		}
	}
	// One settings file for the child: the stage overlay, plus the sandbox
	// block (#51), plus the clock hook (#138), plus the SessionStart canary
	// (#192 review 1 F2), plus the user settings' deletion guard (#212),
	// written once to OUT/overlay.json.
	b := sandboxed
	clockCmd := ""
	if ck != nil {
		if clockCmd, err = hookCommand(filepath.Join(snap, "bin", clockName)); err != nil {
			return "", "", fail(Usage, "the clock hook: %v", err)
		}
		if b, err = withClockHook(f, b, clockCmd); err != nil {
			return "", "", err
		}
	}
	if b == nil {
		if b, err = readRegular("overlay", f.overlay); err != nil {
			return "", "", fail(Usage, "%v", err)
		}
	}
	if b, err = withCanaryHook(b); err != nil {
		return "", "", err
	}
	user := filepath.Join(o.Env.Getenv("HOME"), ".claude", "settings.json")
	if b, err = withGuardHook(b, user); err != nil {
		return "", "", err
	}
	settings, err := writeOverlay(f.out, b)
	if err != nil {
		return "", "", err
	}
	// Before the launch row is written: a refusal here is not an attempt
	// (#210), and every check's result goes to OUT/prelaunch.log (#215).
	lf, err := openPreLog(f.out)
	if err != nil {
		return "", "", err
	}
	defer func() { _ = lf.Close() }()
	n := &noter{w: lf}
	filled, err := prelaunchChecks(ctx, f, n, prelaunch{
		prefix: set["CLAUDE_CODE_SHELL_PREFIX"], rec: rec, workdir: f.workdir, id: id, clockCmd: clockCmd, env: env,
		settings: []string{user, settings}, account: agent, netLimit: ghLimit, note: n.notef,
	}, prompt, id)
	if err != nil {
		return "", "", err
	}
	var res []byte
	if ck == nil {
		res, err = launch(ctx, o.Claude, f, settings, id, filled, tools, env, rec, 0, 0, nil)
	} else {
		res, err = ck.run(f, id, func() ([]byte, error) {
			return launch(ctx, o.Claude, f, settings, id, filled, tools, env, rec, ck.d.Hard.Sub(o.now()), ck.killGrace, o.HardAfter)
		})
	}
	if err != nil {
		return "", "", err
	}
	if err = checkResult(res, id); err != nil {
		return "", "", err
	}
	if err = record(f.out, res); err != nil {
		return "", "", err
	}
	return id, f.out, nil
}

// prelaunchChecks runs, in order, the prefix and hook check (#210, #212),
// the prompt check, the fill, and the session check (#215), each line to the
// pre-launch log, and the outcome last. A session check that refuses puts the
// prompt back as it was. It returns the filled prompt.
func prelaunchChecks(ctx context.Context, f flags, n *noter, pre prelaunch, prompt, id string) (string, error) {
	filled, err := func() (string, error) {
		if err := pre.check(ctx); err != nil {
			return "", err
		}
		if err := checkPromptText(f, prompt, n); err != nil {
			return "", err
		}
		filled, err := fillPrompt(f.prompt, prompt, id)
		if err != nil {
			return "", err
		}
		if err := sessionCheck(ctx, f, id, n); err != nil {
			if rerr := restorePrompt(f.prompt, prompt); rerr != nil {
				return "", errors.Join(err, rerr)
			}
			return "", err
		}
		return filled, nil
	}()
	if err != nil {
		n.notef("prelaunch: refused: %v", err)
	} else {
		n.notef("prelaunch: passed; launching session %s", id)
	}
	if n.err != nil {
		lerr := fail(NotReady, "the pre-launch log can't be written: %v; no child was started", n.err)
		// The fill is undone on this refusal too (review 1 F6): an unlaunched
		// prompt keeps its placeholder, so its number is used again.
		if err == nil {
			if rerr := restorePrompt(f.prompt, prompt); rerr != nil {
				return "", errors.Join(lerr, rerr)
			}
		}
		return "", errors.Join(err, lerr)
	}
	return filled, err
}

// restorePrompt puts the prompt back as it was before the fill.
func restorePrompt(path, s string) error {
	fi, err := os.Stat(path)
	if err != nil {
		return fail(NotReady, "the prompt %s can't be put back: %v", path, err)
	}
	if err := writeAtomic(path, []byte(s), fi.Mode().Perm()); err != nil {
		return fail(NotReady, "the prompt %s can't be put back: %v", path, err)
	}
	return nil
}

// shellPrefix makes the folder the child's Bash records its sessions in and
// sets CLAUDE_CODE_SHELL_PREFIX to the path of the snapshot's prefix wrapper,
// which records into it (#192, #210). It returns the folder.
func shellPrefix(f flags, snap string, set map[string]string) (string, error) {
	dir := recordDir(f)
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", fail(NotReady, "can't make the folder the child's Bash records its sessions in: %v", err)
	}
	set["CLAUDE_CODE_SHELL_PREFIX"] = filepath.Join(snap, "bin", prefixName)
	return dir, nil
}

// userPrefix refuses user settings (which the child loads,
// --setting-sources user) whose env sets CLAUDE_CODE_SHELL_PREFIX: it would
// replace the prefix that records the child's Bash sessions, and the sweep
// would find none (#192). Settings it can't read are refused too (K1).
func userPrefix(home string) error {
	if home == "" || !filepath.IsAbs(home) {
		return fail(NotReady, "HOME %q is not an absolute path; the child's user settings can't be checked", home)
	}
	us := filepath.Join(home, ".claude", "settings.json")
	b, err := os.ReadFile(us) //nolint:gosec // G304: the user settings --setting-sources user loads
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fail(NotReady, "the user settings %s can't be read: %v", us, err)
	}
	var ut map[string]json.RawMessage
	if err := json.Unmarshal(b, &ut); err != nil || ut == nil {
		return fail(NotReady, "the user settings %s are not a JSON object; the child would load them", us)
	}
	raw, ok := ut["env"]
	if !ok || string(bytes.TrimSpace(raw)) == "null" {
		return nil
	}
	var env map[string]json.RawMessage
	if err := json.Unmarshal(raw, &env); err != nil || env == nil {
		return fail(NotReady, "the user settings %s: env is not an object", us)
	}
	if _, ok := env["CLAUDE_CODE_SHELL_PREFIX"]; ok {
		return fail(NotReady, "the user settings %s set env.CLAUDE_CODE_SHELL_PREFIX, which would replace the prefix that records the sessions the child's Bash starts (#192)", us)
	}
	return nil
}

func checkDirs(f flags, clone string) error {
	for _, d := range []struct{ flag, path string }{{"--workdir", f.workdir}, {"--out", f.out}} {
		fi, err := os.Stat(d.path)
		if err != nil {
			return fail(Usage, "%s %s can't be read: %v", d.flag, d.path, err)
		}
		if !fi.IsDir() {
			return fail(Usage, "%s %s is not a folder", d.flag, d.path)
		}
	}
	if in, err := insideClone(f.workdir, clone); err != nil || in {
		if err != nil {
			return fail(Usage, "--workdir %s: can't tell whether it is inside the factory clone: %v", f.workdir, err)
		}
		return fail(Usage, "--workdir %s is inside the factory clone %s; a child works in its own copy (review 1 F1)", f.workdir, clone)
	}
	names := []string{"result.json", "snapshot", "sessions", preLog}
	if f.clockOn() || f.sandbox != "" {
		names = append(names, "overlay.json")
	}
	if f.sandbox != "" {
		names = append(names, "scratch")
	}
	for _, name := range names {
		if _, err := os.Lstat(filepath.Join(f.out, name)); err == nil {
			return fail(Usage, "--out %s already holds %s; each attempt has its own folder", f.out, name)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fail(Usage, "--out %s: %s can't be read: %v", f.out, name, err)
		}
	}
	return nil
}

// insideClone reports whether workdir is the clone or a folder inside it. It
// compares file identity (os.SameFile) for the resolved workdir and each of
// its parents with the clone root, never path text: on a case-insensitive
// file system a differently-cased path names the same folder (review 2 F1).
// A clone that can't be read is an error, so the caller refuses.
func insideClone(workdir, clone string) (bool, error) {
	ci, err := os.Stat(clone)
	if err != nil {
		return false, err
	}
	w, err := filepath.EvalSymlinks(workdir)
	if err != nil {
		return false, err
	}
	for p := w; ; p = filepath.Dir(p) {
		if fi, serr := os.Stat(p); serr == nil && os.SameFile(fi, ci) {
			return true, nil
		}
		if filepath.Dir(p) == p {
			return false, nil
		}
	}
}

// readRegular reads a non-empty regular file; what is "prompt" or "overlay".
func readRegular(what, path string) ([]byte, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("%s %s can't be read: %w", what, path, err)
	}
	if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%s %s is not a regular file", what, path)
	}
	b, err := os.ReadFile(path) //nolint:gosec // G304: the prompt or overlay the caller names
	if err != nil {
		return nil, fmt.Errorf("%s %s can't be read: %w", what, path, err)
	}
	if len(b) == 0 {
		return nil, fmt.Errorf("%s %s is empty", what, path)
	}
	return b, nil
}

const (
	ranTag      = "**Ran in session:**"
	placeholder = "<session id>"
)

// labelRE is the next **Label:** that ends a field (#102 D2 a), as
// session-check reads it.
var labelRE = regexp.MustCompile(`\*\*[^*]+:\*\*`)

// ranField returns the first line holding the Ran in session tag, how many
// lines hold it, and that line's field text (up to the next **Label:**).
func ranField(lines []string) (at, n int, field string) {
	at = -1
	for i, l := range lines {
		if strings.Contains(l, ranTag) {
			n++
			if at < 0 {
				at = i
			}
		}
	}
	if at < 0 {
		return -1, 0, ""
	}
	field = lines[at][strings.Index(lines[at], ranTag)+len(ranTag):]
	if loc := labelRE.FindStringIndex(field); loc != nil {
		field = field[:loc[0]]
	}
	return at, n, field
}

// checkPrompt reads the prompt as text and checks its Ran in session field
// is the backticked placeholder alone, on one line.
func checkPrompt(path string) (string, error) {
	b, err := readRegular("prompt", path)
	if err != nil {
		return "", fail(Usage, "%v", err)
	}
	if err := shconfig.CheckText(filepath.Base(path), b); err != nil {
		return "", fail(Usage, "prompt %s can't be read as text: %v", path, err)
	}
	s := string(b)
	_, n, field := ranField(strings.Split(s, "\n"))
	switch {
	case n == 0:
		return "", fail(Usage, "prompt %s has no %s line", path, ranTag)
	case n > 1:
		return "", fail(Usage, "prompt %s has %d %s lines; it must have one", path, n, ranTag)
	}
	if got := sessioncheck.Field(s, "Ran in session", placeholder); got != "" {
		return "", fail(Usage, "prompt %s already records session %s; a prompt is filled once", path, got)
	}
	if strings.TrimSpace(field) != "`"+placeholder+"`" {
		return "", fail(Usage, "prompt %s: its Ran in session value is not the placeholder `%s` alone", path, placeholder)
	}
	return s, nil
}

// fillPrompt writes `id` in place of the placeholder, replaces the file
// atomically with its mode kept, and reads the field back as session-check does.
func fillPrompt(path, s, id string) (string, error) {
	lines := strings.Split(s, "\n")
	at, _, _ := ranField(lines)
	i := strings.Index(lines[at], ranTag) + len(ranTag)
	lines[at] = lines[at][:i] + strings.Replace(lines[at][i:], "`"+placeholder+"`", "`"+id+"`", 1)
	filled := strings.Join(lines, "\n")
	if got := sessioncheck.Field(filled, "Ran in session", placeholder); got != id {
		return "", fail(Refused, "prompt %s: the filled field reads back as %q, not %s", path, got, id)
	}
	fi, err := os.Stat(path)
	if err != nil {
		return "", fail(Refused, "prompt %s can't be read: %v", path, err)
	}
	if err := writeAtomic(path, []byte(filled), fi.Mode().Perm()); err != nil {
		return "", fail(Refused, "can't write the session id into the prompt %s: %v", path, err)
	}
	return filled, nil
}

func writeAtomic(path string, b []byte, mode fs.FileMode) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	_, werr := tmp.Write(b)
	cerr := tmp.Close()
	if err := errors.Join(werr, cerr, os.Chmod(name, mode)); err != nil {
		_ = os.Remove(name)
		return err
	}
	if err := os.Rename(name, path); err != nil {
		_ = os.Remove(name)
		return err
	}
	return nil
}

var errDuplicate = errors.New("duplicate key")

// strictJSON checks b is exactly one JSON value in which no object repeats a
// key: encoding/json keeps the last of two, so a repeated key is refused
// rather than read one way here and maybe another by Claude Code.
func strictJSON(b []byte) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	if err := walk(dec); err != nil {
		return err
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return errors.New("more than one JSON value")
	}
	return nil
}

func walk(dec *json.Decoder) error {
	tok, err := dec.Token()
	if err != nil {
		return err
	}
	d, ok := tok.(json.Delim)
	if !ok {
		return nil
	}
	seen := map[string]bool{}
	for dec.More() {
		if d == '{' {
			k, kerr := dec.Token()
			if kerr != nil {
				return kerr
			}
			key, _ := k.(string)
			if seen[key] {
				return fmt.Errorf("%w %s", errDuplicate, key)
			}
			seen[key] = true
		}
		if err = walk(dec); err != nil {
			return err
		}
	}
	_, err = dec.Token()
	return err
}

var (
	overlayTop   = map[string]bool{"permissions": true, "hooks": true, "sandbox": true, "model": true}
	overlayPerms = map[string]bool{"allow": true, "deny": true, "defaultMode": true, "additionalDirectories": true}
)

// toolRE is a built-in tool's name, the part of a rule before its "(".
var toolRE = regexp.MustCompile(`^[A-Z][A-Za-z]*$`)

// checkOverlay refuses an overlay that could let a child be prompted, skip
// permissions, or run anything beyond an explicit allowlist (#82 D10). It
// returns the tools the allow rules name, in order, once each: the child gets
// only those (--tools), because dontAsk alone still lets Bash run commands
// Claude Code treats as read-only, such as echo, with no allow rule (#137
// live check, 2026-12-12).
func checkOverlay(path string) ([]string, error) {
	b, err := readRegular("overlay", path)
	if err != nil {
		return nil, err
	}
	if err = strictJSON(b); err != nil {
		if errors.Is(err, errDuplicate) {
			return nil, fmt.Errorf("overlay %s: %w", path, err)
		}
		return nil, fmt.Errorf("overlay %s is not valid JSON: %w", path, err)
	}
	var top map[string]json.RawMessage
	if err = json.Unmarshal(b, &top); err != nil || top == nil {
		return nil, fmt.Errorf("overlay %s is not a JSON object", path)
	}
	for _, k := range sortedKeys(top) {
		if !overlayTop[k] {
			return nil, fmt.Errorf("overlay %s: top-level key %s is not allowed (only permissions, hooks, sandbox, model)", path, k)
		}
	}
	raw, ok := top["permissions"]
	if !ok {
		return nil, fmt.Errorf("overlay %s has no permissions.allow (an explicit allowlist, #82 D10)", path)
	}
	var perms map[string]json.RawMessage
	if err = json.Unmarshal(raw, &perms); err != nil || perms == nil {
		return nil, fmt.Errorf("overlay %s: permissions must be an object", path)
	}
	for _, k := range sortedKeys(perms) {
		if k == "ask" {
			return nil, fmt.Errorf("overlay %s: permissions.ask is not allowed: a child's prompts are denied, never answered (#82 D10)", path)
		}
		if !overlayPerms[k] {
			return nil, fmt.Errorf("overlay %s: permissions.%s is not allowed (only allow, deny, defaultMode, additionalDirectories)", path, k)
		}
	}
	if raw, ok = perms["allow"]; !ok {
		return nil, fmt.Errorf("overlay %s has no permissions.allow (an explicit allowlist, #82 D10)", path)
	}
	var allow []string
	if err = json.Unmarshal(raw, &allow); err != nil {
		return nil, fmt.Errorf("overlay %s: permissions.allow must be a list of tool rules", path)
	}
	if len(allow) == 0 {
		return nil, fmt.Errorf("overlay %s: permissions.allow is empty", path)
	}
	var tools []string
	seenTool := map[string]bool{}
	for i, r := range allow {
		if strings.TrimSpace(r) == "" {
			return nil, fmt.Errorf("overlay %s: permissions.allow[%d] is empty", path, i)
		}
		name, rest, hasArgs := strings.Cut(r, "(")
		if !toolRE.MatchString(name) || (hasArgs && !strings.HasSuffix(rest, ")")) {
			return nil, fmt.Errorf("overlay %s: permissions.allow[%d] %q is not a built-in tool rule (Tool or Tool(specifier))", path, i, r)
		}
		if !seenTool[name] {
			seenTool[name] = true
			tools = append(tools, name)
		}
	}
	if raw, ok := perms["defaultMode"]; ok {
		var mode string
		if err = json.Unmarshal(raw, &mode); err != nil || mode != "dontAsk" {
			if err != nil {
				mode = string(raw)
			}
			return nil, fmt.Errorf("overlay %s: permissions.defaultMode %s is refused; only dontAsk (never bypassPermissions, #82 D10)", path, mode)
		}
	}
	return tools, nil
}

func sortedKeys(m map[string]json.RawMessage) []string {
	ks := make([]string, 0, len(m))
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// gitEnv is the process environment without GIT_* variables, so an exported
// GIT_DIR or GIT_WORK_TREE can't point the clone checks at another repo.
func gitEnv() []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return env
}

func git(ctx context.Context, dir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", dir}, args...)...) //nolint:gosec // G204: git, with arguments this file fixes
	if netcall.Is("git", args) {                                                    // a limit of its own (#218)
		cmd = exec.Command("git", append([]string{"-C", dir}, args...)...) //nolint:gosec,noctx // G204: as above; netcall.Run ends it with ctx
	}
	cmd.Env = gitEnv()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var err error
	if netcall.Is("git", args) {
		err = netcall.Run(ctx, cmd)
	} else {
		err = cmd.Run()
	}
	out := stdout.String()
	if err != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(stderr.String()))
	}
	return strings.TrimSpace(out), nil
}

// checkClone refuses unless the clone is on main, clean, level with
// origin/main after a fetch, and has bin/factory (#82 D4); it returns main's SHA.
func checkClone(ctx context.Context, clone string) (string, error) {
	branch, err := git(ctx, clone, "symbolic-ref", "--quiet", "--short", "HEAD")
	if err != nil {
		return "", fail(NotReady, "the clone %s is on a detached HEAD; check out main", clone)
	}
	if branch != "main" {
		return "", fail(NotReady, "the clone %s is on %s, not main", clone, branch)
	}
	st, err := git(ctx, clone, "status", "--porcelain")
	if err != nil {
		return "", fail(NotReady, "can't read the clone's status: %v", err)
	}
	if st != "" {
		return "", fail(NotReady, "the clone %s is not clean (git status --porcelain)", clone)
	}
	if _, err := git(ctx, clone, "fetch", "--quiet", "origin", "main"); err != nil {
		return "", fail(NotReady, "can't fetch origin main in %s: %v", clone, err)
	}
	local, lerr := git(ctx, clone, "rev-parse", "--verify", "--quiet", "refs/heads/main^{commit}")
	remote, rerr := git(ctx, clone, "rev-parse", "--verify", "--quiet", "refs/remotes/origin/main^{commit}")
	if lerr != nil || rerr != nil || local == "" || remote == "" {
		return "", fail(NotReady, "can't read main and origin/main in %s", clone)
	}
	if local != remote {
		return "", notLevel(ctx, clone)
	}
	if fi, err := os.Stat(filepath.Join(clone, "bin", "factory")); err != nil || !fi.Mode().IsRegular() {
		return "", fail(NotReady, "the clone %s has no bin/factory; run make install in it", clone)
	}
	return local, nil
}

// notLevel names how main differs from origin/main: behind, ahead or diverged.
func notLevel(ctx context.Context, clone string) error {
	counts, err := git(ctx, clone, "rev-list", "--left-right", "--count", "refs/heads/main...refs/remotes/origin/main")
	f := strings.Fields(counts)
	if err != nil || len(f) != 2 {
		return fail(NotReady, "main in %s is not level with origin/main", clone)
	}
	ahead, aerr := strconv.Atoi(f[0])
	behind, berr := strconv.Atoi(f[1])
	switch {
	case aerr != nil || berr != nil:
		return fail(NotReady, "main in %s is not level with origin/main", clone)
	case ahead > 0 && behind > 0:
		return fail(NotReady, "main in %s has diverged from origin/main (%d ahead, %d behind)", clone, ahead, behind)
	case behind > 0:
		return fail(NotReady, "main in %s is behind origin/main by %d commit(s); git pull --ff-only, then make install", clone, behind)
	default:
		return fail(NotReady, "main in %s is ahead of origin/main by %d commit(s); main moves only through a pull request", clone, ahead)
	}
}

// snapshot makes a clone of the factory clone at dir, detached at sha
// (scratchclone; a worktree can't be made in a sandboxed session, #290), copies the clone's
// bin/factory into it (the wrappers run <clone>/bin/factory, and bin/ is not
// tracked), writes the attempt's own wrappers next to it (#210), and takes the
// write bit off every file and folder in it.
func snapshot(ctx context.Context, clone, sha, dir string, wraps map[string]string) error {
	if err := scratchclone.New(ctx, clone, dir, sha); err != nil {
		return fail(NotReady, "can't make the snapshot clone at %s: %v", dir, err)
	}
	// Only main's files are kept. The git data would give a sandboxed reviewer
	// every branch of the clone it is denied, and the labels are what the
	// skill-eval wall keeps from an agent (#290 review 1 F1, F2).
	for _, p := range []string{".git", "skill-labels"} {
		if err := os.RemoveAll(filepath.Join(dir, p)); err != nil {
			return fail(NotReady, "can't take %s out of the snapshot: %v", p, err)
		}
	}
	b, err := os.ReadFile(filepath.Join(clone, "bin", "factory")) //nolint:gosec // G304: the clone's own binary
	if err != nil {
		return fail(NotReady, "can't read %s/bin/factory: %v", clone, err)
	}
	// Every write below goes through an os.Root on the snapshot, so a symlink
	// in the checked-out tree can't lead a write or a chmod outside it.
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fail(NotReady, "can't open the snapshot %s: %v", dir, err)
	}
	defer func() { _ = root.Close() }()
	if err = root.MkdirAll("bin", 0o750); err != nil {
		return fail(NotReady, "can't copy bin/factory into the snapshot: %v", err)
	}
	if err = root.WriteFile("bin/factory", b, 0o500); err != nil {
		return fail(NotReady, "can't copy bin/factory into the snapshot: %v", err)
	}
	for name, text := range wraps {
		if err = root.WriteFile("bin/"+name, []byte(text), 0o500); err != nil {
			return fail(NotReady, "can't write the wrapper bin/%s into the snapshot: %v", name, err)
		}
	}
	err = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, werr error) error {
		if werr != nil {
			return werr
		}
		fi, ierr := d.Info()
		if ierr != nil {
			return ierr
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			return nil
		}
		return root.Chmod(p, fi.Mode().Perm()&^0o222)
	})
	if err != nil {
		return fail(NotReady, "can't make the snapshot %s read-only: %v", dir, err)
	}
	return nil
}

// passThrough are the only variables of the coordinator's environment a child
// gets (#82 D10): an API key, a token or the coordinator's own session id stays out.
var passThrough = []string{"HOME", "PATH", "USER", "LOGNAME", "SHELL", "LANG", "LC_ALL", "TERM", "TMPDIR"}

func childEnv(env config.Env, set map[string]string) []string {
	var out []string
	for _, k := range passThrough {
		if _, over := set[k]; over {
			continue
		}
		if v := env.Getenv(k); v != "" {
			out = append(out, k+"="+v)
		}
	}
	keys := make([]string, 0, len(set))
	for k := range set {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		out = append(out, k+"="+set[k])
	}
	return out
}

// childArgs is the child's claude command line: a new session U
// (--session-id), or U's transcript continued (--resume U, #141 D6); a
// review child is never resumable (--no-session-persistence, D6).
func childArgs(f flags, id, settings string, tools []string) []string {
	args := []string{"-p", "--session-id", id}
	if f.resume != "" {
		args = []string{"-p", "--resume", id}
	}
	if f.stage == "review" {
		args = append(args, "--no-session-persistence")
	}
	return append(args, "--output-format", "json", "--settings", settings,
		"--permission-mode", "dontAsk", "--permission-prompts", "none",
		"--setting-sources", "user", "--strict-mcp-config", "--tools", strings.Join(tools, ","))
}

// errKilled marks a child the watchdog stopped at its hard deadline.
var errKilled = errors.New("killed")

// launch runs the child. With a hard deadline (#138 D4) the child runs in its
// own process group; at hard the group gets SIGTERM, then SIGKILL after
// killGrace, and the outcome is killed whatever the child printed. The
// sessions the child's Bash recorded in rec get the same signals, and SIGKILL
// at the end of every attempt, with or without a deadline (#192). A sweep
// that fails refuses the attempt (a *sweepError) after the child's own
// outcome is known.
func launch(ctx context.Context, claude string, f flags, settings, id, prompt string, tools, env []string, rec string, hardIn, killGrace time.Duration, hardAfter func(time.Duration) <-chan time.Time) ([]byte, error) {
	if claude == "" {
		p, err := exec.LookPath("claude")
		if err != nil {
			return nil, fail(Refused, "can't start the child: no claude on PATH: %v", err)
		}
		claude = p
	}
	cmd := exec.CommandContext(ctx, claude, childArgs(f, id, settings, tools)...) //nolint:gosec // G204: claude, with the arguments #82 D2 and D10 fix
	cmd.Dir = f.workdir
	cmd.Env = env
	cmd.Stdin = strings.NewReader(prompt)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = 10 * time.Second // a grandchild holding the pipes can't hang the coordinator
	// The sweep runs after a cancel too: that is when the child is stopped.
	sctx := context.WithoutCancel(ctx)
	sw := newSweeper(sctx, rec)
	var err error
	if hardIn == 0 {
		err = cmd.Run()
		sw.sweep(sctx, syscall.SIGKILL)
	} else {
		var killed bool
		if killed, err = runWatched(sctx, cmd, max(hardIn, time.Millisecond), killGrace, sw, hardAfter); killed {
			return nil, sw.wrap(&killedError{})
		}
	}
	var ee *exec.ExitError
	if errors.As(err, &ee) {
		return nil, sw.wrap(&childExitError{ee.ExitCode(), fmt.Sprintf("the child exited %d: %s; nothing recorded", ee.ExitCode(), lastLine(stderr.String()))})
	}
	if err != nil {
		return nil, sw.wrap(fail(Refused, "can't start the child %s: %v", claude, err))
	}
	if serr := sw.wrap(nil); serr != nil {
		return nil, serr
	}
	return stdout.Bytes(), nil
}

// watchEvery is how often the tracker reads the child's sessions while it
// runs (#192 review 1 F1): a pid can't wrap round in that time.
const watchEvery = time.Second

// sweeper follows and signals the sessions the child's Bash recorded (#192)
// and keeps the sweeps' errors. The tracker reads them from the launch on,
// so a session id the child's leader left and an unrelated session took up
// is not read as the child's (review 1 F1).
type sweeper struct {
	t         *procsweep.Tracker
	dir       string
	stopWatch func()
	once      sync.Once
	mu        sync.Mutex
	errs      []error
}

func newSweeper(ctx context.Context, dir string) *sweeper {
	t := procsweep.NewTracker(dir, time.Now())
	wctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		t.Watch(wctx, watchEvery)
		close(done)
	}()
	return &sweeper{t: t, dir: dir, stopWatch: func() { cancel(); <-done }}
}

func (s *sweeper) sweep(ctx context.Context, sig syscall.Signal) {
	_, err := s.t.Sweep(ctx, sig)
	if err != nil {
		s.mu.Lock()
		s.errs = append(s.errs, err)
		s.mu.Unlock()
	}
}

// finish stops the tracker's reads and keeps a read that failed.
func (s *sweeper) finish() {
	s.once.Do(func() {
		s.stopWatch()
		if err := s.t.WatchErr(); err != nil {
			s.mu.Lock()
			s.errs = append(s.errs, err)
			s.mu.Unlock()
		}
	})
}

// wrap is primary, or a *sweepError carrying it when a sweep failed. A child
// that ran to the end (primary nil) and left no record had no shell prefix in
// effect: its SessionStart canary hook ran none (review 1 F2), so nothing it
// started was followed, and that is a failed sweep too.
func (s *sweeper) wrap(primary error) error {
	s.finish()
	s.mu.Lock()
	defer s.mu.Unlock()
	if primary == nil && s.t.Seen() == 0 {
		s.errs = append(s.errs, fmt.Errorf("the child left no record in %s: none of its commands, not even the SessionStart canary hook, ran through CLAUDE_CODE_SHELL_PREFIX, so its Bash sessions were not followed", s.dir))
	}
	if len(s.errs) == 0 {
		return primary
	}
	return &sweepError{primary: primary, err: errors.Join(s.errs...)}
}

// sweepError is an attempt whose sweep of the child's Bash sessions failed:
// processes it started may still run, so the attempt is refused (exit 3) and
// nothing is recorded (K1). primary is the child's own outcome, which the
// end row keeps.
type sweepError struct {
	primary error
	err     error
}

func (e *sweepError) Error() string { return e.exit().msg }

func (e *sweepError) exit() *exitError {
	return &exitError{NotReady, fmt.Sprintf("the sweep of the sessions the child's Bash started failed (%v); processes it started may still run; nothing recorded", e.err)}
}

// Unwrap gives the refusal first, so Run reports it, then the child's own
// outcome, so the clock's end row reads it.
func (e *sweepError) Unwrap() []error {
	if e.primary == nil {
		return []error{e.exit()}
	}
	return []error{e.exit(), e.primary}
}

func lastLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.LastIndexByte(s, '\n'); i >= 0 {
		s = s[i+1:]
	}
	if len(s) > 300 {
		s = s[:300] + "..."
	}
	if s == "" {
		return "(no stderr)"
	}
	return strings.ToValidUTF8(s, "?")
}

// checkResult refuses the child's JSON unless it is one object, with no
// duplicate key, whose session_id is id and whose is_error is not true (#82 D2).
func checkResult(b []byte, id string) error {
	if len(bytes.TrimSpace(b)) == 0 {
		return fail(Refused, "the child printed no result JSON; nothing recorded")
	}
	if err := strictJSON(b); err != nil {
		if errors.Is(err, errDuplicate) {
			return fail(Refused, "the child's result JSON has a %v; nothing recorded", err)
		}
		return fail(Refused, "the child's result JSON can't be read: %v; nothing recorded", err)
	}
	var r struct {
		SessionID *string `json:"session_id"`
		IsError   bool    `json:"is_error"`
		Subtype   string  `json:"subtype"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return fail(Refused, "the child's result JSON can't be read: %v; nothing recorded", err)
	}
	if r.SessionID == nil || *r.SessionID == "" {
		return fail(Refused, "the child's result has no session_id; nothing recorded")
	}
	if *r.SessionID != id {
		return fail(Refused, "the child's session_id %s is not %s, the id it was launched with; nothing recorded", *r.SessionID, id)
	}
	if r.IsError {
		return fail(Refused, "the child reported an error (%s); nothing recorded", r.Subtype)
	}
	return nil
}

// record writes the accepted result to OUT/result.json, refusing to replace one.
func record(out string, b []byte) error {
	p := filepath.Join(out, "result.json")
	if _, err := os.Lstat(p); err == nil {
		return fail(Refused, "%s appeared during the attempt; not replaced", p)
	}
	if err := writeAtomic(p, b, 0o600); err != nil {
		return fail(Refused, "can't write %s: %v", p, err)
	}
	return nil
}

// uuid4 is a random RFC 9562 version 4 UUID, the form --session-id takes.
func uuid4() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// killedError is a child the watchdog stopped (#138 D4).
type killedError struct{}

func (e *killedError) Error() string {
	return "the child was killed at its hard deadline (#138 D4); nothing recorded"
}

// childExitError is a child that exited non-zero.
type childExitError struct {
	code int
	msg  string
}

func (e *childExitError) Error() string { return e.msg }

// runWatched starts cmd in its own process group and waits for it; after
// hardIn (measured from the coordinator's clock at launch) it sends SIGTERM to
// the group, then SIGKILL after grace (#138 D4), so a tool subprocess the
// child started is stopped too. hardAfter, when not nil, is the hard
// deadline's timer in place of a real one (tests fire it on an event, #192).
func runWatched(ctx context.Context, cmd *exec.Cmd, hardIn, grace time.Duration, sw *sweeper, hardAfter func(time.Duration) <-chan time.Time) (bool, error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// The child is out of the coordinator's group, so a signal to the
	// coordinator no longer reaches it: on cancel (main's signal context),
	// stop the whole group (review 1 F3). A SIGKILL of the coordinator itself
	// can't be caught; macOS has no parent-death signal.
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	if err := cmd.Start(); err != nil {
		return false, err
	}
	pgid := cmd.Process.Pid
	done := make(chan struct{})
	killed := make(chan bool, 1)
	go func() {
		var hard <-chan time.Time
		if hardAfter != nil {
			hard = hardAfter(hardIn)
		} else {
			t := time.NewTimer(hardIn)
			defer t.Stop()
			hard = t.C
		}
		select {
		case <-done:
			killed <- false
			return
		case <-hard:
		}
		_ = syscall.Kill(-pgid, syscall.SIGTERM)
		sw.sweep(ctx, syscall.SIGTERM)
		g := time.NewTimer(grace)
		defer g.Stop()
		select {
		case <-done:
		case <-g.C:
		}
		// The group, not just the child: a grandchild may outlive it. And
		// the sessions the child's Bash made, which the group misses (#192).
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
		sw.sweep(ctx, syscall.SIGKILL)
		killed <- true
	}()
	err := cmd.Wait()
	// A child that ends just as the timer fires may be reported killed and
	// its result dropped: at the limit the clock errs toward stopping (F8).
	close(done)
	k := <-killed
	// The attempt is over: a tool process the child left running in its group
	// is stopped too (review 1 F2). ESRCH, an empty group, is the usual case.
	// So is anything left in a session the child's Bash made (#192).
	_ = syscall.Kill(-pgid, syscall.SIGKILL)
	sw.sweep(ctx, syscall.SIGKILL)
	return k, err
}

// attemptClock is one attempt's clock (#138): its deadlines and where its
// rows go.
type attemptClock struct {
	d         clock.Deadlines
	o         Opts
	manifest  string
	stage     string
	launched  time.Time // the instant the deadlines were computed from (F11)
	killGrace time.Duration
}

func (o Opts) now() time.Time {
	if o.Now != nil {
		return o.Now().UTC()
	}
	return time.Now().UTC()
}

const rfc = "2006-01-02T15:04:05Z"

// prepareClock reads the budgets and the manifest, refuses an attempt past
// the retry budget or past its soft deadline (parking the item for the item
// limit), and returns the deadlines (D3, D8). It writes only a park row.
func prepareClock(f flags, o Opts) (*attemptClock, error) {
	if f.stage != "execute" && f.stage != "review" {
		return nil, fail(Usage, "--stage %q: an attempt's stage is execute or review", f.stage)
	}
	runStarted, err := time.Parse(time.RFC3339, f.runStarted)
	if err != nil || !strings.HasSuffix(f.runStarted, "Z") {
		return nil, fail(Usage, "--run-started %q is not an RFC 3339 UTC time", f.runStarted)
	}
	// The hook's command names the manifest and the snapshot as shell words:
	// refuse a path that can't be one before anything is written.
	for _, p := range []string{f.manifest, filepath.Join(f.out, "snapshot")} {
		if _, qerr := shellWord(p); qerr != nil {
			return nil, fail(Usage, "the clock hook: %v", qerr)
		}
	}
	if _, herr := clockHooks(f.overlay); herr != nil {
		return nil, herr
	}
	b, err := clock.ReadBudgets(filepath.Join(o.Clone, "factory.yaml"))
	if err != nil {
		return nil, fail(NotReady, "the budgets: %v", err)
	}
	mb, err := os.ReadFile(f.manifest) //nolint:gosec // G304: the item's manifest, named by the caller
	if err != nil {
		return nil, fail(NotReady, "the manifest %s can't be read: %v", f.manifest, err)
	}
	rows, err := clock.Rows(mb)
	if err != nil {
		return nil, fail(NotReady, "the manifest %s: %v", f.manifest, err)
	}
	itemStarted, err := clock.ItemStarted(rows, runStarted)
	if err != nil {
		return nil, fail(NotReady, "the manifest %s: %v", f.manifest, err)
	}
	ck := &attemptClock{o: o, manifest: f.manifest, stage: f.stage, killGrace: o.KillGrace}
	if ck.killGrace == 0 {
		ck.killGrace = 10 * time.Second
	}
	if f.stage == "execute" {
		// A split item counts its current planned PR's attempts (#141, per-PR cap).
		sp, serr := clock.ReadSplit(mb, rows)
		if serr != nil {
			return nil, fail(NotReady, "the manifest %s: the split plan: %v", f.manifest, serr)
		}
		if n := sp.Attempts(rows, "execute") + 1; n > b.RetryBudget && !sp.HasOverride(mb, n) {
			return nil, fail(NotReady, "this would be execute attempt %d%s; factory.yaml retry_budget is %d, and an attempt stopped at its limit counts (#138 D8). A later attempt needs Alexis's override line '%s'", n, sp.What(), b.RetryBudget, sp.OverrideLine(n))
		}
	}
	minute := o.Minute
	if minute == 0 {
		minute = time.Minute
	}
	ck.launched = o.now()
	ck.d = clock.Compute(b, f.stage, ck.launched, itemStarted, minute)
	if !ck.launched.Before(ck.d.Soft) {
		if err := ck.log(fmt.Sprintf("parked: the item limit (%d min from its first claim in this run, %s) was reached before the attempt; item budget spent (#138 D8)", b.ItemMinutes, itemStarted.Format(rfc))); err != nil {
			return nil, fail(NotReady, "item budget spent: the item's soft deadline %s has passed, and its park row could not be written: %v", ck.d.Soft.Format(rfc), err)
		}
		return nil, fail(NotReady, "item budget spent: the item's soft deadline %s has passed; the item is parked", ck.d.Soft.Format(rfc))
	}
	return ck, nil
}

// log appends one run (attempt) row; its error is the caller's to act on
// (review 1 F1: a lost row would lose an attempt's count or a park).
func (c *attemptClock) log(text string) error {
	lg := c.o.Log
	if lg == nil {
		lg = func(m, stage, text string) error { return script(c.o.Clone, "manifest.sh", "log", m, stage, text) }
	}
	return lg(c.manifest, clock.AttemptStage, text)
}

// run writes the launch row, runs the attempt, writes the exit row from the
// coordinator's own clock (D5), and after a kill or a stop past the soft
// deadline releases the child's claim and, at the item limit, parks the
// item (step 6, D8).
func (c *attemptClock) run(f flags, id string, attempt func() ([]byte, error)) ([]byte, error) {
	// No launch row, no child: an attempt that isn't counted can't run.
	if err := c.log(fmt.Sprintf("attempt_started=%s stage=%s session=%s soft=%s hard=%s", c.launched.Format(rfc), c.stage, id, c.d.Soft.Format(rfc), c.d.Hard.Format(rfc))); err != nil {
		return nil, fail(NotReady, "the attempt's launch row could not be written to %s (%v); the child was not started", c.manifest, err)
	}
	res, err := attempt()
	var lost []error
	ended := c.o.now()
	outcome := "exit:0"
	var ke *killedError
	var ce *childExitError
	// A failed sweep (#192) refuses the attempt, but the row keeps the
	// child's own outcome.
	own := err
	if se := (*sweepError)(nil); errors.As(err, &se) {
		own = se.primary
	}
	switch {
	case errors.As(own, &ke):
		outcome = "killed"
	case errors.As(own, &ce):
		outcome = "exit:" + strconv.Itoa(ce.code)
	case own != nil:
		outcome = "exit:start-failed"
	}
	lost = append(lost, c.log(fmt.Sprintf("attempt_ended=%s outcome=%s", ended.Format(rfc), outcome)))
	if ke != nil || !ended.Before(c.d.Soft) {
		rel := c.o.Release
		if rel == nil {
			rel = func(m, session string) (bool, error) { return releaseIfHeld(c.o.Clone, m, session) }
		}
		ok, rerr := rel(c.manifest, id)
		lost = append(lost, rerr)
		if rerr == nil && ok {
			lost = append(lost, c.log("released after clock limit (session "+id+")"))
		}
		if c.d.ItemBound {
			lost = append(lost, c.log(fmt.Sprintf("parked: the item limit was reached (soft %s); the attempt ended %s (#138 D8)", c.d.Soft.Format(rfc), outcome)))
		}
	}
	// A row or release that failed is reported, and the attempt's result is
	// not recorded: the manifest no longer says what happened.
	if lerr := errors.Join(lost...); lerr != nil {
		return nil, fail(NotReady, "the attempt ended (%s) but the manifest %s was not updated: %v; nothing recorded, fix the manifest by hand", outcome, c.manifest, errors.Join(err, lerr))
	}
	return res, err
}

// script runs one of the clone's scripts with the coordinator's environment.
func script(clone, name string, args ...string) error {
	cmd := exec.Command(filepath.Join(clone, "scripts", name), args...) //nolint:gosec,noctx // G204: the clone's own script
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", name, err, strings.TrimSpace(stderr.String()))
	}
	return nil
}

// releaseIfHeld releases the claim when session holds it (claim.sh status,
// then claim.sh release).
func releaseIfHeld(clone, manifest, session string) (bool, error) {
	out, err := exec.Command(filepath.Join(clone, "scripts", "claim.sh"), "status", manifest).Output() //nolint:gosec,noctx // G204: the clone's own script
	if err != nil {
		return false, err
	}
	if !strings.Contains(" "+string(out), " owner="+session+" ") {
		return false, nil
	}
	return true, script(clone, "claim.sh", "release", manifest, session)
}

// shellWord quotes p as one shell word.
func shellWord(p string) (string, error) {
	if strings.ContainsAny(p, "'\n\r") {
		return "", fmt.Errorf("%q can't be quoted as one shell word", p)
	}
	return "'" + p + "'", nil
}

// withClockHook returns the overlay with the clock hook (D1: the entry with
// --deadline is the flag; user settings never get it) appended to its own
// PreToolUse hooks; command is the wrapper that holds its flags (#210). base
// is the overlay with the sandbox block (#51), or nil for the stage overlay
// alone.
func withClockHook(f flags, base []byte, command string) ([]byte, error) {
	top, err := clockHooks(f.overlay)
	if err != nil {
		return nil, err
	}
	if base != nil {
		// The sandbox copy adds only the sandbox key to the same overlay, so
		// its hooks are the ones clockHooks checked.
		if err = json.Unmarshal(base, &top); err != nil {
			return nil, fail(Refused, "can't read the sandbox overlay: %v", err)
		}
	}
	entry := map[string]any{"matcher": "*", "hooks": []any{map[string]any{
		"type": "command", "timeout": 10, "command": command,
	}}}
	hooks, _ := top["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	pre, _ := hooks["PreToolUse"].([]any)
	hooks["PreToolUse"] = append(pre, entry)
	top["hooks"] = hooks
	out, err := json.MarshalIndent(top, "", "  ")
	if err != nil {
		return nil, fail(Refused, "can't write the overlay: %v", err)
	}
	return append(out, '\n'), nil
}

// withCanaryHook adds a SessionStart hook that runs `true` (#192 review 1
// F2). Claude Code runs every hook command through CLAUDE_CODE_SHELL_PREFIX,
// so every session of the child leaves at least one record (probe of
// 2026-12-14: a headless claude -p ran its SessionStart hook through the
// prefix), and an attempt that leaves none had no prefix in effect.
func withCanaryHook(base []byte) ([]byte, error) {
	return addHook(base, "SessionStart", map[string]any{"hooks": []any{map[string]any{
		"type": "command", "command": "true", "timeout": 10,
	}}})
}

// addHook returns the overlay with one more hook group under event.
func addHook(base []byte, event string, group map[string]any) ([]byte, error) {
	var top map[string]any
	if err := json.Unmarshal(base, &top); err != nil {
		return nil, fail(Refused, "can't read the overlay to add a %s hook: %v", event, err)
	}
	hooks, _ := top["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	groups, _ := hooks[event].([]any)
	hooks[event] = append(groups, group)
	top["hooks"] = hooks
	out, err := json.MarshalIndent(top, "", "  ")
	if err != nil {
		return nil, fail(Refused, "can't write the overlay: %v", err)
	}
	return append(out, '\n'), nil
}

// writeOverlay writes OUT/overlay.json (0600, never over an existing file)
// and returns its path.
func writeOverlay(out string, b []byte) (string, error) {
	p := filepath.Join(out, "overlay.json")
	fh, err := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600) //nolint:gosec // G304: OUT, checked by checkDirs
	if err != nil {
		return "", fail(Refused, "can't write %s: %v", p, err)
	}
	_, werr := fh.Write(b)
	if err := errors.Join(werr, fh.Close()); err != nil {
		return "", fail(Refused, "can't write %s: %v", p, err)
	}
	return p, nil
}

// clockHooks reads the stage overlay as an object whose hooks, if any, can
// take the clock's entry; prepareClock calls it before anything is written
// (review 1 F5).
func clockHooks(path string) (map[string]any, error) {
	b, err := readRegular("overlay", path)
	if err != nil {
		return nil, fail(Usage, "%v", err)
	}
	var top map[string]any
	if err = json.Unmarshal(b, &top); err != nil || top == nil {
		return nil, fail(Usage, "overlay %s is not a JSON object", path)
	}
	if top["hooks"] == nil {
		return top, nil
	}
	hooks, ok := top["hooks"].(map[string]any)
	if !ok {
		return nil, fail(Usage, "overlay %s: hooks must be an object", path)
	}
	if _, ok := hooks["PreToolUse"].([]any); hooks["PreToolUse"] != nil && !ok {
		return nil, fail(Usage, "overlay %s: hooks.PreToolUse must be a list", path)
	}
	return top, nil
}

// overlayWithoutSandbox reads the (already checked) overlay as an object and
// refuses one with its own sandbox block: with --sandbox the launcher writes
// that block, from one source.
func overlayWithoutSandbox(path string) (map[string]json.RawMessage, error) {
	b, err := readRegular("overlay", path)
	if err != nil {
		return nil, fail(Usage, "%v", err)
	}
	var top map[string]json.RawMessage
	if err = json.Unmarshal(b, &top); err != nil || top == nil {
		return nil, fail(Usage, "overlay %s is not a JSON object", path)
	}
	if _, ok := top["sandbox"]; ok {
		return nil, fail(Usage, "overlay %s has its own sandbox block; with --sandbox the launcher writes it", path)
	}
	return top, nil
}

// claudeTempDir is Claude Code's temp folder for sandboxed commands, which the
// sandbox denies (#51) and the shell prefix keeps the shell's files out of
// (#146).
func claudeTempDir(o Opts) string {
	if o.ClaudeTemp != "" {
		return o.ClaudeTemp
	}
	return filepath.Join("/tmp", "claude-"+strconv.Itoa(os.Getuid()))
}

// sandboxOverlay builds the role's sandbox block from the config file's roots
// and returns the overlay with it added. It writes nothing.
func sandboxOverlay(f flags, o Opts, cfg *config.Config, top map[string]json.RawMessage) ([]byte, error) {
	userTemp, claudeTemp := o.UserTemp, claudeTempDir(o)
	if userTemp == "" {
		var err error
		if userTemp, err = perUserTemp(); err != nil {
			return nil, fail(NotReady, "sandbox: can't read the per-user temp folder: %v", err)
		}
	}
	accountHome := o.AccountHome
	if accountHome == "" {
		u, err := user.Current()
		if err != nil {
			return nil, fail(NotReady, "sandbox: can't read the account's home folder: %v", err)
		}
		accountHome = u.HomeDir
	}
	b, err := sandbox.ForRole(f.sandbox, sandbox.Roots{
		NotesRepo: cfg.Values["FACTORY_NOTES_REPO"], Scratch: cfg.Values["FACTORY_SCRATCH_ROOT"], Clone: o.Clone,
		Workdir: f.workdir, ChildScratch: filepath.Join(f.out, "scratch"),
		UserTemp: userTemp, ClaudeTemp: claudeTemp, Home: o.Env.Getenv("HOME"), AccountHome: accountHome,
	})
	if err != nil {
		return nil, fail(NotReady, "%v", err)
	}
	raw, err := json.Marshal(b)
	if err != nil {
		return nil, fail(NotReady, "sandbox: can't write the block: %v", err)
	}
	merged := make(map[string]json.RawMessage, len(top)+1)
	for k, v := range top {
		merged[k] = v
	}
	merged["sandbox"] = raw
	out, err := json.MarshalIndent(merged, "", "  ")
	if err != nil {
		return nil, fail(NotReady, "sandbox: can't write the overlay: %v", err)
	}
	return append(out, '\n'), nil
}

// perUserTemp is the per-user temp folder: getconf DARWIN_USER_TEMP_DIR on
// macOS (revision 1 D2), /tmp elsewhere.
func perUserTemp() (string, error) {
	if runtime.GOOS != "darwin" {
		return "/tmp", nil
	}
	out, err := exec.Command("getconf", "DARWIN_USER_TEMP_DIR").Output() //nolint:gosec,noctx // G204: a fixed command
	if err != nil {
		return "", err
	}
	p := strings.TrimSpace(string(out))
	if p == "" {
		return "", errors.New("getconf printed nothing")
	}
	return p, nil
}

// makeScratch makes OUT/scratch/tmp (0700) and returns it: the child's
// TMPDIR under --sandbox.
func makeScratch(out string) (string, error) {
	tmp := filepath.Join(out, "scratch", "tmp")
	if err := os.Mkdir(filepath.Join(out, "scratch"), 0o700); err != nil {
		return "", fail(NotReady, "sandbox: can't make the child's scratch: %v", err)
	}
	if err := os.Mkdir(tmp, 0o700); err != nil {
		return "", fail(NotReady, "sandbox: can't make the child's TMPDIR: %v", err)
	}
	return tmp, nil
}

// editTools are the tools whose allow rules Claude Code adds to a sandboxed
// command's write scope (settings reference; review 1 F1).
var editTools = map[string]bool{"Edit": true, "Write": true, "MultiEdit": true, "NotebookEdit": true}

// sandboxScope refuses, before anything is written, what would widen the
// child's write scope past --workdir and OUT/scratch (review 1 F1, F2, F3):
// OUT and the working folder overlapping (the child could rewrite its own
// --settings file or snapshot), and, in the stage overlay (exit 2) or the
// user settings that --setting-sources user loads (exit 3), a sandbox block,
// permissions.additionalDirectories, or an Edit-family allow rule whose path
// is not inside the working folder.
func sandboxScope(f flags, top map[string]json.RawMessage, home string) error {
	if sandbox.Overlap(f.out, f.workdir) {
		return fail(Usage, "--out %s overlaps the working folder %s; the child can always write its working folder, so it could rewrite OUT/overlay.json and the snapshot", f.out, f.workdir)
	}
	wd, err := filepath.EvalSymlinks(f.workdir)
	if err != nil {
		return fail(Usage, "--workdir %s can't be resolved: %v", f.workdir, err)
	}
	if why := writeScope(top["permissions"], wd); why != "" {
		return fail(Usage, "overlay %s: %s; with --sandbox the child writes only its working folder and OUT/scratch", f.overlay, why)
	}
	us := filepath.Join(home, ".claude", "settings.json")
	b, err := os.ReadFile(us) //nolint:gosec // G304: the user settings --setting-sources user loads
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fail(NotReady, "sandbox: the user settings %s can't be read: %v", us, err)
	}
	var ut map[string]json.RawMessage
	if err := json.Unmarshal(b, &ut); err != nil || ut == nil {
		return fail(NotReady, "sandbox: the user settings %s are not a JSON object; the child would load them", us)
	}
	if _, ok := ut["sandbox"]; ok {
		return fail(NotReady, "sandbox: the user settings %s have a sandbox block, which would merge into the child's (excludedCommands and the path lists add up across settings files)", us)
	}
	if why := writeScope(ut["permissions"], wd); why != "" {
		return fail(NotReady, "sandbox: the user settings %s: %s, which would merge into the child's write scope", us, why)
	}
	return nil
}

// writeScope says how a permissions object widens the sandbox's write scope
// past wd, or "" when it doesn't.
func writeScope(raw json.RawMessage, wd string) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var p struct {
		Allow []string        `json:"allow"`
		Dirs  json.RawMessage `json:"additionalDirectories"`
	}
	if err := json.Unmarshal(raw, &p); err != nil {
		return "permissions can't be read"
	}
	if d := strings.TrimSpace(string(p.Dirs)); d != "" && d != "null" && d != "[]" {
		return "permissions.additionalDirectories is set"
	}
	for _, r := range p.Allow {
		name, spec, has := strings.Cut(r, "(")
		if !editTools[name] || !has {
			continue
		}
		spec = strings.TrimSuffix(spec, ")")
		inside := strings.HasPrefix(spec, "/"+wd+"/")
		for _, seg := range strings.Split(spec, "/") {
			if seg == ".." || seg == "." {
				inside = false
			}
		}
		if !inside {
			return fmt.Sprintf("the allow rule %q writes outside the working folder", r)
		}
	}
	return ""
}

// sameBytes checks that the --deny-file copy (factory#140 D2: the review
// folder's deny.txt, readable inside the reviewer's scope) is a regular file
// holding exactly the configured deny file's bytes.
func sameBytes(copyPath, orig string) error {
	fi, err := os.Stat(copyPath)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return errors.New("is not a regular file")
	}
	a, err := os.ReadFile(copyPath) //nolint:gosec // G304: the coordinator's copy, compared byte for byte
	if err != nil {
		return err
	}
	b, err := os.ReadFile(orig) //nolint:gosec // G304: the configured deny file, checked above
	if err != nil {
		return err
	}
	if !bytes.Equal(a, b) {
		return fmt.Errorf("differs from the configured deny file %s", orig)
	}
	return nil
}
