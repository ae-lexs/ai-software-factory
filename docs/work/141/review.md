---
type: review
schema_version: 1
work_item: ae-lexs/ai-software-factory#141
created: 2026-12-13
findings:
  - {id: F1, severity: important, kind: other, status: open}
  - {id: F2, severity: important, kind: other, status: open}
  - {id: F3, severity: important, kind: other, status: open}
  - {id: F4, severity: important, kind: fail-open, status: open}
  - {id: F5, severity: important, kind: other, status: open}
  - {id: F6, severity: important, kind: fail-open, status: open}
  - {id: F7, severity: important, kind: docs-code-mismatch, status: open}
  - {id: F8, severity: nice-to-have, kind: fail-open, status: open}
  - {id: F9, severity: nice-to-have, kind: other, status: open}
  - {id: F10, severity: nice-to-have, kind: other, status: open}
  - {id: F11, severity: nice-to-have, kind: docs-code-mismatch, status: open}
  - {id: F12, severity: nice-to-have, kind: test-gap, status: open}
---

# Work item 141: review against the ticket (PR 4 of 4, branch feat/141-run-loop-report-docs)

**Spec source:** the approved spec of #141 (`spec.md`, gate https://github.com/ae-lexs/ai-software-factory/issues/141#issuecomment-7607309394) and the 4-PR split plan (`split-plan.txt`). PR 4 is "the run loop, the run report and the docs", plus PR 3 review 2's F1 and F2 (`earlier/pr3-review-2.md`). **Diff:** `git diff origin/main...1c1a607` (`diff.patch`).
**Reviewer:** fresh-context reviewer agent, 2026-12-13. Context: the handed set only (spec, split plan, PR body, diff, commits, `head/`, `checks/`, `earlier/`, `deny.txt`). **Attempt:** 1 (of this planned PR)

**Threat class:** `mistakes`.

## Step zero: grade the spec

| Check | Result |
|---|---|
| Every section present (problem, context, solution, decision, test plan, measurement plan, definition of done) | Present (`spec.md`) |
| Decision section: every concern cited or answered by Alexis; no needs-human-approval left | A1 and A2 answered by Alexis. D1-D15 decided with evidence |
| Definition of done: each item tagged and naming an artifact; Documents row present | Yes: rows 1-6 and D |

**Grade:** usable as is. One gap: step 4 says "launches it, then runs `gate-check.sh` … and `factory iteration --stage execute`", but it does not say the loop must wait for CI first. `factory iteration --help` needs that wait (F5).

## Diff stat

From `diff.patch`: 21 files.

| Area | Files | Inside the predicted set? |
|---|---|---|
| The loop | `internal/run/{run,exec,cmd,report}.go` and tests, `scripts/run.sh`, `cmd/factory/main.go` | yes (DoD 1) |
| Queue reuse | `internal/queue/cmd.go` (`Load` split out of `RunPhase`) | yes |
| run-attempt flags | `internal/runattempt/runattempt.go`, `session_test.go`, `runattempt_test.go` | yes (D3, D6) |
| PR 3 review 2 F1, F2 | `internal/continuation/continuation.go`, `continuation_test.go` | yes (split plan) |
| Documents | `stages/review.md`, `skills/factory-run/SKILL.md`, `docs/design/DESIGN.md`, `docs/ADOPTING.md` | yes (DoD D) |
| Pin | `factory.yaml` 0.13.0 → 0.14.0 | yes |

## Red-first proof

| Red commit | Failing output | Precedes the first implementation commit? |
|---|---|---|
| `ec21a5a` | `checks/red-execute-1d.log`: `TestProvenReopenRowAfterEntry`, `TestDecideNeedsAReview` (3 cases) and 4 loop tests fail, and `TestLoopClaimRefusedSkips` panics on the stub's empty report | yes, before `c8185d7` (`commits.txt`) |

## PR 3 review 2 findings

