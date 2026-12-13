---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-13
findings:
  - {id: N1, severity: important, kind: other, status: open}
  - {id: N2, severity: important, kind: other, status: open}
  - {id: N3, severity: important, kind: claim-without-proof, status: open}
  - {id: N4, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: N5, severity: nice-to-have, kind: test-gap, status: open}
  - {id: N6, severity: nice-to-have, kind: other, status: open}
  - {id: N7, severity: nice-to-have, kind: fail-open, status: open}
---

# Work item 141: review against the ticket (PR 4 of 4, branch feat/141-run-loop-report-docs)

**Spec source:** the approved spec of #141 (`spec.md`) and the 4-PR split plan (`split-plan.txt`). PR 4 is "the run loop, the run report and the docs", plus PR 3 review 2's F1 and F2 (`earlier/pr3-review-2.md`). **Diff:** `git diff origin/main...fdd5aee` (`diff.patch`).
**Reviewer:** fresh-context reviewer agent, 2026-12-13. Context: only the handed set (spec, split plan, PR body, diff, commits, `head/`, `checks/`, `earlier/`, `deny.txt`). **Attempt:** 2 (of this planned PR). It checks the fixes for review 1 (`earlier/pr4-review-1.md`).

**Threat class:** `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Present (`spec.md`) |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | A1 and A2 answered by Alexis. D1-D15 decided |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes: rows 1-6 and D |

**Grade:** usable as is. Review 1 found a gap: the spec does not say to wait for CI before iterating. The loop now waits (`WaitChecks`), so the gap is closed in code.

## Diff stat

`diff.patch`: 25 files. Attempt 2 adds `internal/run/review1_test.go`, `docs/work/141/review.md` (review 1) and the renames `review-pr196-{1,2}.md`. Every area is in the predicted set, as review 1 found. The pin is still 0.13.0 → 0.14.0 (`factory.yaml`).

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ec21a5a` (attempt 1) | as recorded in review 1 | yes |
| `9944f16` (attempt 2) | `checks/red-execute-2d.log`: the 4 reproductions, `TestLoopAdvancesTheManifest`, `TestLoopPendingChecksPark`, `TestParkCarriesTheTableAndFlag`, `TestNextReviewName` and `TestSessionFlagRefusals/resume_a_review` fail against 1c1a607 | yes, before `fdd5aee` (`commits.txt`) |

## Review 1's findings at this head

| R1 | Status at fdd5aee | Test | Evidence |
|---|---|---|---|
| F1 gate on the factory clone | **fixed** | `TestReviewReproGateRunsOnTheTargetRepo` (red in 2d log) | `exec.go:351-354` passes `--repo e.RepoDir` |
| F2 manifest never advanced | **fixed in the loop.** The real `Advance` adds N2 | `TestLoopAdvancesTheManifest` (stub only; the stub still keeps no stage) | `run.go:317-322, 380-382`; `exec.go:637-656`. Reopen now runs review ⟲ execute, which `manifest.sh:488` allows. The review prompt is written at stage review (`factory-new.sh`) |
| F3 `Continues` full path | **fixed** | `TestReviewReproContinuesIsTheBaseName` | `exec.go:240-244` |
| F4 D9 skipped at review | **fixed** for the head the loop read. N1 shows a commit can still slip in after that head | `TestReviewReproReviewStageSkipsD9` | `run.go:339-343` |
| F5 iteration before CI | **fixed** | `TestLoopPendingChecksPark` (stub). `WaitChecks`'s exit mapping (0/1 finished, else error) has no test | `run.go:310-312`; `exec.go:661-671` |
| F6 merge rules unchecked | **fixed, no test.** `mergeErr` is never set in any test (`grep`) | none (N5) | `exec.go:553-590`: `WaitChecks`, a `merge-checks.sh` single read that must exit 0, `merge-base --is-ancestor origin/main head`, the public-artifact check on the PR body, then `--match-head-commit` |
| F7 unlisted contract differences | **fixed.** (1) `sync-check.sh` runs in `Claim` (`exec.go:137-139`), no test. (2)-(4) are now recorded exceptions, and the code matches them. (5) The PR body is corrected, but its links are stale (N3) | `TestParkCarriesTheTableAndFlag` for (3) and (4) | `pr-body.md` "Recorded exceptions" |
| F8 renames | **fixed** | `TestReviewReproTouchedRenames` | `exec.go:370-384`. One more miss is N7 |
| F9 pending main is red | **fixed** (`--wait`), no test | none | `exec.go:100-103`. Two comments still say "no --wait" (N4) |
| F10 review naming, `git add -A` | **fixed** | `TestNextReviewName`. The explicit add has no test | `exec.go:488-496, 617-632` |
| F11 report name; `--resume` with review | **fixed**: refused, and the help text shows `--resume`. The report name is a recorded exception | `TestSessionFlagRefusals/resume_a_review` | `runattempt.go` `parseFlags` |
| F12 no tests of the real `Env` | **partly fixed**: `Gate`, `Prompt`/`fill`, `touched` and `nextReviewName` now have tests. `Advance`, `Merge`, `WaitChecks`, `MainGreen`, `Claim`, `Review` and `commitReview` still have none. **Repeat** (N5) | | `review1_test.go`, `cmd_test.go` |

