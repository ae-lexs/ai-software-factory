---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#212
created: 2026-12-20
findings:
  - {id: F1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: test-gap, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
---

# Work item 212: review against the ticket

**Verdict: PASS.** Nothing critical or important is open, and no in-class safety finding blocks. Three nice-to-haves. Review 1's three findings are fixed.

**Spec source:** issue #212 (Done when 1-3). **Diff:** PR for #212, `main...29974f2`.
**Reviewer:** fresh-context Claude subagent, 2026-12-20, given the spec, PR body, diffs, red patches, head tree, check logs, review 1 of this item and #210's review. **Attempt:** 2

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Short form: problem, Done when, scope and class. No separate context, decision, measurement or Documents section |
| Decision section | None; the approach is in Done when 1. No `needs-human-approval` in it |
| Definition of done | Three testable items; not tagged, no Documents row |

**Grade:** usable with the gaps above. The documents were checked from the PR body's own table.

## Review 1's findings

| # | Was | Now | Evidence |
|---|---|---|---|
| F1 (important, safety) | The guard ran without the settings' `env` | **fixed** | `check` adds each file's `env` to the environment of every canary. The live probe shows a hook getting `PATH` with `$PATH` as plain text. The live check with such a `PATH` is refused with exit 127, and no child started. Removing the line on a copy fails "the settings' env breaks the guard" |
| F2 (nice-to-have) | A relative guard path passed | **fixed** | The guard must also deny when run from `/`. Removing that on a copy fails `TestGuardFoundFromAnyFolder` |
| F3 (nice-to-have) | Malformed groups read as "no hooks" | **fixed** | `readGroup` refuses a null group, a missing `hooks` and a null `hooks`; the live check with a null group is refused. An event name that doesn't exist is still accepted: the probe shows Claude Code keeps the file's other hooks |

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/runattempt/prelaunch.go`, `runattempt.go` (the guard's copy, help) | unknown: no context packet was handed over; all are inside the issue's scope |
| Tests | `guard_test.go` (new), `fakeclaude_test.go`, `clock_test.go`, `prelaunch_test.go`, `runattempt_test.go`, `sandbox_test.go`, `sweep_test.go` | same |
| Docs, pin | `docs/design/DESIGN.md`, `standards/hooks-and-checks.md`, `docs/work/212/review.md` (review 1), `factory.yaml` (0.21.0) | same |

The overlay's copy of the guard is new behaviour. It serves the item's guarantee, the PR body names it, and it writes only the attempt's own file.

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `37c1d6d` (attempt 1) | Checked in review 1 | yes, before `d371e1e` |
| `e2192fd` (attempt 2) | `red-execute-2.log`: six `TestGuardRequired` cases and `TestGuardFoundFromAnyFolder` fail with the child launched; `TestGuardCopiedIntoTheOverlay` fails with no guard in the overlay. As the PR body says | yes: it changes only `guard_test.go`, and `29974f2` follows it |

The green commit changes one call in `TestGuardCopiedIntoTheOverlay` (`readHooks` to `readSettings`), for the new function. Its assertions are the same.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The guard is present under `PreToolUse` | `isGuard`, `requireGuard` | holds |
| 1. Its matcher covers Bash | `coversBash`; unchanged since review 1 | holds |
| 1. Given the canary, run as Claude Code runs a hook, it blocks | `checkHook`, `run`, with the settings' `env`, from `/`, and without the `env` | holds. Limit: F1 |
| 1. Exit 3, names what is missing, no child | `withGuardHook` and `check` run before the prompt is filled and the launch row is written | holds |
| 2. Tests, red first | above | holds |
| 3. Live check | below | holds |

**Live check, read in the logs.** All ran on `29974f2` with `bin/factory` 0.21.0.

| Config | Evidence | Result |
|---|---|---|
| Normal | exit 0. The overlay allows the delete; `PreToolUse:Bash` exits 2 with the guard's own deny; the file is still there; the overlay holds the guard's copy | holds |
| No guard; matcher `bash`; broken `env.PATH`; null group | exit 3 with the messages the PR body quotes; the shim never ran; the prompt is not filled | holds |
| The overlay alone, no user settings | the copy denies the same delete, exit 2; the file is still there | holds |

The real settings have the same sha256 before and after in the five run-attempt runs.

**Existing tests.** None was weakened. Three that pinned the overlay's hooks now pin the guard's copy as well. The other changes give the fixtures a guard.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | The guard is required, matched and blocking | above | yes |
| 2 | Tests, red first | above | yes |
| 3 | Live check before review | above | yes |
| D | Documents: `run-attempt --help`, DESIGN.md §7, `standards/hooks-and-checks.md` (AS1) | all three are in the diff and match the code | yes |

Checks on `29974f2`: 6 of 6 passed, gate PASS, native macOS `go test -race ./...` every package `ok`.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims carry a link, a commit SHA, or the stated reason (a local log) |
| L3 Reading outside the handed set | no | see Read scope |

K1: F1. K2, K3, K4, K5: no hit.

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have; a guard bypass, but it needs two separate mistakes | fail-open | **An overlay with a value of the wrong type passes, though Claude Code can drop its hooks, the guard included.** `checkOverlay` limits the overlay's keys but not the types of `model`, `permissions.deny` and `permissions.additionalDirectories`. The child then has no guard in two cases: (a) the guard is only in the overlay; (b) the user settings are invalid too, so both copies are dropped | Four throwaway tests, each exit 0 with the child run: the guard only in the overlay, with `"model":5`, with `"deny":"x"`, and with `"additionalDirectories":"x"`; and `cleanupPeriodDays` as text in the user settings with `"model":5` in the overlay. The probes show a `--settings` file with `"model":5` losing its hooks. The `deny` and `additionalDirectories` values were not probed | Not blocking. One mistake in either file is covered: the other file still holds the guard. Both committed stage overlays have no `model`, no `deny` and no hooks, so factory-produced input doesn't reach it. `main` has the same gap. Fix: in `checkOverlay`, require text for `model` and lists of text for the other two |
| F2 | nice-to-have | test-gap | **No test covers the check that the guard denies without the settings' `env`.** | On a copy, that run was made to use the settings' `env`: every guard, pre-launch and overlay test run still passed. The code itself works: a guard that denies only with a key from `env` is refused with "run without the settings' env" (throwaway test) | Not blocking. Add that case to `TestGuardRequired` |
| F3 | nice-to-have | claim-without-proof | **Three statements go further than the probes.** (a) "Claude Code drops hooks file by file, so the copy still runs": every probe put the bad value in the `--settings` file and saw the user file's guard survive. The direction the copy relies on, a bad user file and a good overlay, was not run; the overlay-only check loads no user file. (b) "With no error" (PR body, help, code comments): the kept log has no stderr and no exit code. (c) The comment in `guard_test.go` says each malformed case was seen live, but `"hooks":null` was not probed | `live-probes-settings.log`, `envprobe.sh`, `envprobe2.sh`, `overlay-only.sh` | Not blocking: (a) is likely and the copy is a second layer; (c) is refused anyway. Fix: one probe with a scratch HOME holding an invalid user file, keeping stderr; correct the comment |

No critical or important findings.

## Read scope

Only the handed set, plus the Go toolchain and caches the brief names. `claude` was not run and no web page was read, so what Claude Code does rests on the handed logs and on review 1's reading of the hooks page.

## Raise the bar (not blocking)

- The PR body's first section links `prelaunch.go` at attempt 1's commit and says the canary part "is unchanged". Attempt 2 changed it, as the next section says. Point the link at the head and drop the sentence.
- An `env` value that is a number or a boolean is refused. The probe shows Claude Code passes `3` and `true` on as that text, so the check could accept both and refuse only null, lists and objects. The message is clear, so this is a convenience.
- The messages from `requireGuard` end in "(#210)"; #212 is the item that explains them.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document named is updated and matches the code
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 2 of the PR for #212, on `29974f2`: PASS, three nice-to-haves. Review 1's F1-F3 are fixed. |