| Finding | Status | Evidence |
|---|---|---|
| F1: the reopen row 1 s after the entry | **fixed, with a test** | `windowEnd` (`head/internal/continuation/continuation.go:154-166`). The window ends at the current attempt's own execute launch row for the executor. `TestProvenReopenRowAfterEntry` covers it, with two negative controls: no launch row, and another session's launch row. It fails on main's code (red log). I checked for a bypass. The first executor launch at or after `ownEntered` is the current attempt's launch. `Proven` still takes the *first* executor launch in the window (`:199-205`). So in an execute → execute retry with no reopen, the window becomes `[E, L_k]`, nothing comes after `L_k`, and the attempt is refused. Extending the window does not admit a review, a reopen or an iteration that the old window would have refused |
| F2: `Decide` continues with no review in between | **fixed, with a test** | `Decide` now needs a review launch in another session that ended `exit:0` after the executor's last attempt (`continuation.go:127-138`). `TestDecideNeedsAReview` has three cases. `Proven` remains the guard, and `Decide` only advises it, so a bypass of `Decide` can't get a continuation past `session-check` |

## Claims checked against the diff

| Claim (spec / PR body) | Where it holds | Result |
|---|---|---|
| Step 1: origin/main green at start and between items; red is stop-the-line | `run.go:152-165`, `exec.go:80-90` | holds. But pending also reads as red (F9) |
| Step 2 / D1 / D2: the queue is `queue.Load`, execute and review only | `cmd.go:172-175`, `queue/cmd.go` `Load` | holds |
| Step 3 / D3: claim for U before the launch, release after, a refused claim skips | `run.go:196-205, 249-251`; `exec.go:120-136` | holds on every path: `child` always releases after `f`, and a failed release is stop-the-line. `sync-check` is not run (F7) |
| Step 4 / D5: the first attempt is a new child; `Decide` after a review FAIL; gate and iteration by the coordinator (D7) | `run.go:212-289` | the order holds in the stub. In the real `Env`, the gate runs on the wrong repo (F1), iteration runs before CI finishes (F5), and the continued prompt's `Continues` can never pass `session-check` (F3) |
| Step 5: Docker checks, PR body and link checks into `checks/`; a new reviewer with `--no-session-persistence`; review.md committed | `exec.go:380-470`; `runattempt.go` `childArgs` | the reviewer launch and the commit hold. No check results are passed (`review-folder` gets no `--check`) (F7). For an item queued at execute, the review prompt can't be written (F2) |
| Review FAIL → `manifest.sh reopen … execute` | `run.go:343-347`; `exec.go:502-505` | **does not hold** in the real `Env`. The loop never advances the manifest, so the reopen runs execute ⟲ execute and is refused (F2) |
| Step 6 / D8: park at every gate; PASS + `--agent-merge` → squash merge, left at verify | `run.go:330-342`; `exec.go:508-533` | parks hold. The merge checks none of the agent-merge conditions (F6). "Left at verify" is not written (F2). The park comment is one line, not a decision table, and the flag is not in every row (F7) |
| Step 7 / D10: no launch when the time left is below the stage budget plus grace; unreadable budgets leave no room | `run.go:177-183`; `exec.go:96-104`; `TestLoopClock` | holds (K1) |
| D9: main red, a child's id ≠ U, an unreleasable claim, a diff touching check config or deleting a test | `run.go:256-275, 201-203, 323-325`; `exec.go:334-376`; `TestLoopStopTheLine` | holds only after an execute child. Items entering at review skip it (F4), and renames are missed (F8) |
| D6: a resumed child with another id → parked; every later retry fresh | `run.go:223-225, 256-263`; `exec.go:265-267`; `TestLoopResumeFallback` | holds |
| D11: the report at `FACTORY_REPORTS/<date>-run-phase-<N>.md`, never overwritten | `cmd.go:185-205`; `report.go`; `TestReport` | holds. The source differs from the spec and is listed as a recorded exception. The prompts name the un-suffixed path (F11) |
| run-attempt `--session-id` / `--resume`: a UUID; the two exclude each other; review never persists | `runattempt.go` `parseFlags`, `childArgs`; `session_test.go` (passes, run below) | holds. `--resume` with `--stage review` is accepted (F11) |
| Recorded exceptions (D11 source, D9 Makefile, preflight, gate not a stop, DoD 5, DoD 6) | PR body | each matches the code. The list is incomplete (F7) |

## Definition of done (pre-merge items in this PR)

