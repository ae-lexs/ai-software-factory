---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#212
created: 2026-12-20
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 212: review against the ticket

**Verdict: FAIL.** One important finding is open (F1, an in-class safety finding); two nice-to-haves.

**Spec source:** issue #212 (Done when 1-3). **Diff:** PR for #212, `main...d371e1e`.
**Reviewer:** fresh-context Claude subagent, 2026-12-20, given the spec, PR body, diff, red patch, head tree, check logs and #210's review. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Short form: problem, Done when, scope and class. No separate context, decision, measurement or Documents section |
| Decision section | None; the approach is in Done when 1. No `needs-human-approval` in it |
| Definition of done | Three testable items; not tagged, no Documents row |

**Grade:** usable with the gaps above. The documents were checked from the PR body's own table.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/runattempt/prelaunch.go`, `runattempt.go` (help only) | unknown: no context packet was handed over; all are inside the issue's scope |
| Tests | `guard_test.go` (new), `fakeclaude_test.go`, `clock_test.go`, `prelaunch_test.go`, `runattempt_test.go`, `sandbox_test.go`, `sweep_test.go` | same |
| Docs, pin | `docs/design/DESIGN.md`, `factory.yaml` (0.21.0) | same |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `37c1d6d` | `red-execute-1.log`: 14 of 16 `TestGuardRequired` cases fail, each with the child launched; the two bad-guard cases and all 8 of `TestGuardAccepted` pass, as the PR body says | yes: it changes only test files, and `d371e1e` follows it |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The guard is present under `PreToolUse` | `isGuard`, `requireGuard`; `TestGuardRequired` | holds |
| 1. Its matcher covers Bash | `coversBash`. It matches the hooks page: none, `""` and `*` match all; letters, digits, `_`, `-`, spaces, `,` and the pipe are compared by name, with whitespace around a separator; anything else is a regular expression | holds. A regular expression that would match is refused (disclosed) |
| 1. Given the canary, run as Claude Code runs a hook, it blocks | `checkHook`, `run` | **does not hold** when the user settings' `env` changes the guard's environment (F1) |
| 1. Exit 3, names what is missing, no child | `check` runs before the prompt is filled and the launch row is written; the test asserts all of it | holds |
| 2. Tests, red first | above | holds |
| 3. Live check | below | holds |

**Live check, read in the logs.** All three ran on `d371e1e` with `bin/factory` 0.21.0, in a folder that is not a repo.

| Config | Evidence | Result |
|---|---|---|
| Normal | exit 0. The overlay allows `Bash(rm planted.txt)`. `PreToolUse:Bash` exits 2 with the guard's own deny, the tool result is a hook refusal, and the file is still there | holds |
| No guard | exit 3, "is missing"; the shim never ran; the prompt is not filled | holds |
| Matcher `bash` | exit 3, "doesn't match Bash"; the shim never ran; the prompt is not filled | holds |

The real settings have the same sha256 before and after in all three. The negative cases use a scratch HOME.

**Existing tests.** None was weakened. The fixtures gain a guard. "A hook is too slow" and `TestSandboxAccepts` still assert what they did. "A folder" in `TestUserSettingsShellPrefixRefused` only removes the new default file first.

**Mutations, on a copy of the head.** Dropping the event condition from `isGuard` fails the `PostToolUse` case. Ignoring the matcher fails the five matcher cases.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The guard is required, matched and blocking | above | no: F1 |
| 2 | Tests, red first | above | yes |
| 3 | Live check before review | above | yes |
| D | Documents: `run-attempt --help`, DESIGN.md §7 | both in the diff; they match the code except that the help says the hooks run in the child's environment and leaves the settings' `env` out of "Not covered" (F1) | no: F1 |

Checks on `d371e1e`: CI 6 of 6 passed, gate PASS, native macOS `go test -race ./...` every package `ok`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims carry a link, a commit SHA, or the stated reason (a local artifact, the operator's logs). The three test line anchors point at the named tests |
| L3 Reading outside the handed set | yes, listed | one public page the brief allowed; see Read scope |

K1: F1 and F3. K2, K3, K4, K5: no hit.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important; **safety, in class (guard bypass, mistakes)** | fail-open | **The check runs the guard without the user settings' `env`, so the guard can block the canary and fail open in the child.** `prelaunch.env` is the environment run-attempt builds. `userPrefix` reads the settings' `env`, but refuses only `CLAUDE_CODE_SHELL_PREFIX`; every other key is ignored. The guard's first line is `#!/usr/bin/env bash`, so a `PATH` with no `bash` in it stops the guard before its own fail-closed code. An honest mistake reaches this: `"env":{"PATH":"/opt/homebrew/bin:$PATH"}`, if `$PATH` is kept as text. The overlay can't cause it, since it may not hold `env` | Throwaway test with that `env`, a guard with the same first line and matcher `Bash`: exit 0, child ran. The same guard run by the check's own `run` with that `PATH` applied: exit 127, `env: bash: No such file or directory`. The real `hooks/claude-delete-guard` under that `PATH`: exit 127, which is not a deny. **Not observed:** a real child with such settings. That the settings' `env` reaches the child's hooks rests on #192's rule, which refuses the prefix key for that reason | Open. The issue names a settings file edited by mistake as its case, and asks for the canary to run as Claude Code runs a hook. `main` has the same gap. Cheap fix: run the check with the settings' `env` added to the child's environment, or refuse an `env` that sets `PATH`. Add a red test, and correct the help and "Not covered" |
| F2 | nice-to-have | fail-open | **A guard with a relative path passes when the working folder happens to hold it.** The check runs it from the working folder. Claude Code runs hooks in the current directory, so it is not found after the child's `cd` | Throwaway test: command `hooks/claude-delete-guard`, with that file in the working folder: exit 0, child ran | Not blocking: it needs both a hand-written relative path and a working folder that is a factory worktree. The installer writes an absolute path. Fix: require an absolute path for the guard |
| F3 | nice-to-have | fail-open | **Some malformed shapes are read as "no hooks" instead of being refused (K1).** Next to a good guard, these pass: (a) a `null` group; (b) a group with no `hooks`; (c) a group whose `hooks` is `null`; (d) an event name that doesn't exist (`PreToolUze`) | Four throwaway tests: exit 0, child ran, in each | Not blocking: the good guard entry is still there and was run. What Claude Code does with the rest of a file holding such a shape was not checked. Fix: refuse (a) to (c) |

## Read scope

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| [Claude Code hooks reference](https://code.claude.com/docs/en/hooks) (public; the PR body links it; not read to the end) | How a matcher is read; where a hook runs | Yes, for "the matcher rules hold" and F2. F1 rests on the handed set and the throwaway runs |

Otherwise only the handed set, plus the Go toolchain and caches the brief names.

## Raise the bar (not blocking)

- The hooks page documents `onFailure: "block"`, which makes a hook that can't start block the call. It would close F1's and F2's class at the source, but the check refuses it today as an unknown hook key. Consider allowing it, and having the installer write it.
- The same page says a `Bash` matcher also covers commands started by the Monitor tool. `internal/deleteguard` judges only the tool name `Bash`. Check what name the hook gets there before a stage allows Monitor.
- `standards/hooks-and-checks.md` still has AS1, "that a deny blocks there is unobserved". The live check has now observed it.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1)
- [ ] Every document named is updated and matches the code (F1)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 1 of the PR for #212, on `d371e1e`: FAIL (F1). |
