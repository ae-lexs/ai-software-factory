---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#210
created: 2026-12-20
findings:
  - {id: F1, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F2, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F3, severity: nice-to-have, kind: claim-without-proof, status: open}
  - {id: F4, severity: nice-to-have, kind: other, status: open}
  - {id: F5, severity: nice-to-have, kind: docs-code-mismatch, status: open}
---

# Work item 210: review against the ticket

**Verdict: PASS.** No critical or important finding is open; five nice-to-haves.

**Spec source:** issue #210 (Done when 1-5). **Diff:** PR for #210, `main...212d15d`.
**Reviewer:** fresh-context Claude subagent, 2026-12-20, given the spec, PR body, diff, head tree and check logs only. **Attempt:** 1

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present | Short form: problem, Done when, scope and class. No separate context, decision, measurement or Documents section |
| Decision section | None; the approach is in Done when 1-3. No `needs-human-approval` in it |
| Definition of done | Five testable items; not tagged, no Documents row |

**Grade:** usable with the gaps above. The documents were checked from the PR body's own table.

## Diff stat

| Area | Files | Inside the predicted set? |
|---|---|---|
| Code | `internal/runattempt/prelaunch.go` (new), `runattempt.go`, `internal/procsweep/procsweep.go` (help only) | unknown: no context packet was handed over; all are inside the issue's scope |
| Tests | `fakeclaude_test.go`, `prelaunch_test.go` (new), `clock_test.go`, `runattempt_test.go`, `sandbox_test.go`, `sweep_test.go` | same |
| Docs, pin | `docs/design/DESIGN.md`, `factory.yaml` (0.20.0) | same |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `03556dc` | `checks/red-execute-1.log`: the old fake child passes on `53853cd` (8 tests); the new one fails, `TestHooksAnswerInTheChild` with 127 for the canary, guard and clock hooks, and all 16 `TestPrelaunchRefuses` cases | The log says production code was still `main`'s. Commit order itself was not checked: no git history was handed over |

In the red run the planted command did not run either, because it went through the same broken prefix. So red shows the hooks exiting 127, not a delete getting through. The PR body claims only the former.

## Claims checked against the diff

| Ticket claim | Where it holds | Result |
|---|---|---|
| 1. The prefix is one plain executable path | `wrappers`, `shellPrefix`; `TestShellPrefixEnv` (exact value, regular file, 0500); `live-2.log`, child environment | holds |
| 1. No path can be split | `wrappers` refuses any path holding " -" before anything is written; spaces and quotes: `TestOutWithASpace`, `shellWord` refuses `'` and newlines | holds. The exact split rule in Claude Code is inferred: the earlier live log shows only that the text before ` --record` was one name. Refusing every " -" covers first-match and last-match splitting |
| 2. Hook commands run directly | `hookCommand`, `withClockHook`; `live-2.log`, the overlay the child got | holds: the clock hook is a path, the canary is `true` |
| 3. The check runs before any child, and refuses | `prelaunch.check`, called before `fillPrompt` and the launch row; `TestPrelaunchRefuses` | holds; limits in F1 and F2 |
| 3. Nothing left that changes the attempt | `prelaunch.run` removes its record and kills its process group; `TestPrelaunchLeavesNoRecord`; the watcher in `live-2.log` starts at `records=[]`; `TestNoRecordRefused` still passes | holds; a refusal leaves files in OUT (F4) |
| 4. The fake child is faithful and independent | `claudeLine`, `runLine`, `runHooks`; `TestFakeChildFailsAsLive3Did` gives the error text of `earlier-192-live-3.log` | holds: its line builder and quoting are the tests' own and share nothing with `prelaunch.go`; only exit 2 denies |
| 5. Live check | below | holds |

**Live check, read in the logs**

| Part | Evidence | Result |
|---|---|---|
| a | `live-2.log`: the deletion guard's PreToolUse hook exits 2 on `rm planted.txt`, the tool result is the guard's deny, `planted.txt: still there` | holds |
| b | Background pid 32336 in session 32320, `session_recorded=True`; record 32320 is listed after the run. No hook exits 127 | holds |
| c | Hard limit 03:55:25Z, `attempt_ended=2026-12-20T03:55:25Z outcome=killed`, pid 32336 alive earlier and gone after | holds as the issue words it; see F3 |
| Refusal | `live-1.log`: exit 3 naming `bin/shell-prefix`, "no child was started", the shim never ran, no launch row | holds |
| Overlay probe-only | `live.sh` and both logs: the only allow rule is `Bash(./probe.sh)`; the overlay is written by the script and is not in the diff | holds |