| # | Item | Evidence | Met? |
|---|---|---|---|
| 1 | `factory run` with loop, queue, claim handover, decision function, stop-the-line and report; unit tests green | `internal/run/`; `checks/gate-1c1a607….log` line 1704 `ok internal/run`; `checks/merge-checks-1c1a607.log` 6/6 passed | code present and tests green. The real `Env` has four defects that the stub cannot see (F1, F2, F3, F5), so the loop cannot run an item from execute to a second review |
| 5 | Fail-closed rows for every new refusal | Go tables: `TestMainUsage`, `TestSessionFlagRefusals`, `TestLoopStopTheLine` | yes (recorded exception: no `fail-closed.tsv` yet) |
| D | `stages/review.md`, `skills/factory-run/SKILL.md`, `templates/compiled-prompt.md`, DESIGN §5.4-5.5, ADOPTING §9 | in the diff, except the template (it landed in PR 3, per the PR body) | partly. `stages/review.md` "Context loaded" says `checks/` holds "the check results the coordinator ran before launch", but the loop passes only the gate log (F7). DESIGN §5.4 says the coordinator "runs the gate", but it runs on the wrong repo (F1) |

**Public-artifact check:** `PUBLIC_ARTIFACT_DENY_FILE=deny.txt bash head/scripts/public-artifact-check.sh pr-body.md` printed `public-artifact-check: clean (1 input(s), 17 patterns)`, exit 0. A grep of `pr-body.md` for `[[`, `/Users`, `/private`, `/tmp` and `/var/folders` found nothing.

**ADR amendment check:** `head/` has no `.git`, so `adr-amendment-check.sh` can't run here. No path under `docs/adr/` is in `diff.patch`.

**Go tests** (a copy of head at `out/src`, `docker run golang:1.26 go test ./internal/run/ ./internal/continuation/ ./internal/runattempt/`): `internal/continuation` ok. In `internal/runattempt`, the new tests pass (`TestSessionIDFlag`, `TestResumeFlag`, `TestSessionFlagRefusals`, `TestReviewChildNoPersistence`). Three process-group tests (`TestWatchdogKillsGroup`, `TestLeftoverGroupStopped`, `TestCancelStopsGroup`) fail in my container and pass in the gate log (line 1705). I read this as a container difference, not a finding. `internal/run`: every test of the head passes, and my four reproduction tests fail (`out/src/internal/run/review_repro_test.go`).

## Lenses

| Lens | Hit? | Where |
|---|---|---|
| L1 Generic equality on crypto key types | no | no key types in the diff |
| L2 A PR claim without a link to its source | no | every checkable claim links a file at `1c1a607`, a commit or an issue comment, or carries `(no link: …)`. F7 covers claims that are wrong or incomplete, not unlinked |
| L3 Reading outside the handed set | no | only the handed set |
| K1 Fail closed on unexpected input | no new hit | `Budget` (`exec.go:96-104`), `Iterate` (one `next=` line, `:481-484`), `launch` (`result.json` with no `session_id`, `:278-280`) all refuse |
| K3 A failed step stops what follows | no | every `must` is checked. `commitReview` stops at the first failed git step. `Park` posts, then logs. `Gate`'s error is ignored by design (recorded exception) |
| K4 Check after the thing exists | yes | F5: iteration reads CI before CI has finished on the pushed head. F6: the merge follows the review commit's push with no wait for that head's checks |
| Shell-out arguments | yes | F1 (`gate-check.sh` without `--repo`) and F3 (`Continues` filled with the full path) |

## Findings

