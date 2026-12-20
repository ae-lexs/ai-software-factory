---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#146
created: 2026-12-20
findings:
  - {id: F1, severity: important, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F3, severity: nice-to-have, kind: other, status: open}
  - {id: F4, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F5, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 146, planned PR 1 of 2: review against the ticket

**Verdict: FAIL.** One important finding is open (F1). It is not a safety finding. With today's Claude Code the fix works: all three done-when items hold. F1 is about the fallback for a wrapper the code doesn't know. The help, the standard and the PR body say such a wrapper is refused, and several shapes are not.

This reviews planned PR 1 of 2. The issue's remainder is out of scope.

**Spec source:** issue #146, the comment with the finding, the split plan and PR 1's done-when. **Diff:** PR for #146, `main...a4fcb06`.
**Reviewer:** fresh-context Claude subagent, 2026-12-20, given the spec comment, PR body, diff, red patch, head tree, check and live logs, and an earlier review of #212 as a form example. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Short form: cause, reproduction, split plan, done-when, what is not covered. No separate decision, measurement or Documents section |
| Decision section | None. The comment cites Alexis's brief for the split. What still needs Alexis (plain `cat`, PR 2) is named and left out |
| Definition of done | Three testable items. Not tagged, no Documents row |

**Grade:** usable with the gaps above. The documents were checked from the PR body's own table.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/procsweep/tempfiles.go` (new), `internal/procsweep/procsweep.go`, `internal/runattempt/prelaunch.go`, `internal/runattempt/runattempt.go` | unknown: no context packet was handed over; all are inside PR 1's scope |
| Tests | `internal/procsweep/tempfiles_test.go`, `internal/runattempt/exitcode_test.go` (both new) | same |
| Docs, pin | `standards/hooks-and-checks.md`, `factory.yaml` (0.22.0) | same |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `2fe3225` | `red-execute-1.log`: `TestSandboxExitCodes` gives `true 1`, `tempfile 1`, `where 1`, as the PR body says. The `shell-prefix` tests fail only on usage, which the PR body also says | yes: it holds only the two test files, and `a4fcb06` follows it |

The two test files are the same in the red patch and in the full diff.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `true` 0, `false` 1, a passing `go test` 0 | `live-5-head.log`, on `a4fcb06`. `live-1-before-main.log` shows 1 for all three on `main` | holds |
| 1. The shell's temp files can't change the code | `apply` in `tempfiles.go`. Checked with the real binary under `sandbox-exec` with a write-denied folder: `true`, `false`, `exit 3`, a here-document and a temp file gave 0, 1, 3, 0, 0. Without the prefix they gave 1, 1, 3, 1, 1 | holds for the known wrapper. Limits: F1, F2 |
| 2. At the cause, not `CLAUDE_CODE_TMPDIR` | the variable is not in the code diff; the live child still has Claude Code's own value | holds |
| 2. The sandbox is not wider | `sandboxOverlay` only moved the default folder into `claudeTempDir`. The blocks in the live logs on `main` and on the head differ only in run and clone folders | holds |
| 3. Tests red first, live check before review | above; the live log keeps the full transcript | holds |
| The command's own text is never changed | known wrapper: 31 commands in 3 shells with 4 temp folder names gave the same code and output as the command run on its own, odd quoting, here-documents and text that looks like the wrapper included. The one exception is `set -e` in zsh (F2) | holds for the known wrapper. Limit: F1 |
| Hooks and unsandboxed children are unchanged | `TestOtherCommandsUnchanged`, `TestNoSandboxPrefixUnchanged`; the live child's deletion guard is still in the overlay. One new refusal: F3 | holds |

**Existing tests.** None was changed, so none was weakened.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Real exit codes in the sandbox | above | yes |
| 2 | Fixed at the cause, sandbox not wider | above | yes |
| 3 | Tests red first; live check before review | above | yes |
| D | Documents: `shell-prefix --help`, `run-attempt --help`, `standards/hooks-and-checks.md` | all three are in the diff. The first and the third overstate the refusal (F1) | no |

Checks on `a4fcb06`: 6 of 6 passed, gate PASS, native macOS `go test -race ./...` every package `ok`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | yes, small | F5 |
| L3 Reading outside the handed set | no | see Read scope |

K1: F1. K2, K3, K4, K5: no hit.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important; not a safety finding | fail-open | **An unknown wrapper that names the denied folder is often run, not refused.** `shell-prefix --help`, `standards/hooks-and-checks.md`, the comment on `apply` and the PR body all say it is refused (K1). Details below | Throwaway tests on a copy of the head, below | Blocks. Fix the check or the statements |
| F2 | nice-to-have | docs-code-mismatch | **`set -e` is ignored in zsh, so a failed step can still end as 0.** Claude Code's `eval '…' && …` puts the command in a list where zsh ignores `set -e`. The text "the exit code is the command's own" doesn't name this limit | `set -e; false; true` gives 0 through the prefix in zsh. The same wrapper with an allowed folder and no prefix also gives 0, so this is Claude Code's behaviour, not this PR's. On `main` the sandbox gave 1, but only because every success gave 1 | Not blocking. Add one sentence to the help or the standard: join steps with `&&` |
| F3 | nice-to-have | other | **If the child deletes its temp folder, every later Bash call and hook is refused.** `parseTemp` needs the folder to exist, for hooks too. The folder is now the child's own `TMPDIR`, so a clean-up of `$TMPDIR` can hit it | A hook-like command with the folder gone: exit 2, "the temp folder … is not an absolute path to a folder". Whether the deletion guard would stop that delete first was not tested | Not blocking: it fails closed and says why. The folder could be made again, or checked only when it is used |
| F4 | nice-to-have | test-gap | **Three parts have no test.** (a) A temp folder with a space or a quote in its path. (b) The check that the last write's folder is the denied one. (c) The wrapper in zsh, the live child's shell: the `shell-prefix` tests all use `/bin/sh` | On a copy, taking out the quoting, or the folder check, left every `procsweep` test passing. The code itself works: (a) and (c) passed in the throwaway tests | Not blocking |
| F5 | nice-to-have | claim-without-proof | **Some PR-body statements have no source a reader can open.** (a) The live check has no link, and unlike the gate and native runs it is not marked local. (b) "`head`, `cat -n` and the Read tool work": no handed log shows it. (c) The second child ran on an earlier commit "with the same behaviour": that commit is not linked | (b) was reproduced here for `head` and `cat -n`, with a profile that denies reading the output's folder; the Read tool was not tried. Rated below lens L2's "important" because the live logs were handed over and match the table | Not blocking. A PR-body edit is enough |

**F1 in detail.** Each shape below names the denied folder `D`. All were run in zsh with `--tmp` and `--denied` set. The command inside was `true` in the first five.

| # | Shape | Result |
|---|---|---|
| a | `TMPDIR` in the environment is not `D`, but the command line still has `export TMPDIR=D` and ends with `pwd -P >\| D/cwd-1a2b` | run, false exit 1 |
| b | The same, with only the last write naming `D` | run, false exit 1 |
| c | The known last write, and `eval true > D/out` before it | run, false exit 1 |
| d | The known last write, and another step between, `&& env > D/env` | run, false exit 1 |
| e | Another last write, `&& pwd > D/cwd-1a2b`, followed by a newline | run, false exit 1 |
| f | `; eval` in place of `&& eval`, and a command whose own text holds `export TMPDIR=D ` | run, exit 0, **and the command's text was changed**: it printed the new folder |
| g | As f, with `&& eval` inside the command's text | same as f |

Why:
- `apply` returns early when `TMPDIR` is not in `D` (a, b).
- The check after `eval` is skipped when the last write is the known one (c, d), and otherwise reads only the last line (e).
- With no `&& eval ` before the command, the command's text counts as set-up and can be rewritten (f, g).

Why it is important:
- It is the K1 class, and the PR relies on it: "a later Claude Code that wraps calls another way stops a sandboxed child's Bash with a message, rather than giving false codes again". That is not true for these shapes.
- Shape a is a small change away from today's, since today's command line already exports `TMPDIR` itself.
- The review contract rates a named document that contradicts the code as important.

Limits: Claude Code 2.1.353 gives none of these shapes in the captured command lines. Shapes a to e give a false failure, as on `main`, never a false 0. Nothing gets past the sandbox or the deletion guard, so it is not an in-class safety finding.

Possible fix: accept only the captured shape (the set-up, `&& eval `, one quoted word, the optional `< /dev/null`, the known last write) and refuse the rest when the line names `D` outside that word. Look at the last write whatever `TMPDIR` is. A hook's command that only mentions `D` must still pass. Or else narrow the four statements to what the code checks.

## Read scope

Only the handed set, plus the Go toolchain and caches the brief names. `claude` was not run and no web page was read, so what Claude Code does rests on the handed logs.

## Raise the bar (not blocking)

- Keep one captured command line, with private paths replaced, as a test fixture. The test's wrapper is a shortened one.
- Each successful call leaves a small `cwd-<id>` file in the temp folder. Nothing reads it, so the last write could be dropped.

## Gate

- [ ] `review.md` committed on the PR head
- [ ] No open critical or important findings (F1 is open)
- [ ] Every document in the definition of done updated and matching the code (F1)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 1 of planned PR 1 of 2 for #146, on `a4fcb06`: FAIL. F1 important, F2-F5 nice-to-have. |