**Existing tests.** None was weakened in what is covered overall. `TestClockKeepsOverlayHooks` now uses a hook that exists (disclosed). `TestSandboxWithClock` no longer checks the deadline in the hook command; `TestClockOverlayAndRows` checks the full line inside the wrapper.

## Definition of done (pre-merge items)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | Prefix is one path | above | yes |
| 2 | Hooks run directly | above | yes |
| 3 | Pre-launch check | above | yes |
| 4 | Faithful fake child, red first | above | yes |
| 5 | Live check before review | above | yes |
| D | Documents: `run-attempt --help`, `shell-prefix --help`, DESIGN.md | all in the diff; they match the code except F5 | yes |

Checks on `212d15d`: CI 6 of 6 passed, gate PASS, native macOS `go test -race ./...` every package `ok`. The reviewer also ran the prefix, hook, pre-launch and watchdog tests in a copy of the head: all passed.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | claims carry a link, a commit SHA, or the stated reason (a local artifact, the operator's logs). The eight line anchors point at the named tests |
| L3 Reading outside the handed set | no | see Read scope |

K1: F1. K2, K3, K4, K5: no hit (the check runs after the files it reads are written).

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | nice-to-have | fail-open | **The check runs each hook without asking whether the child would run it.** `readHooks` reads only a group's `hooks` and drops its `matcher` and any other key. So these pass and the child starts with no working deletion guard: (a) the guard under a matcher that never matches (`bash`); (b) the guard under `PostToolUse`; (c) no guard in the settings. An unknown group key (d) is also ignored, while the comment on `hookKeys` says an unknown key, "a matching rule" included, is refused (K1). | Four throwaway tests on a copy of the head: exit 0, child ran, in each case | Not blocking: the issue asks that each hook runs and answers, which holds; `main` has the same gap; the factory's installer writes `PreToolUse` with matcher `Bash`, so no factory-written settings show it. A cheap fix: require one working `claude-delete-guard` under `PreToolUse` whose matcher covers Bash, and refuse unknown group keys |
| F2 | nice-to-have | fail-open | **Exit 2 counts as an answer for any hook but the guard and the clock, so some broken hooks pass.** `python3 <missing file>` exits 2. | Throwaway test with a missing Python script under `PostToolUse`: exit 0, child ran | Not blocking: under `PreToolUse` exit 2 is a deny, so it fails closed, and the deletion guard must also print its own deny line |
| F3 | nice-to-have | claim-without-proof | **The PR body's row c says "the sweep clears the probe"; the log doesn't show what stopped it.** Claude Code reports the probe's task `stopped` at 03:55:24.999Z, as the hard limit fired, so its own shutdown may have ended pid 32336. | `live-2.log`: last transcript line and the After section | Not blocking: the issue asks only that the process is gone after the sweep, and `TestWatchdogKillsBashSession` covers the sweep. Reword to "the probe is gone after the sweep" |
| F4 | nice-to-have | other | **The check can refuse a working setup, and a refusal uses up OUT.** Refused: (a) a hook for another tool (matcher `Edit`) that exits 1 on the Bash canary it would never be sent; (b) a hook that exits 0 but leaves a background process holding its output ("WaitDelay expired"). After any refusal `overlay.json`, `sessions` and `snapshot` stay, so a rerun with the same `--out` exits 2. | Throwaway tests: exit 3 for (a) and (b); the rerun says OUT "already holds snapshot" | Not blocking: it fails closed and names the command |
| F5 | nice-to-have | docs-code-mismatch | **The help says "Every hook command it writes is one executable path"; the SessionStart canary it writes is `true`, a command name.** The "Not covered" list also leaves out F1's matchers and missing guard. | `runattempt.go` `Help`; `withCanaryHook`; the overlay in `live-2.log` | Not blocking: `true` runs as intended through the prefix |

No critical or important findings.

## Read scope

Only the handed set, plus the Go toolchain and caches the brief names.

## Raise the bar (not blocking)

- Assert the guard's own exit 2 in `TestHooksAnswerInTheChild`; the log helper keeps only each hook's last answer, so the deny is shown only by the planted command not running.
- Have the live watcher log which signal path ended the probe, so row c can be attributed.

## Gate

- [ ] `review.md` committed on the PR head
- [x] No open critical or important findings
- [x] Every document named is updated and matches the code (F5 is a wording nit)
- [ ] Head still green after this commit

## Changelog

| Date | Change |
|---|---|
| 2026-12-20 | Review attempt 1 of the PR for #210, on `212d15d`: PASS. |