| # | Severity | Kind | Finding | Evidence | Disposition |
|---|---|---|---|---|---|
| F1 | important. Not safety: it fails closed (no gate log, so `gate-pass` fails). It burns attempts | other | **The gate runs on the factory clone, not the target repo.** `Exec.Gate` runs `gate-check.sh --out <work folder> <head>` with `cmd.Dir = e.Clone` and no `--repo`. `gate-check.sh` defaults `repo="."` and resolves the SHA there (`head/scripts/gate-check.sh:33, 50-51`), so a target-repo head is an "unknown SHA" (exit 2) and no `gate-<sha>.log` is written. The targets would also come from the factory's `factory.yaml` entry, read through the clone's origin. The loop ignores the error (`run.go:278`), and `factory iteration`'s `gate-pass` then fails with `gate:no-log` (`head/internal/iteration/iteration.go:736-740`). Every execute iteration fails until the cap parks the item. **Repro:** `TestReviewReproGateRunsOnTheTargetRepo` (a stub `gate-check.sh` records its arguments: `--out … abc`, no `--repo`). **Fix:** pass `--repo e.RepoDir` | `head/internal/run/exec.go:326-330` | open |
| F2 | important. Not safety: every path fails closed into a park. A merged item is queued again | other | **The loop never advances the manifest (execute → review, review → verify).** (1) After an execute `next=done` the loop sets its local `stage = "review"` (`run.go:285`), but the manifest stays at `execute`. A review FAIL then runs `manifest.sh reopen MANIFEST execute`, which refuses because the item is already at execute: `manifest: reopen goes back only (execute ⟲ execute)`, exit 2 (`head/scripts/manifest.sh:488`; **repro:** `out/repro/reopen.sh`). The item parks, so the spec's core path (execute → review FAIL → continued execute) cannot run. (2) Before that, `Review` writes its prompt with `factory-new.sh compiled-prompt … stage=review`, which refuses a manifest whose current entry is not `review` (`head/scripts/factory-new.sh:98-101`). An item queued at execute never gets its review: it parks with "review: …". (3) After `--agent-merge`, the park text says "left at verify", but nothing moves the manifest. It stays at `review` with no owner, so the next `factory run --phase N` queues the merged item again (D1 picks stage review). The execute prompt the loop writes asks the child to "push … and stop. The coordinator runs the gate, the checks and the review" (`exec.go:227`), so the child is not asked to advance either. The stub `fake` has no stage, so `TestLoopContinueThenPark` passes. **Fix:** `manifest.sh advance` with the gate log as evidence after an execute `done`, and to verify after a merge, each checked (K3); a stub that keeps the stage and refuses an illegal reopen | `head/internal/run/run.go:283-289, 338-342`; `exec.go:410, 502-505` | open |
| F3 | important. Not safety: `session-check` refuses, so the guarantee holds and an attempt is lost | other | **A continued prompt's `Continues` is the full path, and `session-check --attempt` wants `prompt-execute-<n>`.** `Exec.Prompt` returns the path `factory-new.sh` prints (`echo "${target}"`, the full path: `head/scripts/factory-new.sh`, last line). The loop keeps that path as `prompt` and passes it as `continues` (`run.go:227, 241`). `fill` writes it verbatim (`exec.go:192`). `session-check` compares it with `strings.TrimSuffix(filepath.Base(prev.Path), ".md")` (`head/internal/sessioncheck/sessioncheck.go:614-622`), and the template says "prompt-execute-<n>, no .md" (`head/templates/compiled-prompt.md:47-51`). Every real continuation is refused: "says Continues: /…/prompt-execute-1.md, but the previous prompt is prompt-execute-1". The stub returns `"prompt-s1"`, so the loop tests can't see it. **Repro:** `TestReviewReproContinuesIsTheBaseName` (a stub `factory-new.sh`, the real `Exec.Prompt` and `fill`, read back with `sessioncheck.Field`). **Fix:** write `strings.TrimSuffix(filepath.Base(continues), ".md")` | `head/internal/run/exec.go:176-229`; `run.go:227-241` | open |
| F4 | important. Not safety in the class: the guards in the definition (deletion guard, branch protection, sandbox, attempt cap) are untouched. D9 is a heuristic, and the review lens stays the main rule-1 check (spec D9) | fail-open | **D9's diff check runs only after an execute child, so an item queued at review is reviewed and, with `--agent-merge`, merged with no check-weakening stop.** `ChecksTouched` is called only in the execute branch (`run.go:270-275`). The review branch goes from `Head` to `Review` to `Iterate` to `Merge` (`:290-342`). A PR left at review (by a hand session or an earlier run) that deletes a test or edits `.github/workflows/` never meets the detector. The PR body says "After each child the coordinator runs gate-check.sh, the D9 diff check and factory iteration". **Repro:** `TestReviewReproReviewStageSkipsD9` (calls: `review #8`, `iterate`, `merge #8`; the run ends "the queue is empty"). **Fix:** run `ChecksTouched` on the head before every review launch, and again before `Merge` | `head/internal/run/run.go:290-342` | open |
| F5 | important. Not safety: costs attempts and the streak | other | **`factory iteration --stage execute` runs before the head's CI has finished.** The execute exit is `[gate-pass, ci-green]` (`head/factory.yaml:126`), and `ci-green` is one `merge-checks.sh` read with no wait. `factory iteration --help` says: "Call it only once the head's checks have finished: a pending CI check fails the predicate, and that failed iteration counts toward the cap and the streak" (`head/internal/iteration/iteration.go:61-62`). The loop calls `Iterate` right after the gate (`run.go:278-279`) and never waits for the pushed head's checks. CI on this repo takes about 4 minutes (`checks/merge-checks-1c1a607.log`: 21:28 to 21:32). If the gate finishes first, the iteration fails with `ci-pending:*`, a retry starts with nothing to fix, and two such iterations stop the item. **Fix:** `merge-checks.sh <head> --wait` (bounded, the gate's backoff) before `Iterate` | `head/internal/run/run.go:276-289` | open |
| F6 | important. Not in-class safety: branch protection is not bypassed, and where it requires checks `gh pr merge` refuses and the item parks. On a repo without required checks the merge goes through unchecked | fail-open | **The agent merge checks none of `stages/review.md`'s Agent-merge conditions.** `Merge` is `gh pr merge PR --squash --match-head-commit head` (`exec.go:508-515`). It runs right after `commitReview` pushed a new head, so that head's CI has not run. The review exit has no `ci-green` (`factory.yaml:136`). Not checked: "all required checks are green on the head", "the branch is up to date with main", "the PR description passes the link check" (`head/stages/review.md`, Agent merge). Under required checks every `--agent-merge` merge fails and parks. Without them, the PR merges on pending or red CI. **Fix:** before `Merge`: `merge-checks.sh <new head> --wait`, a check that the branch is level with main, and the public-artifact check on the PR body; a failure parks | `head/internal/run/run.go:331-342`; `exec.go:508-515` | open |
| F7 | important (contract differences the PR body does not list, and a contract document that contradicts the code) | docs-code-mismatch | **Spec promises not kept and not among the "Recorded exceptions", in five places:** (1) step 3, "runs `sync-check`" before the claim: there is no `sync-check` call in `internal/run/` (grep). (2) Step 5 and D7, "the coordinator runs the Docker-based checks and fetches the PR body and link checks into `checks/`": `Review` passes `review-folder` no `--check` (`exec.go:403-404`), so `checks/` holds only the gate log. This also contradicts `stages/review.md` Context loaded: "`checks/` (the gate log and the check results the coordinator ran before launch …)". (3) Step 6, "post the decision table": `Park` posts one sentence (`exec.go:524`). (4) D8, "the flag is logged in every row the run writes": no row carries it (`Park`'s `run (park)` row is the reason only, `:531`). (5) The PR body's Summary says the D9 diff check runs "after each child" (F4) and that a merge parks "at verify" (F2). **Fix:** implement them, or list each as a recorded exception and correct the PR body. The PR-body part needs no commit | cited | open |
| F8 | nice-to-have | fail-open | `touched` reads only the new path of a rename (`f[len(f)-1]`) and counts a deletion only when the status is `D` (`exec.go:345-353`). With git's default rename detection, `R100 .github/workflows/ci.yaml disabled/ci.yaml` (CI turned off) and `R100 x_test.go x_test.go.off` (a test removed) are missed. **Repro:** `TestReviewReproTouchedRenames`. Check both paths of an `R`/`C` line, or diff with `--no-renames` | `head/internal/run/exec.go:338-363` | open |
| F9 | nice-to-have | other | `MainGreen` reads any non-zero `merge-checks.sh` exit as "not green", including 3 (pending). The spec says only "red is stop-the-line". After the loop's own `--agent-merge` merge, main's new commit is pending when the next item's check runs (`run.go:161-164`), so an agent-merge run always ends after its first merge as "stop-the-line" (exit 1). Treat pending as its own stop reason, or wait for it with `--wait` | `head/internal/run/exec.go:80-90`; `run.go:160-165` | open |
| F10 | nice-to-have | other | `commitReview` names the earlier review `review-<n-1>.md`, where `n` counts `run (attempt)` review launches (`exec.go:402, 447-450`). Hand reviews write no such row, so an item with hand reviews gets `review-0.md`, or a `git mv` onto an existing `review-<k>.md` that fails after the reviewer ran. `git add -A docs/work/<id>` also runs in the worktree the executor used (`:460`), so untracked files the child left there go into the review commit | `head/internal/run/exec.go:428-470` | open |
| F11 | nice-to-have | docs-code-mismatch | Two smaller mismatches. (1) The prompts' Run report field is always `<date>-run-phase-<N>.md` (`exec.go:221`), while a second run that day writes `-2.md` (`cmd.go:189-192`). (2) `run-attempt` accepts `--resume U --stage review`, a reviewer that continues an executor's transcript. `Proven` would still refuse a continuation on it (the review's session equals the executor's), but the launcher should refuse it. Its `--help` "Steps" text still shows only `claude -p --session-id U` | `head/internal/run/exec.go:221`; `head/internal/runattempt/runattempt.go:135-152, 291-304` | open |
| F12 | nice-to-have | test-gap | `Exec`, the real `Env`, has no unit test. F1 and F3 are argument errors in it that a stub-script test finds in milliseconds, and the stub `fake` has no manifest stage (F2). The PR body says the real `Env` has not run end to end (DoD 6). Add stub-script tests per shell-out (arguments, exit-code handling), as `review_repro_test.go` does | `head/internal/run/run_test.go`; `head/internal/run/cmd_test.go` | open |

Every instance of each kind is listed in this one pass:
- **Shell-out arguments (`other`):** F1 and F3.
- **The manifest not moved (`other`):** F2, with three instances.
- **Fail-open toward a merge:** F4 and F6, plus F8 at nice-to-have.
- **Unlisted contract differences:** F7, with five instances.
- **Smaller doc mismatches:** F11, with two instances.

I checked the rest and found no other instance: every claim/release pair, every park and stop path, the clock, the D6 fallback, the report, and the run-attempt flag parsing.

No critical findings. No safety finding in the `mistakes` class. On the guarantee the item exists for: no same-session continuation passes `session-check` without a `run (attempt)` review in another session that ended `exit:0`, followed by a reopen. The new window end (F1 of PR 3) and `Decide`'s new check do not weaken that. Today the loop cannot produce an accepted continuation at all (F2, F3).

## Read scope

Only the handed set. I ran Go and the scripts from copies inside `out/` (`out/src`, `out/repro`).

| Source | Why read | Relied on (finding or verdict) |
|---|---|---|
| none outside the folder | | |

## Raise the bar (not blocking)

- **Make the stub stateful.** A `fake` that keeps the manifest stage, refuses an illegal reopen, and checks `Continues` against the previous prompt's base name would have caught F2 and F3 in the loop tests.
- **One end-to-end test over a fixture repo,** with stubbed `claude` and `gh` and the real scripts, before DoD 6's real run.
- **Name pending apart from red** in every `merge-checks.sh` read the loop makes (F5, F6, F9), so the report says "waiting" rather than "stop-the-line".

## Gate

- [ ] `review.md` committed on the PR head (the coordinator commits it)
- [ ] No open critical or important findings: **no** (F1-F7 important)
- [ ] Every document in the definition of done updated and matching the code: not fully (F7: `stages/review.md` `checks/`; F1: DESIGN §5.4's gate)
- [ ] Head still green after this commit: `1c1a607` gate PASS (`checks/gate-1c1a607….log`), CI 6/6 (`checks/merge-checks-1c1a607.log`)

**Verdict: FAIL.** Seven important findings, none critical, none a safety finding in the `mistakes` class. Each one fails closed into a park, a stop or a refusal, except F6 on a repo with no required checks. But four defects in the real `Env` (F1, F2, F3, F5) mean the loop cannot take an item through execute, review FAIL, a continued execute and a second review. PR 3 review 2's F1 and F2 are fixed, each with a test.

## Changelog

| Date | Change |
|---|---|
| 2026-12-13 | Review attempt 1 of PR 4 of #141 (branch feat/141-run-loop-report-docs, head `1c1a607`). |
