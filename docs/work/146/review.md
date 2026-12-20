---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#146
created: 2026-12-20
findings:
  - {id: F1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 146, planned PR 1 of 2: review against the ticket

**Verdict: PASS.** No critical or important finding is open, and none is a safety finding. The three done-when items hold. Review 1's blocking finding is fixed for all seven shapes it listed.

This reviews planned PR 1 of 2. The issue's remainder is out of scope.

**Spec source:** issue #146, the comment with the finding, the split plan and PR 1's done-when. **Diff:** PR for #146, `main...98a8c41`.
**Reviewer:** fresh-context Claude subagent, 2026-12-20, given the spec comment, PR body, full diff, diff since review 1, both red patches, head tree, check and live logs, and review 1. **Attempt:** 2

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
| Docs, pin, record | `standards/hooks-and-checks.md`, `factory.yaml` (0.22.0), `docs/work/146/review.md` (review 1, unchanged) | same |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `2fe3225` (attempt 1) | `red-execute-1.log`; checked in review 1 | yes, `a4fcb06` follows it |
| `9c5ab03` (attempt 2) | `red-execute-2.log`: six wrapper shapes run instead of refused, three lines misread because `TMPDIR` is elsewhere, and a deleted temp folder refuses a command and a hook. This is what the PR body says | yes: it changes one test file, and `98a8c41` follows it. Every line it adds is in the head's test file |

## What became of review 1's findings

| Review 1 | Result on `98a8c41` |
|---|---|
| F1 (important, fail-open) | **Fixed.** Shapes c to g are now refused and the command is not run. Shapes a and b are read whatever `TMPDIR` is: the known last write is rewritten, another one is refused. Each has a test. Some rarer shapes are left: F1 below |
| F2 (`set -e` in zsh) | Fixed. The help and the standard say it |
| F3 (deleted temp folder) | Fixed. A command and a hook both run, with their own codes |
| F4 (three test gaps) | Fixed. Taking out the quoting, or the check on the last write's folder, now fails a test. zsh and bash are covered |
| F5 (PR-body sources) | Fixed in the PR body: logs are marked local, and `head` and `cat -n` are in the second live child. The Read tool claim is gone from the body but still in the standard: F3 below |

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. `true` 0, `false` 1, a passing `go test` 0 | `live-6-a2-head.log`, on `98a8c41`. `live-1-before-main.log` shows 1 for all three on `main` | holds |
| 1. The shell's temp files can't change the code | The real binary, run under `sandbox-exec` with a write-denied folder, in zsh. `true`, `false`, `exit 3`, a here-document, a temp file, `(exit 7)`, a here-string and a process substitution gave 0, 1, 3, 0, 0, 7, 0, 0. Without the prefix every success failed | holds |
| 2. At the cause, not `CLAUDE_CODE_TMPDIR` | The variable is not in the code diff. The live child still has Claude Code's own value | holds |
| 2. The sandbox is not wider | `sandboxOverlay` only moved the default folder into `claudeTempDir`; `sandbox-diff.txt` says the blocks are identical. A write to the denied folder still fails, here and in `live-7` | holds |
| 3. Tests red first, live check before review | above; `live-6` and `live-7` keep the full transcripts | holds |
| The command's own text is never changed | 60,000 random command texts (quotes, backslashes, backticks, here-documents, invalid UTF-8, text that looks like the wrapper), each with and without `< /dev/null`, in a set-up copied from the captured lines: only the wrapper changed | holds for the known wrapper. Limit: F1 |
| No false refusal of a real command line | The captured lines, run again through the head's code: 17 Bash calls accepted, 21 hook commands unchanged. `live-7` has 14 more calls, one in the background, and none was refused | holds |
| Hooks, session records and the deletion guard | Hook commands pass unchanged. The record is still written before the command runs, and a refusal runs nothing. The `rm` guard step in the set-up is kept | holds |
| Unsandboxed children are unchanged | `TestNoSandboxPrefixUnchanged` | holds |

**Existing tests.** None was weakened. In this PR's own tests, one refusal case was dropped (a missing `--tmp` folder), because review 1 F3 changed that behaviour; `TestTempFolderGone` covers the new one.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Real exit codes in the sandbox | above | yes |
| 2 | Fixed at the cause, sandbox not wider | above | yes |
| 3 | Tests red first; live check before review | above | yes |
| D | Documents: `shell-prefix --help`, `run-attempt --help`, `standards/hooks-and-checks.md` | all three are in the diff and match the code for the wrapper in use. Two small gaps: F1, F3 | yes |

Checks on `98a8c41`: 6 of 6 passed, gate PASS, native macOS `go test -race ./...` every package `ok`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | commits, CI and tests are linked; logs with no public copy are marked local |
| L3 Reading outside the handed set | no | see Read scope |

K1: a small rest, F1. K2, K3, K4, K5: no hit.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | fail-open | **A few wrapper shapes nobody has seen are still run.** The set-up part of the pattern accepts any text with balanced quotes, and the hook exception finds `eval` only as a plain word. Details below | Throwaway tests on a copy of the head, in zsh | Not blocking |
| F2 | nice-to-have | test-gap | **Three weak spots in the tests.** (a) `TestSandboxExitCodes` fails when `TMPDIR` is under `/private/tmp`: it compares allowed folders by one spelling, and the overlay holds both. (b) No test covers a line with no `eval` while `TMPDIR` is the denied folder, which must be refused. (c) No test needs balanced quotes in the set-up | (a) "allowWrite holds another root", for the fixture's own folders in their `/tmp` spelling; the package's other `Sandbox` tests pass there, and this one passes with the `/tmp` spelling. (b), (c) Taking out each check left every `procsweep` test passing | Not blocking. (a) fails loudly and the code is right, but a session whose scratch is under `/private/tmp` would see a false red |
| F3 | nice-to-have | claim-without-proof | **The standard says the Read tool works on files in the sandbox, and no handed log shows it.** The same words were in review 1 F5 (b) | The live logs hold Bash calls only. The issue's comment makes the same statement, also with no log | Not blocking. Show it once, or drop the words |

**F1 in detail.** `D` is the denied folder.

| # | Shape | Result |
|---|---|---|
| a | `true; eval '… export TMPDIR=D x' && eval true < /dev/null && pwd -P >\| D/cwd-1a2b` | run, exit 0, and the first command's text was changed |
| b | `true && eval '… export TMPDIR=D x' < /dev/null && eval true && pwd -P >\| D/cwd-1a2b` | same |
| c | `sh -c '… export TMPDIR=D x' && eval true && pwd -P >\| D/cwd-1a2b` | same |
| d | `TMPDIR` elsewhere, and `true && \eval true < /dev/null && pwd > D/cwd-1a2b` | run, false exit 1 |
| e | As d, with `'eval'` in quotes | run, false exit 1 |
| f | `TMPDIR` elsewhere, and no `eval`: `sh -c true && pwd > D/cwd-1a2b` | run, false exit 1. This is the exception the help states |

- The help's "never changed" doesn't hold for a to c, and its hook exception, "one with no eval", doesn't hold for d and e.
- The standard says any other Bash command line that names the folder is refused, and leaves out the exception (f). The PR body's "stops a sandboxed child's Bash with a message" is too broad for d to f.

Why it is not important, unlike review 1 F1:
- Claude Code 2.1.353 writes none of these. Review 1's shape a was one small step from today's line. Each of these needs an unusual change: a second command before the last `eval` whose text also holds that export (a to c), or `TMPDIR` no longer set to `D` and a different way to run the command (d to f).
- None gives a false 0. The failures are the false 1 that `main` gives today.
- Nothing gets past the sandbox or the deletion guard, so it is not a safety finding.

Possible fix: refuse when the set-up itself holds an `eval` or when the moved export is inside quotes, and add the exception to the standard's sentence.

## Read scope

Only the handed set, plus the Go toolchain and caches the brief names. `claude` was not run and no web page was read, so what Claude Code does rests on the handed logs. The full test suite was not run again.

## Raise the bar (not blocking)

- Keep one captured command line, with private paths replaced, as a test fixture. The test's wrapper is still a shortened one.
- Each successful call leaves a small `cwd-<id>` file in the temp folder. Nothing reads it, so the last write could be dropped.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document in the definition of done updated and matching the code (small gaps: F1, F3)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 2 of planned PR 1 of 2 for #146, on `98a8c41`: PASS. Review 1's F1 to F4 fixed, F5 fixed in the PR body. F1-F3 nice-to-have. |