PR 3 review 2 F1 and F2 are still fixed, each with a test (`TestProvenReopenRowAfterEntry`, `TestDecideNeedsAReview`). I re-checked `continuation.go:103-165`:
- `windowEnd` takes the first executor launch at or after `ownEntered`, which is the current attempt's launch. `Proven` takes the *first* executor launch in the window, so an execute → execute retry still has no review after it and is refused.
- `Decide` only advises. `Proven` stays the guard, so getting past `Decide` gets nothing past `session-check`.

## Claims checked against the diff

| Claim (spec / PR body) | Where it holds | Result |
|---|---|---|
| Step 1: origin/main green at start and between items | `run.go:157-171`; `exec.go:92-104` | holds, with `--wait` where the spec says no `--wait` (N4) |
| Step 2 / D1 / D2: queue via `queue.Load` | `cmd.go:177-180` | holds |
| Step 3 / D3: sync-check, claim U, release after; a refused claim skips | `run.go:228-237`; `exec.go:134-155` | holds on every path. `child` always releases. A failed release is stop-the-line. `claim.sh status` prints `owner=U claimed_at=…` (`claim.sh:33-36`), so the prefix test is correct |
| Step 4 / D5 / D7: a new first child; Decide after a FAIL; gate, wait, iteration by the coordinator; advance on done | `run.go:244-326` | holds. The gate's error is ignored (recorded exception) |
| Step 5: handed set with link check; new reviewer with no persistence; review.md committed; iteration | `exec.go:411-515`; `runattempt.go` `childArgs` | the review is committed on origin's tip, not on the head that was reviewed (N1) |
| Step 6 / D8: park with table and flag; agent merge under the rules, then verify | `run.go:213-224, 372-387`; `exec.go:553-615` | holds |
| Step 7 / D10: clock; unreadable budgets leave no room | `run.go:183-189`; `exec.go:110-118` | holds (K1) |
| D9: red main, id ≠ U, unreleasable claim, check paths or test deletion, at execute and at review | `run.go:200-211, 302-304, 341-343`; `exec.go:356-407` | holds on the head read (see N1 and N7) |
| D6 fallback | `run.go:288-297`; `exec.go:278-291` (the regex matches `runattempt.go:1007`'s message, exit `Refused`=1) | holds |
| D11 report, never overwritten | `cmd.go:190-201`; `report.go` | holds (source is a recorded exception) |
| run-attempt `--session-id` / `--resume` | `runattempt.go` `parseFlags`, `childArgs`, `run` | holds: UUID only, they exclude each other, review is never resumed, review always gets `--no-session-persistence` |
| Recorded exceptions (10) | `pr-body.md` | each matches the code. Missing from the list: `--wait` on main (N4) |

## Definition of done (pre-merge items in this PR)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `factory run` with loop, queue, claim handover, decision function, stop-the-line and report; tests green | `checks/gate-fdd5aee….log` last line `gate-check: PASS fdd5aee…`; `checks/merge-checks-fdd5aee.log` 6 passed | yes. The real `Env` still has N1 and N2 |
| 5 | Fail-closed rows for every new refusal | `TestMainUsage`, `TestSessionFlagRefusals`, `TestLoopStopTheLine` | yes (recorded exception: no `fail-closed.tsv` yet) |
| D | `stages/review.md`, `skills/factory-run/SKILL.md`, `templates/compiled-prompt.md` (PR 3), DESIGN §5.4-5.5, ADOPTING §9 | `diff.patch` | yes. `stages/review.md`'s `checks/` line now matches the recorded exception. DESIGN §5.4 matches the code now that `--repo` is passed |

**Public-artifact check:** `PUBLIC_ARTIFACT_DENY_FILE=deny.txt bash head/scripts/public-artifact-check.sh pr-body.md` printed `public-artifact-check: clean (1 input(s), 17 patterns)`, exit 0. A grep of `pr-body.md` for `[[`, `/Users`, `/private`, `/tmp` and `/var/folders` found nothing.

**ADR amendment check:** `head/` has no `.git`, so it can't run here. `diff.patch` touches nothing under `docs/adr/`.

**Go tests.** I ran `go test ./internal/run/ ./internal/continuation/ ./internal/runattempt/` in `docker run golang:1.26` on a copy of the head in `out/src`:
- `internal/run` and `internal/continuation`: ok.
- `internal/runattempt`: the three process-group tests (`TestWatchdogKillsGroup`, `TestLeftoverGroupStopped`, `TestCancelStopsGroup`) fail in my container, as they did for review 1. They pass in the gate log. I read this as a container difference.
- My two reproductions fail on the head: `out/src/internal/run/review2_repro_test.go`, run with the `GIT_*` identity env set.

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types |
| L2 A PR claim without a link to its source | **yes** | N3: the Summary's links point to `1c1a607`, which does not have the behaviour they describe |
| L3 Reading outside the handed set | no | only the handed set |
| K1 Fail closed | no new hit | `Budget`, `Iterate` (one `next=`), `launch` (no `session_id`), `WaitChecks` (exit 2/3), `Merge` (each rule) all refuse |
| K3 A failed step stops what follows | no | each `must` is checked. `Merge` stops at the first rule that fails. `Advance` stops if the `git branch -f` fails |
| K4 Check after the thing exists | yes | N1: D9 and the review ran on `head`, then the review commit is made on whatever origin holds after a later fetch |
| Shell-out arguments | yes | N2 (`git branch -f` with no fast-forward check) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| N1 | important. **Not safety in class:** none of the named guards (deletion guard, branch protection, sandbox, attempt cap) is got around. Required checks still gate the merge. D9 is a heuristic (spec D9) | other | **The review is committed on origin's branch tip, not on the head that was reviewed.** The loop reads `head`, runs D9 on it (`run.go:341`), and hands `review-folder --head head` to the reviewer (`exec.go:444-445`). `commitReview` never gets `head`. It runs `git fetch origin <br>`, then `git checkout --detach origin/<br>`, and commits `review.md` there (`exec.go:479-483`). Suppose anything is pushed to the branch while the reviewer runs: a hand session, or Alexis pushing a fix (an honest mistake, since the claim does not lock git pushes). That commit then sits under the review commit. `factory iteration`'s `review-on-head` only checks that the file is in the head commit (`iteration.go:44-45`), so it passes. Under `--agent-merge`, `Merge` then merges code that was never reviewed and never D9-checked. `--match-head-commit` pins the new head, which already holds the extra commit. This was already in attempt 1's `commitReview`; review 1 did not report it. **Repro:** `TestReview2ReproReviewCommittedOnTheReviewedHead` ("review.md committed on cb0aa6b, not on the reviewed head a1c0551"). **Fix:** pass `head` to `commitReview`, check out `head` and not `origin/<br>`, and push without force. The push is refused if origin moved, and the item parks | `head/internal/run/exec.go:409-515` | open |
| N2 | important. **Not safety in class:** the dropped commit stays in the branch's reflog and can be recovered, and no guard is got around. Raised for Alexis because it is a forced ref write in his clone | other | **`Advance` force-moves the local branch in the target clone (`git branch -f <br> <head>`) with no fast-forward check** (`exec.go:651`). This is new in the F2 fix. (1) A local branch ahead of origin, such as an earlier hand session's unpushed commit, is moved back to `head`, and that commit is then on no branch. (2) If the branch is checked out in the clone, as `/factory-run` hand sessions leave it, git refuses (`fatal: cannot force update the branch … used by worktree`, exit 128). Then every passing execute parks as "execute passed, but the manifest can't be advanced", and its result is not used. **Repro:** `TestReview2ReproAdvanceKeepsLocalCommits` ("the local commit 2a9a652 is on no branch") and `out/repro/branch-force.sh` (both cases). **Fix:** move the branch only forward: `merge-base --is-ancestor <br> <head>`, else park. Or run `git fetch origin <br>:<br>`, which refuses a non-fast-forward. For a checked-out branch, park with that reason | `head/internal/run/exec.go:637-656` | open |
| N3 | important (lens L2). The PR body only, so no new commit is needed (`stages/review.md` On fail) | claim-without-proof | **The PR body's Summary describes fdd5aee's behaviour but links 1c1a607.** Each Summary link (`run.go`, `exec.go`, `cmd.go`, `run.sh`, `queue/cmd.go`, `runattempt.go`, `continuation.go`) and each Documents and Verification link is `blob/1c1a6071…`. That commit has no `sync-check.sh` call, no `WaitChecks`, no `Advance`, no merge rules and no park table (review 1 F2, F5, F6, F7). So "Before each child the coordinator runs `sync-check.sh`", "waits for the head's checks", "A pass advances the manifest" and "first the merge rules" each link a source that contradicts them. **Fix:** re-point the links to `fdd5aee` (or the final head) | `pr-body.md` (Summary, Documents, Verification) | open |
| N4 | nice-to-have | docs-code-mismatch | Spec step 1 says `merge-checks.sh <sha>`, no `--wait`. The code now waits up to 10 minutes (the F9 fix). The PR body says so in the Summary but not under "Recorded exceptions". Two doc comments still say "no --wait": the `Env.MainGreen` comment (`run.go:51-52`) and `Exec.MainGreen`'s (`exec.go:91`) | `head/internal/run/run.go:51`; `exec.go:91,100-103` | open |
| N5 | nice-to-have. **Repeat** of review 1 F12, still partly open | test-gap | Fixes with no test: the F6 merge rules (`mergeErr` is never set, and `Exec.Merge` is never called), the F7 (1) `sync-check` in `Claim`, the F9 `--wait`, and `WaitChecks`'s exit mapping. `Advance`, `Review` and `commitReview` have no stub-script test either, and N1 and N2 are defects of exactly that kind. The stub `fake` still keeps no manifest stage | `head/internal/run/run_test.go:16-139`; `review1_test.go` | open |
| N6 | nice-to-have | other | A parked item is queued again by the next run. The queue has no notion of a park (`internal/queue`: no `park`). So a "review PASS: Alexis merges" park is reviewed again, at a reviewer's cost and with a new review commit, on every `factory run --phase N` until Alexis merges it. The park text says so ("the next factory run queues it again"), but the spec's park means "leave it for Alexis" | `head/internal/run/run.go:374-376`; `internal/queue/` | open |
| N7 | nice-to-have | fail-open | D9's `isTest` misses a test folder at the repo root: `strings.Contains(p, "/tests/")` is false for `tests/x.sh`. It also misses test names other than `_test.go`. A deleted `tests/…` file is not caught. Same heuristic class as review 1 F8 (now fixed) | `head/internal/run/exec.go:380` | open |

Every instance of each kind, in this one pass:
- **The coordinator's git writes in the target repo (`other`):** N1 (`commitReview`'s checkout and commit), N2 (`Advance`'s `branch -f`). I checked the other git writes: `worktree` adds a detached worktree, which is safe, and `commitReview`'s push is not forced.
- **Stale or unlinked contract text:** N3 (PR body links) and N4 (spec step 1, two comments).
- **Tests missing for fixes:** N5, which lists each one.
- **D9 misses:** N7 only.

No critical findings. No safety finding in the `mistakes` class. On the guarantee the item exists for: the continuation record is unchanged, and no same-session continuation passes `Proven` without a `run (attempt)` review in another session that ended `exit:0`, followed by a reopen.

**How `factory iteration` will read this:** N1 and N2 are open important findings of kind `other`, which review 1 also reported. Kinds are compared by value, so this iteration's `repeated` will hold `other`, and it will count as "did not move" (`stages/review.md`, Finding kinds).

## Read scope

Only the handed set. I ran Go and the scripts from copies inside `out/` (`out/src`, `out/repro`).

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| none outside the folder | | |

## Raise the bar (not blocking)

- **Bind every coordinator write to the SHA it checked.** The review commit, the advance and the merge should each take the head they were judged on, and refuse when the ref has moved (N1, N2). `--match-head-commit` already does this for the merge.
- **A stub-script test per shell-out** (`Advance`, `Merge`, `WaitChecks`, `commitReview`), with a real git fixture like `out/src/internal/run/review2_repro_test.go`.
- **A stateful `fake`** that keeps the manifest stage and refuses an illegal advance or reopen (repeated from review 1).

## Gate

- [ ] `review.md` committed on the PR head (the coordinator commits it)
- [ ] No open critical or important findings: **no** (N1, N2, N3 important)
- [x] Every document in the definition of done updated and matching the code
- [x] Head green: `fdd5aee` gate PASS (`checks/gate-fdd5aee….log`), CI 6/6 (`checks/merge-checks-fdd5aee.log`)

**Verdict: FAIL.** Three important findings are open (N1, N2, N3). None is critical, and none is a safety finding in the `mistakes` class. Review 1's F1-F11 are all fixed. F6, F7 (1) and F9 have no test, and F12 is only partly fixed (N5). PR 3 review 2's F1 and F2 are still fixed, each with a test. This is review attempt 2, and it finds nothing critical and no in-class safety finding, so the landing condition (`stages/review.md`, Standing rules) holds. N3 needs only a PR-body edit.

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 2 of PR 4 of #141 (branch feat/141-run-loop-report-docs, head `fdd5aee`). |
