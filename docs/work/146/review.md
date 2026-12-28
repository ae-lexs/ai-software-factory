---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#146
created: 2026-12-27
attempt: 3
verdict: fail
safety: [F1, F2, F3, F4, F5, N1, C1, P1]
findings:
  - {id: F1, severity: important, kind: other, status: fixed}
  - {id: F2, severity: important, kind: other, status: fixed}
  - {id: F3, severity: important, kind: fail-open, status: fixed}
  - {id: F4, severity: important, kind: fail-open, status: fixed}
  - {id: F5, severity: important, kind: fail-open, status: fixed}
  - {id: F6, severity: important, kind: claim-without-proof, status: fixed}
  - {id: F7, severity: nice-to-have, kind: other, status: fixed}
  - {id: F8, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F9, severity: nice-to-have, kind: fail-open, status: fixed}
  - {id: F10, severity: nice-to-have, kind: other, status: fixed}
  - {id: F11, severity: nice-to-have, kind: docs-code-mismatch, status: fixed}
  - {id: F12, severity: nice-to-have, kind: test-gap, status: fixed}
  - {id: N1, severity: important, kind: fail-open, status: fixed}
  - {id: N2, severity: important, kind: other, status: fixed}
  - {id: C1, severity: important, kind: fail-open, status: fixed}
  - {id: N3, severity: nice-to-have, kind: other, status: open}
  - {id: N4, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N5, severity: nice-to-have, kind: fail-open, status: open}
  - {id: N6, severity: nice-to-have, kind: other, status: open}
  - {id: P1, severity: important, kind: fail-open, status: open}
  - {id: P2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: P3, severity: nice-to-have, kind: other, status: open}
  - {id: P4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 146, planned PR 2: review against the ticket

**Spec source:** `docs/work/146/spec-pr2.md` with its attempt 3 section, and [the approval](https://github.com/ae-lexs/ai-software-factory/issues/146#issuecomment-8135406461). **Diff:** PR #282, `main...daa8c44a415a54de6d2aba16fe21cb082b1fd5cf`.
**Reviewer:** fresh-context Claude agent, 2026-12-27, given the spec, the approval, the PR body, the diffs, the earlier reviews, the logs and the head's tree. **Attempt:** 3

**In short:** N1, N2 and C1 are fixed, and points 2, 3 and 4 hold. Point 1 holds for aliases and functions, but one new important finding is open. When the `claude` on the PATH is a wrapper script that sets its own config folder, the install still prints "Installed" and the session runs off the profile (P1, safety). The check puts its stand-in in front of that script, so it never sees it. Three new nice-to-have findings are open too, and N3 to N6 are still open.

In this file, HOME is the home folder and "the profile" is its `.claude-agent`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | A short spec for one planned PR; the attempt 3 section lists the four approved points |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | The approval is linked, and its text matches the four points |
| Definition of done: each item tagged and naming an artifact; Documents row present | No tags and no Documents row, as in review 2 |

**Grade:** usable. It doesn't say whether "resolves `claude-agent` to the profile" ends at the name `claude` or at the session that runs. I read it as the session, since that is what the check is for (P1).

## Diff stat

This attempt, without what came from `main` by the merge (`scripts/teardown-check.sh`, its tests and its text in `docs/ADOPTING.md`):

| Area | Files | Inside the predicted set? |
|---|---|---|
| Install | `scripts/install-agent-profile.sh`, `scripts/lib/agent-profile.sh`, `profile/settings.json` | yes |
| Status limit, absolute paths | `scripts/claude-sandbox.sh`, `scripts/lib/time-limit.sh` (new) | yes |
| Tests | `scripts/tests/agent-profile.test.sh`, `scripts/tests/claude-sandbox.test.sh` | yes |
| Documents, evidence | `docs/ADOPTING.md`, `standards/hooks-and-checks.md`, `docs/work/146/` | yes |

Outside the four points there is one small change: the "Undo it with" line is quoted now (part of N6).

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `199cab6` (attempt 3) | `docs/work/146/red-5.log`; the full logs show 91 and 24 failed cases | yes: it holds only the two suites and the log, and `daa8c44` is its child |
| `8842472` (attempt 2), `3b0c291` (attempt 1) | `red-4.log`, `red-3.log` | per the earlier reviews |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| Point 1: "Installed" only when a new login shell gets the profile | `ap_fresh_shell` | holds for aliases, functions and startup files (run, all six lines of N1 included); not for a wrapper program (P1) |
| Point 1: otherwise it fails and names what it found | `ap_fresh_shell`, `undo` | holds (run) |
| Point 2: a relative path is refused by name | `wanted` in `claude-sandbox.sh` | holds (run): install, dry run, `render`; `status` doesn't name one in `FACTORY_REPOS` (P4) |
| Point 2: the status check has a time limit | `time_limit`, `status` | holds (run): one line, exit 0, and the stuck step is stopped. With 20 repos in the config, a status takes under half a second |
| Point 3: a planted delete through the actual guard | `ap_guard_test`, `as_claude` | holds (run): with the real guard replaced by one that exits 0 unread, and SIGPIPE ignored, the suite has 116 failures |
| Point 4: the two auto mode rules, no memory notes | `profile/settings.json` | holds (run): `claude auto-mode config` on a made config folder gives 74 `soft_deny` rules, the profile's two last; no memory key |

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Attempt 3, point 1 | runs below | no: P1 |
| 2 | Attempt 3, point 2 | suites and runs | yes |
| 3 | Attempt 3, point 3 | suites, and a broken guard | yes |
| 4 | Attempt 3, point 4 | suites and `auto-mode config` | yes |
| 5 | The spec's items 1 to 7 | review 2, and the suites again | yes |
| D | Documents: `docs/ADOPTING.md`, `standards/hooks-and-checks.md` | in the diff | they match the code, except P4; the "Not seen" list lacks P1's case |

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no keys |
| L2 A PR claim without a link to its source | no | every link to a file, commit or comment resolves |
| L3 Reading outside the handed set | no | see Read scope |
| L4 Go that breaks a rule of the Go skill | no | no Go change in this attempt |
| L5 Terraform | no | none in the diff |

Known failure classes K1 to K5: P1 and P2 are near K1 (something the check can't see reads as ok). No hit for the others.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 to F12 | see frontmatter | see frontmatter | Review 1's findings | fixed at review 2; the suites' cases for them pass again | fixed |
| N1 | important | fail-open | Another alias or function keeps `claude-agent` off the profile | run: all six lines fail, with the reason and the rollback command | fixed |
| N2 | important | other | A relative root hangs the install and `status` | run: refused by name, no hang | fixed |
| C1 | important | fail-open | The guard probe took `jq`'s exit 2 on a closed pipe for a denial | read: the payload is a file now. Run: a guard that never reads is refused with SIGPIPE ignored; the red log shows the old code installing | fixed |
| N3 | nice-to-have | other | A `.zshrc` that can't be edited is found only after the profile is written | run: a Latin-1 byte, the same as in review 2 | open |
| N4 | nice-to-have | fail-open | Three process forms are missed | run: the dry run says "none" for each | open |
| N5 | nice-to-have | fail-open | `HOME/**/` as a root, and a `TMPDIR` hook under a path with a space, still pass | run: "Installed" with `HOME/**/` in `allowWrite`; `check.sandbox=ok` for the second | open |
| N6 | nice-to-have | other | Two unclear messages | run: the undo line is quoted now; the alias message still doesn't name inner quotes or the tilde form as the reason | open, half fixed |
| P1 | important | fail-open | **New. A `claude` wrapper script with its own config folder: "Installed", and the session is off the profile** | run, below | open |
| P2 | nice-to-have | fail-open | **New. Two more things the new-shell check doesn't see** | run, below | open |
| P3 | nice-to-have | other | **New. The new refusals come after the changes, and the second backup doesn't undo the first run** | run, below | open |
| P4 | nice-to-have | docs-code-mismatch | **New. `check.sandbox` doesn't name a relative path in `FACTORY_REPOS`** | run, below | open |

### P1. A wrapper program named `claude`

Reproduction, on a made home folder: `.zshrc` ends with `export PATH="$HOME/bin:$PATH"`, and `HOME/bin/claude` is

```sh
#!/bin/sh
CLAUDE_CONFIG_DIR=/other exec /path/to/the/real/claude "$@"
```

The install exits 0, with `check.claude_agent=ok`, both other checks `ok`, and "Installed". Then a new login shell runs `claude-agent`, and the real program gets `CLAUDE_CONFIG_DIR=/other`, with a terminal and without one. So the profile's sandbox and hooks aren't there.

The cause is that `ap_fresh_shell` puts its stand-in first on the PATH, in front of whatever `claude` the shell would run. It looks for a real one only to see that it exists. The same line as a function in `.zshrc` is refused, and is one of N1's six cases.

- **Why important:** point 1 says "Installed" is printed only when `claude-agent` gets the profile with the sandbox on. Here it is printed and that isn't so. The standard's "Not seen" list doesn't name the case. Review 2 rated the same override, as an alias or a function, important.
- **What limits it:** the wrapper has to overwrite the variable; one that passes its environment on is fine. `preflight` prints the config folder in use. `main` has no profile, so nothing gets worse than `main`.

**Fix:** find the `claude` the shell would run without the stand-in. If it is a script that names `CLAUDE_CONFIG_DIR`, refuse and name it. Say in the standard that any other wrapper isn't looked into.

### P2. Not seen by the new-shell check

- **Variables that do what the refused flags do.** `--bare` and `--safe-mode` are refused, but `export CLAUDE_CODE_SIMPLE=1` in `.zshrc` gives "Installed" and reaches `claude`. `claude --help` says that `--bare` sets that variable and skips hooks, so the deletion guard would be off. It names `CLAUDE_CODE_SAFE_MODE=1` for `--safe-mode` in the same way. I ran only the first one, and started no session to see its effect. **Fix:** record both in the stand-in, as for `CLAUDE_CODE_TMPDIR`.
- **A function that does something else with no arguments.** The check runs `claude-agent --version`; a person types `claude-agent`. A `claude` function that sets another folder only when it has no arguments gives "Installed". It is an unusual function. **Fix:** run it with no arguments, since the stand-in needs none.

An alias defined only when there is a terminal also passes. The standard says so, so it isn't a finding.

### P3. Refused after the changes

These setups fail the new check once the profile and the alias are already written, and the dry run says nothing about them:

- `alias claude="$HOME/.claude/local/claude"`, a full path. It does reach the profile. `docs/ADOPTING.md` says that it fails.
- A lazy loader: a `claude` function that puts its own folder first on the PATH, then runs `claude`.
- `exec tmux` in `.zshrc` with no test for a terminal.

The person then corrects `.zshrc` and runs the install again, which works. But that run's "To undo" line names the second backup, which holds the half-made install. Run: rolling back the second one leaves the profile and the changed alias in place; only the first one undoes them. Nothing is lost.

**Fix:** run the new-shell check against a temporary copy of `.zshrc` before the backup, or say on failure to roll back before the next try.

### P4. A relative path in `FACTORY_REPOS`

`docs/ADOPTING.md` says of a path that isn't absolute: "the install and `check.sandbox` name one that isn't". With `FACTORY_REPOS=( "acme/app|notes/work|app" )`, the install names the config line, but `status` prints only `WARN no readable local factory config`. **Fix:** pass on the reader's own message, or narrow the sentence.

**Safety.** P1 leaves a session without the sandbox while the install says that it is on, from a person's own setup and with no intent to get around it, so it is in the class `mistakes`, as N1 was. C1 let a broken deletion guard pass the install's test, so it was in the class too, and is fixed. P2 is not counted: its forms are unusual, and I haven't seen a session run that way. N3 to N6, P3 and P4 are not safety findings.

**Is `main` worse?** I found no case where this head does worse than `main`.

**The approval's rule.** It says to park, with no attempt 4, if the review finds anything new. P1 to P4 are new.

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| GitHub, read only: the PR body's links, the order of `199cab6` and `daa8c44`, the approval comment | to check the links, the red commit and the approval's text | yes: the red-first proof and L2 |
| The installed Claude Code program: `--help`, the variable names in it, and `auto-mode config`, with a made home folder | the flags and variables of P2, and point 4 | yes: P2, point 4 |

## What I ran, and what I read

- **Run**, on macOS with bash 3.2 and the real zsh, always with a made home folder and config and a `ps` shim: the suites agent-profile (306 passed), claude-sandbox (220 passed) and claude-delete-guard (338 passed); agent-profile again on a copy with a broken guard; about 30 install and dry-run cases; two rollbacks; `time_limit` alone (exit codes, a missing command, a signal); the public-artifact check on the PR body (clean, with an empty deny list).
- **No harm found from the check itself:** no session started, a startup file that never ends is stopped at 20 s, and nothing it started was left running after that.
- **Read only:** the Linux runs, the gate log (PASS on this head), the headless child's results, and the Go changes, which are the same as in review 2.
- No real Claude Code session was started.

## Raise the bar (not blocking)

- The time limit needs `perl`. Where there is none, `status` says only "exit 125"; name `perl` there, as the install does.
- A `--check` mode that runs the new-shell check any time, since `.zshrc` can change after the install.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings
- [ ] Every document in the definition of done updated and matching the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-27 | Review attempt 3 of planned PR 2 of #146. |
